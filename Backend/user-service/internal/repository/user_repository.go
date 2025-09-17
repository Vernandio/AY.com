package repository

import (
	"context"
	"errors"

	"github.com/Acad600-TPA/WEB-DO-242/backend/user-service/internal/model"
	"gorm.io/gorm"
)

type UserRepository struct {
    db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
    return &UserRepository{db: db}
}

func (r *UserRepository) CreateUser(ctx context.Context, user *model.User) error {
    return r.db.WithContext(ctx).Create(user).Error
}

func (r *UserRepository) GetUserByUsername(ctx context.Context, username string) (*model.User, error) {
    var user model.User
    err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
    if err != nil {
        return nil, err
    }
    return &user, nil
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
    var user model.User
    err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
    if err != nil {
        return nil, err
    }
    return &user, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id string) (*model.User, error) {
    var user model.User
    err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error
    if err != nil {
        return nil, err
    }
    return &user, nil
}

func (r *UserRepository) ChangePassword(ctx context.Context, email string, newPassword *string) error {
    var user model.User
    err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
    if err != nil {
        return errors.New("user not found")
    }

    user.Password = newPassword
    if err := r.db.WithContext(ctx).Save(&user).Error; err != nil {
        return err
    }

    return nil
}

func (r *UserRepository) DeactivateUser(ctx context.Context, userID string) error {
    err := r.db.WithContext(ctx).Model(&model.User{}).
        Where("id = ?", userID).
        Update("is_active", false).Error
    if err != nil {
        return err
    }
    return nil
}


func (r *UserRepository) SetPrivate(ctx context.Context, userID string, private bool) error {
    err := r.db.WithContext(ctx).Model(&model.User{}).
        Where("id = ?", userID).
        Update("is_private", private).Error
    if err != nil {
        return err
    }
    return nil
}

func (r *UserRepository) EditProfile(ctx context.Context, user *model.User) error {
    updates := map[string]interface{}{
        "name":              user.Name,
        "username":          user.Username,
        "bio":               user.Bio,
        "email":             user.Email,
        "gender":            user.Gender,
        "date_of_birth":     user.DateOfBirth,
        "security_question": user.SecurityQuestion,
        "security_answer":   user.SecurityAnswer,
        "profile_picture":   user.ProfilePicture,
        "banner":            user.Banner,
    }

    if user.Password != nil {
        updates["password"] = *user.Password
    }

    err := r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", user.ID).Updates(updates).Error
    if err != nil {
        return err
    }

    return nil
}

func (r *UserRepository) GetAllUser(ctx context.Context) ([]*model.User, error) {
    var user []*model.User
    err := r.db.WithContext(ctx).Find(&user).Error
    if err != nil {
        return nil, err
    }
    return user, nil
}

func (r *UserRepository) BanUser(ctx context.Context, userID string) (error) {
    err := r.db.WithContext(ctx).Model(&model.User{}).
        Where("id = ?", userID).
        Update("is_banned", true).Error
    if err != nil {
        return err
    }
    return nil
}

func (r *UserRepository) UnbanUser(ctx context.Context, userID string) (error) {
    err := r.db.WithContext(ctx).Model(&model.User{}).
        Where("id = ?", userID).
        Update("is_banned", false).Error
    if err != nil {
        return err
    }
    return nil
}

func (r *UserRepository) VerifyUser(ctx context.Context, userID string) error {
    err := r.db.WithContext(ctx).Model(&model.User{}).
        Where("id = ?", userID).
        Update("is_verified", true).Error
    if err != nil {
        return err
    }
    return nil
}