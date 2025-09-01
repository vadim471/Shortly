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

type ClientPostgresRepo struct {
	db *sqlx.DB
}

func NewClientPostgresRepo(db *sqlx.DB) *ClientPostgresRepo {
	return &ClientPostgresRepo{db: db}
}

func (repo *ClientPostgresRepo) Save(ctx context.Context, client entity.Client) (int64, error) {
	query := "INSERT INTO clients (name, nick_name) VALUES ($1, $2) RETURNING id"

	var id int64
	err := repo.db.QueryRowContext(ctx, query, client.Name, client.Nickname).Scan(&id)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return 0, ErrClientAlreadyExists
		}

		return 0, fmt.Errorf("Repository, could not save client: %w", err)
	}

	return id, nil
}

func (repo *ClientPostgresRepo) GetById(ctx context.Context, id int64) (entity.Client, error) {
	query := "SELECT * FROM clients WHERE id = $1"

	var client entity.Client
	err := repo.db.GetContext(ctx, &client, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.Client{}, ErrClientNotFound
		}
		return entity.Client{}, fmt.Errorf("Repository, could not get client: %w", err)
	}

	return client, nil
}

func (repo *ClientPostgresRepo) Delete(ctx context.Context, id int64) error {
	query := "DELETE FROM clients WHERE id = $1"

	res, err := repo.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("Repository, could not delete client: %w", err)
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return ErrClientNotFound
	}

	return nil
}
