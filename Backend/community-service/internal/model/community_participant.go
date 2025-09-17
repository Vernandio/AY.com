package model

import (
	"time"
)

type CommunityParticipant struct {
	CommunityID string    `gorm:"type:uuid;not null;primary_key"`
	UserID      string    `gorm:"type:text;not null;primary_key"` 
	Role        string    `gorm:"type:varchar(50);"`
	JoinedAt    time.Time `gorm:"default:current_timestamp"`
}
