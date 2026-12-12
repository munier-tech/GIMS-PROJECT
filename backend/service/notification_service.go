package service

import (
	"errors"
	"time"

	"gims/constants"
	"gims/dto"
	"gims/models"
	"gims/repo"
)

type NotificationService interface {
	List(userID uint, query *dto.NotificationListQuery) ([]*dto.NotificationResponse, int64, error)
	UnreadCount(userID uint) (int64, error)
	MarkRead(userID, id uint, ipAddress, userAgent string) error
	MarkAllRead(userID uint, ipAddress, userAgent string) error
	Delete(userID, id uint, ipAddress, userAgent string) error
}

type notificationService struct {
	notifRepo    repo.NotificationRepo
	activityRepo repo.ActivityRepo
}

func NewNotificationService(notifRepo repo.NotificationRepo, activityRepo repo.ActivityRepo) NotificationService {
	return &notificationService{notifRepo: notifRepo, activityRepo: activityRepo}
}

func (s *notificationService) List(userID uint, query *dto.NotificationListQuery) ([]*dto.NotificationResponse, int64, error) {
	page := query.Page
	if page < 1 {
		page = 1
	}
	limit := query.Limit
	if limit < 1 || limit > 100 {
		limit = 10
	}
	unreadOnly := query.UnreadOnly != nil && *query.UnreadOnly
	items, total, err := s.notifRepo.GetByUser(userID, page, limit, unreadOnly)
	if err != nil {
		return nil, 0, err
	}
	responses := make([]*dto.NotificationResponse, len(items))
	for i, n := range items {
		responses[i] = toNotificationResponse(n)
	}
	return responses, total, nil
}

func (s *notificationService) UnreadCount(userID uint) (int64, error) {
	return s.notifRepo.CountUnread(userID)
}

func (s *notificationService) MarkRead(userID, id uint, ipAddress, userAgent string) error {
	if _, err := s.notifRepo.GetNotificationByID(id); err != nil {
		return errors.New("notification not found")
	}
	if err := s.notifRepo.MarkRead(id, userID); err != nil {
		return err
	}
	s.logActivity(userID, constants.ActionUpdate, constants.EntityNotification, id, "Marked notification as read", ipAddress, userAgent)
	return nil
}

func (s *notificationService) MarkAllRead(userID uint, ipAddress, userAgent string) error {
	if err := s.notifRepo.MarkAllRead(userID); err != nil {
		return err
	}
	s.logActivity(userID, constants.ActionUpdate, constants.EntityNotification, 0, "Marked all notifications as read", ipAddress, userAgent)
	return nil
}

func (s *notificationService) Delete(userID, id uint, ipAddress, userAgent string) error {
	n, err := s.notifRepo.GetNotificationByID(id)
	if err != nil {
		return errors.New("notification not found")
	}
	if n.UserID != userID {
		return errors.New("notification not found")
	}
	if err := s.notifRepo.DeleteNotification(id, userID); err != nil {
		return err
	}
	s.logActivity(userID, constants.ActionDelete, constants.EntityNotification, id, "Deleted notification: "+n.Title, ipAddress, userAgent)
	return nil
}

func (s *notificationService) logActivity(userID uint, action, entityType string, entityID uint, description, ipAddress, userAgent string) {
	s.activityRepo.CreateActivityRepo(&models.ActivityLog{
		UserID: userID, Action: action, EntityType: entityType, EntityID: entityID,
		Description: description, IPAddress: ipAddress, UserAgent: userAgent,
	})
}

func toNotificationResponse(n *models.Notification) *dto.NotificationResponse {
	return &dto.NotificationResponse{
		ID: n.ID, UserID: n.UserID, Title: n.Title, Message: n.Message, Type: n.Type,
		EntityType: n.EntityType, EntityID: n.EntityID, IsRead: n.IsRead,
		CreatedAt: n.CreatedAt.Format(time.RFC3339), UpdatedAt: n.UpdatedAt.Format(time.RFC3339),
	}
}

// createNotification is a shared helper used by other services in this package.
func createNotification(notifRepo repo.NotificationRepo, userID uint, title, message, typ, entityType string, entityID uint) {
	if userID == 0 {
		return
	}
	notifRepo.CreateNotificationRepo(&models.Notification{
		UserID: userID, Title: title, Message: message, Type: typ,
		EntityType: entityType, EntityID: entityID,
	})
}

func notifyRoles(notifRepo repo.NotificationRepo, roleNames []string, excludeUserID uint, title, message, typ, entityType string, entityID uint) {
	users, err := notifRepo.GetUsersByRoleNames(roleNames)
	if err != nil {
		return
	}
	for _, u := range users {
		if u.ID == excludeUserID {
			continue
		}
		createNotification(notifRepo, u.ID, title, message, typ, entityType, entityID)
	}
}
