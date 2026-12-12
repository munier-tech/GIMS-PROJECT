package constants

const (
	RoleSuperAdmin     = "SUPER_ADMIN"
	RoleAdmin          = "ADMIN"
	RoleDepartmentHead = "DEPARTMENT_HEAD"
	RoleOfficer        = "OFFICER"

	StatusActive   = "active"
	StatusInactive = "inactive"
	StatusArchived = "archived"

	GenderMale   = "male"
	GenderFemale = "female"
	GenderOther  = "other"

	EmploymentTypeFullTime   = "full_time"
	EmploymentTypePartTime   = "part_time"
	EmploymentTypeContract   = "contract"
	EmploymentTypeTemporary  = "temporary"
	EmploymentTypeInternship = "internship"

	RecordStatusDraft       = "draft"
	RecordStatusSubmitted   = "submitted"
	RecordStatusUnderReview = "under_review"
	RecordStatusApproved    = "approved"
	RecordStatusRejected    = "rejected"
	RecordStatusArchived    = "archived"

	AttendanceStatusPresent = "present"
	AttendanceStatusAbsent  = "absent"
	AttendanceStatusLate    = "late"
	AttendanceStatusLeave   = "leave"

	ApprovalActionSubmit  = "SUBMIT"
	ApprovalActionReview  = "REVIEW"
	ApprovalActionApprove = "APPROVE"
	ApprovalActionReject  = "REJECT"

	ActionLogin          = "LOGIN"
	ActionLogout         = "LOGOUT"
	ActionCreate         = "CREATE"
	ActionUpdate         = "UPDATE"
	ActionDelete         = "DELETE"
	ActionActivate       = "ACTIVATE"
	ActionDeactivate     = "DEACTIVATE"
	ActionAssignRole     = "ASSIGN_ROLE"
	ActionChangePassword = "CHANGE_PASSWORD"
	ActionView           = "VIEW"
	ActionSubmit         = "SUBMIT"
	ActionReview         = "REVIEW"
	ActionApprove        = "APPROVE"
	ActionReject         = "REJECT"
	ActionUpload         = "UPLOAD"
	ActionDownload       = "DOWNLOAD"

	EntityUser             = "user"
	EntityEmployee         = "employee"
	EntityDepartment       = "department"
	EntityRecord           = "record"
	EntityRole             = "role"
	EntityPermission       = "permission"
	EntityActivityLog      = "activity_log"
	EntityAttendance       = "attendance"
	EntityDocumentApproval = "document_approval"
	EntitySystemSetting    = "system_setting"
	EntityNotification     = "notification"

	PermUserCreate       = "user:create"
	PermUserRead         = "user:read"
	PermUserUpdate       = "user:update"
	PermUserDelete       = "user:delete"
	PermUserManageRoles  = "user:manage_roles"
	PermUserManageStatus = "user:manage_status"

	PermEmployeeCreate       = "employee:create"
	PermEmployeeRead         = "employee:read"
	PermEmployeeUpdate       = "employee:update"
	PermEmployeeDelete       = "employee:delete"
	PermEmployeeManageStatus = "employee:manage_status"

	PermDepartmentCreate     = "department:create"
	PermDepartmentRead       = "department:read"
	PermDepartmentUpdate     = "department:update"
	PermDepartmentDelete     = "department:delete"
	PermDepartmentManageHead = "department:manage_head"

	PermRecordCreate   = "record:create"
	PermRecordRead     = "record:read"
	PermRecordUpdate   = "record:update"
	PermRecordDelete   = "record:delete"
	PermRecordArchive  = "record:archive"
	PermRecordDownload = "record:download"

	PermNotificationRead   = "notification:read"
	PermNotificationUpdate = "notification:update"

	PermAttendanceRead   = "attendance:read"
	PermAttendanceCreate = "attendance:create"
	PermAttendanceUpdate = "attendance:update"
	PermAttendanceDelete = "attendance:delete"
	PermAttendanceReport = "attendance:report"

	PermApprovalRead    = "approval:read"
	PermApprovalSubmit  = "approval:submit"
	PermApprovalReview  = "approval:review"
	PermApprovalApprove = "approval:approve"
	PermApprovalReject  = "approval:reject"

	PermSettingsView   = "settings:view"
	PermSettingsUpdate = "settings:update"

	PermActivityLogRead = "activity_log:read"

	PermDashboardView = "dashboard:view"
	PermReportView    = "report:view"

	DefaultPage  = 1
	DefaultLimit = 10
	MaxLimit     = 100
)
