package config

import (
	"os"

	"github.com/go-redis/redis/v8"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Config struct {
    DBUrl     string
    RedisUrl  string
    GRPCPort  string
}

func Load() *Config {
    return &Config{
        DBUrl:    os.Getenv("DB_URL"),
        RedisUrl: os.Getenv("REDIS_URL"),
        GRPCPort: os.Getenv("GRPC_PORT"),
    }
}

func ConnectRedis(cfg *Config) *redis.Client {
    opt, _ := redis.ParseURL(cfg.RedisUrl)
    return redis.NewClient(opt)
}

func ConnectDB(cfg *Config) ( *gorm.DB, error) {
    db, err := gorm.Open(postgres.Open(cfg.DBUrl), &gorm.Config{})
    if err != nil {
        return nil, err
    }
    return db, nil
}
