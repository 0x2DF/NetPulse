package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"netpulse/internal/domain"
	"netpulse/internal/storage"

	"github.com/google/uuid"
)

const (
	defaultListLimit = 50
	maxListLimit     = 200
	minInterval      = 1
)

type EndpointRepository interface {
	Create(ctx context.Context, endpoint domain.Endpoint) error
	Get(ctx context.Context, id uuid.UUID) (domain.Endpoint, error)
	List(ctx context.Context, limit, offset int) ([]domain.Endpoint, error)
}

type Server struct {
	endpoints EndpointRepository
	mux       *http.ServeMux
}

func NewServer(endpoints EndpointRepository) *Server {
	s := &Server{
		endpoints: endpoints,
		mux:       http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("POST /api/endpoints", s.createEndpoint)
	s.mux.HandleFunc("GET /api/endpoints", s.listEndpoints)
	s.mux.HandleFunc("GET /api/endpoints/{id}", s.getEndpoint)
}

type createEndpointRequest struct {
	Name            string `json:"name"`
	URL             string `json:"url"`
	IntervalSeconds int    `json:"interval_seconds"`
	Enabled         *bool  `json:"enabled,omitempty"`
}

type endpointResponse struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	URL             string    `json:"url"`
	IntervalSeconds int       `json:"interval_seconds"`
	Enabled         bool      `json:"enabled"`
}

type listEndpointsResponse struct {
	Endpoints []endpointResponse `json:"endpoints"`
	Limit     int                `json:"limit"`
	Offset    int                `json:"offset"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (s *Server) createEndpoint(w http.ResponseWriter, r *http.Request) {
	var req createEndpointRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request body")
		return
	}

	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	endpoint := domain.Endpoint{
		ID:              uuid.New(),
		Name:            strings.TrimSpace(req.Name),
		URL:             strings.TrimSpace(req.URL),
		IntervalSeconds: req.IntervalSeconds,
		Enabled:         enabled,
	}
	if err := validateEndpoint(endpoint); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := s.endpoints.Create(r.Context(), endpoint); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create endpoint")
		return
	}

	writeJSON(w, http.StatusCreated, endpointToResponse(endpoint))
}

func (s *Server) listEndpoints(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := parsePagination(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	endpoints, err := s.endpoints.List(r.Context(), limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list endpoints")
		return
	}

	response := listEndpointsResponse{
		Endpoints: endpointSliceToResponse(endpoints),
		Limit:     limit,
		Offset:    offset,
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) getEndpoint(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "endpoint ID must be a valid UUID")
		return
	}

	endpoint, err := s.endpoints.Get(r.Context(), id)
	if errors.Is(err, storage.ErrNotFound) {
		writeError(w, http.StatusNotFound, "endpoint not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get endpoint")
		return
	}

	writeJSON(w, http.StatusOK, endpointToResponse(endpoint))
}

func validateEndpoint(endpoint domain.Endpoint) error {
	if endpoint.Name == "" {
		return errors.New("name is required")
	}
	if endpoint.URL == "" {
		return errors.New("url is required")
	}
	parsed, err := url.ParseRequestURI(endpoint.URL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return errors.New("url must be a valid absolute URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return errors.New("url scheme must be http or https")
	}
	if endpoint.IntervalSeconds < minInterval {
		return errors.New("interval_seconds must be at least 1")
	}
	return nil
}

func parsePagination(r *http.Request) (int, int, error) {
	query := r.URL.Query()
	limit, err := parseIntQuery(query.Get("limit"), defaultListLimit)
	if err != nil {
		return 0, 0, errors.New("limit must be an integer")
	}
	offset, err := parseIntQuery(query.Get("offset"), 0)
	if err != nil {
		return 0, 0, errors.New("offset must be an integer")
	}
	if limit < 1 || limit > maxListLimit {
		return 0, 0, errors.New("limit must be between 1 and 200")
	}
	if offset < 0 {
		return 0, 0, errors.New("offset must be at least 0")
	}
	return limit, offset, nil
}

func parseIntQuery(raw string, fallback int) (int, error) {
	if strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	return strconv.Atoi(raw)
}

func endpointSliceToResponse(endpoints []domain.Endpoint) []endpointResponse {
	response := make([]endpointResponse, 0, len(endpoints))
	for _, endpoint := range endpoints {
		response = append(response, endpointToResponse(endpoint))
	}
	return response
}

func endpointToResponse(endpoint domain.Endpoint) endpointResponse {
	return endpointResponse{
		ID:              endpoint.ID,
		Name:            endpoint.Name,
		URL:             endpoint.URL,
		IntervalSeconds: endpoint.IntervalSeconds,
		Enabled:         endpoint.Enabled,
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}
