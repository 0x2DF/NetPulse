package domain

import (
	"time"

	"github.com/google/uuid"
)

type AlertState string

const (
	AlertStateActive   AlertState = "active"
	AlertStateResolved AlertState = "resolved"
)

type Alert struct {
	ID         uuid.UUID
	EndpointID uuid.UUID
	State      AlertState
	CreatedAt  time.Time
	ResolvedAt *time.Time
}
