package handlers

import (
	"net/http"
	"strconv"

	"gims/dto"
	"gims/helpers"
	"gims/middleware"
	"gims/service"

	"github.com/gin-gonic/gin"
)

type AttendanceHandler struct {
	attendanceService service.AttendanceService
}

func NewAttendanceHandler(attendanceService service.AttendanceService) *AttendanceHandler {
	return &AttendanceHandler{attendanceService: attendanceService}
}

func (h *AttendanceHandler) Create(c *gin.Context) {
	var req dto.CreateAttendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid request", err.Error())
		return
	}
	resp, err := h.attendanceService.Create(&req, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c), middleware.GetClientIP(c), middleware.GetUserAgent(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	helpers.SuccessResponse(c, http.StatusCreated, "Attendance created successfully", resp, nil)
}

func (h *AttendanceHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid attendance ID", err)
		return
	}
	resp, err := h.attendanceService.GetByID(uint(id), middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusNotFound, err.Error(), err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "Attendance retrieved successfully", resp, nil)
}

func (h *AttendanceHandler) GetAll(c *gin.Context) {
	var query dto.AttendanceListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid query", err.Error())
		return
	}
	resp, total, err := h.attendanceService.GetAll(&query, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve attendance", err)
		return
	}
	page := query.Page
	if page < 1 {
		page = 1
	}
	limit := query.Limit
	if limit < 1 || limit > 100 {
		limit = 10
	}
	helpers.SuccessResponse(c, http.StatusOK, "Attendance retrieved successfully", resp, &helpers.Meta{Page: page, Limit: limit, Total: total})
}

func (h *AttendanceHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid attendance ID", err)
		return
	}
	var req dto.UpdateAttendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid request", err.Error())
		return
	}
	resp, err := h.attendanceService.Update(uint(id), &req, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c), middleware.GetClientIP(c), middleware.GetUserAgent(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "Attendance updated successfully", resp, nil)
}

func (h *AttendanceHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid attendance ID", err)
		return
	}
	if err := h.attendanceService.Delete(uint(id), middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c), middleware.GetClientIP(c), middleware.GetUserAgent(c)); err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "Attendance deleted successfully", nil, nil)
}

func (h *AttendanceHandler) CheckIn(c *gin.Context) {
	var req dto.CheckInRequest
	_ = c.ShouldBindJSON(&req)
	resp, err := h.attendanceService.CheckIn(&req, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c), middleware.GetClientIP(c), middleware.GetUserAgent(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "Checked in successfully", resp, nil)
}

func (h *AttendanceHandler) CheckOut(c *gin.Context) {
	var req dto.CheckOutRequest
	_ = c.ShouldBindJSON(&req)
	resp, err := h.attendanceService.CheckOut(&req, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c), middleware.GetClientIP(c), middleware.GetUserAgent(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "Checked out successfully", resp, nil)
}

func (h *AttendanceHandler) GetSummary(c *gin.Context) {
	var query dto.AttendanceListQuery
	_ = c.ShouldBindQuery(&query)
	summary, err := h.attendanceService.GetSummary(&query, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve attendance summary", err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "Attendance summary retrieved successfully", summary, nil)
}

func (h *AttendanceHandler) GetReport(c *gin.Context) {
	var query dto.AttendanceListQuery
	_ = c.ShouldBindQuery(&query)
	report, err := h.attendanceService.GetReport(&query, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve attendance report", err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "Attendance report retrieved successfully", report, nil)
}
