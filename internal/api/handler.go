package api

import (
	"net/http"

	"github.com/alonstec10/notification-service/internal/models"
	"github.com/alonstec10/notification-service/internal/service"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	notifications *service.NotificationService
}

func NewHandler(notifications *service.NotificationService) *Handler {
	return &Handler{notifications: notifications}
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "notification-service",
	})
}

func (h *Handler) SendNotification(c *gin.Context) {
	var req models.NotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid request",
			Details: err.Error(),
		})
		return
	}

	resp, err := h.notifications.Send(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "notification failed",
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, resp)
}

func (h *Handler) ListChannels(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"channels": []gin.H{
			{"name": "email", "status": "implemented"},
			{"name": "sms", "status": "planned"},
			{"name": "apns", "status": "planned"},
			{"name": "fcm", "status": "planned"},
			{"name": "slack", "status": "planned"},
			{"name": "teams", "status": "planned"},
		},
	})
}
