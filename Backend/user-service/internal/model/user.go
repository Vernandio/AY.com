package model

import "time"

type User struct {
	ID               string    `gorm:"primaryKey"`
	Name             string    `gorm:"not null"`
	Username         string    `gorm:"unique;not null"`
	Email            string    `gorm:"unique;not null"`
	Password         *string   `gorm:"nullable"`
	Gender           string    `gorm:"not null"`
	ProfilePicture   string    `gorm:"not null"`
	Banner           string    `gorm:"not null"`
	DateOfBirth      time.Time `gorm:"not null"`
	SecurityQuestion string    `gorm:"not null"`
	SecurityAnswer   string    `gorm:"not null"`
	IsVerified       bool      `gorm:"default:false"`
	IsActive         bool      `gorm:"default:true"`
	IsBanned         bool      `gorm:"default:false"`
	IsPrivate        bool      `gorm:"default:false"`
	Bio              string    `gorm:"type:text"`
	CreatedAt        time.Time `gorm:"default:current_timestamp"`
	IsSubscribe 	 bool      `gorm:"default:false"`
	IsAdmin		     bool      `gorm:"default:false"`
}
