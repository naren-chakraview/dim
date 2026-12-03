// Package stub is a local stand-in for the harness's token broker, for development and tests
// (M7.3). It speaks the contract internal/broker's client expects, and nothing more.
package stub

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

// Config describes the stub's world.
type Config struct {
	// InstanceCredential is the bearer credential dim presents. Any other credential gets 401.
	InstanceCredential string
	// Connections are the connection names the stub knows. Others get 404.
	Connections []string
	// Reauth lists connections whose authorization has lapsed. They get 409.
	Reauth []string
	// ExpiresIn is the lifetime of each issued token, in seconds (default 300).
	ExpiresIn int
}

// Handler returns the stub broker's HTTP handler.
func Handler(cfg Config) http.Handler {
	if cfg.ExpiresIn == 0 {
		cfg.ExpiresIn = 300
	}
	known := toSet(cfg.Connections)
	reauth := toSet(cfg.Reauth)
	var mu sync.Mutex
	issued := 0

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+cfg.InstanceCredential {
			http.Error(w, `{"error":"invalid_instance_credential"}`, http.StatusUnauthorized)
			return
		}
		rest := strings.TrimPrefix(r.URL.Path, "/v1/connections/")
		name, ok := strings.CutSuffix(rest, "/token")
		if !ok || r.Method != http.MethodPost || name == "" || strings.Contains(name, "/") {
			http.NotFound(w, r)
			return
		}
		if !known[name] {
			http.Error(w, `{"error":"unknown_connection"}`, http.StatusNotFound)
			return
		}
		if reauth[name] {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"error":"reauth_required"}`))
			return
		}
		mu.Lock()
		issued++
		n := issued
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token": fmt.Sprintf("stub-%s-%d", name, n),
			"expires_in":   cfg.ExpiresIn,
		})
	})
}

func toSet(xs []string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}
