# Database Schema

## Overview

The GIMS database uses PostgreSQL with a normalized relational schema. All tables include soft deletion support, automatic timestamps, and appropriate indexes for query performance.

## Entity Relationship Diagram

```mermaid
erDiagram
    ROLE ||--o{ USER : "has many"
    ROLE }|--o{ ROLE_PERMISSION : "has many"
    PERMISSION }|--o{ ROLE_PERMISSION : "has many"
    USER ||--o| EMPLOYEE : "optionally linked"
    DEPARTMENT ||--o{ EMPLOYEE : "has many"
    DEPARTMENT ||--o| EMPLOYEE : "head (optional)"
    DEPARTMENT ||--o{ RECORD : "has many"
    USER ||--o{ RECORD : "created by"
    USER ||--o{ ACTIVITY_LOG : "generates"
    
    ROLE {
        uint id PK
        string name UK
        string description
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
    }
    
    PERMISSION {
        uint id PK
        string name UK
        string description
        string category
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
    }
    
    ROLE_PERMISSION {
        uint role_id PK,FK
        uint permission_id PK,FK
        timestamp created_at
        timestamp deleted_at
    }
    
    USER {
        uint id PK
        string username UK
        string email UK
        string password
        string full_name
        uint role_id FK
        boolean is_active
        timestamp last_login
        uint employee_id FK
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
    }
    
    EMPLOYEE {
        uint id PK
        string employee_id UK
        string full_name
        string email UK
        string phone
        string gender
        string address
        string job_title
        uint department_id FK
        string employment_type
        timestamp employment_date
        string status
        uint user_id FK
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
    }
    
    DEPARTMENT {
        uint id PK
        string name
        string code UK
        string description
        uint head_id FK
        string status
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
    }
    
    RECORD {
        uint id PK
        string title
        string reference_no UK
        string category
        string description
        uint department_id FK
        uint created_by_id FK
        timestamp record_date
        string status
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
    }
    
    ACTIVITY_LOG {
        uint id PK
        uint user_id FK
        string action
        string entity_type
        uint entity_id
        string description
        string ip_address
        string user_agent
        timestamp created_at
        timestamp deleted_at
    }
```

## Table Definitions

### 1. roles

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| name | VARCHAR(50) | UNIQUE, NOT NULL | Role name (SUPER_ADMIN, ADMIN, DEPARTMENT_HEAD, OFFICER) |
| description | VARCHAR(255) | | Role description |
| created_at | TIMESTAMP | NOT NULL | Record creation timestamp |
| updated_at | TIMESTAMP | NOT NULL | Last update timestamp |
| deleted_at | TIMESTAMP | | Soft delete timestamp |

**Indexes**: Primary key on `id`, Unique index on `name`

### 2. permissions

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| name | VARCHAR(100) | UNIQUE, NOT NULL | Permission name (e.g., user:create) |
| description | VARCHAR(255) | | Permission description |
| category | VARCHAR(50) | | Permission category for grouping |
| created_at | TIMESTAMP | NOT NULL | Record creation timestamp |
| updated_at | TIMESTAMP | NOT NULL | Last update timestamp |
| deleted_at | TIMESTAMP | | Soft delete timestamp |

**Indexes**: Primary key on `id`, Unique index on `name`

### 3. role_permissions

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| role_id | INTEGER | PRIMARY KEY, FK → roles.id | Role reference |
| permission_id | INTEGER | PRIMARY KEY, FK → permissions.id | Permission reference |
| created_at | TIMESTAMP | NOT NULL | Association creation timestamp |
| deleted_at | TIMESTAMP | | Soft delete timestamp |

**Indexes**: Composite primary key on (role_id, permission_id), Foreign keys to roles and permissions

### 4. users

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| username | VARCHAR(50) | UNIQUE, NOT NULL | Unique username |
| email | VARCHAR(100) | UNIQUE, NOT NULL | Unique email address |
| password | VARCHAR(255) | NOT NULL | Bcrypt hashed password |
| full_name | VARCHAR(100) | NOT NULL | User's full name |
| role_id | INTEGER | NOT NULL, FK → roles.id, DEFAULT 4 | Assigned role |
| is_active | BOOLEAN | DEFAULT true | Account status |
| last_login | TIMESTAMP | | Last successful login |
| employee_id | INTEGER | FK → employees.id, UNIQUE | Linked employee (optional) |
| created_at | TIMESTAMP | NOT NULL | Record creation timestamp |
| updated_at | TIMESTAMP | NOT NULL | Last update timestamp |
| deleted_at | TIMESTAMP | | Soft delete timestamp |

**Indexes**: Primary key on `id`, Unique indexes on `username`, `email`, `employee_id`, Foreign key on `role_id`, Index on `deleted_at`

### 5. departments

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| name | VARCHAR(100) | NOT NULL | Department name |
| code | VARCHAR(20) | UNIQUE, NOT NULL | Unique department code |
| description | VARCHAR(500) | | Department description |
| head_id | INTEGER | FK → employees.id | Department head employee |
| status | VARCHAR(20) | DEFAULT 'active' | Department status (active/inactive) |
| created_at | TIMESTAMP | NOT NULL | Record creation timestamp |
| updated_at | TIMESTAMP | NOT NULL | Last update timestamp |
| deleted_at | TIMESTAMP | | Soft delete timestamp |

**Indexes**: Primary key on `id`, Unique index on `code`, Foreign key on `head_id`, Index on `deleted_at`

### 6. employees

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| employee_id | VARCHAR(50) | UNIQUE, NOT NULL | Unique employee identifier |
| full_name | VARCHAR(100) | NOT NULL | Employee full name |
| email | VARCHAR(100) | UNIQUE | Employee email (optional) |
| phone | VARCHAR(20) | | Phone number |
| gender | VARCHAR(10) | | Gender (male/female/other) |
| address | VARCHAR(500) | | Physical address |
| job_title | VARCHAR(100) | | Job title/position |
| department_id | INTEGER | NOT NULL, FK → departments.id | Assigned department |
| employment_type | VARCHAR(20) | DEFAULT 'full_time' | Employment type |
| employment_date | TIMESTAMP | | Employment start date |
| status | VARCHAR(20) | DEFAULT 'active' | Employment status |
| user_id | INTEGER | FK → users.id, UNIQUE | Linked system user (optional) |
| created_at | TIMESTAMP | NOT NULL | Record creation timestamp |
| updated_at | TIMESTAMP | NOT NULL | Last update timestamp |
| deleted_at | TIMESTAMP | | Soft delete timestamp |

**Indexes**: Primary key on `id`, Unique indexes on `employee_id`, `email`, `user_id`, Foreign key on `department_id`, Index on `deleted_at`

### 7. records

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| title | VARCHAR(200) | NOT NULL | Record title |
| reference_no | VARCHAR(50) | UNIQUE, NOT NULL | Unique reference number |
| category | VARCHAR(50) | | Record category |
| description | VARCHAR(1000) | | Detailed description |
| department_id | INTEGER | NOT NULL, FK → departments.id | Owning department |
| created_by_id | INTEGER | NOT NULL, FK → users.id | Creator user |
| record_date | TIMESTAMP | | Record date |
| status | VARCHAR(20) | DEFAULT 'draft' | Record status |
| created_at | TIMESTAMP | NOT NULL | Record creation timestamp |
| updated_at | TIMESTAMP | NOT NULL | Last update timestamp |
| deleted_at | TIMESTAMP | | Soft delete timestamp |

**Indexes**: Primary key on `id`, Unique index on `reference_no`, Foreign keys on `department_id`, `created_by_id`, Index on `deleted_at`

### 8. activity_logs

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| user_id | INTEGER | NOT NULL, FK → users.id | Acting user |
| action | VARCHAR(50) | NOT NULL | Action performed |
| entity_type | VARCHAR(50) | NOT NULL | Type of entity affected |
| entity_id | INTEGER | | ID of affected entity |
| description | VARCHAR(500) | | Human-readable description |
| ip_address | VARCHAR(45) | | Client IP address |
| user_agent | VARCHAR(500) | | Client user agent |
| created_at | TIMESTAMP | NOT NULL | Log timestamp |
| deleted_at | TIMESTAMP | | Soft delete timestamp |

**Indexes**: Primary key on `id`, Indexes on `user_id`, `action`, `entity_type`, `created_at`, Foreign key on `user_id`, Index on `deleted_at`

## Constraints Summary

### Primary Keys
- All tables have `id` as primary key (SERIAL/BIGSERIAL)

### Unique Constraints
- `roles.name`
- `permissions.name`
- `users.username`, `users.email`, `users.employee_id`
- `departments.code`
- `employees.employee_id`, `employees.email`, `employees.user_id`
- `records.reference_no`
- `role_permissions` composite (role_id, permission_id)

### Foreign Keys
- `users.role_id` → `roles.id` (ON DELETE RESTRICT)
- `users.employee_id` → `employees.id` (ON DELETE SET NULL)
- `role_permissions.role_id` → `roles.id` (ON DELETE CASCADE)
- `role_permissions.permission_id` → `permissions.id` (ON DELETE CASCADE)
- `departments.head_id` → `employees.id` (ON DELETE SET NULL)
- `employees.department_id` → `departments.id` (ON DELETE RESTRICT)
- `employees.user_id` → `users.id` (ON DELETE SET NULL)
- `records.department_id` → `departments.id` (ON DELETE RESTRICT)
- `records.created_by_id` → `users.id` (ON DELETE RESTRICT)
- `activity_logs.user_id` → `users.id` (ON DELETE RESTRICT)

### Check Constraints (Application-Level)
- `users.is_active` ∈ {true, false}
- `departments.status` ∈ {'active', 'inactive'}
- `employees.gender` ∈ {'male', 'female', 'other'}
- `employees.employment_type` ∈ {'full_time', 'part_time', 'contract', 'temporary', 'internship'}
- `employees.status` ∈ {'active', 'inactive', 'archived'}
- `records.status` ∈ {'draft', 'submitted', 'approved', 'rejected', 'archived'}
- `activity_logs.action` ∈ predefined action list

## Indexes

| Table | Index | Columns | Type |
|-------|-------|---------|------|
| users | idx_users_email | email | UNIQUE |
| users | idx_users_username | username | UNIQUE |
| users | idx_users_role_id | role_id | BTREE |
| users | idx_users_employee_id | employee_id | UNIQUE |
| users | idx_users_deleted_at | deleted_at | BTREE |
| departments | idx_departments_code | code | UNIQUE |
| departments | idx_departments_head_id | head_id | BTREE |
| departments | idx_departments_deleted_at | deleted_at | BTREE |
| employees | idx_employees_employee_id | employee_id | UNIQUE |
| employees | idx_employees_email | email | UNIQUE |
| employees | idx_employees_department_id | department_id | BTREE |
| employees | idx_employees_user_id | user_id | UNIQUE |
| employees | idx_employees_status | status | BTREE |
| employees | idx_employees_deleted_at | deleted_at | BTREE |
| records | idx_records_reference_no | reference_no | UNIQUE |
| records | idx_records_department_id | department_id | BTREE |
| records | idx_records_created_by_id | created_by_id | BTREE |
| records | idx_records_status | status | BTREE |
| records | idx_records_deleted_at | deleted_at | BTREE |
| activity_logs | idx_activity_logs_user_id | user_id | BTREE |
| activity_logs | idx_activity_logs_action | action | BTREE |
| activity_logs | idx_activity_logs_entity | entity_type, entity_id | BTREE |
| activity_logs | idx_activity_logs_created_at | created_at | BTREE |
| activity_logs | idx_activity_logs_deleted_at | deleted_at | BTREE |

## Default Data (Seeded on Migration)

### Roles
| id | name | description |
|----|------|-------------|
| 1 | SUPER_ADMIN | Super Administrator with full access |
| 2 | ADMIN | Administrator with management access |
| 3 | DEPARTMENT_HEAD | Department Head with department-level access |
| 4 | OFFICER | Officer with limited read access |

### Permissions (21 total)
**User Category (6)**: user:create, user:read, user:update, user:delete, user:manage_roles, user:manage_status
**Employee Category (5)**: employee:create, employee:read, employee:update, employee:delete, employee:manage_status
**Department Category (5)**: department:create, department:read, department:update, department:delete, department:manage_head
**Record Category (5)**: record:create, record:read, record:update, record:delete, record:archive
**Activity Log (1)**: activity_log:read
**Dashboard (1)**: dashboard:view
**Report (1)**: report:view

### Role-Permission Assignments
- **SUPER_ADMIN**: All 21 permissions
- **ADMIN**: 16 permissions (excludes user:create, user:delete, user:manage_roles, department:create, department:delete, department:manage_head)
- **DEPARTMENT_HEAD**: 7 permissions (employee:read, employee:update, department:read, record:create, record:read, record:update, dashboard:view)
- **OFFICER**: 3 permissions (employee:read, record:read, dashboard:view)

### Default User
| username | email | password | full_name | role_id |
|----------|-------|----------|-----------|---------|
| superadmin | superadmin@gims.gov | admin123 (hashed) | Super Administrator | 1 (SUPER_ADMIN) |

## Migration Strategy

The application uses GORM's `AutoMigrate` for development. For production, explicit migration files should be used:

```bash
# Development - AutoMigrate on startup
go run main.go

# Production - Use migration tool (golang-migrate)
migrate -path ./migrations -database "postgres://..." up
```

## Backup Considerations

All tables support soft deletion via `deleted_at` column. For backup purposes:

1. **Full Backup**: Include all tables with soft-deleted records
2. **Incremental Backup**: Use `created_at`/`updated_at` for changed records
3. **Point-in-Time Recovery**: PostgreSQL WAL archiving recommended
4. **Audit Integrity**: `activity_logs` table is append-only for compliance