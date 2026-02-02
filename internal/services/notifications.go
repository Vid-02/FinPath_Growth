// Package services contains business logic services
package services

import (
	"fmt"
	"time"

	"github.com/finpath/finpath-growth/internal/config"
	"github.com/finpath/finpath-growth/internal/models"
	"github.com/finpath/finpath-growth/pkg/logger"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

// Prometheus metrics for notifications
var (
	notificationsSent = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "finpath_notifications_sent_total",
			Help: "Total number of notifications sent",
		},
		[]string{"type", "status"},
	)

	notificationErrors = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "finpath_notification_errors_total",
			Help: "Total number of notification errors",
		},
		[]string{"type"},
	)
)

// NotificationService handles sending notifications via email
type NotificationService struct {
	client       *sendgrid.Client
	enabled      bool
	fromAddress  string
	fromName     string
	log          *logger.Logger
}

// NewNotificationService creates a new notification service
func NewNotificationService(cfg *config.Config, log *logger.Logger) (*NotificationService, error) {
	s := &NotificationService{
		enabled:     cfg.SendGridEnabled,
		fromAddress: cfg.EmailFromAddress,
		fromName:    cfg.EmailFromName,
		log:         log,
	}

	if cfg.SendGridEnabled && cfg.SendGridAPIKey != "" {
		s.client = sendgrid.NewSendClient(cfg.SendGridAPIKey)
		log.Info("SendGrid notifications enabled")
	} else {
		log.Info("SendGrid notifications disabled - emails will be logged only")
	}

	return s, nil
}

// SendEmail sends an email via SendGrid
func (s *NotificationService) SendEmail(to, toName, subject, htmlContent, textContent string) error {
	from := mail.NewEmail(s.fromName, s.fromAddress)
	toEmail := mail.NewEmail(toName, to)
	message := mail.NewSingleEmail(from, subject, toEmail, textContent, htmlContent)

	if !s.enabled || s.client == nil {
		s.log.Info("Email would be sent (disabled)",
			"to", to,
			"subject", subject,
		)
		notificationsSent.WithLabelValues("email", "simulated").Inc()
		return nil
	}

	response, err := s.client.Send(message)
	if err != nil {
		notificationErrors.WithLabelValues("email").Inc()
		s.log.Error("Failed to send email",
			"to", to,
			"subject", subject,
			"error", err,
		)
		return err
	}

	s.log.Info("Email sent",
		"to", to,
		"subject", subject,
		"statusCode", response.StatusCode,
	)

	notificationsSent.WithLabelValues("email", "sent").Inc()
	return nil
}

// SendWelcomeEmail sends a welcome email to new users
func (s *NotificationService) SendWelcomeEmail(userID, email string) error {
	subject := "Welcome to FinPath! 🎉"

	htmlContent := `
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { text-align: center; padding: 20px 0; }
        .logo { font-size: 24px; font-weight: bold; color: #22c55e; }
        .content { background: #f9fafb; border-radius: 8px; padding: 24px; margin: 20px 0; }
        .cta { display: inline-block; background: #22c55e; color: white; padding: 12px 24px; border-radius: 6px; text-decoration: none; margin: 16px 0; }
        .footer { text-align: center; font-size: 12px; color: #6b7280; padding: 20px 0; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <div class="logo">📈 FinPath</div>
        </div>
        <div class="content">
            <h2>Welcome to FinPath!</h2>
            <p>We're excited to have you join our community of students and immigrants learning to build financial freedom.</p>
            <p>Here's what you can do with FinPath:</p>
            <ul>
                <li>📚 <strong>Learn</strong> - Follow structured modules from basics to advanced</li>
                <li>💬 <strong>Ask</strong> - Get AI-powered answers with citations</li>
                <li>🎯 <strong>Track</strong> - Set and monitor your financial goals</li>
            </ul>
            <p>All our content is tailored for your visa status and situation.</p>
            <a href="https://finpath.com/learn" class="cta">Start Learning</a>
        </div>
        <div class="footer">
            <p>This is an educational platform. Not financial, tax, or legal advice.</p>
            <p>© FinPath | <a href="https://finpath.com/unsubscribe">Unsubscribe</a></p>
        </div>
    </div>
</body>
</html>`

	textContent := `Welcome to FinPath!

We're excited to have you join our community of students and immigrants learning to build financial freedom.

Here's what you can do:
- Learn: Follow structured modules from basics to advanced
- Ask: Get AI-powered answers with citations  
- Track: Set and monitor your financial goals

Start learning: https://finpath.com/learn

---
This is an educational platform. Not financial, tax, or legal advice.
© FinPath`

	return s.SendEmail(email, "", subject, htmlContent, textContent)
}

// SendGoalCompletedEmail sends a congratulations email when a goal is completed
func (s *NotificationService) SendGoalCompletedEmail(userID, goalTitle string, amount float64) error {
	// We'd need to look up the user's email from the database
	// For now, we'll just log it
	s.log.Info("Goal completed notification would be sent",
		"userId", userID,
		"goalTitle", goalTitle,
		"amount", amount,
	)

	notification := models.Notification{
		ID:        uuid.New().String(),
		Type:      models.NotificationGoalCompleted,
		UserID:    userID,
		Subject:   fmt.Sprintf("🎉 Goal Completed: %s", goalTitle),
		CreatedAt: time.Now(),
		Status:    "pending",
		Data: map[string]any{
			"goal_title": goalTitle,
			"amount":     amount,
		},
	}

	s.log.Info("Created notification", "notification", notification)
	notificationsSent.WithLabelValues("goal_completed", "queued").Inc()

	return nil
}

// SendGoalReminderEmail sends a reminder about an approaching goal deadline
func (s *NotificationService) SendGoalReminderEmail(userID, email, goalTitle string, daysRemaining int, progress float64) error {
	subject := fmt.Sprintf("⏰ Goal Reminder: %s - %d days left", goalTitle, daysRemaining)

	htmlContent := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .progress-bar { background: #e5e7eb; border-radius: 4px; height: 20px; margin: 10px 0; }
        .progress-fill { background: #22c55e; height: 100%%; border-radius: 4px; width: %.0f%%; }
        .cta { display: inline-block; background: #22c55e; color: white; padding: 12px 24px; border-radius: 6px; text-decoration: none; }
    </style>
</head>
<body>
    <div class="container">
        <h2>Goal Reminder: %s</h2>
        <p>You have <strong>%d days</strong> left to reach your goal!</p>
        <p>Current progress:</p>
        <div class="progress-bar">
            <div class="progress-fill"></div>
        </div>
        <p><strong>%.0f%%</strong> complete</p>
        <a href="https://finpath.com/goals" class="cta">View Goal</a>
    </div>
</body>
</html>`, progress, goalTitle, daysRemaining, progress)

	textContent := fmt.Sprintf(`Goal Reminder: %s

You have %d days left to reach your goal!
Current progress: %.0f%% complete

View your goal: https://finpath.com/goals`, goalTitle, daysRemaining, progress)

	return s.SendEmail(email, "", subject, htmlContent, textContent)
}

// SendLearningReminderEmail sends a reminder to continue learning
func (s *NotificationService) SendLearningReminderEmail(userID, email, moduleTitle string, progress int) error {
	subject := fmt.Sprintf("📚 Continue Learning: %s", moduleTitle)

	htmlContent := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .cta { display: inline-block; background: #22c55e; color: white; padding: 12px 24px; border-radius: 6px; text-decoration: none; }
    </style>
</head>
<body>
    <div class="container">
        <h2>Continue Your Learning Journey</h2>
        <p>You're <strong>%d%%</strong> through <strong>%s</strong>.</p>
        <p>Pick up where you left off!</p>
        <a href="https://finpath.com/learn" class="cta">Continue Learning</a>
    </div>
</body>
</html>`, progress, moduleTitle)

	textContent := fmt.Sprintf(`Continue Your Learning Journey

You're %d%% through %s.
Pick up where you left off!

Continue: https://finpath.com/learn`, progress, moduleTitle)

	return s.SendEmail(email, "", subject, htmlContent, textContent)
}

// GetMetrics returns notification service metrics
func (s *NotificationService) GetMetrics() map[string]any {
	return map[string]any{
		"enabled": s.enabled,
		"status":  "healthy",
	}
}

// Close shuts down the notification service
func (s *NotificationService) Close() error {
	// SendGrid client doesn't need explicit cleanup
	return nil
}
