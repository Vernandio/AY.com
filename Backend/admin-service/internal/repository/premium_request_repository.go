package repository

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/admin-service/internal/model"
	"gorm.io/gorm"
)

type PremiumRequestRepository struct {
	db *gorm.DB
}

func NewPremiumRequestRepository(db *gorm.DB) *PremiumRequestRepository {
	return &PremiumRequestRepository{db: db}
}

func (r *PremiumRequestRepository) CreatePremiumRequest(ctx context.Context, req *model.PremiumRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *PremiumRequestRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	return r.db.WithContext(ctx).
		Model(&model.PremiumRequest{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *PremiumRequestRepository) GetAllPremiumRequests(ctx context.Context) ([]model.PremiumRequest, error) {
	var requests []model.PremiumRequest
	if err := r.db.WithContext(ctx).Find(&requests).Error; err != nil {
		return nil, err
	}
	return requests, nil
}
