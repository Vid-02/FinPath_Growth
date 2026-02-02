// Package models defines data structures for events and entities
package models

import (
	"encoding/json"
	"time"
)

// EventType represents the type of user event
type EventType string

const (
	// User events
	EventUserCreated   EventType = "USER_CREATED"
	EventUserLogin     EventType = "USER_LOGIN"
	EventUserDeleted   EventType = "USER_DELETED"
	EventProfileUpdated EventType = "PROFILE_UPDATED"

	// Goal events
	EventGoalCreated   EventType = "GOAL_CREATED"
	EventGoalUpdated   EventType = "GOAL_UPDATED"
	EventGoalCompleted EventType = "GOAL_COMPLETED"

	// Learning events
	EventLearningStarted   EventType = "LEARNING_STARTED"
	EventLearningCompleted EventType = "LEARNING_COMPLETED"
	EventQuizCompleted     EventType = "QUIZ_COMPLETED"

	// Chat events
	EventChatMessage  EventType = "CHAT_MESSAGE"
	EventFeedbackGiven EventType = "FEEDBACK_GIVEN"
)

// BaseEvent contains common fields for all events
type BaseEvent struct {
	ID        string    `json:"id"`
	Type      EventType `json:"type"`
	UserID    string    `json:"userId"`
	Timestamp time.Time `json:"timestamp"`
	Source    string    `json:"source"`
}

// UserEvent represents a user-related event
type UserEvent struct {
	BaseEvent
	Email         string `json:"email,omitempty"`
	Auth0ID       string `json:"auth0Id,omitempty"`
	IsNewUser     bool   `json:"isNewUser,omitempty"`
	LoginCount    int    `json:"loginCount,omitempty"`
}

// ProfileEvent represents a profile update event
type ProfileEvent struct {
	BaseEvent
	VisaStatus    string   `json:"visaStatus,omitempty"`
	ChangedFields []string `json:"changedFields,omitempty"`
}

// GoalEvent represents a goal-related event
type GoalEvent struct {
	BaseEvent
	GoalID           string  `json:"goalId"`
	GoalTitle        string  `json:"goalTitle,omitempty"`
	Category         string  `json:"category,omitempty"`
	TargetAmount     float64 `json:"targetAmount,omitempty"`
	CurrentAmount    float64 `json:"currentAmount,omitempty"`
	ProgressPercent  float64 `json:"progressPercent,omitempty"`
}

// LearningEvent represents a learning-related event
type LearningEvent struct {
	BaseEvent
	ModuleSlug        string `json:"moduleSlug"`
	ModuleTitle       string `json:"moduleTitle,omitempty"`
	Category          string `json:"category,omitempty"`
	ProgressPercent   int    `json:"progressPercent,omitempty"`
	QuizScore         int    `json:"quizScore,omitempty"`
	TimeSpentSeconds  int    `json:"timeSpentSeconds,omitempty"`
}

// ChatEvent represents a chat-related event
type ChatEvent struct {
	BaseEvent
	ResponseID       string  `json:"responseId,omitempty"`
	Confidence       string  `json:"confidence,omitempty"`
	ConfidenceScore  float64 `json:"confidenceScore,omitempty"`
	CitationCount    int     `json:"citationCount,omitempty"`
	ProcessingTimeMs int     `json:"processingTimeMs,omitempty"`
}

// FeedbackEvent represents feedback on AI responses
type FeedbackEvent struct {
	BaseEvent
	ResponseID        string `json:"responseId"`
	FeedbackType      string `json:"feedbackType"`
	IsAccurate        *bool  `json:"isAccurate,omitempty"`
	HasCorrectSources *bool  `json:"hasCorrectSources,omitempty"`
}

// RawEvent is used for initial parsing of events
type RawEvent struct {
	Type      EventType       `json:"type"`
	UserID    string          `json:"userId"`
	Timestamp time.Time       `json:"timestamp"`
	Data      json.RawMessage `json:"data,omitempty"`
}

// NotificationType represents the type of notification
type NotificationType string

const (
	NotificationWelcome          NotificationType = "WELCOME"
	NotificationGoalReminder     NotificationType = "GOAL_REMINDER"
	NotificationGoalCompleted    NotificationType = "GOAL_COMPLETED"
	NotificationLearningReminder NotificationType = "LEARNING_REMINDER"
	NotificationMilestone        NotificationType = "MILESTONE"
	NotificationWeeklyDigest     NotificationType = "WEEKLY_DIGEST"
)

// Notification represents a notification to be sent
type Notification struct {
	ID        string           `json:"id"`
	Type      NotificationType `json:"type"`
	UserID    string           `json:"userId"`
	Email     string           `json:"email"`
	Subject   string           `json:"subject"`
	Body      string           `json:"body"`
	Data      map[string]any   `json:"data,omitempty"`
	CreatedAt time.Time        `json:"createdAt"`
	SentAt    *time.Time       `json:"sentAt,omitempty"`
	Status    string           `json:"status"`
}

// AnalyticsEvent represents an event sent to PostHog
type AnalyticsEvent struct {
	DistinctID string         `json:"distinctId"`
	Event      string         `json:"event"`
	Properties map[string]any `json:"properties"`
	Timestamp  time.Time      `json:"timestamp"`
}

// UserMetrics represents aggregated user metrics
type UserMetrics struct {
	UserID               string    `json:"userId"`
	TotalLogins          int       `json:"totalLogins"`
	LastLoginAt          time.Time `json:"lastLoginAt"`
	TotalGoals           int       `json:"totalGoals"`
	CompletedGoals       int       `json:"completedGoals"`
	TotalModulesStarted  int       `json:"totalModulesStarted"`
	TotalModulesCompleted int      `json:"totalModulesCompleted"`
	TotalChatMessages    int       `json:"totalChatMessages"`
	AverageQuizScore     float64   `json:"averageQuizScore"`
	TotalTimeSpentMins   int       `json:"totalTimeSpentMins"`
	EngagementScore      float64   `json:"engagementScore"`
	UpdatedAt            time.Time `json:"updatedAt"`
}
