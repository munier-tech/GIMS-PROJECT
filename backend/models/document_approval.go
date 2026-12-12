package models

import (
	"time"

	"gorm.io/gorm"
)

type DocumentApproval struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	RecordID   uint           `gorm:"not null;index" json:"record_id"`
	Record     Record         `gorm:"foreignKey:RecordID" json:"record,omitempty"`
	ActorID    uint           `gorm:"not null;index" json:"actor_id"`
	Actor      User           `gorm:"foreignKey:ActorID" json:"actor,omitempty"`
	Action     string         `gorm:"size:20;not null" json:"action"`
	FromStatus string         `gorm:"size:20" json:"from_status"`
	ToStatus   string         `gorm:"size:20" json:"to_status"`
	Comment    string         `gorm:"size:1000" json:"comment"`
	CreatedAt  time.Time      `json:"created_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

func (DocumentApproval) TableName() string {
	return "document_approvals"
}
