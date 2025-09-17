package model

type PollVote struct {
	ID             string `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	PollID         string `gorm:"type:uuid;not null"`
	UserID         string `gorm:"type:text;not null"`
	SelectedOption string `gorm:"type:text;not null"`
}
