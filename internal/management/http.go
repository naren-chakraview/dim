package management

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/internal/secrets"
)

// maxBody bounds a request body. A route document is a few kilobytes.
const maxBody = 1 << 20

// TokenFunc returns the instance's management credential. It is read on every request, so a
// rotated secret takes effect without a restart. An error or an empty value denies everything.
type TokenFunc func(ctx context.Context) (string, error)

// SecretToken returns a TokenFunc that resolves the named secret in domain through the instance's
// secret resolver. The domain is required: a secret is only read in the domain it belongs to.
func SecretToken(r *secrets.Resolver, domain, name string) TokenFunc {
	return func(ctx context.Context) (string, error) {
		return secrets.ResolveScoped(r, domain, "${SECRET:"+name+"}")
	}
}

// Handler serves the management API. REST and MCP sit behind the same bearer check: there is no
// unauthenticated path and no weaker one for internal callers.
func Handler(svc *Service, token TokenFunc) http.Handler {
	h := &api{svc: svc}
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /v1/connections/{name}", h.putConnection)
	mux.HandleFunc("POST /v1/connections/{name}/disable", h.disableConnection)
	mux.HandleFunc("PUT /v1/routes/{name}", h.putRoute)
	mux.HandleFunc("POST /v1/routes/{name}/disable", h.disableRoute)
	mux.HandleFunc("POST /v1/records/aggregate", h.recordRequest(svc.AggregateRecords))
	mux.HandleFunc("POST /v1/records/query", h.recordRequest(svc.QueryRecords))
	mux.HandleFunc("POST /mcp", h.mcp)
	mux.HandleFunc("POST /a2a", h.a2a)
	mux.HandleFunc("GET /.well-known/agent-card.json", h.agentCard)
	return requireToken(token, mux)
}

// requireToken admits a request only when its bearer token equals the instance credential.
// A missing credential is a server failure (503), not a pass.
func requireToken(token TokenFunc, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		want, err := token(r.Context())
		if err != nil || want == "" {
			writeErr(w, http.StatusServiceUnavailable, "unavailable", "management credential is not available")
			return
		}
		got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="dim-management"`)
			writeErr(w, http.StatusUnauthorized, "unauthorized", "a valid bearer token is required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

type api struct{ svc *Service }

type connectionBody struct {
	Kind     string          `json:"kind"`
	Settings json.RawMessage `json:"settings"`
}

func (a *api) putConnection(w http.ResponseWriter, r *http.Request) {
	var body connectionBody
	if err := readJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	name := r.PathValue("name")
	if err := a.svc.PutConnection(r.Context(), name, body.Kind, body.Settings); err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"name": name, "kind": body.Kind, "disabled": false})
}

func (a *api) disableConnection(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if err := a.svc.DisableConnection(r.Context(), name); err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"name": name, "disabled": true})
}

func (a *api) putRoute(w http.ResponseWriter, r *http.Request) {
	doc, err := readBody(r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	name := r.PathValue("name")
	rec, warnings, err := a.svc.PutRoute(r.Context(), name, doc)
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, routeResult(rec, warnings))
}

func (a *api) disableRoute(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if err := a.svc.DisableRoute(r.Context(), name); err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"name": name, "state": "disabled"})
}

// recordRequest serves an operation that takes and gives a JSON object.
func (a *api) recordRequest(op func(context.Context, []byte) (map[string]any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := readBody(r)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "bad_request", err.Error())
			return
		}
		out, err := op(r.Context(), body)
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func routeJSON(rec pgstore.RouteRecord) map[string]any {
	return map[string]any{"name": rec.Name, "version": rec.Version, "version_hash": rec.VersionHash, "state": rec.State}
}

// routeResult is the answer to a route write: the stored route and the warnings its document earned.
// The warnings are always a list, so a caller can read it without a nil check.
func routeResult(rec pgstore.RouteRecord, warnings []string) map[string]any {
	out := routeJSON(rec)
	if warnings == nil {
		warnings = []string{}
	}
	out["warnings"] = warnings
	return out
}

func readBody(r *http.Request) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxBody {
		return nil, errors.New("request body is larger than 1 MiB")
	}
	return b, nil
}

func readJSON(r *http.Request, v any) error {
	b, err := readBody(r)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return errors.New("body must be a JSON object")
	}
	return nil
}

// writeFailure maps a service error to a status. A validation refusal carries the same text the
// file path gives; a missing route or connection is 404; a read the credential has no role for is 403.
// Anything else is a server failure whose detail is not sent to the caller.
func writeFailure(w http.ResponseWriter, err error) {
	var denied *DeniedError
	var badRecord *pgstore.BadRecordError
	switch {
	case errors.As(err, &denied):
		writeErr(w, http.StatusForbidden, "denied", err.Error())
	case errors.As(err, &badRecord):
		writeErr(w, http.StatusConflict, "record_does_not_fit", err.Error())
	case errors.Is(err, pgstore.ErrTimeLimit):
		writeErr(w, http.StatusGatewayTimeout, "time_limit", err.Error())
	case errors.Is(err, errNoDatabase):
		writeErr(w, http.StatusServiceUnavailable, "unavailable", err.Error())
	case IsValidation(err):
		writeErr(w, http.StatusUnprocessableEntity, "validation_failed", err.Error())
	case errors.Is(err, pgstore.ErrNotFound):
		writeErr(w, http.StatusNotFound, "not_found", "not found")
	default:
		writeErr(w, http.StatusInternalServerError, "internal", "the instance database rejected the operation")
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{"error": msg, "code": code})
}
