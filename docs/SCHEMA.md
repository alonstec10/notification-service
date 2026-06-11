# Notification Service Schema

This document defines the unified request/response contract for sending notifications across all supported channels.

## Overview

Every notification uses the same top-level envelope. Channel-specific fields live inside `recipient` and `content`.

```mermaid
flowchart LR
    Client --> API["POST /api/v1/notifications"]
    API --> Router["Channel Router"]
    Router --> Email
    Router --> SMS
    Router --> APNS
    Router --> FCM
    Router --> Slack
    Router --> Teams
```

## Supported Channels

| Channel | Value   | Status        | Provider (planned)        |
|---------|---------|---------------|---------------------------|
| Email   | `email` | Implemented   | SMTP                      |
| SMS     | `sms`   | Planned       | Twilio / AWS SNS          |
| iOS     | `apns`  | Planned       | Apple Push Notification   |
| Android | `fcm`   | Planned       | Firebase Cloud Messaging  |
| Slack   | `slack` | Planned       | Slack Web API / Webhook   |
| Teams   | `teams` | Planned       | Microsoft Teams Webhook   |

---

## Unified Request Schema

### `NotificationRequest`

| Field         | Type     | Required | Description                                      |
|---------------|----------|----------|--------------------------------------------------|
| `channel`     | string   | yes      | One of: `email`, `sms`, `apns`, `fcm`, `slack`, `teams` |
| `recipient`   | object   | yes      | Channel-specific delivery target                 |
| `content`     | object   | yes      | Channel-specific message payload                 |
| `metadata`    | object   | no       | Key/value tags for tracing (e.g. `correlation_id`) |
| `priority`    | string   | no       | `normal` (default) or `high`                     |
| `scheduled_at`| string   | no       | ISO 8601 UTC timestamp for deferred delivery     |

### Example (base envelope)

```json
{
  "channel": "email",
  "recipient": {},
  "content": {},
  "metadata": {
    "correlation_id": "order-12345",
    "source": "billing-service"
  },
  "priority": "normal"
}
```

---

## Channel Schemas

### Email (`email`) — Implemented

**`recipient`**

| Field  | Type            | Required | Description                    |
|--------|-----------------|----------|--------------------------------|
| `to`   | string \| array | yes      | Primary recipient(s)           |
| `cc`   | array           | no       | Carbon copy recipients         |
| `bcc`  | array           | no       | Blind carbon copy recipients   |
| `from` | string          | no       | Override default sender address|

**`content`**

| Field       | Type   | Required | Description                          |
|-------------|--------|----------|--------------------------------------|
| `subject`   | string | yes      | Email subject line                   |
| `body_text` | string | no*      | Plain-text body                      |
| `body_html` | string | no*      | HTML body                            |

\* At least one of `body_text` or `body_html` is required.

```json
{
  "channel": "email",
  "recipient": {
    "to": ["user@example.com"],
    "cc": ["manager@example.com"]
  },
  "content": {
    "subject": "Your order has shipped",
    "body_text": "Your order #12345 is on its way.",
    "body_html": "<p>Your order <strong>#12345</strong> is on its way.</p>"
  },
  "metadata": {
    "order_id": "12345"
  }
}
```

---

### SMS (`sms`) — Planned

**`recipient`**

| Field   | Type   | Required | Description              |
|---------|--------|----------|--------------------------|
| `phone` | string | yes      | E.164 format, e.g. `+15551234567` |

**`content`**

| Field  | Type   | Required | Description        |
|--------|--------|----------|--------------------|
| `body` | string | yes      | SMS message (≤1600 chars recommended) |

```json
{
  "channel": "sms",
  "recipient": {
    "phone": "+15551234567"
  },
  "content": {
    "body": "Your verification code is 482910."
  }
}
```

---

### Apple Push (`apns`) — Planned

**`recipient`**

| Field          | Type   | Required | Description                    |
|----------------|--------|----------|--------------------------------|
| `device_token` | string | yes      | APNs device token              |
| `topic`        | string | no       | Bundle ID override             |

**`content`**

| Field   | Type   | Required | Description                          |
|---------|--------|----------|--------------------------------------|
| `title` | string | no       | Notification title                   |
| `body`  | string | yes      | Notification body                    |
| `badge` | int    | no       | App icon badge count                 |
| `sound` | string | no       | Sound name (default: `default`)      |
| `data`  | object | no       | Custom key/value payload for the app |

```json
{
  "channel": "apns",
  "recipient": {
    "device_token": "abc123..."
  },
  "content": {
    "title": "New message",
    "body": "You have a new chat message.",
    "badge": 1,
    "sound": "default",
    "data": {
      "conversation_id": "conv-99"
    }
  }
}
```

---

### Android Push (`fcm`) — Planned

**`recipient`**

| Field        | Type   | Required | Description                          |
|--------------|--------|----------|--------------------------------------|
| `token`      | string | yes*     | FCM registration token               |
| `topic`      | string | yes*     | FCM topic name (alternative to token)|
| `condition`  | string | yes*     | FCM condition expression             |

\* Provide exactly one of `token`, `topic`, or `condition`.

**`content`**

| Field            | Type   | Required | Description                    |
|------------------|--------|----------|--------------------------------|
| `title`          | string | no       | Notification title             |
| `body`           | string | yes      | Notification body              |
| `image_url`      | string | no       | Rich notification image        |
| `data`           | object | no       | Custom data payload            |
| `android_channel`| string | no       | Android notification channel ID|

```json
{
  "channel": "fcm",
  "recipient": {
    "token": "fcm-device-token..."
  },
  "content": {
    "title": "Delivery update",
    "body": "Your package arrives today.",
    "data": {
      "tracking_id": "1Z999..."
    }
  }
}
```

---

### Slack (`slack`) — Planned

**`recipient`** — provide one delivery method:

| Field          | Type   | Required | Description                          |
|----------------|--------|----------|--------------------------------------|
| `channel_id`   | string | yes*     | Slack channel ID (uses Bot token)    |
| `user_id`      | string | yes*     | Slack user ID for DM (uses Bot token)|
| `webhook_url`  | string | yes*     | Incoming webhook URL                 |

**`content`**

| Field    | Type   | Required | Description                    |
|----------|--------|----------|--------------------------------|
| `text`   | string | yes*     | Fallback plain text            |
| `blocks` | array  | no       | Slack Block Kit blocks         |
| `attachments` | array | no    | Legacy attachments             |

```json
{
  "channel": "slack",
  "recipient": {
    "channel_id": "C01234567"
  },
  "content": {
    "text": "Deploy completed successfully.",
    "blocks": [
      {
        "type": "section",
        "text": {
          "type": "mrkdwn",
          "text": "*Deploy* completed for `billing-service`"
        }
      }
    ]
  }
}
```

---

### Microsoft Teams (`teams`) — Planned

**`recipient`**

| Field         | Type   | Required | Description                    |
|---------------|--------|----------|--------------------------------|
| `webhook_url` | string | yes      | Teams Incoming Webhook URL     |

**`content`**

| Field         | Type   | Required | Description                    |
|---------------|--------|----------|--------------------------------|
| `title`       | string | no       | Card title                     |
| `text`        | string | yes      | Message body (Markdown supported) |
| `theme_color` | string | no       | Hex accent color, e.g. `0078D4`|
| `sections`    | array  | no       | MessageCard sections           |

```json
{
  "channel": "teams",
  "recipient": {
    "webhook_url": "https://outlook.office.com/webhook/..."
  },
  "content": {
    "title": "Build Failed",
    "text": "CI pipeline failed on branch `main`.",
    "theme_color": "FF0000"
  }
}
```

---

## Response Schema

### Success — `202 Accepted`

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "channel": "email",
  "status": "sent",
  "message": "email sent to user@example.com",
  "created_at": "2026-06-11T12:00:00Z"
}
```

### Error — `400 Bad Request`

```json
{
  "error": "notification failed",
  "details": "content.subject is required"
}
```

---

## API Endpoints

| Method | Path                    | Description              |
|--------|-------------------------|--------------------------|
| GET    | `/health`               | Service health check     |
| GET    | `/api/v1/channels`      | List channels + status   |
| POST   | `/api/v1/notifications` | Send a notification      |

---

## Environment Configuration

### Email (SMTP) — required for email channel

| Variable        | Default                  | Description              |
|-----------------|--------------------------|--------------------------|
| `SMTP_HOST`     | `localhost`              | SMTP server hostname     |
| `SMTP_PORT`     | `1025`                   | SMTP server port         |
| `SMTP_USERNAME` | _(empty)_                | SMTP auth username       |
| `SMTP_PASSWORD` | _(empty)_                | SMTP auth password       |
| `SMTP_FROM`     | `notifications@localhost`| Default From address     |
| `PORT`          | `8080`                   | HTTP server port         |

### Planned channel credentials

| Channel | Variables (planned)                              |
|---------|--------------------------------------------------|
| SMS     | `TWILIO_ACCOUNT_SID`, `TWILIO_AUTH_TOKEN`, `TWILIO_FROM_NUMBER` |
| APNS    | `APNS_KEY_ID`, `APNS_TEAM_ID`, `APNS_BUNDLE_ID`, `APNS_KEY_PATH` |
| FCM     | `FCM_PROJECT_ID`, `FCM_CREDENTIALS_PATH`       |
| Slack   | `SLACK_BOT_TOKEN`                                |
| Teams   | _(per-request webhook URL)_                      |

---

## Implementation Notes

1. **Extensibility** — Each channel implements the `channels.Sender` interface. Add a new sender and register it in `cmd/server/main.go`.
2. **Validation** — Channel-specific validation happens inside each sender. The API layer validates the unified envelope shape only.
3. **Idempotency** — Future: accept `metadata.idempotency_key` to deduplicate retries.
4. **Scheduling** — `scheduled_at` is defined in the schema but not yet implemented; requests with future timestamps are rejected.
5. **Local dev** — Use [MailHog](https://github.com/mailhog/MailHog) or [Mailpit](https://mailpit.axllent.org/) on port `1025` for SMTP testing.
