package model

type PremiumRequest struct {
	ID     string    `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	UserID string    `gorm:"type:text;not null"`
	Reason string    `gorm:"type:text;not null"`
	Face   string    `gorm:"type:text"`
	Status string      `gorm:"type:text;not null"`
	IdentityCard string `gorm:"type:text;not null"`
}