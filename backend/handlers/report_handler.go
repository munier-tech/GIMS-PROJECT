package handlers

import (
	"net/http"
	"time"

	"gims/dto"
	"gims/helpers"
	"gims/middleware"
	"gims/service"

	"github.com/gin-gonic/gin"
)

type ReportHandler struct {
	reportService service.ReportService
}

func NewReportHandler(reportService service.ReportService) *ReportHandler {
	return &ReportHandler{reportService: reportService}
}

func validReportDate(s string) bool {
	if s == "" {
		return true
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func reportDatesValid(c *gin.Context, from, to string) bool {
	if !validReportDate(from) || !validReportDate(to) {
		helpers.ValidationErrorResponse(c, "Invalid query", "date_from and date_to must be YYYY-MM-DD dates")
		return false
	}
	return true
}

func (h *ReportHandler) GetRecordsReport(c *gin.Context) {
	var query dto.RecordsReportQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid query", err.Error())
		return
	}
	if !reportDatesValid(c, query.DateFrom, query.DateTo) {
		return
	}
	resp, err := h.reportService.GetRecordsReport(&query, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate records report", err)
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
	helpers.SuccessResponse(c, http.StatusOK, "Records report retrieved successfully", resp, &helpers.Meta{Page: page, Limit: limit, Total: resp.Total})
}

func (h *ReportHandler) GetEmployeesReport(c *gin.Context) {
	var query dto.EmployeesReportQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid query", err.Error())
		return
	}
	if !reportDatesValid(c, query.DateFrom, query.DateTo) {
		return
	}
	resp, err := h.reportService.GetEmployeesReport(&query, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate employee report", err)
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
	helpers.SuccessResponse(c, http.StatusOK, "Employee report retrieved successfully", resp, &helpers.Meta{Page: page, Limit: limit, Total: resp.Total})
}

func (h *ReportHandler) GetDepartmentsReport(c *gin.Context) {
	var query dto.DepartmentsReportQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid query", err.Error())
		return
	}
	resp, err := h.reportService.GetDepartmentsReport(&query, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate department report", err)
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
	helpers.SuccessResponse(c, http.StatusOK, "Department report retrieved successfully", resp, &helpers.Meta{Page: page, Limit: limit, Total: resp.Total})
}

func (h *ReportHandler) GetDepartmentMastersReport(c *gin.Context) {
	var query dto.DepartmentsReportQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		helpers.ValidationErrorResponse(c, "Invalid query", err.Error())
		return
	}
	resp, err := h.reportService.GetDepartmentMastersReport(&query, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate department masters report", err)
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
	helpers.SuccessResponse(c, http.StatusOK, "Department masters report retrieved successfully", resp, &helpers.Meta{Page: page, Limit: limit, Total: resp.Total})
}

func serveExport(c *gin.Context, data []byte, mime string, filename string, err error) {
	if err != nil {
		helpers.ErrorResponse(c, http.StatusInternalServerError, "Failed to export report", err)
		return
	}
	c.Header("Content-Disposition", "attachment; filename=\""+filename+"\"")
	c.Data(http.StatusOK, mime, data)
}

func (h *ReportHandler) ExportRecords(c *gin.Context) {
	var query dto.RecordsReportQuery
	_ = c.ShouldBindQuery(&query)
	if !reportDatesValid(c, query.DateFrom, query.DateTo) {
		return
	}
	var exp dto.ReportExportQuery
	_ = c.ShouldBindQuery(&exp)
	data, mime, filename, err := h.reportService.ExportRecords(&query, exp.Format, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	serveExport(c, data, mime, filename, err)
}

func (h *ReportHandler) ExportEmployees(c *gin.Context) {
	var query dto.EmployeesReportQuery
	_ = c.ShouldBindQuery(&query)
	if !reportDatesValid(c, query.DateFrom, query.DateTo) {
		return
	}
	var exp dto.ReportExportQuery
	_ = c.ShouldBindQuery(&exp)
	data, mime, filename, err := h.reportService.ExportEmployees(&query, exp.Format, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	serveExport(c, data, mime, filename, err)
}

func (h *ReportHandler) ExportDepartments(c *gin.Context) {
	var query dto.DepartmentsReportQuery
	_ = c.ShouldBindQuery(&query)
	var exp dto.ReportExportQuery
	_ = c.ShouldBindQuery(&exp)
	data, mime, filename, err := h.reportService.ExportDepartments(&query, exp.Format, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	serveExport(c, data, mime, filename, err)
}

func (h *ReportHandler) ExportDepartmentMasters(c *gin.Context) {
	var query dto.DepartmentsReportQuery
	_ = c.ShouldBindQuery(&query)
	var exp dto.ReportExportQuery
	_ = c.ShouldBindQuery(&exp)
	data, mime, filename, err := h.reportService.ExportDepartmentMasters(&query, exp.Format, middleware.GetCurrentUserID(c), middleware.GetCurrentUserRole(c))
	serveExport(c, data, mime, filename, err)
}
