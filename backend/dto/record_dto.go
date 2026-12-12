package dto

import "time"

type CreateRecordRequest struct {
	Title        string     `json:"title" binding:"required,min=2,max=200"`
	ReferenceNo  string     `json:"reference_no" binding:"required,min=3,max=50"`
	Category     string     `json:"category" binding:"omitempty,max=50"`
	Description  string     `json:"description" binding:"omitempty,max=1000"`
	DepartmentID uint       `json:"department_id" binding:"required"`
	RecordDate   *time.Time `json:"record_date,omitempty"`
	Status       string     `json:"status" binding:"omitempty,oneof=draft submitted under_review approved rejected archived"`
}

type UpdateRecordRequest struct {
	Title        string     `json:"title" binding:"omitempty,min=2,max=200"`
	ReferenceNo  string     `json:"reference_no" binding:"omitempty,min=3,max=50"`
	Category     string     `json:"category" binding:"omitempty,max=50"`
	Description  string     `json:"description" binding:"omitempty,max=1000"`
	DepartmentID uint       `json:"department_id" binding:"omitempty"`
	RecordDate   *time.Time `json:"record_date,omitempty"`
	Status       string     `json:"status" binding:"omitempty,oneof=draft submitted under_review approved rejected archived"`
}

type RecordListQuery struct {
	Page         int    `form:"page,default=1"`
	Limit        int    `form:"limit,default=10"`
	Search       string `form:"search"`
	Category     string `form:"category"`
	DepartmentID uint   `form:"department_id"`
	Status       string `form:"status"`
	SortBy       string `form:"sort_by,default=created_at"`
	SortDesc     *bool  `form:"sort_desc"`
}

type RecordResponse struct {
	ID           uint             `json:"id"`
	Title        string           `json:"title"`
	ReferenceNo  string           `json:"reference_no"`
	Category     string           `json:"category"`
	Description  string           `json:"description"`
	DepartmentID uint             `json:"department_id"`
	Department   *DepartmentBasic `json:"department,omitempty"`
	CreatedByID  uint             `json:"created_by_id"`
	CreatedBy    *UserBasic       `json:"created_by,omitempty"`
	RecordDate   *string          `json:"record_date"`
	Status       string           `json:"status"`
	FileName     string           `json:"file_name"`
	FileSize     int64            `json:"file_size"`
	MimeType     string           `json:"mime_type"`
	HasFile      bool             `json:"has_file"`
	CreatedAt    string           `json:"created_at"`
	UpdatedAt    string           `json:"updated_at"`
}
