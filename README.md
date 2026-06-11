# Notification Service

A multi-channel notification API built in Go with [Gin](https://github.com/gin-gonic/gin). Send messages via email, SMS, push notifications, Slack, and Microsoft Teams through a single unified API.

## Status

| Channel | Status        |
|---------|---------------|
| Email   | ✅ Implemented |
| SMS     | 🔜 Planned     |
| APNS    | 🔜 Planned     |
| FCM     | 🔜 Planned     |
| Slack   | 🔜 Planned     |
| Teams   | 🔜 Planned     |

See [docs/SCHEMA.md](docs/SCHEMA.md) for the full request/response schema for every channel.

## Quick Start

### Prerequisites

- Go 1.22+
- An SMTP server for email (e.g. [Mailpit](https://mailpit.axllent.org/) for local dev)

### Run locally

```bash
# Start Mailpit (optional, for local email testing)
docker run -d -p 1025:1025 -p 8025:8025 axllent/mailpit

# Configure and run
export SMTP_HOST=localhost
export SMTP_PORT=1025
export SMTP_FROM=notifications@example.com

go run ./cmd/server
```

### Send a test email

```bash
curl -X POST http://localhost:8080/api/v1/notifications \
  -H "Content-Type: application/json" \
  -d '{
    "channel": "email",
    "recipient": {
      "to": ["user@example.com"]
    },
    "content": {
      "subject": "Hello from notification-service",
      "body_text": "This is a test notification.",
      "body_html": "<p>This is a <strong>test</strong> notification.</p>"
    }
  }'
```

### API Endpoints

| Method | Path                    | Description         |
|--------|-------------------------|---------------------|
| GET    | `/health`               | Health check        |
| GET    | `/api/v1/channels`      | List channels       |
| POST   | `/api/v1/notifications` | Send notification   |

## Project Structure

```
cmd/server/          Entry point
internal/
  api/               Gin HTTP handlers and routes
  channels/          Per-channel sender implementations
    email/           SMTP email sender (implemented)
    stub/            Placeholder for planned channels
  config/            Environment configuration
  models/            Request/response types
  service/           Notification routing logic
docs/
  SCHEMA.md          Full API schema documentation
```

## Configuration

| Variable        | Default                  | Description         |
|-----------------|--------------------------|---------------------|
| `PORT`          | `8080`                   | HTTP port           |
| `SMTP_HOST`     | `localhost`              | SMTP host           |
| `SMTP_PORT`     | `1025`                   | SMTP port           |
| `SMTP_USERNAME` | _(empty)_                | SMTP username       |
| `SMTP_PASSWORD` | _(empty)_                | SMTP password       |
| `SMTP_FROM`     | `notifications@localhost`| Default sender      |

## License

MIT
