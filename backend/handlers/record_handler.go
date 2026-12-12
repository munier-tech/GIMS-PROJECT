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

type RecordHandler struct {
	recordService service.RecordService
	uploadDir     string
	uploadMaxMB   int64
}

func NewRecordHandler(recordService service.RecordService, uploadDir string, uploadMaxMB int64) *RecordHandler {
	if uploadDir == "" {
		uploadDir = "uploads"
	}
	if uploadMaxMB < 1 {
		uploadMaxMB = 10
	}
	return &RecordHandler{recordService: recordService, uploadDir: uploadDir, uploadMaxMB: uploadMaxMB}
}

var recordFileExtensions = map[string]bool{
	".pdf": true, ".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
	".doc": true, ".docx": true, ".xls": true, ".xlsx": true, ".txt": true, ".csv": true, ".zip": true,
}

func (h *RecordHandler) UploadAttachment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid record ID", err)
		return
	}
	file, err := c.FormFile("file")
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "No file provided", err)
		return
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !recordFileExtensions[ext] {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid file type. Allowed: pdf, png, jpg, jpeg, gif, doc, docx, xls, xlsx, txt, csv, zip", fmt.Errorf("invalid extension %s", ext))
		return
	}
	if h.uploadMaxMB > 0 && file.Size > h.uploadMaxMB*1024*1024 {
		helpers.ErrorResponse(c, http.StatusBadRequest, fmt.Sprintf("File exceeds maximum size of %d MB", h.uploadMaxMB), fmt.Errorf("file too large"))
		return
	}
	dir := filepath.Join(h.uploadDir, "records")
	if err := os.MkdirAll(dir, 0755); err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to save file", err)
		return
	}
	storedName := fmt.Sprintf("record-%d-%d%s", id, time.Now().UnixNano(), ext)
	storedPath := filepath.Join(dir, storedName)
	if err := c.SaveUploadedFile(file, storedPath); err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to save file", err)
		return
	}
	mimeType := file.Header.Get("Content-Type")
	resp, oldPath, err := h.recordService.AttachFile(uint(id), file.Filename, filepath.ToSlash(storedPath), mimeType, file.Size, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c), middleware.GetClientIP(c), middleware.GetUserAgent(c))
	if err != nil {
		_ = os.Remove(storedPath)
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	if oldPath != "" && oldPath != filepath.ToSlash(storedPath) {
		_ = os.Remove(filepath.Clean(oldPath))
	}
	helpers.SuccessResponse(c, http.StatusOK, "Attachment uploaded successfully", resp, nil)
}

func (h *RecordHandler) DownloadAttachment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid record ID", err)
		return
	}
	record, err := h.recordService.GetFileInfo(uint(id), middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusNotFound, err.Error(), err)
		return
	}
	absPath := filepath.Clean(record.FilePath)
	if _, err := os.Stat(absPath); err != nil {
		helpers.ErrorResponse(c, http.StatusNotFound, "Attached file not found on server", err)
		return
	}
	c.Header("Content-Disposition", "attachment; filename=\""+record.FileName+"\"")
	c.File(absPath)
}

func (h *RecordHandler) DeleteAttachment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid record ID", err)
		return
	}
	oldPath, err := h.recordService.RemoveAttachment(uint(id), middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c), middleware.GetClientIP(c), middleware.GetUserAgent(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}
	if oldPath != "" {
		_ = os.Remove(filepath.Clean(oldPath))
	}
	helpers.SuccessResponse(c, http.StatusOK, "Attachment removed successfully", nil, nil)
}

func (h *RecordHandler) Create(c *gin.Context) {
	var req dto.CreateRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetCurrentUserID(c)
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	resp, err := h.recordService.Create(&req, userID, middleware.GetCurrentUserRole(c), ipAddress, userAgent)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusCreated, "Record created successfully", resp, nil)
}

func (h *RecordHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid record ID", err)
		return
	}

	resp, err := h.recordService.GetByID(uint(id), middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusNotFound, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Record retrieved successfully", resp, nil)
}

func (h *RecordHandler) GetAll(c *gin.Context) {
	var query dto.RecordListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid query", err.Error())
		return
	}

	resp, total, err := h.recordService.GetAll(&query, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve records", err)
		return
	}

	meta := &helpers.Meta{
		Page:  query.Page,
		Limit: query.Limit,
		Total: total,
	}
	helpers.SuccessResponse(c, http.StatusOK, "Records retrieved successfully", resp, meta)
}

func (h *RecordHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid record ID", err)
		return
	}

	var req dto.UpdateRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid request", err.Error())
		return
	}

	userID := middleware.GetCurrentUserID(c)
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	resp, err := h.recordService.Update(uint(id), &req, userID, middleware.GetCurrentUserRole(c), ipAddress, userAgent)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Record updated successfully", resp, nil)
}

func (h *RecordHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid record ID", err)
		return
	}

	userID := middleware.GetCurrentUserID(c)
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	if err := h.recordService.Delete(uint(id), userID, ipAddress, userAgent); err != nil {
		helpers.ErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	helpers.SuccessResponse(c, http.StatusOK, "Record deleted successfully", nil, nil)
}
