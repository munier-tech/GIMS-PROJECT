package handlers

import (
	"net/http"
	"strconv"

	"gims/helpers"
	"gims/middleware"
	"gims/service"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	dashboardService service.DashboardService
}

func NewDashboardHandler(dashboardService service.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboardService: dashboardService}
}

func (h *DashboardHandler) GetSummary(c *gin.Context) {
	summary, err := h.dashboardService.GetSummary(middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve dashboard summary", err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Dashboard summary retrieved successfully", summary, nil)
}

func (h *DashboardHandler) GetEmployeeStatistics(c *gin.Context) {
	stats, err := h.dashboardService.GetEmployeeStatistics()
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve employee statistics", err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Employee statistics retrieved successfully", stats, nil)
}

func (h *DashboardHandler) GetRecentActivities(c *gin.Context) {
	limit := 10
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	activities, err := h.dashboardService.GetRecentActivities(limit)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve recent activities", err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Recent activities retrieved successfully", activities, nil)
}
