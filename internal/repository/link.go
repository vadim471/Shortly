package repository

import (
	"context"
	"shortly/internal/entity"
)

type LinkRepository interface {
	Save(ctx context.Context, link entity.Link) (int64, error)
	GetByCode(ctx context.Context, code string) (entity.Link, error)
	Delete(ctx context.Context, code string) error
}
