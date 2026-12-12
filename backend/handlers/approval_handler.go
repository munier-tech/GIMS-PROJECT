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

type ApprovalHandler struct {
	approvalService service.ApprovalService
}

func NewApprovalHandler(approvalService service.ApprovalService) *ApprovalHandler {
	return &ApprovalHandler{approvalService: approvalService}
}

func (h *ApprovalHandler) GetAll(c *gin.Context) {
	var query dto.ApprovalListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid query", err.Error())
		return
	}
	resp, total, err := h.approvalService.List(&query, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve approvals", err)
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
	helpers.SuccessResponse(c, http.StatusOK, "Approvals retrieved successfully", resp, &helpers.Meta{Page: page, Limit: limit, Total: total})
}

func (h *ApprovalHandler) GetDetail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid record ID", err)
		return
	}
	resp, err := h.approvalService.GetDetail(uint(id), middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusNotFound, err.Error(), err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "Approval detail retrieved successfully", resp, nil)
}

func (h *ApprovalHandler) Submit(c *gin.Context)  { h.transition(c, h.approvalService.Submit) }
func (h *ApprovalHandler) Review(c *gin.Context)  { h.transition(c, h.approvalService.Review) }
func (h *ApprovalHandler) Approve(c *gin.Context) { h.transition(c, h.approvalService.Approve) }
func (h *ApprovalHandler) Reject(c *gin.Context)  { h.transition(c, h.approvalService.Reject) }

func (h *ApprovalHandler) transition(c *gin.Context, fn func(recordID uint, comment string, currentUserID uint, role string, ipAddress, userAgent string) (*dto.ApprovalDetailResponse, error)) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid record ID", err)
		return
	}
	var req dto.ApprovalActionRequest
	_ = c.ShouldBindJSON(&req)
	resp, err := fn(uint(id), req.Comment, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c), middleware.GetClientIP(c), middleware.GetUserAgent(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "Approval action completed successfully", resp, nil)
}

func (h *ApprovalHandler) GetReport(c *gin.Context) {
	report, err := h.approvalService.GetReport(middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve approvals report", err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "Approvals report retrieved successfully", report, nil)
}
