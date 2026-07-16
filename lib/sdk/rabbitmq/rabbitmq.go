package rabbitmq

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	log "github.com/sirupsen/logrus"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
)

type Config struct {
	RabbitMQURL        string
	Env                string
	PublishMaxRetries  int
	PublishBackoffBase time.Duration
	ReconnectInterval  time.Duration
}

type RabbitMQClient struct {
	Cfg         *Config
	Connection  *amqp.Connection
	Channel     *amqp.Channel
	mu          sync.RWMutex
	reconnectMu sync.Mutex
	closed      bool
}

func NewRabbitMQClient(cfg *Config) (*RabbitMQClient, error) {
	if cfg == nil {
		cfg = &Config{}
	}
	applyDefaults(cfg)

	c := &RabbitMQClient{Cfg: cfg}
	if err := c.connect(); err != nil {
		return nil, err
	}
	go c.monitorConnection()
	return c, nil
}

func applyDefaults(cfg *Config) {
	if cfg.PublishMaxRetries <= 0 {
		cfg.PublishMaxRetries = 3
	}
	if cfg.PublishBackoffBase <= 0 {
		cfg.PublishBackoffBase = 100 * time.Millisecond
	}
	if cfg.ReconnectInterval <= 0 {
		cfg.ReconnectInterval = 2 * time.Second
	}
}

func (c *RabbitMQClient) connect() error {
	conn, err := amqp.DialConfig(c.Cfg.RabbitMQURL, amqp.Config{
		Heartbeat: 10 * time.Second,
	})
	if err != nil {
		return err
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return err
	}
	c.mu.Lock()
	c.Connection = conn
	c.Channel = ch
	c.mu.Unlock()
	return nil
}

func (c *RabbitMQClient) monitorConnection() {
	for {
		conn, ch, ok := c.snapshot()
		if !ok {
			return
		}

		connClosed := conn.NotifyClose(make(chan *amqp.Error, 1))
		chClosed := ch.NotifyClose(make(chan *amqp.Error, 1))

		var closeErr *amqp.Error
		select {
		case closeErr = <-connClosed:
		case closeErr = <-chClosed:
		}
		if closeErr == nil {
			if c.isClosed() {
				return
			}
			continue
		}
		log.WithError(closeErr).Warn("rabbitmq disconnected, trying reconnect")
		if err := c.reconnectLoop(context.Background()); err != nil {
			log.WithError(err).Error("rabbitmq reconnect loop stopped")
			return
		}
	}
}

func (c *RabbitMQClient) snapshot() (*amqp.Connection, *amqp.Channel, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.closed || c.Connection == nil || c.Channel == nil {
		return nil, nil, false
	}
	return c.Connection, c.Channel, true
}

func (c *RabbitMQClient) isClosed() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.closed
}

func (c *RabbitMQClient) ensureConnection(ctx context.Context) error {
	c.mu.RLock()
	closed := c.closed
	conn := c.Connection
	ch := c.Channel
	c.mu.RUnlock()
	if closed {
		return errors.New("rabbitmq client closed")
	}
	if conn != nil && !conn.IsClosed() && ch != nil && !ch.IsClosed() {
		return nil
	}
	return c.reconnectLoop(ctx)
}

func (c *RabbitMQClient) reconnectLoop(ctx context.Context) error {
	c.reconnectMu.Lock()
	defer c.reconnectMu.Unlock()
	for {
		c.mu.RLock()
		if c.closed {
			c.mu.RUnlock()
			return errors.New("rabbitmq client closed")
		}
		conn := c.Connection
		ch := c.Channel
		c.mu.RUnlock()
		if conn != nil && !conn.IsClosed() && ch != nil && !ch.IsClosed() {
			return nil
		}

		log.WithField("interval", c.Cfg.ReconnectInterval.String()).Warn("rabbitmq reconnect attempt")
		if err := c.connect(); err == nil {
			log.Info("rabbitmq reconnect success")
			return nil
		} else {
			log.WithError(err).Warn("rabbitmq reconnect failed")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(c.Cfg.ReconnectInterval):
		}
	}
}

func (c *RabbitMQClient) CreateExchange(exchangeName string) error {
	if err := c.ensureConnection(context.Background()); err != nil {
		return err
	}
	c.mu.RLock()
	ch := c.Channel
	c.mu.RUnlock()
	return ch.ExchangeDeclare(
		exchangeName,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
}

func (c *RabbitMQClient) CreateQueue(queueName string) error {
	if err := c.ensureConnection(context.Background()); err != nil {
		return err
	}
	c.mu.RLock()
	ch := c.Channel
	c.mu.RUnlock()
	_, err := ch.QueueDeclare(
		queueName,
		true,
		false,
		false,
		false,
		nil,
	)
	return err
}

func (c *RabbitMQClient) SubscribeExchange(queueName, exchangeName, routingKey string) error {
	if err := c.ensureConnection(context.Background()); err != nil {
		return err
	}
	c.mu.RLock()
	ch := c.Channel
	c.mu.RUnlock()
	return ch.QueueBind(
		queueName,
		routingKey,
		exchangeName,
		false,
		nil,
	)
}

func (c *RabbitMQClient) PublishMessage(ctx context.Context, message string, exchange Exchange, routingKey string) error {
	return c.publish(ctx, []byte(message), "text/plain", exchange, routingKey)
}

func (c *RabbitMQClient) PublishJSON(ctx context.Context, payload any, exchange Exchange, routingKey string) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	return c.publish(ctx, body, "application/json", exchange, routingKey)
}

func (c *RabbitMQClient) publish(ctx context.Context, body []byte, contentType string, exchange Exchange, routingKey string) error {
	exchangeName := c.exchangeName(exchange)

	tracer := otel.Tracer("rabbitmq-publisher")
	ctx, span := tracer.Start(ctx, "PublishMessage")
	defer span.End()

	propagator := propagation.TraceContext{}
	carrier := propagation.MapCarrier{}
	propagator.Inject(ctx, carrier)

	headers := amqp.Table{}
	for k, v := range carrier {
		headers[k] = v
	}
	maxRetries := c.Cfg.PublishMaxRetries
	var err error
	for attempt := 0; attempt < maxRetries; attempt++ {
		if err = c.ensureConnection(ctx); err != nil {
			if !isTransientPublishError(err) {
				span.RecordError(err)
				span.SetStatus(codes.Error, err.Error())
				span.SetAttributes(attribute.Int("rabbitmq.publish.retry_count", attempt))
				span.SetAttributes(attribute.Bool("rabbitmq.publish.success", false))
				return err
			}
		} else {
			c.mu.RLock()
			conn := c.Connection
			c.mu.RUnlock()
			ch, chErr := conn.Channel()
			if chErr != nil {
				err = chErr
			} else {
				err = ch.PublishWithContext(
					ctx,
					exchangeName,
					routingKey,
					false,
					false,
					amqp.Publishing{
						ContentType: contentType,
						Body:        body,
						Headers:     headers,
					},
				)
				_ = ch.Close()
			}
		}

		if err == nil {
			span.SetAttributes(attribute.Int("rabbitmq.publish.retry_count", attempt))
			span.SetAttributes(attribute.Bool("rabbitmq.publish.success", true))
			return nil
		}
		if !isTransientPublishError(err) || attempt == maxRetries-1 {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			span.SetAttributes(attribute.Int("rabbitmq.publish.retry_count", attempt))
			span.SetAttributes(attribute.Bool("rabbitmq.publish.success", false))
			return err
		}
		backoff := c.publishBackoff(attempt)
		log.WithFields(log.Fields{
			"attempt": attempt + 1,
			"backoff": backoff.String(),
			"error":   err.Error(),
		}).Warn("rabbitmq publish retry attempt")
		select {
		case <-ctx.Done():
			span.RecordError(ctx.Err())
			span.SetStatus(codes.Error, ctx.Err().Error())
			span.SetAttributes(attribute.Int("rabbitmq.publish.retry_count", attempt))
			span.SetAttributes(attribute.Bool("rabbitmq.publish.success", false))
			return ctx.Err()
		case <-time.After(backoff):
		}
	}
	return err
}

func (c *RabbitMQClient) Sub(ctx context.Context, exchange Exchange, routingKeys []string, queue Queue, handler func(ctx context.Context, d amqp.Delivery) error) error {
	exchangeName := c.exchangeName(exchange)
	queueName := c.queueName(queue)

	err := c.CreateExchange(exchangeName)
	if err != nil {
		log.Errorf("Create Exchange Err: %s", err.Error())
		return err
	}

	err = c.CreateQueue(queueName)
	if err != nil {
		log.Errorf("Create Queue Err: %s", err.Error())
		return err
	}

	for _, key := range routingKeys {
		err = c.SubscribeExchange(queueName, exchangeName, key)
		if err != nil {
			return err
		}
	}

	c.mu.RLock()
	ch := c.Channel
	c.mu.RUnlock()
	msgs, err := ch.Consume(
		queueName,
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	go func() {
		propagator := otel.GetTextMapPropagator()
		tracer := otel.Tracer("rabbitmq-consumer")

		for d := range msgs {
			carrier := propagation.MapCarrier{}
			for k, v := range d.Headers {
				if s, ok := v.(string); ok {
					carrier[k] = s
				}
			}

			msgCtx := propagator.Extract(ctx, carrier)
			msgCtx, span := tracer.Start(msgCtx, "ConsumeMessage")

			if err := handler(msgCtx, d); err != nil {
				log.Errorf("Handler error: %s", err.Error())
				span.RecordError(err)
				span.SetStatus(codes.Error, err.Error())
			}

			span.End()
		}
	}()

	return nil
}

func (r *RabbitMQClient) Close() {
	r.mu.Lock()
	r.closed = true
	ch := r.Channel
	conn := r.Connection
	r.Channel = nil
	r.Connection = nil
	r.mu.Unlock()
	if ch != nil {
		_ = ch.Close()
	}
	if conn != nil {
		_ = conn.Close()
	}
}

func (c *RabbitMQClient) publishBackoff(attempt int) time.Duration {
	switch attempt {
	case 0:
		return c.Cfg.PublishBackoffBase
	case 1:
		return c.Cfg.PublishBackoffBase * 3
	default:
		return c.Cfg.PublishBackoffBase * 9
	}
}

func isTransientPublishError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	msg := strings.ToLower(err.Error())
	transientHints := []string{
		"channel/connection is not open",
		"connection reset by peer",
		"broken pipe",
		"eof",
		"use of closed network connection",
		"closed",
	}
	for _, hint := range transientHints {
		if strings.Contains(msg, hint) {
			return true
		}
	}
	return false
}

func (c *RabbitMQClient) exchangeName(exchange Exchange) string {
	return c.topologyName(exchange.Name())
}

func (c *RabbitMQClient) queueName(queue Queue) string {
	return c.topologyName(queue.Name())
}

func (c *RabbitMQClient) topologyName(name string) string {
	if c == nil || c.Cfg == nil {
		return normalizeTopologyName(name)
	}
	if c.Cfg.Env == "" {
		return normalizeTopologyName(name)
	}

	return normalizeTopologyName(fmt.Sprintf("%s-%s", c.Cfg.Env, name))
}

func normalizeTopologyName(name string) string {
	return strings.ReplaceAll(name, "_", "-")
}
