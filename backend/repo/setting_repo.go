package repo

import (
	"gims/models"
	"gorm.io/gorm"
)

type SettingRepo struct {
	DB *gorm.DB
}

func RegisterSettingRepo(db *gorm.DB) SettingRepo {
	return SettingRepo{DB: db}
}

func (r *SettingRepo) GetByKey(key string) (*models.SystemSetting, error) {
	var s models.SystemSetting
	err := r.DB.Where("key = ?", key).First(&s).Error
	return &s, err
}

func (r *SettingRepo) GetAllSettingsRepo() ([]*models.SystemSetting, error) {
	var items []*models.SystemSetting
	err := r.DB.Find(&items).Error
	return items, err
}

func (r *SettingRepo) UpsertSettingRepo(key, value string) error {
	existing, err := r.GetByKey(key)
	if err == nil && existing != nil {
		existing.Value = value
		return r.DB.Save(existing).Error
	}
	// Also handle soft-deleted tombstone with same key: revive via Unscoped lookup.
	var tombstone models.SystemSetting
	if err := r.DB.Unscoped().Where("key = ?", key).First(&tombstone).Error; err == nil {
		tombstone.Value = value
		tombstone.DeletedAt = gorm.DeletedAt{}
		return r.DB.Unscoped().Save(&tombstone).Error
	}
	return r.DB.Create(&models.SystemSetting{Key: key, Value: value}).Error
}
