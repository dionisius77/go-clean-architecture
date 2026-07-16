package __SERVICE_SNAKE___usecase

import (
	"context"

	"go-clean-architecture/services/__SERVICE__/entity"
)

type UseCase interface {
	HealthCheck(ctx context.Context, source string) (*entity.HealthCheck, error)
}
