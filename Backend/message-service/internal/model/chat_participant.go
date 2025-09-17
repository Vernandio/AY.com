package model

type ChatParticipant struct {
	ChatID  string `gorm:"primaryKey"`
	UserID  string `gorm:"primaryKey"`
}
