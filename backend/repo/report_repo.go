package repo

import (
	"gims/models"
	"gorm.io/gorm"
)

type ReportRepo struct {
	DB *gorm.DB
}

func RegisterReportRepo(db *gorm.DB) ReportRepo {
	return ReportRepo{DB: db}
}

type ReportDateRange struct {
	From *string // YYYY-MM-DD inclusive
	To   *string // YYYY-MM-DD inclusive
}

func (r *ReportRepo) recordsBase(search string, departmentID uint, category, status string, createdByID uint, dr *ReportDateRange, scopeDeptID uint) *gorm.DB {
	db := r.DB.Model(&models.Record{})
	if search != "" {
		term := "%" + search + "%"
		db = db.Where("records.title ILIKE ? OR records.reference_no ILIKE ?", term, term)
	}
	if scopeDeptID > 0 {
		db = db.Where("records.department_id = ?", scopeDeptID)
	} else if departmentID > 0 {
		db = db.Where("records.department_id = ?", departmentID)
	}
	if category != "" {
		db = db.Where("records.category = ?", category)
	}
	if status != "" {
		db = db.Where("records.status = ?", status)
	}
	if createdByID > 0 {
		db = db.Where("records.created_by_id = ?", createdByID)
	}
	if dr != nil && dr.From != nil && *dr.From != "" {
		db = db.Where("records.created_at >= ?::date", *dr.From)
	}
	if dr != nil && dr.To != nil && *dr.To != "" {
		db = db.Where("records.created_at < (?::date + INTERVAL '1 day')", *dr.To)
	}
	return db
}

func (r *ReportRepo) GetRecordsReport(search string, departmentID uint, category, status string, createdByID uint, dr *ReportDateRange, scopeDeptID uint, page, limit int) ([]*models.Record, int64, error) {
	var records []*models.Record
	var total int64
	db := r.recordsBase(search, departmentID, category, status, createdByID, dr, scopeDeptID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	err := db.Preload("Department").Preload("CreatedBy.Role").Order("records.created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&records).Error
	return records, total, err
}

func (r *ReportRepo) GetAllRecordsReport(search string, departmentID uint, category, status string, createdByID uint, dr *ReportDateRange, scopeDeptID uint) ([]*models.Record, error) {
	var records []*models.Record
	db := r.recordsBase(search, departmentID, category, status, createdByID, dr, scopeDeptID)
	err := db.Preload("Department").Preload("CreatedBy.Role").Order("records.created_at DESC").Limit(1000).Find(&records).Error
	return records, err
}

func (r *ReportRepo) CountRecordsByStatus(search string, departmentID uint, category string, createdByID uint, dr *ReportDateRange, scopeDeptID uint) (map[string]int64, error) {
	type Result struct {
		Status string
		Count  int64
	}
	var results []Result
	db := r.recordsBase(search, departmentID, category, "", createdByID, dr, scopeDeptID)
	if err := db.Select("records.status as status, count(*) as count").Group("records.status").Scan(&results).Error; err != nil {
		return nil, err
	}
	counts := make(map[string]int64)
	for _, res := range results {
		counts[res.Status] = res.Count
	}
	return counts, nil
}

func (r *ReportRepo) CountRecordsByCategory(search string, departmentID uint, status string, createdByID uint, dr *ReportDateRange, scopeDeptID uint) (map[string]int64, error) {
	type Result struct {
		Category string
		Count    int64
	}
	var results []Result
	db := r.recordsBase(search, departmentID, "", status, createdByID, dr, scopeDeptID)
	if err := db.Select("records.category as category, count(*) as count").Group("records.category").Scan(&results).Error; err != nil {
		return nil, err
	}
	counts := make(map[string]int64)
	for _, res := range results {
		key := res.Category
		if key == "" {
			key = "uncategorized"
		}
		counts[key] = res.Count
	}
	return counts, nil
}

func (r *ReportRepo) GetRecordCreators(search string, departmentID uint, category, status string, dr *ReportDateRange, scopeDeptID uint) ([]struct {
	ID   uint
	Name string
}, error) {
	var rows []struct {
		ID   uint
		Name string
	}
	db := r.recordsBase(search, departmentID, category, status, 0, dr, scopeDeptID)
	err := db.Joins("JOIN users ON users.id = records.created_by_id").
		Select("records.created_by_id as id, users.full_name as name").
		Group("records.created_by_id, users.full_name").
		Order("users.full_name ASC").Scan(&rows).Error
	return rows, err
}

func (r *ReportRepo) employeesBase(search string, departmentID uint, jobTitle, status string, dr *ReportDateRange, scopeDeptID uint) *gorm.DB {
	db := r.DB.Model(&models.Employee{})
	if search != "" {
		term := "%" + search + "%"
		db = db.Where("employees.full_name ILIKE ? OR employees.employee_id ILIKE ? OR employees.email ILIKE ? OR employees.phone ILIKE ?", term, term, term, term)
	}
	if scopeDeptID > 0 {
		db = db.Where("employees.department_id = ?", scopeDeptID)
	} else if departmentID > 0 {
		db = db.Where("employees.department_id = ?", departmentID)
	}
	if jobTitle != "" {
		db = db.Where("employees.job_title = ?", jobTitle)
	}
	if status != "" {
		db = db.Where("employees.status = ?", status)
	}
	if dr != nil && dr.From != nil && *dr.From != "" {
		db = db.Where("employees.employment_date >= ?::date", *dr.From)
	}
	if dr != nil && dr.To != nil && *dr.To != "" {
		db = db.Where("employees.employment_date < (?::date + INTERVAL '1 day')", *dr.To)
	}
	return db
}

func (r *ReportRepo) GetEmployeesReport(search string, departmentID uint, jobTitle, status string, dr *ReportDateRange, scopeDeptID uint, page, limit int) ([]*models.Employee, int64, error) {
	var employees []*models.Employee
	var total int64
	db := r.employeesBase(search, departmentID, jobTitle, status, dr, scopeDeptID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	err := db.Preload("Department").Preload("User.Role").Order("employees.full_name ASC").Offset((page - 1) * limit).Limit(limit).Find(&employees).Error
	return employees, total, err
}

func (r *ReportRepo) GetAllEmployeesReport(search string, departmentID uint, jobTitle, status string, dr *ReportDateRange, scopeDeptID uint) ([]*models.Employee, error) {
	var employees []*models.Employee
	db := r.employeesBase(search, departmentID, jobTitle, status, dr, scopeDeptID)
	err := db.Preload("Department").Preload("User.Role").Order("employees.full_name ASC").Limit(1000).Find(&employees).Error
	return employees, err
}

func (r *ReportRepo) CountEmployeesByStatus(search string, departmentID uint, jobTitle string, dr *ReportDateRange, scopeDeptID uint) (map[string]int64, error) {
	type Result struct {
		Status string
		Count  int64
	}
	var results []Result
	db := r.employeesBase(search, departmentID, jobTitle, "", dr, scopeDeptID)
	if err := db.Select("employees.status as status, count(*) as count").Group("employees.status").Scan(&results).Error; err != nil {
		return nil, err
	}
	counts := make(map[string]int64)
	for _, res := range results {
		counts[res.Status] = res.Count
	}
	return counts, nil
}

func (r *ReportRepo) CountEmployeesByDepartment(search string, jobTitle, status string, dr *ReportDateRange, scopeDeptID uint) ([]struct {
	ID    uint
	Name  string
	Code  string
	Count int64
}, error) {
	var rows []struct {
		ID    uint
		Name  string
		Code  string
		Count int64
	}
	db := r.employeesBase(search, 0, jobTitle, status, dr, scopeDeptID)
	err := db.Joins("JOIN departments ON departments.id = employees.department_id").
		Select("departments.id as id, departments.name as name, departments.code as code, count(*) as count").
		Group("departments.id, departments.name, departments.code").
		Order("departments.name ASC").Scan(&rows).Error
	return rows, err
}

func (r *ReportRepo) GetEmployeeJobTitles(search string, departmentID uint, status string, dr *ReportDateRange, scopeDeptID uint) ([]string, error) {
	var titles []string
	db := r.employeesBase(search, departmentID, "", status, dr, scopeDeptID)
	err := db.Select("DISTINCT employees.job_title").Where("employees.job_title <> ''").Order("employees.job_title ASC").Pluck("job_title", &titles).Error
	return titles, err
}

type DepartmentReportRow struct {
	ID             uint
	Name           string
	Code           string
	Description    string
	Status         string
	HeadID         *uint
	HeadName       string
	HeadEmployeeID string
	EmployeeCount  int64
	RecordCount    int64
	CreatedAt      string
	UpdatedAt      string
}

func (r *ReportRepo) departmentsBase(search, status string, headID uint, scopeDeptID uint) *gorm.DB {
	db := r.DB.Model(&models.Department{})
	if search != "" {
		term := "%" + search + "%"
		db = db.Where("departments.name ILIKE ? OR departments.code ILIKE ?", term, term)
	}
	if scopeDeptID > 0 {
		db = db.Where("departments.id = ?", scopeDeptID)
	}
	if status != "" {
		db = db.Where("departments.status = ?", status)
	}
	if headID > 0 {
		db = db.Where("departments.head_id = ?", headID)
	}
	return db
}

const departmentReportSelect = `departments.id as id, departments.name as name, departments.code as code, departments.description as description, departments.status as status, departments.head_id as head_id,
	COALESCE(head_emp.full_name, '') as head_name, COALESCE(head_emp.employee_id, '') as head_employee_id,
	(SELECT COUNT(*) FROM employees WHERE employees.department_id = departments.id AND employees.deleted_at IS NULL) as employee_count,
	(SELECT COUNT(*) FROM records WHERE records.department_id = departments.id AND records.deleted_at IS NULL) as record_count,
	departments.created_at as created_at, departments.updated_at as updated_at`

func (r *ReportRepo) GetDepartmentsReport(search, status string, headID uint, scopeDeptID uint, page, limit int) ([]*DepartmentReportRow, int64, error) {
	var rows []*DepartmentReportRow
	var total int64
	db := r.departmentsBase(search, status, headID, scopeDeptID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	err := db.Joins("LEFT JOIN employees head_emp ON head_emp.id = departments.head_id").
		Select(departmentReportSelect).
		Order("departments.name ASC").Offset((page - 1) * limit).Limit(limit).Scan(&rows).Error
	return rows, total, err
}

func (r *ReportRepo) GetAllDepartmentsReport(search, status string, headID uint, scopeDeptID uint) ([]*DepartmentReportRow, error) {
	var rows []*DepartmentReportRow
	db := r.departmentsBase(search, status, headID, scopeDeptID)
	err := db.Joins("LEFT JOIN employees head_emp ON head_emp.id = departments.head_id").
		Select(departmentReportSelect).
		Order("departments.name ASC").Limit(1000).Scan(&rows).Error
	return rows, err
}

func (r *ReportRepo) CountDepartmentsByStatus(search string, headID uint, scopeDeptID uint) (map[string]int64, error) {
	type Result struct {
		Status string
		Count  int64
	}
	var results []Result
	db := r.departmentsBase(search, "", headID, scopeDeptID)
	if err := db.Select("departments.status as status, count(*) as count").Group("departments.status").Scan(&results).Error; err != nil {
		return nil, err
	}
	counts := make(map[string]int64)
	for _, res := range results {
		counts[res.Status] = res.Count
	}
	return counts, nil
}

func (r *ReportRepo) GetDepartmentEmployeeDistribution(search, status string, headID uint, scopeDeptID uint) ([]struct {
	ID    uint
	Name  string
	Code  string
	Count int64
}, error) {
	var rows []struct {
		ID    uint
		Name  string
		Code  string
		Count int64
	}
	db := r.departmentsBase(search, status, headID, scopeDeptID)
	err := db.Joins("LEFT JOIN employees emp ON emp.department_id = departments.id AND emp.deleted_at IS NULL").
		Select("departments.id as id, departments.name as name, departments.code as code, count(emp.id) as count").
		Group("departments.id, departments.name, departments.code").
		Order("departments.name ASC").Scan(&rows).Error
	return rows, err
}

func (r *ReportRepo) GetDepartmentHeads(search, status string, scopeDeptID uint) ([]struct {
	ID   uint
	Name string
}, error) {
	var rows []struct {
		ID   uint
		Name string
	}
	db := r.departmentsBase(search, status, 0, scopeDeptID)
	err := db.Joins("JOIN employees head_emp ON head_emp.id = departments.head_id").
		Select("departments.head_id as id, head_emp.full_name as name").
		Group("departments.head_id, head_emp.full_name").
		Order("head_emp.full_name ASC").Scan(&rows).Error
	return rows, err
}
