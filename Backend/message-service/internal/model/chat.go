package model

import "time"

type Chat struct {
	ID        string    `gorm:"primaryKey"`
	CreatedAt time.Time `gorm:"default:current_timestamp"`
	Name 	  *string    `gorm:"nullable"`
	IsGroup   bool      `gorm:"default:false"`
}
