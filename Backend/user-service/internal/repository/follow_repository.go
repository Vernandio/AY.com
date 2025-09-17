package repository

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/user-service/internal/model"
	"gorm.io/gorm"
)

type FollowRepository struct {
    db *gorm.DB
}

func NewFollowRepository(db *gorm.DB) *FollowRepository {
    return &FollowRepository{db: db}
}

func (r *FollowRepository) CreateFollow(ctx context.Context, follow *model.Follow) error {
    return r.db.WithContext(ctx).Create(follow).Error
}

func (r *FollowRepository) DeleteFollow(ctx context.Context, followerID, followedID string) error {
	return r.db.WithContext(ctx).Where("follower_id = ? AND followed_id = ?", followerID, followedID).Delete(&model.Follow{}).Error
}

func (r *FollowRepository) CountFollowers(ctx context.Context, userID string) (int32, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Follow{}).
		Where("followed_id = ?", userID).
		Count(&count).Error
	return int32(count), err
}

func (r *FollowRepository) CountFollowing(ctx context.Context, userID string) (int32, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Follow{}).
		Where("follower_id = ?", userID).
		Count(&count).Error
	return int32(count), err
}

func (r *FollowRepository) GetFollow(ctx context.Context, followerID string, followedID string) (*model.Follow, error) {
	var follow model.Follow
	err := r.db.WithContext(ctx).
		Where("follower_id = ? AND followed_id = ?", followerID, followedID).
		First(&follow).Error

	if err != nil {
		return nil, err
	}
	return &follow, nil
}

func (r *FollowRepository) GetFriends(ctx context.Context, userID string) ([]*model.Follow, error) {
	// Find users that the given user follows
	var followedUsers []model.Follow
	err := r.db.WithContext(ctx).
		Where("follower_id = ?", userID).
		Find(&followedUsers).Error
	if err != nil {
		return nil, err
	}

	var friends []*model.Follow

	for _, followed := range followedUsers {
		var reverseFollow model.Follow
		err := r.db.WithContext(ctx).
			Where("follower_id = ? AND followed_id = ?", followed.FollowedID, userID).
			First(&reverseFollow).Error
		if err == nil {
			friends = append(friends, &followed)
		}
	}

	return friends, nil
}

func (r *FollowRepository) CheckFollower(ctx context.Context, userID string, followerID string) (bool, error) {
	var follow model.Follow
	err := r.db.WithContext(ctx).
		Where("followed_id = ? AND follower_id = ?", userID, followerID).
		First(&follow).Error
	
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}
	
	return true, nil

}


