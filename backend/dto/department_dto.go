package dto

type CreateDepartmentRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=100"`
	Code        string `json:"code" binding:"required,min=2,max=20"`
	Description string `json:"description" binding:"omitempty,max=500"`
	HeadID      *uint  `json:"head_id,omitempty"`
	HeadUserID  *uint  `json:"head_user_id,omitempty"`
	Status      string `json:"status" binding:"omitempty,oneof=active inactive"`
}

type UpdateDepartmentRequest struct {
	Name        string `json:"name" binding:"omitempty,min=2,max=100"`
	Code        string `json:"code" binding:"omitempty,min=2,max=20"`
	Description string `json:"description" binding:"omitempty,max=500"`
	HeadID      *uint  `json:"head_id,omitempty"`
	HeadUserID  *uint  `json:"head_user_id,omitempty"`
	Status      string `json:"status" binding:"omitempty,oneof=active inactive"`
}

type DepartmentListQuery struct {
	Page     int    `form:"page,default=1"`
	Limit    int    `form:"limit,default=10"`
	Search   string `form:"search"`
	Status   string `form:"status"`
	SortBy   string `form:"sort_by,default=created_at"`
	SortDesc *bool  `form:"sort_desc"`
}

type DepartmentResponse struct {
	ID            uint           `json:"id"`
	Name          string         `json:"name"`
	Code          string         `json:"code"`
	Description   string         `json:"description"`
	HeadID        *uint          `json:"head_id"`
	Head          *EmployeeBasic `json:"head,omitempty"`
	Status        string         `json:"status"`
	EmployeeCount int            `json:"employee_count"`
	CreatedAt     string         `json:"created_at"`
	UpdatedAt     string         `json:"updated_at"`
}
