package monitoring

import (
	"context"
	"log"
	"net/http"
	"time"

	"netpulse/internal/domain"
)

type HTTPChecker struct {
	client *http.Client
	now    func() time.Time
}

func NewHTTPChecker(client *http.Client) *HTTPChecker {
	if client == nil {
		client = http.DefaultClient
	}
	return &HTTPChecker{
		client: client,
		now:    time.Now,
	}
}

func (c *HTTPChecker) Check(ctx context.Context, endpoint domain.Endpoint) domain.CheckResult {
	checkedAt := c.now().UTC()
	start := time.Now()
	result := domain.CheckResult{
		EndpointID: endpoint.ID,
		CheckedAt:  checkedAt,
		Success:    false,
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.URL, nil)
	if err != nil {
		latencyMS := elapsedMilliseconds(start)
		result.LatencyMS = &latencyMS
		return result
	}

	resp, err := c.client.Do(req)
	latencyMS := elapsedMilliseconds(start)
	result.LatencyMS = &latencyMS
	if err != nil {
		return result
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Printf("Error closing response body: %v", err)
		}
	}()

	statusCode := resp.StatusCode
	result.StatusCode = &statusCode
	result.Success = statusCode >= http.StatusOK && statusCode < http.StatusBadRequest
	return result
}

func elapsedMilliseconds(start time.Time) int {
	elapsed := time.Since(start).Milliseconds()
	if elapsed < 0 {
		return 0
	}
	return int(elapsed)
}
