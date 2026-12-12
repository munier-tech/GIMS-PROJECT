package main

import (
	"gims/config"
	"gims/helpers"
	"gims/infra"
	"gims/middleware"
	"gims/models"
	"gims/repo"
	"gims/routes"

	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

func main() {
	if err := godotenv.Load(); err != nil {
		if os.Getenv("APP_ENV") != "production" {
			log.Fatalf("Error loading .env file: %v", err)
		}
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	db := infra.InitDB(cfg)

	if err := autoMigrate(db); err != nil {
		log.Fatalf("Failed to auto migrate: %v", err)
	}

	userRepo := repo.RegisterUserRepo(db)
	roleRepo := repo.RegisterRoleRepo(db)
	permRepo := repo.RegisterPermissionRepo(db)
	deptRepo := repo.RegisterDepartmentRepo(db)
	empRepo := repo.RegisterEmployeeRepo(db)
	recordRepo := repo.RegisterRecordRepo(db)
	activityRepo := repo.RegisterActivityRepo(db)
	notifRepo := repo.RegisterNotificationRepo(db)
	attRepo := repo.RegisterAttendanceRepo(db)
	approvalRepo := repo.RegisterApprovalRepo(db)
	settingRepo := repo.RegisterSettingRepo(db)
	reportRepo := repo.RegisterReportRepo(db)

	if err := seedData(userRepo, roleRepo, permRepo, deptRepo, empRepo); err != nil {
		log.Printf("Seed warning: %v", err)
	}

	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CORSMiddleware(cfg.CORSOrigin))

	routes.SetupRoutes(router, cfg, userRepo, roleRepo, permRepo, deptRepo, empRepo, recordRepo, activityRepo, notifRepo, attRepo, approvalRepo, settingRepo, reportRepo)

	router.SetTrustedProxies(nil)

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server on port %s: %v", cfg.AppPort, err)
		}
	}()

	log.Printf("GIMS backend listening on port %s", cfg.AppPort)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down GIMS backend...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("GIMS backend exited")
}

func autoMigrate(db *gorm.DB) error {
	// Create tables in dependency order.
	// Department and Employee have a circular relationship via HeadID/DepartmentID.
	// Department is created first (head_id column exists), then Employee
	// (department_id FK to departments works since departments exists).
	// The departments.head_id -> employees.id foreign key is added explicitly below.
	err := db.AutoMigrate(
		&models.Role{},
		&models.Permission{},
		&models.RolePermission{},
		&models.Department{},
		&models.Employee{},
		&models.User{},
		&models.Record{},
		&models.Notification{},
		&models.Attendance{},
		&models.DocumentApproval{},
		&models.SystemSetting{},
		&models.ActivityLog{},
	)
	if err != nil {
		return err
	}

	// Add circular foreign key: departments.head_id -> employees.id
	// Idempotent: only adds if the constraint does not already exist.
	var count int64
	db.Raw("SELECT COUNT(*) FROM pg_constraint WHERE conname = 'fk_departments_head_id'").Scan(&count)
	if count == 0 {
		if err := db.Exec("ALTER TABLE departments ADD CONSTRAINT fk_departments_head_id FOREIGN KEY (head_id) REFERENCES employees(id)").Error; err != nil {
			return err
		}
	}

	// Partial unique indexes: rows soft-deleted by GORM (deleted_at set) are
	// excluded, so a deleted user's email/username (and similar codes on other
	// entities) can be reused by a new live record. Without this, recreating a
	// record with the same email fails with a duplicate-key error even though
	// the original is deleted.
	partialUniqueIndexes := []struct {
		name string
		ddl  string
	}{
		{"idx_users_username", "CREATE UNIQUE INDEX idx_users_username ON users(username) WHERE deleted_at IS NULL"},
		{"idx_users_email", "CREATE UNIQUE INDEX idx_users_email ON users(email) WHERE deleted_at IS NULL"},
		{"idx_employees_employee_id", "CREATE UNIQUE INDEX idx_employees_employee_id ON employees(employee_id) WHERE deleted_at IS NULL"},
		{"idx_employees_email", "CREATE UNIQUE INDEX idx_employees_email ON employees(email) WHERE deleted_at IS NULL"},
		{"idx_employees_user_id", "CREATE UNIQUE INDEX idx_employees_user_id ON employees(user_id) WHERE deleted_at IS NULL"},
		{"idx_departments_code", "CREATE UNIQUE INDEX idx_departments_code ON departments(code) WHERE deleted_at IS NULL"},
		{"idx_records_reference_no", "CREATE UNIQUE INDEX idx_records_reference_no ON records(reference_no) WHERE deleted_at IS NULL"},
		{"idx_attendance_emp_date", "CREATE UNIQUE INDEX idx_attendance_emp_date ON attendances(employee_id, attendance_date) WHERE deleted_at IS NULL"},
		{"idx_settings_key", "CREATE UNIQUE INDEX idx_settings_key ON system_settings(key) WHERE deleted_at IS NULL"},
	}
	for _, idx := range partialUniqueIndexes {
		if err := db.Exec("DROP INDEX IF EXISTS " + idx.name).Error; err != nil {
			return err
		}
		if err := db.Exec(idx.ddl).Error; err != nil {
			return err
		}
	}

	return nil
}

func seedData(userRepo repo.UserRepo, roleRepo repo.RoleRepo, permRepo repo.PermissionRepo, deptRepo repo.DepartmentRepo, empRepo repo.EmployeeRepo) error {
	roles := []models.Role{
		{Name: "SUPER_ADMIN", Description: "Super Administrator with full access"},
		{Name: "ADMIN", Description: "Administrator with management access"},
		{Name: "DEPARTMENT_HEAD", Description: "Department Head with department-level access"},
		{Name: "OFFICER", Description: "Officer with limited read access"},
	}

	for _, role := range roles {
		existing, err := roleRepo.GetRoleName(role.Name)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if existing == nil {
			if err := roleRepo.CreateRoleRepo(&role); err != nil {
				return err
			}
		}
	}

	permissions := []models.Permission{
		{Name: "user:create", Description: "Create users", Category: "user"},
		{Name: "user:read", Description: "View users", Category: "user"},
		{Name: "user:update", Description: "Update users", Category: "user"},
		{Name: "user:delete", Description: "Delete users", Category: "user"},
		{Name: "user:manage_roles", Description: "Manage user roles", Category: "user"},
		{Name: "user:manage_status", Description: "Manage user status", Category: "user"},

		{Name: "employee:create", Description: "Create employees", Category: "employee"},
		{Name: "employee:read", Description: "View employees", Category: "employee"},
		{Name: "employee:update", Description: "Update employees", Category: "employee"},
		{Name: "employee:delete", Description: "Delete employees", Category: "employee"},
		{Name: "employee:manage_status", Description: "Manage employee status", Category: "employee"},

		{Name: "department:create", Description: "Create departments", Category: "department"},
		{Name: "department:read", Description: "View departments", Category: "department"},
		{Name: "department:update", Description: "Update departments", Category: "department"},
		{Name: "department:delete", Description: "Delete departments", Category: "department"},
		{Name: "department:manage_head", Description: "Manage department head", Category: "department"},

		{Name: "record:create", Description: "Create records", Category: "record"},
		{Name: "record:read", Description: "View records", Category: "record"},
		{Name: "record:update", Description: "Update records", Category: "record"},
		{Name: "record:delete", Description: "Delete records", Category: "record"},
		{Name: "record:archive", Description: "Archive records", Category: "record"},
		{Name: "record:download", Description: "Download record attachments", Category: "record"},

		{Name: "notification:read", Description: "View notifications", Category: "notification"},
		{Name: "notification:update", Description: "Update notifications", Category: "notification"},

		{Name: "attendance:read", Description: "View attendance", Category: "attendance"},
		{Name: "attendance:create", Description: "Create attendance", Category: "attendance"},
		{Name: "attendance:update", Description: "Update attendance", Category: "attendance"},
		{Name: "attendance:delete", Description: "Delete attendance", Category: "attendance"},
		{Name: "attendance:report", Description: "View attendance reports", Category: "attendance"},

		{Name: "approval:read", Description: "View document approvals", Category: "approval"},
		{Name: "approval:submit", Description: "Submit documents for approval", Category: "approval"},
		{Name: "approval:review", Description: "Review documents", Category: "approval"},
		{Name: "approval:approve", Description: "Approve documents", Category: "approval"},
		{Name: "approval:reject", Description: "Reject documents", Category: "approval"},

		{Name: "settings:view", Description: "View system settings", Category: "settings"},
		{Name: "settings:update", Description: "Update system settings", Category: "settings"},

		{Name: "activity_log:read", Description: "View activity logs", Category: "activity_log"},

		{Name: "dashboard:view", Description: "View dashboard", Category: "dashboard"},
		{Name: "report:view", Description: "View reports", Category: "report"},
	}

	for _, perm := range permissions {
		existing, err := permRepo.GetPermissionByName(perm.Name)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if existing == nil {
			if err := permRepo.CreatePermissionRepo(&perm); err != nil {
				return err
			}
		}
	}

	superAdminRole, err := roleRepo.GetRoleName("SUPER_ADMIN")
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	adminRole, err := roleRepo.GetRoleName("ADMIN")
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	deptHeadRole, err := roleRepo.GetRoleName("DEPARTMENT_HEAD")
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	officerRole, err := roleRepo.GetRoleName("OFFICER")
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	allPerms, err := permRepo.GetAllPermissionsRepo()
	if err != nil {
		return err
	}
	var allPermIDs []uint
	for _, p := range allPerms {
		allPermIDs = append(allPermIDs, p.ID)
	}

	var adminPermIDs []uint
	for _, p := range allPerms {
		if p.Category != "user" || p.Name == "user:read" || p.Name == "user:update" || p.Name == "user:manage_status" {
			adminPermIDs = append(adminPermIDs, p.ID)
		}
	}

	var deptHeadPermIDs []uint
	for _, p := range allPerms {
		if p.Name == "employee:read" || p.Name == "employee:update" || p.Name == "department:read" || p.Name == "record:create" || p.Name == "record:read" || p.Name == "record:update" || p.Name == "record:archive" || p.Name == "record:download" || p.Name == "dashboard:view" || p.Name == "report:view" || p.Name == "notification:read" || p.Name == "notification:update" || p.Name == "attendance:read" || p.Name == "attendance:create" || p.Name == "attendance:update" || p.Name == "attendance:report" || p.Name == "approval:read" || p.Name == "approval:submit" || p.Name == "approval:review" || p.Name == "approval:approve" || p.Name == "approval:reject" {
			deptHeadPermIDs = append(deptHeadPermIDs, p.ID)
		}
	}

	var officerPermIDs []uint
	for _, p := range allPerms {
		if p.Name == "employee:read" || p.Name == "record:read" || p.Name == "record:download" || p.Name == "dashboard:view" || p.Name == "notification:read" || p.Name == "notification:update" || p.Name == "attendance:read" || p.Name == "attendance:create" || p.Name == "attendance:update" || p.Name == "approval:read" || p.Name == "approval:submit" {
			officerPermIDs = append(officerPermIDs, p.ID)
		}
	}

	if superAdminRole != nil {
		if err := roleRepo.AssignRolePermissionsRepo(superAdminRole.ID, allPermIDs); err != nil {
			return err
		}
	}
	if adminRole != nil {
		if err := roleRepo.AssignRolePermissionsRepo(adminRole.ID, adminPermIDs); err != nil {
			return err
		}
	}
	if deptHeadRole != nil {
		if err := roleRepo.AssignRolePermissionsRepo(deptHeadRole.ID, deptHeadPermIDs); err != nil {
			return err
		}
	}
	if officerRole != nil {
		if err := roleRepo.AssignRolePermissionsRepo(officerRole.ID, officerPermIDs); err != nil {
			return err
		}
	}

	if superAdminRole == nil {
		return logAndReturnErr("super admin role not found after seeding")
	}

	superAdmin, err := userRepo.GetUserByEmail("superadmin@gims.gov")
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if superAdmin == nil {
		hashedPassword, err := helpers.HashPassword("admin123")
		if err != nil {
			return err
		}
		superAdmin = &models.User{
			Username: "superadmin",
			Email:    "superadmin@gims.gov",
			Password: hashedPassword,
			FullName: "Super Administrator",
			RoleID:   superAdminRole.ID,
			IsActive: true,
		}
		if err := userRepo.CreateUserRepo(superAdmin); err != nil {
			return err
		}
	}

	return nil
}

func logAndReturnErr(msg string) error {
	log.Printf("Seed error: %s", msg)
	return &seedError{msg: msg}
}

type seedError struct {
	msg string
}

func (e *seedError) Error() string {
	return e.msg
}
