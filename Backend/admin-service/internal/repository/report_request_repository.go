package repository

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/admin-service/internal/model"
	"gorm.io/gorm"
)

type ReportRequestRepository struct {
	db *gorm.DB
}

func NewReportRequestRepository(db *gorm.DB) *ReportRequestRepository {
	return &ReportRequestRepository{db: db}
}

func (r *ReportRequestRepository) CreateReportRequest(ctx context.Context, req *model.ReportRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *ReportRequestRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	return r.db.WithContext(ctx).
		Model(&model.ReportRequest{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *ReportRequestRepository) GetAllReportRequests(ctx context.Context) ([]model.ReportRequest, error) {
	var requests []model.ReportRequest
	if err := r.db.WithContext(ctx).Find(&requests).Error; err != nil {
		return nil, err
	}
	return requests, nil
}
