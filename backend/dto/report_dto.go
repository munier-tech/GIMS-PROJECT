package dto

type RecordsReportQuery struct {
	Page         int    `form:"page,default=1"`
	Limit        int    `form:"limit,default=10"`
	Search       string `form:"search"`
	DepartmentID uint   `form:"department_id"`
	Category     string `form:"category"`
	Status       string `form:"status"`
	CreatedByID  uint   `form:"created_by_id"`
	DateFrom     string `form:"date_from"`
	DateTo       string `form:"date_to"`
}

type EmployeesReportQuery struct {
	Page         int    `form:"page,default=1"`
	Limit        int    `form:"limit,default=10"`
	Search       string `form:"search"`
	DepartmentID uint   `form:"department_id"`
	JobTitle     string `form:"job_title"`
	Status       string `form:"status"`
	DateFrom     string `form:"date_from"`
	DateTo       string `form:"date_to"`
}

type DepartmentsReportQuery struct {
	Page   int    `form:"page,default=1"`
	Limit  int    `form:"limit,default=10"`
	Search string `form:"search"`
	Status string `form:"status"`
	HeadID uint   `form:"head_id"`
}

type ReportExportQuery struct {
	Format string `form:"format,default=xlsx"`
}

type NamedCount struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type DepartmentCount struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Code  string `json:"code"`
	Count int64  `json:"count"`
}

type CreatorOption struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type HeadOption struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type RecordsReportResponse struct {
	Data    []*RecordResponse    `json:"data"`
	Total   int64                `json:"total"`
	Summary RecordsReportSummary `json:"summary"`
}

type RecordsReportSummary struct {
	Total      int64            `json:"total"`
	ByStatus   map[string]int64 `json:"by_status"`
	ByCategory map[string]int64 `json:"by_category"`
	Creators   []*CreatorOption `json:"creators"`
}

type EmployeesReportResponse struct {
	Data    []*EmployeeResponse    `json:"data"`
	Total   int64                  `json:"total"`
	Summary EmployeesReportSummary `json:"summary"`
}

type EmployeesReportSummary struct {
	Total        int64              `json:"total"`
	ByDepartment []*DepartmentCount `json:"by_department"`
	ByStatus     map[string]int64   `json:"by_status"`
	JobTitles    []string           `json:"job_titles"`
}

type DepartmentReportRow struct {
	ID             uint   `json:"id"`
	Name           string `json:"name"`
	Code           string `json:"code"`
	Description    string `json:"description"`
	Status         string `json:"status"`
	HeadID         *uint  `json:"head_id,omitempty"`
	HeadName       string `json:"head_name"`
	HeadEmployeeID string `json:"head_employee_id"`
	EmployeeCount  int64  `json:"employee_count"`
	RecordCount    int64  `json:"record_count"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type DepartmentsReportResponse struct {
	Data    []*DepartmentReportRow   `json:"data"`
	Total   int64                    `json:"total"`
	Summary DepartmentsReportSummary `json:"summary"`
}

type DepartmentsReportSummary struct {
	Total                int64              `json:"total"`
	Active               int64              `json:"active"`
	Inactive             int64              `json:"inactive"`
	EmployeeDistribution []*DepartmentCount `json:"employee_distribution"`
	Heads                []*HeadOption      `json:"heads"`
}

type DepartmentMastersReportResponse struct {
	Data    []*DepartmentReportRow   `json:"data"`
	Total   int64                    `json:"total"`
	Summary DepartmentMastersSummary `json:"summary"`
}

type DepartmentMastersSummary struct {
	Total                int64              `json:"total"`
	Active               int64              `json:"active"`
	Inactive             int64              `json:"inactive"`
	EmployeeDistribution []*DepartmentCount `json:"employee_distribution"`
	Heads                []*HeadOption      `json:"heads"`
}
