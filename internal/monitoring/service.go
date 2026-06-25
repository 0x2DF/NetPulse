package monitoring

import (
	"context"

	"netpulse/internal/domain"
)

type Checker interface {
	Check(ctx context.Context, endpoint domain.Endpoint) domain.CheckResult
}

type CheckResultRepository interface {
	Create(ctx context.Context, result *domain.CheckResult) error
}

type Service struct {
	checker Checker
	results CheckResultRepository
}

func NewService(checker Checker, results CheckResultRepository) *Service {
	return &Service{
		checker: checker,
		results: results,
	}
}

func (s *Service) CheckEndpoint(ctx context.Context, endpoint domain.Endpoint) (domain.CheckResult, error) {
	result := s.checker.Check(ctx, endpoint)
	if err := s.results.Create(ctx, &result); err != nil {
		return result, err
	}
	return result, nil
}
