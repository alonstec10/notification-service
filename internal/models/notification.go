package models

import "time"

type Channel string

const (
	ChannelEmail Channel = "email"
	ChannelSMS   Channel = "sms"
	ChannelAPNS  Channel = "apns"
	ChannelFCM   Channel = "fcm"
	ChannelSlack Channel = "slack"
	ChannelTeams Channel = "teams"
)

type Priority string

const (
	PriorityNormal Priority = "normal"
	PriorityHigh   Priority = "high"
)

type NotificationRequest struct {
	Channel     Channel                `json:"channel" binding:"required"`
	Recipient   map[string]interface{} `json:"recipient" binding:"required"`
	Content     map[string]interface{} `json:"content" binding:"required"`
	Metadata    map[string]string      `json:"metadata,omitempty"`
	Priority    Priority               `json:"priority,omitempty"`
	ScheduledAt *time.Time             `json:"scheduled_at,omitempty"`
}

type NotificationResponse struct {
	ID        string    `json:"id"`
	Channel   Channel   `json:"channel"`
	Status    string    `json:"status"`
	Message   string    `json:"message,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}
