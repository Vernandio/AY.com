package handler

import (
	"context"
	"net/http"

	"github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/internal/client"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/proto"
	"github.com/gin-gonic/gin"
)

type NotificationHandler struct{}

func NewNotificationHandler() *NotificationHandler {
    client.InitNotificationClient()
    return &NotificationHandler{}
}

// SendNotification sends a notification to a user
// @Summary Send a notification to a user
// @Description Send a notification to a user with content
// @Accept json
// @Produce json
// @Param body body proto.CreateNotificationSettingRequest true "Request Body for Sending Notification"
// @Success 200 {object} proto.CreateNotificationSettingResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.CreateNotificationSettingResponse
// @Router /send-notification [post]
func (h *NotificationHandler) SendNotification(c *gin.Context) {
	var req pb.SendNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := client.NotificationClient.SendNotification(context.Background(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

// CreateNotificationSetting creates notification settings for a user
// @Summary Create notification settings for a user
// @Description Create notification settings like "like", "repost", etc.
// @Accept json
// @Produce json
// @Param body body proto.CreateNotificationSettingRequest true "Request Body for Creating Notification Settings"
// @Success 200 {object} proto.CreateNotificationSettingResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.CreateNotificationSettingResponse
// @Router /create-notification-setting [post]
func (h *NotificationHandler) CreateNotificationSetting(c *gin.Context) {
	var req pb.CreateNotificationSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := client.NotificationClient.CreateNotificationSetting(context.Background(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

// DeleteNotification deletes a notification for a user
// @Summary Delete a notification
// @Description Delete a specific notification by its ID
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Success 200 {object} proto.DeleteNotificationResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.DeleteNotificationResponse
// @Router /delete-notification/{userid} [delete]
func (h *NotificationHandler) DeleteNotification(c *gin.Context) {
	notificationID := c.Param("notificationid")
	if notificationID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Notification ID is required"})
		return
	}

	req := &pb.DeleteNotificationRequest{
		NotificationId: notificationID,
	}

	res, err := client.NotificationClient.DeleteNotification(context.Background(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

// UpdateNotificationSetting updates notification settings for a user
// @Summary Update notification settings for a user
// @Description Update settings like "like", "repost", etc. for a user
// @Accept json
// @Produce json
// @Param body body proto.SetNotificationSettingRequest true "Request Body for Updating Notification Settings"
// @Success 200 {object} proto.SetNotificationSettingResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.SetNotificationSettingResponse
// @Router /update-notification-setting [patch]
func (h *NotificationHandler) UpdateNotificationSetting(c *gin.Context) {
	var req pb.SetNotificationSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := client.NotificationClient.SetNotificationSetting(context.Background(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetNotification retrieves notifications for a user
// @Summary Get all notifications for a user
// @Description Retrieve notifications for a specific user by user ID
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Success 200 {object} proto.GetNotificationResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetNotificationResponse
// @Router /get-notification/{userid} [get]
func (h *NotificationHandler) GetNotification(c *gin.Context) {
	userID := c.Param("userid")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	req := &pb.GetNotificationRequest{
		UserId: userID,
	}

	res, err := client.NotificationClient.GetNotification(context.Background(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetNotificationSetting retrieves notification settings for a user
// @Summary Get notification settings for a user
// @Description Retrieve notification settings like "like", "repost", etc. for a user
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Success 200 {object} proto.CreateNotificationSettingResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.CreateNotificationSettingResponse
// @Router /get-notification-setting/{userid} [get]
func (h *NotificationHandler) GetNotificationSetting(c *gin.Context) {
	userID := c.Param("userid")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	req := &pb.GetNotificationSettingRequest{
		UserId: userID,
	}

	res, err := client.NotificationClient.GetNotificationSetting(context.Background(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}
