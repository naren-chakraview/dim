package registry

import (
	"context"
	"encoding/json"

	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/internal/sandbox"
)

// DefaultGrantHeader is the message header that carries a run's grant when a function step does not
// name another.
const DefaultGrantHeader = "dim-grant"

// Runtime is the instance's function runtime. Pins come from the instance database and calls run in
// the sandbox.
type Runtime struct {
	St     *pgstore.Store
	Eng    *sandbox.Engine
	Header string // grant header; "" means DefaultGrantHeader
}

// Pin returns the module hash route pins for name.
func (r Runtime) Pin(ctx context.Context, route, name string) (string, error) {
	return r.St.ResolvePin(ctx, route, name)
}

// Invoke runs one call in the sandbox.
func (r Runtime) Invoke(ctx context.Context, call sandbox.Call) (json.RawMessage, error) {
	return r.Eng.Invoke(ctx, call)
}

// RecordCall counts one call of a module in the instance database.
func (r Runtime) RecordCall(ctx context.Context, name, moduleHash string, ok bool) error {
	return r.St.RecordCall(ctx, name, moduleHash, ok)
}

// RecordSuccess notes a successful call for its correlation ID.
func (r Runtime) RecordSuccess(ctx context.Context, moduleHash, correlationID string) error {
	return r.St.RecordSuccess(ctx, moduleHash, correlationID)
}

// GrantHeader names the message header that carries a run's grant.
func (r Runtime) GrantHeader() string {
	if r.Header == "" {
		return DefaultGrantHeader
	}
	return r.Header
}
