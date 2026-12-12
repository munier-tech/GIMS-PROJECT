package models

import (
	"time"

	"gorm.io/gorm"
)

type Department struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"size:100;not null" json:"name"`
	Code        string         `gorm:"uniqueIndex:idx_departments_code,where:deleted_at IS NULL;size:20;not null" json:"code"`
	Description string         `gorm:"size:500" json:"description"`
	HeadID      *uint          `json:"head_id,omitempty"`
	Head        *Employee      `json:"head,omitempty"`
	Status      string         `gorm:"size:20;default:'active'" json:"status"`
	Employees   []Employee     `gorm:"foreignKey:DepartmentID" json:"-"`
	Records     []Record       `gorm:"foreignKey:DepartmentID" json:"-"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Department) TableName() string {
	return "departments"
}
