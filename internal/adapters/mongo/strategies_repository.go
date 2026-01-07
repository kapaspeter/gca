package mongo

import (
	"github.com/kapaspeter/gca/internal/ports"
)

type strategiesRepo struct{}

func NewStrategiesRepository() ports.StrategiesRepository {
	repo := &strategiesRepo{}
	// return repo
}
