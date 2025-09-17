package model

import "time"

type Message struct {
	ID        string    `gorm:"primaryKey"`
	ChatID    string    `gorm:"not null"`
	SenderID  string    `gorm:"not null"`
	Text      string    `gorm:"not null"`
	SentAt    time.Time `gorm:"default:current_timestamp"`
	UnsentAt    *time.Time `gorm:"nullable"`
	MediaURL  *string   `gorm:"nullable"`
}
