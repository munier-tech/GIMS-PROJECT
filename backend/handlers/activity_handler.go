package handlers

import (
	"net/http"
	"strconv"

	"gims/helpers"
	"gims/repo"

	"github.com/gin-gonic/gin"
)

type ActivityHandler struct {
	activityRepo repo.ActivityRepo
}

func NewActivityHandler(activityRepo repo.ActivityRepo) *ActivityHandler {
	return &ActivityHandler{activityRepo: activityRepo}
}

func (h *ActivityHandler) GetAll(c *gin.Context) {
	page := 1
	limit := 10
	search := c.Query("search")
	action := c.Query("action")
	entityType := c.Query("entity_type")

	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	logs, total, err := h.activityRepo.GetAllActivityLogs(page, limit, search, action, entityType)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve activity logs", err)
		return
	}

	meta := &helpers.Meta{
		Page:  page,
		Limit: limit,
		Total: total,
	}
	helpers.SuccessResponse(c, http.StatusOK, "Activity logs retrieved successfully", logs, meta)
}
