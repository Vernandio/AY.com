package model

import (
	"time"
)

type Thread struct {
    ID                  string     `gorm:"primaryKey;type:uuid;default:uuid_generate_v4()"`
    UserID              string     `gorm:"type:text;not null"`
    Content             string     `gorm:"type:text;not null"`
    MediaURLs           StringArray`gorm:"type:text[]"`
    IsAdvertisement     bool       `gorm:"default:false"`
    ScheduledPostAt     *time.Time `gorm:"type:timestamp"`
    CreatedAt           time.Time  `gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
    ReplyPermission     string     `gorm:"type:varchar(255);not null"`
    PostedInCommunityID *string    `gorm:"type:text;default:null"`
    Pinned              bool       `gorm:"default:false"`
    Categories          StringArray`gorm:"type:text[]"`
}