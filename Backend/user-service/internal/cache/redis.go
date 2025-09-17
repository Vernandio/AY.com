package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Acad600-TPA/WEB-DO-242/backend/user-service/internal/model"
	"github.com/Acad600-TPA/WEB-DO-242/backend/user-service/internal/utils"
	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
)

func SavePendingUser(ctx context.Context, rdb *redis.Client, email string, user *model.User) error {
    key := "pending:" + email
    
    utils.Logger.Info("Saving pending user to Redis", zap.String("key", key))

    userJson, err := json.Marshal(user)
    if err != nil {
        return err
    }

    return rdb.Set(ctx, key, userJson, 15*time.Minute).Err()
}

func GetPendingUser(ctx context.Context, rdb *redis.Client, email string) (*model.User, error) {
    key := "pending:" + email

    userJson, err := rdb.Get(ctx, key).Result()
    if err != nil {
        return nil, err
    }

    var user model.User
    err = json.Unmarshal([]byte(userJson), &user)
    if err != nil {
        return nil, err
    }

    return &user, nil
}

func DeletePendingUser(ctx context.Context, rdb *redis.Client, email string) error {
	key := "pending:" + email
	return rdb.Del(ctx, key).Err()
}

func SaveVerificationCode(ctx context.Context, rdb *redis.Client, email string, code string) error {
	key := "verify:" + email
	return rdb.Set(ctx, key, code, 5*time.Minute).Err()
}

func GetVerificationCode(ctx context.Context, rdb *redis.Client, email string) (string, error) {
	key := "verify:" + email
	utils.Logger.Info("Getting verification code from Redis", zap.String("key", key))
	return rdb.Get(ctx, key).Result()
}

func DeleteVerificationCode(ctx context.Context, rdb *redis.Client, email string) error {
	key := "verify:" + email
	return rdb.Del(ctx, key).Err()
}
