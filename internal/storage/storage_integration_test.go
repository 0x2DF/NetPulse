package storage

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"netpulse/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultTestDatabaseURL = "postgres://netpulse:netpulse@localhost:5432/netpulse?sslmode=disable"

func TestMigrationsUpAndDown(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	migrationsPath := migrationsPath(t)
	if err := MigrateUp(db, migrationsPath); err != nil {
		t.Fatalf("MigrateUp() returned error: %v", err)
	}

	var exists bool
	if err := db.QueryRow(context.Background(), "SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'endpoints')").Scan(&exists); err != nil {
		t.Fatalf("failed to inspect migrated schema: %v", err)
	}
	if !exists {
		t.Fatal("endpoints table does not exist after migration")
	}

	if err := MigrateDown(db, migrationsPath); err != nil {
		t.Fatalf("MigrateDown() returned error: %v", err)
	}
}

func TestEndpointRepository(t *testing.T) {
	db := migratedTestDB(t)
	repo := NewEndpointRepository(db)
	ctx := context.Background()

	endpoint := domain.Endpoint{
		ID:              uuid.New(),
		Name:            "Example",
		URL:             "https://example.com",
		IntervalSeconds: 60,
		Enabled:         true,
	}

	if err := repo.Create(ctx, endpoint); err != nil {
		t.Fatalf("Create() returned error: %v", err)
	}

	got, err := repo.Get(ctx, endpoint.ID)
	if err != nil {
		t.Fatalf("Get() returned error: %v", err)
	}
	if got != endpoint {
		t.Fatalf("Get() = %+v, want %+v", got, endpoint)
	}

	endpoints, err := repo.List(ctx, 10, 0)
	if err != nil {
		t.Fatalf("List() returned error: %v", err)
	}
	if len(endpoints) != 1 || endpoints[0] != endpoint {
		t.Fatalf("List() = %+v, want one endpoint %+v", endpoints, endpoint)
	}

	endpoints, err = repo.List(ctx, 1, 1)
	if err != nil {
		t.Fatalf("List() with offset returned error: %v", err)
	}
	if len(endpoints) != 0 {
		t.Fatalf("List() with offset = %+v, want none", endpoints)
	}

	_, err = repo.Get(ctx, uuid.New())
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get() missing endpoint error = %v, want ErrNotFound", err)
	}
}

func TestCheckResultRepository(t *testing.T) {
	db := migratedTestDB(t)
	ctx := context.Background()
	endpoint := createTestEndpoint(t, db)
	repo := NewCheckResultRepository(db)
	latencyMS := 123
	statusCode := 200
	older := time.Now().UTC().Add(-time.Minute)
	newer := time.Now().UTC()

	first := domain.CheckResult{
		EndpointID: endpoint.ID,
		CheckedAt:  older,
		LatencyMS:  &latencyMS,
		StatusCode: &statusCode,
		Success:    true,
	}
	second := domain.CheckResult{
		EndpointID: endpoint.ID,
		CheckedAt:  newer,
		Success:    false,
	}

	if err := repo.Create(ctx, &first); err != nil {
		t.Fatalf("Create(first) returned error: %v", err)
	}
	if err := repo.Create(ctx, &second); err != nil {
		t.Fatalf("Create(second) returned error: %v", err)
	}
	if first.ID == 0 || second.ID == 0 {
		t.Fatalf("Create() did not populate result IDs: first=%d second=%d", first.ID, second.ID)
	}

	results, err := repo.ListByEndpoint(ctx, endpoint.ID, 10, 0)
	if err != nil {
		t.Fatalf("ListByEndpoint() returned error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("ListByEndpoint() returned %d results, want 2", len(results))
	}
	if results[0].ID != second.ID || results[1].ID != first.ID {
		t.Fatalf("ListByEndpoint() did not return newest first: %+v", results)
	}
	if results[1].LatencyMS == nil || *results[1].LatencyMS != latencyMS {
		t.Fatalf("ListByEndpoint() did not preserve latency: %+v", results[1])
	}
}

func TestAlertRepository(t *testing.T) {
	db := migratedTestDB(t)
	ctx := context.Background()
	endpoint := createTestEndpoint(t, db)
	repo := NewAlertRepository(db)
	activeAlert := domain.Alert{
		ID:         uuid.New(),
		EndpointID: endpoint.ID,
		State:      domain.AlertStateActive,
		CreatedAt:  time.Now().UTC(),
	}

	if err := repo.Create(ctx, activeAlert); err != nil {
		t.Fatalf("Create() returned error: %v", err)
	}

	alerts, err := repo.ListActive(ctx)
	if err != nil {
		t.Fatalf("ListActive() returned error: %v", err)
	}
	if len(alerts) != 1 || alerts[0].ID != activeAlert.ID {
		t.Fatalf("ListActive() = %+v, want active alert %s", alerts, activeAlert.ID)
	}

	resolvedAt := time.Now().UTC()
	if err := repo.Resolve(ctx, activeAlert.ID, resolvedAt); err != nil {
		t.Fatalf("Resolve() returned error: %v", err)
	}

	alerts, err = repo.ListActive(ctx)
	if err != nil {
		t.Fatalf("ListActive() after resolve returned error: %v", err)
	}
	if len(alerts) != 0 {
		t.Fatalf("ListActive() after resolve = %+v, want none", alerts)
	}

	if err := repo.Resolve(ctx, uuid.New(), resolvedAt); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Resolve() missing alert error = %v, want ErrNotFound", err)
	}
}

func migratedTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	db := openTestDB(t)
	t.Cleanup(db.Close)

	if err := MigrateUp(db, migrationsPath(t)); err != nil {
		t.Fatalf("MigrateUp() returned error: %v", err)
	}
	t.Cleanup(func() {
		if err := MigrateDown(db, migrationsPath(t)); err != nil {
			t.Fatalf("MigrateDown() returned error: %v", err)
		}
	})

	return db
}

func openTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	databaseURL := os.Getenv("NETPULSE_TEST_DATABASE_URL")
	if databaseURL == "" {
		databaseURL = os.Getenv("NETPULSE_DATABASE_URL")
	}
	if databaseURL == "" {
		databaseURL = defaultTestDatabaseURL
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := Open(ctx, databaseURL)
	if err != nil {
		t.Skipf("PostgreSQL is not available for integration tests: %v", err)
	}
	return db
}

func createTestEndpoint(t *testing.T, db *pgxpool.Pool) domain.Endpoint {
	t.Helper()

	endpoint := domain.Endpoint{
		ID:              uuid.New(),
		Name:            "Example",
		URL:             "https://example.com",
		IntervalSeconds: 60,
		Enabled:         true,
	}
	if err := NewEndpointRepository(db).Create(context.Background(), endpoint); err != nil {
		t.Fatalf("failed to create test endpoint: %v", err)
	}
	return endpoint
}

func migrationsPath(t *testing.T) string {
	t.Helper()

	path, err := filepath.Abs("migrations")
	if err != nil {
		t.Fatalf("failed to resolve migrations path: %v", err)
	}
	return path
}
