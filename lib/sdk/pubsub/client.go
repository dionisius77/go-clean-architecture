package pubsub

import (
	"context"
	"fmt"
	"strings"

	"go-clean-architecture/lib/logger"

	"cloud.google.com/go/pubsub/v2"
	"cloud.google.com/go/pubsub/v2/apiv1/pubsubpb"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
)

// TODO: important to clean this shared pub/sub function
type Config struct {
	ProjectID string
	Env       string
}

type Client struct {
	cfg    *Config
	client *pubsub.Client
}

func New(cfg *Config) (*Client, error) {
	c, err := pubsub.NewClient(context.Background(), cfg.ProjectID)
	if err != nil {
		return nil, err
	}

	return &Client{
		cfg:    cfg,
		client: c,
	}, nil
}

func (c *Client) Publish(
	ctx context.Context,
	topicName string,
	data []byte,
) error {
	if c.cfg.Env == "development" || c.cfg.Env == "local" {
		topicName = "dev-" + strings.ReplaceAll(topicName, "_", "-")
	}

	tracer := otel.Tracer("pubsub-publisher")
	ctx, span := tracer.Start(ctx, "PublishMessage")
	defer span.End()

	carrier := propagation.MapCarrier{}
	otel.GetTextMapPropagator().Inject(ctx, carrier)

	msg := &pubsub.Message{
		Data:       data,
		Attributes: carrier,
	}

	// TODO: important to add validation if topic already exists (pub/sub pkg v2) need to read the documentation deeper
	topic, err := c.client.TopicAdminClient.CreateTopic(ctx, &pubsubpb.Topic{
		Name: "projects/my-project/topics/my-topic",
	})

	publisher := c.client.Publisher(topic.GetName())

	publisher.Publish(ctx, msg)
	return err
}

func (c *Client) Subscribe(
	ctx context.Context,
	topicName, subName string,
	handler func(ctx context.Context, data []byte) error,
) error {
	if c.cfg.Env == "development" || c.cfg.Env == "local" {
		topicName = "dev-" + strings.ReplaceAll(topicName, "_", "-")
		subName = "dev-" + strings.ReplaceAll(subName, "_", "-")
	}

	subscription, err := c.client.SubscriptionAdminClient.CreateSubscription(ctx,
		&pubsubpb.Subscription{
			Name:  "projects/my-project/subscriptions/my-sub",
			Topic: "projects/my-project/topics/my-topic",
		})
	if err != nil {
		return err
	}
	sub := c.client.Subscriber(subscription.GetName())

	tracer := otel.Tracer("pubsub-consumer")
	propagator := otel.GetTextMapPropagator()

	return sub.Receive(ctx, func(ctx context.Context, msg *pubsub.Message) {
		msgCtx := propagator.Extract(ctx, propagation.MapCarrier(msg.Attributes))
		msgCtx, span := tracer.Start(msgCtx, "ConsumeMessage")
		defer span.End()

		if err := handler(msgCtx, msg.Data); err != nil {
			logger.Error(ctx, fmt.Errorf("Handler error: %s", err.Error()))
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			msg.Nack()
			return
		}

		msg.Ack()
	})
}

func (c *Client) Close() error {
	return c.client.Close()
}

// func (c *Client) createTopicIfNotExists(ctx context.Context, topicName string) (*pubsub.Topic, error) {
// 	topic, err := c.client.TopicAdminClient.GetTopic(ctx, &pubsubpb.GetTopicRequest{
// 		Topic: "projects/my-project/topics/my-topic",
// 	})
// 	exists, err := topic.Exists(ctx)
// 	if err != nil {
// 		return nil, err
// 	}
// 	if !exists {
// 		topic, err = c.client.CreateTopic(ctx, topicName)
// 		if err != nil {
// 			return nil, err
// 		}
// 	}
// 	return topic, nil
// }
