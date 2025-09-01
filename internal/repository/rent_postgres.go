package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"shortly/internal/entity"
)

type RentPostgresRepo struct {
	db *sqlx.DB
}

func NewRentPostgresRepo(db *sqlx.DB) *RentPostgresRepo {
	return &RentPostgresRepo{db: db}
}

func (repo *RentPostgresRepo) GetById(ctx context.Context, id int64) (entity.Rent, error) {
	query := "SELECT * FROM rents WHERE id = $1"

	var rent entity.Rent
	err := repo.db.GetContext(ctx, &rent, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.Rent{}, ErrRentNotFound
		}
		return entity.Rent{}, fmt.Errorf("repository get rent: %w", err)
	}

	return rent, nil
}

func (repo *RentPostgresRepo) Save(ctx context.Context, rent entity.Rent) (int64, error) {
	query := "INSERT INTO rents (created_at, paid) VALUES ($1, $2) RETURNING id"

	var id int64
	err := repo.db.QueryRowContext(ctx, query, rent.CreatedAt, rent.Paid).Scan(&id)
	if err != nil {
		var pgErr *pq.Error

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return 0, ErrRentNotFound
		}

		return 0, fmt.Errorf("repository rent save: %w", err)
	}

	return id, nil
}

func (repo *RentPostgresRepo) DeleteById(ctx context.Context, id int64) error {
	query := "DELETE FROM rents WHERE id = $1"

	res, err := repo.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repository delete rent: %w", err)
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return ErrRentNotFound
	}

	return nil
}

func (repo *RentPostgresRepo) FinishRent(ctx context.Context, rent entity.Rent) (int64, error) {
	query := "UPDATE rents SET ended_at = $1, duration = $2, cost = $3 WHERE id = $4 RETURNING id"

	var id int64
	err := repo.db.QueryRowContext(ctx, query, rent.EndedAt, rent.Duration, rent.Cost, rent.ID).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrRentNotFound
		}
		return 0, fmt.Errorf("repository finish rent: %w", err)
	}
	return id, nil
}

func (repo *RentPostgresRepo) PaidRent(ctx context.Context, id int64) error {
	query := "UPDATE rents SET paid = true WHERE id = $1"

	res, err := repo.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repository pay rent: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrRentNotFound
	}
	return nil
}
