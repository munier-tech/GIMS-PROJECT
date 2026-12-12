package repo

import (
	"gims/models"
	"gorm.io/gorm"
)

type NotificationRepo struct {
	DB *gorm.DB
}

func RegisterNotificationRepo(db *gorm.DB) NotificationRepo {
	return NotificationRepo{DB: db}
}

func (r *NotificationRepo) CreateNotificationRepo(n *models.Notification) error {
	return r.DB.Create(n).Error
}

func (r *NotificationRepo) GetNotificationByID(id uint) (*models.Notification, error) {
	var n models.Notification
	err := r.DB.First(&n, id).Error
	return &n, err
}

func (r *NotificationRepo) GetByUser(userID uint, page, limit int, unreadOnly bool) ([]*models.Notification, int64, error) {
	var items []*models.Notification
	var total int64
	db := r.DB.Model(&models.Notification{}).Where("user_id = ?", userID)
	if unreadOnly {
		db = db.Where("is_read = ?", false)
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
	err := db.Order("created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&items).Error
	return items, total, err
}

func (r *NotificationRepo) CountUnread(userID uint) (int64, error) {
	var count int64
	err := r.DB.Model(&models.Notification{}).Where("user_id = ? AND is_read = ?", userID, false).Count(&count).Error
	return count, err
}

func (r *NotificationRepo) MarkRead(id, userID uint) error {
	return r.DB.Model(&models.Notification{}).Where("id = ? AND user_id = ?", id, userID).Update("is_read", true).Error
}

func (r *NotificationRepo) MarkAllRead(userID uint) error {
	return r.DB.Model(&models.Notification{}).Where("user_id = ? AND is_read = ?", userID, false).Update("is_read", true).Error
}

func (r *NotificationRepo) DeleteNotification(id, userID uint) error {
	return r.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Notification{}).Error
}

func (r *NotificationRepo) GetUsersByRoleNames(roleNames []string) ([]*models.User, error) {
	var users []*models.User
	err := r.DB.Joins("JOIN roles ON roles.id = users.role_id").
		Where("roles.name IN ? AND users.deleted_at IS NULL", roleNames).
		Find(&users).Error
	return users, err
}
