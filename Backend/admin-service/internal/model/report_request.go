package model

type ReportRequest struct {
	ID     string    `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	ReporterID string    `gorm:"type:text;not null"`
	ReportedID string    `gorm:"type:text;not null"`
	Reason string    `gorm:"type:text;not null"`
	Status string      `gorm:"type:text;not null"`
}