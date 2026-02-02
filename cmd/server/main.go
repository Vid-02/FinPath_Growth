// FinPath Growth - Analytics and Notifications Microservice
// Built with Go for high-performance event processing

package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/finpath/finpath-growth/internal/config"
	"github.com/finpath/finpath-growth/internal/handlers"
	"github.com/finpath/finpath-growth/internal/kafka"
	"github.com/finpath/finpath-growth/internal/services"
	"github.com/finpath/finpath-growth/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// Initialize logger
	log := logger.New()
	log.Info("Starting FinPath Growth service")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration", "error", err)
	}

	// Set Gin mode
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize services
	analyticsService, err := services.NewAnalyticsService(cfg, log)
	if err != nil {
		log.Fatal("Failed to initialize analytics service", "error", err)
	}

	notificationService, err := services.NewNotificationService(cfg, log)
	if err != nil {
		log.Fatal("Failed to initialize notification service", "error", err)
	}

	eventProcessor := services.NewEventProcessor(analyticsService, notificationService, log)

	// Initialize Kafka consumer
	kafkaConsumer, err := kafka.NewConsumer(cfg, eventProcessor, log)
	if err != nil {
		log.Fatal("Failed to initialize Kafka consumer", "error", err)
	}

	// Start Kafka consumer in background
	ctx, cancel := context.WithCancel(context.Background())
	go kafkaConsumer.Start(ctx)

	// Initialize HTTP router
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(logger.GinMiddleware(log))

	// Register handlers
	handlers.RegisterHealthHandlers(router, cfg, kafkaConsumer)
	handlers.RegisterAnalyticsHandlers(router, analyticsService)
	handlers.RegisterNotificationHandlers(router, notificationService)

	// Prometheus metrics endpoint
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Info("HTTP server starting", "port", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("HTTP server failed", "error", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Cancel Kafka consumer
	cancel()

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("Server forced to shutdown", "error", err)
	}

	// Close services
	kafkaConsumer.Close()
	analyticsService.Close()
	notificationService.Close()

	log.Info("Server exited properly")
}
