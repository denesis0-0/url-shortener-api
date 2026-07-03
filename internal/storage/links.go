package storage

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

var ErrCodeAlreadyExists = errors.New("code already exists")

type Link struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	OriginalURL string    `json:"original_url"`
	IsActive    bool      `json:"is_active"`
	ClickCount  int64     `json:"click_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateLinkParams struct {
	Code        string
	OriginalURL string
}

func (p *Postgres) CreateLink(ctx context.Context, params CreateLinkParams) (Link, error) {
	query := `
		INSERT INTO links (code, original_url)
		VALUES ($1, $2)
		RETURNING id::text, code, original_url, is_active, click_count, created_at, updated_at
	`

	var link Link

	err := p.Pool.QueryRow(
		ctx,
		query,
		params.Code,
		params.OriginalURL,
	).Scan(
		&link.ID,
		&link.Code,
		&link.OriginalURL,
		&link.IsActive,
		&link.ClickCount,
		&link.CreatedAt,
		&link.UpdatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Link{}, ErrCodeAlreadyExists
		}

		return Link{}, err
	}

	return link, nil
}
