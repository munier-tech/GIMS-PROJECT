package models

import (
	"time"

	"gorm.io/gorm"
)

type Attendance struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	EmpID          uint           `gorm:"column:employee_id;not null;uniqueIndex:idx_attendance_emp_date,where:deleted_at IS NULL" json:"employee_id"`
	Employee       Employee       `gorm:"foreignKey:EmpID" json:"employee,omitempty"`
	AttendanceDate time.Time      `gorm:"type:date;not null;uniqueIndex:idx_attendance_emp_date,where:deleted_at IS NULL" json:"attendance_date"`
	CheckIn        *time.Time     `json:"check_in,omitempty"`
	CheckOut       *time.Time     `json:"check_out,omitempty"`
	Status         string         `gorm:"size:20;default:'present'" json:"status"`
	Notes          string         `gorm:"size:500" json:"notes"`
	CreatedByID    uint           `gorm:"not null" json:"created_by_id"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Attendance) TableName() string {
	return "attendances"
}
