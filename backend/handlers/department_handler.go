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

type DepartmentHandler struct {
	deptService service.DepartmentService
}

func NewDepartmentHandler(deptService service.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{deptService: deptService}
}

func (h *DepartmentHandler) Create(c *gin.Context) {
	var req dto.CreateDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetCurrentUserID(c)
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	resp, err := h.deptService.Create(&req, userID, ipAddress, userAgent)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusCreated, "Department created successfully", resp, nil)
}

func (h *DepartmentHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid department ID", err)
		return
	}

	resp, err := h.deptService.GetByID(uint(id))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusNotFound, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Department retrieved successfully", resp, nil)
}

func (h *DepartmentHandler) GetAll(c *gin.Context) {
	var query dto.DepartmentListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid query", err.Error())
		return
	}

	resp, total, err := h.deptService.GetAll(&query)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve departments", err)
		return
	}

	meta := &helpers.Meta{
		Page:  query.Page,
		Limit: query.Limit,
		Total: total,
	}
	helpers.SuccessResponse(c, http.StatusOK, "Departments retrieved successfully", resp, meta)
}

func (h *DepartmentHandler) GetAllSimple(c *gin.Context) {
	depts, err := h.deptService.GetAllSimple()
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve departments", err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Departments retrieved successfully", depts, nil)
}

func (h *DepartmentHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid department ID", err)
		return
	}

	var req dto.UpdateDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetCurrentUserID(c)
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	resp, err := h.deptService.Update(uint(id), &req, userID, ipAddress, userAgent)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Department updated successfully", resp, nil)
}

func (h *DepartmentHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid department ID", err)
		return
	}

	userID := middleware.GetCurrentUserID(c)
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	if err := h.deptService.Delete(uint(id), userID, ipAddress, userAgent); err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Department deleted successfully", nil, nil)
}
