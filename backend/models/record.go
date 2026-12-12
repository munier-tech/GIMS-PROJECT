package models

import (
	"time"

	"gorm.io/gorm"
)

type Record struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Title        string         `gorm:"size:200;not null" json:"title"`
	ReferenceNo  string         `gorm:"uniqueIndex:idx_records_reference_no,where:deleted_at IS NULL;size:50;not null" json:"reference_no"`
	Category     string         `gorm:"size:50" json:"category"`
	Description  string         `gorm:"size:1000" json:"description"`
	DepartmentID uint           `gorm:"not null" json:"department_id"`
	Department   Department     `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
	CreatedByID  uint           `gorm:"not null" json:"created_by_id"`
	CreatedBy    User           `gorm:"foreignKey:CreatedByID" json:"created_by,omitempty"`
	RecordDate   *time.Time     `json:"record_date,omitempty"`
	Status       string         `gorm:"size:20;default:'draft'" json:"status"`
	FileName     string         `gorm:"size:255" json:"file_name"`
	FilePath     string         `gorm:"size:500" json:"-"`
	FileSize     int64          `json:"file_size"`
	MimeType     string         `gorm:"size:100" json:"mime_type"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Record) TableName() string {
	return "records"
}
