package dto

import "time"

type CreateAttendanceRequest struct {
	EmployeeID     uint       `json:"employee_id" binding:"required"`
	AttendanceDate *time.Time `json:"attendance_date" binding:"required"`
	CheckIn        *time.Time `json:"check_in,omitempty"`
	CheckOut       *time.Time `json:"check_out,omitempty"`
	Status         string     `json:"status" binding:"omitempty,oneof=present absent late leave"`
	Notes          string     `json:"notes" binding:"omitempty,max=500"`
}

type UpdateAttendanceRequest struct {
	AttendanceDate *time.Time `json:"attendance_date,omitempty"`
	CheckIn        *time.Time `json:"check_in,omitempty"`
	CheckOut       *time.Time `json:"check_out,omitempty"`
	Status         string     `json:"status" binding:"omitempty,oneof=present absent late leave"`
	Notes          string     `json:"notes" binding:"omitempty,max=500"`
}

type CheckInRequest struct {
	EmployeeID uint   `json:"employee_id,omitempty"`
	Status     string `json:"status" binding:"omitempty,oneof=present late"`
	Notes      string `json:"notes" binding:"omitempty,max=500"`
}

type CheckOutRequest struct {
	EmployeeID uint   `json:"employee_id,omitempty"`
	Notes      string `json:"notes" binding:"omitempty,max=500"`
}

type AttendanceListQuery struct {
	Page         int    `form:"page,default=1"`
	Limit        int    `form:"limit,default=10"`
	Search       string `form:"search"`
	EmployeeID   uint   `form:"employee_id"`
	DepartmentID uint   `form:"department_id"`
	Status       string `form:"status" binding:"omitempty,oneof=present absent late leave"`
	Date         string `form:"date"`
	DateFrom     string `form:"date_from"`
	DateTo       string `form:"date_to"`
	SortBy       string `form:"sort_by,default=attendance_date"`
	SortDesc     *bool  `form:"sort_desc"`
}

type AttendanceResponse struct {
	ID             uint           `json:"id"`
	EmployeeID     uint           `json:"employee_id"`
	Employee       *EmployeeBasic `json:"employee,omitempty"`
	AttendanceDate string         `json:"attendance_date"`
	CheckIn        *string        `json:"check_in"`
	CheckOut       *string        `json:"check_out"`
	Status         string         `json:"status"`
	WorkHours      *float64       `json:"work_hours"`
	Notes          string         `json:"notes"`
	CreatedByID    uint           `json:"created_by_id"`
	CreatedAt      string         `json:"created_at"`
	UpdatedAt      string         `json:"updated_at"`
}
