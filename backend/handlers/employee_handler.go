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

type EmployeeHandler struct {
	empService service.EmployeeService
}

func NewEmployeeHandler(empService service.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{empService: empService}
}

func (h *EmployeeHandler) Create(c *gin.Context) {
	var req dto.CreateEmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetCurrentUserID(c)
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	resp, err := h.empService.Create(&req, userID, ipAddress, userAgent)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusCreated, "Employee created successfully", resp, nil)
}

func (h *EmployeeHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid employee ID", err)
		return
	}

	resp, err := h.empService.GetByID(uint(id), middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusNotFound, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Employee retrieved successfully", resp, nil)
}

func (h *EmployeeHandler) GetAll(c *gin.Context) {
	var query dto.EmployeeListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid query", err.Error())
		return
	}

	resp, total, err := h.empService.GetAll(&query, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve employees", err)
		return
	}

	meta := &helpers.Meta{
		Page:  query.Page,
		Limit: query.Limit,
		Total: total,
	}
	helpers.SuccessResponse(c, http.StatusOK, "Employees retrieved successfully", resp, meta)
}

func (h *EmployeeHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid employee ID", err)
		return
	}

	var req dto.UpdateEmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetCurrentUserID(c)
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	resp, err := h.empService.Update(uint(id), &req, userID, middleware.GetCurrentUserRole(c), ipAddress, userAgent)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Employee updated successfully", resp, nil)
}

func (h *EmployeeHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid employee ID", err)
		return
	}

	var req dto.UpdateEmployeeStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetCurrentUserID(c)
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	resp, err := h.empService.UpdateStatus(uint(id), &req, userID, ipAddress, userAgent)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Employee status updated successfully", resp, nil)
}

func (h *EmployeeHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid employee ID", err)
		return
	}

	userID := middleware.GetCurrentUserID(c)
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	if err := h.empService.Delete(uint(id), userID, ipAddress, userAgent); err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Employee deleted successfully", nil, nil)
}

func (h *EmployeeHandler) GetByDepartment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid department ID", err)
		return
	}

	emps, err := h.empService.GetByDepartmentID(uint(id), middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve employees", err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Employees retrieved successfully", emps, nil)
}

func (h *EmployeeHandler) GetStatistics(c *gin.Context) {
	stats, err := h.empService.GetStatistics()
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve statistics", err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Statistics retrieved successfully", stats, nil)
}
