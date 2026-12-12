package dto

import "time"

type CreateEmployeeRequest struct {
	EmployeeID     string     `json:"employee_id" binding:"required,min=3,max=50"`
	FullName       string     `json:"full_name" binding:"required,min=2,max=100"`
	Email          string     `json:"email" binding:"omitempty,email,max=100"`
	Phone          string     `json:"phone" binding:"omitempty,max=20"`
	Gender         string     `json:"gender" binding:"omitempty,oneof=male female other"`
	Address        string     `json:"address" binding:"omitempty,max=500"`
	JobTitle       string     `json:"job_title" binding:"omitempty,max=100"`
	DepartmentID   uint       `json:"department_id" binding:"required"`
	EmploymentType string     `json:"employment_type" binding:"omitempty,oneof=full_time part_time contract temporary internship"`
	EmploymentDate *time.Time `json:"employment_date,omitempty"`
	Status         string     `json:"status" binding:"omitempty,oneof=active inactive archived"`
	UserID         *uint      `json:"user_id,omitempty"`
}

type UpdateEmployeeRequest struct {
	EmployeeID     string     `json:"employee_id" binding:"omitempty,min=3,max=50"`
	FullName       string     `json:"full_name" binding:"omitempty,min=2,max=100"`
	Email          string     `json:"email" binding:"omitempty,email,max=100"`
	Phone          string     `json:"phone" binding:"omitempty,max=20"`
	Gender         string     `json:"gender" binding:"omitempty,oneof=male female other"`
	Address        string     `json:"address" binding:"omitempty,max=500"`
	JobTitle       string     `json:"job_title" binding:"omitempty,max=100"`
	DepartmentID   uint       `json:"department_id" binding:"omitempty"`
	EmploymentType string     `json:"employment_type" binding:"omitempty,oneof=full_time part_time contract temporary internship"`
	EmploymentDate *time.Time `json:"employment_date,omitempty"`
	Status         string     `json:"status" binding:"omitempty,oneof=active inactive archived"`
	UserID         *uint      `json:"user_id,omitempty"`
}

type UpdateEmployeeStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=active inactive archived"`
}

type EmployeeListQuery struct {
	Page           int    `form:"page,default=1"`
	Limit          int    `form:"limit,default=10"`
	Search         string `form:"search"`
	DepartmentID   uint   `form:"department_id"`
	Status         string `form:"status"`
	EmploymentType string `form:"employment_type"`
	SortBy         string `form:"sort_by,default=created_at"`
	SortDesc       *bool  `form:"sort_desc"`
}

type EmployeeResponse struct {
	ID             uint             `json:"id"`
	EmployeeID     string           `json:"employee_id"`
	FullName       string           `json:"full_name"`
	Email          string           `json:"email"`
	Phone          string           `json:"phone"`
	Gender         string           `json:"gender"`
	Address        string           `json:"address"`
	JobTitle       string           `json:"job_title"`
	DepartmentID   uint             `json:"department_id"`
	Department     *DepartmentBasic `json:"department,omitempty"`
	EmploymentType string           `json:"employment_type"`
	EmploymentDate *string          `json:"employment_date"`
	Status         string           `json:"status"`
	UserID         *uint            `json:"user_id"`
	User           *UserBasic       `json:"user,omitempty"`
	CreatedAt      string           `json:"created_at"`
	UpdatedAt      string           `json:"updated_at"`
}
