package repo

import (
	"gims/models"
	"gorm.io/gorm"
)

type EmployeeRepo struct {
	DB *gorm.DB
}

func RegisterEmployeeRepo(db *gorm.DB) EmployeeRepo {
	return EmployeeRepo{
		DB: db,
	}
}

type EmployeeListQuery struct {
	Page           int
	Limit          int
	Search         string
	DepartmentID   uint
	Status         string
	EmploymentType string
	SortBy         string
	SortDesc       bool
}

func (r *EmployeeRepo) CreateEmployeeRepo(emp *models.Employee) error {
	return r.DB.Create(emp).Error
}

func (r *EmployeeRepo) GetEmployeeByID(id uint) (*models.Employee, error) {
	var emp models.Employee
	err := r.DB.Preload("Department").Preload("User.Role").First(&emp, id).Error
	return &emp, err
}

func (r *EmployeeRepo) GetEmployeeByEmployeeID(employeeID string) (*models.Employee, error) {
	var emp models.Employee
	err := r.DB.Preload("Department").Preload("User.Role").Where("employee_id = ?", employeeID).First(&emp).Error
	return &emp, err
}

func (r *EmployeeRepo) GetEmployeeEmail(email string) (*models.Employee, error) {
	var emp models.Employee
	err := r.DB.Preload("Department").Preload("User.Role").Where("email = ?", email).First(&emp).Error
	return &emp, err
}

func (r *EmployeeRepo) GetEmployeeByUserID(userID uint) (*models.Employee, error) {
	var emp models.Employee
	err := r.DB.Preload("Department").Where("user_id = ?", userID).First(&emp).Error
	if err != nil {
		return nil, err
	}
	return &emp, nil
}

func (r *EmployeeRepo) GetAllEmployeesRepo(query *EmployeeListQuery) ([]*models.Employee, int64, error) {
	var emps []*models.Employee
	var total int64

	db := r.DB.Model(&models.Employee{}).Preload("Department").Preload("User.Role")

	if query.Search != "" {
		searchTerm := "%" + query.Search + "%"
		db = db.Where("employee_id ILIKE ? OR full_name ILIKE ? OR email ILIKE ? OR job_title ILIKE ?", searchTerm, searchTerm, searchTerm, searchTerm)
	}

	if query.DepartmentID > 0 {
		db = db.Where("department_id = ?", query.DepartmentID)
	}

	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}

	if query.EmploymentType != "" {
		db = db.Where("employment_type = ?", query.EmploymentType)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortBy := query.SortBy
	if sortBy == "" {
		sortBy = "created_at"
	}
	order := "ASC"
	if query.SortDesc {
		order = "DESC"
	}
	db = db.Order(sortBy + " " + order)

	offset := (query.Page - 1) * query.Limit
	db = db.Offset(offset).Limit(query.Limit)

	err := db.Find(&emps).Error
	return emps, total, err
}

func (r *EmployeeRepo) GetEmployeesByDepartmentID(deptID uint) ([]*models.Employee, error) {
	var emps []*models.Employee
	err := r.DB.Where("department_id = ? AND status = ?", deptID, "active").Find(&emps).Error
	return emps, err
}

func (r *EmployeeRepo) UpdateEmployeeRepo(emp *models.Employee) error {
	return r.DB.Save(emp).Error
}

func (r *EmployeeRepo) UpdateEmployeeStatusRepo(id uint, status string) error {
	return r.DB.Model(&models.Employee{}).Where("id = ?", id).Update("status", status).Error
}

func (r *EmployeeRepo) DeleteEmployeeRepo(id uint) error {
	return r.DB.Delete(&models.Employee{}, id).Error
}

func (r *EmployeeRepo) EmployeeExistsByEmployeeID(employeeID string, excludeID uint) (bool, error) {
	var count int64
	db := r.DB.Model(&models.Employee{}).Where("employee_id = ?", employeeID)
	if excludeID > 0 {
		db = db.Where("id != ?", excludeID)
	}
	err := db.Count(&count).Error
	return count > 0, err
}

func (r *EmployeeRepo) EmployeeExistsByEmail(email string, excludeID uint) (bool, error) {
	var count int64
	db := r.DB.Model(&models.Employee{}).Where("email = ?", email)
	if excludeID > 0 {
		db = db.Where("id != ?", excludeID)
	}
	err := db.Count(&count).Error
	return count > 0, err
}

func (r *EmployeeRepo) GetEmployeeCountByDepartment() (map[uint]int64, error) {
	type Result struct {
		DepartmentID uint
		Count        int64
	}
	var results []Result
	err := r.DB.Model(&models.Employee{}).
		Select("department_id, count(*) as count").
		Group("department_id").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}
	counts := make(map[uint]int64)
	for _, result := range results {
		counts[result.DepartmentID] = result.Count
	}
	return counts, nil
}

func (r *EmployeeRepo) GetEmployeeCountByStatus() (map[string]int64, error) {
	type Result struct {
		Status string
		Count  int64
	}
	var results []Result
	err := r.DB.Model(&models.Employee{}).
		Select("status, count(*) as count").
		Group("status").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int64)
	for _, result := range results {
		counts[result.Status] = result.Count
	}
	return counts, nil
}
