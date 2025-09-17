package utils

import (
	"os"

	"gopkg.in/gomail.v2"
)

func SendRequestEmail(report string, to string, message string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", os.Getenv("EMAIL_FROM"))
	m.SetHeader("To", to)
	m.SetHeader("Subject", "AY.com News Letter")
	m.SetBody("text/plain", report + ": " + message + "\n\nThank You.")

	d := gomail.NewDialer(
		"smtp.gmail.com", 587,
		os.Getenv("EMAIL_USER"),
		os.Getenv("EMAIL_PASS"),
	)

	return d.DialAndSend(m)
}
