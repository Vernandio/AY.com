package model

import (
	"time"
)

type Poll struct {
    ID        string `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
    ThreadID  string `gorm:"type:uuid;not null"`
    Options   StringArray  `gorm:"type:text[];not null"`
    ExpireAt  time.Time `gorm:"type:timestamp;default:NULL"`
}