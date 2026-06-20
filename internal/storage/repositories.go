package storage

import (
	"context"
	"time"

	"netpulse/internal/domain"

	"github.com/google/uuid"
)

type EndpointRepository interface {
	Create(ctx context.Context, endpoint domain.Endpoint) error
	Get(ctx context.Context, id uuid.UUID) (domain.Endpoint, error)
	List(ctx context.Context, limit, offset int) ([]domain.Endpoint, error)
}

type CheckResultRepository interface {
	Create(ctx context.Context, result *domain.CheckResult) error
	ListByEndpoint(ctx context.Context, endpointID uuid.UUID, limit, offset int) ([]domain.CheckResult, error)
}

type AlertRepository interface {
	Create(ctx context.Context, alert domain.Alert) error
	Resolve(ctx context.Context, id uuid.UUID, resolvedAt time.Time) error
	ListActive(ctx context.Context) ([]domain.Alert, error)
}
