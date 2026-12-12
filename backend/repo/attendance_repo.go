package repo

import (
	"time"

	"gims/models"
	"gorm.io/gorm"
)

type AttendanceRepo struct {
	DB *gorm.DB
}

func RegisterAttendanceRepo(db *gorm.DB) AttendanceRepo {
	return AttendanceRepo{DB: db}
}

type AttendanceListQuery struct {
	Page             int
	Limit            int
	Search           string
	EmployeeID       uint
	DepartmentID     uint
	Status           string
	Date             *time.Time
	DateFrom         *time.Time
	DateTo           *time.Time
	OnlyEmployeeID   uint
	OnlyDepartmentID uint
	SortBy           string
	SortDesc         bool
}

func (r *AttendanceRepo) CreateAttendanceRepo(a *models.Attendance) error {
	return r.DB.Create(a).Error
}

func (r *AttendanceRepo) GetAttendanceByID(id uint) (*models.Attendance, error) {
	var a models.Attendance
	err := r.DB.Preload("Employee.Department").First(&a, id).Error
	return &a, err
}

func (r *AttendanceRepo) GetByEmployeeAndDate(employeeID uint, date time.Time) (*models.Attendance, error) {
	var a models.Attendance
	d := truncateDate(date)
	err := r.DB.Preload("Employee.Department").Where("employee_id = ? AND attendance_date = ?", employeeID, d).First(&a).Error
	return &a, err
}

func (r *AttendanceRepo) AttendanceExists(employeeID uint, date time.Time, excludeID uint) (bool, error) {
	var count int64
	db := r.DB.Model(&models.Attendance{}).Where("employee_id = ? AND attendance_date = ?", employeeID, truncateDate(date))
	if excludeID > 0 {
		db = db.Where("id != ?", excludeID)
	}
	err := db.Count(&count).Error
	return count > 0, err
}

func (r *AttendanceRepo) GetAllAttendanceRepo(q *AttendanceListQuery) ([]*models.Attendance, int64, error) {
	var items []*models.Attendance
	var total int64
	db := r.DB.Model(&models.Attendance{}).Preload("Employee.Department")
	if q.Search != "" {
		term := "%" + q.Search + "%"
		db = db.Joins("JOIN employees ON employees.id = attendances.employee_id").
			Where("employees.full_name ILIKE ? OR employees.employee_id ILIKE ?", term, term)
	}
	if q.EmployeeID > 0 {
		db = db.Where("attendances.employee_id = ?", q.EmployeeID)
	}
	if q.OnlyEmployeeID > 0 {
		db = db.Where("attendances.employee_id = ?", q.OnlyEmployeeID)
	}
	if q.DepartmentID > 0 {
		db = db.Where("attendances.employee_id IN (?)", r.DB.Model(&models.Employee{}).Select("id").Where("department_id = ?", q.DepartmentID))
	}
	if q.OnlyDepartmentID > 0 {
		db = db.Where("attendances.employee_id IN (?)", r.DB.Model(&models.Employee{}).Select("id").Where("department_id = ?", q.OnlyDepartmentID))
	}
	if q.Status != "" {
		db = db.Where("attendances.status = ?", q.Status)
	}
	if q.Date != nil {
		db = db.Where("attendances.attendance_date = ?", truncateDate(*q.Date))
	}
	if q.DateFrom != nil {
		db = db.Where("attendances.attendance_date >= ?", truncateDate(*q.DateFrom))
	}
	if q.DateTo != nil {
		db = db.Where("attendances.attendance_date <= ?", truncateDate(*q.DateTo))
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	sortBy := q.SortBy
	switch sortBy {
	case "attendance_date", "created_at", "status":
	default:
		sortBy = "attendance_date"
	}
	order := "ASC"
	if q.SortDesc {
		order = "DESC"
	}
	page := q.Page
	if page < 1 {
		page = 1
	}
	limit := q.Limit
	if limit < 1 || limit > 100 {
		limit = 10
	}
	err := db.Order("attendances." + sortBy + " " + order).Offset((page - 1) * limit).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *AttendanceRepo) UpdateAttendanceRepo(a *models.Attendance) error {
	return r.DB.Save(a).Error
}

func (r *AttendanceRepo) DeleteAttendanceRepo(id uint) error {
	return r.DB.Delete(&models.Attendance{}, id).Error
}

func (r *AttendanceRepo) CountByDate(date time.Time, departmentID uint) (int64, error) {
	var count int64
	db := r.DB.Model(&models.Attendance{}).Where("attendance_date = ?", truncateDate(date))
	if departmentID > 0 {
		db = db.Where("employee_id IN (?)", r.DB.Model(&models.Employee{}).Select("id").Where("department_id = ?", departmentID))
	}
	err := db.Count(&count).Error
	return count, err
}

func (r *AttendanceRepo) CountByStatus(dateFrom, dateTo *time.Time, departmentID uint) (map[string]int64, error) {
	type Result struct {
		Status string
		Count  int64
	}
	var results []Result
	db := r.DB.Model(&models.Attendance{}).Select("status, count(*) as count")
	if dateFrom != nil {
		db = db.Where("attendance_date >= ?", truncateDate(*dateFrom))
	}
	if dateTo != nil {
		db = db.Where("attendance_date <= ?", truncateDate(*dateTo))
	}
	if departmentID > 0 {
		db = db.Where("employee_id IN (?)", r.DB.Model(&models.Employee{}).Select("id").Where("department_id = ?", departmentID))
	}
	if err := db.Group("status").Scan(&results).Error; err != nil {
		return nil, err
	}
	counts := make(map[string]int64)
	for _, res := range results {
		counts[res.Status] = res.Count
	}
	return counts, nil
}

func truncateDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
