package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/naren-chakraview/dim/internal/authz"
	"github.com/naren-chakraview/dim/internal/engine"
)

// maxInboundBodyBytes bounds one request body. The body is read whole so a signature can
// be checked over it before any parsing.
const maxInboundBodyBytes = 10 << 20

// HTTPSource is an HTTP source adapter that listens for incoming HTTP requests
// and converts them to messages that are sent to an output channel.
type HTTPSource struct {
	server       *http.Server
	outChan      *engine.Channel
	closed       chan struct{}
	listener     net.Listener
	jwtValidator *authz.JWTValidator
	requireAuth  bool
	// inbound, when set, verifies every request (see NewHTTPSourceWithInboundAuth) and
	// replaces the legacy jwtValidator path.
	inbound InboundAuth
}

// NewHTTPSourceWithInboundAuth creates an HTTP source that verifies every request with
// auth before its body is parsed. A request that fails verification gets 401 and never
// reaches the output channel. Pass NoAuth() only for a source declared auth: none.
func NewHTTPSourceWithInboundAuth(port int, path string, outChan *engine.Channel, auth InboundAuth) (*HTTPSource, error) {
	if auth == nil {
		return nil, fmt.Errorf("inbound auth is required; pass NoAuth() to accept unauthenticated requests")
	}
	src, err := NewHTTPSourceWithAuth(port, path, outChan, nil, false)
	if err != nil {
		return nil, err
	}
	src.inbound = auth
	return src, nil
}

// NewHTTPSource creates a new HTTP source adapter listening on the given port
// at the specified path, sending messages to the output channel.
//
// The adapter will listen on the specified port with the path being the endpoint
// that accepts HTTP POST requests with JSON bodies.
// JWT validation is optional; if not configured, principals will be nil.
func NewHTTPSource(port int, path string, outChan *engine.Channel) (*HTTPSource, error) {
	return NewHTTPSourceWithAuth(port, path, outChan, nil, false)
}

// NewHTTPSourceWithAuth creates an HTTP source adapter with optional JWT validation
// jwtValidator can be nil to skip JWT validation
// requireAuth determines if 401 is returned when no valid auth is present
func NewHTTPSourceWithAuth(port int, path string, outChan *engine.Channel, jwtValidator *authz.JWTValidator, requireAuth bool) (*HTTPSource, error) {
	if outChan == nil {
		return nil, fmt.Errorf("output channel cannot be nil")
	}

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, fmt.Errorf("failed to listen on port %d: %w", port, err)
	}

	src := &HTTPSource{
		outChan:      outChan,
		closed:       make(chan struct{}),
		listener:     listener,
		jwtValidator: jwtValidator,
		requireAuth:  requireAuth,
	}

	// Create the HTTP server with the handler
	mux := http.NewServeMux()
	mux.HandleFunc(path, src.handleIngest)

	src.server = &http.Server{
		Handler: mux,
	}

	return src, nil
}

// Start begins listening for HTTP requests on the configured endpoint.
// It blocks until the context is cancelled, at which point it performs
// a graceful shutdown.
func (s *HTTPSource) Start(ctx context.Context) error {
	// Start the server in a goroutine
	errChan := make(chan error, 1)
	go func() {
		// Serve using the existing listener
		if err := s.server.Serve(s.listener); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	// Wait for context cancellation or a server error
	select {
	case err := <-errChan:
		return fmt.Errorf("HTTP server error: %w", err)
	case <-ctx.Done():
		// Gracefully shutdown the server
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := s.server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("HTTP server shutdown error: %w", err)
		}
		close(s.closed)
		return ctx.Err()
	}
}

// Close closes the HTTP source listener and performs a graceful shutdown.
//
// The listener is bound in the constructor, but http.Server.Shutdown only closes
// listeners that Serve() has been given (Start). A source that was built and never
// started would otherwise keep its port bound for the life of the process, so the
// listener is closed directly as well.
func (s *HTTPSource) Close() error {
	var shutdownErr error
	if s.server != nil {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.server.Shutdown(shutdownCtx); err != nil {
			shutdownErr = fmt.Errorf("failed to shutdown HTTP server: %w", err)
		}
	}
	if s.listener != nil {
		// After Start's Shutdown the listener is already closed; that is not an error.
		if err := s.listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) && shutdownErr == nil {
			shutdownErr = fmt.Errorf("failed to close HTTP listener: %w", err)
		}
	}
	return shutdownErr
}

// handleIngest handles incoming HTTP requests at the configured path.
// It expects a JSON body, converts it to a Message with metadata,
// and sends it to the output channel.
// Route detection: X-Route header, path component, or query parameter
func (s *HTTPSource) handleIngest(w http.ResponseWriter, r *http.Request) {
	// Only accept POST and GET requests
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	// Read the raw body first: an inbound signature covers these exact bytes.
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxInboundBodyBytes))
	if err != nil {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		return
	}

	// Inbound auth runs before the body is parsed or routed.
	var inboundPrincipal *authz.Principal
	if s.inbound != nil {
		p, err := s.inbound.Verify(r, raw)
		if err != nil {
			log.Printf("[WARN] inbound auth rejected request from %s: %v", r.RemoteAddr, err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
			return
		}
		inboundPrincipal = p
	}

	// Parse the request body as JSON
	var body interface{}
	if err := json.NewDecoder(bytes.NewReader(raw)).Decode(&body); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"error": "malformed JSON"})
		return
	}

	// Detect route from HTTP request
	// Priority: X-Route header > path > query parameter
	routeName := s.detectRoute(r)

	// Extract principal from Authorization header if JWT validator is configured
	var principal *engine.Principal
	if s.inbound != nil {
		if inboundPrincipal != nil {
			principal = &engine.Principal{
				Subject: inboundPrincipal.Subject,
				Roles:   inboundPrincipal.Roles,
				Claims:  convertAttributesToClaims(inboundPrincipal.Attributes),
			}
		}
	} else if s.jwtValidator != nil {
		authHeader := r.Header.Get("Authorization")
		authzPrincipal, err := authz.ExtractPrincipalFromHeader(authHeader, s.jwtValidator)
		if err != nil {
			// Invalid token present
			w.WriteHeader(http.StatusUnauthorized)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
			return
		}
		// If no token present and auth is required, reject
		if authzPrincipal == nil && s.requireAuth {
			w.WriteHeader(http.StatusUnauthorized)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
			return
		}
		// Convert authz.Principal to engine.Principal
		if authzPrincipal != nil {
			principal = &engine.Principal{
				Subject: authzPrincipal.Subject,
				Roles:   authzPrincipal.Roles,
				Claims:  convertAttributesToClaims(authzPrincipal.Attributes),
			}
		}
	}

	// Create a message with the parsed body and set metadata
	msg := &engine.Message{
		Headers: make(map[string]interface{}),
		Body:    body,
		Metadata: engine.Metadata{
			CorrelationID: generateHTTPCorrelationID(),
			IngestedAt:    time.Now().UTC(),
			Route:         routeName, // Set from HTTP request
			RouteVersion:  "",        // Will be set by executor
			Principal:     principal, // Set from Authorization header
		},
	}

	// Send the message to the output channel
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.outChan.Send(ctx, msg); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"error": "failed to ingest message"})
		return
	}

	// Return 202 Accepted on success
	w.WriteHeader(http.StatusAccepted)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"correlation_id": msg.Metadata.CorrelationID,
		"route":          routeName,
		"status":         "accepted",
	})
}

// detectRoute extracts the route name from the HTTP request.
// Detection order:
// 1. X-Route header (explicit)
// 2. Path component: /ingest/{routeName}
// 3. Query parameter: ?route=routeName
// 4. Empty string if not found (router will need to handle)
func (s *HTTPSource) detectRoute(r *http.Request) string {
	// Check X-Route header
	if route := r.Header.Get("X-Route"); route != "" {
		return route
	}

	// Check query parameter
	if route := r.URL.Query().Get("route"); route != "" {
		return route
	}

	// Check path component: /ingest/{routeName}
	// Path format: /ingest or /ingest/{routeName} or /ingest/{routeName}/...
	path := r.URL.Path
	parts := strings.Split(path, "/")

	// Format: ["", "ingest", "routeName", ...]
	if len(parts) > 2 && parts[1] == "ingest" && parts[2] != "" {
		return parts[2]
	}

	// No route detected
	return ""
}

// generateHTTPCorrelationID generates a correlation ID for HTTP ingestion.
// Using the same strategy as the engine's generateCorrelationID
func generateHTTPCorrelationID() string {
	// Strictly increasing within this process: two requests in one microsecond get
	// different IDs. The IDs are idempotency keys, so a repeat would drop a message.
	for {
		last := lastCorrelationMicros.Load()
		next := time.Now().UTC().UnixMicro()
		if next <= last {
			next = last + 1
		}
		if lastCorrelationMicros.CompareAndSwap(last, next) {
			t := time.UnixMicro(next).UTC()
			return t.Format("20060102150405") + fmt.Sprintf("%06d", t.Nanosecond()/1000)
		}
	}
}

var lastCorrelationMicros atomic.Int64

// convertAttributesToClaims converts string attributes map to interface{} claims map
func convertAttributesToClaims(attrs map[string]string) map[string]interface{} {
	if len(attrs) == 0 {
		return nil
	}
	claims := make(map[string]interface{})
	for k, v := range attrs {
		claims[k] = v
	}
	return claims
}
