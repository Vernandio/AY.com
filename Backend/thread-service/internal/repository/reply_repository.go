package repository

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/model"
	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ReplyRepository struct {
    db *gorm.DB
}

func NewReplyRepository(db *gorm.DB) *ReplyRepository {
    return &ReplyRepository{db: db}
}

func (r *ReplyRepository) CreateReply(ctx context.Context, reply *model.Reply) error {
	return r.db.WithContext(ctx).Create(&reply).Error
}

func (r *ReplyRepository) GetReplyByUser(ctx context.Context, userID string) ([]*model.Reply, error) {
	var reply []*model.Reply
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&reply).Error; 
	if err != nil{
		utils.Logger.Error("Error retrieving reply by user_id", zap.Error(err))
		return nil, err
	}
	return reply, nil
}

func (r *ReplyRepository) GetReplyByThread(ctx context.Context, threadID string) ([]*model.Reply, error) {
	var reply []*model.Reply
	err := r.db.WithContext(ctx).Where("parent_id = ?", threadID).Find(&reply).Error; 
	if err != nil{
		utils.Logger.Error("Error retrieving reply by parent_id", zap.Error(err))
		return nil, err
	}
	return reply, nil
}

func (r *ReplyRepository) GetReplyCountByThread(ctx context.Context, threadID string) (int32, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Reply{}).Where("parent_id = ?", threadID).Count(&count).Error
	if err != nil {
		utils.Logger.Error("Error counting reply for thread", zap.Error(err))
		return 0, err
	}
	return int32(count), nil
}

func (r *ReplyRepository) CheckReply(ctx context.Context, threadID string) (*model.Reply, error) {
	var reply *model.Reply
	err := r.db.WithContext(ctx).Where("id = ?", threadID).Find(&reply).Error; 
	if err != nil{
		utils.Logger.Error("Error retrieving reply by parent_id", zap.Error(err))
		return nil, err
	}
	return reply, nil
}

func (r *ReplyRepository) RemoveReplyById(ctx context.Context, threadID string) error {
    err := r.db.WithContext(ctx).Where("parent_id = ? OR id = ?", threadID, threadID).Delete(&model.Reply{}).Error
    if err != nil {
        return err
    }
    return nil
}