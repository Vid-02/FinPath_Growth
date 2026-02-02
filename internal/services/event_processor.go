// Package services contains business logic services
package services

import (
	"fmt"

	"github.com/finpath/finpath-growth/internal/models"
	"github.com/finpath/finpath-growth/pkg/logger"
)

// EventProcessor processes incoming events and triggers analytics/notifications
type EventProcessor struct {
	analytics     *AnalyticsService
	notifications *NotificationService
	log           *logger.Logger
}

// NewEventProcessor creates a new event processor
func NewEventProcessor(analytics *AnalyticsService, notifications *NotificationService, log *logger.Logger) *EventProcessor {
	return &EventProcessor{
		analytics:     analytics,
		notifications: notifications,
		log:           log,
	}
}

// HandleUserCreated processes user creation events
func (p *EventProcessor) HandleUserCreated(event models.UserEvent) error {
	p.log.Info("Processing user created event", "userId", event.UserID)

	// Track in analytics
	if err := p.analytics.Track(models.AnalyticsEvent{
		DistinctID: event.UserID,
		Event:      "user_signed_up",
		Properties: map[string]any{
			"email":      event.Email,
			"source":     event.Source,
			"is_new_user": true,
		},
		Timestamp: event.Timestamp,
	}); err != nil {
		p.log.Error("Failed to track user created", "error", err)
	}

	// Send welcome email
	if err := p.notifications.SendWelcomeEmail(event.UserID, event.Email); err != nil {
		p.log.Error("Failed to send welcome email", "error", err)
	}

	return nil
}

// HandleUserLogin processes user login events
func (p *EventProcessor) HandleUserLogin(event models.UserEvent) error {
	p.log.Debug("Processing user login event", "userId", event.UserID)

	// Track in analytics
	return p.analytics.Track(models.AnalyticsEvent{
		DistinctID: event.UserID,
		Event:      "user_logged_in",
		Properties: map[string]any{
			"login_count": event.LoginCount,
		},
		Timestamp: event.Timestamp,
	})
}

// HandleProfileUpdated processes profile update events
func (p *EventProcessor) HandleProfileUpdated(event models.ProfileEvent) error {
	p.log.Debug("Processing profile updated event", "userId", event.UserID)

	// Track in analytics
	props := map[string]any{
		"changed_fields": event.ChangedFields,
	}
	if event.VisaStatus != "" {
		props["visa_status"] = event.VisaStatus
	}

	return p.analytics.Track(models.AnalyticsEvent{
		DistinctID: event.UserID,
		Event:      "profile_updated",
		Properties: props,
		Timestamp:  event.Timestamp,
	})
}

// HandleGoalCreated processes goal creation events
func (p *EventProcessor) HandleGoalCreated(event models.GoalEvent) error {
	p.log.Info("Processing goal created event", "userId", event.UserID, "goalId", event.GoalID)

	// Track in analytics
	return p.analytics.Track(models.AnalyticsEvent{
		DistinctID: event.UserID,
		Event:      "goal_created",
		Properties: map[string]any{
			"goal_id":       event.GoalID,
			"goal_title":    event.GoalTitle,
			"category":      event.Category,
			"target_amount": event.TargetAmount,
		},
		Timestamp: event.Timestamp,
	})
}

// HandleGoalCompleted processes goal completion events
func (p *EventProcessor) HandleGoalCompleted(event models.GoalEvent) error {
	p.log.Info("Processing goal completed event", "userId", event.UserID, "goalId", event.GoalID)

	// Track in analytics
	if err := p.analytics.Track(models.AnalyticsEvent{
		DistinctID: event.UserID,
		Event:      "goal_completed",
		Properties: map[string]any{
			"goal_id":       event.GoalID,
			"goal_title":    event.GoalTitle,
			"category":      event.Category,
			"target_amount": event.TargetAmount,
		},
		Timestamp: event.Timestamp,
	}); err != nil {
		p.log.Error("Failed to track goal completed", "error", err)
	}

	// Send congratulations notification
	if err := p.notifications.SendGoalCompletedEmail(
		event.UserID,
		event.GoalTitle,
		event.TargetAmount,
	); err != nil {
		p.log.Error("Failed to send goal completed email", "error", err)
	}

	return nil
}

// HandleLearningStarted processes learning module start events
func (p *EventProcessor) HandleLearningStarted(event models.LearningEvent) error {
	p.log.Debug("Processing learning started event", "userId", event.UserID, "module", event.ModuleSlug)

	return p.analytics.Track(models.AnalyticsEvent{
		DistinctID: event.UserID,
		Event:      "learning_module_started",
		Properties: map[string]any{
			"module_slug":  event.ModuleSlug,
			"module_title": event.ModuleTitle,
			"category":     event.Category,
		},
		Timestamp: event.Timestamp,
	})
}

// HandleLearningCompleted processes learning module completion events
func (p *EventProcessor) HandleLearningCompleted(event models.LearningEvent) error {
	p.log.Info("Processing learning completed event", "userId", event.UserID, "module", event.ModuleSlug)

	// Track in analytics
	if err := p.analytics.Track(models.AnalyticsEvent{
		DistinctID: event.UserID,
		Event:      "learning_module_completed",
		Properties: map[string]any{
			"module_slug":        event.ModuleSlug,
			"module_title":       event.ModuleTitle,
			"category":           event.Category,
			"quiz_score":         event.QuizScore,
			"time_spent_seconds": event.TimeSpentSeconds,
		},
		Timestamp: event.Timestamp,
	}); err != nil {
		p.log.Error("Failed to track learning completed", "error", err)
	}

	// Check for milestone notifications (e.g., first module, 5 modules, etc.)
	// This would query the database for total completed modules
	// For now, we'll skip this

	return nil
}

// HandleChatMessage processes chat message events
func (p *EventProcessor) HandleChatMessage(event models.ChatEvent) error {
	p.log.Debug("Processing chat message event", "userId", event.UserID)

	return p.analytics.Track(models.AnalyticsEvent{
		DistinctID: event.UserID,
		Event:      "ai_chat_message",
		Properties: map[string]any{
			"response_id":        event.ResponseID,
			"confidence":         event.Confidence,
			"confidence_score":   event.ConfidenceScore,
			"citation_count":     event.CitationCount,
			"processing_time_ms": event.ProcessingTimeMs,
		},
		Timestamp: event.Timestamp,
	})
}

// HandleFeedback processes feedback events
func (p *EventProcessor) HandleFeedback(event models.FeedbackEvent) error {
	p.log.Info("Processing feedback event", "userId", event.UserID, "responseId", event.ResponseID)

	props := map[string]any{
		"response_id":   event.ResponseID,
		"feedback_type": event.FeedbackType,
	}
	if event.IsAccurate != nil {
		props["is_accurate"] = *event.IsAccurate
	}
	if event.HasCorrectSources != nil {
		props["has_correct_sources"] = *event.HasCorrectSources
	}

	return p.analytics.Track(models.AnalyticsEvent{
		DistinctID: event.UserID,
		Event:      "ai_feedback_given",
		Properties: props,
		Timestamp:  event.Timestamp,
	})
}

// CalculateEngagementScore calculates a user's engagement score
func (p *EventProcessor) CalculateEngagementScore(metrics *models.UserMetrics) float64 {
	// Simple engagement score formula
	// Weight different activities
	score := 0.0

	// Logins (max 20 points)
	loginScore := float64(metrics.TotalLogins) * 0.5
	if loginScore > 20 {
		loginScore = 20
	}
	score += loginScore

	// Goals completed (max 30 points)
	goalScore := float64(metrics.CompletedGoals) * 5
	if goalScore > 30 {
		goalScore = 30
	}
	score += goalScore

	// Modules completed (max 30 points)
	moduleScore := float64(metrics.TotalModulesCompleted) * 3
	if moduleScore > 30 {
		moduleScore = 30
	}
	score += moduleScore

	// Chat engagement (max 10 points)
	chatScore := float64(metrics.TotalChatMessages) * 0.5
	if chatScore > 10 {
		chatScore = 10
	}
	score += chatScore

	// Time spent (max 10 points, 1 point per 30 mins)
	timeScore := float64(metrics.TotalTimeSpentMins) / 30
	if timeScore > 10 {
		timeScore = 10
	}
	score += timeScore

	return score
}

// GenerateWeeklyDigest generates weekly digest data for a user
func (p *EventProcessor) GenerateWeeklyDigest(userID string) (map[string]any, error) {
	// This would query analytics data for the past week
	// For now, return placeholder
	return map[string]any{
		"user_id":            userID,
		"period":             "last_7_days",
		"goals_progress":     []map[string]any{},
		"modules_completed":  0,
		"chat_interactions":  0,
		"engagement_score":   0,
		"next_recommended":   []string{},
	}, nil
}
