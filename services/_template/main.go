package main

import (
	"context"
	"log"

	"go-clean-architecture/lib/helper/otel_connector"
	"go-clean-architecture/lib/sdk/rabbitmq"
	"go-clean-architecture/services/__SERVICE__/config"
	"go-clean-architecture/services/__SERVICE__/xmodule"
)

func main() {
	ctx := context.Background()
	cfg := config.New()
	otel_connector.InitTracer(otel_connector.TracerConfig{
		ServiceName: cfg.ServiceName,
		Env:         cfg.Env,
		JaegerURL:   cfg.JaegerURL,
	})

	db := xmodule.MustConnect(cfg)

	rabbit, err := rabbitmq.NewRabbitMQClient(&rabbitmq.Config{
		RabbitMQURL: cfg.RabbitMQURL,
		Env:         cfg.Env,
	})
	if err != nil {
		log.Fatalf("RabbitMQ connect error: %v", err)
	}
	defer rabbit.Close()

	deps := xmodule.InitDependencies(ctx, cfg, db, rabbit)

	go xmodule.StartGRPCServer(cfg, deps)
	xmodule.StartRESTServer(cfg)
}
