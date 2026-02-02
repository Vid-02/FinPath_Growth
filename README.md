# FinPath Growth - GrowthLoop

[![Go](https://img.shields.io/badge/Go-1.21-00ADD8.svg)](https://golang.org/)
[![Kafka](https://img.shields.io/badge/Kafka-3.5-black.svg)](https://kafka.apache.org/)
[![PostHog](https://img.shields.io/badge/PostHog-Analytics-blue.svg)](https://posthog.com/)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**High-performance analytics and notification microservice** for FinPath — processes user events, tracks analytics, and sends notifications.

## 🎯 Purpose

GrowthLoop handles:
- **Event Processing** — Consumes events from Kafka
- **Analytics Tracking** — Sends events to PostHog
- **Email Notifications** — Sends emails via SendGrid
- **User Engagement** — Calculates engagement scores
- **Growth Automation** — Triggers retention campaigns

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                         GrowthLoop                                  │
├─────────────────────────────────────────────────────────────────────┤
│                                                                     │
│  ┌──────────────┐     ┌──────────────┐     ┌──────────────┐        │
│  │    Kafka     │     │    Event     │     │   Services   │        │
│  │   Consumer   │ ──▶ │  Processor   │ ──▶ │              │        │
│  └──────────────┘     └──────────────┘     └──────┬───────┘        │
│                                                    │                │
│         ┌──────────────────────────────────────────┼────────┐      │
│         ▼                    ▼                     ▼        │      │
│  ┌────────────┐      ┌────────────┐       ┌────────────┐   │      │
│  │  PostHog   │      │  SendGrid  │       │   Redis    │   │      │
│  │ Analytics  │      │   Email    │       │   Cache    │   │      │
│  └────────────┘      └────────────┘       └────────────┘   │      │
│                                                             │      │
│  ┌─────────────────────────────────────────────────────────┘      │
│  │              Prometheus Metrics                                 │
│  └─────────────────────────────────────────────────────────────────┤
└─────────────────────────────────────────────────────────────────────┘
```

## 🛠️ Tech Stack

| Technology | Purpose |
|------------|---------|
| **Go 1.21** | High-performance runtime |
| **Gin** | HTTP framework |
| **Kafka-go** | Kafka consumer |
| **PostHog** | Product analytics |
| **SendGrid** | Transactional email |
| **Prometheus** | Metrics |
| **Zap** | Structured logging |

## 🚀 Quick Start

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- Kafka (or use docker-compose)

### 1. Clone and Setup

```bash
git clone https://github.com/yourusername/finpath-growth.git
cd finpath-growth
cp .env.example .env
```

### 2. Run with Docker

```bash
# Start all dependencies + service
docker-compose up -d

# View logs
docker-compose logs -f finpath-growth
```

### 3. Or Run Locally

```bash
# Start dependencies
docker-compose up -d kafka redis

# Run the service
go run cmd/server/main.go
```

### 4. Verify

```bash
# Health check
curl http://localhost:8081/health/live

# Detailed health
curl http://localhost:8081/health
```

## 📁 Project Structure

```
finpath-growth/
├── cmd/
│   └── server/
│       └── main.go           # Entry point
├── internal/
│   ├── config/
│   │   └── config.go         # Configuration
│   ├── handlers/
│   │   └── handlers.go       # HTTP handlers
│   ├── kafka/
│   │   └── consumer.go       # Kafka consumer
│   ├── models/
│   │   └── events.go         # Event types
│   └── services/
│       ├── analytics.go      # PostHog integration
│       ├── event_processor.go # Event routing
│       └── notifications.go  # SendGrid integration
├── pkg/
│   ├── logger/
│   │   └── logger.go         # Structured logging
│   └── response/
│       └── response.go       # HTTP responses
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── go.sum
```

## 📨 Event Types

| Event | Description | Actions |
|-------|-------------|---------|
| `USER_CREATED` | New user signup | Analytics + Welcome email |
| `USER_LOGIN` | User login | Analytics |
| `PROFILE_UPDATED` | Profile change | Analytics |
| `GOAL_CREATED` | New goal | Analytics |
| `GOAL_COMPLETED` | Goal achieved | Analytics + Congrats email |
| `LEARNING_STARTED` | Module started | Analytics |
| `LEARNING_COMPLETED` | Module finished | Analytics + Check milestones |
| `CHAT_MESSAGE` | AI chat | Analytics |
| `FEEDBACK_GIVEN` | User feedback | Analytics |

## 🔌 API Endpoints

### Health

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health/live` | Liveness probe |
| GET | `/health/ready` | Readiness probe |
| GET | `/health` | Detailed health |

### Analytics

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/analytics/status` | Analytics status |
| POST | `/api/v1/analytics/track` | Manual tracking |

### Notifications

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/notifications/status` | Notification status |
| POST | `/api/v1/notifications/test` | Send test email |

### Metrics

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/metrics` | Prometheus metrics |

## 📊 Metrics

Prometheus metrics exposed at `/metrics`:

```
# Events tracked
finpath_events_tracked_total{event_type="user_signed_up"} 42

# Event tracking errors
finpath_events_tracking_errors_total{event_type="user_signed_up"} 0

# Tracking duration
finpath_events_tracking_duration_seconds_bucket{event_type="user_signed_up",le="0.1"} 40

# Notifications sent
finpath_notifications_sent_total{type="welcome",status="sent"} 42
```

## 🔧 Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | 8081 | HTTP port |
| `KAFKA_BOOTSTRAP_SERVERS` | localhost:9092 | Kafka servers |
| `KAFKA_TOPICS` | finpath-user-events | Topics to consume |
| `POSTHOG_ENABLED` | false | Enable PostHog |
| `POSTHOG_API_KEY` | - | PostHog API key |
| `SENDGRID_ENABLED` | false | Enable SendGrid |
| `SENDGRID_API_KEY` | - | SendGrid API key |

## 📧 Email Templates

Built-in email templates:
- **Welcome** — Onboarding new users
- **Goal Completed** — Celebrating achievements
- **Goal Reminder** — Approaching deadlines
- **Learning Reminder** — Continue learning nudge

## 🧪 Testing

```bash
# Run all tests
go test ./...

# With coverage
go test -cover ./...

# Verbose
go test -v ./...
```

## 🐳 Docker

```bash
# Build
docker build -t finpath-growth:latest .

# Run
docker run -p 8081:8081 \
  -e KAFKA_BOOTSTRAP_SERVERS=host.docker.internal:9092 \
  finpath-growth:latest
```

## 📈 Scaling

For high-volume event processing:

1. **Horizontal scaling** — Run multiple instances
2. **Partition assignment** — Kafka handles partition distribution
3. **Batch processing** — Events are batched for analytics

```bash
# Run 3 instances
docker-compose up -d --scale finpath-growth=3
```

## 📄 License

MIT License - see [LICENSE](LICENSE) for details.

---

**Built with ❤️ for FinPath analytics and growth**
