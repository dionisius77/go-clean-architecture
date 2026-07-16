package xmodule

import (
	"context"

	"github.com/dionisius77/dorm"

	"go-clean-architecture/lib/sdk/rabbitmq"
	__SERVICE_SNAKE___usecase "go-clean-architecture/services/__SERVICE__/app/usecase/__SERVICE_SNAKE___usecase"
	"go-clean-architecture/services/__SERVICE__/config"
	"go-clean-architecture/services/__SERVICE__/handler"
	__SERVICE_SNAKE___repository "go-clean-architecture/services/__SERVICE__/repository/__SERVICE_SNAKE___repository"
)

type Dependencies struct {
	handler grpcpb.__SERVICE_PASCAL__ServiceV1Server
}

func InitDependencies(ctx context.Context, cfg config.Config, db *dorm.DB, rabbit *rabbitmq.RabbitMQClient) Dependencies {
	_ = ctx
	_ = cfg
	_ = rabbit

	healthRepo := __SERVICE_SNAKE___repository.New(db)
	uc := __SERVICE_SNAKE___usecase.New(healthRepo)

	return Dependencies{
		handler: handler.New(uc),
	}
}
