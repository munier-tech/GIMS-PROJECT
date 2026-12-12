package repo

import (
	"gims/models"
	"gorm.io/gorm"
)

type RoleRepo struct {
	DB *gorm.DB
}

func RegisterRoleRepo(db *gorm.DB) RoleRepo {
	return RoleRepo{
		DB: db,
	}
}

func (r *RoleRepo) CreateRoleRepo(role *models.Role) error {
	return r.DB.Create(role).Error
}

func (r *RoleRepo) GetRoleByID(id uint) (*models.Role, error) {
	var role models.Role
	err := r.DB.Preload("Permissions").First(&role, id).Error
	return &role, err
}

func (r *RoleRepo) GetRoleName(name string) (*models.Role, error) {
	var role models.Role
	err := r.DB.Preload("Permissions").Where("name = ?", name).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *RoleRepo) GetAllRolesRepo() ([]*models.Role, error) {
	var roles []*models.Role
	err := r.DB.Preload("Permissions").Find(&roles).Error
	return roles, err
}

func (r *RoleRepo) UpdateRoleRepo(role *models.Role) error {
	return r.DB.Save(role).Error
}

func (r *RoleRepo) DeleteRoleRepo(id uint) error {
	return r.DB.Delete(&models.Role{}, id).Error
}

func (r *RoleRepo) AssignRolePermissionsRepo(roleID uint, permissionIDs []uint) error {
	// Deduplicate permission IDs while preserving order
	seen := make(map[uint]struct{})
	var uniquePerms []uint
	for _, pid := range permissionIDs {
		if _, ok := seen[pid]; !ok {
			seen[pid] = struct{}{}
			uniquePerms = append(uniquePerms, pid)
		}
	}
	permissionIDs = uniquePerms

	return r.DB.Transaction(func(tx *gorm.DB) error {
		// Permanently remove existing role-permission associations (Unscoped bypasses soft-delete)
		if err := tx.Unscoped().Where("role_id = ?", roleID).Delete(&models.RolePermission{}).Error; err != nil {
			return err
		}
		if len(permissionIDs) == 0 {
			return nil
		}
		var rolePerms []models.RolePermission
		for _, pid := range permissionIDs {
			rolePerms = append(rolePerms, models.RolePermission{RoleID: roleID, PermissionID: pid})
		}
		return tx.Create(&rolePerms).Error
	})
}

func (r *RoleRepo) GetRolePermissionsRepo(roleID uint) ([]models.Permission, error) {
	var permissions []models.Permission
	err := r.DB.Table("permissions").
		Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Where("role_permissions.role_id = ?", roleID).
		Find(&permissions).Error
	return permissions, err
}
