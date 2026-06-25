package storage

import (
	"context"
	"errors"

	"netpulse/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresEndpointRepository struct {
	db *pgxpool.Pool
}

func NewEndpointRepository(db *pgxpool.Pool) *PostgresEndpointRepository {
	return &PostgresEndpointRepository{db: db}
}

func (r *PostgresEndpointRepository) Create(ctx context.Context, endpoint domain.Endpoint) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO endpoints (id, name, url, interval_seconds, enabled)
		VALUES ($1, $2, $3, $4, $5)
	`, endpoint.ID, endpoint.Name, endpoint.URL, endpoint.IntervalSeconds, endpoint.Enabled)
	return err
}

func (r *PostgresEndpointRepository) Get(ctx context.Context, id uuid.UUID) (domain.Endpoint, error) {
	var endpoint domain.Endpoint
	err := r.db.QueryRow(ctx, `
		SELECT id, name, url, interval_seconds, enabled
		FROM endpoints
		WHERE id = $1
	`, id).Scan(&endpoint.ID, &endpoint.Name, &endpoint.URL, &endpoint.IntervalSeconds, &endpoint.Enabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Endpoint{}, ErrNotFound
	}
	if err != nil {
		return domain.Endpoint{}, err
	}
	return endpoint, nil
}

func (r *PostgresEndpointRepository) List(ctx context.Context, limit, offset int) ([]domain.Endpoint, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, url, interval_seconds, enabled
		FROM endpoints
		ORDER BY name, id
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var endpoints []domain.Endpoint
	for rows.Next() {
		var endpoint domain.Endpoint
		if err := rows.Scan(&endpoint.ID, &endpoint.Name, &endpoint.URL, &endpoint.IntervalSeconds, &endpoint.Enabled); err != nil {
			return nil, err
		}
		endpoints = append(endpoints, endpoint)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return endpoints, nil
}
