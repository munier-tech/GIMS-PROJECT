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

type NotificationHandler struct {
	notificationService service.NotificationService
}

func NewNotificationHandler(notificationService service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notificationService: notificationService}
}

func (h *NotificationHandler) GetAll(c *gin.Context) {
	var query dto.NotificationListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid query", err.Error())
		return
	}
	userID := middleware.GetCurrentUserID(c)
	resp, total, err := h.notificationService.List(userID, &query)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve notifications", err)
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
	helpers.SuccessResponse(c, http.StatusOK, "Notifications retrieved successfully", resp, &helpers.Meta{Page: page, Limit: limit, Total: total})
}

func (h *NotificationHandler) GetUnreadCount(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	count, err := h.notificationService.UnreadCount(userID)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve unread count", err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "Unread count retrieved successfully", gin.H{"unread_count": count, "count": count}, nil)
}

func (h *NotificationHandler) MarkRead(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid notification ID", err)
		return
	}
	userID := middleware.GetCurrentUserID(c)
	if err := h.notificationService.MarkRead(userID, uint(id), middleware.GetClientIP(c), middleware.GetUserAgent(c)); err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "Notification marked as read", nil, nil)
}

func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	if err := h.notificationService.MarkAllRead(userID, middleware.GetClientIP(c), middleware.GetUserAgent(c)); err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to mark notifications as read", err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "All notifications marked as read", nil, nil)
}

func (h *NotificationHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid notification ID", err)
		return
	}
	userID := middleware.GetCurrentUserID(c)
	if err := h.notificationService.Delete(userID, uint(id), middleware.GetClientIP(c), middleware.GetUserAgent(c)); err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "Notification deleted successfully", nil, nil)
}
