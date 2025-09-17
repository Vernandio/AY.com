package model

type Like struct {
	ID       string `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	UserID   string `gorm:"type:text;not null"`
	ThreadID *string `gorm:"type:uuid;null"`
	ReplyID  *string `gorm:"type:uuid;null"`
}