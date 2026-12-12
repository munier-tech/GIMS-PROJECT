package service

import (
	"errors"
	"strconv"

	"gims/constants"
	"gims/models"
	"gims/repo"
)

type RoleService interface {
	GetAll() ([]*models.Role, error)
	GetByID(id uint) (*models.Role, error)
	GetPermissions() ([]*models.Permission, error)
	AssignPermissions(roleID uint, permissionIDs []uint, currentUserID uint, ipAddress, userAgent string) error
}

type roleService struct {
	roleRepo     repo.RoleRepo
	permRepo     repo.PermissionRepo
	activityRepo repo.ActivityRepo
}

func NewRoleService(roleRepo repo.RoleRepo, permRepo repo.PermissionRepo, activityRepo repo.ActivityRepo) RoleService {
	return &roleService{
		roleRepo:     roleRepo,
		permRepo:     permRepo,
		activityRepo: activityRepo,
	}
}

func (s *roleService) GetAll() ([]*models.Role, error) {
	return s.roleRepo.GetAllRolesRepo()
}

func (s *roleService) GetByID(id uint) (*models.Role, error) {
	return s.roleRepo.GetRoleByID(id)
}

func (s *roleService) GetPermissions() ([]*models.Permission, error) {
	return s.permRepo.GetAllPermissionsRepo()
}

func (s *roleService) AssignPermissions(roleID uint, permissionIDs []uint, currentUserID uint, ipAddress, userAgent string) error {
	role, err := s.roleRepo.GetRoleByID(roleID)
	if err != nil {
		return errors.New("role not found")
	}

	if role.Name == constants.RoleSuperAdmin {
		return errors.New("cannot modify super admin permissions")
	}

	for _, pid := range permissionIDs {
		_, err := s.permRepo.GetPermissionByID(pid)
		if err != nil {
			return errors.New("invalid permission ID: " + strconv.Itoa(int(pid)))
		}
	}

	if err := s.roleRepo.AssignRolePermissionsRepo(roleID, permissionIDs); err != nil {
		return err
	}

	s.logActivity(currentUserID, constants.ActionAssignRole, constants.EntityRole, roleID, "Updated permissions for role: "+role.Name, ipAddress, userAgent)
	return nil
}

func (s *roleService) logActivity(userID uint, action, entityType string, entityID uint, description, ipAddress, userAgent string) {
	log := &models.ActivityLog{
		UserID:      userID,
		Action:      action,
		EntityType:  entityType,
		EntityID:    entityID,
		Description: description,
		IPAddress:   ipAddress,
		UserAgent:   userAgent,
	}
	s.activityRepo.CreateActivityRepo(log)
}
