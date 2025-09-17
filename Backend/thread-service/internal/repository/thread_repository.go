package repository

import (
	"context"
	"time"

	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/model"
	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ThreadRepository struct {
    db *gorm.DB
}

func NewThreadRepository(db *gorm.DB) *ThreadRepository {
    return &ThreadRepository{db: db}
}

func (r *ThreadRepository) CreateThread(ctx context.Context, thread *model.Thread) error {
	query := `INSERT INTO threads (user_id, content, media_urls, is_advertisement, scheduled_post_at, reply_permission, pinned, id, posted_in_community_id, categories) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	result := r.db.WithContext(ctx).Exec(query,
		thread.UserID,
		thread.Content,
		thread.MediaURLs,
		thread.IsAdvertisement,
		thread.ScheduledPostAt,
		thread.ReplyPermission,
		thread.Pinned,
		thread.ID,
		thread.PostedInCommunityID,
		thread.Categories,
	)

	if result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *ThreadRepository) GetAllThreads(ctx context.Context) ([]*model.Thread, error) {
    var threads []*model.Thread
    // err := r.db.WithContext(ctx).Find(&threads).Error
	err := r.db.WithContext(ctx).
        Where("scheduled_post_at IS NULL OR scheduled_post_at <= ?", time.Now()).
        Find(&threads).Error
	utils.Logger.Info("Time:", zap.String("TIME:", time.Now().String()))
    if err != nil {
        return nil, err
    }
    return threads, nil
}

func (r *ThreadRepository) GetThreadByID(ctx context.Context, threadID string) (*model.Thread, error) {
	var thread *model.Thread
	err := r.db.WithContext(ctx).Where("id = ?", threadID).Find(&thread).Error; 
	if err != nil{
		utils.Logger.Error("Error retrieving thread", zap.Error(err))
		return nil, err
	}
	return thread, nil
}

func (r *ThreadRepository) GetThreadByUser(ctx context.Context, userID string) ([]*model.Thread, error) {
	var threads []*model.Thread
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&threads).Error; 
	if err != nil{
		utils.Logger.Error("Error retrieving threads by user id", zap.Error(err))
		return nil, err
	}
	return threads, nil
}

func (r *ThreadRepository) RemoveThreadById(ctx context.Context, threadID string) error {
    err := r.db.WithContext(ctx).Where("id = ?", threadID).Delete(&model.Thread{}).Error
    if err != nil {
        return err
    }
    return nil
}

func (r *ThreadRepository) PinThreadById(ctx context.Context, threadID string) error {
    err := r.db.WithContext(ctx).Model(&model.Thread{}).
        Where("id = ?", threadID).
        Update("pinned", true).Error
    if err != nil {
        return err
    }
    return nil
}

func (r *ThreadRepository) UnpinThreadById(ctx context.Context, threadID string) error {
    err := r.db.WithContext(ctx).Model(&model.Thread{}).
        Where("id = ?", threadID).
        Update("pinned", false).Error
    if err != nil {
        return err
    }
    return nil
}