// Package handlers contains HTTP request handlers
package handlers

import (
	"net/http"
	"time"

	"github.com/finpath/finpath-growth/internal/config"
	"github.com/finpath/finpath-growth/internal/kafka"
	"github.com/finpath/finpath-growth/internal/services"
	"github.com/finpath/finpath-growth/pkg/response"
	"github.com/gin-gonic/gin"
)

// RegisterHealthHandlers registers health check endpoints
func RegisterHealthHandlers(r *gin.Engine, cfg *config.Config, kafkaConsumer *kafka.Consumer) {
	// Liveness probe
	r.GET("/health/live", func(c *gin.Context) {
		response.Success(c, http.StatusOK, gin.H{
			"status":    "alive",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})

	// Readiness probe
	r.GET("/health/ready", func(c *gin.Context) {
		status := "ready"
		httpStatus := http.StatusOK

		components := gin.H{
			"kafka": gin.H{
				"status": "healthy",
			},
		}

		if !kafkaConsumer.IsHealthy() {
			status = "not_ready"
			httpStatus = http.StatusServiceUnavailable
			components["kafka"] = gin.H{
				"status": "unhealthy",
			}
		}

		response.Success(c, httpStatus, gin.H{
			"status":      status,
			"version":     "1.0.0",
			"environment": cfg.Environment,
			"timestamp":   time.Now().UTC().Format(time.RFC3339),
			"components":  components,
		})
	})

	// Detailed health
	r.GET("/health", func(c *gin.Context) {
		response.Success(c, http.StatusOK, gin.H{
			"status":      "healthy",
			"version":     "1.0.0",
			"service":     cfg.ServiceName,
			"environment": cfg.Environment,
			"features": gin.H{
				"analytics":     cfg.EnableAnalytics,
				"notifications": cfg.EnableNotifications,
				"audit_log":     cfg.EnableAuditLog,
			},
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})
}

// RegisterAnalyticsHandlers registers analytics-related endpoints
func RegisterAnalyticsHandlers(r *gin.Engine, analyticsService *services.AnalyticsService) {
	analytics := r.Group("/api/v1/analytics")
	{
		// Get analytics status
		analytics.GET("/status", func(c *gin.Context) {
			metrics := analyticsService.GetMetrics()
			response.Success(c, http.StatusOK, metrics)
		})

		// Manual event tracking (for debugging/testing)
		analytics.POST("/track", func(c *gin.Context) {
			var req struct {
				DistinctID string         `json:"distinctId" binding:"required"`
				Event      string         `json:"event" binding:"required"`
				Properties map[string]any `json:"properties"`
			}

			if err := c.ShouldBindJSON(&req); err != nil {
				response.Error(c, http.StatusBadRequest, "Invalid request body", err.Error())
				return
			}

			// This endpoint would typically be protected
			// For now, just log that it would track
			response.Success(c, http.StatusOK, gin.H{
				"message":    "Event tracking endpoint (use Kafka for production)",
				"distinctId": req.DistinctID,
				"event":      req.Event,
			})
		})
	}
}

// RegisterNotificationHandlers registers notification-related endpoints
func RegisterNotificationHandlers(r *gin.Engine, notificationService *services.NotificationService) {
	notifications := r.Group("/api/v1/notifications")
	{
		// Get notification service status
		notifications.GET("/status", func(c *gin.Context) {
			metrics := notificationService.GetMetrics()
			response.Success(c, http.StatusOK, metrics)
		})

		// Send test email (for debugging)
		notifications.POST("/test", func(c *gin.Context) {
			var req struct {
				Email   string `json:"email" binding:"required,email"`
				Type    string `json:"type" binding:"required"`
			}

			if err := c.ShouldBindJSON(&req); err != nil {
				response.Error(c, http.StatusBadRequest, "Invalid request body", err.Error())
				return
			}

			var err error
			switch req.Type {
			case "welcome":
				err = notificationService.SendWelcomeEmail("test-user", req.Email)
			default:
				response.Error(c, http.StatusBadRequest, "Unknown notification type", nil)
				return
			}

			if err != nil {
				response.Error(c, http.StatusInternalServerError, "Failed to send notification", err.Error())
				return
			}

			response.Success(c, http.StatusOK, gin.H{
				"message": "Test notification sent",
				"email":   req.Email,
				"type":    req.Type,
			})
		})
	}
}
