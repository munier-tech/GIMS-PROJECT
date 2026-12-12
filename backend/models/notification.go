package models

import (
	"time"

	"gorm.io/gorm"
)

type Notification struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	UserID     uint           `gorm:"not null;index" json:"user_id"`
	Title      string         `gorm:"size:200;not null" json:"title"`
	Message    string         `gorm:"size:1000;not null" json:"message"`
	Type       string         `gorm:"size:50" json:"type"`
	EntityType string         `gorm:"size:50" json:"entity_type"`
	EntityID   uint           `json:"entity_id"`
	IsRead     bool           `gorm:"default:false;index" json:"is_read"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Notification) TableName() string {
	return "notifications"
}
