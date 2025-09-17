package repository

import (
	"context"
	"github.com/Acad600-TPA/WEB-DO-242/backend/message-service/internal/model"
	"gorm.io/gorm"
)

type ParticipantRepository struct {
	db *gorm.DB
}

func NewParticipantRepository(db *gorm.DB) *ParticipantRepository {
	return &ParticipantRepository{db: db}
}

func (r *ParticipantRepository) AddParticipant(ctx context.Context, participant *model.ChatParticipant) error {
	return r.db.WithContext(ctx).Create(&participant).Error
}

func (r *ParticipantRepository) RemoveParticipant(ctx context.Context, chatID, userID string) error {
	return r.db.WithContext(ctx).Where("chat_id = ? AND user_id = ?", chatID, userID).Delete(&model.ChatParticipant{}).Error
}

func (r *ParticipantRepository) GetParticipantsByChatID(ctx context.Context, chatID string) ([]model.ChatParticipant, error) {
	var participants []model.ChatParticipant
	err := r.db.WithContext(ctx).Where("chat_id = ?", chatID).Find(&participants).Error
	if err != nil {
		return nil, err
	}
	return participants, nil
}
