package routes

import (
	"gims/config"
	"gims/handlers"
	"gims/middleware"
	"gims/repo"
	"gims/service"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	router *gin.Engine,
	cfg *config.Config,
	userRepo repo.UserRepo,
	roleRepo repo.RoleRepo,
	permRepo repo.PermissionRepo,
	deptRepo repo.DepartmentRepo,
	empRepo repo.EmployeeRepo,
	recordRepo repo.RecordRepo,
	activityRepo repo.ActivityRepo,
	notifRepo repo.NotificationRepo,
	attRepo repo.AttendanceRepo,
	approvalRepo repo.ApprovalRepo,
	settingRepo repo.SettingRepo,
	reportRepo repo.ReportRepo,
) {
	authService := service.NewAuthService(userRepo, activityRepo, cfg.JWTSecret, cfg.JWTExpireHours)
	userService := service.NewUserService(userRepo, roleRepo, empRepo, activityRepo)
	roleService := service.NewRoleService(roleRepo, permRepo, activityRepo)
	deptService := service.NewDepartmentService(deptRepo, empRepo, userRepo, activityRepo)
	empService := service.NewEmployeeService(empRepo, deptRepo, userRepo, activityRepo)
	recordService := service.NewRecordService(recordRepo, deptRepo, userRepo, empRepo, activityRepo)
	dashboardService := service.NewDashboardService(userRepo, empRepo, deptRepo, recordRepo, activityRepo, attRepo, notifRepo)
	notificationService := service.NewNotificationService(notifRepo, activityRepo)
	attendanceService := service.NewAttendanceService(attRepo, empRepo, activityRepo)
	approvalService := service.NewApprovalService(recordRepo, approvalRepo, notifRepo, empRepo, activityRepo)
	settingService := service.NewSettingService(settingRepo, activityRepo)
	reportService := service.NewReportService(reportRepo, empRepo, activityRepo)

	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService, roleService, cfg.UploadDir, cfg.UploadMaxMB)
	deptHandler := handlers.NewDepartmentHandler(deptService)
	empHandler := handlers.NewEmployeeHandler(empService)
	recordHandler := handlers.NewRecordHandler(recordService, cfg.UploadDir, cfg.UploadMaxMB)
	dashboardHandler := handlers.NewDashboardHandler(dashboardService)
	activityHandler := handlers.NewActivityHandler(activityRepo)
	notificationHandler := handlers.NewNotificationHandler(notificationService)
	attendanceHandler := handlers.NewAttendanceHandler(attendanceService)
	approvalHandler := handlers.NewApprovalHandler(approvalService)
	settingHandler := handlers.NewSettingHandler(settingService, cfg.UploadDir, cfg.UploadMaxMB)
	reportHandler := handlers.NewReportHandler(reportService)

	router.Use(middleware.CORSMiddleware(cfg.CORSOrigin))

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.POST("/logout", middleware.AuthMiddleware(cfg.JWTSecret), authHandler.Logout)
			auth.GET("/me", middleware.AuthMiddleware(cfg.JWTSecret), authHandler.Me)
			auth.POST("/change-password", middleware.AuthMiddleware(cfg.JWTSecret), authHandler.ChangePassword)
		}

		// Public settings (used by the login page before authentication)
		api.GET("/settings/public", settingHandler.GetPublicSettings)
		api.GET("/settings/logo", settingHandler.GetLogo)
		// Public avatar serving (like the institution logo, for plain <img> tags)
		api.GET("/users/:id/profile-picture", userHandler.GetProfilePicture)

		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		{
			users := protected.Group("/users")
			{
				users.GET("", middleware.RequirePermission("user:read"), userHandler.GetAll)
				users.GET("/roles", middleware.RequirePermission("user:read"), userHandler.GetRoles)
				users.GET("/permissions", middleware.RequirePermission("user:read"), userHandler.GetPermissions)
				users.POST("", middleware.RequirePermission("user:create"), userHandler.Create)
				users.POST("/me/profile-picture", userHandler.UploadProfilePicture)
				users.DELETE("/me/profile-picture", userHandler.DeleteProfilePicture)
				users.GET("/:id", middleware.RequirePermission("user:read"), userHandler.GetByID)
				users.PUT("/:id", middleware.RequirePermission("user:update"), userHandler.Update)
				users.PATCH("/:id/status", middleware.RequirePermission("user:manage_status"), userHandler.UpdateStatus)
				users.DELETE("/:id", middleware.RequirePermission("user:delete"), userHandler.Delete)
			}

			roles := protected.Group("/roles")
			{
				roles.GET("", middleware.RequirePermission("user:read"), userHandler.GetRoles)
				roles.GET("/permissions", middleware.RequirePermission("user:read"), userHandler.GetPermissions)
				roles.PUT("/:id/permissions", middleware.RequirePermission("user:manage_roles"), userHandler.AssignRolePermissions)
			}

			departments := protected.Group("/departments")
			{
				departments.GET("", middleware.RequirePermission("department:read"), deptHandler.GetAll)
				departments.GET("/simple", middleware.RequirePermission("department:read"), deptHandler.GetAllSimple)
				departments.POST("", middleware.RequirePermission("department:create"), deptHandler.Create)
				departments.GET("/:id", middleware.RequirePermission("department:read"), deptHandler.GetByID)
				departments.PUT("/:id", middleware.RequirePermission("department:update"), deptHandler.Update)
				departments.DELETE("/:id", middleware.RequirePermission("department:delete"), deptHandler.Delete)
			}

			employees := protected.Group("/employees")
			{
				employees.GET("", middleware.RequirePermission("employee:read"), empHandler.GetAll)
				employees.GET("/statistics", middleware.RequirePermission("employee:read"), empHandler.GetStatistics)
				employees.GET("/department/:id", middleware.RequirePermission("employee:read"), empHandler.GetByDepartment)
				employees.POST("", middleware.RequirePermission("employee:create"), empHandler.Create)
				employees.GET("/:id", middleware.RequirePermission("employee:read"), empHandler.GetByID)
				employees.PUT("/:id", middleware.RequirePermission("employee:update"), empHandler.Update)
				employees.PATCH("/:id/status", middleware.RequirePermission("employee:manage_status"), empHandler.UpdateStatus)
				employees.DELETE("/:id", middleware.RequirePermission("employee:delete"), empHandler.Delete)
			}

			records := protected.Group("/records")
			{
				records.GET("", middleware.RequirePermission("record:read"), recordHandler.GetAll)
				records.POST("", middleware.RequirePermission("record:create"), recordHandler.Create)
				records.GET("/:id", middleware.RequirePermission("record:read"), recordHandler.GetByID)
				records.PUT("/:id", middleware.RequirePermission("record:update"), recordHandler.Update)
				records.DELETE("/:id", middleware.RequirePermission("record:delete"), recordHandler.Delete)
				records.POST("/:id/attachment", middleware.RequirePermission("record:update"), recordHandler.UploadAttachment)
				records.GET("/:id/download", middleware.RequirePermission("record:download"), recordHandler.DownloadAttachment)
				records.DELETE("/:id/attachment", middleware.RequirePermission("record:update"), recordHandler.DeleteAttachment)
			}

			notifications := protected.Group("/notifications")
			{
				notifications.GET("", middleware.RequirePermission("notification:read"), notificationHandler.GetAll)
				notifications.GET("/unread-count", middleware.RequirePermission("notification:read"), notificationHandler.GetUnreadCount)
				notifications.PATCH("/read-all", middleware.RequirePermission("notification:update"), notificationHandler.MarkAllRead)
				notifications.PATCH("/:id/read", middleware.RequirePermission("notification:update"), notificationHandler.MarkRead)
				notifications.DELETE("/:id", middleware.RequirePermission("notification:update"), notificationHandler.Delete)
			}

			attendance := protected.Group("/attendance")
			{
				attendance.GET("", middleware.RequirePermission("attendance:read"), attendanceHandler.GetAll)
				attendance.GET("/summary", middleware.RequirePermission("attendance:read"), attendanceHandler.GetSummary)
				attendance.GET("/report", middleware.RequirePermission("attendance:report"), attendanceHandler.GetReport)
				attendance.POST("", middleware.RequirePermission("attendance:create"), attendanceHandler.Create)
				attendance.POST("/check-in", middleware.RequirePermission("attendance:create"), attendanceHandler.CheckIn)
				attendance.POST("/check-out", middleware.RequirePermission("attendance:update"), attendanceHandler.CheckOut)
				attendance.GET("/:id", middleware.RequirePermission("attendance:read"), attendanceHandler.GetByID)
				attendance.PUT("/:id", middleware.RequirePermission("attendance:update"), attendanceHandler.Update)
				attendance.DELETE("/:id", middleware.RequirePermission("attendance:delete"), attendanceHandler.Delete)
			}

			approvals := protected.Group("/approvals")
			{
				approvals.GET("", middleware.RequirePermission("approval:read"), approvalHandler.GetAll)
				approvals.GET("/report", middleware.RequirePermission("approval:read"), approvalHandler.GetReport)
				approvals.GET("/records/:id", middleware.RequirePermission("approval:read"), approvalHandler.GetDetail)
				approvals.POST("/records/:id/submit", middleware.RequirePermission("approval:submit"), approvalHandler.Submit)
				approvals.POST("/records/:id/review", middleware.RequirePermission("approval:review"), approvalHandler.Review)
				approvals.POST("/records/:id/approve", middleware.RequirePermission("approval:approve"), approvalHandler.Approve)
				approvals.POST("/records/:id/reject", middleware.RequirePermission("approval:reject"), approvalHandler.Reject)
			}

			settings := protected.Group("/settings")
			{
				settings.GET("", middleware.RequirePermission("settings:view"), settingHandler.GetSettings)
				settings.PUT("", middleware.RequirePermission("settings:update"), settingHandler.UpdateSettings)
				settings.POST("/logo", middleware.RequirePermission("settings:update"), settingHandler.UploadLogo)
			}

			dashboard := protected.Group("/dashboard")
			{
				dashboard.GET("/summary", middleware.RequirePermission("dashboard:view"), dashboardHandler.GetSummary)
				dashboard.GET("/employee-statistics", middleware.RequirePermission("dashboard:view"), dashboardHandler.GetEmployeeStatistics)
				dashboard.GET("/recent-activities", middleware.RequirePermission("dashboard:view"), dashboardHandler.GetRecentActivities)
			}

			reports := protected.Group("/reports")
			{
				reports.GET("/records", middleware.RequirePermission("report:view"), reportHandler.GetRecordsReport)
				reports.GET("/records/export", middleware.RequirePermission("report:view"), reportHandler.ExportRecords)
				reports.GET("/employees", middleware.RequirePermission("report:view"), reportHandler.GetEmployeesReport)
				reports.GET("/employees/export", middleware.RequirePermission("report:view"), reportHandler.ExportEmployees)
				reports.GET("/departments", middleware.RequirePermission("report:view"), reportHandler.GetDepartmentsReport)
				reports.GET("/departments/export", middleware.RequirePermission("report:view"), reportHandler.ExportDepartments)
				reports.GET("/department-masters", middleware.RequirePermission("report:view"), reportHandler.GetDepartmentMastersReport)
				reports.GET("/department-masters/export", middleware.RequirePermission("report:view"), reportHandler.ExportDepartmentMasters)
			}

			activityLogs := protected.Group("/activity-logs")
			{
				activityLogs.GET("", middleware.RequirePermission("activity_log:read"), activityHandler.GetAll)
			}
		}
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}
