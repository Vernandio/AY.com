package repository

import (
	"context"
	"github.com/Acad600-TPA/WEB-DO-242/backend/community-service/internal/model"
	"gorm.io/gorm"
)

type CommunityRepository struct {
	db *gorm.DB
}

func NewCommunityRepository(db *gorm.DB) *CommunityRepository {
	return &CommunityRepository{db: db}
}

func (r *CommunityRepository) CreateCommunity(ctx context.Context, community *model.Community) error {
	if err := r.db.Create(community).Error; err != nil {
		return err
	}
	return nil
}

func (r *CommunityRepository) GetAllCommunity(ctx context.Context) ([]model.Community, error) {
	var communities []model.Community
	if err := r.db.Find(&communities).Error; err != nil {
		return nil, err
	}
	return communities, nil
}

func (r *CommunityRepository) GetCommunityByID(ctx context.Context, communityID string) (*model.Community, error) {
	var community model.Community
	if err := r.db.Where("id = ?", communityID).First(&community).Error; err != nil {
		return nil, err
	}
	return &community, nil
}

func (r *CommunityRepository) GetUserCommunity(ctx context.Context, userID string) ([]model.Community, error) {
	var communities []model.Community
	err := r.db.Table("communities").
		Joins("JOIN community_participants ON community_participants.community_id = communities.id").
		Where("community_participants.user_id = ?", userID).
		Find(&communities).Error

	if err != nil {
		return nil, err
	}

	return communities, nil
}

func (r *CommunityRepository) ApproveCommunity(ctx context.Context, communityID string) error {
	if err := r.db.Model(&model.Community{}).Where("id = ?", communityID).Update("review", true).Error; err != nil {
		return err
	}
	return nil
}

func (r *CommunityRepository) RejectCommunity(ctx context.Context, communityID string) error {
	if err := r.db.Model(&model.Community{}).Where("id = ?", communityID).Update("review", false).Error; err != nil {
		return err
	}
	return nil
}

