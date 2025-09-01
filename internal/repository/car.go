package repository

import (
	"context"
	"shortly/internal/entity"
)

type CarRepository interface {
	Save(ctx context.Context, car entity.Car) (int64, error)
	GetById(ctx context.Context, id int64) (entity.Car, error)
	DeleteById(ctx context.Context, id int64) error
}
