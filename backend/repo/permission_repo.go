package repo

import (
	"gims/models"
	"gorm.io/gorm"
)

type PermissionRepo struct {
	DB *gorm.DB
}

func RegisterPermissionRepo(db *gorm.DB) PermissionRepo {
	return PermissionRepo{
		DB: db,
	}
}

func (r *PermissionRepo) CreatePermissionRepo(perm *models.Permission) error {
	return r.DB.Create(perm).Error
}

func (r *PermissionRepo) GetPermissionByID(id uint) (*models.Permission, error) {
	var perm models.Permission
	err := r.DB.First(&perm, id).Error
	return &perm, err
}

func (r *PermissionRepo) GetPermissionByName(name string) (*models.Permission, error) {
	var perm models.Permission
	err := r.DB.Where("name = ?", name).First(&perm).Error
	if err != nil {
		return nil, err
	}
	return &perm, nil
}

func (r *PermissionRepo) GetAllPermissionsRepo() ([]*models.Permission, error) {
	var perms []*models.Permission
	err := r.DB.Order("category, name").Find(&perms).Error
	return perms, err
}

func (r *PermissionRepo) GetPermissionsByCategoryRepo(category string) ([]*models.Permission, error) {
	var perms []*models.Permission
	err := r.DB.Where("category = ?", category).Order("name").Find(&perms).Error
	return perms, err
}

func (r *PermissionRepo) UpdatePermissionRepo(perm *models.Permission) error {
	return r.DB.Save(perm).Error
}

func (r *PermissionRepo) DeletePermissionRepo(id uint) error {
	return r.DB.Delete(&models.Permission{}, id).Error
}
