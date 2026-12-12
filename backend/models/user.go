package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	Username       string         `gorm:"uniqueIndex:idx_users_username,where:deleted_at IS NULL;size:50;not null" json:"username"`
	Email          string         `gorm:"uniqueIndex:idx_users_email,where:deleted_at IS NULL;size:100;not null" json:"email"`
	Password       string         `gorm:"size:255;not null" json:"-"`
	FullName       string         `gorm:"size:100;not null" json:"full_name"`
	RoleID         uint           `gorm:"not null;default:4" json:"role_id"`
	Role           Role           `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	IsActive       bool           `gorm:"default:true" json:"is_active"`
	ProfilePicture string         `gorm:"size:500" json:"profile_picture"`
	LastLogin      *time.Time     `json:"last_login,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

func (User) TableName() string {
	return "users"
}
