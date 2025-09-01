package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"shortly/internal/entity"
)

type CarPostgresRepo struct {
	db *sqlx.DB
}

func NewCarPostgresRepo(db *sqlx.DB) *CarPostgresRepo {
	return &CarPostgresRepo{db: db}
}

func (repo *CarPostgresRepo) GetById(ctx context.Context, id int64) (entity.Car, error) {
	query := "SELECT * FROM cars WHERE id = $1"

	var car entity.Car
	err := repo.db.GetContext(ctx, &car, query, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Car{}, ErrCarNotFound
		}

		return entity.Car{}, fmt.Errorf("repository error: %w", err)
	}

	return car, nil
}

func (repo *CarPostgresRepo) DeleteById(ctx context.Context, id int64) error {
	query := "DELETE FROM cars WHERE id = $1"

	res, err := repo.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repository error while deleting: %w", err)
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return ErrCarNotFound
	}

	return nil
}

func (repo *CarPostgresRepo) Save(ctx context.Context, car entity.Car) (int64, error) {
	query := "INSERT INTO cars (name, type, pay_per_minute) VALUES ($1, $2, $3) RETURNING id"

	var id int64
	err := repo.db.QueryRowContext(ctx, query, car.Name, car.Type, car.PayPerMinute).Scan(&id)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return 0, ErrCarAlreadyExists
		}
		return 0, fmt.Errorf("repository error while saving: %w", err)
	}

	return id, nil
}
