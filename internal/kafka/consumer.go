// Package kafka handles Kafka message consumption
package kafka

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/finpath/finpath-growth/internal/config"
	"github.com/finpath/finpath-growth/internal/models"
	"github.com/finpath/finpath-growth/internal/services"
	"github.com/finpath/finpath-growth/pkg/logger"
	"github.com/segmentio/kafka-go"
)

// Consumer handles Kafka message consumption
type Consumer struct {
	readers        []*kafka.Reader
	eventProcessor *services.EventProcessor
	log            *logger.Logger
	wg             sync.WaitGroup
	healthy        bool
	mu             sync.RWMutex
}

// NewConsumer creates a new Kafka consumer
func NewConsumer(cfg *config.Config, processor *services.EventProcessor, log *logger.Logger) (*Consumer, error) {
	c := &Consumer{
		readers:        make([]*kafka.Reader, 0),
		eventProcessor: processor,
		log:            log,
		healthy:        false,
	}

	// Create a reader for each topic
	for _, topic := range cfg.KafkaTopics {
		reader := kafka.NewReader(kafka.ReaderConfig{
			Brokers:        []string{cfg.KafkaBootstrapServers},
			GroupID:        cfg.KafkaGroupID,
			Topic:          topic,
			MinBytes:       10e3,        // 10KB
			MaxBytes:       10e6,        // 10MB
			MaxWait:        1 * time.Second,
			CommitInterval: 1 * time.Second,
			StartOffset:    kafka.LastOffset,
		})
		c.readers = append(c.readers, reader)
		log.Info("Created Kafka reader", "topic", topic)
	}

	return c, nil
}

// Start begins consuming messages from all topics
func (c *Consumer) Start(ctx context.Context) {
	c.mu.Lock()
	c.healthy = true
	c.mu.Unlock()

	for _, reader := range c.readers {
		c.wg.Add(1)
		go c.consumeMessages(ctx, reader)
	}

	c.wg.Wait()
}

// consumeMessages reads and processes messages from a single reader
func (c *Consumer) consumeMessages(ctx context.Context, reader *kafka.Reader) {
	defer c.wg.Done()

	topic := reader.Config().Topic
	c.log.Info("Starting message consumption", "topic", topic)

	for {
		select {
		case <-ctx.Done():
			c.log.Info("Stopping message consumption", "topic", topic)
			return
		default:
			msg, err := reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return // Context cancelled
				}
				c.log.Error("Error reading message", "topic", topic, "error", err)
				continue
			}

			c.processMessage(msg)
		}
	}
}

// processMessage handles a single Kafka message
func (c *Consumer) processMessage(msg kafka.Message) {
	// Parse raw event
	var rawEvent models.RawEvent
	if err := json.Unmarshal(msg.Value, &rawEvent); err != nil {
		c.log.Error("Failed to parse message",
			"topic", msg.Topic,
			"partition", msg.Partition,
			"offset", msg.Offset,
			"error", err,
		)
		return
	}

	c.log.Debug("Processing event",
		"type", rawEvent.Type,
		"userId", rawEvent.UserID,
		"topic", msg.Topic,
	)

	// Route to appropriate handler based on event type
	var err error
	switch rawEvent.Type {
	case models.EventUserCreated:
		var event models.UserEvent
		if err = json.Unmarshal(msg.Value, &event); err == nil {
			err = c.eventProcessor.HandleUserCreated(event)
		}

	case models.EventUserLogin:
		var event models.UserEvent
		if err = json.Unmarshal(msg.Value, &event); err == nil {
			err = c.eventProcessor.HandleUserLogin(event)
		}

	case models.EventProfileUpdated:
		var event models.ProfileEvent
		if err = json.Unmarshal(msg.Value, &event); err == nil {
			err = c.eventProcessor.HandleProfileUpdated(event)
		}

	case models.EventGoalCreated:
		var event models.GoalEvent
		if err = json.Unmarshal(msg.Value, &event); err == nil {
			err = c.eventProcessor.HandleGoalCreated(event)
		}

	case models.EventGoalCompleted:
		var event models.GoalEvent
		if err = json.Unmarshal(msg.Value, &event); err == nil {
			err = c.eventProcessor.HandleGoalCompleted(event)
		}

	case models.EventLearningStarted:
		var event models.LearningEvent
		if err = json.Unmarshal(msg.Value, &event); err == nil {
			err = c.eventProcessor.HandleLearningStarted(event)
		}

	case models.EventLearningCompleted:
		var event models.LearningEvent
		if err = json.Unmarshal(msg.Value, &event); err == nil {
			err = c.eventProcessor.HandleLearningCompleted(event)
		}

	case models.EventChatMessage:
		var event models.ChatEvent
		if err = json.Unmarshal(msg.Value, &event); err == nil {
			err = c.eventProcessor.HandleChatMessage(event)
		}

	case models.EventFeedbackGiven:
		var event models.FeedbackEvent
		if err = json.Unmarshal(msg.Value, &event); err == nil {
			err = c.eventProcessor.HandleFeedback(event)
		}

	default:
		c.log.Warn("Unknown event type", "type", rawEvent.Type)
	}

	if err != nil {
		c.log.Error("Failed to process event",
			"type", rawEvent.Type,
			"userId", rawEvent.UserID,
			"error", err,
		)
	}
}

// Close shuts down all Kafka readers
func (c *Consumer) Close() error {
	c.mu.Lock()
	c.healthy = false
	c.mu.Unlock()

	var lastErr error
	for _, reader := range c.readers {
		if err := reader.Close(); err != nil {
			c.log.Error("Error closing Kafka reader", "error", err)
			lastErr = err
		}
	}
	return lastErr
}

// IsHealthy returns true if the consumer is running
func (c *Consumer) IsHealthy() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.healthy
}
