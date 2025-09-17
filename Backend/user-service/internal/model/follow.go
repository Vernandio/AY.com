package model

type Follow struct {
	FollowerID string    `gorm:"primaryKey"`
	FollowedID string    `gorm:"primaryKey"`
}
