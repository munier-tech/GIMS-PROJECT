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

type AttendanceService interface {
	Create(req *dto.CreateAttendanceRequest, currentUserID uint, role string, ipAddress, userAgent string) (*dto.AttendanceResponse, error)
	GetByID(id uint, currentUserID uint, role string) (*dto.AttendanceResponse, error)
	GetAll(query *dto.AttendanceListQuery, currentUserID uint, role string) ([]*dto.AttendanceResponse, int64, error)
	Update(id uint, req *dto.UpdateAttendanceRequest, currentUserID uint, role string, ipAddress, userAgent string) (*dto.AttendanceResponse, error)
	Delete(id uint, currentUserID uint, role string, ipAddress, userAgent string) error
	CheckIn(req *dto.CheckInRequest, currentUserID uint, role string, ipAddress, userAgent string) (*dto.AttendanceResponse, error)
	CheckOut(req *dto.CheckOutRequest, currentUserID uint, role string, ipAddress, userAgent string) (*dto.AttendanceResponse, error)
	GetSummary(query *dto.AttendanceListQuery, currentUserID uint, role string) (map[string]interface{}, error)
	GetReport(query *dto.AttendanceListQuery, currentUserID uint, role string) (map[string]interface{}, error)
}

type attendanceService struct {
	attRepo      repo.AttendanceRepo
	empRepo      repo.EmployeeRepo
	activityRepo repo.ActivityRepo
}

func NewAttendanceService(attRepo repo.AttendanceRepo, empRepo repo.EmployeeRepo, activityRepo repo.ActivityRepo) AttendanceService {
	return &attendanceService{attRepo: attRepo, empRepo: empRepo, activityRepo: activityRepo}
}

type attScope struct {
	privileged bool
	ownEmpID   uint
	ownDeptID  uint
}

func (s *attendanceService) resolveScope(currentUserID uint, role string) attScope {
	switch role {
	case constants.RoleSuperAdmin, constants.RoleAdmin:
		return attScope{privileged: true}
	case constants.RoleDepartmentHead:
		emp, err := s.empRepo.GetEmployeeByUserID(currentUserID)
		if err == nil && emp != nil {
			return attScope{ownDeptID: emp.DepartmentID, ownEmpID: emp.ID}
		}
		return attScope{}
	default:
		emp, err := s.empRepo.GetEmployeeByUserID(currentUserID)
		if err == nil && emp != nil {
			return attScope{ownEmpID: emp.ID, ownDeptID: emp.DepartmentID}
		}
		return attScope{}
	}
}

func (s *attendanceService) authorizeEmployee(employeeID uint, scope attScope) (*models.Employee, error) {
	emp, err := s.empRepo.GetEmployeeByID(employeeID)
	if err != nil {
		return nil, errors.New("invalid employee")
	}
	if scope.privileged {
		return emp, nil
	}
	if scope.ownDeptID > 0 && emp.DepartmentID == scope.ownDeptID {
		return emp, nil
	}
	if scope.ownEmpID > 0 && emp.ID == scope.ownEmpID {
		return emp, nil
	}
	return nil, errors.New("access denied for this employee")
}

func truncateDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func (s *attendanceService) Create(req *dto.CreateAttendanceRequest, currentUserID uint, role string, ipAddress, userAgent string) (*dto.AttendanceResponse, error) {
	scope := s.resolveScope(currentUserID, role)
	emp, err := s.authorizeEmployee(req.EmployeeID, scope)
	if err != nil {
		return nil, err
	}
	date := truncateDay(*req.AttendanceDate)
	exists, err := s.attRepo.AttendanceExists(req.EmployeeID, date, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("attendance already recorded for this employee on this date")
	}
	status := req.Status
	if status == "" {
		status = constants.AttendanceStatusPresent
	}
	att := &models.Attendance{
		EmpID: req.EmployeeID, AttendanceDate: date, CheckIn: req.CheckIn, CheckOut: req.CheckOut,
		Status: status, Notes: req.Notes, CreatedByID: currentUserID,
	}
	if err := s.attRepo.CreateAttendanceRepo(att); err != nil {
		return nil, err
	}
	att.Employee = *emp
	s.logActivity(currentUserID, constants.ActionCreate, constants.EntityAttendance, att.ID, "Created attendance for "+emp.FullName+" on "+date.Format("2006-01-02"), ipAddress, userAgent)
	return s.toResponse(att), nil
}

func (s *attendanceService) GetByID(id uint, currentUserID uint, role string) (*dto.AttendanceResponse, error) {
	att, err := s.attRepo.GetAttendanceByID(id)
	if err != nil {
		return nil, errors.New("attendance not found")
	}
	scope := s.resolveScope(currentUserID, role)
	if _, err := s.authorizeEmployee(att.EmpID, scope); err != nil {
		return nil, errors.New("attendance not found")
	}
	return s.toResponse(att), nil
}

func (s *attendanceService) applyScope(q *repo.AttendanceListQuery, scope attScope) {
	if scope.privileged {
		return
	}
	if scope.ownDeptID > 0 {
		q.OnlyDepartmentID = scope.ownDeptID
		return
	}
	if scope.ownEmpID > 0 {
		q.OnlyEmployeeID = scope.ownEmpID
	}
}

func (s *attendanceService) GetAll(query *dto.AttendanceListQuery, currentUserID uint, role string) ([]*dto.AttendanceResponse, int64, error) {
	rq := s.toRepoQuery(query)
	s.applyScope(rq, s.resolveScope(currentUserID, role))
	items, total, err := s.attRepo.GetAllAttendanceRepo(rq)
	if err != nil {
		return nil, 0, err
	}
	responses := make([]*dto.AttendanceResponse, len(items))
	for i, a := range items {
		responses[i] = s.toResponse(a)
	}
	return responses, total, nil
}

func (s *attendanceService) toRepoQuery(query *dto.AttendanceListQuery) *repo.AttendanceListQuery {
	page := query.Page
	if page < 1 {
		page = 1
	}
	limit := query.Limit
	if limit < 1 || limit > 100 {
		limit = 10
	}
	rq := &repo.AttendanceListQuery{
		Page: page, Limit: limit, Search: strings.TrimSpace(query.Search),
		EmployeeID: query.EmployeeID, DepartmentID: query.DepartmentID, Status: query.Status,
		SortBy: query.SortBy, SortDesc: query.SortDesc != nil && *query.SortDesc,
	}
	if query.Date != "" {
		if d, err := time.Parse("2006-01-02", query.Date); err == nil {
			rq.Date = &d
		}
	}
	if query.DateFrom != "" {
		if d, err := time.Parse("2006-01-02", query.DateFrom); err == nil {
			rq.DateFrom = &d
		}
	}
	if query.DateTo != "" {
		if d, err := time.Parse("2006-01-02", query.DateTo); err == nil {
			rq.DateTo = &d
		}
	}
	return rq
}

func (s *attendanceService) Update(id uint, req *dto.UpdateAttendanceRequest, currentUserID uint, role string, ipAddress, userAgent string) (*dto.AttendanceResponse, error) {
	att, err := s.attRepo.GetAttendanceByID(id)
	if err != nil {
		return nil, errors.New("attendance not found")
	}
	scope := s.resolveScope(currentUserID, role)
	if _, err := s.authorizeEmployee(att.EmpID, scope); err != nil {
		return nil, errors.New("attendance not found")
	}
	if req.AttendanceDate != nil {
		date := truncateDay(*req.AttendanceDate)
		exists, err := s.attRepo.AttendanceExists(att.EmpID, date, id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, errors.New("attendance already recorded for this employee on this date")
		}
		att.AttendanceDate = date
	}
	if req.CheckIn != nil {
		att.CheckIn = req.CheckIn
	}
	if req.CheckOut != nil {
		att.CheckOut = req.CheckOut
	}
	if req.Status != "" {
		att.Status = req.Status
	}
	if req.Notes != "" {
		att.Notes = req.Notes
	}
	if att.CheckIn != nil && att.CheckOut != nil && att.CheckOut.Before(*att.CheckIn) {
		return nil, errors.New("check-out must be after check-in")
	}
	if err := s.attRepo.UpdateAttendanceRepo(att); err != nil {
		return nil, err
	}
	s.logActivity(currentUserID, constants.ActionUpdate, constants.EntityAttendance, att.ID, "Updated attendance record", ipAddress, userAgent)
	return s.toResponse(att), nil
}

func (s *attendanceService) Delete(id uint, currentUserID uint, role string, ipAddress, userAgent string) error {
	att, err := s.attRepo.GetAttendanceByID(id)
	if err != nil {
		return errors.New("attendance not found")
	}
	scope := s.resolveScope(currentUserID, role)
	if _, err := s.authorizeEmployee(att.EmpID, scope); err != nil {
		return errors.New("attendance not found")
	}
	if err := s.attRepo.DeleteAttendanceRepo(id); err != nil {
		return err
	}
	s.logActivity(currentUserID, constants.ActionDelete, constants.EntityAttendance, id, "Deleted attendance record", ipAddress, userAgent)
	return nil
}

func (s *attendanceService) resolveTargetEmployee(requested uint, currentUserID uint, role string) (*models.Employee, error) {
	scope := s.resolveScope(currentUserID, role)
	targetID := requested
	if targetID == 0 {
		if scope.ownEmpID > 0 {
			targetID = scope.ownEmpID
		} else {
			return nil, errors.New("employee_id is required")
		}
	}
	return s.authorizeEmployee(targetID, scope)
}

func (s *attendanceService) CheckIn(req *dto.CheckInRequest, currentUserID uint, role string, ipAddress, userAgent string) (*dto.AttendanceResponse, error) {
	emp, err := s.resolveTargetEmployee(req.EmployeeID, currentUserID, role)
	if err != nil {
		return nil, err
	}
	today := truncateDay(time.Now().UTC())
	now := time.Now().UTC()
	status := req.Status
	if status == "" {
		status = constants.AttendanceStatusPresent
	}
	existing, err := s.attRepo.GetByEmployeeAndDate(emp.ID, today)
	if err == nil && existing != nil {
		if existing.CheckIn != nil {
			return nil, errors.New("already checked in today")
		}
		existing.CheckIn = &now
		if req.Status != "" {
			existing.Status = status
		} else if existing.Status == constants.AttendanceStatusAbsent || existing.Status == constants.AttendanceStatusLeave {
			existing.Status = constants.AttendanceStatusPresent
		}
		if req.Notes != "" {
			existing.Notes = req.Notes
		}
		if err := s.attRepo.UpdateAttendanceRepo(existing); err != nil {
			return nil, err
		}
		s.logActivity(currentUserID, constants.ActionUpdate, constants.EntityAttendance, existing.ID, "Checked in "+emp.FullName, ipAddress, userAgent)
		return s.toResponse(existing), nil
	}
	att := &models.Attendance{
		EmpID: emp.ID, AttendanceDate: today, CheckIn: &now,
		Status: status, Notes: req.Notes, CreatedByID: currentUserID,
	}
	if err := s.attRepo.CreateAttendanceRepo(att); err != nil {
		return nil, err
	}
	att.Employee = *emp
	s.logActivity(currentUserID, constants.ActionCreate, constants.EntityAttendance, att.ID, "Checked in "+emp.FullName, ipAddress, userAgent)
	return s.toResponse(att), nil
}

func (s *attendanceService) CheckOut(req *dto.CheckOutRequest, currentUserID uint, role string, ipAddress, userAgent string) (*dto.AttendanceResponse, error) {
	emp, err := s.resolveTargetEmployee(req.EmployeeID, currentUserID, role)
	if err != nil {
		return nil, err
	}
	today := truncateDay(time.Now().UTC())
	now := time.Now().UTC()
	att, err := s.attRepo.GetByEmployeeAndDate(emp.ID, today)
	if err != nil || att == nil {
		return nil, errors.New("no attendance record found for today; check in first")
	}
	if att.CheckIn == nil {
		return nil, errors.New("check in before checking out")
	}
	if att.CheckOut != nil {
		return nil, errors.New("already checked out today")
	}
	att.CheckOut = &now
	if req.Notes != "" {
		att.Notes = req.Notes
	}
	if err := s.attRepo.UpdateAttendanceRepo(att); err != nil {
		return nil, err
	}
	s.logActivity(currentUserID, constants.ActionUpdate, constants.EntityAttendance, att.ID, "Checked out "+emp.FullName, ipAddress, userAgent)
	return s.toResponse(att), nil
}

func (s *attendanceService) GetSummary(query *dto.AttendanceListQuery, currentUserID uint, role string) (map[string]interface{}, error) {
	rq := s.toRepoQuery(query)
	scope := s.resolveScope(currentUserID, role)
	deptID := rq.DepartmentID
	if !scope.privileged && scope.ownDeptID > 0 {
		deptID = scope.ownDeptID
	}
	var fromPtr, toPtr *time.Time
	if rq.DateFrom != nil {
		fromPtr = rq.DateFrom
	}
	if rq.DateTo != nil {
		toPtr = rq.DateTo
	}
	if rq.Date != nil {
		fromPtr = rq.Date
		toPtr = rq.Date
	}
	var counts map[string]int64
	var err error
	if !scope.privileged && scope.ownDeptID == 0 && scope.ownEmpID > 0 {
		// own-only officer: count via list total scoped queries per status is complex;
		// fall back to dept-less counts filtered by fetching own records summary.
		counts, err = s.attRepo.CountByStatus(fromPtr, toPtr, deptID)
		// narrow to own employee by re-querying through GetAll per status
		if err == nil {
			counts = map[string]int64{}
			for _, st := range []string{constants.AttendanceStatusPresent, constants.AttendanceStatusAbsent, constants.AttendanceStatusLate, constants.AttendanceStatusLeave} {
				q2 := &repo.AttendanceListQuery{Page: 1, Limit: 1, Status: st, OnlyEmployeeID: scope.ownEmpID, DateFrom: fromPtr, DateTo: toPtr}
				_, total, e := s.attRepo.GetAllAttendanceRepo(q2)
				if e == nil && total > 0 {
					counts[st] = total
				}
			}
		}
	} else {
		counts, err = s.attRepo.CountByStatus(fromPtr, toPtr, deptID)
	}
	if err != nil {
		return nil, err
	}
	var total int64
	for _, c := range counts {
		total += c
	}
	return map[string]interface{}{
		"total": total, "by_status": counts,
		"present": counts[constants.AttendanceStatusPresent],
		"absent":  counts[constants.AttendanceStatusAbsent],
		"late":    counts[constants.AttendanceStatusLate],
		"leave":   counts[constants.AttendanceStatusLeave],
	}, nil
}

func (s *attendanceService) GetReport(query *dto.AttendanceListQuery, currentUserID uint, role string) (map[string]interface{}, error) {
	q := *query
	q.Page = 1
	q.Limit = 100
	// paginate through up to 1000 by reusing GetAll repeatedly is unnecessary for admin reports;
	// return first 100 plus summary covering the same filters.
	items, total, err := s.GetAll(&q, currentUserID, role)
	if err != nil {
		return nil, err
	}
	summary, err := s.GetSummary(query, currentUserID, role)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"data": items, "total": total, "summary": summary}, nil
}

func (s *attendanceService) toResponse(att *models.Attendance) *dto.AttendanceResponse {
	var emp *dto.EmployeeBasic
	if att.Employee.ID != 0 {
		deptName := ""
		if att.Employee.Department.ID != 0 {
			deptName = att.Employee.Department.Name
		}
		emp = &dto.EmployeeBasic{
			ID: att.Employee.ID, EmployeeID: att.Employee.EmployeeID, FullName: att.Employee.FullName,
			JobTitle: att.Employee.JobTitle, Department: deptName,
		}
	}
	var checkIn, checkOut *string
	if att.CheckIn != nil {
		v := att.CheckIn.Format(time.RFC3339)
		checkIn = &v
	}
	if att.CheckOut != nil {
		v := att.CheckOut.Format(time.RFC3339)
		checkOut = &v
	}
	var workHours *float64
	if att.CheckIn != nil && att.CheckOut != nil {
		h := att.CheckOut.Sub(*att.CheckIn).Hours()
		if h < 0 {
			h = 0
		}
		workHours = &h
	}
	return &dto.AttendanceResponse{
		ID: att.ID, EmployeeID: att.EmpID, Employee: emp,
		AttendanceDate: att.AttendanceDate.Format("2006-01-02"),
		CheckIn:        checkIn, CheckOut: checkOut, Status: att.Status, WorkHours: workHours,
		Notes: att.Notes, CreatedByID: att.CreatedByID,
		CreatedAt: att.CreatedAt.Format(time.RFC3339), UpdatedAt: att.UpdatedAt.Format(time.RFC3339),
	}
}

func (s *attendanceService) logActivity(userID uint, action, entityType string, entityID uint, description, ipAddress, userAgent string) {
	s.activityRepo.CreateActivityRepo(&models.ActivityLog{
		UserID: userID, Action: action, EntityType: entityType, EntityID: entityID,
		Description: description, IPAddress: ipAddress, UserAgent: userAgent,
	})
}
