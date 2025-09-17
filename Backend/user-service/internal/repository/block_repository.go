package repository

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/user-service/internal/model"
	"gorm.io/gorm"
)

type BlockRepository struct {
    db *gorm.DB
}

func NewBlockRepository(db *gorm.DB) *BlockRepository {
    return &BlockRepository{db: db}
}

func (r *BlockRepository) CreateBlock(ctx context.Context, block *model.Block) error {
    return r.db.WithContext(ctx).Create(block).Error
}

func (r *BlockRepository) DeleteBlock(ctx context.Context, blockerId string, blockedId string) error {
	return r.db.WithContext(ctx).Where("blocker_id = ? AND blocked_id = ?", blockerId, blockedId).Delete(&model.Block{}).Error
}

func (r *BlockRepository) GetBlock(ctx context.Context, blockerId string) ([]model.Block, error) {
	var blocks []model.Block
	err := r.db.WithContext(ctx).
		Where("blocker_id = ?", blockerId).
		Find(&blocks).Error

	if err != nil {
		return nil, err
	}
	return blocks, nil
}

func (r *BlockRepository) CheckBlock(ctx context.Context, blockerId string, blockedID string) (bool, error) {
	var block model.Block
	err := r.db.WithContext(ctx).
		Where("blocker_id = ? AND blocked_id = ?", blockerId, blockedID).
		First(&block).Error
	
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}
	
	return true, nil
}


