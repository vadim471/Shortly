package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"shortly/internal/entity"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

const pgUniqueViolationCode = "23505"

type LinkPostgresRepo struct {
	db *sqlx.DB
}

func NewLinkPostgresRepo(db *sqlx.DB) *LinkPostgresRepo {
	return &LinkPostgresRepo{db: db}
}

// --- GetByCode ---
func (r *LinkPostgresRepo) GetByCode(ctx context.Context, code string) (entity.Link, error) {
	query := "SELECT id, original_url, short_code, created_at FROM links WHERE short_code = $1"

	var link entity.Link
	err := r.db.GetContext(ctx, &link, query, code)
	if err != nil {
		// Если драйвер вернул ошибку "нет строк"
		if errors.Is(err, sql.ErrNoRows) {
			// Мы ПРЕОБРАЗУЕМ ее в нашу доменную ошибку.
			return entity.Link{}, ErrLinkNotFound
		}
		// Для всех остальных, неожиданных ошибок, мы ЗАВОРАЧИВАЕМ их, добавляя контекст.
		return entity.Link{}, fmt.Errorf("repository: GetByCode: %w", err)
	}

	return link, nil
}

// --- Save ---
func (r *LinkPostgresRepo) Save(ctx context.Context, link entity.Link) (int64, error) {
	query := "INSERT INTO links (original_url, short_code) VALUES ($1, $2) RETURNING id"

	var id int64
	err := r.db.QueryRowContext(ctx, query, link.OriginalURL, link.ShortCode).Scan(&id)
	if err != nil {
		var pgErr *pq.Error
		// Проверяем, является ли ошибка специфичной для PostgreSQL ошибкой "нарушение уникальности"
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolationCode {
			// ПРЕОБРАЗУЕМ ее в нашу доменную ошибку.
			return 0, ErrCodeAlreadyExists
		}
		// ЗАВОРАЧИВАЕМ все остальные ошибки.
		return 0, fmt.Errorf("repository: Save: %w", err)
	}

	return id, nil
}

// --- Delete ---
func (r *LinkPostgresRepo) Delete(ctx context.Context, code string) error {
	query := "DELETE FROM links WHERE short_code = $1"

	res, err := r.db.ExecContext(ctx, query, code)
	if err != nil {
		// ЗАВОРАЧИВАЕМ ошибку, если запрос не удался.
		return fmt.Errorf("repository: Delete: %w", err)
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		// Если ничего не удалили, значит, такой записи и не было.
		// Это бизнес-правило, поэтому возвращаем нашу доменную ошибку.
		return ErrLinkNotFound
	}

	return nil
}
