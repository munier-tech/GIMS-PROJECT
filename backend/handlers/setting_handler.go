package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"gims/dto"
	"gims/helpers"
	"gims/middleware"
	"gims/service"

	"github.com/gin-gonic/gin"
)

type SettingHandler struct {
	settingService service.SettingService
	uploadDir      string
	uploadMaxMB    int64
}

func NewSettingHandler(settingService service.SettingService, uploadDir string, uploadMaxMB int64) *SettingHandler {
	if uploadDir == "" {
		uploadDir = "uploads"
	}
	if uploadMaxMB < 1 {
		uploadMaxMB = 10
	}
	return &SettingHandler{settingService: settingService, uploadDir: uploadDir, uploadMaxMB: uploadMaxMB}
}

func (h *SettingHandler) GetSettings(c *gin.Context) {
	resp, err := h.settingService.GetSettings()
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve settings", err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "Settings retrieved successfully", resp, nil)
}

func (h *SettingHandler) UpdateSettings(c *gin.Context) {
	var req dto.UpdateSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid request", err.Error())
		return
	}
	resp, err := h.settingService.UpdateSettings(&req, middleware.GetCurrentUserID(c), middleware.GetClientIP(c), middleware.GetUserAgent(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "Settings updated successfully", resp, nil)
}

func (h *SettingHandler) GetPublicSettings(c *gin.Context) {
	resp, err := h.settingService.GetPublicSettings()
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve public settings", err)
		return
	}
	helpers.SuccessResponse(c, http.StatusOK, "Public settings retrieved successfully", resp, nil)
}

var logoExtensions = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true, ".webp": true,
}

func (h *SettingHandler) UploadLogo(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		// also accept "logo" field name
		file, err = c.FormFile("logo")
	}
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "No logo file provided", err)
		return
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !logoExtensions[ext] {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid logo file type. Allowed: png, jpg, jpeg, gif, svg, webp", fmt.Errorf("invalid extension %s", ext))
		return
	}
	if h.uploadMaxMB > 0 && file.Size > h.uploadMaxMB*1024*1024 {
		helpers.ErrorResponse(c, http.StatusBadRequest, fmt.Sprintf("Logo file exceeds maximum size of %d MB", h.uploadMaxMB), fmt.Errorf("file too large"))
		return
	}
	dir := filepath.Join(h.uploadDir, "logo")
	if err := os.MkdirAll(dir, 0755); err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to save logo", err)
		return
	}
	storedName := "logo" + ext
	storedPath := filepath.Join(dir, storedName)
	if err := c.SaveUploadedFile(file, storedPath); err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to save logo", err)
		return
	}
	relPath := filepath.ToSlash(storedPath)
	if err := h.settingService.SetLogoPath(relPath, middleware.GetCurrentUserID(c), middleware.GetClientIP(c), middleware.GetUserAgent(c)); err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to update logo setting", err)
		return
	}
	resp, _ := h.settingService.GetSettings()
	helpers.SuccessResponse(c, http.StatusOK, "Logo uploaded successfully", resp, nil)
}

func (h *SettingHandler) GetLogo(c *gin.Context) {
	path, err := h.settingService.GetLogoPath()
	if err != nil || path == "" {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Logo not found"})
		return
	}
	abs := filepath.Clean(path)
	if _, err := os.Stat(abs); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Logo not found"})
		return
	}
	c.File(abs)
}
