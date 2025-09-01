package repository

import (
	"context"
	"shortly/internal/entity"
)

type RentRepository interface {
	Save(ctx context.Context, rent entity.Rent) (int64, error)
	GetById(ctx context.Context, id int64) (entity.Rent, error)
	DeleteById(ctx context.Context, id int64) error
	FinishRent(ctx context.Context, rent entity.Rent) (int64, error)
	PaidRent(ctx context.Context, id int64) error
}
