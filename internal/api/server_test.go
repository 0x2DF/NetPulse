package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"netpulse/internal/domain"
	"netpulse/internal/storage"

	"github.com/google/uuid"
)

func TestCreateEndpoint(t *testing.T) {
	repo := newFakeEndpointRepository()
	server := NewServer(repo)

	requestBody := []byte(`{"name":"Example","url":"https://example.com","interval_seconds":60}`)
	req := httptest.NewRequest(http.MethodPost, "/api/endpoints", bytes.NewReader(requestBody))
	rec := httptest.NewRecorder()

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusCreated, rec.Body.String())
	}

	var response endpointResponse
	decodeJSON(t, rec, &response)
	if response.ID == uuid.Nil {
		t.Fatal("response ID is nil")
	}
	if response.Name != "Example" || response.URL != "https://example.com" || response.IntervalSeconds != 60 || !response.Enabled {
		t.Fatalf("response = %+v, want created endpoint", response)
	}
	if len(repo.endpoints) != 1 || repo.endpoints[response.ID].Name != "Example" {
		t.Fatalf("repository endpoints = %+v, want created endpoint", repo.endpoints)
	}
}

func TestCreateEndpointValidation(t *testing.T) {
	server := NewServer(newFakeEndpointRepository())

	req := httptest.NewRequest(http.MethodPost, "/api/endpoints", bytes.NewReader([]byte(`{"name":"","url":"ftp://example.com","interval_seconds":0}`)))
	rec := httptest.NewRecorder()

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestListEndpointsUsesPagination(t *testing.T) {
	repo := newFakeEndpointRepository()
	first := domain.Endpoint{ID: uuid.New(), Name: "A", URL: "https://a.example", IntervalSeconds: 30, Enabled: true}
	second := domain.Endpoint{ID: uuid.New(), Name: "B", URL: "https://b.example", IntervalSeconds: 60, Enabled: true}
	repo.seed(first, second)
	server := NewServer(repo)

	req := httptest.NewRequest(http.MethodGet, "/api/endpoints?limit=1&offset=1", nil)
	rec := httptest.NewRecorder()

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var response listEndpointsResponse
	decodeJSON(t, rec, &response)
	if response.Limit != 1 || response.Offset != 1 {
		t.Fatalf("pagination = limit %d offset %d, want 1/1", response.Limit, response.Offset)
	}
	if len(response.Endpoints) != 1 || response.Endpoints[0].ID != second.ID {
		t.Fatalf("endpoints = %+v, want second endpoint", response.Endpoints)
	}
	if repo.lastLimit != 1 || repo.lastOffset != 1 {
		t.Fatalf("repo pagination = limit %d offset %d, want 1/1", repo.lastLimit, repo.lastOffset)
	}
}

func TestListEndpointsRejectsInvalidPagination(t *testing.T) {
	server := NewServer(newFakeEndpointRepository())

	req := httptest.NewRequest(http.MethodGet, "/api/endpoints?limit=0", nil)
	rec := httptest.NewRecorder()

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestGetEndpoint(t *testing.T) {
	repo := newFakeEndpointRepository()
	endpoint := domain.Endpoint{ID: uuid.New(), Name: "Example", URL: "https://example.com", IntervalSeconds: 60, Enabled: true}
	repo.seed(endpoint)
	server := NewServer(repo)

	req := httptest.NewRequest(http.MethodGet, "/api/endpoints/"+endpoint.ID.String(), nil)
	rec := httptest.NewRecorder()

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var response endpointResponse
	decodeJSON(t, rec, &response)
	if response.ID != endpoint.ID {
		t.Fatalf("response ID = %s, want %s", response.ID, endpoint.ID)
	}
}

func TestGetEndpointNotFound(t *testing.T) {
	server := NewServer(newFakeEndpointRepository())

	req := httptest.NewRequest(http.MethodGet, "/api/endpoints/"+uuid.NewString(), nil)
	rec := httptest.NewRecorder()

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

type fakeEndpointRepository struct {
	endpoints  map[uuid.UUID]domain.Endpoint
	order      []uuid.UUID
	lastLimit  int
	lastOffset int
}

func newFakeEndpointRepository() *fakeEndpointRepository {
	return &fakeEndpointRepository{
		endpoints: make(map[uuid.UUID]domain.Endpoint),
	}
}

func (r *fakeEndpointRepository) Create(_ context.Context, endpoint domain.Endpoint) error {
	r.endpoints[endpoint.ID] = endpoint
	r.order = append(r.order, endpoint.ID)
	return nil
}

func (r *fakeEndpointRepository) Get(_ context.Context, id uuid.UUID) (domain.Endpoint, error) {
	endpoint, ok := r.endpoints[id]
	if !ok {
		return domain.Endpoint{}, storage.ErrNotFound
	}
	return endpoint, nil
}

func (r *fakeEndpointRepository) List(_ context.Context, limit, offset int) ([]domain.Endpoint, error) {
	r.lastLimit = limit
	r.lastOffset = offset
	if offset > len(r.order) {
		return nil, nil
	}
	end := offset + limit
	if end > len(r.order) {
		end = len(r.order)
	}
	endpoints := make([]domain.Endpoint, 0, end-offset)
	for _, id := range r.order[offset:end] {
		endpoints = append(endpoints, r.endpoints[id])
	}
	return endpoints, nil
}

func (r *fakeEndpointRepository) seed(endpoints ...domain.Endpoint) {
	for _, endpoint := range endpoints {
		if err := r.Create(context.Background(), endpoint); err != nil {
			panic(err)
		}
	}
}

func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder, target any) {
	t.Helper()

	if err := json.NewDecoder(rec.Body).Decode(target); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
}
