package model

import "time"

type Notification struct {
	ID        string    `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	UserID    string    `gorm:"type:text"`
	Content   string    `gorm:"type:text"`
	SentAt    time.Time `gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
	Type      string    `gorm:"type:text"`
	ItemID    string    `gorm:"type:text"`
}
