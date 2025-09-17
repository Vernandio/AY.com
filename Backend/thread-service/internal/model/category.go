package model

type Category struct {
	Title string `gorm:"type:varchar(255);not null"`
}