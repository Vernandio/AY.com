package handler

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/notification-service/internal/service"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/notification-service/proto"
)

type NotificationHandler struct {
    pb.UnimplementedNotificationServiceServer
    service *service.NotificationService
}

func NewNotificationHandler(service *service.NotificationService) *NotificationHandler {
    return &NotificationHandler{service: service}
}

func (h *NotificationHandler) SendNotification(ctx context.Context, req *pb.SendNotificationRequest) (*pb.SendNotificationResponse, error) {
    res, _ := h.service.SendNotification(ctx, req)

    return res, nil
}

func (h *NotificationHandler) GetNotification(ctx context.Context, req *pb.GetNotificationRequest) (*pb.GetNotificationResponse, error) {
    res, _ := h.service.GetNotification(ctx, req)

    return res, nil
}

func (h *NotificationHandler) DeleteNotification(ctx context.Context, req *pb.DeleteNotificationRequest) (*pb.DeleteNotificationResponse, error) {
    res, _ := h.service.DeleteNotification(ctx, req)

    return res, nil
}

func (h *NotificationHandler) GetNotificationSetting(ctx context.Context, req *pb.GetNotificationSettingRequest) (*pb.GetNotificationSettingResponse, error) {
    res, _ := h.service.GetNotificationSetting(ctx, req)

    return res, nil
}

func (h *NotificationHandler) SetNotificationSetting(ctx context.Context, req *pb.SetNotificationSettingRequest) (*pb.SetNotificationSettingResponse, error) {
    res, _ := h.service.SetNotificationSetting(ctx, req)

    return res, nil
}

func (h *NotificationHandler) CreateNotificationSetting(ctx context.Context, req *pb.CreateNotificationSettingRequest) (*pb.CreateNotificationSettingResponse, error) {
    res, _ := h.service.CreateNotificationSetting(ctx, req)

    return res, nil
}