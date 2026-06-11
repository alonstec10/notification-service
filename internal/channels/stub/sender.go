package stub

import (
	"context"
	"fmt"

	"github.com/alonstec10/notification-service/internal/models"
)

type Sender struct {
	channel models.Channel
	name    string
}

func New(channel models.Channel, name string) *Sender {
	return &Sender{channel: channel, name: name}
}

func (s *Sender) Channel() models.Channel {
	return s.channel
}

func (s *Sender) Send(ctx context.Context, req models.NotificationRequest) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("%s channel is not yet implemented", s.name)
}
