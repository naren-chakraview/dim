package amqp

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/naren-chakraview/dim/internal/secrets"
	"log"
	"sync"
	"time"

	"github.com/naren-chakraview/dim/internal/engine"
	amqp "github.com/rabbitmq/amqp091-go"
)

// dialTimeout bounds one broker dial. A dial cannot be cancelled by context, so this is what keeps
// a shutdown from waiting on a broker that does not answer.
const dialTimeout = 5 * time.Second

// AMQPSource is an AMQP consumer source adapter that reads messages from an AMQP broker
// (RabbitMQ, etc.) and sends them to an output channel.
type AMQPSource struct {
	conn         *amqp.Connection
	channel      *amqp.Channel
	queue        amqp.Queue
	deliveries   <-chan amqp.Delivery
	outChan      *engine.Channel
	closed       chan struct{}
	closeOnce    sync.Once
	stop         chan struct{} // closed by Close: a Start still connecting gives up
	stopOnce     sync.Once
	wg           sync.WaitGroup
	config       SourceConfig
	messageCount int64
	mu           sync.Mutex
}

// SourceConfig defines configuration for an AMQP consumer source
type SourceConfig struct {
	URL            string        // AMQP connection URL (e.g., "amqp://guest:guest@localhost:5672/")
	QueueName      string        // Queue to consume from
	ExchangeName   string        // Exchange to bind to (optional)
	ExchangeType   string        // Exchange type: "direct", "fanout", "topic", "headers"
	RoutingKey     string        // Routing key for bindings
	Durable        bool          // Queue durability
	AutoDelete     bool          // Auto-delete when no consumers
	AutoAck        bool          // Auto-acknowledge messages
	PrefetchCount  int           // QoS prefetch count
	ReconnectDelay time.Duration // Delay before reconnection attempt
	ConnectionName string        // Connection name for logging
}

// NewAMQPSource creates a new AMQP consumer source
func NewAMQPSource(url string, queueName string, outChan *engine.Channel) (*AMQPSource, error) {
	return NewAMQPSourceWithConfig(SourceConfig{
		URL:            url,
		QueueName:      queueName,
		Durable:        true,
		AutoDelete:     false,
		AutoAck:        false, // Manual ack for reliability
		PrefetchCount:  10,
		ReconnectDelay: 5 * time.Second,
		ConnectionName: "dim-amqp-source",
	}, outChan)
}

// NewAMQPSourceWithConfig creates an AMQP consumer source with custom configuration
func NewAMQPSourceWithConfig(config SourceConfig, outChan *engine.Channel) (*AMQPSource, error) {
	if outChan == nil {
		return nil, fmt.Errorf("output channel cannot be nil")
	}

	if config.URL == "" {
		return nil, fmt.Errorf("AMQP URL cannot be empty")
	}

	if config.QueueName == "" {
		return nil, fmt.Errorf("queue name cannot be empty")
	}

	if config.ReconnectDelay <= 0 {
		config.ReconnectDelay = 5 * time.Second
	}
	source := &AMQPSource{
		outChan: outChan,
		closed:  make(chan struct{}),
		stop:    make(chan struct{}),
		config:  config,
	}

	log.Printf("[INFO] AMQP source created (connects at start): url=%s queue=%s exchange=%s", config.URL, config.QueueName, config.ExchangeName)

	return source, nil
}

// connect dials the broker, declares and binds the queue, sets QoS and starts consuming. Start
// calls it, so an instance that is built but not started does not dial.
func (as *AMQPSource) connect() error {
	config := as.config
	conn, err := amqp.DialConfig(config.URL, amqp.Config{Dial: amqp.DefaultDial(dialTimeout)})
	if err != nil {
		return fmt.Errorf("failed to connect to AMQP broker: %w", err)
	}

	// Create channel
	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return fmt.Errorf("failed to create channel: %w", err)
	}

	// Declare queue
	queue, err := channel.QueueDeclare(
		config.QueueName,
		config.Durable,
		config.AutoDelete,
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		channel.Close()
		conn.Close()
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	// Bind to exchange if specified
	if config.ExchangeName != "" {
		err = channel.QueueBind(
			queue.Name,
			config.RoutingKey,
			config.ExchangeName,
			false, // no-wait
			nil,   // arguments
		)
		if err != nil {
			channel.Close()
			conn.Close()
			return fmt.Errorf("failed to bind queue: %w", err)
		}
	}

	// Set QoS
	err = channel.Qos(config.PrefetchCount, 0, false)
	if err != nil {
		channel.Close()
		conn.Close()
		return fmt.Errorf("failed to set QoS: %w", err)
	}

	// Consume messages
	deliveries, err := channel.Consume(
		queue.Name,
		"",             // consumer tag
		config.AutoAck, // auto-ack
		false,          // exclusive
		false,          // no-local
		false,          // no-wait
		nil,            // arguments
	)
	if err != nil {
		channel.Close()
		conn.Close()
		return fmt.Errorf("failed to set up consumer: %w", err)
	}

	as.mu.Lock()
	defer as.mu.Unlock()
	select {
	case <-as.stop:
		// Close ran while we were connecting: do not leave the connection open.
		channel.Close()
		conn.Close()
		return fmt.Errorf("AMQP source closed before it connected")
	default:
	}
	as.conn = conn
	as.channel = channel
	as.queue = queue
	as.deliveries = deliveries
	return nil
}

// connectWithRetry connects, retrying every ReconnectDelay while the broker is down. It returns
// when connected, when ctx ends, or when Close is called.
func (as *AMQPSource) connectWithRetry(ctx context.Context) error {
	for {
		err := as.connect()
		if err == nil {
			return nil
		}
		log.Printf("[WARN] AMQP source: %v; retrying in %s", err, as.config.ReconnectDelay)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-as.stop:
			return fmt.Errorf("AMQP source closed before it connected")
		case <-time.After(as.config.ReconnectDelay):
		}
	}
}

// finish closes the channel and connection (if any) and marks the source finished. It is safe to
// call more than once and before a connection exists.
func (as *AMQPSource) finish() {
	as.mu.Lock()
	if as.channel != nil {
		as.channel.Close()
	}
	if as.conn != nil {
		as.conn.Close()
	}
	as.mu.Unlock()
	as.closeOnce.Do(func() { close(as.closed) })
}

// Start begins consuming messages from AMQP
// It blocks until the context is cancelled
func (as *AMQPSource) Start(ctx context.Context) error {
	as.wg.Add(1)
	defer as.wg.Done()

	if err := as.connectWithRetry(ctx); err != nil {
		as.finish()
		return err
	}

	for {
		select {
		case <-ctx.Done():
			as.finish()
			return ctx.Err()
		case delivery, ok := <-as.deliveries:
			if !ok {
				// Channel closed
				as.finish()
				return nil
			}

			// Convert AMQP delivery to dim message
			dimMsg, err := as.amqpDeliveryToDimMessage(delivery)
			if err != nil {
				log.Printf("[WARN] failed to convert AMQP message: %v", err)
				delivery.Nack(false, true) // Requeue on error
				continue
			}

			// Send to output channel
			if err := as.outChan.Send(ctx, dimMsg); err != nil {
				log.Printf("[WARN] failed to send message to output channel: %v", err)
				delivery.Nack(false, true) // Requeue on send error
				continue
			}

			// Acknowledge message on success
			if !as.config.AutoAck {
				delivery.Ack(false) // Single ack, not multiple
			}

			as.mu.Lock()
			as.messageCount++
			as.mu.Unlock()
		}
	}
}

// amqpDeliveryToDimMessage converts an AMQP delivery to a dim engine message
func (as *AMQPSource) amqpDeliveryToDimMessage(delivery amqp.Delivery) (*engine.Message, error) {
	// Parse body as JSON if possible, else use as string
	var body interface{}
	if err := json.Unmarshal(delivery.Body, &body); err != nil {
		// If not JSON, use the raw value as string
		body = string(delivery.Body)
	}

	msg := engine.NewMessage(body, "amqp-source", "")

	// Add AMQP-specific headers
	msg.Headers["amqp_exchange"] = delivery.Exchange
	msg.Headers["amqp_routing_key"] = delivery.RoutingKey
	msg.Headers["amqp_delivery_tag"] = delivery.DeliveryTag
	msg.Headers["amqp_redelivered"] = delivery.Redelivered
	msg.Headers["amqp_message_id"] = delivery.MessageId
	msg.Headers["amqp_correlation_id"] = delivery.CorrelationId
	msg.Headers["amqp_timestamp"] = delivery.Timestamp.Unix()

	// Add AMQP headers if present
	if delivery.Headers != nil {
		for key, value := range delivery.Headers {
			msg.Headers[fmt.Sprintf("amqp_header_%s", key)] = value
		}
	}

	return msg, nil
}

// GetMessageCount returns the number of messages consumed
func (as *AMQPSource) GetMessageCount() int64 {
	as.mu.Lock()
	defer as.mu.Unlock()
	return as.messageCount
}

// Close closes the AMQP source and releases resources
func (as *AMQPSource) Close() error {
	as.stopOnce.Do(func() { close(as.stop) })
	as.finish()
	as.wg.Wait()
	return nil
}

// HealthCheck verifies the AMQP source connection is alive
func (as *AMQPSource) HealthCheck(ctx context.Context) error {
	as.mu.Lock()
	conn, channel := as.conn, as.channel
	as.mu.Unlock()
	if conn == nil || channel == nil {
		return fmt.Errorf("AMQP connection or channel not initialized")
	}
	if conn.IsClosed() {
		return fmt.Errorf("AMQP connection is closed")
	}
	return nil
}

// Checkpoint returns the current message count as a checkpoint
func (as *AMQPSource) Checkpoint() (interface{}, error) {
	as.mu.Lock()
	defer as.mu.Unlock()
	return map[string]interface{}{
		"messages_consumed": as.messageCount,
	}, nil
}

// NewAMQPSourceWithDomain is NewAMQPSource with domain-scoped secret resolution: the
// URL and queue name are resolved for domain and refused if they cannot be.
func NewAMQPSourceWithDomain(url, queueName string, outChan *engine.Channel, domain string, resolver *secrets.Resolver) (*AMQPSource, error) {
	urlV, err := secrets.ResolveScoped(resolver, domain, url)
	if err != nil {
		return nil, fmt.Errorf("amqp url: %w", err)
	}
	queueV, err := secrets.ResolveScoped(resolver, domain, queueName)
	if err != nil {
		return nil, fmt.Errorf("amqp queue: %w", err)
	}
	return NewAMQPSource(urlV, queueV, outChan)
}
