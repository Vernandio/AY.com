package repository

import (
	"context"
	"github.com/Acad600-TPA/WEB-DO-242/backend/notification-service/internal/model"
	"gorm.io/gorm"
)

type NotificationRepository struct {
	db *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) SendNotification(ctx context.Context, notification *model.Notification) error {
	if err := r.db.WithContext(ctx).Create(notification).Error; err != nil {
		return err
	}
	return nil
}

func (r *NotificationRepository) GetNotifications(ctx context.Context, userID string) ([]model.Notification, error) {
	var notifications []model.Notification

	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&notifications).Error; err != nil {
		return nil, err
	}

	return notifications, nil
}

func (r *NotificationRepository) DeleteNotification(ctx context.Context, notificationID string) error {
	if err := r.db.WithContext(ctx).Where("id = ?", notificationID).Delete(&model.Notification{}).Error; err != nil {
		return err
	}
	return nil
}
