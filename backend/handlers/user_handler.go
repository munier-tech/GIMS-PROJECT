package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gims/dto"
	"gims/helpers"
	"gims/middleware"
	"gims/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService service.UserService
	roleService service.RoleService
	uploadDir   string
	uploadMaxMB int64
}

func NewUserHandler(userService service.UserService, roleService service.RoleService, uploadDir string, uploadMaxMB int64) *UserHandler {
	if uploadDir == "" {
		uploadDir = "uploads"
	}
	if uploadMaxMB < 1 {
		uploadMaxMB = 10
	}
	return &UserHandler{userService: userService, roleService: roleService, uploadDir: uploadDir, uploadMaxMB: uploadMaxMB}
}

var avatarExtensions = map[string]string{
	".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".webp": "image/webp",
}

// UploadProfilePicture handles POST /users/me/profile-picture for the
// authenticated user only (identity taken from JWT claims, never the body).
func (h *UserHandler) UploadProfilePicture(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	file, err := c.FormFile("file")
	if err != nil {
		file, err = c.FormFile("profile_picture")
	}
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "No profile picture file provided", err)
		return
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	wantType, ok := avatarExtensions[ext]
	if !ok {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid file type. Allowed: JPEG, PNG, WebP", fmt.Errorf("invalid extension %s", ext))
		return
	}
	if h.uploadMaxMB > 0 && file.Size > h.uploadMaxMB*1024*1024 {
		helpers.ErrorResponse(c, http.StatusBadRequest, fmt.Sprintf("Profile picture exceeds maximum size of %d MB", h.uploadMaxMB), fmt.Errorf("file too large"))
		return
	}
	if file.Size == 0 {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Profile picture file is empty", fmt.Errorf("empty file"))
		return
	}
	// Verify actual image content (backend validation is authoritative).
	src, err := file.Open()
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Failed to read uploaded file", err)
		return
	}
	head := make([]byte, 512)
	n, _ := src.Read(head)
	_ = src.Close()
	detected := http.DetectContentType(head[:n])
	if detected != wantType {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Uploaded file content is not a valid JPEG, PNG or WebP image", fmt.Errorf("detected %s", detected))
		return
	}

	dir := filepath.Join(h.uploadDir, "avatars")
	if err := os.MkdirAll(dir, 0755); err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to save profile picture", err)
		return
	}
	storedPath := filepath.Join(dir, fmt.Sprintf("user-%d-%d%s", userID, time.Now().UnixNano(), ext))
	if err := c.SaveUploadedFile(file, storedPath); err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to save profile picture", err)
		return
	}
	relPath := filepath.ToSlash(storedPath)
	resp, oldPath, err := h.userService.SetProfilePicture(userID, relPath, middleware.GetClientIP(c), middleware.GetUserAgent(c))
	if err != nil {
		_ = os.Remove(storedPath)
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	if oldPath != "" && oldPath != relPath {
		_ = os.Remove(filepath.Clean(oldPath))
	}
	helpers.SuccessResponse(c, http.StatusOK, "Profile picture updated successfully", resp, nil)
}

func (h *UserHandler) DeleteProfilePicture(c *gin.Context) {
	userID := middleware.GetCurrentUserID(c)
	resp, oldPath, err := h.userService.ClearProfilePicture(userID, middleware.GetClientIP(c), middleware.GetUserAgent(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	if oldPath != "" {
		_ = os.Remove(filepath.Clean(oldPath))
	}
	helpers.SuccessResponse(c, http.StatusOK, "Profile picture removed successfully", resp, nil)
}

// GetProfilePicture serves a user's avatar image (public, like the institution
// logo, so plain <img> tags can load it).
func (h *UserHandler) GetProfilePicture(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid user ID"})
		return
	}
	path, err := h.userService.GetProfilePicturePath(uint(id))
	if err != nil || path == "" {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Profile picture not found"})
		return
	}
	abs := filepath.Clean(path)
	if _, err := os.Stat(abs); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Profile picture not found"})
		return
	}
	c.Header("Cache-Control", "public, max-age=300")
	c.File(abs)
}

func (h *UserHandler) Create(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetCurrentUserID(c)
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	resp, err := h.userService.Create(&req, userID, ipAddress, userAgent)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusCreated, "User created successfully", resp, nil)
}

func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	resp, err := h.userService.GetByID(uint(id))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusNotFound, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "User retrieved successfully", resp, nil)
}

func (h *UserHandler) GetAll(c *gin.Context) {
	var query dto.UserListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid query", err.Error())
		return
	}

	resp, total, err := h.userService.GetAll(&query)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve users", err)
		return
	}

	meta := &helpers.Meta{
		Page:  query.Page,
		Limit: query.Limit,
		Total: total,
	}
	helpers.SuccessResponse(c, http.StatusOK, "Users retrieved successfully", resp, meta)
}

func (h *UserHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetCurrentUserID(c)
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	resp, err := h.userService.Update(uint(id), &req, userID, ipAddress, userAgent)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "User updated successfully", resp, nil)
}

func (h *UserHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	var req dto.UpdateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetCurrentUserID(c)
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	resp, err := h.userService.UpdateStatus(uint(id), &req, userID, ipAddress, userAgent)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "User status updated successfully", resp, nil)
}

func (h *UserHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	userID := middleware.GetCurrentUserID(c)
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	if err := h.userService.Delete(uint(id), userID, ipAddress, userAgent); err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "User deleted successfully", nil, nil)
}

func (h *UserHandler) GetRoles(c *gin.Context) {
	roles, err := h.userService.GetRoles()
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve roles", err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Roles retrieved successfully", roles, nil)
}

func (h *UserHandler) GetPermissions(c *gin.Context) {
	perms, err := h.roleService.GetPermissions()
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve permissions", err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Permissions retrieved successfully", perms, nil)
}

func (h *UserHandler) AssignRolePermissions(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid role ID", err)
		return
	}

	var req struct {
		PermissionIDs []uint `json:"permission_ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetCurrentUserID(c)
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	if err := h.roleService.AssignPermissions(uint(id), req.PermissionIDs, userID, ipAddress, userAgent); err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Role permissions updated successfully", nil, nil)
}
