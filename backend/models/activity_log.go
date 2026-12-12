package models

import (
	"time"

	"gorm.io/gorm"
)

type ActivityLog struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	UserID      uint           `gorm:"not null;index" json:"user_id"`
	User        User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Action      string         `gorm:"size:50;not null;index" json:"action"`
	EntityType  string         `gorm:"size:50;not null;index" json:"entity_type"`
	EntityID    uint           `json:"entity_id"`
	Description string         `gorm:"size:500" json:"description"`
	IPAddress   string         `gorm:"size:45" json:"ip_address"`
	UserAgent   string         `gorm:"size:500" json:"user_agent"`
	CreatedAt   time.Time      `json:"created_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (ActivityLog) TableName() string {
	return "activity_logs"
}
