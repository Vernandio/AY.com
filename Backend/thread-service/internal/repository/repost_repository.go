package repository

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/model"
	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type RepostRepository struct {
    db *gorm.DB
}

func NewRepostRepository(db *gorm.DB) *RepostRepository {
    return &RepostRepository{db: db}
}

func (r *RepostRepository) CreateRepost(ctx context.Context, repost *model.Repost) error {
	return r.db.WithContext(ctx).Create(&repost).Error
}

func (r *RepostRepository) GetRepostByUser(ctx context.Context, userID string) ([]*model.Repost, error) {
	var reposts []*model.Repost
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&reposts).Error
	if err != nil {
		utils.Logger.Error("Error retrieving reposts for user", zap.Error(err))
		return nil, err
	}
	return reposts, nil
}

func (r *RepostRepository) GetRepostByThread(ctx context.Context, threadID string) (int32, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Repost{}).Where("thread_id = ?", threadID).Count(&count).Error
	if err != nil {
		utils.Logger.Error("Error counting reposts for thread", zap.Error(err))
		return 0, err
	}
	return int32(count), nil
}

func (r *RepostRepository) GetRepostByUserThread(ctx context.Context, userID, threadID string) (*model.Repost, error) {
	var repost model.Repost
	err := r.db.WithContext(ctx).Where("user_id = ? AND thread_id = ?", userID, threadID).First(&repost).Error
	if err != nil {
		utils.Logger.Error("Error retrieving repost for user and thread", zap.Error(err))
		return nil, err
	}
	return &repost, nil
}

func (r *RepostRepository) GetRepostCountByThread(ctx context.Context, threadID string) (int32, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Repost{}).Where("thread_id = ?", threadID).Count(&count).Error
	if err != nil {
		utils.Logger.Error("Error counting repost for thread", zap.Error(err))
		return 0, err
	}
	return int32(count), nil
}

func (r *RepostRepository) RemoveRepost(ctx context.Context, userID, threadID string) error {
    err := r.db.WithContext(ctx).Where("user_id = ? AND thread_id = ?", userID, threadID).Delete(&model.Repost{}).Error
    if err != nil {
        return err
    }
    return nil
}



