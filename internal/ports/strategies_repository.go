package ports

import (
	"context"

	"github.com/kapaspeter/gca/internal/domain"
)

type StrategiesRepository interface {
	Insert(ctx context.Context, strategy *domain.Strategy) (string, error)
	GetByID(ctx context.Context, id string) (*domain.Strategy, error)
}
