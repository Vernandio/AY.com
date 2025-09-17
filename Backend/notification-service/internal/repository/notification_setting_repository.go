package repository

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/notification-service/internal/model"
	"gorm.io/gorm"
)

type NotificationSettingRepository struct {
	db *gorm.DB
}

func NewNotificationSettingRepository(db *gorm.DB) *NotificationSettingRepository {
	return &NotificationSettingRepository{db: db}
}

func (r *NotificationSettingRepository) CreateNotificationSetting(ctx context.Context, setting *model.NotificationSettings) error {
	if err := r.db.WithContext(ctx).Create(setting).Error; err != nil {
		return err
	}
	return nil
}

func (r *NotificationSettingRepository) SetNotificationSetting(ctx context.Context, setting *model.NotificationSettings) error {
	updates := map[string]interface{}{
        "is_like":      setting.IsLike,
        "is_repost":    setting.IsRepost,
        "is_follow":    setting.IsFollow,
        "is_mention":  setting.IsMention,
        "is_community": setting.IsCommunity,
    }

	err := r.db.WithContext(ctx).Model(&model.NotificationSettings{}).Where("user_id = ?", setting.UserID).Updates(updates).Error

	if err != nil {
		return err
	}
	return nil
}

func (r *NotificationSettingRepository) GetNotificationSetting(ctx context.Context, userID string) (*model.NotificationSettings, error) {
	var setting model.NotificationSettings

	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&setting).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil 
		}
		return nil, err
	}

	return &setting, nil
}
