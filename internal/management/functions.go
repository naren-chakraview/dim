package management

import (
	"context"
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
