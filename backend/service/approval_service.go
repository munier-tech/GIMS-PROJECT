package service

import (
	"errors"
	"strings"
	"time"

	"gims/constants"
	"gims/dto"
	"gims/models"
	"gims/repo"
)

type ApprovalService interface {
	List(query *dto.ApprovalListQuery, currentUserID uint, role string) ([]*dto.RecordResponse, int64, error)
	GetDetail(recordID uint, currentUserID uint, role string) (*dto.ApprovalDetailResponse, error)
	Submit(recordID uint, comment string, currentUserID uint, role string, ipAddress, userAgent string) (*dto.ApprovalDetailResponse, error)
	Review(recordID uint, comment string, currentUserID uint, role string, ipAddress, userAgent string) (*dto.ApprovalDetailResponse, error)
	Approve(recordID uint, comment string, currentUserID uint, role string, ipAddress, userAgent string) (*dto.ApprovalDetailResponse, error)
	Reject(recordID uint, comment string, currentUserID uint, role string, ipAddress, userAgent string) (*dto.ApprovalDetailResponse, error)
	GetReport(currentUserID uint, role string) (map[string]interface{}, error)
}

type approvalService struct {
	recordRepo   repo.RecordRepo
	approvalRepo repo.ApprovalRepo
	notifRepo    repo.NotificationRepo
	empRepo      repo.EmployeeRepo
	activityRepo repo.ActivityRepo
}

func NewApprovalService(recordRepo repo.RecordRepo, approvalRepo repo.ApprovalRepo, notifRepo repo.NotificationRepo, empRepo repo.EmployeeRepo, activityRepo repo.ActivityRepo) ApprovalService {
	return &approvalService{recordRepo: recordRepo, approvalRepo: approvalRepo, notifRepo: notifRepo, empRepo: empRepo, activityRepo: activityRepo}
}

func (s *approvalService) ownDeptID(currentUserID uint) uint {
	emp, err := s.empRepo.GetEmployeeByUserID(currentUserID)
	if err == nil && emp != nil {
		return emp.DepartmentID
	}
	return 0
}

func (s *approvalService) isApproverFor(record *models.Record, currentUserID uint, role string) bool {
	switch role {
	case constants.RoleSuperAdmin, constants.RoleAdmin:
		return true
	case constants.RoleDepartmentHead:
		return s.ownDeptID(currentUserID) > 0 && s.ownDeptID(currentUserID) == record.DepartmentID
	default:
		return false
	}
}

func (s *approvalService) canView(record *models.Record, currentUserID uint, role string) bool {
	if s.isApproverFor(record, currentUserID, role) {
		return true
	}
	if record.CreatedByID == currentUserID {
		return true
	}
	return false
}

func (s *approvalService) canSubmit(record *models.Record, currentUserID uint, role string) bool {
	if record.CreatedByID == currentUserID {
		return true
	}
	return s.isApproverFor(record, currentUserID, role)
}

func (s *approvalService) List(query *dto.ApprovalListQuery, currentUserID uint, role string) ([]*dto.RecordResponse, int64, error) {
	page := query.Page
	if page < 1 {
		page = 1
	}
	limit := query.Limit
	if limit < 1 || limit > 100 {
		limit = 10
	}
	var statuses []string
	var deptID, createdByID uint
	switch strings.TrimSpace(query.Queue) {
	case "mine":
		createdByID = currentUserID
		if query.Status != "" {
			statuses = []string{query.Status}
		}
	default:
		if query.Status != "" {
			statuses = []string{query.Status}
		} else {
			statuses = []string{constants.RecordStatusSubmitted, constants.RecordStatusUnderReview}
		}
		if role == constants.RoleDepartmentHead {
			deptID = s.ownDeptID(currentUserID)
			if deptID == 0 {
				return []*dto.RecordResponse{}, 0, nil
			}
		} else if role == constants.RoleOfficer {
			// officers see only their own documents in the queue view
			createdByID = currentUserID
		}
	}
	records, total, err := s.recordRepo.GetRecordsByStatuses(statuses, deptID, createdByID, query.Search, page, limit)
	if err != nil {
		return nil, 0, err
	}
	responses := make([]*dto.RecordResponse, len(records))
	for i, r := range records {
		responses[i] = recordToResponse(r)
	}
	return responses, total, nil
}

func (s *approvalService) GetDetail(recordID uint, currentUserID uint, role string) (*dto.ApprovalDetailResponse, error) {
	record, err := s.recordRepo.GetRecordByID(recordID)
	if err != nil {
		return nil, errors.New("record not found")
	}
	if !s.canView(record, currentUserID, role) {
		return nil, errors.New("record not found")
	}
	return s.buildDetail(record)
}

func (s *approvalService) buildDetail(record *models.Record) (*dto.ApprovalDetailResponse, error) {
	approvals, err := s.approvalRepo.GetByRecord(record.ID)
	if err != nil {
		return nil, err
	}
	items := make([]*dto.ApprovalResponse, len(approvals))
	for i, a := range approvals {
		items[i] = approvalToResponse(a)
	}
	return &dto.ApprovalDetailResponse{Record: recordToResponse(record), Approvals: items}, nil
}

func (s *approvalService) transition(recordID uint, action, comment string, currentUserID uint, role, ipAddress, userAgent string) (*dto.ApprovalDetailResponse, error) {
	record, err := s.recordRepo.GetRecordByID(recordID)
	if err != nil {
		return nil, errors.New("record not found")
	}
	from := record.Status
	var to string
	switch action {
	case constants.ApprovalActionSubmit:
		if !s.canSubmit(record, currentUserID, role) {
			return nil, errors.New("access denied")
		}
		if from != constants.RecordStatusDraft && from != constants.RecordStatusRejected {
			return nil, errors.New("only draft or rejected records can be submitted")
		}
		to = constants.RecordStatusSubmitted
	case constants.ApprovalActionReview:
		if !s.isApproverFor(record, currentUserID, role) {
			return nil, errors.New("access denied")
		}
		if from != constants.RecordStatusSubmitted {
			return nil, errors.New("only submitted records can be moved under review")
		}
		to = constants.RecordStatusUnderReview
	case constants.ApprovalActionApprove:
		if !s.isApproverFor(record, currentUserID, role) {
			return nil, errors.New("access denied")
		}
		if from != constants.RecordStatusUnderReview {
			return nil, errors.New("only records under review can be approved")
		}
		to = constants.RecordStatusApproved
	case constants.ApprovalActionReject:
		if !s.isApproverFor(record, currentUserID, role) {
			return nil, errors.New("access denied")
		}
		if strings.TrimSpace(comment) == "" {
			return nil, errors.New("a comment is required when rejecting a record")
		}
		if from != constants.RecordStatusSubmitted && from != constants.RecordStatusUnderReview {
			return nil, errors.New("only submitted or under-review records can be rejected")
		}
		to = constants.RecordStatusRejected
	default:
		return nil, errors.New("invalid approval action")
	}

	record.Status = to
	if err := s.recordRepo.UpdateRecordRepo(record); err != nil {
		return nil, err
	}
	approval := &models.DocumentApproval{
		RecordID: record.ID, ActorID: currentUserID, Action: action,
		FromStatus: from, ToStatus: to, Comment: strings.TrimSpace(comment),
	}
	if err := s.approvalRepo.CreateApprovalRepo(approval); err != nil {
		return nil, err
	}
	actAction := map[string]string{
		constants.ApprovalActionSubmit:  constants.ActionSubmit,
		constants.ApprovalActionReview:  constants.ActionReview,
		constants.ApprovalActionApprove: constants.ActionApprove,
		constants.ApprovalActionReject:  constants.ActionReject,
	}[action]
	s.activityRepo.CreateActivityRepo(&models.ActivityLog{
		UserID: currentUserID, Action: actAction, EntityType: constants.EntityDocumentApproval,
		EntityID:    approval.ID,
		Description: action + " record \"" + record.Title + "\" (" + from + " -> " + to + ")",
		IPAddress:   ipAddress, UserAgent: userAgent,
	})

	// Notifications
	switch action {
	case constants.ApprovalActionSubmit:
		notifyRoles(s.notifRepo, []string{constants.RoleSuperAdmin, constants.RoleAdmin, constants.RoleDepartmentHead}, currentUserID,
			"Document submitted for approval", "Record \""+record.Title+"\" ("+record.ReferenceNo+") was submitted for approval.",
			"approval", constants.EntityRecord, record.ID)
	case constants.ApprovalActionReview:
		createNotification(s.notifRepo, record.CreatedByID,
			"Document under review", "Record \""+record.Title+"\" is now under review.",
			"approval", constants.EntityRecord, record.ID)
	case constants.ApprovalActionApprove:
		createNotification(s.notifRepo, record.CreatedByID,
			"Document approved", "Record \""+record.Title+"\" was approved.",
			"approval", constants.EntityRecord, record.ID)
	case constants.ApprovalActionReject:
		createNotification(s.notifRepo, record.CreatedByID,
			"Document rejected", "Record \""+record.Title+"\" was rejected: "+strings.TrimSpace(comment),
			"approval", constants.EntityRecord, record.ID)
	}

	// Refresh record associations lost during Save
	fresh, err := s.recordRepo.GetRecordByID(record.ID)
	if err == nil && fresh != nil {
		record = fresh
	}
	return s.buildDetail(record)
}

func (s *approvalService) Submit(recordID uint, comment string, currentUserID uint, role string, ipAddress, userAgent string) (*dto.ApprovalDetailResponse, error) {
	return s.transition(recordID, constants.ApprovalActionSubmit, comment, currentUserID, role, ipAddress, userAgent)
}
func (s *approvalService) Review(recordID uint, comment string, currentUserID uint, role string, ipAddress, userAgent string) (*dto.ApprovalDetailResponse, error) {
	return s.transition(recordID, constants.ApprovalActionReview, comment, currentUserID, role, ipAddress, userAgent)
}
func (s *approvalService) Approve(recordID uint, comment string, currentUserID uint, role string, ipAddress, userAgent string) (*dto.ApprovalDetailResponse, error) {
	return s.transition(recordID, constants.ApprovalActionApprove, comment, currentUserID, role, ipAddress, userAgent)
}
func (s *approvalService) Reject(recordID uint, comment string, currentUserID uint, role string, ipAddress, userAgent string) (*dto.ApprovalDetailResponse, error) {
	return s.transition(recordID, constants.ApprovalActionReject, comment, currentUserID, role, ipAddress, userAgent)
}

func (s *approvalService) GetReport(currentUserID uint, role string) (map[string]interface{}, error) {
	var deptID uint
	if role == constants.RoleDepartmentHead {
		deptID = s.ownDeptID(currentUserID)
	}
	counts, err := s.recordRepo.CountRecordsByStatusGrouped(deptID)
	if err != nil {
		return nil, err
	}
	pending, err := s.recordRepo.CountRecordsByStatuses([]string{constants.RecordStatusSubmitted, constants.RecordStatusUnderReview}, deptID)
	if err != nil {
		return nil, err
	}
	recent, err := s.approvalRepo.GetRecent(10)
	if err != nil {
		return nil, err
	}
	recentResp := make([]*dto.ApprovalResponse, len(recent))
	for i, a := range recent {
		recentResp[i] = approvalToResponse(a)
	}
	return map[string]interface{}{
		"by_status": counts, "pending_approvals": pending, "recent_approvals": recentResp,
	}, nil
}

func approvalToResponse(a *models.DocumentApproval) *dto.ApprovalResponse {
	var actor *dto.UserBasic
	if a.Actor.ID != 0 {
		actor = &dto.UserBasic{ID: a.Actor.ID, Username: a.Actor.Username, FullName: a.Actor.FullName, Email: a.Actor.Email, RoleName: a.Actor.Role.Name, ProfilePictureURL: profilePictureURL(&a.Actor)}
	}
	var rec *dto.RecordResponse
	if a.Record.ID != 0 {
		rec = recordToResponse(&a.Record)
	}
	return &dto.ApprovalResponse{
		ID: a.ID, RecordID: a.RecordID, Record: rec, ActorID: a.ActorID, Actor: actor,
		Action: a.Action, FromStatus: a.FromStatus, ToStatus: a.ToStatus, Comment: a.Comment,
		CreatedAt: a.CreatedAt.Format(time.RFC3339),
	}
}

// recordToResponse is shared with record_service (same package).
func recordToResponse(record *models.Record) *dto.RecordResponse {
	var recDate *string
	if record.RecordDate != nil {
		v := record.RecordDate.Format(time.RFC3339)
		recDate = &v
	}
	var dept *dto.DepartmentBasic
	if record.Department.ID != 0 {
		dept = &dto.DepartmentBasic{ID: record.Department.ID, Name: record.Department.Name, Code: record.Department.Code}
	}
	var user *dto.UserBasic
	if record.CreatedBy.ID != 0 {
		user = &dto.UserBasic{ID: record.CreatedBy.ID, Username: record.CreatedBy.Username, FullName: record.CreatedBy.FullName, Email: record.CreatedBy.Email, RoleName: record.CreatedBy.Role.Name, ProfilePictureURL: profilePictureURL(&record.CreatedBy)}
	}
	return &dto.RecordResponse{
		ID: record.ID, Title: record.Title, ReferenceNo: record.ReferenceNo, Category: record.Category,
		Description: record.Description, DepartmentID: record.DepartmentID, Department: dept,
		CreatedByID: record.CreatedByID, CreatedBy: user, RecordDate: recDate, Status: record.Status,
		FileName: record.FileName, FileSize: record.FileSize, MimeType: record.MimeType, HasFile: record.FilePath != "",
		CreatedAt: record.CreatedAt.Format(time.RFC3339), UpdatedAt: record.UpdatedAt.Format(time.RFC3339),
	}
}
