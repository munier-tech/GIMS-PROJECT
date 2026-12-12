# API Documentation

## Base Information

- **Base URL**: `http://localhost:8080/api/v1`
- **Content-Type**: `application/json`
- **Authentication**: JWT Bearer Token
- **Response Format**: JSON

## Authentication

All protected endpoints require a valid JWT token in the Authorization header:

```
Authorization: Bearer <token>
```

Token is obtained via `/auth/login` endpoint.

## Standard Response Format

### Success Response
```json
{
  "success": true,
  "message": "Operation completed successfully",
  "data": {},
  "meta": {
    "page": 1,
    "limit": 10,
    "total": 100
  }
}
```

### Error Response
```json
{
  "success": false,
  "message": "Error description",
  "error": "Detailed error message"
}
```

### Validation Error Response (422)
```json
{
  "success": false,
  "message": "Validation failed",
  "data": {
    "field": "error message"
  }
}
```

## HTTP Status Codes

| Code | Description |
|------|-------------|
| 200 | OK - Successful GET, PUT, PATCH |
| 201 | Created - Successful POST |
| 204 | No Content - Successful DELETE |
| 400 | Bad Request - Invalid request format |
| 401 | Unauthorized - Missing or invalid token |
| 403 | Forbidden - Insufficient permissions |
| 404 | Not Found - Resource doesn't exist |
| 409 | Conflict - Duplicate resource |
| 422 | Unprocessable Entity - Validation failed |
| 500 | Internal Server Error |

## Pagination

List endpoints support pagination via query parameters:
- `page` (default: 1)
- `limit` (default: 10, max: 100)

Response includes `meta` object with pagination info.

## Search & Filtering

Most list endpoints support:
- `search` - Text search across relevant fields
- `sort_by` - Field to sort by (default: created_at)
- `sort_desc` - Sort descending (default: false)

Module-specific filters documented per endpoint.

---

## Endpoints

### Authentication

#### POST /auth/login
User login to obtain JWT token.

**Request:**
```json
{
  "email": "superadmin@gims.gov",
  "password": "admin123"
}
```

**Response (200):**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "username": "superadmin",
      "email": "superadmin@gims.gov",
      "full_name": "Super Administrator",
      "role_id": 1,
      "role_name": "SUPER_ADMIN",
      "is_active": true,
      "created_at": "2024-01-15T10:30:00Z"
    }
  }
}
```

#### POST /auth/logout
User logout (logs activity).

**Headers:** `Authorization: Bearer <token>`

**Response (200):**
```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

#### GET /auth/me
Get current authenticated user profile.

**Headers:** `Authorization: Bearer <token>`

**Response (200):**
```json
{
  "success": true,
  "message": "Current user retrieved",
  "data": {
    "id": 1,
    "username": "superadmin",
    "email": "superadmin@gims.gov",
    "full_name": "Super Administrator",
    "role_id": 1,
    "role_name": "SUPER_ADMIN",
    "is_active": true,
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

#### POST /auth/change-password
Change current user's password.

**Headers:** `Authorization: Bearer <token>`

**Request:**
```json
{
  "current_password": "admin123",
  "new_password": "newSecurePass123",
  "confirm_password": "newSecurePass123"
}
```

**Response (200):**
```json
{
  "success": true,
  "message": "Password changed successfully"
}
```

---

### Users

*Permissions required: `user:read`, `user:create`, `user:update`, `user:delete`, `user:manage_status`, `user:manage_roles`*

#### GET /users
List users with pagination, search, and filters.

**Query Parameters:**
- `page`, `limit`, `search`, `sort_by`, `sort_desc`
- `role_id` - Filter by role
- `is_active` - Filter by status (true/false)

**Response (200):**
```json
{
  "success": true,
  "message": "Users retrieved successfully",
  "data": [
    {
      "id": 1,
      "username": "superadmin",
      "email": "superadmin@gims.gov",
      "full_name": "Super Administrator",
      "role_id": 1,
      "role_name": "SUPER_ADMIN",
      "is_active": true,
      "last_login": "2024-01-15T10:30:00Z",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z",
      "employee": {
        "id": 1,
        "employee_id": "EMP001",
        "full_name": "Super Administrator",
        "job_title": "System Administrator",
        "department": "IT Department"
      }
    }
  ],
  "meta": { "page": 1, "limit": 10, "total": 1 }
}
```

#### POST /users
Create a new user.

**Request:**
```json
{
  "username": "jdoe",
  "email": "jdoe@gims.gov",
  "password": "securePass123",
  "full_name": "John Doe",
  "role_id": 4,
  "employee_id": 5
}
```

**Response (201):**
```json
{
  "success": true,
  "message": "User created successfully",
  "data": { ...user object... }
}
```

#### GET /users/:id
Get user by ID.

**Response (200):**
```json
{
  "success": true,
  "message": "User retrieved successfully",
  "data": { ...user object... }
}
```

#### PUT /users/:id
Update user (partial update supported).

**Request:**
```json
{
  "full_name": "John Doe Jr.",
  "role_id": 3,
  "is_active": true
}
```

**Response (200):**
```json
{
  "success": true,
  "message": "User updated successfully",
  "data": { ...updated user... }
}
```

#### PATCH /users/:id/status
Update user activation status.

**Request:**
```json
{
  "is_active": false
}
```

**Response (200):**
```json
{
  "success": true,
  "message": "User status updated successfully",
  "data": { ...user object... }
}
```

#### DELETE /users/:id
Delete user (soft delete).

**Response (200):**
```json
{
  "success": true,
  "message": "User deleted successfully"
}
```

#### GET /users/roles
Get all roles (for user creation/editing).

**Response (200):**
```json
{
  "success": true,
  "message": "Roles retrieved successfully",
  "data": [
    { "id": 1, "name": "SUPER_ADMIN", "description": "...", "permissions": [...] }
  ]
}
```

#### GET /users/permissions
Get all permissions grouped by category.

**Response (200):**
```json
{
  "success": true,
  "message": "Permissions retrieved successfully",
  "data": [
    { "id": 1, "name": "user:create", "description": "Create users", "category": "user" }
  ]
}
```

#### PUT /roles/:id/permissions
Assign permissions to a role.

**Request:**
```json
{
  "permission_ids": [1, 2, 3, 4, 5]
}
```

**Response (200):**
```json
{
  "success": true,
  "message": "Role permissions updated successfully"
}
```

---

### Departments

*Permissions required: `department:read`, `department:create`, `department:update`, `department:delete`, `department:manage_head`*

#### GET /departments
List departments with pagination, search, and filters.

**Query Parameters:**
- `page`, `limit`, `search`, `sort_by`, `sort_desc`
- `status` - Filter by status (active/inactive)

**Response (200):**
```json
{
  "success": true,
  "message": "Departments retrieved successfully",
  "data": [
    {
      "id": 1,
      "name": "IT Department",
      "code": "IT",
      "description": "Information Technology Department",
      "head_id": 1,
      "head": {
        "id": 1,
        "employee_id": "EMP001",
        "full_name": "John Doe",
        "job_title": "IT Manager"
      },
      "status": "active",
      "employee_count": 15,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "meta": { "page": 1, "limit": 10, "total": 5 }
}
```

#### GET /departments/simple
Get simple department list (for dropdowns).

**Response (200):**
```json
{
  "success": true,
  "message": "Departments retrieved successfully",
  "data": [
    { "id": 1, "name": "IT Department", "code": "IT" }
  ]
}
```

#### POST /departments
Create a new department.

**Request:**
```json
{
  "name": "Finance Department",
  "code": "FIN",
  "description": "Financial operations",
  "head_id": 2,
  "status": "active"
}
```

**Response (201):**
```json
{
  "success": true,
  "message": "Department created successfully",
  "data": { ...department object... }
}
```

#### GET /departments/:id
Get department by ID.

#### PUT /departments/:id
Update department.

**Request:**
```json
{
  "name": "Finance & Accounting",
  "head_id": 3,
  "status": "active"
}
```

#### DELETE /departments/:id
Delete department (fails if employees exist).

---

### Employees

*Permissions required: `employee:read`, `employee:create`, `employee:update`, `employee:delete`, `employee:manage_status`*

#### GET /employees
List employees with pagination, search, and filters.

**Query Parameters:**
- `page`, `limit`, `search`, `sort_by`, `sort_desc`
- `department_id` - Filter by department
- `status` - Filter by status (active/inactive/archived)
- `employment_type` - Filter by employment type

**Response (200):**
```json
{
  "success": true,
  "message": "Employees retrieved successfully",
  "data": [
    {
      "id": 1,
      "employee_id": "EMP001",
      "full_name": "John Doe",
      "email": "jdoe@gims.gov",
      "phone": "+1234567890",
      "gender": "male",
      "address": "123 Main St",
      "job_title": "IT Manager",
      "department_id": 1,
      "department": { "id": 1, "name": "IT Department", "code": "IT" },
      "employment_type": "full_time",
      "employment_date": "2023-01-15T00:00:00Z",
      "status": "active",
      "user_id": 1,
      "user": { "id": 1, "username": "jdoe", "email": "jdoe@gims.gov", "role_name": "ADMIN" },
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "meta": { "page": 1, "limit": 10, "total": 50 }
}
```

#### GET /employees/statistics
Get employee statistics for dashboard/reports.

**Response (200):**
```json
{
  "success": true,
  "message": "Statistics retrieved successfully",
  "data": {
    "total": 150,
    "by_status": { "active": 130, "inactive": 15, "archived": 5 },
    "by_department": [
      { "id": 1, "name": "IT Department", "code": "IT", "count": 25 },
      { "id": 2, "name": "HR Department", "code": "HR", "count": 15 }
    ]
  }
}
```

#### GET /employees/department/:id
Get employees in a specific department.

#### POST /employees
Create a new employee.

**Request:**
```json
{
  "employee_id": "EMP002",
  "full_name": "Jane Smith",
  "email": "jsmith@gims.gov",
  "phone": "+1234567891",
  "gender": "female",
  "address": "456 Oak Ave",
  "job_title": "Software Engineer",
  "department_id": 1,
  "employment_type": "full_time",
  "employment_date": "2024-01-15",
  "status": "active",
  "user_id": 2
}
```

#### GET /employees/:id
Get employee by ID.

#### PUT /employees/:id
Update employee.

#### PATCH /employees/:id/status
Update employee status.

**Request:**
```json
{
  "status": "inactive"
}
```

#### DELETE /employees/:id
Delete employee.

---

### Records

*Permissions required: `record:read`, `record:create`, `record:update`, `record:delete`, `record:archive`*

#### GET /records
List records with pagination, search, and filters.

**Query Parameters:**
- `page`, `limit`, `search`, `sort_by`, `sort_desc`
- `department_id` - Filter by department
- `status` - Filter by status (draft/submitted/approved/rejected/archived)
- `category` - Filter by category

#### POST /records
Create a new record.

**Request:**
```json
{
  "title": "Annual Budget Report",
  "reference_no": "FIN-2024-001",
  "category": "Financial",
  "description": "Annual budget allocation for FY2024",
  "department_id": 2,
  "record_date": "2024-01-15",
  "status": "draft"
}
```

#### GET /records/:id
Get record by ID.

#### PUT /records/:id
Update record.

#### DELETE /records/:id
Delete record.

---

### Dashboard

*Permissions required: `dashboard:view`*

#### GET /dashboard/summary
Get dashboard summary statistics.

**Response (200):**
```json
{
  "success": true,
  "message": "Dashboard summary retrieved successfully",
  "data": {
    "total_users": 25,
    "total_employees": 150,
    "total_departments": 8,
    "total_records": 320,
    "active_employees": 130,
    "inactive_employees": 20
  }
}
```

#### GET /dashboard/employee-statistics
Get employee statistics for charts.

**Response (200):**
```json
{
  "success": true,
  "message": "Employee statistics retrieved successfully",
  "data": {
    "by_department": [
      { "id": 1, "name": "IT Department", "code": "IT", "count": 25 }
    ],
    "by_status": { "active": 130, "inactive": 15, "archived": 5 }
  }
}
```

#### GET /dashboard/recent-activities
Get recent activity logs for dashboard.

**Query Parameters:**
- `limit` (default: 10)

**Response (200):**
```json
{
  "success": true,
  "message": "Recent activities retrieved successfully",
  "data": [
    {
      "id": 1,
      "user_id": 1,
      "user": { "id": 1, "username": "admin", "full_name": "Admin User", "role": {...} },
      "action": "CREATE",
      "entity_type": "employee",
      "entity_id": 5,
      "description": "Created employee: Jane Smith",
      "ip_address": "192.168.1.100",
      "user_agent": "Mozilla/5.0...",
      "created_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

---

### Activity Logs

*Permissions required: `activity_log:read`*

#### GET /activity-logs
List activity logs with pagination, search, and filters.

**Query Parameters:**
- `page`, `limit`, `search`
- `action` - Filter by action type
- `entity_type` - Filter by entity type

**Response (200):**
```json
{
  "success": true,
  "message": "Activity logs retrieved successfully",
  "data": [
    {
      "id": 1,
      "user_id": 1,
      "user": { "id": 1, "username": "admin", "full_name": "Admin User", "role": {...} },
      "action": "CREATE",
      "entity_type": "employee",
      "entity_id": 5,
      "description": "Created employee: Jane Smith",
      "ip_address": "192.168.1.100",
      "user_agent": "Mozilla/5.0...",
      "created_at": "2024-01-15T10:30:00Z"
    }
  ],
  "meta": { "page": 1, "limit": 15, "total": 1250 }
}
```

---

## Error Responses

### 400 Bad Request
```json
{
  "success": false,
  "message": "Invalid request",
  "error": "Invalid user ID"
}
```

### 401 Unauthorized
```json
{
  "success": false,
  "message": "Invalid or expired token"
}
```

### 403 Forbidden
```json
{
  "success": false,
  "message": "Insufficient permissions"
}
```

### 404 Not Found
```json
{
  "success": false,
  "message": "User not found"
}
```

### 409 Conflict
```json
{
  "success": false,
  "message": "Email already exists"
}
```

### 422 Unprocessable Entity
```json
{
  "success": false,
  "message": "Validation failed",
  "data": {
    "email": "invalid email format",
    "password": "password must be at least 6 characters"
  }
}
```

### 500 Internal Server Error
```json
{
  "success": false,
  "message": "Failed to retrieve users",
  "error": "database connection failed"
}
```

---

## Permission Matrix

| Endpoint | SUPER_ADMIN | ADMIN | DEPT_HEAD | OFFICER |
|----------|-------------|-------|-----------|---------|
| GET /users | ✓ | ✓ | ✗ | ✗ |
| POST /users | ✓ | ✗ | ✗ | ✗ |
| PUT /users/:id | ✓ | ✓ | ✗ | ✗ |
| PATCH /users/:id/status | ✓ | ✓ | ✗ | ✗ |
| DELETE /users/:id | ✓ | ✗ | ✗ | ✗ |
| GET /departments | ✓ | ✓ | ✓ | ✗ |
| POST /departments | ✓ | ✓ | ✗ | ✗ |
| PUT /departments/:id | ✓ | ✓ | ✗ | ✗ |
| DELETE /departments/:id | ✓ | ✓ | ✗ | ✗ |
| GET /employees | ✓ | ✓ | ✓ | ✓ |
| POST /employees | ✓ | ✓ | ✗ | ✗ |
| PUT /employees/:id | ✓ | ✓ | ✓ | ✗ |
| PATCH /employees/:id/status | ✓ | ✓ | ✓ | ✗ |
| DELETE /employees/:id | ✓ | ✓ | ✗ | ✗ |
| GET /records | ✓ | ✓ | ✓ | ✓ |
| POST /records | ✓ | ✓ | ✓ | ✗ |
| PUT /records/:id | ✓ | ✓ | ✓ | ✗ |
| DELETE /records/:id | ✓ | ✓ | ✗ | ✗ |
| GET /dashboard/* | ✓ | ✓ | ✓ | ✓ |
| GET /activity-logs | ✓ | ✓ | ✗ | ✗ |
| PUT /roles/:id/permissions | ✓ | ✗ | ✗ | ✗ |

---

## Rate Limiting

Recommended production configuration:
- Auth endpoints: 10 requests/minute per IP
- API endpoints: 100 requests/minute per user
- Dashboard endpoints: 30 requests/minute per user

---

## API Versioning

Current version: `v1`
Version is included in URL path: `/api/v1/`

Future versions will use `/api/v2/` etc.