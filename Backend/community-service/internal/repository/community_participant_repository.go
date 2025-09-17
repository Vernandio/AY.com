package repository

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/community-service/internal/model"
	"gorm.io/gorm"
)

type CommunityParticipantRepository struct {
	db *gorm.DB
}

func NewCommunityParticipantRepository(db *gorm.DB) *CommunityParticipantRepository {
	return &CommunityParticipantRepository{db: db}
}

func (r *CommunityParticipantRepository) CreateParticipant(ctx context.Context, participant *model.CommunityParticipant) error {
	if err := r.db.Create(participant).Error; err != nil {
		return err
	}
	return nil
}

func (r *CommunityParticipantRepository) DeleteParticipant(ctx context.Context, communityID string, userID string) error {
	if err := r.db.Where("community_id = ? AND user_id = ?", communityID, userID).Delete(&model.CommunityParticipant{}).Error; err != nil {
		return err
	}
	return nil
}

func (r *CommunityParticipantRepository) GetParticipant(ctx context.Context, communityID string, userID string) (*model.CommunityParticipant, error) {
	var participant model.CommunityParticipant
	if err := r.db.Where("community_id = ? AND user_id = ?", communityID, userID).First(&participant).Error; err != nil {
		return nil, err
	}
	return &participant, nil
}

func (r *CommunityParticipantRepository) GetAllParticipants(ctx context.Context, communityID string) ([]model.CommunityParticipant, error) {
	var participants []model.CommunityParticipant
	if err := r.db.Where("community_id = ?", communityID).Find(&participants).Error; err != nil {
		return nil, err
	}
	return participants, nil
}

func (r *CommunityParticipantRepository) SetRole(ctx context.Context, communityID string, userID string, role string) error {
	if err := r.db.Model(&model.CommunityParticipant{}).
		Where("community_id = ? AND user_id = ?", communityID, userID).
		Update("role", role).Error; err != nil {
		return err
	}
	return nil
}

func (r *CommunityParticipantRepository) CountParticipants(ctx context.Context, communityID string) (int32, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.CommunityParticipant{}).
		Where("community_id = ?", communityID).
		Count(&count).Error
	return int32(count), err
}

func (r *CommunityParticipantRepository) CountParticipantsByRole(ctx context.Context, communityID string, role string) (int32, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.CommunityParticipant{}).
		Where("community_id = ? AND role = ?", communityID, role).
		Count(&count).Error
	return int32(count), err
}