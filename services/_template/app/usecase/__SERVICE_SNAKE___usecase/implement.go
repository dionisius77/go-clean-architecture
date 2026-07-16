package __SERVICE_SNAKE___usecase

import (
	"context"

	"go-clean-architecture/services/__SERVICE__/app/repository"
	"go-clean-architecture/services/__SERVICE__/entity"
)

type usecase struct {
	healthRepo repository.HealthRepository
}

func New(healthRepo repository.HealthRepository) UseCase {
	return &usecase{healthRepo: healthRepo}
}

func (uc *usecase) HealthCheck(ctx context.Context, source string) (*entity.HealthCheck, error) {
	status, err := uc.healthRepo.GetStatus(ctx, source)
	if err != nil {
		return nil, err
	}

	return &entity.HealthCheck{
		Status:  status,
		Message: "service is healthy",
	}, nil
}
