package utils

import (
	"encoding/json"
	"os"

	"github.com/streadway/amqp"
	"go.uber.org/zap"
	"gopkg.in/gomail.v2"
)

type EmailMessage struct {
	To   string `json:"to"`
	Code string `json:"code"`
}

func SendVerificationEmail(ch *amqp.Channel, to string, code string) error {
	emailMessage := EmailMessage{
		To:   to,
		Code: code,
	}

	body, err := json.Marshal(emailMessage)
	if err != nil {
		Logger.Error("Failed to serialize email message", zap.Error(err))
		return err
	}

	err = ch.Publish(
		"",             // exchange
		"email_queue",  // routing key (queue name)
		false,          // mandatory
		false,          // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		Logger.Error("Failed to publish message to RabbitMQ", zap.Error(err))
		return err
	}

	Logger.Info("Verification email published to RabbitMQ", zap.String("email", to))
	return nil
}

func SendNewsLetterEmail(to string, message string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", os.Getenv("EMAIL_FROM"))
	m.SetHeader("To", to)
	m.SetHeader("Subject", "AY.com News Letter")
	m.SetBody("text/plain", "News Letter: " + message + "\n\nThank You.")

	d := gomail.NewDialer(
		"smtp.gmail.com", 587,
		os.Getenv("EMAIL_USER"),
		os.Getenv("EMAIL_PASS"),
	)

	return d.DialAndSend(m)
}

func SendRegistrationEmail(to string, username string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", os.Getenv("EMAIL_FROM"))
	m.SetHeader("To", to)
	m.SetHeader("Subject", "AY.com Registration Successful")
	m.SetBody("text/plain", "Welcome " + username + ",\n\nThank you for registering with AY.com!\n\nBest Regards,\nAY.com Team")

	d := gomail.NewDialer(
		"smtp.gmail.com", 587,
		os.Getenv("EMAIL_USER"),
		os.Getenv("EMAIL_PASS"),
	)

	return d.DialAndSend(m)
}