package models

import (
	"time"

	"gorm.io/gorm"
)

type Employee struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	EmployeeID     string         `gorm:"uniqueIndex:idx_employees_employee_id,where:deleted_at IS NULL;size:50;not null" json:"employee_id"`
	FullName       string         `gorm:"size:100;not null" json:"full_name"`
	Email          string         `gorm:"uniqueIndex:idx_employees_email,where:deleted_at IS NULL;size:100" json:"email"`
	Phone          string         `gorm:"size:20" json:"phone"`
	Gender         string         `gorm:"size:10" json:"gender"`
	Address        string         `gorm:"size:500" json:"address"`
	JobTitle       string         `gorm:"size:100" json:"job_title"`
	DepartmentID   uint           `gorm:"not null" json:"department_id"`
	Department     Department     `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
	EmploymentType string         `gorm:"size:20;default:'full_time'" json:"employment_type"`
	EmploymentDate *time.Time     `json:"employment_date,omitempty"`
	Status         string         `gorm:"size:20;default:'active'" json:"status"`
	UserID         *uint          `gorm:"uniqueIndex:idx_employees_user_id,where:deleted_at IS NULL" json:"user_id,omitempty"`
	User           *User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Employee) TableName() string {
	return "employees"
}
