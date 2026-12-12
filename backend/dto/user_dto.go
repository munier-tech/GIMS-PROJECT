package dto

type CreateUserRequest struct {
	Username   string `json:"username" binding:"required,min=3,max=50"`
	Email      string `json:"email" binding:"required,email,max=100"`
	Password   string `json:"password" binding:"required,min=6"`
	FullName   string `json:"full_name" binding:"required,min=2,max=100"`
	RoleID     uint   `json:"role_id" binding:"required"`
	EmployeeID *uint  `json:"employee_id,omitempty"`
}

type UpdateUserRequest struct {
	Username   string `json:"username" binding:"omitempty,min=3,max=50"`
	Email      string `json:"email" binding:"omitempty,email,max=100"`
	FullName   string `json:"full_name" binding:"omitempty,min=2,max=100"`
	RoleID     uint   `json:"role_id" binding:"omitempty"`
	EmployeeID *uint  `json:"employee_id,omitempty"`
	IsActive   *bool  `json:"is_active,omitempty"`
}

type UpdateUserStatusRequest struct {
	IsActive *bool `json:"is_active" binding:"required"`
}

type UserListQuery struct {
	Page     int    `form:"page,default=1"`
	Limit    int    `form:"limit,default=10"`
	Search   string `form:"search"`
	RoleID   uint   `form:"role_id"`
	IsActive *bool  `form:"is_active"`
	SortBy   string `form:"sort_by,default=created_at"`
	SortDesc *bool  `form:"sort_desc"`
}

type UserResponse struct {
	ID                uint           `json:"id"`
	Username          string         `json:"username"`
	Email             string         `json:"email"`
	FullName          string         `json:"full_name"`
	RoleID            uint           `json:"role_id"`
	RoleName          string         `json:"role_name"`
	IsActive          bool           `json:"is_active"`
	ProfilePicture    string         `json:"profile_picture"`
	ProfilePictureURL string         `json:"profile_picture_url"`
	LastLogin         *string        `json:"last_login"`
	CreatedAt         string         `json:"created_at"`
	UpdatedAt         string         `json:"updated_at"`
	Employee          *EmployeeBasic `json:"employee,omitempty"`
}
