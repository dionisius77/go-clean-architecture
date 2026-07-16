package repository

import "context"

type HealthRepository interface {
	GetStatus(ctx context.Context, source string) (string, error)
}
