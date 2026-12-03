package factory

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/secrets"
)

// A source that declares no auth must not be built: the factory fails closed.
func TestBuildSourceAdapterRefusesHTTPSourceWithoutAuth(t *testing.T) {
	out := engine.NewChannel("t", 1)
	defer out.Close()
	_, err := buildSourceAdapter(context.Background(), "in", config.SourceSpec{Type: "http"}, out, "payments", secrets.NewResolver(secrets.NewInMemoryStore()))
	if err == nil || !strings.Contains(err.Error(), "missing auth block") {
		t.Fatalf("err = %v, want a refusal naming the missing auth block", err)
	}
}

// A shared secret that is a secret-store reference which does not resolve fails closed.
func TestBuildSourceAdapterFailsClosedOnUnresolvedSecret(t *testing.T) {
	out := engine.NewChannel("t", 1)
	defer out.Close()
	spec := config.SourceSpec{Type: "http", Auth: map[string]interface{}{
		"preset": "stripe", "secret": "${SECRET:absent}", "tolerance": "5m",
	}}
	_, err := buildSourceAdapter(context.Background(), "in", spec, out, "payments", secrets.NewResolver(secrets.NewInMemoryStore()))
	if err == nil {
		t.Fatal("an unresolvable webhook secret built a source")
	}
}

// End to end through the factory: a Stripe-preset source declared in config, its secret
// resolved in the route's domain, served on a real listener. A signed request is
// delivered; an unsigned one and a correctly signed but stale replay are refused.
func TestHTTPSourceFromConfigEnforcesDeclaredStripeAuth(t *testing.T) {
	port := freeTCPPort(t)
	t.Setenv("DIM_HTTP_PORT", port)

	store := secrets.NewInMemoryStore()
	if err := store.Register(secrets.SecretEntry{Name: "stripe-whsec", Value: "whsec_factory", Domain: "payments"}); err != nil {
		t.Fatal(err)
	}
	resolver := secrets.NewResolver(store)

	out := engine.NewChannel("factory-auth", 10)
	defer out.Close()
	spec := config.SourceSpec{Type: "http", Auth: map[string]interface{}{
		"preset": "stripe", "secret": "${SECRET:stripe-whsec}", "tolerance": "5m",
	}}
	adapter, err := buildSourceAdapter(context.Background(), "in", spec, out, "payments", resolver)
	if err != nil {
		t.Fatalf("buildSourceAdapter: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = adapter.Start(ctx) }()
	defer adapter.Stop()

	url := "http://127.0.0.1:" + port + "/ingest"
	body := `{"event":"invoice.paid"}`
	time.Sleep(200 * time.Millisecond) // let the listener bind

	sign := func(ts int64) string {
		m := hmac.New(sha256.New, []byte("whsec_factory"))
		fmt.Fprintf(m, "%d.%s", ts, body)
		return fmt.Sprintf("t=%d,v1=%s", ts, hex.EncodeToString(m.Sum(nil)))
	}
	post := func(header string) int {
		req, _ := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if header != "" {
			req.Header.Set("Stripe-Signature", header)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("POST: %v", err)
		}
		defer resp.Body.Close()
		io.Copy(io.Discard, resp.Body)
		return resp.StatusCode
	}

	now := time.Now().Unix()
	if code := post(""); code != http.StatusUnauthorized {
		t.Errorf("unsigned: status %d, want 401", code)
	}
	if code := post(sign(now - 600)); code != http.StatusUnauthorized {
		t.Errorf("stale replay: status %d, want 401", code)
	}
	if code := post(sign(now)); code != http.StatusAccepted {
		t.Errorf("signed: status %d, want 202", code)
	}
	recvCtx, cancelRecv := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelRecv()
	msg, err := out.Recv(recvCtx)
	if err != nil || msg == nil {
		t.Fatalf("the signed request was not delivered: %v", err)
	}
	if got := strconv.Quote(fmt.Sprint(msg.Body)); !strings.Contains(got, "invoice.paid") {
		t.Errorf("delivered body = %s, want the signed payload", got)
	}
}
