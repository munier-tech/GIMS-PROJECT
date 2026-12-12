package service

import (
	"errors"
	"time"

	"gims/constants"
	"gims/dto"
	"gims/models"
	"gims/repo"
)

type EmployeeService interface {
	Create(req *dto.CreateEmployeeRequest, currentUserID uint, ipAddress, userAgent string) (*dto.EmployeeResponse, error)
	GetByID(id uint, currentUserID uint, role string) (*dto.EmployeeResponse, error)
	GetAll(query *dto.EmployeeListQuery, currentUserID uint, role string) ([]*dto.EmployeeResponse, int64, error)
	Update(id uint, req *dto.UpdateEmployeeRequest, currentUserID uint, role, ipAddress, userAgent string) (*dto.EmployeeResponse, error)
	UpdateStatus(id uint, req *dto.UpdateEmployeeStatusRequest, currentUserID uint, ipAddress, userAgent string) (*dto.EmployeeResponse, error)
	Delete(id uint, currentUserID uint, ipAddress, userAgent string) error
	GetByDepartmentID(deptID uint, currentUserID uint, role string) ([]*models.Employee, error)
	GetStatistics() (map[string]interface{}, error)
}

type employeeService struct {
	empRepo      repo.EmployeeRepo
	deptRepo     repo.DepartmentRepo
	userRepo     repo.UserRepo
	activityRepo repo.ActivityRepo
}

func NewEmployeeService(empRepo repo.EmployeeRepo, deptRepo repo.DepartmentRepo, userRepo repo.UserRepo, activityRepo repo.ActivityRepo) EmployeeService {
	return &employeeService{
		empRepo:      empRepo,
		deptRepo:     deptRepo,
		userRepo:     userRepo,
		activityRepo: activityRepo,
	}
}

func (s *employeeService) ownDeptID(currentUserID uint, role string) (uint, bool) {
	if role != constants.RoleDepartmentHead {
		return 0, false
	}
	emp, err := s.empRepo.GetEmployeeByUserID(currentUserID)
	if err != nil || emp == nil {
		return 0, true
	}
	return emp.DepartmentID, true
}

func (s *employeeService) checkEmployeeAccess(emp *models.Employee, currentUserID uint, role string) error {
	deptID, restricted := s.ownDeptID(currentUserID, role)
	if !restricted {
		return nil
	}
	if deptID == 0 || emp.DepartmentID != deptID {
		return errors.New("employee not found")
	}
	return nil
}

func (s *employeeService) Create(req *dto.CreateEmployeeRequest, currentUserID uint, ipAddress, userAgent string) (*dto.EmployeeResponse, error) {
	exists, err := s.empRepo.EmployeeExistsByEmployeeID(req.EmployeeID, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("employee ID already exists")
	}

	if req.Email != "" {
		exists, err = s.empRepo.EmployeeExistsByEmail(req.Email, 0)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("email already exists")
		}
	}

	_, err = s.deptRepo.GetDepartmentByID(req.DepartmentID)
	if err != nil {
		return nil, errors.New("invalid department")
	}

	if req.UserID != nil && *req.UserID > 0 {
		user, err := s.userRepo.GetUserByID(*req.UserID)
		if err != nil {
			return nil, errors.New("invalid user")
		}
		existingEmp, _ := s.empRepo.GetEmployeeByUserID(user.ID)
		if existingEmp != nil {
			return nil, errors.New("user already has an employee profile")
		}
	}

	status := req.Status
	if status == "" {
		status = constants.StatusActive
	}

	empType := req.EmploymentType
	if empType == "" {
		empType = constants.EmploymentTypeFullTime
	}

	emp := &models.Employee{
		EmployeeID:     req.EmployeeID,
		FullName:       req.FullName,
		Email:          req.Email,
		Phone:          req.Phone,
		Gender:         req.Gender,
		Address:        req.Address,
		JobTitle:       req.JobTitle,
		DepartmentID:   req.DepartmentID,
		EmploymentType: empType,
		EmploymentDate: req.EmploymentDate,
		Status:         status,
		UserID:         req.UserID,
	}

	if err := s.empRepo.CreateEmployeeRepo(emp); err != nil {
		return nil, err
	}

	s.logActivity(currentUserID, constants.ActionCreate, constants.EntityEmployee, emp.ID, "Created employee: "+emp.FullName, ipAddress, userAgent)

	return s.toResponse(emp), nil
}

func (s *employeeService) GetByID(id uint, currentUserID uint, role string) (*dto.EmployeeResponse, error) {
	emp, err := s.empRepo.GetEmployeeByID(id)
	if err != nil {
		return nil, errors.New("employee not found")
	}
	if err := s.checkEmployeeAccess(emp, currentUserID, role); err != nil {
		return nil, err
	}
	return s.toResponse(emp), nil
}

func (s *employeeService) GetAll(query *dto.EmployeeListQuery, currentUserID uint, role string) ([]*dto.EmployeeResponse, int64, error) {
	deptFilter := query.DepartmentID
	if ownDept, restricted := s.ownDeptID(currentUserID, role); restricted {
		if ownDept == 0 {
			return []*dto.EmployeeResponse{}, 0, nil
		}
		deptFilter = ownDept
	}
	repoQuery := &repo.EmployeeListQuery{
		Page:           query.Page,
		Limit:          query.Limit,
		Search:         query.Search,
		DepartmentID:   deptFilter,
		Status:         query.Status,
		EmploymentType: query.EmploymentType,
		SortBy:         query.SortBy,
		SortDesc:       query.SortDesc != nil && *query.SortDesc,
	}

	if repoQuery.Page < 1 {
		repoQuery.Page = 1
	}
	if repoQuery.Limit < 1 || repoQuery.Limit > 100 {
		repoQuery.Limit = 10
	}

	emps, total, err := s.empRepo.GetAllEmployeesRepo(repoQuery)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]*dto.EmployeeResponse, len(emps))
	for i, e := range emps {
		responses[i] = s.toResponse(e)
	}

	return responses, total, nil
}

func (s *employeeService) Update(id uint, req *dto.UpdateEmployeeRequest, currentUserID uint, role, ipAddress, userAgent string) (*dto.EmployeeResponse, error) {
	emp, err := s.empRepo.GetEmployeeByID(id)
	if err != nil {
		return nil, errors.New("employee not found")
	}
	if err := s.checkEmployeeAccess(emp, currentUserID, role); err != nil {
		return nil, err
	}
	if ownDept, restricted := s.ownDeptID(currentUserID, role); restricted && req.DepartmentID > 0 && req.DepartmentID != ownDept {
		return nil, errors.New("access denied for this department")
	}

	if req.EmployeeID != "" && req.EmployeeID != emp.EmployeeID {
		exists, err := s.empRepo.EmployeeExistsByEmployeeID(req.EmployeeID, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("employee ID already exists")
		}
		emp.EmployeeID = req.EmployeeID
	}

	if req.Email != "" && req.Email != emp.Email {
		exists, err := s.empRepo.EmployeeExistsByEmail(req.Email, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("email already exists")
		}
		emp.Email = req.Email
	}

	if req.FullName != "" {
		emp.FullName = req.FullName
	}

	if req.Phone != "" {
		emp.Phone = req.Phone
	}

	if req.Gender != "" {
		emp.Gender = req.Gender
	}

	if req.Address != "" {
		emp.Address = req.Address
	}

	if req.JobTitle != "" {
		emp.JobTitle = req.JobTitle
	}

	if req.DepartmentID > 0 {
		_, err := s.deptRepo.GetDepartmentByID(req.DepartmentID)
		if err != nil {
			return nil, errors.New("invalid department")
		}
		emp.DepartmentID = req.DepartmentID
	}

	if req.EmploymentType != "" {
		emp.EmploymentType = req.EmploymentType
	}

	if req.EmploymentDate != nil {
		emp.EmploymentDate = req.EmploymentDate
	}

	if req.Status != "" {
		emp.Status = req.Status
	}

	if req.UserID != nil {
		if *req.UserID > 0 {
			user, err := s.userRepo.GetUserByID(*req.UserID)
			if err != nil {
				return nil, errors.New("invalid user")
			}
			existingEmp, _ := s.empRepo.GetEmployeeByUserID(user.ID)
			if existingEmp != nil && existingEmp.ID != emp.ID {
				return nil, errors.New("user already has an employee profile")
			}
		}
		emp.UserID = req.UserID
	}

	if err := s.empRepo.UpdateEmployeeRepo(emp); err != nil {
		return nil, err
	}

	s.logActivity(currentUserID, constants.ActionUpdate, constants.EntityEmployee, emp.ID, "Updated employee: "+emp.FullName, ipAddress, userAgent)

	return s.toResponse(emp), nil
}

func (s *employeeService) UpdateStatus(id uint, req *dto.UpdateEmployeeStatusRequest, currentUserID uint, ipAddress, userAgent string) (*dto.EmployeeResponse, error) {
	emp, err := s.empRepo.GetEmployeeByID(id)
	if err != nil {
		return nil, errors.New("employee not found")
	}

	emp.Status = req.Status
	if err := s.empRepo.UpdateEmployeeStatusRepo(id, req.Status); err != nil {
		return nil, err
	}

	s.logActivity(currentUserID, constants.ActionUpdate, constants.EntityEmployee, emp.ID, "Updated employee status: "+emp.FullName+" to "+req.Status, ipAddress, userAgent)

	return s.toResponse(emp), nil
}

func (s *employeeService) Delete(id uint, currentUserID uint, ipAddress, userAgent string) error {
	emp, err := s.empRepo.GetEmployeeByID(id)
	if err != nil {
		return errors.New("employee not found")
	}

	if err := s.empRepo.DeleteEmployeeRepo(id); err != nil {
		return err
	}

	s.logActivity(currentUserID, constants.ActionDelete, constants.EntityEmployee, id, "Deleted employee: "+emp.FullName, ipAddress, userAgent)
	return nil
}

func (s *employeeService) GetByDepartmentID(deptID uint, currentUserID uint, role string) ([]*models.Employee, error) {
	if ownDept, restricted := s.ownDeptID(currentUserID, role); restricted && deptID != ownDept {
		return []*models.Employee{}, nil
	}
	return s.empRepo.GetEmployeesByDepartmentID(deptID)
}

func (s *employeeService) GetStatistics() (map[string]interface{}, error) {
	deptCounts, err := s.empRepo.GetEmployeeCountByDepartment()
	if err != nil {
		return nil, err
	}

	statusCounts, err := s.empRepo.GetEmployeeCountByStatus()
	if err != nil {
		return nil, err
	}

	total := int64(0)
	for _, c := range statusCounts {
		total += c
	}

	deptDetails := make([]map[string]interface{}, 0)
	for deptID, count := range deptCounts {
		dept, err := s.deptRepo.GetDepartmentByID(deptID)
		if err == nil {
			deptDetails = append(deptDetails, map[string]interface{}{
				"id":    dept.ID,
				"name":  dept.Name,
				"code":  dept.Code,
				"count": count,
			})
		}
	}

	return map[string]interface{}{
		"total":         total,
		"by_status":     statusCounts,
		"by_department": deptDetails,
	}, nil
}

func (s *employeeService) toResponse(emp *models.Employee) *dto.EmployeeResponse {
	var empDate *string
	if emp.EmploymentDate != nil {
		s := emp.EmploymentDate.Format(time.RFC3339)
		empDate = &s
	}

	var dept *dto.DepartmentBasic
	if emp.Department.ID != 0 {
		dept = &dto.DepartmentBasic{
			ID:   emp.Department.ID,
			Name: emp.Department.Name,
			Code: emp.Department.Code,
		}
	}

	var user *dto.UserBasic
	if emp.User != nil {
		user = &dto.UserBasic{
			ID:                emp.User.ID,
			Username:          emp.User.Username,
			Email:             emp.User.Email,
			RoleName:          emp.User.Role.Name,
			ProfilePictureURL: profilePictureURL(emp.User),
		}
	}

	return &dto.EmployeeResponse{
		ID:             emp.ID,
		EmployeeID:     emp.EmployeeID,
		FullName:       emp.FullName,
		Email:          emp.Email,
		Phone:          emp.Phone,
		Gender:         emp.Gender,
		Address:        emp.Address,
		JobTitle:       emp.JobTitle,
		DepartmentID:   emp.DepartmentID,
		Department:     dept,
		EmploymentType: emp.EmploymentType,
		EmploymentDate: empDate,
		Status:         emp.Status,
		UserID:         emp.UserID,
		User:           user,
		CreatedAt:      emp.CreatedAt.Format(time.RFC3339),
		UpdatedAt:      emp.UpdatedAt.Format(time.RFC3339),
	}
}

func (s *employeeService) logActivity(userID uint, action, entityType string, entityID uint, description, ipAddress, userAgent string) {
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
