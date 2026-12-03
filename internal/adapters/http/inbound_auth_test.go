package http

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/authz"
	"github.com/naren-chakraview/dim/internal/engine"
)

// startAuthedSource runs a real HTTP source on a real listener with the given inbound
// auth, and returns its ingest URL and the channel the accepted messages arrive on.
func startAuthedSource(t *testing.T, auth InboundAuth) (string, *engine.Channel) {
	t.Helper()
	ch := engine.NewChannel("inbound-auth-test", 10)
	t.Cleanup(func() { ch.Close() })

	src, err := NewHTTPSourceWithInboundAuth(0, "/ingest", ch, auth)
	if err != nil {
		t.Fatalf("NewHTTPSourceWithInboundAuth: %v", err)
	}
	t.Cleanup(func() { src.Close() })
	port := src.listener.Addr().(*net.TCPAddr).Port

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = src.Start(ctx) }()
	time.Sleep(50 * time.Millisecond)
	return fmt.Sprintf("http://127.0.0.1:%d/ingest", port), ch
}

// postSigned sends body with headers and returns the status code.
func postSigned(t *testing.T, url string, body []byte, headers map[string]string) int {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}

// expectDelivered waits briefly for one message on ch and reports whether one arrived.
func expectDelivered(ch *engine.Channel) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	msg, err := ch.Recv(ctx)
	return err == nil && msg != nil
}

func hexHMAC(secret, payload []byte) string {
	m := hmac.New(sha256.New, secret)
	m.Write(payload)
	return hex.EncodeToString(m.Sum(nil))
}

func b64HMAC(secret, payload []byte) string {
	m := hmac.New(sha256.New, secret)
	m.Write(payload)
	return base64.StdEncoding.EncodeToString(m.Sum(nil))
}

const testBody = `{"order":{"id":1001,"total":"12.50"}}`

func TestStaticTokenRejectsMissingAndWrongAcceptsRight(t *testing.T) {
	url, ch := startAuthedSource(t, StaticTokenAuth([]byte("s3cret-token")))
	body := []byte(testBody)

	if code := postSigned(t, url, body, nil); code != http.StatusUnauthorized {
		t.Errorf("missing token: status %d, want 401", code)
	}
	if code := postSigned(t, url, body, map[string]string{"Authorization": "Bearer wrong"}); code != http.StatusUnauthorized {
		t.Errorf("wrong token: status %d, want 401", code)
	}
	if expectDelivered(ch) {
		t.Fatal("a rejected request reached the route")
	}
	if code := postSigned(t, url, body, map[string]string{"Authorization": "Bearer s3cret-token"}); code != http.StatusAccepted {
		t.Errorf("right token: status %d, want 202", code)
	}
	if !expectDelivered(ch) {
		t.Error("accepted request was not delivered")
	}
}

func TestJWTRejectsMissingBadAndAcceptsValid(t *testing.T) {
	const secret = "jwt-test-secret-for-inbound"
	url, ch := startAuthedSource(t, JWTAuth(authz.NewJWTValidatorWithSecret(secret)))
	body := []byte(testBody)

	if code := postSigned(t, url, body, nil); code != http.StatusUnauthorized {
		t.Errorf("missing JWT: status %d, want 401", code)
	}
	if code := postSigned(t, url, body, map[string]string{"Authorization": "Bearer not.a.jwt"}); code != http.StatusUnauthorized {
		t.Errorf("bad JWT: status %d, want 401", code)
	}
	tok, err := authz.CreateTestToken("user-1", []string{"ops"}, nil, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if code := postSigned(t, url, body, map[string]string{"Authorization": "Bearer " + tok}); code != http.StatusAccepted {
		t.Errorf("valid JWT: status %d, want 202", code)
	}
	if !expectDelivered(ch) {
		t.Error("valid JWT request was not delivered")
	}
}

// Generic HMAC: hex SHA-256 with a "sha256=" prefix, over "<timestamp>.<body>", with the
// timestamp in its own header. This is the shape of most custom webhook signers.
func genericHMAC(secret []byte) HMACConfig {
	return HMACConfig{
		Secret:          secret,
		Header:          "X-Signature",
		Algorithm:       "sha256",
		Encoding:        "hex",
		Prefix:          "sha256=",
		TimestampHeader: "X-Timestamp",
		Tolerance:       5 * time.Minute,
	}
}

func TestGenericHMACMissingBadStaleValid(t *testing.T) {
	secret := []byte("generic-signing-key")
	url, ch := startAuthedSource(t, mustHMAC(t, genericHMAC(secret)))
	body := []byte(testBody)
	now := strconv.FormatInt(time.Now().Unix(), 10)

	if code := postSigned(t, url, body, nil); code != http.StatusUnauthorized {
		t.Errorf("missing signature: status %d, want 401", code)
	}
	if code := postSigned(t, url, body, map[string]string{"X-Timestamp": now, "X-Signature": "sha256=" + strings.Repeat("0", 64)}); code != http.StatusUnauthorized {
		t.Errorf("bad signature: status %d, want 401", code)
	}
	if expectDelivered(ch) {
		t.Fatal("a rejected request reached the route")
	}

	// Replay: a correctly signed request whose timestamp is 10 minutes old.
	stale := strconv.FormatInt(time.Now().Add(-10*time.Minute).Unix(), 10)
	staleSig := "sha256=" + hexHMAC(secret, []byte(stale+"."+testBody))
	if code := postSigned(t, url, body, map[string]string{"X-Timestamp": stale, "X-Signature": staleSig}); code != http.StatusUnauthorized {
		t.Errorf("stale replay: status %d, want 401", code)
	}
	if expectDelivered(ch) {
		t.Fatal("a stale, correctly-signed replay reached the route")
	}

	validSig := "sha256=" + hexHMAC(secret, []byte(now+"."+testBody))
	if code := postSigned(t, url, body, map[string]string{"X-Timestamp": now, "X-Signature": validSig}); code != http.StatusAccepted {
		t.Errorf("valid signature: status %d, want 202", code)
	}
	if !expectDelivered(ch) {
		t.Error("valid signed request was not delivered")
	}
}

// The signature is over the raw bytes as sent, not over a re-encoding of the parsed JSON.
func TestHMACVerifiesRawBodyNotReencodedJSON(t *testing.T) {
	secret := []byte("raw-body-key")
	url, ch := startAuthedSource(t, mustHMAC(t, HMACConfig{
		Secret: secret, Header: "X-Signature", Algorithm: "sha256", Encoding: "hex",
	}))
	sent := []byte(`{"order":  {"id": 1001}}`) // extra spaces: a re-encoding would differ
	reencoded := []byte(`{"order":{"id":1001}}`)

	if code := postSigned(t, url, sent, map[string]string{"X-Signature": hexHMAC(secret, reencoded)}); code != http.StatusUnauthorized {
		t.Errorf("signature over re-encoded JSON: status %d, want 401", code)
	}
	if code := postSigned(t, url, sent, map[string]string{"X-Signature": hexHMAC(secret, sent)}); code != http.StatusAccepted {
		t.Errorf("signature over raw bytes: status %d, want 202", code)
	}
	if !expectDelivered(ch) {
		t.Error("raw-signed request was not delivered")
	}
}

func TestShopifyPresetMissingBadValid(t *testing.T) {
	secret := []byte("shopify-app-secret")
	url, ch := startAuthedSource(t, mustHMAC(t, ShopifyWebhookAuth(secret)))
	body := []byte(testBody)

	if code := postSigned(t, url, body, nil); code != http.StatusUnauthorized {
		t.Errorf("missing X-Shopify-Hmac-Sha256: status %d, want 401", code)
	}
	if code := postSigned(t, url, body, map[string]string{"X-Shopify-Hmac-Sha256": b64HMAC([]byte("other"), body)}); code != http.StatusUnauthorized {
		t.Errorf("bad signature: status %d, want 401", code)
	}
	if expectDelivered(ch) {
		t.Fatal("a rejected Shopify request reached the route")
	}
	if code := postSigned(t, url, body, map[string]string{"X-Shopify-Hmac-Sha256": b64HMAC(secret, body)}); code != http.StatusAccepted {
		t.Errorf("valid Shopify signature: status %d, want 202", code)
	}
	if !expectDelivered(ch) {
		t.Error("valid Shopify request was not delivered")
	}
}

func stripeHeader(ts int64, secret []byte, body []byte) string {
	tsStr := strconv.FormatInt(ts, 10)
	return fmt.Sprintf("t=%s,v1=%s", tsStr, hexHMAC(secret, []byte(tsStr+"."+string(body))))
}

func TestStripePresetMissingBadStaleValid(t *testing.T) {
	secret := []byte("whsec_test")
	url, ch := startAuthedSource(t, mustHMAC(t, StripeWebhookAuth(secret, 5*time.Minute)))
	body := []byte(testBody)
	now := time.Now().Unix()

	if code := postSigned(t, url, body, nil); code != http.StatusUnauthorized {
		t.Errorf("missing Stripe-Signature: status %d, want 401", code)
	}
	if code := postSigned(t, url, body, map[string]string{"Stripe-Signature": stripeHeader(now, []byte("other"), body)}); code != http.StatusUnauthorized {
		t.Errorf("bad signature: status %d, want 401", code)
	}
	if expectDelivered(ch) {
		t.Fatal("a rejected Stripe request reached the route")
	}

	// Replay: correctly signed, but its t= is 10 minutes old.
	if code := postSigned(t, url, body, map[string]string{"Stripe-Signature": stripeHeader(now-600, secret, body)}); code != http.StatusUnauthorized {
		t.Errorf("stale replay: status %d, want 401", code)
	}
	if expectDelivered(ch) {
		t.Fatal("a stale, correctly-signed Stripe replay reached the route")
	}

	if code := postSigned(t, url, body, map[string]string{"Stripe-Signature": stripeHeader(now, secret, body)}); code != http.StatusAccepted {
		t.Errorf("valid Stripe signature: status %d, want 202", code)
	}
	if !expectDelivered(ch) {
		t.Error("valid Stripe request was not delivered")
	}
}

func mustHMAC(t *testing.T, cfg HMACConfig) InboundAuth {
	t.Helper()
	a, err := HMACAuth(cfg)
	if err != nil {
		t.Fatalf("HMACAuth: %v", err)
	}
	return a
}
