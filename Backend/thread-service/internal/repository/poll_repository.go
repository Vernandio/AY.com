package repository

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/model"
	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type PollRepository struct {
    db *gorm.DB
}

func NewPollRepository(db *gorm.DB) *PollRepository {
    return &PollRepository{db: db}
}

func (r *PollRepository) CreatePoll(ctx context.Context, poll *model.Poll) error {
	query := `INSERT INTO polls (thread_id, options, id, expire_at)
              VALUES ($1, $2, $3, $4)`

	result := r.db.WithContext(ctx).Exec(query, poll.ThreadID, poll.Options, poll.ID, poll.ExpireAt)

	if result.Error != nil {
		return result.Error
	}

	return nil
}


func (r *PollRepository) ThreadHasPoll(ctx context.Context, threadID string) (*model.Poll, error) {
    var poll *model.Poll
    err := r.db.WithContext(ctx).Where("thread_id = ?", threadID).First(&poll).Error
    if err != nil {
		if err == gorm.ErrRecordNotFound {
            utils.Logger.Info("No poll found for thread", zap.String("thread_id", threadID))
            return nil, nil
        }
		utils.Logger.Error("Failed to get poll by thread ID", zap.Error(err))
        return nil, err 
    }
	utils.Logger.Info("Poll found", zap.String("poll_id", poll.ID), zap.String("thread_id", threadID))
    return poll, nil 
}
