package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/streadway/amqp"
	"gopkg.in/gomail.v2"
)

type EmailMessage struct {
	To   string `json:"to"`
	Code string `json:"code"`
}

func main() {
	godotenv.Load()
	rabbitMQURL := os.Getenv("RABBITMQ_URL")
	if rabbitMQURL == "" {
		log.Fatalf("RABBITMQ_URL environment variable not set")
	}

	conn, err := amqp.Dial(rabbitMQURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	// Open a channel
	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare(
		"email_queue", // queue name
		true,          // durable
		false,         // delete when unused
		false,         // exclusive
		false,         // no-wait
		nil,           // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare a queue: %v", err)
	}

	msgs, err := ch.Consume(
		q.Name, // queue name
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
