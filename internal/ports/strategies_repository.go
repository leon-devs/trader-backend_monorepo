package ports

import (
	"context"

	"github.com/leon-devs/trader-backend_monorepo/internal/domain"
)

type StrategiesRepository interface {
	Insert(ctx context.Context, strategy *domain.Strategy) (string, error)
	GetByID(ctx context.Context, id string) (*domain.Strategy, error)
}
