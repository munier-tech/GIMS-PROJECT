package handlers

import (
	"net/http"

	"gims/dto"
	"gims/helpers"
	"gims/middleware"
	"gims/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid request", err.Error())
		return
	}

	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	resp, err := h.authService.Login(&req, ipAddress, userAgent)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusUnauthorized, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Login successful", resp, nil)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	if err := h.authService.Logout(userID); err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Logout failed", err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Logged out successfully", nil, nil)
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)

	resp, err := h.authService.GetCurrentUser(userID)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusNotFound, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Current user retrieved", resp, nil)
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)

	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid request", err.Error())
		return
	}

	if err := h.authService.ChangePassword(userID, &req); err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Password changed successfully", nil, nil)
}
