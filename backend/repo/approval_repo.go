package repo

import (
	"gims/models"
	"gorm.io/gorm"
)

type ApprovalRepo struct {
	DB *gorm.DB
}

func RegisterApprovalRepo(db *gorm.DB) ApprovalRepo {
	return ApprovalRepo{DB: db}
}

func (r *ApprovalRepo) CreateApprovalRepo(a *models.DocumentApproval) error {
	return r.DB.Create(a).Error
}

func (r *ApprovalRepo) GetByRecord(recordID uint) ([]*models.DocumentApproval, error) {
	var items []*models.DocumentApproval
	err := r.DB.Preload("Actor.Role").Preload("Record.Department").Where("record_id = ?", recordID).Order("created_at ASC").Find(&items).Error
	return items, err
}

func (r *ApprovalRepo) GetRecent(limit int) ([]*models.DocumentApproval, error) {
	var items []*models.DocumentApproval
	if limit < 1 || limit > 100 {
		limit = 10
	}
	err := r.DB.Preload("Actor.Role").Preload("Record.Department").Preload("Record.CreatedBy.Role").Order("created_at DESC").Limit(limit).Find(&items).Error
	return items, err
}
