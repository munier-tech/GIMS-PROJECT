package repo

import (
	"gims/models"
	"gorm.io/gorm"
)

type UserRepo struct {
	DB *gorm.DB
}

func RegisterUserRepo(db *gorm.DB) UserRepo {
	return UserRepo{
		DB: db,
	}
}

type UserListQuery struct {
	Page     int
	Limit    int
	Search   string
	RoleID   uint
	IsActive *bool
	SortBy   string
	SortDesc bool
}

func (r *UserRepo) CreateUserRepo(user *models.User) error {
	return r.DB.Create(user).Error
}

func (r *UserRepo) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	err := r.DB.Preload("Role").First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.DB.Preload("Role").Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	err := r.DB.Preload("Role").Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) GetAllUsersRepo(query *UserListQuery) ([]*models.User, int64, error) {
	var users []*models.User
	var total int64

	db := r.DB.Model(&models.User{}).Preload("Role")

	if query.Search != "" {
		searchTerm := "%" + query.Search + "%"
		db = db.Where("username ILIKE ? OR email ILIKE ? OR full_name ILIKE ?", searchTerm, searchTerm, searchTerm)
	}

	if query.RoleID > 0 {
		db = db.Where("role_id = ?", query.RoleID)
	}

	if query.IsActive != nil {
		db = db.Where("is_active = ?", *query.IsActive)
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

	err := db.Find(&users).Error
	return users, total, err
}

func (r *UserRepo) UpdateUserRepo(user *models.User) error {
	return r.DB.Save(user).Error
}

func (r *UserRepo) UpdateUserStatusRepo(id uint, isActive bool) error {
	return r.DB.Model(&models.User{}).Where("id = ?", id).Update("is_active", isActive).Error
}

func (r *UserRepo) DeleteUserRepo(id uint) error {
	return r.DB.Delete(&models.User{}, id).Error
}

func (r *UserRepo) UserExistsByEmail(email string, excludeID uint) (bool, error) {
	var count int64
	db := r.DB.Model(&models.User{}).Where("email = ?", email)
	if excludeID > 0 {
		db = db.Where("id != ?", excludeID)
	}
	err := db.Count(&count).Error
	return count > 0, err
}

func (r *UserRepo) UserExistsByUsername(username string, excludeID uint) (bool, error) {
	var count int64
	db := r.DB.Model(&models.User{}).Where("username = ?", username)
	if excludeID > 0 {
		db = db.Where("id != ?", excludeID)
	}
	err := db.Count(&count).Error
	return count > 0, err
}

func (r *UserRepo) GetUsersByRoleID(roleID uint) ([]*models.User, error) {
	var users []*models.User
	err := r.DB.Where("role_id = ?", roleID).Find(&users).Error
	return users, err
}
