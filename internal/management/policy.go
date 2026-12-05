package management

import (
	"fmt"

	"github.com/naren-chakraview/dim/internal/authz"
)

// RecordsReadRole is the role that lets the management credential read kept records. Reads use the
// same role rule as the RBAC authorize step (authz.HasAnyRole), and fail closed: a credential that
// holds no role, or not this one, reads nothing.
const RecordsReadRole = "records:read"

// FunctionsReadRole lets the management credential read function usage counters.
const FunctionsReadRole = "functions:read"

// ReportRole lets the management credential report model calls the harness skipped.
const ReportRole = "usage:report"

// DeniedError is a read refused by policy. It is not a database or validation failure, so a caller
// can tell "not granted" from "no records".
type DeniedError struct{ Msg string }

func (e *DeniedError) Error() string { return e.Msg }

// allowRead is checked before any read touches the store, so an ungranted caller learns nothing
// about the database's state.
func (s *Service) allowRead() error {
	return s.allowRole(RecordsReadRole)
}

// allowRole refuses a read unless the credential holds role.
func (s *Service) allowRole(role string) error {
	if authz.HasAnyRole(s.roles, []string{role}) {
		return nil
	}
	return &DeniedError{Msg: fmt.Sprintf("read denied: the management credential does not hold %s; grant it with DIM_MANAGEMENT_ROLES", role)}
}
