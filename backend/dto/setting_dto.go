package dto

type UpdateSettingsRequest struct {
	InstitutionName *string `json:"institution_name" binding:"omitempty,max=200"`
	Tagline         *string `json:"tagline" binding:"omitempty,max=200"`
	ContactEmail    *string `json:"contact_email" binding:"omitempty,max=100"`
	ContactPhone    *string `json:"contact_phone" binding:"omitempty,max=30"`
	Address         *string `json:"address" binding:"omitempty,max=500"`
}

type SettingsResponse struct {
	InstitutionName string `json:"institution_name"`
	Tagline         string `json:"tagline"`
	ContactEmail    string `json:"contact_email"`
	ContactPhone    string `json:"contact_phone"`
	Address         string `json:"address"`
	HasLogo         bool   `json:"has_logo"`
}

type PublicSettingsResponse struct {
	InstitutionName string `json:"institution_name"`
	Tagline         string `json:"tagline"`
	HasLogo         bool   `json:"has_logo"`
}
