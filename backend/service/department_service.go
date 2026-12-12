package service

import (
	"errors"
	"fmt"
	"time"

	"gims/constants"
	"gims/dto"
	"gims/models"
	"gims/repo"
)

type DepartmentService interface {
	Create(req *dto.CreateDepartmentRequest, currentUserID uint, ipAddress, userAgent string) (*dto.DepartmentResponse, error)
	GetByID(id uint) (*dto.DepartmentResponse, error)
	GetAll(query *dto.DepartmentListQuery) ([]*dto.DepartmentResponse, int64, error)
	GetAllSimple() ([]*models.Department, error)
	Update(id uint, req *dto.UpdateDepartmentRequest, currentUserID uint, ipAddress, userAgent string) (*dto.DepartmentResponse, error)
	Delete(id uint, currentUserID uint, ipAddress, userAgent string) error
}

type departmentService struct {
	deptRepo     repo.DepartmentRepo
	empRepo      repo.EmployeeRepo
	userRepo     repo.UserRepo
	activityRepo repo.ActivityRepo
}

func NewDepartmentService(deptRepo repo.DepartmentRepo, empRepo repo.EmployeeRepo, userRepo repo.UserRepo, activityRepo repo.ActivityRepo) DepartmentService {
	return &departmentService{
		deptRepo:     deptRepo,
		empRepo:      empRepo,
		userRepo:     userRepo,
		activityRepo: activityRepo,
	}
}

// resolveHeadEmployeeByUser returns the employee linked to the given user
// account, creating a minimal employee record for them in the department
// when they do not have one yet. Department heads are employees
// (departments.head_id references employees.id), so assigning a user
// account as head requires this bridge record.
func (s *departmentService) resolveHeadEmployeeByUser(userID uint, departmentID uint) (*models.Employee, error) {
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return nil, errors.New("invalid department head")
	}

	emp, err := s.empRepo.GetEmployeeByUserID(userID)
	if err == nil && emp != nil {
		return emp, nil
	}

	employeeID := user.Username
	if exists, _ := s.empRepo.EmployeeExistsByEmployeeID(employeeID, 0); exists {
		employeeID = fmt.Sprintf("%s-%d", employeeID, departmentID)
	}
	if len(employeeID) > 50 {
		employeeID = employeeID[:50]
	}

	email := user.Email
	if email != "" {
		if exists, _ := s.empRepo.EmployeeExistsByEmail(email, 0); exists {
			email = ""
		}
	}

	emp = &models.Employee{
		EmployeeID:     employeeID,
		FullName:       user.FullName,
		Email:          email,
		DepartmentID:   departmentID,
		EmploymentType: "full_time",
		Status:         constants.StatusActive,
		UserID:         &user.ID,
	}
	if err := s.empRepo.CreateEmployeeRepo(emp); err != nil {
		return nil, err
	}

	return s.empRepo.GetEmployeeByID(emp.ID)
}

func (s *departmentService) Create(req *dto.CreateDepartmentRequest, currentUserID uint, ipAddress, userAgent string) (*dto.DepartmentResponse, error) {
	exists, err := s.deptRepo.DepartmentExistsByCode(req.Code, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("department code already exists")
	}

	if req.HeadID != nil && *req.HeadID > 0 {
		emp, err := s.empRepo.GetEmployeeByID(*req.HeadID)
		if err != nil {
			return nil, errors.New("invalid department head")
		}
		if emp.DepartmentID != 0 {
			return nil, errors.New("employee already belongs to a department")
		}
	}

	if req.HeadUserID != nil && *req.HeadUserID > 0 {
		if _, err := s.userRepo.GetUserByID(*req.HeadUserID); err != nil {
			return nil, errors.New("invalid department head")
		}
		if emp, err := s.empRepo.GetEmployeeByUserID(*req.HeadUserID); err == nil && emp != nil && emp.DepartmentID != 0 {
			return nil, errors.New("employee already belongs to a department")
		}
	}

	status := req.Status
	if status == "" {
		status = constants.StatusActive
	}

	dept := &models.Department{
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		HeadID:      req.HeadID,
		Status:      status,
	}

	if err := s.deptRepo.CreateDepartmentRepo(dept); err != nil {
		return nil, err
	}

	if req.HeadID != nil && *req.HeadID > 0 {
		emp, _ := s.empRepo.GetEmployeeByID(*req.HeadID)
		emp.DepartmentID = dept.ID
		s.empRepo.UpdateEmployeeRepo(emp)
	}

	if req.HeadUserID != nil && *req.HeadUserID > 0 && (req.HeadID == nil || *req.HeadID == 0) {
		emp, err := s.resolveHeadEmployeeByUser(*req.HeadUserID, dept.ID)
		if err != nil {
			return nil, err
		}
		dept.HeadID = &emp.ID
		if err := s.deptRepo.UpdateDepartmentRepo(dept); err != nil {
			return nil, err
		}
		if emp.DepartmentID != dept.ID {
			emp.DepartmentID = dept.ID
			s.empRepo.UpdateEmployeeRepo(emp)
		}
	}

	s.logActivity(currentUserID, constants.ActionCreate, constants.EntityDepartment, dept.ID, "Created department: "+dept.Name, ipAddress, userAgent)

	return s.toResponse(dept), nil
}

func (s *departmentService) GetByID(id uint) (*dto.DepartmentResponse, error) {
	dept, err := s.deptRepo.GetDepartmentByID(id)
	if err != nil {
		return nil, errors.New("department not found")
	}
	return s.toResponse(dept), nil
}

func (s *departmentService) GetAll(query *dto.DepartmentListQuery) ([]*dto.DepartmentResponse, int64, error) {
	repoQuery := &repo.DepartmentListQuery{
		Page:     query.Page,
		Limit:    query.Limit,
		Search:   query.Search,
		Status:   query.Status,
		SortBy:   query.SortBy,
		SortDesc: query.SortDesc != nil && *query.SortDesc,
	}

	if repoQuery.Page < 1 {
		repoQuery.Page = 1
	}
	if repoQuery.Limit < 1 || repoQuery.Limit > 100 {
		repoQuery.Limit = 10
	}

	depts, total, err := s.deptRepo.GetAllDepartmentsRepo(repoQuery)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]*dto.DepartmentResponse, len(depts))
	for i, d := range depts {
		responses[i] = s.toResponse(d)
	}

	return responses, total, nil
}

func (s *departmentService) GetAllSimple() ([]*models.Department, error) {
	return s.deptRepo.GetAllDepartmentsSimpleRepo()
}

func (s *departmentService) Update(id uint, req *dto.UpdateDepartmentRequest, currentUserID uint, ipAddress, userAgent string) (*dto.DepartmentResponse, error) {
	dept, err := s.deptRepo.GetDepartmentByID(id)
	if err != nil {
		return nil, errors.New("department not found")
	}

	if req.Code != "" && req.Code != dept.Code {
		exists, err := s.deptRepo.DepartmentExistsByCode(req.Code, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("department code already exists")
		}
		dept.Code = req.Code
	}

	if req.Name != "" {
		dept.Name = req.Name
	}

	if req.Description != "" {
		dept.Description = req.Description
	}

	if req.HeadID != nil {
		if *req.HeadID > 0 {
			emp, err := s.empRepo.GetEmployeeByID(*req.HeadID)
			if err != nil {
				return nil, errors.New("invalid department head")
			}
			if emp.DepartmentID != 0 && emp.DepartmentID != dept.ID {
				return nil, errors.New("employee already belongs to another department")
			}
		}
		dept.HeadID = req.HeadID
	}

	var resolvedHeadEmp *models.Employee
	if req.HeadUserID != nil && *req.HeadUserID > 0 && (req.HeadID == nil || *req.HeadID == 0) {
		emp, err := s.resolveHeadEmployeeByUser(*req.HeadUserID, dept.ID)
		if err != nil {
			return nil, err
		}
		if emp.DepartmentID != 0 && emp.DepartmentID != dept.ID {
			return nil, errors.New("employee already belongs to another department")
		}
		dept.HeadID = &emp.ID
		resolvedHeadEmp = emp
	}

	if req.Status != "" {
		dept.Status = req.Status
	}

	if err := s.deptRepo.UpdateDepartmentRepo(dept); err != nil {
		return nil, err
	}

	if req.HeadID != nil && *req.HeadID > 0 {
		emp, _ := s.empRepo.GetEmployeeByID(*req.HeadID)
		emp.DepartmentID = dept.ID
		s.empRepo.UpdateEmployeeRepo(emp)
	}

	if resolvedHeadEmp != nil && resolvedHeadEmp.DepartmentID != dept.ID {
		resolvedHeadEmp.DepartmentID = dept.ID
		s.empRepo.UpdateEmployeeRepo(resolvedHeadEmp)
	}

	s.logActivity(currentUserID, constants.ActionUpdate, constants.EntityDepartment, dept.ID, "Updated department: "+dept.Name, ipAddress, userAgent)

	return s.toResponse(dept), nil
}

func (s *departmentService) Delete(id uint, currentUserID uint, ipAddress, userAgent string) error {
	dept, err := s.deptRepo.GetDepartmentByID(id)
	if err != nil {
		return errors.New("department not found")
	}

	count, err := s.deptRepo.GetDepartmentEmployeeCountRepo(id)
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("cannot delete department with employees")
	}

	name := dept.Name
	if err := s.deptRepo.DeleteDepartmentRepo(id); err != nil {
		return err
	}

	s.logActivity(currentUserID, constants.ActionDelete, constants.EntityDepartment, id, "Deleted department: "+name, ipAddress, userAgent)
	return nil
}

func (s *departmentService) toResponse(dept *models.Department) *dto.DepartmentResponse {
	count, _ := s.deptRepo.GetDepartmentEmployeeCountRepo(dept.ID)

	var head *dto.EmployeeBasic
	headEmp := dept.Head
	if dept.HeadID != nil && *dept.HeadID > 0 {
		if fresh, err := s.empRepo.GetEmployeeByID(*dept.HeadID); err == nil && fresh != nil {
			headEmp = fresh
		}
	}
	if headEmp != nil && headEmp.ID != 0 {
		head = &dto.EmployeeBasic{
			ID:         headEmp.ID,
			EmployeeID: headEmp.EmployeeID,
			FullName:   headEmp.FullName,
			JobTitle:   headEmp.JobTitle,
		}
	}

	return &dto.DepartmentResponse{
		ID:            dept.ID,
		Name:          dept.Name,
		Code:          dept.Code,
		Description:   dept.Description,
		HeadID:        dept.HeadID,
		Head:          head,
		Status:        dept.Status,
		EmployeeCount: int(count),
		CreatedAt:     dept.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     dept.UpdatedAt.Format(time.RFC3339),
	}
}

func (s *departmentService) logActivity(userID uint, action, entityType string, entityID uint, description, ipAddress, userAgent string) {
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
