package model

type Block struct {
	BlockerId string    `gorm:"primaryKey"`
	BlockedId string    `gorm:"primaryKey"`
}
