// Package config handles application configuration
package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config holds all application configuration
type Config struct {
	// Application
	Environment string `mapstructure:"environment"`
	Port        int    `mapstructure:"port"`
	ServiceName string `mapstructure:"service_name"`

	// Kafka
	KafkaBootstrapServers string   `mapstructure:"kafka_bootstrap_servers"`
	KafkaGroupID          string   `mapstructure:"kafka_group_id"`
	KafkaTopics           []string `mapstructure:"kafka_topics"`

	// PostgreSQL
	DatabaseURL string `mapstructure:"database_url"`

	// Redis
	RedisURL string `mapstructure:"redis_url"`

	// PostHog Analytics
	PostHogAPIKey  string `mapstructure:"posthog_api_key"`
	PostHogHost    string `mapstructure:"posthog_host"`
	PostHogEnabled bool   `mapstructure:"posthog_enabled"`

	// SendGrid Email
	SendGridAPIKey    string `mapstructure:"sendgrid_api_key"`
	SendGridEnabled   bool   `mapstructure:"sendgrid_enabled"`
	EmailFromAddress  string `mapstructure:"email_from_address"`
	EmailFromName     string `mapstructure:"email_from_name"`

	// Rate Limiting
	RateLimitRequests int `mapstructure:"rate_limit_requests"`
	RateLimitWindow   int `mapstructure:"rate_limit_window"`

	// Feature Flags
	EnableNotifications bool `mapstructure:"enable_notifications"`
	EnableAnalytics     bool `mapstructure:"enable_analytics"`
	EnableAuditLog      bool `mapstructure:"enable_audit_log"`
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	v := viper.New()

	// Set defaults
	v.SetDefault("environment", "development")
	v.SetDefault("port", 8081)
	v.SetDefault("service_name", "finpath-growth")

	// Kafka defaults
	v.SetDefault("kafka_bootstrap_servers", "localhost:9092")
	v.SetDefault("kafka_group_id", "finpath-growth-consumer")
	v.SetDefault("kafka_topics", []string{"finpath-user-events"})

	// Database defaults
	v.SetDefault("database_url", "postgres://finpath:finpath_secret@localhost:5432/finpath?sslmode=disable")
	v.SetDefault("redis_url", "redis://localhost:6379/1")

	// PostHog defaults
	v.SetDefault("posthog_host", "https://app.posthog.com")
	v.SetDefault("posthog_enabled", false)

	// SendGrid defaults
	v.SetDefault("sendgrid_enabled", false)
	v.SetDefault("email_from_address", "noreply@finpath.com")
	v.SetDefault("email_from_name", "FinPath")

	// Rate limiting defaults
	v.SetDefault("rate_limit_requests", 100)
	v.SetDefault("rate_limit_window", 60)

	// Feature flags defaults
	v.SetDefault("enable_notifications", true)
	v.SetDefault("enable_analytics", true)
	v.SetDefault("enable_audit_log", true)

	// Read from environment variables
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Also try to read from .env file
	v.SetConfigFile(".env")
	v.SetConfigType("env")
	_ = v.ReadInConfig() // Ignore error if file doesn't exist

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}

// IsDevelopment returns true if running in development mode
func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

// IsProduction returns true if running in production mode
func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}
