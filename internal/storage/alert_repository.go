package storage

import (
	"context"
	"time"

	"netpulse/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresAlertRepository struct {
	db *pgxpool.Pool
}

func NewAlertRepository(db *pgxpool.Pool) *PostgresAlertRepository {
	return &PostgresAlertRepository{db: db}
}

func (r *PostgresAlertRepository) Create(ctx context.Context, alert domain.Alert) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO alerts (id, endpoint_id, state, created_at, resolved_at)
		VALUES ($1, $2, $3, $4, $5)
	`, alert.ID, alert.EndpointID, alert.State, alert.CreatedAt, alert.ResolvedAt)
	return err
}

func (r *PostgresAlertRepository) Resolve(ctx context.Context, id uuid.UUID, resolvedAt time.Time) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE alerts
		SET state = $2, resolved_at = $3
		WHERE id = $1
	`, id, domain.AlertStateResolved, resolvedAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresAlertRepository) ListActive(ctx context.Context) ([]domain.Alert, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, endpoint_id, state, created_at, resolved_at
		FROM alerts
		WHERE state = $1
		ORDER BY created_at DESC, id
	`, domain.AlertStateActive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []domain.Alert
	for rows.Next() {
		var alert domain.Alert
		if err := rows.Scan(&alert.ID, &alert.EndpointID, &alert.State, &alert.CreatedAt, &alert.ResolvedAt); err != nil {
			return nil, err
		}
		alerts = append(alerts, alert)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return alerts, nil
}
