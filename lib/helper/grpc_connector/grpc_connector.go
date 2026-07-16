package grpc_connector

import (
	"context"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/credentials/insecure"
)

func NewClient[T any](ctx context.Context, target string, factory func(grpc.ClientConnInterface) T) (T, func(), error) {
	retryPolicy := backoff.Config{
		BaseDelay:  1.0 * time.Second,
		Multiplier: 1.6,
		MaxDelay:   15 * time.Second,
	}

	conn, err := grpc.DialContext(
		ctx,
		target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(
			otelgrpc.NewClientHandler(
				otelgrpc.WithPropagators(otel.GetTextMapPropagator()),
			),
		),
		grpc.WithConnectParams(grpc.ConnectParams{
			Backoff:           retryPolicy,
			MinConnectTimeout: 5 * time.Second,
		}),
	)
	if err != nil {
		var zero T
		return zero, nil, err
	}

	client := factory(conn)
	cleanup := func() { _ = conn.Close() }

	return client, cleanup, nil
}
