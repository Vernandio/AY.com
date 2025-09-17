package service

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/notification-service/internal/model"
	"github.com/Acad600-TPA/WEB-DO-242/backend/notification-service/internal/repository"
	"github.com/Acad600-TPA/WEB-DO-242/backend/notification-service/internal/utils"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/notification-service/proto"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type NotificationService struct {
    notification_repo *repository.NotificationRepository
	notification_setting_repo *repository.NotificationSettingRepository
	cache *redis.Client
}

func NewNotificationService(notification_repo *repository.NotificationRepository, notification_setting_repo *repository.NotificationSettingRepository, cache *redis.Client) *NotificationService {
    return &NotificationService{
		notification_repo: notification_repo,
		notification_setting_repo: notification_setting_repo,
        cache: cache,
    }
}

func (s *NotificationService) SendNotification(ctx context.Context, req *pb.SendNotificationRequest) (*pb.SendNotificationResponse, error) {
	notificationID := uuid.New().String()

	notification := &model.Notification{
		ID:        notificationID,
		UserID:    req.UserId,
		Content:   req.Content,
		Type:      req.Type,
		ItemID:    req.ItemId,
	}

	if err := s.notification_repo.SendNotification(ctx, notification); err != nil {
		utils.Logger.Error("Failed to create notification", zap.Error(err))
		return &pb.SendNotificationResponse{
			Success: false,
			Message: "Failed to create notification",
		}, nil
	}

	utils.Logger.Info("Notification created successfully", zap.String("notification_id", notificationID))
	return &pb.SendNotificationResponse{
		Success: true,
		Message: "Notification created successfully",
	}, nil
}

func (s *NotificationService) GetNotification(ctx context.Context, req *pb.GetNotificationRequest) (*pb.GetNotificationResponse, error) {
	notifications, err := s.notification_repo.GetNotifications(ctx, req.UserId)
	if err != nil {
		utils.Logger.Error("Failed to get notifications", zap.Error(err))
		return &pb.GetNotificationResponse{
			Success: false,
			Message: "Failed to get notifications",
		}, nil
	}

	var pbNotifications []*pb.Notification
	for _, notification := range notifications {
		pbNotification := &pb.Notification{
			Id:      notification.ID,
			Content: notification.Content,
			SentAt: notification.SentAt.Format("2006-01-02 15:04:05"),
			Type:   notification.Type,
			ItemId: notification.ItemID,
		}
		pbNotifications = append(pbNotifications, pbNotification)
	}

	utils.Logger.Info("Notifications retrieved successfully", zap.String("user_id", req.UserId))
	return &pb.GetNotificationResponse{
		Success:    true,
		Message:    "Notifications retrieved successfully",
		Notification: pbNotifications,
	}, nil
}

func (s *NotificationService) DeleteNotification(ctx context.Context, req *pb.DeleteNotificationRequest) (*pb.DeleteNotificationResponse, error) {
	if err := s.notification_repo.DeleteNotification(ctx, req.NotificationId); err != nil {
		utils.Logger.Error("Failed to delete notification", zap.Error(err))
		return &pb.DeleteNotificationResponse{
			Success: false,
			Message: "Failed to delete notification",
		}, nil
	}

	utils.Logger.Info("Notification deleted successfully", zap.String("notification_id", req.NotificationId))
	return &pb.DeleteNotificationResponse{
		Success: true,
		Message: "Notification deleted successfully",
	}, nil
}

func (s *NotificationService) GetNotificationSetting(ctx context.Context, req *pb.GetNotificationSettingRequest) (*pb.GetNotificationSettingResponse, error) {
	setting, err := s.notification_setting_repo.GetNotificationSetting(ctx, req.UserId)
	if err != nil {
		utils.Logger.Error("Failed to get notification setting", zap.Error(err))
		return &pb.GetNotificationSettingResponse{
			Success: false,
			Message: "Failed to get notification setting",
		}, nil
	}

	if setting == nil {
		return &pb.GetNotificationSettingResponse{
			Success: false,
			Message: "Notification setting not found for user",
		}, nil
	}

	pbSetting := &pb.NotificationSetting{
		UserId:     setting.UserID,
		IsLike:     setting.IsLike,
		IsRepost:   setting.IsRepost,
		IsFollow:   setting.IsFollow,
		IsMention:  setting.IsMention,
		IsCommunity: setting.IsCommunity,
	}

	utils.Logger.Info("Notification settings retrieved successfully", zap.String("user_id", req.UserId))
	return &pb.GetNotificationSettingResponse{
		Success: true,
		Message: "Notification settings retrieved successfully",
		NotificationSetting: pbSetting,
	}, nil
}

func (s *NotificationService) SetNotificationSetting(ctx context.Context, req *pb.SetNotificationSettingRequest) (*pb.SetNotificationSettingResponse, error) {
	setting := &model.NotificationSettings{
		UserID:     req.UserId,
		IsLike:     req.IsLike,
		IsRepost:   req.IsRepost,
		IsFollow:   req.IsFollow,
		IsMention: req.IsMention,
		IsCommunity: req.IsCommunity,
	}

	if err := s.notification_setting_repo.SetNotificationSetting(ctx, setting); err != nil {
		utils.Logger.Error("Failed to update notification setting", zap.Error(err))
		return &pb.SetNotificationSettingResponse{
			Success: false,
			Message: "Failed to update notification setting",
		}, nil
	}

	utils.Logger.Info("Notification setting updated successfully", zap.String("user_id", req.UserId))
	return &pb.SetNotificationSettingResponse{
		Success: true,
		Message: "Notification setting updated successfully",
	}, nil
}

func (s *NotificationService) CreateNotificationSetting(ctx context.Context, req *pb.CreateNotificationSettingRequest) (*pb.CreateNotificationSettingResponse, error) {
	setting := &model.NotificationSettings{
		UserID:     req.UserId,
		IsLike:     true,
		IsRepost:   true,
		IsFollow:   true,
		IsMention: true,
		IsCommunity: true,
	}

	if err := s.notification_setting_repo.CreateNotificationSetting(ctx, setting); err != nil {
		utils.Logger.Error("Failed to create notification setting", zap.Error(err))
		return &pb.CreateNotificationSettingResponse{
			Success: false,
			Message: "Failed to create notification setting",
		}, nil
	}

	utils.Logger.Info("Notification setting created successfully", zap.String("user_id", req.UserId))
	return &pb.CreateNotificationSettingResponse{
		Success: true,
		Message: "Notification setting created successfully",
	}, nil
}