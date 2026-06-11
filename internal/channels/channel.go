package channels

import (
	"context"

	"github.com/alonstec10/notification-service/internal/models"
)

type Sender interface {
	Channel() models.Channel
	Send(ctx context.Context, req models.NotificationRequest) (string, error)
}
