# Government Institutional Management System (GIMS)

## Project Overview

The Government Institutional Management System (GIMS) is a comprehensive web-based platform designed to enable government institutions, ministries, departments, and agencies to manage their administrative operations efficiently. The system provides centralized management of employees, departments, system users, administrative records, roles, permissions, and institutional activities with secure authentication and role-based access control.

## Problem Statement

Government institutions face challenges in managing administrative data across multiple disconnected systems. Manual processes lead to inefficiencies, data inconsistencies, lack of audit trails, and difficulty in generating accurate reports. There is a need for a unified, secure, and scalable platform that can handle the complex organizational structures of government institutions while maintaining data integrity and providing comprehensive audit capabilities.

## Objectives

1. **Centralized Data Management**: Provide a single platform for managing all institutional data including employees, departments, users, and administrative records.
2. **Secure Access Control**: Implement robust authentication (JWT) and authorization (RBAC) with granular permissions.
3. **Audit Trail**: Maintain comprehensive activity logs for all administrative actions.
4. **Reporting & Analytics**: Enable real-time dashboards and reports for informed decision-making.
5. **Data Integrity**: Ensure database normalization, referential integrity, and constraint enforcement.
6. **Scalability**: Design the system to accommodate different government institutions with configurable structures.
7. **Backup & Recovery**: Provide reliable database backup and restoration procedures.

## Functional Requirements

### Authentication & Account Management
- User login with email/password
- Secure password hashing (bcrypt)
- JWT access token authentication
- Token expiration and validation
- Password change functionality
- Account activation/deactivation
- Session management

### User & Role Management
- Four predefined roles: SUPER_ADMIN, ADMIN, DEPARTMENT_HEAD, OFFICER
- Role-based permissions system
- User CRUD operations
- Role assignment and management
- User status management
- Search and filtering capabilities

### Employee Management
- Employee registration with comprehensive details
- Employee listing with pagination, search, and filters
- Employee profile viewing and updating
- Employment status management
- Department and job title assignment
- Employee statistics and reporting

### Department Management
- Department creation with unique codes
- Department head assignment
- Department listing and management
- Employee count per department
- Status management

### Administrative Records Management
- Record registration with reference numbers
- Category-based organization
- Department association
- Status workflow (draft, submitted, approved, rejected, archived)
- Search and filtering

### Activity Logging
- Automatic logging of all administrative actions
- User, action, entity type, entity ID tracking
- Timestamp and IP address recording
- Append-only audit trail
- Search and filter capabilities

### Dashboard & Reporting
- Real-time summary statistics
- Employee distribution charts (by department, status)
- Recent activity feed
- Quick action shortcuts
- Export capabilities

## Non-Functional Requirements

### Security
- bcrypt password hashing (cost factor 10)
- JWT with HS256 signing
- Token expiration (configurable, default 24 hours)
- Role-based access control on all endpoints
- Input validation and sanitization
- SQL injection prevention via parameterized queries
- CORS configuration
- Secure environment variable management
- No sensitive data in logs or responses

### Performance
- Database connection pooling
- Indexed database columns for frequent queries
- Pagination for large datasets
- Efficient database queries with GORM
- Frontend code splitting and lazy loading

### Usability
- Responsive design (desktop, tablet, mobile)
- Accessible UI (WCAG 2.1 AA compliance)
- Intuitive navigation and workflows
- Consistent design system
- Loading states and error handling
- Confirmation dialogs for destructive actions

### Reliability
- Database transactions for critical operations
- Soft deletes for data recovery
- Comprehensive error handling
- Health check endpoint
- Backup and restoration procedures

### Maintainability
- Clean architecture with separation of concerns
- Modular code organization
- Consistent coding standards
- Comprehensive documentation
- Type-safe API contracts

## User Roles

| Role | Description | Key Permissions |
|------|-------------|-----------------|
| SUPER_ADMIN | Full system access | All permissions including user/role management |
| ADMIN | Administrative management | User management, employee/department/record CRUD, reports |
| DEPARTMENT_HEAD | Department-level management | Employee management (own dept), records, reports |
| OFFICER | Read-only operational access | View employees, records, dashboard |

## System Constraints

1. **Technology Stack**: Must use React.js, Go/Gin, PostgreSQL, Tailwind CSS
2. **Database**: PostgreSQL 14+ with GORM ORM
3. **Authentication**: JWT with bcrypt password hashing
4. **Deployment**: Container-ready, environment-configurable
5. **Browser Support**: Modern browsers (last 2 versions)
6. **Data Residency**: On-premise deployment capability