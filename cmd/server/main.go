package main

import (
	"fmt"
	"log"

	"github.com/alonstec10/notification-service/internal/api"
	"github.com/alonstec10/notification-service/internal/channels/email"
	"github.com/alonstec10/notification-service/internal/channels/stub"
	"github.com/alonstec10/notification-service/internal/config"
	"github.com/alonstec10/notification-service/internal/models"
	"github.com/alonstec10/notification-service/internal/service"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	emailSender := email.NewSender(email.Config{
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
		Username: cfg.SMTPUsername,
		Password: cfg.SMTPPassword,
		From:     cfg.SMTPFrom,
	})

	notificationService := service.New(
		emailSender,
		stub.New(models.ChannelSMS, "SMS"),
		stub.New(models.ChannelAPNS, "Apple Push Notification"),
		stub.New(models.ChannelFCM, "Firebase Cloud Messaging"),
		stub.New(models.ChannelSlack, "Slack"),
		stub.New(models.ChannelTeams, "Microsoft Teams"),
	)

	handler := api.NewHandler(notificationService)

	r := gin.Default()
	api.RegisterRoutes(r, handler)

	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("notification-service listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
