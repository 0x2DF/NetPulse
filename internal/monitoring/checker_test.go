package monitoring

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"netpulse/internal/domain"

	"github.com/google/uuid"
)

func TestHTTPCheckerCapturesSuccessfulResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	endpoint := domain.Endpoint{ID: uuid.New(), URL: server.URL}
	checker := NewHTTPChecker(server.Client())

	result := checker.Check(context.Background(), endpoint)

	if result.EndpointID != endpoint.ID {
		t.Fatalf("EndpointID = %s, want %s", result.EndpointID, endpoint.ID)
	}
	if result.CheckedAt.IsZero() {
		t.Fatal("CheckedAt is zero")
	}
	if result.StatusCode == nil || *result.StatusCode != http.StatusNoContent {
		t.Fatalf("StatusCode = %v, want %d", result.StatusCode, http.StatusNoContent)
	}
	if result.LatencyMS == nil || *result.LatencyMS < 0 {
		t.Fatalf("LatencyMS = %v, want non-negative latency", result.LatencyMS)
	}
	if !result.Success {
		t.Fatal("Success = false, want true")
	}
}

func TestHTTPCheckerMarksServerErrorAsFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	result := NewHTTPChecker(server.Client()).Check(context.Background(), domain.Endpoint{
		ID:  uuid.New(),
		URL: server.URL,
	})

	if result.StatusCode == nil || *result.StatusCode != http.StatusInternalServerError {
		t.Fatalf("StatusCode = %v, want %d", result.StatusCode, http.StatusInternalServerError)
	}
	if result.Success {
		t.Fatal("Success = true, want false")
	}
}

func TestHTTPCheckerRespectsContextCancellation(t *testing.T) {
	requestStarted := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(requestStarted)
		<-release
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	defer close(release)

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()

	start := time.Now()
	result := NewHTTPChecker(server.Client()).Check(ctx, domain.Endpoint{
		ID:  uuid.New(),
		URL: server.URL,
	})
	elapsed := time.Since(start)

	select {
	case <-requestStarted:
	default:
		t.Fatal("server did not receive request")
	}
	if elapsed > time.Second {
		t.Fatalf("Check() took %s, want cancellation well under 1s", elapsed)
	}
	if result.StatusCode != nil {
		t.Fatalf("StatusCode = %v, want nil for canceled request", result.StatusCode)
	}
	if result.LatencyMS == nil {
		t.Fatal("LatencyMS is nil, want measured cancellation latency")
	}
	if result.Success {
		t.Fatal("Success = true, want false")
	}
}
