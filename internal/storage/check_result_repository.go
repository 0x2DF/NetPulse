package storage

import (
	"context"

	"netpulse/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresCheckResultRepository struct {
	db *pgxpool.Pool
}

func NewCheckResultRepository(db *pgxpool.Pool) *PostgresCheckResultRepository {
	return &PostgresCheckResultRepository{db: db}
}

func (r *PostgresCheckResultRepository) Create(ctx context.Context, result *domain.CheckResult) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO check_results (endpoint_id, checked_at, latency_ms, status_code, success)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`, result.EndpointID, result.CheckedAt, result.LatencyMS, result.StatusCode, result.Success).Scan(&result.ID)
}

func (r *PostgresCheckResultRepository) ListByEndpoint(ctx context.Context, endpointID uuid.UUID, limit, offset int) ([]domain.CheckResult, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, endpoint_id, checked_at, latency_ms, status_code, success
		FROM check_results
		WHERE endpoint_id = $1
		ORDER BY checked_at DESC, id DESC
		LIMIT $2 OFFSET $3
	`, endpointID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []domain.CheckResult
	for rows.Next() {
		var result domain.CheckResult
		if err := rows.Scan(&result.ID, &result.EndpointID, &result.CheckedAt, &result.LatencyMS, &result.StatusCode, &result.Success); err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}
