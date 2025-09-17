package repository

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/model"
	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type LikeRepository struct {
    db *gorm.DB
}

func NewLikeRepository(db *gorm.DB) *LikeRepository {
    return &LikeRepository{db: db}
}

func (r *LikeRepository) CreateLike(ctx context.Context, like *model.Like) error {
	return r.db.WithContext(ctx).Create(&like).Error
}

func (r *LikeRepository) GetLikeByUser(ctx context.Context, userID string) ([] *model.Like, error) {
	var like []*model.Like
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&like).Error; 
	if err != nil{
		utils.Logger.Error("Error retrieving bookmarks", zap.Error(err))
		return nil, err
	}
	return like, nil
}

func (r *LikeRepository) GetLikeByThread(ctx context.Context, threadID string) (int32, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Like{}).Where("thread_id = ?", threadID).Count(&count).Error
	if err != nil {
		utils.Logger.Error("Error counting likes for thread", zap.Error(err))
		return 0, err
	}
	return int32(count), nil
}

func (r *LikeRepository) GetLikeByReply(ctx context.Context, replyID string) (int32, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Like{}).Where("reply_id = ?", replyID).Count(&count).Error
	if err != nil {
		utils.Logger.Error("Error counting likes for reply", zap.Error(err))
		return 0, err
	}
	return int32(count), nil
}

func (r *LikeRepository) RemoveLikeByThread(ctx context.Context, userID string, threadID string) error {
    err := r.db.WithContext(ctx).Where("user_id = ? AND thread_id = ?", userID, threadID).Delete(&model.Like{}).Error
    if err != nil {
        return err
    }
    return nil
}

func (r *LikeRepository) RemoveLikeByReply(ctx context.Context, userID string, replyID string) error {
    err := r.db.WithContext(ctx).Where("user_id = ? AND reply_id = ?", userID, replyID).Delete(&model.Like{}).Error
    if err != nil {
        return err
    }
    return nil
}

func (r *LikeRepository) GetLikeByUserThread(ctx context.Context, userID, threadID string) (*model.Like, error) {
	var like model.Like
	err := r.db.WithContext(ctx).Where("user_id = ? AND thread_id = ?", userID, threadID).First(&like).Error
	if err != nil {
		utils.Logger.Error("Error retrieving like for user and thread", zap.Error(err))
		return nil, err
	}
	return &like, nil
}