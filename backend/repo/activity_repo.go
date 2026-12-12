package repo

import (
	"gims/models"
	"gorm.io/gorm"
)

type ActivityRepo struct {
	DB *gorm.DB
}

func RegisterActivityRepo(db *gorm.DB) ActivityRepo {
	return ActivityRepo{
		DB: db,
	}
}

func (r *ActivityRepo) CreateActivityRepo(log *models.ActivityLog) error {
	return r.DB.Create(log).Error
}

func (r *ActivityRepo) GetAllActivityLogs(page, limit int, search, action, entityType string) ([]*models.ActivityLog, int64, error) {
	var logs []*models.ActivityLog
	var total int64

	db := r.DB.Model(&models.ActivityLog{}).Preload("User.Role")

	if search != "" {
		searchTerm := "%" + search + "%"
		db = db.Where("description ILIKE ? OR action ILIKE ? OR entity_type ILIKE ?", searchTerm, searchTerm, searchTerm)
	}

	if action != "" {
		db = db.Where("action = ?", action)
	}

	if entityType != "" {
		db = db.Where("entity_type = ?", entityType)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	db = db.Order("created_at DESC")

	offset := (page - 1) * limit
	db = db.Offset(offset).Limit(limit)

	err := db.Find(&logs).Error
	return logs, total, err
}

func (r *ActivityRepo) GetActivityLogsByUserID(userID uint, page, limit int) ([]*models.ActivityLog, int64, error) {
	var logs []*models.ActivityLog
	var total int64

	db := r.DB.Model(&models.ActivityLog{}).Where("user_id = ?", userID)

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	db = db.Order("created_at DESC").Offset((page - 1) * limit).Limit(limit)

	err := db.Find(&logs).Error
	return logs, total, err
}

func (r *ActivityRepo) GetActivityLogsByEntity(entityType string, entityID uint) ([]*models.ActivityLog, error) {
	var logs []*models.ActivityLog
	err := r.DB.Where("entity_type = ? AND entity_id = ?", entityType, entityID).
		Order("created_at DESC").
		Find(&logs).Error
	return logs, err
}
