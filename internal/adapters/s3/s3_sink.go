package s3

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/naren-chakraview/dim/internal/adapters"
	"github.com/naren-chakraview/dim/internal/engine"
)

type S3Sink struct {
	client  *s3.Client
	bucket  string
	prefix  string
	mu      sync.Mutex
	closed  bool
	metrics struct {
		written int64
		failed  int64
	}
}

// SinkConfig configures an S3 sink. Endpoint overrides the AWS endpoint (for
// S3-compatible stores such as LocalStack); empty means AWS.
type SinkConfig struct {
	Endpoint string
	Bucket   string
	Prefix   string
	Region   string
}

// NewS3Sink builds the S3 client the same way the S3 source does. Before this, the
// client was never set, so the first Write dereferenced nil.
func NewS3Sink(cfg SinkConfig) (*S3Sink, error) {
	if cfg.Bucket == "" {
		return nil, fmt.Errorf("s3 sink: bucket cannot be empty")
	}
	var opts []func(*awsconfig.LoadOptions) error
	if cfg.Region != "" {
		opts = append(opts, awsconfig.WithRegion(cfg.Region))
	}
	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(), opts...)
	if err != nil {
		return nil, fmt.Errorf("s3 sink: load AWS configuration: %w", err)
	}
	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if cfg.Endpoint != "" {
			o.BaseEndpoint = aws.String(cfg.Endpoint)
			o.UsePathStyle = true
		}
	})
	return &S3Sink{
		client: client,
		bucket: cfg.Bucket,
		prefix: cfg.Prefix,
	}, nil
}

// objectKey names the object for one message by its correlation ID, so each message
// gets its own object. The old key was the batch index, which every message reused:
// each write overwrote the previous object.
func (s *S3Sink) objectKey(msg *engine.Message, index int) string {
	id := msg.Metadata.CorrelationID
	if id == "" {
		id = fmt.Sprintf("%d-%d", time.Now().UnixNano(), index)
	}
	if s.prefix == "" {
		return id + ".json"
	}
	return s.prefix + "/" + id + ".json"
}

func (s *S3Sink) Write(ctx context.Context, messages ...*engine.Message) []adapters.Result {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		results := make([]adapters.Result, len(messages))
		for i, msg := range messages {
			results[i] = adapters.Result{
				Message: msg,
				Error:   fmt.Errorf("sink is closed"),
				Success: false,
			}
		}
		return results
	}
	s.mu.Unlock()

	results := make([]adapters.Result, len(messages))

	for i, msg := range messages {
		var body []byte
		switch v := msg.Body.(type) {
		case string:
			body = []byte(v)
		case []byte:
			body = v
		default:
			var err error
			body, err = json.Marshal(msg.Body)
			if err != nil {
				s.mu.Lock()
				s.metrics.failed++
				s.mu.Unlock()
				results[i] = adapters.Result{
					Message: msg,
					Error:   err,
					Success: false,
				}
				continue
			}
		}

		key := s.objectKey(msg, i)

		_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
			Bucket:      aws.String(s.bucket),
			Key:         aws.String(key),
			Body:        bytes.NewReader(body),
			ContentType: aws.String("application/json"),
		})
		if err != nil {
			s.mu.Lock()
			s.metrics.failed++
			s.mu.Unlock()
			results[i] = adapters.Result{
				Message: msg,
				Error:   err,
				Success: false,
			}
			continue
		}

		s.mu.Lock()
		s.metrics.written++
		s.mu.Unlock()

		results[i] = adapters.Result{
			Message: msg,
			Error:   nil,
			Success: true,
		}
	}

	return results
}

func (s *S3Sink) Start(ctx context.Context) error {
	return nil
}

func (s *S3Sink) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

// HealthCheck verifies the S3 sink is able to connect
func (s *S3Sink) HealthCheck(ctx context.Context) error {
	if s.client == nil {
		return fmt.Errorf("S3 client not initialized")
	}
	if s.bucket == "" {
		return fmt.Errorf("S3 bucket not configured")
	}
	return nil
}
