package service

import (
	"time"

	"gims/constants"
	"gims/models"
	"gims/repo"
)

type DashboardService interface {
	GetSummary(userID uint, role string) (map[string]interface{}, error)
	GetEmployeeStatistics() (map[string]interface{}, error)
	GetRecentActivities(limit int) ([]*models.ActivityLog, error)
}

type dashboardService struct {
	userRepo     repo.UserRepo
	empRepo      repo.EmployeeRepo
	deptRepo     repo.DepartmentRepo
	recordRepo   repo.RecordRepo
	activityRepo repo.ActivityRepo
	attRepo      repo.AttendanceRepo
	notifRepo    repo.NotificationRepo
}

func NewDashboardService(userRepo repo.UserRepo, empRepo repo.EmployeeRepo, deptRepo repo.DepartmentRepo, recordRepo repo.RecordRepo, activityRepo repo.ActivityRepo, attRepo repo.AttendanceRepo, notifRepo repo.NotificationRepo) DashboardService {
	return &dashboardService{
		userRepo: userRepo, empRepo: empRepo, deptRepo: deptRepo,
		recordRepo: recordRepo, activityRepo: activityRepo,
		attRepo: attRepo, notifRepo: notifRepo,
	}
}

func (s *dashboardService) GetSummary(userID uint, role string) (map[string]interface{}, error) {
	_, totalUsers, err := s.userRepo.GetAllUsersRepo(&repo.UserListQuery{Limit: 1})
	if err != nil {
		return nil, err
	}
	_, totalEmployees, err := s.empRepo.GetAllEmployeesRepo(&repo.EmployeeListQuery{Limit: 1})
	if err != nil {
		return nil, err
	}
	_, totalDepts, err := s.deptRepo.GetAllDepartmentsRepo(&repo.DepartmentListQuery{Limit: 1})
	if err != nil {
		return nil, err
	}
	_, totalRecords, err := s.recordRepo.GetAllRecordsRepo(&repo.RecordListQuery{Limit: 1})
	if err != nil {
		return nil, err
	}
	_, activeEmps, err := s.empRepo.GetAllEmployeesRepo(&repo.EmployeeListQuery{Limit: 1, Status: "active"})
	if err != nil {
		return nil, err
	}
	_, inactiveEmps, err := s.empRepo.GetAllEmployeesRepo(&repo.EmployeeListQuery{Limit: 1, Status: "inactive"})
	if err != nil {
		return nil, err
	}

	// Scoped counts for department heads
	var deptID uint
	if role == constants.RoleDepartmentHead {
		if emp, err := s.empRepo.GetEmployeeByUserID(userID); err == nil && emp != nil {
			deptID = emp.DepartmentID
		}
	}

	todayAttendance, err := s.attRepo.CountByDate(time.Now().UTC(), deptID)
	if err != nil {
		return nil, err
	}
	pendingApprovals, err := s.recordRepo.CountRecordsByStatuses([]string{constants.RecordStatusSubmitted, constants.RecordStatusUnderReview}, deptID)
	if err != nil {
		return nil, err
	}
	unreadNotifications, err := s.notifRepo.CountUnread(userID)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_users":          totalUsers,
		"total_employees":      totalEmployees,
		"total_departments":    totalDepts,
		"total_records":        totalRecords,
		"active_employees":     activeEmps,
		"inactive_employees":   inactiveEmps,
		"today_attendance":     todayAttendance,
		"pending_approvals":    pendingApprovals,
		"unread_notifications": unreadNotifications,
	}, nil
}

func (s *dashboardService) GetEmployeeStatistics() (map[string]interface{}, error) {
	deptCounts, err := s.empRepo.GetEmployeeCountByDepartment()
	if err != nil {
		return nil, err
	}
	statusCounts, err := s.empRepo.GetEmployeeCountByStatus()
	if err != nil {
		return nil, err
	}
	deptDetails := make([]map[string]interface{}, 0)
	for deptID, count := range deptCounts {
		dept, err := s.deptRepo.GetDepartmentByID(deptID)
		if err == nil {
			deptDetails = append(deptDetails, map[string]interface{}{
				"id": dept.ID, "name": dept.Name, "code": dept.Code, "count": count,
			})
		}
	}
	return map[string]interface{}{
		"by_department": deptDetails,
		"by_status":     statusCounts,
	}, nil
}

func (s *dashboardService) GetRecentActivities(limit int) ([]*models.ActivityLog, error) {
	if limit <= 0 {
		limit = 10
	}
	logs, _, err := s.activityRepo.GetAllActivityLogs(1, limit, "", "", "")
	return logs, err
}
