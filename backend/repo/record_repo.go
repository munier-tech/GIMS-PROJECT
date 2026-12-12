package repo

import (
	"gims/models"
	"gorm.io/gorm"
)

type RecordRepo struct {
	DB *gorm.DB
}

func RegisterRecordRepo(db *gorm.DB) RecordRepo {
	return RecordRepo{
		DB: db,
	}
}

type RecordListQuery struct {
	Page         int
	Limit        int
	Search       string
	Category     string
	DepartmentID uint
	Status       string
	SortBy       string
	SortDesc     bool
}

func (r *RecordRepo) CreateRecordRepo(record *models.Record) error {
	return r.DB.Create(record).Error
}

func (r *RecordRepo) GetRecordByID(id uint) (*models.Record, error) {
	var record models.Record
	err := r.DB.Preload("Department").Preload("CreatedBy.Role").First(&record, id).Error
	return &record, err
}

func (r *RecordRepo) GetRecordByReferenceNo(refNo string) (*models.Record, error) {
	var record models.Record
	err := r.DB.Preload("Department").Preload("CreatedBy.Role").Where("reference_no = ?", refNo).First(&record).Error
	return &record, err
}

func (r *RecordRepo) GetAllRecordsRepo(query *RecordListQuery) ([]*models.Record, int64, error) {
	var records []*models.Record
	var total int64

	db := r.DB.Model(&models.Record{}).Preload("Department").Preload("CreatedBy.Role")

	if query.Search != "" {
		searchTerm := "%" + query.Search + "%"
		db = db.Where("title ILIKE ? OR reference_no ILIKE ? OR description ILIKE ?", searchTerm, searchTerm, searchTerm)
	}

	if query.Category != "" {
		db = db.Where("category = ?", query.Category)
	}

	if query.DepartmentID > 0 {
		db = db.Where("department_id = ?", query.DepartmentID)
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

	err := db.Find(&records).Error
	return records, total, err
}

func (r *RecordRepo) UpdateRecordRepo(record *models.Record) error {
	return r.DB.Save(record).Error
}

func (r *RecordRepo) DeleteRecordRepo(id uint) error {
	return r.DB.Delete(&models.Record{}, id).Error
}

func (r *RecordRepo) RecordExistsByReferenceNo(refNo string, excludeID uint) (bool, error) {
	var count int64
	db := r.DB.Model(&models.Record{}).Where("reference_no = ?", refNo)
	if excludeID > 0 {
		db = db.Where("id != ?", excludeID)
	}
	err := db.Count(&count).Error
	return count > 0, err
}

func (r *RecordRepo) GetRecordsByStatuses(statuses []string, departmentID uint, createdByID uint, search string, page, limit int) ([]*models.Record, int64, error) {
	var records []*models.Record
	var total int64
	db := r.DB.Model(&models.Record{}).Preload("Department").Preload("CreatedBy.Role")
	if len(statuses) > 0 {
		db = db.Where("status IN ?", statuses)
	}
	if departmentID > 0 {
		db = db.Where("department_id = ?", departmentID)
	}
	if createdByID > 0 {
		db = db.Where("created_by_id = ?", createdByID)
	}
	if search != "" {
		term := "%" + search + "%"
		db = db.Where("title ILIKE ? OR reference_no ILIKE ? OR description ILIKE ?", term, term, term)
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	err := db.Order("created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&records).Error
	return records, total, err
}

func (r *RecordRepo) CountRecordsByStatuses(statuses []string, departmentID uint) (int64, error) {
	var count int64
	db := r.DB.Model(&models.Record{})
	if len(statuses) > 0 {
		db = db.Where("status IN ?", statuses)
	}
	if departmentID > 0 {
		db = db.Where("department_id = ?", departmentID)
	}
	err := db.Count(&count).Error
	return count, err
}

func (r *RecordRepo) CountRecordsByStatusGrouped(departmentID uint) (map[string]int64, error) {
	type Result struct {
		Status string
		Count  int64
	}
	var results []Result
	db := r.DB.Model(&models.Record{}).Select("status, count(*) as count")
	if departmentID > 0 {
		db = db.Where("department_id = ?", departmentID)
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
