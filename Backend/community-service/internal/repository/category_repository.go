package repository

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/community-service/internal/model"
	"github.com/Acad600-TPA/WEB-DO-242/backend/community-service/internal/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) CreateCategory(ctx context.Context, category *model.Category) error {
	if err := r.db.WithContext(ctx).Create(&category).Error; err != nil {
		return err
	}
	return nil
}

func (r *CategoryRepository) GetAllCategories(ctx context.Context) ([]*model.Category, error) {
	var categories []*model.Category
	if err := r.db.WithContext(ctx).Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *CategoryRepository) UpdateCategoryTitle(ctx context.Context, oldTitle, newTitle string) error {
	result := r.db.WithContext(ctx).Model(&model.Category{}).Where("title = ?", oldTitle).Update("title", newTitle)
	if result.Error != nil {
		utils.Logger.Error("Failed to update category", zap.Error(result.Error))
		return result.Error
	}
	if result.RowsAffected == 0 {
		utils.Logger.Warn("No category found to update")
	}
	return nil
}

func (r *CategoryRepository) DeleteCategory(ctx context.Context, title string) error {
	err := r.db.WithContext(ctx).Where("title = ?", title).Delete(&model.Category{}).Error
	
	if err != nil {
		utils.Logger.Error("Failed to delete category", zap.Error(err))
		return err
	}
	return nil
}
