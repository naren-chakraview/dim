package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/naren-chakraview/dim/internal/functions"
	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/internal/sandbox"
)

// Source serves functions from the registry to the sandbox.
type Source struct{ St *pgstore.Store }

// Function returns the module and manifest stored under hash.
func (s Source) Function(ctx context.Context, hash string) (sandbox.Function, error) {
	b, err := s.St.ModuleBytes(ctx, hash)
	if err != nil {
		return sandbox.Function{}, err
	}
	v, err := s.St.VersionForModule(ctx, hash)
	if err != nil {
		return sandbox.Function{}, err
	}
	m, _, err := functions.ParseManifest(v.Manifest)
	if err != nil {
		return sandbox.Function{}, fmt.Errorf("stored manifest for %s: %w", hash, err)
	}
	return sandbox.Function{Module: b, Manifest: m}, nil
}

// Outcome is the result of one route's upgrade check.
type Outcome struct {
	Route    string
	Name     string
	Upgraded bool
	From, To string // module hashes
	Reason   string // why it did not move, when it did not
}

// AutoUpgradeAll checks every route that pins name. It is run when a new version of name is stored.
func AutoUpgradeAll(ctx context.Context, st *pgstore.Store, eng *sandbox.Engine, name string) ([]Outcome, error) {
	routes, err := st.PinnedRoutes(ctx, name)
	if err != nil {
		return nil, err
	}
	var out []Outcome
	for _, r := range routes {
		o, err := AutoUpgrade(ctx, st, eng, r, name)
		if err != nil {
			return out, err
		}
		out = append(out, o)
	}
	return out, nil
}

// AutoUpgrade moves route's pin on name to the newest patch version of the pinned minor, but only
// when every one of that version's manifest tests passes in the sandbox. Minor and major versions are
// never considered. A blocked attempt is recorded with the failing test; the pin stays where it was.
func AutoUpgrade(ctx context.Context, st *pgstore.Store, eng *sandbox.Engine, route, name string) (Outcome, error) {
	o := Outcome{Route: route, Name: name}
	pinned, err := st.ResolvePin(ctx, route, name)
	if err != nil {
		return o, err
	}
	o.From = pinned
	current, err := st.VersionForModule(ctx, pinned)
	if err != nil {
		return o, err
	}
	cur, err := functions.ParseVersion(current.Version)
	if err != nil {
		return o, err
	}

	versions, err := st.ListVersions(ctx, name)
	if err != nil {
		return o, err
	}
	var best *pgstore.FunctionVersion
	var bestV functions.Version
	for i := range versions {
		v, err := functions.ParseVersion(versions[i].Version)
		if err != nil {
			continue
		}
		if v.Major != cur.Major || v.Minor != cur.Minor || v.Patch <= cur.Patch {
			continue
		}
		if best == nil || v.Patch > bestV.Patch {
			best, bestV = &versions[i], v
		}
	}
	if best == nil {
		o.Reason = "no newer patch version"
		return o, nil
	}
	o.To = best.ModuleHash

	m, _, err := functions.ParseManifest([]byte(best.Manifest))
	if err != nil {
		return o, fmt.Errorf("stored manifest for %s@%s: %w", name, best.Version, err)
	}
	if failure := runTests(ctx, eng, route, best.ModuleHash, m); failure != "" {
		o.Reason = failure
		if err := st.RecordUpgradeAttempt(ctx, pgstore.UpgradeAttempt{
			Route: route, Name: name, FromHash: pinned, ToHash: best.ModuleHash, Outcome: "blocked", Detail: failure,
		}); err != nil {
			return o, err
		}
		return o, nil
	}

	if _, err := st.UpgradePin(ctx, route, name, best.ModuleHash); err != nil {
		return o, err
	}
	o.Upgraded = true
	if err := st.RecordUpgradeAttempt(ctx, pgstore.UpgradeAttempt{
		Route: route, Name: name, FromHash: pinned, ToHash: best.ModuleHash, Outcome: "upgraded",
		Detail: fmt.Sprintf("%s@%s: %d test(s) passed", name, best.Version, len(m.Tests)),
	}); err != nil {
		return o, err
	}
	return o, nil
}

// runTests runs each test case through the sandbox and compares the output with expected_output.
// It returns "" when every test passes, and otherwise a description of the first failure.
func runTests(ctx context.Context, eng *sandbox.Engine, domain, hash string, m *functions.Manifest) string {
	for i, tc := range m.Tests {
		out, err := eng.Invoke(ctx, sandbox.Call{Domain: domain, ModuleHash: hash, Input: tc.Input})
		if err != nil {
			return fmt.Sprintf("test %d failed to run: %v", i, err)
		}
		if !jsonEqual(out, tc.ExpectedOutput) {
			return fmt.Sprintf("test %d: output %s does not equal expected_output", i, out)
		}
	}
	return ""
}

// jsonEqual compares two JSON documents by value, so key order and whitespace do not matter.
func jsonEqual(a, b []byte) bool {
	var x, y interface{}
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	return reflect.DeepEqual(x, y)
}
