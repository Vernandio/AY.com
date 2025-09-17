package repository

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/model"
	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type BookmarkRepository struct {
    db *gorm.DB
}

func NewBookmarkRepository(db *gorm.DB) *BookmarkRepository {
    return &BookmarkRepository{db: db}
}

func (r *BookmarkRepository) CreateBookmark(ctx context.Context, bookmark *model.Bookmark) error {
	return r.db.WithContext(ctx).Create(&bookmark).Error
}

func (r *BookmarkRepository) GetBookmarkByUser(ctx context.Context, userID string) ([] *model.Bookmark, error) {
	var bookmarks []*model.Bookmark
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&bookmarks).Error; 
	if err != nil{
		utils.Logger.Error("Error retrieving bookmarks", zap.Error(err))
		return nil, err
	}
	return bookmarks, nil
}

func (r *BookmarkRepository) GetBookmarkByUserThread(ctx context.Context, userID string, threadID string) (*model.Bookmark, error) {
	var bookmark *model.Bookmark
	err := r.db.WithContext(ctx).Where("user_id = ? AND thread_id = ?", userID, threadID).First(&bookmark).Error; 
	if err != nil{
		utils.Logger.Error("Error retrieving bookmarks", zap.Error(err))
		return nil, err
	}
	return bookmark, nil
}

func (r *BookmarkRepository) RemoveBookmark(ctx context.Context, userID, threadID string) error {
    err := r.db.WithContext(ctx).Where("user_id = ? AND thread_id = ?", userID, threadID).Delete(&model.Bookmark{}).Error
    if err != nil {
        return err
    }
    return nil
}
