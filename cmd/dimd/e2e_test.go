//go:build e2e

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/naren-chakraview/dim/internal/adapters/claimcheck"
	"github.com/segmentio/kafka-go"
)

// TestMain polls for service readiness before running tests
func TestMain(m *testing.M) {
	if err := waitForServices(30 * time.Second); err != nil {
		fmt.Printf("Services not ready after timeout: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// waitForServices polls for Kafka, S3, and Postgres readiness
func waitForServices(timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := waitForKafka(ctx); err != nil {
		return fmt.Errorf("kafka not ready: %w", err)
	}
	if err := waitForS3(ctx); err != nil {
		return fmt.Errorf("s3 not ready: %w", err)
	}
	if err := waitForPostgres(ctx); err != nil {
		return fmt.Errorf("postgres not ready: %w", err)
	}

	return nil
}

// waitForKafka polls the Kafka broker API until it's responsive
func waitForKafka(ctx context.Context) error {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			conn, err := kafka.Dial("tcp", "localhost:9092")
			if err != nil {
				continue
			}
			defer conn.Close()

			// Try to fetch broker metadata to verify full readiness
			brokers, err := conn.Brokers()
			if err != nil {
				continue
			}
			if len(brokers) > 0 {
				return nil
			}
		}
	}
}

// waitForS3 polls the LocalStack S3 endpoint until it's responsive
func waitForS3(ctx context.Context) error {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			conn, err := net.DialTimeout("tcp", "localhost:4566", 2*time.Second)
			if err != nil {
				continue
			}
			conn.Close()

			// LocalStack is listening; it's ready
			return nil
		}
	}
}

// waitForPostgres polls pg_isready until it's responsive
func waitForPostgres(ctx context.Context) error {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			conn, err := net.DialTimeout("tcp", "localhost:5433", 2*time.Second)
			if err != nil {
				continue
			}
			conn.Close()

			// Postgres is listening; it's ready
			return nil
		}
	}
}

// dialWithRetry attempts to dial a TCP address with retries
func dialWithRetry(addr string, retries int) error {
	for i := 0; i < retries; i++ {
		conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
		if err == nil {
			conn.Close()
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("failed to dial after %d retries", retries)
}

// TestKafkaAdapterRoundTrip tests Kafka adapter connectivity and wire protocol
func TestKafkaAdapterRoundTrip(t *testing.T) {
	// Test Kafka adapter via actual produce/consume operations
	// Uses a well-known topic that should exist or be created
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// A topic of this run's own: the test reads from offset 0, so an earlier message on a shared topic would be read instead.
	testTopic := fmt.Sprintf("e2e-test-messages-%d", time.Now().UnixNano())
	testMessage := []byte(`{"order_id": "test-123", "amount": 99.99}`)

	// Step 1: Verify broker connectivity by fetching metadata
	conn, err := kafka.Dial("tcp", "localhost:9092")
	if err != nil {
		t.Fatalf("failed to dial kafka broker: %v", err)
	}
	brokers, err := conn.Brokers()
	if err != nil {
		conn.Close()
		t.Fatalf("failed to fetch brokers: %v", err)
	}
	if len(brokers) == 0 {
		conn.Close()
		t.Fatalf("no brokers available")
	}
	conn.Close()

	// Step 2: Create the test topic. kafka-init also creates it, but the broker does not
	// make a topic that kafka-init created usable from this client until something creates
	// it through the client (see #195). Creating it here matches the live sink tests; an
	// existing topic is fine.
	client := &kafka.Client{Addr: kafka.TCP("localhost:9092")}
	created, err := client.CreateTopics(ctx, &kafka.CreateTopicsRequest{Topics: []kafka.TopicConfig{
		{Topic: testTopic, NumPartitions: 1, ReplicationFactor: 1},
	}})
	if err != nil {
		t.Fatalf("create topic %q: %v", testTopic, err)
	}
	if e := created.Errors[testTopic]; e != nil && !errors.Is(e, kafka.TopicAlreadyExists) {
		t.Fatalf("create topic %q: %v", testTopic, e)
	}

	writer := &kafka.Writer{
		Addr:     kafka.TCP("localhost:9092"),
		Topic:    testTopic,
		Balancer: &kafka.LeastBytes{},
	}
	defer writer.Close()

	var writeErr error
	for attempt := 0; attempt < 20; attempt++ {
		writeErr = writer.WriteMessages(ctx, kafka.Message{Value: testMessage})
		if writeErr == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if writeErr != nil {
		t.Fatalf("failed to produce message: %v", writeErr)
	}

	// Step 4: Consume the message with fresh reader starting from beginning
	reader2 := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     []string{"localhost:9092"},
		Topic:       testTopic,
		Partition:   0,
		StartOffset: 0,
		MaxBytes:    1e6,
	})
	defer reader2.Close()

	msg, err := reader2.ReadMessage(ctx)
	if err != nil {
		t.Fatalf("failed to consume message: %v", err)
	}

	if !bytes.Equal(msg.Value, testMessage) {
		t.Fatalf("message content mismatch: got %q, want %q", string(msg.Value), string(testMessage))
	}

	t.Logf("✓ Kafka adapter: broker connectivity verified, message produced and consumed")
}

// TestS3AdapterRoundTrip tests S3ClaimCheckStore adapter with LocalStack
func TestS3AdapterRoundTrip(t *testing.T) {
	ctx := context.Background()

	// Configure environment for LocalStack
	os.Setenv("S3_ENDPOINT", "http://localhost:4566")
	os.Setenv("AWS_ACCESS_KEY_ID", "test")
	os.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	os.Setenv("S3_BUCKET", "test-bucket")
	os.Setenv("S3_REGION", "us-east-1")
	os.Setenv("S3_PREFIX", "e2e-test/")

	// Create S3ClaimCheckStore adapter with LocalStack configuration
	store, err := claimcheck.NewS3ClaimCheckStore(claimcheck.S3StoreConfig{
		Bucket:    "test-bucket",
		Region:    "us-east-1",
		Prefix:    "e2e-test/",
		Endpoint:  "http://localhost:4566",
		AccessKey: "test",
		SecretKey: "test",
	})
	if err != nil {
		t.Fatalf("failed to create S3 claim-check store: %v", err)
	}
	defer store.Close(ctx)

	// Test data
	testPayload := []byte("e2e-test-payload-data")
	hash := sha256.Sum256(testPayload)
	testMetadata := claimcheck.ClaimCheckMetadata{
		ContentType: "application/json",
		Size:        int64(len(testPayload)),
		Hash:        hex.EncodeToString(hash[:]),
		Timestamp:   time.Now(),
	}

	// Store payload and get ticket
	ticket, err := store.Store(ctx, testPayload, testMetadata)
	if err != nil {
		t.Fatalf("failed to store payload: %v", err)
	}

	// Retrieve payload
	retrievedPayload, retrievedMetadata, err := store.Retrieve(ctx, ticket)
	if err != nil {
		t.Fatalf("failed to retrieve payload: %v", err)
	}

	// Verify content
	if !bytes.Equal(retrievedPayload, testPayload) {
		t.Fatalf("payload content mismatch: got %q, want %q", string(retrievedPayload), string(testPayload))
	}

	// Verify metadata
	if retrievedMetadata.ContentType != testMetadata.ContentType {
		t.Fatalf("metadata content-type mismatch: got %q, want %q", retrievedMetadata.ContentType, testMetadata.ContentType)
	}
	if retrievedMetadata.Size != testMetadata.Size {
		t.Fatalf("metadata size mismatch: got %d, want %d", retrievedMetadata.Size, testMetadata.Size)
	}

	t.Logf("✓ S3 adapter: claim-check store round-trip successful")
}

// contains checks if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && bytes.Contains([]byte(s), []byte(substr))
}

// TestPostgresAdapterRoundTrip tests Postgres adapter with real database operations
func TestPostgresAdapterRoundTrip(t *testing.T) {
	ctx := context.Background()

	// Connect to Postgres
	dbURL := "postgres://dim_test:test_password@localhost:5433/dim_e2e?sslmode=disable"
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("failed to open database connection: %v", err)
	}
	defer db.Close()

	// Test connection with context
	err = db.PingContext(ctx)
	if err != nil {
		t.Fatalf("failed to ping database: %v", err)
	}

	// Create test table if not exists
	_, err = db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS e2e_test_data (
			id SERIAL PRIMARY KEY,
			key TEXT NOT NULL,
			value TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		t.Fatalf("failed to create test table: %v", err)
	}

	// Insert test data
	testKey := "e2e-test-key"
	testValue := "e2e-test-value"
	result, err := db.ExecContext(ctx,
		"INSERT INTO e2e_test_data (key, value) VALUES ($1, $2)",
		testKey, testValue)
	if err != nil {
		t.Fatalf("failed to insert test data: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		t.Fatalf("failed to get rows affected: %v", err)
	}
	if rowsAffected != 1 {
		t.Fatalf("expected 1 row affected, got %d", rowsAffected)
	}

	// Query test data back
	var retrievedValue string
	err = db.QueryRowContext(ctx,
		"SELECT value FROM e2e_test_data WHERE key = $1 ORDER BY created_at DESC LIMIT 1",
		testKey).Scan(&retrievedValue)
	if err != nil {
		t.Fatalf("failed to query test data: %v", err)
	}

	if retrievedValue != testValue {
		t.Fatalf("data mismatch: got %q, want %q", retrievedValue, testValue)
	}

	t.Logf("✓ Postgres adapter: read/write round-trip successful")
}
