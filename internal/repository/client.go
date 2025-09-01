package repository

import (
	"context"
	"shortly/internal/entity"
)

type ClientRepostitory interface {
	Save(ctx context.Context, client entity.Client) (int64, error)
	GetById(ctx context.Context, id int64) (entity.Client, error)
	Delete(ctx context.Context, id int64) error
}
