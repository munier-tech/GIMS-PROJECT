package service

import (
	"errors"

	"gims/constants"
	"gims/dto"
	"gims/models"
	"gims/repo"
)

type RecordService interface {
	Create(req *dto.CreateRecordRequest, currentUserID uint, role, ipAddress, userAgent string) (*dto.RecordResponse, error)
	GetByID(id uint, currentUserID uint, role string) (*dto.RecordResponse, error)
	GetAll(query *dto.RecordListQuery, currentUserID uint, role string) ([]*dto.RecordResponse, int64, error)
	Update(id uint, req *dto.UpdateRecordRequest, currentUserID uint, role, ipAddress, userAgent string) (*dto.RecordResponse, error)
	Delete(id uint, currentUserID uint, ipAddress, userAgent string) error
	AttachFile(id uint, fileName, filePath, mimeType string, fileSize int64, currentUserID uint, role, ipAddress, userAgent string) (*dto.RecordResponse, string, error)
	GetFileInfo(id uint, currentUserID uint, role string) (*models.Record, error)
	RemoveAttachment(id uint, currentUserID uint, role, ipAddress, userAgent string) (string, error)
}

type recordService struct {
	recordRepo   repo.RecordRepo
	deptRepo     repo.DepartmentRepo
	userRepo     repo.UserRepo
	empRepo      repo.EmployeeRepo
	activityRepo repo.ActivityRepo
}

func NewRecordService(recordRepo repo.RecordRepo, deptRepo repo.DepartmentRepo, userRepo repo.UserRepo, empRepo repo.EmployeeRepo, activityRepo repo.ActivityRepo) RecordService {
	return &recordService{
		recordRepo:   recordRepo,
		deptRepo:     deptRepo,
		userRepo:     userRepo,
		empRepo:      empRepo,
		activityRepo: activityRepo,
	}
}

func (s *recordService) ownDeptID(currentUserID uint, role string) (uint, bool) {
	if role != constants.RoleDepartmentHead {
		return 0, false
	}
	emp, err := s.empRepo.GetEmployeeByUserID(currentUserID)
	if err != nil || emp == nil {
		return 0, true
	}
	return emp.DepartmentID, true
}

func (s *recordService) checkRecordAccess(record *models.Record, currentUserID uint, role string) error {
	deptID, restricted := s.ownDeptID(currentUserID, role)
	if !restricted {
		return nil
	}
	if deptID == 0 || record.DepartmentID != deptID {
		return errors.New("record not found")
	}
	return nil
}

func (s *recordService) Create(req *dto.CreateRecordRequest, currentUserID uint, role, ipAddress, userAgent string) (*dto.RecordResponse, error) {
	if deptID, restricted := s.ownDeptID(currentUserID, role); restricted && (deptID == 0 || req.DepartmentID != deptID) {
		return nil, errors.New("access denied for this department")
	}
	exists, err := s.recordRepo.RecordExistsByReferenceNo(req.ReferenceNo, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("reference number already exists")
	}

	_, err = s.deptRepo.GetDepartmentByID(req.DepartmentID)
	if err != nil {
		return nil, errors.New("invalid department")
	}

	_, err = s.userRepo.GetUserByID(currentUserID)
	if err != nil {
		return nil, errors.New("invalid user")
	}

	status := req.Status
	if status == "" {
		status = constants.RecordStatusDraft
	}
	if status != constants.RecordStatusDraft && status != constants.RecordStatusSubmitted && status != constants.RecordStatusArchived {
		return nil, errors.New("invalid initial status: use Document Approvals to submit, review, approve or reject records")
	}

	record := &models.Record{
		Title:        req.Title,
		ReferenceNo:  req.ReferenceNo,
		Category:     req.Category,
		Description:  req.Description,
		DepartmentID: req.DepartmentID,
		CreatedByID:  currentUserID,
		RecordDate:   req.RecordDate,
		Status:       status,
	}

	if err := s.recordRepo.CreateRecordRepo(record); err != nil {
		return nil, err
	}

	s.logActivity(currentUserID, constants.ActionCreate, constants.EntityRecord, record.ID, "Created record: "+record.Title, ipAddress, userAgent)

	return s.toResponse(record), nil
}

func (s *recordService) GetByID(id uint, currentUserID uint, role string) (*dto.RecordResponse, error) {
	record, err := s.recordRepo.GetRecordByID(id)
	if err != nil {
		return nil, errors.New("record not found")
	}
	if err := s.checkRecordAccess(record, currentUserID, role); err != nil {
		return nil, err
	}
	return s.toResponse(record), nil
}

func (s *recordService) GetAll(query *dto.RecordListQuery, currentUserID uint, role string) ([]*dto.RecordResponse, int64, error) {
	if deptID, restricted := s.ownDeptID(currentUserID, role); restricted {
		if deptID == 0 {
			return []*dto.RecordResponse{}, 0, nil
		}
		query = func(q *dto.RecordListQuery) *dto.RecordListQuery {
			copied := *q
			copied.DepartmentID = deptID
			return &copied
		}(query)
	}
	repoQuery := &repo.RecordListQuery{
		Page:         query.Page,
		Limit:        query.Limit,
		Search:       query.Search,
		Category:     query.Category,
		DepartmentID: query.DepartmentID,
		Status:       query.Status,
		SortBy:       query.SortBy,
		SortDesc:     query.SortDesc != nil && *query.SortDesc,
	}

	if repoQuery.Page < 1 {
		repoQuery.Page = 1
	}
	if repoQuery.Limit < 1 || repoQuery.Limit > 100 {
		repoQuery.Limit = 10
	}

	records, total, err := s.recordRepo.GetAllRecordsRepo(repoQuery)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]*dto.RecordResponse, len(records))
	for i, r := range records {
		responses[i] = s.toResponse(r)
	}

	return responses, total, nil
}

func (s *recordService) Update(id uint, req *dto.UpdateRecordRequest, currentUserID uint, role, ipAddress, userAgent string) (*dto.RecordResponse, error) {
	record, err := s.recordRepo.GetRecordByID(id)
	if err != nil {
		return nil, errors.New("record not found")
	}
	if err := s.checkRecordAccess(record, currentUserID, role); err != nil {
		return nil, err
	}
	if deptID, restricted := s.ownDeptID(currentUserID, role); restricted && req.DepartmentID > 0 && req.DepartmentID != deptID {
		return nil, errors.New("access denied for this department")
	}

	if req.ReferenceNo != "" && req.ReferenceNo != record.ReferenceNo {
		exists, err := s.recordRepo.RecordExistsByReferenceNo(req.ReferenceNo, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("reference number already exists")
		}
		record.ReferenceNo = req.ReferenceNo
	}

	if req.Title != "" {
		record.Title = req.Title
	}

	if req.Category != "" {
		record.Category = req.Category
	}

	if req.Description != "" {
		record.Description = req.Description
	}

	if req.DepartmentID > 0 {
		_, err := s.deptRepo.GetDepartmentByID(req.DepartmentID)
		if err != nil {
			return nil, errors.New("invalid department")
		}
		record.DepartmentID = req.DepartmentID
	}

	if req.RecordDate != nil {
		record.RecordDate = req.RecordDate
	}

	if req.Status != "" && req.Status != record.Status {
		if req.Status == constants.RecordStatusApproved || req.Status == constants.RecordStatusRejected || req.Status == constants.RecordStatusUnderReview {
			return nil, errors.New("status cannot be set directly to " + req.Status + "; use Document Approvals")
		}
		record.Status = req.Status
	}

	if err := s.recordRepo.UpdateRecordRepo(record); err != nil {
		return nil, err
	}

	s.logActivity(currentUserID, constants.ActionUpdate, constants.EntityRecord, record.ID, "Updated record: "+record.Title, ipAddress, userAgent)

	return s.toResponse(record), nil
}

func (s *recordService) Delete(id uint, currentUserID uint, ipAddress, userAgent string) error {
	record, err := s.recordRepo.GetRecordByID(id)
	if err != nil {
		return errors.New("record not found")
	}

	title := record.Title
	if err := s.recordRepo.DeleteRecordRepo(id); err != nil {
		return err
	}

	s.logActivity(currentUserID, constants.ActionDelete, constants.EntityRecord, id, "Deleted record: "+title, ipAddress, userAgent)
	return nil
}

func (s *recordService) toResponse(record *models.Record) *dto.RecordResponse {
	return recordToResponse(record)
}

func (s *recordService) AttachFile(id uint, fileName, filePath, mimeType string, fileSize int64, currentUserID uint, role, ipAddress, userAgent string) (*dto.RecordResponse, string, error) {
	record, err := s.recordRepo.GetRecordByID(id)
	if err != nil {
		return nil, "", errors.New("record not found")
	}
	if err := s.checkRecordAccess(record, currentUserID, role); err != nil {
		return nil, "", err
	}
	oldPath := record.FilePath
	record.FileName = fileName
	record.FilePath = filePath
	record.MimeType = mimeType
	record.FileSize = fileSize
	if err := s.recordRepo.UpdateRecordRepo(record); err != nil {
		return nil, oldPath, err
	}
	s.logActivity(currentUserID, constants.ActionUpload, constants.EntityRecord, id, "Uploaded attachment "+fileName+" for record: "+record.Title, ipAddress, userAgent)
	fresh, err := s.recordRepo.GetRecordByID(id)
	if err == nil && fresh != nil {
		record = fresh
	}
	return s.toResponse(record), oldPath, nil
}

func (s *recordService) GetFileInfo(id uint, currentUserID uint, role string) (*models.Record, error) {
	record, err := s.recordRepo.GetRecordByID(id)
	if err != nil {
		return nil, errors.New("record not found")
	}
	if err := s.checkRecordAccess(record, currentUserID, role); err != nil {
		return nil, err
	}
	if record.FilePath == "" {
		return nil, errors.New("record has no attachment")
	}
	return record, nil
}

func (s *recordService) RemoveAttachment(id uint, currentUserID uint, role, ipAddress, userAgent string) (string, error) {
	record, err := s.recordRepo.GetRecordByID(id)
	if err != nil {
		return "", errors.New("record not found")
	}
	if err := s.checkRecordAccess(record, currentUserID, role); err != nil {
		return "", err
	}
	oldPath := record.FilePath
	oldName := record.FileName
	record.FileName = ""
	record.FilePath = ""
	record.MimeType = ""
	record.FileSize = 0
	if err := s.recordRepo.UpdateRecordRepo(record); err != nil {
		return "", err
	}
	s.logActivity(currentUserID, constants.ActionUpdate, constants.EntityRecord, id, "Removed attachment "+oldName+" from record: "+record.Title, ipAddress, userAgent)
	return oldPath, nil
}
func (s *recordService) logActivity(userID uint, action, entityType string, entityID uint, description, ipAddress, userAgent string) {
	log := &models.ActivityLog{
		UserID:      userID,
		Action:      action,
		EntityType:  entityType,
		EntityID:    entityID,
		Description: description,
		IPAddress:   ipAddress,
		UserAgent:   userAgent,
	}
	s.activityRepo.CreateActivityRepo(log)
}
