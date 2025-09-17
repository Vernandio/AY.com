package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"

	"github.com/Acad600-TPA/WEB-DO-242/backend/user-service/internal/config"
	"github.com/Acad600-TPA/WEB-DO-242/backend/user-service/internal/handler"
	"github.com/Acad600-TPA/WEB-DO-242/backend/user-service/internal/repository"
	"github.com/Acad600-TPA/WEB-DO-242/backend/user-service/internal/service"
	"github.com/Acad600-TPA/WEB-DO-242/backend/user-service/internal/utils"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/user-service/proto"
	"github.com/joho/godotenv"
	"github.com/streadway/amqp"
	"google.golang.org/grpc"
	"gopkg.in/gomail.v2"
)

func main() {

    if err := godotenv.Load(); err != nil {
        utils.Logger.Fatal("Error loading .env file")
    }

    utils.InitLogger()
    defer utils.Logger.Sync()
    utils.Logger.Info("User Service Started (Test Info)")
    utils.Logger.Error("User Service Started (Test Error)")
    utils.Logger.Debug("User Service Started (Test Debug)")
    
    cfg := config.Load()

    conn, ch, err := config.ConnectRabbitMQ(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()
	defer ch.Close()
	
    go worker(ch)

    db, err := config.ConnectDB(cfg)
    if err != nil {
        log.Fatal("Failed to connect to DB:", err)
    }
    
    redisClient := config.ConnectRedis(cfg)

    userRepo := repository.NewUserRepository(db)
    followRepo := repository.NewFollowRepository(db)
    blockRepo := repository.NewBlockRepository(db)
    userService := service.NewUserService(blockRepo, followRepo, userRepo, redisClient, ch)

    lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.GRPCPort))
    if err != nil {
        log.Fatal("Failed to listen:", err)
    }
    
    grpcServer := grpc.NewServer()
    
    pb.RegisterUserServiceServer(grpcServer, handler.NewUserHandler(userService))
    
    log.Printf("gRPC server listening at %v", lis.Addr())
    
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatal("Failed to serve:", err)
    }
}


type EmailMessage struct {
	To   string `json:"to"`
	Code string `json:"code"`
}

func worker(ch *amqp.Channel) {
	msgs, err := ch.Consume(
		"email_queue", // queue name
		"",     // consumer tag
		true,   // auto-acknowledge (mark message as received once consumed)
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // arguments
	)
	if err != nil {
		log.Fatalf("Failed to register a consumer: %v", err)
	}

	for msg := range msgs {
		var emailMsg EmailMessage
		err := json.Unmarshal(msg.Body, &emailMsg)
		if err != nil {
			log.Printf("Failed to unmarshal message: %v", err)
			continue
		}

		err = sendEmail(emailMsg.To, emailMsg.Code)
		if err != nil {
			log.Printf("Failed to send verification email to %s: %v", emailMsg.To, err)
		} else {
			log.Printf("Verification email sent to %s", emailMsg.To)
		}
	}
}

func sendEmail(to string, code string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", os.Getenv("EMAIL_FROM"))
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Verification Code")
	m.SetBody("text/plain", fmt.Sprintf("Your verification code is: %s\n\nThis code will expire in 5 minutes.", code))

	d := gomail.NewDialer(
		"smtp.gmail.com", 587,
		os.Getenv("EMAIL_USER"), 
		os.Getenv("EMAIL_PASS"), 
	)

	return d.DialAndSend(m)
}
