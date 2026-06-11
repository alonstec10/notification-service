package service

import (
	"context"
	"fmt"
	"time"

	"github.com/alonstec10/notification-service/internal/channels"
	"github.com/alonstec10/notification-service/internal/models"
	"github.com/google/uuid"
)

type NotificationService struct {
	senders map[models.Channel]channels.Sender
}

func New(senders ...channels.Sender) *NotificationService {
	m := make(map[models.Channel]channels.Sender, len(senders))
	for _, s := range senders {
		m[s.Channel()] = s
	}
	return &NotificationService{senders: m}
}

func (s *NotificationService) Send(ctx context.Context, req models.NotificationRequest) (models.NotificationResponse, error) {
	if req.Priority == "" {
		req.Priority = models.PriorityNormal
	}

	if req.ScheduledAt != nil && req.ScheduledAt.After(time.Now()) {
		return models.NotificationResponse{}, fmt.Errorf("scheduled delivery is not yet supported")
	}

	sender, ok := s.senders[req.Channel]
	if !ok {
		return models.NotificationResponse{}, fmt.Errorf("unsupported channel: %s", req.Channel)
	}

	message, err := sender.Send(ctx, req)
	if err != nil {
		return models.NotificationResponse{}, err
	}

	return models.NotificationResponse{
		ID:        uuid.NewString(),
		Channel:   req.Channel,
		Status:    "sent",
		Message:   message,
		CreatedAt: time.Now().UTC(),
	}, nil
}
