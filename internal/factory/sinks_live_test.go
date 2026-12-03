package factory

// Live sink tests. Each test runs a real route, HTTP source → executor → sink, and
// then queries the real backend for the message. Nothing here is mocked: the only
// in-process stand-in is httptest for the HTTP sink, which is a real HTTP server.
//
// They need the e2e stack: docker compose -f deploy/docker-compose.e2e.yml up -d --wait
// kafka postgres localstack rabbitmq
//
// They run only with DIM_LIVE_SINKS=1. Without it each test skips with that reason,
// so a plain `go test ./...` stays hermetic. With it, an unreachable backend fails
// the test instead of skipping it.

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	amqp091 "github.com/rabbitmq/amqp091-go"
	kafka "github.com/segmentio/kafka-go"

	"github.com/naren-chakraview/dim/internal/config"
)

const (
	liveSinksEnv   = "DIM_LIVE_SINKS"
	liveKafka      = "localhost:9092"
	livePostgres   = "postgres://dim_test:test_password@127.0.0.1:5433/dim_e2e?sslmode=disable"
	liveLocalstack = "http://127.0.0.1:4566"
	liveRabbitURL  = "amqp://guest:guest@127.0.0.1:5672/"
)

func requireLiveSinks(t *testing.T) {
	t.Helper()
	if os.Getenv(liveSinksEnv) != "1" {
		t.Skipf("live sink test skipped: set %s=1 and start deploy/docker-compose.e2e.yml (kafka, postgres, localstack, rabbitmq)", liveSinksEnv)
	}
}

// liveSuffix makes names unique per run so reruns do not see earlier data.
func liveSuffix() string {
	return strconv.FormatInt(time.Now().UnixNano()%1_000_000_000, 36)
}

func freeLocalPort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find free port: %v", err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	return port
}

// indentBlock indents a YAML fragment so it nests under a sink name.
func indentBlock(s string, n int) string {
	pad := strings.Repeat(" ", n)
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = pad + l
	}
	return strings.Join(lines, "\n")
}

// liveRoute is one running route wired to the given output and error sinks.
type liveRoute struct {
	t    *testing.T
	port int
}

// startLiveRoute builds the route through BuildMultiRoutePipelineWithTracing, the same
// entry point the daemon uses, starts it the way the daemon does, and tears it down
// when the test ends.
func startLiveRoute(t *testing.T, outputSinkYAML, errorSinkYAML string) *liveRoute {
	t.Helper()
	port := freeLocalPort(t)
	t.Setenv("DIM_HTTP_PORT", strconv.Itoa(port))

	yaml := fmt.Sprintf(`version: 1
sources:
  http-source:
    type: http
    auth: none
    url: http://localhost:%d/ingest
sinks:
  output:
%s
  errors:
%s
routes:
  live:
    from: http-source
    auth: none
    error_path:
      target: errors
    steps:
      - translate:
          expr: '{"id": body.id, "kind": body.kind, (body.kind): true}'
`, port, indentBlock(outputSinkYAML, 4), indentBlock(errorSinkYAML, 4))

	path := filepath.Join(t.TempDir(), "route.yaml")
	if err := os.WriteFile(path, []byte(yaml), 0o644); err != nil {
		t.Fatalf("write route config: %v", err)
	}
	cfg, err := config.LoadRouteConfig(path)
	if err != nil {
		t.Fatalf("load route config: %v\n%s", err, yaml)
	}
	if err := ValidateSinkTypes(cfg); err != nil {
		t.Fatalf("validate sink types: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	gens, router, sources, sinks, err := BuildMultiRoutePipelineWithTracing(ctx, cfg, nil, nil)
	if err != nil {
		cancel()
		t.Fatalf("build pipeline: %v", err)
	}
	for _, gm := range gens {
		go gm.GetActiveGeneration().Executor.Run(ctx)
	}
	for _, s := range sources {
		go s.Start(ctx)
	}
	for _, s := range sinks {
		go s.Start(ctx)
	}
	if err := router.Start(ctx); err != nil {
		cancel()
		t.Fatalf("start router: %v", err)
	}
	t.Cleanup(func() {
		cancel()
		router.Stop()
		for _, s := range sources {
			s.Stop()
		}
		for _, s := range sinks {
			s.Stop()
		}
	})
	return &liveRoute{t: t, port: port}
}

// post sends one message to the route through the real HTTP source, retrying while
// the listener comes up. It fails unless the source accepts with 202.
func (r *liveRoute) post(body string) {
	r.t.Helper()
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(15 * time.Second)
	for {
		req, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("http://127.0.0.1:%d/ingest", r.port), strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Route", "live")
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode != http.StatusAccepted {
				r.t.Fatalf("ingest status %d, want 202", resp.StatusCode)
			}
			return
		}
		if time.Now().After(deadline) {
			r.t.Fatalf("ingest never accepted: %v", err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// sendOK is a message the route's translate step accepts; it lands in the output sink.
func (r *liveRoute) sendOK(id string) {
	r.post(fmt.Sprintf(`{"id":%q,"kind":"ok"}`, id))
}

// sendBad has no kind, so the translate step fails (computed key is undefined) and the
// message takes the error path into the errors sink.
func (r *liveRoute) sendBad(id string) {
	r.post(fmt.Sprintf(`{"id":%q}`, id))
}

// waitUntil polls check until it returns true, failing after 30 seconds.
func waitUntil(t *testing.T, what string, check func() bool) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for {
		if check() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for: %s", what)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func fileContains(path, needle string) bool {
	b, err := os.ReadFile(path)
	return err == nil && strings.Contains(string(b), needle)
}

// TestLiveSinksInfrastructureReachable fails (under DIM_LIVE_SINKS=1) when a backend is
// down, so the per-sink tests cannot pass by skipping.
func TestLiveSinksInfrastructureReachable(t *testing.T) {
	requireLiveSinks(t)
	if conn, err := kafka.Dial("tcp", liveKafka); err != nil {
		t.Fatalf("kafka not reachable at %s: %v", liveKafka, err)
	} else {
		conn.Close()
	}
	db, err := sql.Open("postgres", livePostgres)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("postgres not reachable: %v", err)
	}
	if c, err := net.DialTimeout("tcp", "127.0.0.1:4566", 3*time.Second); err != nil {
		t.Fatalf("localstack not reachable: %v", err)
	} else {
		c.Close()
	}
	conn, err := amqp091.Dial(liveRabbitURL)
	if err != nil {
		t.Fatalf("rabbitmq not reachable: %v", err)
	}
	conn.Close()
}

func TestLiveSink_File(t *testing.T) {
	requireLiveSinks(t)
	dir := t.TempDir()
	out := filepath.Join(dir, "out.jsonl")
	errPath := filepath.Join(dir, "err.jsonl")
	r := startLiveRoute(t, "type: file\npath: "+out, "type: file\npath: "+errPath)

	okID, badID := "file-ok-"+liveSuffix(), "file-bad-"+liveSuffix()
	r.sendOK(okID)
	r.sendBad(badID)
	waitUntil(t, "output file contains "+okID, func() bool { return fileContains(out, okID) })
	waitUntil(t, "error file contains "+badID, func() bool { return fileContains(errPath, badID) })
}

func TestLiveSink_HTTP(t *testing.T) {
	requireLiveSinks(t)
	var mu sync.Mutex
	received := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		b, _ := io.ReadAll(req.Body)
		mu.Lock()
		received[req.URL.Path] += string(b)
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	got := func(path, needle string) bool {
		mu.Lock()
		defer mu.Unlock()
		return strings.Contains(received[path], needle)
	}

	r := startLiveRoute(t, "type: http\nurl: "+srv.URL+"/out", "type: http\nurl: "+srv.URL+"/err")
	okID, badID := "http-ok-"+liveSuffix(), "http-bad-"+liveSuffix()
	r.sendOK(okID)
	r.sendBad(badID)
	waitUntil(t, "HTTP output received "+okID, func() bool { return got("/out", okID) })
	waitUntil(t, "HTTP error sink received "+badID, func() bool { return got("/err", badID) })
}

func TestLiveSink_Kafka(t *testing.T) {
	requireLiveSinks(t)
	u := liveSuffix()
	outTopic, errTopic := "dim-live-out-"+u, "dim-live-err-"+u
	client := &kafka.Client{Addr: kafka.TCP(liveKafka)}
	if _, err := client.CreateTopics(context.Background(), &kafka.CreateTopicsRequest{Topics: []kafka.TopicConfig{
		{Topic: outTopic, NumPartitions: 1, ReplicationFactor: 1},
		{Topic: errTopic, NumPartitions: 1, ReplicationFactor: 1},
	}}); err != nil {
		t.Fatalf("create topics: %v", err)
	}

	r := startLiveRoute(t,
		fmt.Sprintf("type: kafka\nbrokers: [%q]\ntopic: %s", liveKafka, outTopic),
		fmt.Sprintf("type: kafka\nbrokers: [%q]\ntopic: %s", liveKafka, errTopic))
	okID, badID := "kafka-ok-"+liveSuffix(), "kafka-bad-"+liveSuffix()
	r.sendOK(okID)
	r.sendBad(badID)

	topicHas := func(topic, needle string) bool {
		rd := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{liveKafka}, Topic: topic, Partition: 0, MinBytes: 1, MaxBytes: 10e6, MaxWait: 500 * time.Millisecond})
		defer rd.Close()
		_ = rd.SetOffset(kafka.FirstOffset)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		for {
			m, err := rd.ReadMessage(ctx)
			if err != nil {
				return false
			}
			if strings.Contains(string(m.Value), needle) {
				return true
			}
		}
	}
	waitUntil(t, "Kafka output topic has "+okID, func() bool { return topicHas(outTopic, okID) })
	waitUntil(t, "Kafka error topic has "+badID, func() bool { return topicHas(errTopic, badID) })
}

func TestLiveSink_Database(t *testing.T) {
	requireLiveSinks(t)
	db, err := sql.Open("postgres", livePostgres)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	u := liveSuffix()
	outTable, errTable := "dim_live_out_"+u, "dim_live_err_"+u
	if _, err := db.Exec(fmt.Sprintf("CREATE TABLE %s (id text, kind text)", outTable)); err != nil {
		t.Fatalf("create output table: %v", err)
	}
	if _, err := db.Exec(fmt.Sprintf("CREATE TABLE %s (error text, failed_step int)", errTable)); err != nil {
		t.Fatalf("create error table: %v", err)
	}

	r := startLiveRoute(t,
		fmt.Sprintf("type: database\ndriver: postgres\ndsn: %q\ntable: %s\ninsert_columns: [id, kind]\nbatch_size: 1\nflush_interval_ms: 100", livePostgres, outTable),
		fmt.Sprintf("type: database\ndriver: postgres\ndsn: %q\ntable: %s\ninsert_columns: [error, failed_step]\nbatch_size: 1\nflush_interval_ms: 100", livePostgres, errTable))
	okID, badID := "db-ok-"+liveSuffix(), "db-bad-"+liveSuffix()
	r.sendOK(okID)
	r.sendBad(badID)

	waitUntil(t, "output row for "+okID, func() bool {
		var n int
		err := db.QueryRow(fmt.Sprintf("SELECT count(*) FROM %s WHERE id = $1 AND kind = 'ok'", outTable), okID).Scan(&n)
		return err == nil && n == 1
	})
	// The error envelope does not carry the id in a column the table maps, so this
	// checks the row by its error text: the translate failure from the bad message.
	waitUntil(t, "error row for the forced translate failure", func() bool {
		var n int
		err := db.QueryRow(fmt.Sprintf("SELECT count(*) FROM %s WHERE error LIKE '%%evaluate to a string%%'", errTable)).Scan(&n)
		return err == nil && n == 1
	})
}

func TestLiveSink_S3(t *testing.T) {
	requireLiveSinks(t)
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	t.Setenv("AWS_REGION", "us-east-1")
	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(), awsconfig.WithRegion("us-east-1"))
	if err != nil {
		t.Fatalf("aws config: %v", err)
	}
	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(liveLocalstack)
		o.UsePathStyle = true
	})
	bucket := "dim-live-" + liveSuffix()
	if _, err := client.CreateBucket(context.Background(), &s3.CreateBucketInput{Bucket: aws.String(bucket)}); err != nil {
		t.Fatalf("create bucket: %v", err)
	}

	r := startLiveRoute(t,
		fmt.Sprintf("type: s3\nendpoint: %q\nbucket: %s\nprefix: out\nregion: us-east-1", liveLocalstack, bucket),
		fmt.Sprintf("type: s3\nendpoint: %q\nbucket: %s\nprefix: err\nregion: us-east-1", liveLocalstack, bucket))
	okID, badID := "s3-ok-"+liveSuffix(), "s3-bad-"+liveSuffix()
	r.sendOK(okID)
	r.sendBad(badID)

	prefixHas := func(prefix, needle string) bool {
		list, err := client.ListObjectsV2(context.Background(), &s3.ListObjectsV2Input{Bucket: aws.String(bucket), Prefix: aws.String(prefix)})
		if err != nil {
			return false
		}
		for _, obj := range list.Contents {
			get, err := client.GetObject(context.Background(), &s3.GetObjectInput{Bucket: aws.String(bucket), Key: obj.Key})
			if err != nil {
				continue
			}
			b, _ := io.ReadAll(get.Body)
			get.Body.Close()
			if strings.Contains(string(b), needle) {
				return true
			}
		}
		return false
	}
	waitUntil(t, "S3 object under out/ has "+okID, func() bool { return prefixHas("out/", okID) })
	waitUntil(t, "S3 object under err/ has "+badID, func() bool { return prefixHas("err/", badID) })
}

func TestLiveSink_AMQP(t *testing.T) {
	requireLiveSinks(t)
	conn, err := amqp091.Dial(liveRabbitURL)
	if err != nil {
		t.Fatalf("dial rabbitmq: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	ch, err := conn.Channel()
	if err != nil {
		t.Fatalf("channel: %v", err)
	}
	u := liveSuffix()
	outEx, errEx := "dim.live.out."+u, "dim.live.err."+u
	outQ, errQ := "q.out."+u, "q.err."+u
	// Declare exchanges exactly as the sink does (topic, not durable, not auto-delete)
	// so the sink's own declare matches; then bind a queue to each.
	for _, ex := range []string{outEx, errEx} {
		if err := ch.ExchangeDeclare(ex, "topic", false, false, false, false, nil); err != nil {
			t.Fatalf("declare exchange %s: %v", ex, err)
		}
	}
	for _, pair := range [][3]string{{outQ, outEx, "live.out"}, {errQ, errEx, "live.err"}} {
		if _, err := ch.QueueDeclare(pair[0], false, true, false, false, nil); err != nil {
			t.Fatalf("declare queue %s: %v", pair[0], err)
		}
		if err := ch.QueueBind(pair[0], pair[2], pair[1], false, nil); err != nil {
			t.Fatalf("bind %s: %v", pair[0], err)
		}
	}
	outMsgs, err := ch.Consume(outQ, "", true, false, false, false, nil)
	if err != nil {
		t.Fatalf("consume %s: %v", outQ, err)
	}
	errMsgs, err := ch.Consume(errQ, "", true, false, false, false, nil)
	if err != nil {
		t.Fatalf("consume %s: %v", errQ, err)
	}
	var mu sync.Mutex
	bodies := map[string]string{}
	collect := func(msgs <-chan amqp091.Delivery, key string) {
		for m := range msgs {
			mu.Lock()
			bodies[key] += string(m.Body)
			mu.Unlock()
		}
	}
	go collect(outMsgs, "out")
	go collect(errMsgs, "err")
	has := func(key, needle string) bool {
		mu.Lock()
		defer mu.Unlock()
		return strings.Contains(bodies[key], needle)
	}

	r := startLiveRoute(t,
		fmt.Sprintf("type: amqp\nurl: %q\nexchange: %s\nexchange_type: topic\nrouting_key: live.out", liveRabbitURL, outEx),
		fmt.Sprintf("type: amqp\nurl: %q\nexchange: %s\nexchange_type: topic\nrouting_key: live.err", liveRabbitURL, errEx))
	okID, badID := "amqp-ok-"+liveSuffix(), "amqp-bad-"+liveSuffix()
	r.sendOK(okID)
	r.sendBad(badID)
	waitUntil(t, "AMQP output queue has "+okID, func() bool { return has("out", okID) })
	waitUntil(t, "AMQP error queue has "+badID, func() bool { return has("err", badID) })
}
