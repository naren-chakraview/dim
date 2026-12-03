package factory

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/secrets"
)

// The instance credential is a secret reference, and the broker token is requested with it.
// Both are the route domain's, so one route cannot use another domain's credential.
func TestBrokerSinkTokenEndToEnd(t *testing.T) {
	var mu sync.Mutex
	var brokerAuth []string
	broker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		brokerAuth = append(brokerAuth, r.Header.Get("Authorization"))
		mu.Unlock()
		if r.URL.Path != "/v1/connections/xero/token" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"access_token":"broker-token-9","expires_in":3600}`))
	}))
	defer broker.Close()
	t.Setenv("DIM_BROKER_URL", broker.URL)

	var gotAuth string
	dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusAccepted)
	}))
	defer dest.Close()

	store := secrets.NewInMemoryStore()
	if err := store.Register(secrets.SecretEntry{Name: "dim-instance-credential", Value: "instance-cred-7", Domain: "billing"}); err != nil {
		t.Fatal(err)
	}
	spec := config.SinkSpec{Type: "http", URL: dest.URL, Extra: map[string]interface{}{
		"auth": map[string]interface{}{"broker": map[string]interface{}{
			"connection": "xero", "credential": "${SECRET:dim-instance-credential}",
		}},
	}}
	in := engine.NewChannel("in", 10)
	defer in.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sink, err := buildSinkAdapter(ctx, "output", spec, in, "", "billing", secrets.NewResolver(store), newDeadLetters())
	if err != nil {
		t.Fatalf("buildSinkAdapter: %v", err)
	}
	go func() { _ = sink.Start(ctx) }()
	t.Cleanup(func() { _ = sink.Stop() })

	in.Send(ctx, &engine.Message{Body: map[string]interface{}{"a": 1}, Metadata: engine.Metadata{CorrelationID: "c"}})
	waitFor(t, func() bool { return gotAuth != "" })

	if gotAuth != "Bearer broker-token-9" {
		t.Errorf("endpoint Authorization = %q, want the broker token", gotAuth)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(brokerAuth) != 1 || brokerAuth[0] != "Bearer instance-cred-7" {
		t.Errorf("broker saw Authorization %v, want the instance credential only", brokerAuth)
	}
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	for i := 0; i < 500 && !cond(); i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if !cond() {
		t.Fatal("condition not met in time")
	}
}

// A route whose credential is registered in another domain cannot get a broker token: the
// instance credential is resolved in the route's own domain, per request. No request reaches
// the broker or the destination.
func TestBrokerCredentialFromWrongDomainNeverReachesBroker(t *testing.T) {
	var brokerHits, destHits int32
	broker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&brokerHits, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer broker.Close()
	t.Setenv("DIM_BROKER_URL", broker.URL)
	dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&destHits, 1)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer dest.Close()

	store := secrets.NewInMemoryStore()
	if err := store.Register(secrets.SecretEntry{Name: "dim-instance-credential", Value: "x", Domain: "other"}); err != nil {
		t.Fatal(err)
	}
	spec := config.SinkSpec{Type: "http", URL: dest.URL, Extra: map[string]interface{}{
		"auth": map[string]interface{}{"broker": map[string]interface{}{
			"connection": "xero", "credential": "${SECRET:dim-instance-credential}",
		}},
	}}
	in := engine.NewChannel("in", 10)
	defer in.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sink, err := buildSinkAdapter(ctx, "output", spec, in, "", "billing", secrets.NewResolver(store), newDeadLetters())
	if err != nil {
		t.Fatalf("buildSinkAdapter: %v", err)
	}
	go func() { _ = sink.Start(ctx) }()
	t.Cleanup(func() { _ = sink.Stop() })
	in.Send(ctx, &engine.Message{Body: map[string]interface{}{"a": 1}, Metadata: engine.Metadata{CorrelationID: "c"}})

	time.Sleep(200 * time.Millisecond)
	if n := atomic.LoadInt32(&brokerHits); n != 0 {
		t.Errorf("broker was called %d times with a credential from another domain", n)
	}
	if n := atomic.LoadInt32(&destHits); n != 0 {
		t.Errorf("destination received %d requests without a token", n)
	}
}

// Config rules: a broker block needs a connection and a secret reference, and cannot be
// combined with a static bearer. dimd validate reports these at load.
func TestBrokerAuthConfigRules(t *testing.T) {
	cases := map[string]struct {
		auth map[string]interface{}
		want string
	}{
		"no connection": {
			map[string]interface{}{"broker": map[string]interface{}{"credential": "${SECRET:c}"}},
			"connection is required",
		},
		"literal credential": {
			map[string]interface{}{"broker": map[string]interface{}{"connection": "xero", "credential": "plain-text"}},
			"must be a ${SECRET:...} reference",
		},
		"bearer and broker": {
			map[string]interface{}{"bearer": "${SECRET:b}", "broker": map[string]interface{}{"connection": "xero", "credential": "${SECRET:c}"}},
			"not both",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			spec := config.SinkSpec{Type: "http", URL: "https://dest.example.invalid", Extra: map[string]interface{}{"auth": tc.auth}}
			err := ValidateSinkTypes(&config.RouteConfig{Sinks: map[string]config.SinkSpec{"output": spec}})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}
