package domain

import "github.com/google/uuid"

type Endpoint struct {
	ID              uuid.UUID
	Name            string
	URL             string
	IntervalSeconds int
	Enabled         bool
}
