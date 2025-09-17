package model

type Reply struct {
	ID       string `gorm:"type:text;not null;primaryKey"`
	ParentID string `gorm:"type:text;not null"`
	UserID   string `gorm:"type:text;not null"`
}