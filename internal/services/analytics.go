// Package services contains business logic services
package services

import (
	"sync"
	"time"

	"github.com/finpath/finpath-growth/internal/config"
	"github.com/finpath/finpath-growth/internal/models"
	"github.com/finpath/finpath-growth/pkg/logger"
	"github.com/posthog/posthog-go"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Prometheus metrics
var (
	eventsTracked = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "finpath_events_tracked_total",
			Help: "Total number of events tracked",
		},
		[]string{"event_type"},
	)

	eventsTrackingErrors = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "finpath_events_tracking_errors_total",
			Help: "Total number of event tracking errors",
		},
		[]string{"event_type"},
	)

	eventsTrackingDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "finpath_events_tracking_duration_seconds",
			Help:    "Duration of event tracking operations",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"event_type"},
	)
)

// AnalyticsService handles analytics tracking via PostHog
type AnalyticsService struct {
	client  posthog.Client
	enabled bool
	log     *logger.Logger
	buffer  []models.AnalyticsEvent
	mu      sync.Mutex
}

// NewAnalyticsService creates a new analytics service
func NewAnalyticsService(cfg *config.Config, log *logger.Logger) (*AnalyticsService, error) {
	s := &AnalyticsService{
		enabled: cfg.PostHogEnabled,
		log:     log,
		buffer:  make([]models.AnalyticsEvent, 0),
	}

	if cfg.PostHogEnabled && cfg.PostHogAPIKey != "" {
		client, err := posthog.NewWithConfig(cfg.PostHogAPIKey, posthog.Config{
			Endpoint: cfg.PostHogHost,
			// Batch settings
			BatchSize: 100,
			Interval:  30 * time.Second,
		})
		if err != nil {
			return nil, err
		}
		s.client = client
		log.Info("PostHog analytics enabled")
	} else {
		log.Info("PostHog analytics disabled - events will be logged only")
	}

	return s, nil
}

// Track sends an event to PostHog
func (s *AnalyticsService) Track(event models.AnalyticsEvent) error {
	start := time.Now()
	eventType := event.Event

	defer func() {
		eventsTrackingDuration.WithLabelValues(eventType).Observe(time.Since(start).Seconds())
	}()

	// Always log the event
	s.log.Debug("Tracking event",
		"event", event.Event,
		"distinctId", event.DistinctID,
		"properties", event.Properties,
	)

	// If PostHog is not enabled, just increment counter and return
	if !s.enabled || s.client == nil {
		eventsTracked.WithLabelValues(eventType).Inc()
		return nil
	}

	// Send to PostHog
	err := s.client.Enqueue(posthog.Capture{
		DistinctId: event.DistinctID,
		Event:      event.Event,
		Properties: posthog.NewProperties().
			Set("$lib", "finpath-growth").
			Set("source", "backend"),
		Timestamp: event.Timestamp,
	})

	if err != nil {
		eventsTrackingErrors.WithLabelValues(eventType).Inc()
		s.log.Error("Failed to enqueue PostHog event", "error", err)
		return err
	}

	eventsTracked.WithLabelValues(eventType).Inc()
	return nil
}

// Identify identifies a user in PostHog
func (s *AnalyticsService) Identify(userID string, properties map[string]any) error {
	if !s.enabled || s.client == nil {
		s.log.Debug("Identifying user (disabled)", "userId", userID)
		return nil
	}

	props := posthog.NewProperties()
	for k, v := range properties {
		props.Set(k, v)
	}

	return s.client.Enqueue(posthog.Identify{
		DistinctId: userID,
		Properties: props,
	})
}

// SetUserProperties sets user properties in PostHog
func (s *AnalyticsService) SetUserProperties(userID string, properties map[string]any) error {
	if !s.enabled || s.client == nil {
		return nil
	}

	props := posthog.NewProperties()
	for k, v := range properties {
		props.Set(k, v)
	}

	return s.client.Enqueue(posthog.Identify{
		DistinctId: userID,
		Properties: props,
	})
}

// TrackPageView tracks a page view event
func (s *AnalyticsService) TrackPageView(userID, pagePath, pageTitle string) error {
	return s.Track(models.AnalyticsEvent{
		DistinctID: userID,
		Event:      "$pageview",
		Properties: map[string]any{
			"$current_url": pagePath,
			"$title":       pageTitle,
		},
		Timestamp: time.Now(),
	})
}

// GetMetrics returns current tracking metrics
func (s *AnalyticsService) GetMetrics() map[string]any {
	return map[string]any{
		"enabled": s.enabled,
		"status":  "healthy",
	}
}

// Close shuts down the analytics service
func (s *AnalyticsService) Close() error {
	if s.client != nil {
		return s.client.Close()
	}
	return nil
}
