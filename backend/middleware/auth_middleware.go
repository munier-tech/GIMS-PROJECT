package middleware

import (
	"net/http"

	"gims/constants"
	"gims/helpers"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Authorization header required"})
			c.Abort()
			return
		}

		tokenString := helpers.ExtractTokenFromHeader(authHeader)
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid token format"})
			c.Abort()
			return
		}

		claims, err := helpers.ValidateToken(tokenString, jwtSecret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid or expired token"})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_role", claims.Role)
		c.Set("username", claims.Username)
		c.Next()
	}
}

func GetCurrentUserID(c *gin.Context) uint {
	if userID, exists := c.Get("user_id"); exists {
		if id, ok := userID.(uint); ok {
			return id
		}
	}
	return 0
}

func GetCurrentUserRole(c *gin.Context) string {
	if role, exists := c.Get("user_role"); exists {
		if r, ok := role.(string); ok {
			return r
		}
	}
	return ""
}

func GetCurrentUserEmail(c *gin.Context) string {
	if email, exists := c.Get("user_email"); exists {
		if e, ok := email.(string); ok {
			return e
		}
	}
	return ""
}

func GetClientIP(c *gin.Context) string {
	ip := c.ClientIP()
	if ip == "::1" || ip == "127.0.0.1" {
		return "127.0.0.1"
	}
	return ip
}

func GetUserAgent(c *gin.Context) string {
	return c.GetHeader("User-Agent")
}

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := GetCurrentUserRole(c)
		if userRole == "" {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Access denied"})
			c.Abort()
			return
		}

		for _, role := range allowedRoles {
			if userRole == role {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Insufficient permissions"})
		c.Abort()
	}
}

func RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := GetCurrentUserRole(c)
		if userRole == "" {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Access denied"})
			c.Abort()
			return
		}

		rolePermissions := map[string][]string{
			constants.RoleSuperAdmin:     {constants.PermUserCreate, constants.PermUserRead, constants.PermUserUpdate, constants.PermUserDelete, constants.PermUserManageRoles, constants.PermUserManageStatus, constants.PermEmployeeCreate, constants.PermEmployeeRead, constants.PermEmployeeUpdate, constants.PermEmployeeDelete, constants.PermEmployeeManageStatus, constants.PermDepartmentCreate, constants.PermDepartmentRead, constants.PermDepartmentUpdate, constants.PermDepartmentDelete, constants.PermDepartmentManageHead, constants.PermRecordCreate, constants.PermRecordRead, constants.PermRecordUpdate, constants.PermRecordDelete, constants.PermRecordArchive, constants.PermRecordDownload, constants.PermActivityLogRead, constants.PermDashboardView, constants.PermReportView, constants.PermNotificationRead, constants.PermNotificationUpdate, constants.PermAttendanceRead, constants.PermAttendanceCreate, constants.PermAttendanceUpdate, constants.PermAttendanceDelete, constants.PermAttendanceReport, constants.PermApprovalRead, constants.PermApprovalSubmit, constants.PermApprovalReview, constants.PermApprovalApprove, constants.PermApprovalReject, constants.PermSettingsView, constants.PermSettingsUpdate},
			constants.RoleAdmin:          {constants.PermUserRead, constants.PermUserUpdate, constants.PermUserManageStatus, constants.PermEmployeeCreate, constants.PermEmployeeRead, constants.PermEmployeeUpdate, constants.PermEmployeeManageStatus, constants.PermDepartmentRead, constants.PermDepartmentUpdate, constants.PermRecordCreate, constants.PermRecordRead, constants.PermRecordUpdate, constants.PermRecordArchive, constants.PermRecordDownload, constants.PermActivityLogRead, constants.PermDashboardView, constants.PermReportView, constants.PermNotificationRead, constants.PermNotificationUpdate, constants.PermAttendanceRead, constants.PermAttendanceCreate, constants.PermAttendanceUpdate, constants.PermAttendanceDelete, constants.PermAttendanceReport, constants.PermApprovalRead, constants.PermApprovalSubmit, constants.PermApprovalReview, constants.PermApprovalApprove, constants.PermApprovalReject, constants.PermSettingsView, constants.PermSettingsUpdate},
			constants.RoleDepartmentHead: {constants.PermEmployeeRead, constants.PermEmployeeUpdate, constants.PermDepartmentRead, constants.PermRecordCreate, constants.PermRecordRead, constants.PermRecordUpdate, constants.PermRecordArchive, constants.PermRecordDownload, constants.PermNotificationRead, constants.PermNotificationUpdate, constants.PermAttendanceRead, constants.PermAttendanceCreate, constants.PermAttendanceUpdate, constants.PermAttendanceReport, constants.PermApprovalRead, constants.PermApprovalSubmit, constants.PermApprovalReview, constants.PermApprovalApprove, constants.PermApprovalReject, constants.PermDashboardView, constants.PermReportView},
			constants.RoleOfficer:        {constants.PermEmployeeRead, constants.PermRecordRead, constants.PermRecordDownload, constants.PermNotificationRead, constants.PermNotificationUpdate, constants.PermAttendanceRead, constants.PermAttendanceCreate, constants.PermAttendanceUpdate, constants.PermApprovalRead, constants.PermApprovalSubmit, constants.PermDashboardView},
		}

		perms, exists := rolePermissions[userRole]
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Invalid role"})
			c.Abort()
			return
		}

		for _, p := range perms {
			if p == permission {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Insufficient permissions"})
		c.Abort()
	}
}
