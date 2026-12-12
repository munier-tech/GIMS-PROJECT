package repo

import (
	"gims/models"
	"gorm.io/gorm"
)

type DepartmentRepo struct {
	DB *gorm.DB
}

func RegisterDepartmentRepo(db *gorm.DB) DepartmentRepo {
	return DepartmentRepo{
		DB: db,
	}
}

type DepartmentListQuery struct {
	Page     int
	Limit    int
	Search   string
	Status   string
	SortBy   string
	SortDesc bool
}

func (r *DepartmentRepo) CreateDepartmentRepo(dept *models.Department) error {
	return r.DB.Create(dept).Error
}

func (r *DepartmentRepo) GetDepartmentByID(id uint) (*models.Department, error) {
	var dept models.Department
	err := r.DB.Preload("Head").First(&dept, id).Error
	return &dept, err
}

func (r *DepartmentRepo) GetDepartmentByCode(code string) (*models.Department, error) {
	var dept models.Department
	err := r.DB.Where("code = ?", code).First(&dept).Error
	return &dept, err
}

func (r *DepartmentRepo) GetAllDepartmentsRepo(query *DepartmentListQuery) ([]*models.Department, int64, error) {
	var depts []*models.Department
	var total int64

	db := r.DB.Model(&models.Department{}).Preload("Head")

	if query.Search != "" {
		searchTerm := "%" + query.Search + "%"
		db = db.Where("name ILIKE ? OR code ILIKE ? OR description ILIKE ?", searchTerm, searchTerm, searchTerm)
	}

	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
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

	err := db.Find(&depts).Error
	return depts, total, err
}

func (r *DepartmentRepo) GetAllDepartmentsSimpleRepo() ([]*models.Department, error) {
	var depts []*models.Department
	err := r.DB.Where("status = ?", "active").Order("name").Find(&depts).Error
	return depts, err
}

func (r *DepartmentRepo) UpdateDepartmentRepo(dept *models.Department) error {
	return r.DB.Save(dept).Error
}

func (r *DepartmentRepo) DeleteDepartmentRepo(id uint) error {
	return r.DB.Delete(&models.Department{}, id).Error
}

func (r *DepartmentRepo) DepartmentExistsByCode(code string, excludeID uint) (bool, error) {
	var count int64
	db := r.DB.Model(&models.Department{}).Where("code = ?", code)
	if excludeID > 0 {
		db = db.Where("id != ?", excludeID)
	}
	err := db.Count(&count).Error
	return count > 0, err
}

func (r *DepartmentRepo) GetDepartmentEmployeeCountRepo(deptID uint) (int64, error) {
	var count int64
	err := r.DB.Model(&models.Employee{}).Where("department_id = ?", deptID).Count(&count).Error
	return count, err
}
