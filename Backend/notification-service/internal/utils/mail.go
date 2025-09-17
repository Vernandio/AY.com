package utils

import (
	"os"

	"gopkg.in/gomail.v2"
)

func SendNotificationEmail(to string, message string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", os.Getenv("EMAIL_FROM"))
	m.SetHeader("To", to)
	m.SetHeader("Subject", "AY.com Notification")
	m.SetBody("text/plain", "Notification: " + message + "\n\nThank You.")

	d := gomail.NewDialer(
		"smtp.gmail.com", 587,
		os.Getenv("EMAIL_USER"),
		os.Getenv("EMAIL_PASS"),
	)

	return d.DialAndSend(m)
}