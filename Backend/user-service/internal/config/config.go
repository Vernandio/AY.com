package config

import (
	"log"
	"os"

	"github.com/go-redis/redis/v8"
	"github.com/streadway/amqp"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Config struct {
    DBUrl     string
    RedisUrl  string
    GRPCPort  string
    RabbitMQUrl string
}

func Load() *Config {
    return &Config{
        DBUrl:    os.Getenv("DB_URL"),
        RedisUrl: os.Getenv("REDIS_URL"),
        GRPCPort: os.Getenv("GRPC_PORT"),
        RabbitMQUrl: os.Getenv("RABBITMQ_URL"),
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

func ConnectRabbitMQ(cfg *Config) (*amqp.Connection, *amqp.Channel, error) {
    conn, err := amqp.Dial(cfg.RabbitMQUrl)
    if err != nil {
        log.Fatalf("Failed to connect to RabbitMQ: %s", err)
        return nil, nil, err
    }

    ch, err := conn.Channel()
    if err != nil {
        log.Fatalf("Failed to open a channel: %s", err)
        return nil, nil, err
    }

    _, err = ch.QueueDeclare(
        "email_queue", // queue name
        true,          // durable
        false,         // delete when unused
        false,         // exclusive
        false,         // no-wait
        nil,           // arguments
    )
    if err != nil {
        log.Fatalf("Failed to declare a queue: %s", err)
        return nil, nil, err
    }

    return conn, ch, nil
}
