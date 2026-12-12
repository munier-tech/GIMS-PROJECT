package service

import (
	"errors"
	"net/mail"

	"gims/constants"
	"gims/dto"
	"gims/models"
	"gims/repo"
)

type SettingService interface {
	GetSettings() (*dto.SettingsResponse, error)
	UpdateSettings(req *dto.UpdateSettingsRequest, currentUserID uint, ipAddress, userAgent string) (*dto.SettingsResponse, error)
	GetPublicSettings() (*dto.PublicSettingsResponse, error)
	SetLogoPath(path string, currentUserID uint, ipAddress, userAgent string) error
	GetLogoPath() (string, error)
}

type settingService struct {
	settingRepo  repo.SettingRepo
	activityRepo repo.ActivityRepo
}

func NewSettingService(settingRepo repo.SettingRepo, activityRepo repo.ActivityRepo) SettingService {
	return &settingService{settingRepo: settingRepo, activityRepo: activityRepo}
}

const (
	settingInstitutionName = "institution_name"
	settingTagline         = "tagline"
	settingContactEmail    = "contact_email"
	settingContactPhone    = "contact_phone"
	settingAddress         = "address"
	settingLogoPath        = "logo_path"
)

func (s *settingService) getValue(key string) string {
	setting, err := s.settingRepo.GetByKey(key)
	if err != nil || setting == nil {
		return ""
	}
	return setting.Value
}

func (s *settingService) GetSettings() (*dto.SettingsResponse, error) {
	name := s.getValue(settingInstitutionName)
	if name == "" {
		name = "Government Institutional Management System"
	}
	return &dto.SettingsResponse{
		InstitutionName: name,
		Tagline:         s.getValue(settingTagline),
		ContactEmail:    s.getValue(settingContactEmail),
		ContactPhone:    s.getValue(settingContactPhone),
		Address:         s.getValue(settingAddress),
		HasLogo:         s.getValue(settingLogoPath) != "",
	}, nil
}

func (s *settingService) UpdateSettings(req *dto.UpdateSettingsRequest, currentUserID uint, ipAddress, userAgent string) (*dto.SettingsResponse, error) {
	if req.ContactEmail != nil && *req.ContactEmail != "" {
		if _, err := mail.ParseAddress(*req.ContactEmail); err != nil {
			return nil, errors.New("invalid contact_email")
		}
	}
	pairs := map[string]string{}
	if req.InstitutionName != nil {
		pairs[settingInstitutionName] = *req.InstitutionName
	}
	if req.Tagline != nil {
		pairs[settingTagline] = *req.Tagline
	}
	if req.ContactEmail != nil {
		pairs[settingContactEmail] = *req.ContactEmail
	}
	if req.ContactPhone != nil {
		pairs[settingContactPhone] = *req.ContactPhone
	}
	if req.Address != nil {
		pairs[settingAddress] = *req.Address
	}
	for k, v := range pairs {
		if err := s.settingRepo.UpsertSettingRepo(k, v); err != nil {
			return nil, err
		}
	}
	s.activityRepo.CreateActivityRepo(&models.ActivityLog{
		UserID: currentUserID, Action: constants.ActionUpdate, EntityType: constants.EntitySystemSetting,
		Description: "Updated system settings", IPAddress: ipAddress, UserAgent: userAgent,
	})
	return s.GetSettings()
}

func (s *settingService) GetPublicSettings() (*dto.PublicSettingsResponse, error) {
	name := s.getValue(settingInstitutionName)
	if name == "" {
		name = "Government Institutional Management System"
	}
	return &dto.PublicSettingsResponse{
		InstitutionName: name,
		Tagline:         s.getValue(settingTagline),
		HasLogo:         s.getValue(settingLogoPath) != "",
	}, nil
}

func (s *settingService) SetLogoPath(path string, currentUserID uint, ipAddress, userAgent string) error {
	if err := s.settingRepo.UpsertSettingRepo(settingLogoPath, path); err != nil {
		return err
	}
	s.activityRepo.CreateActivityRepo(&models.ActivityLog{
		UserID: currentUserID, Action: constants.ActionUpdate, EntityType: constants.EntitySystemSetting,
		Description: "Uploaded institution logo", IPAddress: ipAddress, UserAgent: userAgent,
	})
	return nil
}

func (s *settingService) GetLogoPath() (string, error) {
	p := s.getValue(settingLogoPath)
	if p == "" {
		return "", nil
	}
	return p, nil
}
