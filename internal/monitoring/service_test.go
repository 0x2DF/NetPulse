package monitoring

import (
	"context"
	"errors"
	"testing"
	"time"

	"netpulse/internal/domain"

	"github.com/google/uuid"
)

func TestServicePersistsCheckResult(t *testing.T) {
	endpoint := domain.Endpoint{ID: uuid.New(), URL: "https://example.com"}
	expected := domain.CheckResult{
		EndpointID: endpoint.ID,
		CheckedAt:  time.Now().UTC(),
		Success:    true,
	}
	repo := &fakeCheckResultRepository{}
	service := NewService(fakeChecker{result: expected}, repo)

	result, err := service.CheckEndpoint(context.Background(), endpoint)
	if err != nil {
		t.Fatalf("CheckEndpoint() returned error: %v", err)
	}
	if result.EndpointID != expected.EndpointID || !result.Success {
		t.Fatalf("CheckEndpoint() result = %+v, want %+v", result, expected)
	}
	if repo.created == nil {
		t.Fatal("repository Create() was not called")
	}
	if repo.created.ID == 0 {
		t.Fatal("persisted result ID was not populated by repository")
	}
}

func TestServiceReturnsPersistenceError(t *testing.T) {
	persistErr := errors.New("persist failed")
	service := NewService(fakeChecker{result: domain.CheckResult{Success: true}}, &fakeCheckResultRepository{err: persistErr})

	_, err := service.CheckEndpoint(context.Background(), domain.Endpoint{ID: uuid.New()})
	if !errors.Is(err, persistErr) {
		t.Fatalf("CheckEndpoint() error = %v, want %v", err, persistErr)
	}
}

type fakeChecker struct {
	result domain.CheckResult
}

func (c fakeChecker) Check(_ context.Context, _ domain.Endpoint) domain.CheckResult {
	return c.result
}

type fakeCheckResultRepository struct {
	created *domain.CheckResult
	err     error
}

func (r *fakeCheckResultRepository) Create(_ context.Context, result *domain.CheckResult) error {
	r.created = result
	result.ID = 42
	return r.err
}
