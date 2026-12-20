package repository

import (
	"context"
	"fmt"
	"short_url/internal/models"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type URLRepository interface {
	CreateShortURL(ctx context.Context, url models.URL) error
	GiveInputUrlShort(ctx context.Context, shortCode string) (string, error)
	GiveUrlID(ctx context.Context, id uuid.UUID) (models.URL, error)
	GeveAllURL(ctx context.Context) ([]models.URL, error)
	SoftDeleteUrlByID(ctx context.Context, id uuid.UUID) error
}

type urlRepository struct {
	pool *pgxpool.Pool
}

func NewRepositoruURL(pool *pgxpool.Pool) *urlRepository {
	return &urlRepository{
		pool: pool,
	}
}

func (r *urlRepository) EnsureSchema(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS urls (
			id UUID PRIMARY KEY,
			short_code TEXT NOT NULL UNIQUE,
			input_url TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL,
			updated_at TIMESTAMPTZ NOT NULL,
			deleted_at TIMESTAMPTZ
		)`)
	return err
}

func (r *urlRepository) CreateShortURL(ctx context.Context, url models.URL) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO urls (id, short_code, input_url, created_at, updated_at, deleted_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		url.ID,
		url.ShortCode,
		url.InputURL,
		url.CreatedAt,
		url.UpdatedAt,
		url.DeletedAt,
	)

	if err != nil {
		return err
	}

	return nil
}

func (r *urlRepository) GiveInputUrlShort(ctx context.Context, shortCode string) (string, error) {
	var inputURL string
	err := r.pool.QueryRow(ctx, `SELECT input_url FROM urls WHERE short_code = $1 AND deleted_at IS NULL`, shortCode).Scan(&inputURL)
	if err != nil {
		return "", err
	}
	return inputURL, nil
}

func (r *urlRepository) GiveUrlID(ctx context.Context, id uuid.UUID) (models.URL, error) {
	row := r.pool.QueryRow(ctx, `SELECT id, short_code, input_url, created_at, updated_at, deleted_at FROM urls WHERE id = $1 AND deleted_at IS NULL`, id)

	var url models.URL
	err := row.Scan(&url.ID, &url.ShortCode, &url.InputURL, &url.CreatedAt, &url.UpdatedAt, &url.DeletedAt)
	if err != nil {
		return models.URL{}, err
	}
	return url, nil
}

func (r *urlRepository) GeveAllURL(ctx context.Context) ([]models.URL, error) {
	query := `SELECT id, short_code, input_url, created_at, updated_at, deleted_at FROM urls WHERE deleted_at IS NULL`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	urls, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.URL])
	if err != nil {
		return nil, err
	}
	return urls, nil
}

func (r *urlRepository) SoftDeleteUrlByID(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE urls 
		SET deleted_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL`

	res, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return fmt.Errorf("запись с id=%d не найдена или уже удалена", id)
	}
	return nil
}
