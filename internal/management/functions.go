package management

import (
	"context"
	"errors"
	"fmt"

	"github.com/naren-chakraview/dim/internal/pgstore"
)

// FunctionUsage returns the usage counters of every stored version of a function. The counters are
// metadata: calls, successes and model calls avoided. No record or tenant data is read.
func (s *Service) FunctionUsage(ctx context.Context, name string) ([]pgstore.Usage, error) {
	if err := s.allowRole(FunctionsReadRole); err != nil {
		return nil, err
	}
	if name == "" {
		return nil, &ValidationError{Msg: "a function name is required"}
	}
	if s.store == nil {
		return nil, errNoDatabase
	}
	rows, err := s.store.UsageByName(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("function usage: %w", err)
	}
	return rows, nil
}

// ReportAvoidedModelCalls records that the harness skipped count model calls for a successful call of
// a stored module, under correlationID. It needs usage:report. The store refuses a report with no
// successful call behind it, and a different count for a correlation ID already reported on.
func (s *Service) ReportAvoidedModelCalls(ctx context.Context, name, moduleHash, correlationID string, count int64) (string, error) {
	if err := s.allowRole(ReportRole); err != nil {
		return "", err
	}
	if name == "" || moduleHash == "" || correlationID == "" {
		return "", &ValidationError{Msg: "name, module_hash and correlation_id are required"}
	}
	if count < 1 {
		return "", &ValidationError{Msg: "count must be at least 1"}
	}
	if s.store == nil {
		return "", errNoDatabase
	}
	status, err := s.store.ReportAvoided(ctx, moduleHash, correlationID, count)
	if errors.Is(err, pgstore.ErrNoSuccessfulCall) || errors.Is(err, pgstore.ErrReportConflict) {
		return "", &ValidationError{Msg: err.Error()}
	}
	if err != nil {
		return "", fmt.Errorf("report avoided model calls: %w", err)
	}
	return status, nil
}
