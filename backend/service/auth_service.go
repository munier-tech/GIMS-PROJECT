package service

import (
	"errors"
	"time"

	"gims/constants"
	"gims/dto"
	"gims/helpers"
	"gims/models"
	"gims/repo"
)

type AuthService interface {
	Login(req *dto.LoginRequest, ipAddress, userAgent string) (*dto.LoginResponse, error)
	GetCurrentUser(userID uint) (*dto.UserResponse, error)
	ChangePassword(userID uint, req *dto.ChangePasswordRequest) error
	Logout(userID uint) error
}

type authService struct {
	userRepo     repo.UserRepo
	activityRepo repo.ActivityRepo
	cfg          *Config
}

type Config struct {
	JWTSecret      string
	JWTExpireHours int
}

func NewAuthService(userRepo repo.UserRepo, activityRepo repo.ActivityRepo, jwtSecret string, jwtExpireHours int) AuthService {
	return &authService{
		userRepo:     userRepo,
		activityRepo: activityRepo,
		cfg: &Config{
			JWTSecret:      jwtSecret,
			JWTExpireHours: jwtExpireHours,
		},
	}
}

func (s *authService) Login(req *dto.LoginRequest, ipAddress, userAgent string) (*dto.LoginResponse, error) {
	user, err := s.userRepo.GetUserByEmail(req.Email)
	if err != nil {
		s.logActivity(0, constants.ActionLogin, constants.EntityUser, 0, "Failed login attempt: user not found", ipAddress, userAgent)
		return nil, errors.New("invalid credentials")
	}

	if !user.IsActive {
		s.logActivity(user.ID, constants.ActionLogin, constants.EntityUser, user.ID, "Failed login attempt: account deactivated", ipAddress, userAgent)
		return nil, errors.New("account is deactivated")
	}

	if !helpers.CheckPasswordHash(req.Password, user.Password) {
		s.logActivity(user.ID, constants.ActionLogin, constants.EntityUser, user.ID, "Failed login attempt: invalid password", ipAddress, userAgent)
		return nil, errors.New("invalid credentials")
	}

	token, err := helpers.GenerateToken(user.ID, user.Email, user.Role.Name, user.Username, s.cfg.JWTSecret, s.cfg.JWTExpireHours)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	now := time.Now()
	user.LastLogin = &now
	if err := s.userRepo.UpdateUserRepo(user); err != nil {
		return nil, errors.New("failed to update last login")
	}

	s.logActivity(user.ID, constants.ActionLogin, constants.EntityUser, user.ID, "User logged in successfully", ipAddress, userAgent)

	return &dto.LoginResponse{
		Token: token,
		User: dto.AuthUserResponse{
			ID:                user.ID,
			Username:          user.Username,
			Email:             user.Email,
			FullName:          user.FullName,
			RoleID:            user.RoleID,
			RoleName:          user.Role.Name,
			IsActive:          user.IsActive,
			ProfilePictureURL: profilePictureURL(user),
			CreatedAt:         user.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}

func (s *authService) GetCurrentUser(userID uint) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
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
		CreatedAt:         user.CreatedAt.Format(time.RFC3339),
	}, nil
}

func (s *authService) ChangePassword(userID uint, req *dto.ChangePasswordRequest) error {
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return errors.New("user not found")
	}

	if !helpers.CheckPasswordHash(req.CurrentPassword, user.Password) {
		s.logActivity(userID, constants.ActionChangePassword, constants.EntityUser, userID, "Failed password change: incorrect current password", "", "")
		return errors.New("current password is incorrect")
	}

	hashedPassword, err := helpers.HashPassword(req.NewPassword)
	if err != nil {
		return errors.New("failed to hash password")
	}

	user.Password = hashedPassword
	if err := s.userRepo.UpdateUserRepo(user); err != nil {
		return errors.New("failed to update password")
	}

	s.logActivity(userID, constants.ActionChangePassword, constants.EntityUser, userID, "Password changed successfully", "", "")
	return nil
}

func (s *authService) Logout(userID uint) error {
	s.logActivity(userID, constants.ActionLogout, constants.EntityUser, userID, "User logged out", "", "")
	return nil
}

func (s *authService) logActivity(userID uint, action, entityType string, entityID uint, description, ipAddress, userAgent string) {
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
