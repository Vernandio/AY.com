package model

import (
	"time"
)

type Community struct {
	ID          string    `gorm:"type:uuid;default:uuid_generate_v4();primary_key"`
	Name        string    `gorm:"type:varchar(255);not null"`
	Description string    `gorm:"type:text;not null"`
	Icon        string    `gorm:"type:varchar(255)"`
	Banner      string    `gorm:"type:varchar(255)"`
	Categories  StringArray  `gorm:"type:text[]"`
	Rules       string    `gorm:"type:text"`
	CreatedAt   time.Time `gorm:"default:current_timestamp"`
	Review      bool 	  `gorm:"default:false"`
}

