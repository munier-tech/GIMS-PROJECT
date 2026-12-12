package service

import (
	"errors"
	"fmt"
	"time"

	"gims/constants"
	"gims/dto"
	"gims/helpers"
	"gims/models"
	"gims/repo"
)

type UserService interface {
	Create(req *dto.CreateUserRequest, currentUserID uint, ipAddress, userAgent string) (*dto.UserResponse, error)
	GetByID(id uint) (*dto.UserResponse, error)
	GetAll(query *dto.UserListQuery) ([]*dto.UserResponse, int64, error)
	Update(id uint, req *dto.UpdateUserRequest, currentUserID uint, ipAddress, userAgent string) (*dto.UserResponse, error)
	UpdateStatus(id uint, req *dto.UpdateUserStatusRequest, currentUserID uint, ipAddress, userAgent string) (*dto.UserResponse, error)
	Delete(id uint, currentUserID uint, ipAddress, userAgent string) error
	GetRoles() ([]*models.Role, error)
	SetProfilePicture(userID uint, relPath string, ipAddress, userAgent string) (*dto.UserResponse, string, error)
	ClearProfilePicture(userID uint, ipAddress, userAgent string) (*dto.UserResponse, string, error)
	GetProfilePicturePath(userID uint) (string, error)
}

type userService struct {
	userRepo     repo.UserRepo
	roleRepo     repo.RoleRepo
	employeeRepo repo.EmployeeRepo
	activityRepo repo.ActivityRepo
}

func NewUserService(userRepo repo.UserRepo, roleRepo repo.RoleRepo, employeeRepo repo.EmployeeRepo, activityRepo repo.ActivityRepo) UserService {
	return &userService{
		userRepo:     userRepo,
		roleRepo:     roleRepo,
		employeeRepo: employeeRepo,
		activityRepo: activityRepo,
	}
}

func (s *userService) Create(req *dto.CreateUserRequest, currentUserID uint, ipAddress, userAgent string) (*dto.UserResponse, error) {
	exists, err := s.userRepo.UserExistsByEmail(req.Email, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("email already exists")
	}

	exists, err = s.userRepo.UserExistsByUsername(req.Username, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("username already exists")
	}

	_, err = s.roleRepo.GetRoleByID(req.RoleID)
	if err != nil {
		return nil, errors.New("invalid role")
	}

	if req.EmployeeID != nil {
		emp, err := s.employeeRepo.GetEmployeeByID(*req.EmployeeID)
		if err != nil {
			return nil, errors.New("invalid employee")
		}
		if emp.UserID != nil {
			return nil, errors.New("employee already has a user account")
		}
	}

	hashedPassword, err := helpers.HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	user := &models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPassword,
		FullName: req.FullName,
		RoleID:   req.RoleID,
		IsActive: true,
	}

	if err := s.userRepo.CreateUserRepo(user); err != nil {
		return nil, err
	}

	if req.EmployeeID != nil {
		emp, _ := s.employeeRepo.GetEmployeeByID(*req.EmployeeID)
		emp.UserID = &user.ID
		s.employeeRepo.UpdateEmployeeRepo(emp)
	}

	s.logActivity(currentUserID, constants.ActionCreate, constants.EntityUser, user.ID, "Created user: "+user.Username, ipAddress, userAgent)

	return s.toResponse(user), nil
}

func (s *userService) GetByID(id uint) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}
	return s.toResponse(user), nil
}

func (s *userService) GetAll(query *dto.UserListQuery) ([]*dto.UserResponse, int64, error) {
	repoQuery := &repo.UserListQuery{
		Page:     query.Page,
		Limit:    query.Limit,
		Search:   query.Search,
		RoleID:   query.RoleID,
		IsActive: query.IsActive,
		SortBy:   query.SortBy,
		SortDesc: query.SortDesc != nil && *query.SortDesc,
	}

	if repoQuery.Page < 1 {
		repoQuery.Page = 1
	}
	if repoQuery.Limit < 1 || repoQuery.Limit > 100 {
		repoQuery.Limit = 10
	}

	users, total, err := s.userRepo.GetAllUsersRepo(repoQuery)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]*dto.UserResponse, len(users))
	for i, u := range users {
		responses[i] = s.toResponse(u)
	}

	return responses, total, nil
}

func (s *userService) Update(id uint, req *dto.UpdateUserRequest, currentUserID uint, ipAddress, userAgent string) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if req.Username != "" && req.Username != user.Username {
		exists, err := s.userRepo.UserExistsByUsername(req.Username, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("username already exists")
		}
		user.Username = req.Username
	}

	if req.Email != "" && req.Email != user.Email {
		exists, err := s.userRepo.UserExistsByEmail(req.Email, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("email already exists")
		}
		user.Email = req.Email
	}

	if req.FullName != "" {
		user.FullName = req.FullName
	}

	if req.RoleID > 0 {
		_, err := s.roleRepo.GetRoleByID(req.RoleID)
		if err != nil {
			return nil, errors.New("invalid role")
		}
		user.RoleID = req.RoleID
	}

	if req.EmployeeID != nil {
		if *req.EmployeeID > 0 {
			emp, err := s.employeeRepo.GetEmployeeByID(*req.EmployeeID)
			if err != nil {
				return nil, errors.New("invalid employee")
			}
			if emp.UserID != nil && *emp.UserID != user.ID {
				return nil, errors.New("employee already has a user account")
			}
		}
	}

	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	if err := s.userRepo.UpdateUserRepo(user); err != nil {
		return nil, err
	}

	if req.EmployeeID != nil {
		emp, _ := s.employeeRepo.GetEmployeeByID(*req.EmployeeID)
		if emp != nil {
			emp.UserID = &user.ID
			s.employeeRepo.UpdateEmployeeRepo(emp)
		}
	}

	s.logActivity(currentUserID, constants.ActionUpdate, constants.EntityUser, user.ID, "Updated user: "+user.Username, ipAddress, userAgent)

	return s.toResponse(user), nil
}

func (s *userService) UpdateStatus(id uint, req *dto.UpdateUserStatusRequest, currentUserID uint, ipAddress, userAgent string) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if user.ID == currentUserID {
		return nil, errors.New("cannot change own status")
	}

	if req.IsActive == nil {
		return nil, errors.New("is_active is required")
	}

	action := constants.ActionActivate
	if !*req.IsActive {
		action = constants.ActionDeactivate
	}

	user.IsActive = *req.IsActive
	if err := s.userRepo.UpdateUserStatusRepo(id, *req.IsActive); err != nil {
		return nil, err
	}

	s.logActivity(currentUserID, action, constants.EntityUser, user.ID, action+"d user: "+user.Username, ipAddress, userAgent)

	return s.toResponse(user), nil
}

func (s *userService) Delete(id uint, currentUserID uint, ipAddress, userAgent string) error {
	user, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return errors.New("user not found")
	}

	if user.ID == currentUserID {
		return errors.New("cannot delete own account")
	}

	username := user.Username
	if err := s.userRepo.DeleteUserRepo(id); err != nil {
		return err
	}

	s.logActivity(currentUserID, constants.ActionDelete, constants.EntityUser, id, "Deleted user: "+username, ipAddress, userAgent)
	return nil
}

func (s *userService) GetRoles() ([]*models.Role, error) {
	return s.roleRepo.GetAllRolesRepo()
}

func (s *userService) toResponse(user *models.User) *dto.UserResponse {
	var lastLogin *string
	if user.LastLogin != nil {
		s := user.LastLogin.Format(time.RFC3339)
		lastLogin = &s
	}

	var emp *dto.EmployeeBasic
	employee, err := s.employeeRepo.GetEmployeeByUserID(user.ID)
	if err == nil && employee != nil {
		deptName := ""
		if employee.Department.ID != 0 {
			deptName = employee.Department.Name
		}
		emp = &dto.EmployeeBasic{
			ID:         employee.ID,
			EmployeeID: employee.EmployeeID,
			FullName:   employee.FullName,
			JobTitle:   employee.JobTitle,
			Department: deptName,
		}
	}

	return &dto.UserResponse{
		ID:                user.ID,
		Username:          user.Username,
		Email:             user.Email,
		FullName:          user.FullName,
		RoleID:            user.RoleID,
		RoleName:          user.Role.Name,
		IsActive:          user.IsActive,
		ProfilePicture:    user.ProfilePicture,
		ProfilePictureURL: profilePictureURL(user),
		LastLogin:         lastLogin,
		CreatedAt:         user.CreatedAt.Format(time.RFC3339),
		UpdatedAt:         user.UpdatedAt.Format(time.RFC3339),
		Employee:          emp,
	}
}

func (s *userService) logActivity(userID uint, action, entityType string, entityID uint, description, ipAddress, userAgent string) {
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

func profilePictureURL(user *models.User) string {
	if user == nil || user.ProfilePicture == "" {
		return ""
	}
	return fmt.Sprintf("/api/v1/users/%d/profile-picture", user.ID)
}

func (s *userService) SetProfilePicture(userID uint, relPath string, ipAddress, userAgent string) (*dto.UserResponse, string, error) {
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return nil, "", errors.New("user not found")
	}
	oldPath := user.ProfilePicture
	user.ProfilePicture = relPath
	if err := s.userRepo.UpdateUserRepo(user); err != nil {
		return nil, oldPath, err
	}
	s.logActivity(userID, constants.ActionUpdate, constants.EntityUser, userID, "Updated profile picture", ipAddress, userAgent)
	return s.toResponse(user), oldPath, nil
}

func (s *userService) ClearProfilePicture(userID uint, ipAddress, userAgent string) (*dto.UserResponse, string, error) {
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return nil, "", errors.New("user not found")
	}
	oldPath := user.ProfilePicture
	user.ProfilePicture = ""
	if err := s.userRepo.UpdateUserRepo(user); err != nil {
		return nil, oldPath, err
	}
	s.logActivity(userID, constants.ActionUpdate, constants.EntityUser, userID, "Removed profile picture", ipAddress, userAgent)
	return s.toResponse(user), oldPath, nil
}

func (s *userService) GetProfilePicturePath(userID uint) (string, error) {
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return "", errors.New("user not found")
	}
	return user.ProfilePicture, nil
}
