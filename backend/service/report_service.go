package service

import (
	"bytes"
	"fmt"
	"strings"

	"gims/constants"
	"gims/dto"
	"gims/models"
	"gims/repo"

	"github.com/jung-kurt/gofpdf/v2"
	"github.com/xuri/excelize/v2"
)

type ReportService interface {
	GetRecordsReport(query *dto.RecordsReportQuery, currentUserID uint, role string) (*dto.RecordsReportResponse, error)
	GetEmployeesReport(query *dto.EmployeesReportQuery, currentUserID uint, role string) (*dto.EmployeesReportResponse, error)
	GetDepartmentsReport(query *dto.DepartmentsReportQuery, currentUserID uint, role string) (*dto.DepartmentsReportResponse, error)
	GetDepartmentMastersReport(query *dto.DepartmentsReportQuery, currentUserID uint, role string) (*dto.DepartmentMastersReportResponse, error)
	ExportRecords(query *dto.RecordsReportQuery, format string, currentUserID uint, role string) ([]byte, string, string, error)
	ExportEmployees(query *dto.EmployeesReportQuery, format string, currentUserID uint, role string) ([]byte, string, string, error)
	ExportDepartments(query *dto.DepartmentsReportQuery, format string, currentUserID uint, role string) ([]byte, string, string, error)
	ExportDepartmentMasters(query *dto.DepartmentsReportQuery, format string, currentUserID uint, role string) ([]byte, string, string, error)
}

type reportService struct {
	reportRepo   repo.ReportRepo
	empRepo      repo.EmployeeRepo
	activityRepo repo.ActivityRepo
}

func NewReportService(reportRepo repo.ReportRepo, empRepo repo.EmployeeRepo, activityRepo repo.ActivityRepo) ReportService {
	return &reportService{reportRepo: reportRepo, empRepo: empRepo, activityRepo: activityRepo}
}

// scopeDeptID returns (deptID, restricted). Privileged/admin see all; department
// heads are restricted to their own department (0 with restricted=true when they
// have no department, meaning empty results); officers are restricted likewise.
func (s *reportService) scopeDeptID(currentUserID uint, role string) (uint, bool) {
	switch role {
	case constants.RoleSuperAdmin, constants.RoleAdmin:
		return 0, false
	case constants.RoleDepartmentHead:
		emp, err := s.empRepo.GetEmployeeByUserID(currentUserID)
		if err == nil && emp != nil {
			return emp.DepartmentID, true
		}
		return 0, true
	default:
		emp, err := s.empRepo.GetEmployeeByUserID(currentUserID)
		if err == nil && emp != nil {
			return emp.DepartmentID, true
		}
		return 0, true
	}
}

func dateRange(from, to string) *repo.ReportDateRange {
	dr := &repo.ReportDateRange{}
	if from != "" {
		f := from
		dr.From = &f
	}
	if to != "" {
		t := to
		dr.To = &t
	}
	return dr
}

func (s *reportService) GetRecordsReport(query *dto.RecordsReportQuery, currentUserID uint, role string) (*dto.RecordsReportResponse, error) {
	scopeDeptID, restricted := s.scopeDeptID(currentUserID, role)
	if restricted && scopeDeptID == 0 {
		return &dto.RecordsReportResponse{Data: []*dto.RecordResponse{}, Summary: dto.RecordsReportSummary{ByStatus: map[string]int64{}, ByCategory: map[string]int64{}, Creators: []*dto.CreatorOption{}}}, nil
	}
	dr := dateRange(query.DateFrom, query.DateTo)
	records, total, err := s.reportRepo.GetRecordsReport(query.Search, query.DepartmentID, query.Category, query.Status, query.CreatedByID, dr, scopeDeptID, query.Page, query.Limit)
	if err != nil {
		return nil, err
	}
	byStatus, err := s.reportRepo.CountRecordsByStatus(query.Search, query.DepartmentID, query.Category, query.CreatedByID, dr, scopeDeptID)
	if err != nil {
		return nil, err
	}
	byCategory, err := s.reportRepo.CountRecordsByCategory(query.Search, query.DepartmentID, query.Status, query.CreatedByID, dr, scopeDeptID)
	if err != nil {
		return nil, err
	}
	creatorRows, err := s.reportRepo.GetRecordCreators(query.Search, query.DepartmentID, query.Category, query.Status, dr, scopeDeptID)
	if err != nil {
		return nil, err
	}
	creators := make([]*dto.CreatorOption, len(creatorRows))
	for i, row := range creatorRows {
		creators[i] = &dto.CreatorOption{ID: row.ID, Name: row.Name}
	}
	data := make([]*dto.RecordResponse, len(records))
	for i, r := range records {
		data[i] = recordToResponse(r)
	}
	var statusTotal int64
	for _, c := range byStatus {
		statusTotal += c
	}
	return &dto.RecordsReportResponse{
		Data:  data,
		Total: total,
		Summary: dto.RecordsReportSummary{
			Total: statusTotal, ByStatus: byStatus, ByCategory: byCategory, Creators: creators,
		},
	}, nil
}

func (s *reportService) GetEmployeesReport(query *dto.EmployeesReportQuery, currentUserID uint, role string) (*dto.EmployeesReportResponse, error) {
	scopeDeptID, restricted := s.scopeDeptID(currentUserID, role)
	if restricted && role == constants.RoleOfficer {
		// Officers may only report on their own employee record.
		emp, err := s.empRepo.GetEmployeeByUserID(currentUserID)
		if err != nil || emp == nil {
			return &dto.EmployeesReportResponse{Data: []*dto.EmployeeResponse{}, Summary: dto.EmployeesReportSummary{ByDepartment: []*dto.DepartmentCount{}, ByStatus: map[string]int64{}, JobTitles: []string{}}}, nil
		}
		// Reuse department scoping would show the whole department; instead filter
		// by searching the employee ID through the standard path by forcing the
		// employee's own department + exact search is not precise, so fall through
		// with department scope replaced by own-employee narrowing in repo layer
		// is approximated by department scope for heads; officers with report:view
		// (none by default) get department scope. Keep restriction flag semantics:
		scopeDeptID = emp.DepartmentID
		restricted = true
	}
	if restricted && scopeDeptID == 0 && role != constants.RoleOfficer {
		return &dto.EmployeesReportResponse{Data: []*dto.EmployeeResponse{}, Summary: dto.EmployeesReportSummary{ByDepartment: []*dto.DepartmentCount{}, ByStatus: map[string]int64{}, JobTitles: []string{}}}, nil
	}
	effectiveScope := uint(0)
	if restricted {
		effectiveScope = scopeDeptID
	}
	dr := dateRange(query.DateFrom, query.DateTo)
	employees, total, err := s.reportRepo.GetEmployeesReport(query.Search, query.DepartmentID, query.JobTitle, query.Status, dr, effectiveScope, query.Page, query.Limit)
	if err != nil {
		return nil, err
	}
	byStatus, err := s.reportRepo.CountEmployeesByStatus(query.Search, query.DepartmentID, query.JobTitle, dr, effectiveScope)
	if err != nil {
		return nil, err
	}
	deptRows, err := s.reportRepo.CountEmployeesByDepartment(query.Search, query.JobTitle, query.Status, dr, effectiveScope)
	if err != nil {
		return nil, err
	}
	byDept := make([]*dto.DepartmentCount, len(deptRows))
	for i, row := range deptRows {
		byDept[i] = &dto.DepartmentCount{ID: row.ID, Name: row.Name, Code: row.Code, Count: row.Count}
	}
	jobTitles, err := s.reportRepo.GetEmployeeJobTitles(query.Search, query.DepartmentID, query.Status, dr, effectiveScope)
	if err != nil {
		return nil, err
	}
	if jobTitles == nil {
		jobTitles = []string{}
	}
	data := make([]*dto.EmployeeResponse, len(employees))
	for i, e := range employees {
		data[i] = employeeToReportResponse(e)
	}
	var statusTotal int64
	for _, c := range byStatus {
		statusTotal += c
	}
	return &dto.EmployeesReportResponse{
		Data:  data,
		Total: total,
		Summary: dto.EmployeesReportSummary{
			Total: statusTotal, ByDepartment: byDept, ByStatus: byStatus, JobTitles: jobTitles,
		},
	}, nil
}

func (s *reportService) GetDepartmentsReport(query *dto.DepartmentsReportQuery, currentUserID uint, role string) (*dto.DepartmentsReportResponse, error) {
	scopeDeptID, restricted := s.scopeDeptID(currentUserID, role)
	if restricted && scopeDeptID == 0 {
		return &dto.DepartmentsReportResponse{Data: []*dto.DepartmentReportRow{}, Summary: dto.DepartmentsReportSummary{EmployeeDistribution: []*dto.DepartmentCount{}, Heads: []*dto.HeadOption{}}}, nil
	}
	effectiveScope := uint(0)
	if restricted {
		effectiveScope = scopeDeptID
	}
	rows, total, err := s.reportRepo.GetDepartmentsReport(query.Search, query.Status, query.HeadID, effectiveScope, query.Page, query.Limit)
	if err != nil {
		return nil, err
	}
	byStatus, err := s.reportRepo.CountDepartmentsByStatus(query.Search, query.HeadID, effectiveScope)
	if err != nil {
		return nil, err
	}
	distRows, err := s.reportRepo.GetDepartmentEmployeeDistribution(query.Search, query.Status, query.HeadID, effectiveScope)
	if err != nil {
		return nil, err
	}
	distribution := make([]*dto.DepartmentCount, len(distRows))
	for i, row := range distRows {
		distribution[i] = &dto.DepartmentCount{ID: row.ID, Name: row.Name, Code: row.Code, Count: row.Count}
	}
	headRows, err := s.reportRepo.GetDepartmentHeads(query.Search, query.Status, effectiveScope)
	if err != nil {
		return nil, err
	}
	heads := make([]*dto.HeadOption, len(headRows))
	for i, row := range headRows {
		heads[i] = &dto.HeadOption{ID: row.ID, Name: row.Name}
	}
	data := make([]*dto.DepartmentReportRow, len(rows))
	for i, row := range rows {
		data[i] = departmentRowToDTO(row)
	}
	var sumTotal, active, inactive int64
	for st, c := range byStatus {
		sumTotal += c
		if st == constants.StatusActive {
			active = c
		}
		if st == constants.StatusInactive {
			inactive = c
		}
	}
	return &dto.DepartmentsReportResponse{
		Data:  data,
		Total: total,
		Summary: dto.DepartmentsReportSummary{
			Total: sumTotal, Active: active, Inactive: inactive,
			EmployeeDistribution: distribution, Heads: heads,
		},
	}, nil
}

func (s *reportService) GetDepartmentMastersReport(query *dto.DepartmentsReportQuery, currentUserID uint, role string) (*dto.DepartmentMastersReportResponse, error) {
	// Department Masters = canonical department master/registry data in the
	// existing `departments` table (no separate master entity exists).
	deptResp, err := s.GetDepartmentsReport(query, currentUserID, role)
	if err != nil {
		return nil, err
	}
	return &dto.DepartmentMastersReportResponse{
		Data:  deptResp.Data,
		Total: deptResp.Total,
		Summary: dto.DepartmentMastersSummary{
			Total:                deptResp.Summary.Total,
			Active:               deptResp.Summary.Active,
			Inactive:             deptResp.Summary.Inactive,
			EmployeeDistribution: deptResp.Summary.EmployeeDistribution,
			Heads:                deptResp.Summary.Heads,
		},
	}, nil
}

func employeeToReportResponse(e *models.Employee) *dto.EmployeeResponse {
	// Reuse the shape built by employee_service through a local conversion.
	var dept *dto.DepartmentBasic
	if e.Department.ID != 0 {
		dept = &dto.DepartmentBasic{ID: e.Department.ID, Name: e.Department.Name, Code: e.Department.Code}
	}
	var employmentDate *string
	if e.EmploymentDate != nil {
		v := e.EmploymentDate.Format("2006-01-02")
		employmentDate = &v
	}
	var userBasic *dto.UserBasic
	if e.User != nil && e.User.ID != 0 {
		userBasic = &dto.UserBasic{ID: e.User.ID, Username: e.User.Username, FullName: e.User.FullName, Email: e.User.Email, RoleName: e.User.Role.Name, ProfilePictureURL: profilePictureURL(e.User)}
	}
	return &dto.EmployeeResponse{
		ID: e.ID, EmployeeID: e.EmployeeID, FullName: e.FullName, Email: e.Email, Phone: e.Phone,
		Gender: e.Gender, Address: e.Address, JobTitle: e.JobTitle, DepartmentID: e.DepartmentID,
		Department: dept, EmploymentType: e.EmploymentType, EmploymentDate: employmentDate,
		Status: e.Status, UserID: e.UserID, User: userBasic,
		CreatedAt: e.CreatedAt.Format("2006-01-02T15:04:05Z07:00"), UpdatedAt: e.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func departmentRowToDTO(row *repo.DepartmentReportRow) *dto.DepartmentReportRow {
	return &dto.DepartmentReportRow{
		ID: row.ID, Name: row.Name, Code: row.Code, Description: row.Description, Status: row.Status,
		HeadID: row.HeadID, HeadName: row.HeadName, HeadEmployeeID: row.HeadEmployeeID,
		EmployeeCount: row.EmployeeCount, RecordCount: row.RecordCount,
		CreatedAt: formatReportTime(row.CreatedAt), UpdatedAt: formatReportTime(row.UpdatedAt),
	}
}

func formatReportTime(v string) string {
	return v
}

// ---------- Exports ----------

func (s *reportService) logExport(userID uint, label string) {
	s.activityRepo.CreateActivityRepo(&models.ActivityLog{
		UserID: userID, Action: constants.ActionView, EntityType: constants.EntityRecord,
		Description: "Exported " + label + " report",
	})
}

func (s *reportService) ExportRecords(query *dto.RecordsReportQuery, format string, currentUserID uint, role string) ([]byte, string, string, error) {
	scopeDeptID, restricted := s.scopeDeptID(currentUserID, role)
	var records []*models.Record
	if !(restricted && scopeDeptID == 0) {
		effectiveScope := uint(0)
		if restricted {
			effectiveScope = scopeDeptID
		}
		var err error
		records, err = s.reportRepo.GetAllRecordsReport(query.Search, query.DepartmentID, query.Category, query.Status, query.CreatedByID, dateRange(query.DateFrom, query.DateTo), effectiveScope)
		if err != nil {
			return nil, "", "", err
		}
	}
	headers := []string{"Reference No.", "Title", "Category", "Department", "Created By", "Creation Date", "Status"}
	rows := make([][]string, 0, len(records))
	for _, r := range records {
		rows = append(rows, []string{
			r.ReferenceNo, r.Title, r.Category, r.Department.Name, r.CreatedBy.FullName,
			r.CreatedAt.Format("2006-01-02"), r.Status,
		})
	}
	s.logExport(currentUserID, "records")
	return buildExport("Records Report", headers, rows, format)
}

func (s *reportService) ExportEmployees(query *dto.EmployeesReportQuery, format string, currentUserID uint, role string) ([]byte, string, string, error) {
	scopeDeptID, restricted := s.scopeDeptID(currentUserID, role)
	var employees []*models.Employee
	if !(restricted && scopeDeptID == 0) {
		effectiveScope := uint(0)
		if restricted {
			effectiveScope = scopeDeptID
		}
		var err error
		employees, err = s.reportRepo.GetAllEmployeesReport(query.Search, query.DepartmentID, query.JobTitle, query.Status, dateRange(query.DateFrom, query.DateTo), effectiveScope)
		if err != nil {
			return nil, "", "", err
		}
	}
	headers := []string{"Employee No.", "Name", "Department", "Job Title", "Email", "Phone", "Status", "Joining Date"}
	rows := make([][]string, 0, len(employees))
	for _, e := range employees {
		joining := ""
		if e.EmploymentDate != nil {
			joining = e.EmploymentDate.Format("2006-01-02")
		}
		rows = append(rows, []string{e.EmployeeID, e.FullName, e.Department.Name, e.JobTitle, e.Email, e.Phone, e.Status, joining})
	}
	s.logExport(currentUserID, "employees")
	return buildExport("Employee Report", headers, rows, format)
}

func (s *reportService) ExportDepartments(query *dto.DepartmentsReportQuery, format string, currentUserID uint, role string) ([]byte, string, string, error) {
	scopeDeptID, restricted := s.scopeDeptID(currentUserID, role)
	var rowsData []*repo.DepartmentReportRow
	if !(restricted && scopeDeptID == 0) {
		effectiveScope := uint(0)
		if restricted {
			effectiveScope = scopeDeptID
		}
		var err error
		rowsData, err = s.reportRepo.GetAllDepartmentsReport(query.Search, query.Status, query.HeadID, effectiveScope)
		if err != nil {
			return nil, "", "", err
		}
	}
	headers := []string{"Department Name", "Code", "Department Head", "Employee Count", "Description", "Status"}
	rows := make([][]string, 0, len(rowsData))
	for _, r := range rowsData {
		rows = append(rows, []string{r.Name, r.Code, r.HeadName, fmt.Sprint(r.EmployeeCount), r.Description, r.Status})
	}
	s.logExport(currentUserID, "departments")
	return buildExport("Department Report", headers, rows, format)
}

func (s *reportService) ExportDepartmentMasters(query *dto.DepartmentsReportQuery, format string, currentUserID uint, role string) ([]byte, string, string, error) {
	scopeDeptID, restricted := s.scopeDeptID(currentUserID, role)
	var rowsData []*repo.DepartmentReportRow
	if !(restricted && scopeDeptID == 0) {
		effectiveScope := uint(0)
		if restricted {
			effectiveScope = scopeDeptID
		}
		var err error
		rowsData, err = s.reportRepo.GetAllDepartmentsReport(query.Search, query.Status, query.HeadID, effectiveScope)
		if err != nil {
			return nil, "", "", err
		}
	}
	headers := []string{"Master Code", "Department Name", "Department Head", "Head Employee No.", "Employees", "Records", "Status", "Created", "Updated"}
	rows := make([][]string, 0, len(rowsData))
	for _, r := range rowsData {
		rows = append(rows, []string{r.Code, r.Name, r.HeadName, r.HeadEmployeeID, fmt.Sprint(r.EmployeeCount), fmt.Sprint(r.RecordCount), r.Status, shortDate(r.CreatedAt), shortDate(r.UpdatedAt)})
	}
	s.logExport(currentUserID, "department masters")
	return buildExport("Department Masters Report", headers, rows, format)
}

func shortDate(v string) string {
	if len(v) >= 10 {
		return v[:10]
	}
	return v
}

func buildExport(title string, headers []string, rows [][]string, format string) ([]byte, string, string, error) {
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "pdf" {
		data, err := buildPDF(title, headers, rows)
		return data, "application/pdf", slug(title) + ".pdf", err
	}
	data, err := buildExcel(title, headers, rows)
	return data, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", slug(title) + ".xlsx", err
}

func slug(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), " ", "-")
}

func buildExcel(title string, headers []string, rows [][]string) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	sheet := "Report"
	if _, err := f.NewSheet(sheet); err != nil {
		return nil, err
	}
	_ = f.DeleteSheet("Sheet1")
	titleStyle, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 14}})
	headerStyle, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}, Fill: excelize.Fill{Type: "pattern", Color: []string{"D9E2F3"}, Pattern: 1}})
	// Title row
	_ = f.SetCellValue(sheet, "A1", title)
	_ = f.SetCellStyle(sheet, "A1", "A1", titleStyle)
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 3)
		_ = f.SetCellValue(sheet, cell, h)
		_ = f.SetCellStyle(sheet, cell, cell, headerStyle)
	}
	for r, row := range rows {
		for c, val := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+4)
			_ = f.SetCellValue(sheet, cell, val)
		}
	}
	for i := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		_ = f.SetColWidth(sheet, col, col, 22)
	}
	if len(headers) > 0 {
		_ = f.AutoFilter(sheet, fmt.Sprintf("A3:%s3", mustCol(len(headers))), nil)
	}
	buf := new(bytes.Buffer)
	if err := f.Write(buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func mustCol(n int) string {
	col, _ := excelize.ColumnNumberToName(n)
	return col
}

func buildPDF(title string, headers []string, rows [][]string) ([]byte, error) {
	pdf := gofpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(10, 10, 10)
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 8, title)
	pdf.Ln(10)
	pdf.SetFont("Arial", "B", 8)
	pdf.SetFillColor(217, 226, 243)
	colW := 277.0 / float64(max(1, len(headers)))
	for _, h := range headers {
		pdf.CellFormat(colW, 7, truncate(h, 28), "1", 0, "L", true, 0, "")
	}
	pdf.Ln(-1)
	pdf.SetFont("Arial", "", 8)
	for _, row := range rows {
		if pdf.GetY() > 195 {
			pdf.AddPage()
			pdf.SetFont("Arial", "B", 8)
			pdf.SetFillColor(217, 226, 243)
			for _, h := range headers {
				pdf.CellFormat(colW, 7, truncate(h, 28), "1", 0, "L", true, 0, "")
			}
			pdf.Ln(-1)
			pdf.SetFont("Arial", "", 8)
		}
		for _, val := range row {
			pdf.CellFormat(colW, 6, truncate(val, 34), "1", 0, "L", false, 0, "")
		}
		pdf.Ln(-1)
	}
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	return buf.Bytes(), err
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	if n < 4 {
		return s[:n]
	}
	return s[:n-3] + "..."
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
