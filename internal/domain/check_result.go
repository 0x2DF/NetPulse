package domain

import (
	"time"

	"github.com/google/uuid"
)

type CheckResult struct {
	ID         int64
	EndpointID uuid.UUID
	CheckedAt  time.Time
	LatencyMS  *int
	StatusCode *int
	Success    bool
}
