package __SERVICE_SNAKE___repository

import (
	"context"

	repository_intf "go-clean-architecture/services/__SERVICE__/app/repository"

	"github.com/dionisius77/dorm"
)

type repository struct {
	db *dorm.DB
}

func New(db *dorm.DB) repository_intf.HealthRepository {
	return &repository{db: db}
}

func (r *repository) GetStatus(ctx context.Context, source string) (string, error) {
	_ = r.db.WithContext(ctx)
	_ = source
	return "ok", nil
}
