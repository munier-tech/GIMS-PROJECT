# User Manual

## Table of Contents
1. [Getting Started](#getting-started)
2. [Login](#login)
3. [Dashboard](#dashboard)
4. [User Management](#user-management)
5. [Role & Permission Management](#role--permission-management)
6. [Employee Management](#employee-management)
7. [Department Management](#department-management)
8. [Administrative Records](#administrative-records)
9. [Activity Logs](#activity-logs)
10. [Reports](#reports)
11. [Profile & Password](#profile--password)
12. [Role-Specific Instructions](#role-specific-instructions)

---

## Getting Started

### System Requirements
- Modern web browser (Chrome, Firefox, Safari, Edge - latest 2 versions)
- Internet connection for cloud deployment, or local network access for on-premise
- Screen resolution: 1366x768 minimum (responsive down to 320px)

### Accessing the System
1. Open your web browser
2. Navigate to the GIMS URL (e.g., `http://localhost:5173` or your organization's domain)
3. You will be redirected to the login page if not authenticated

---

## Login

### Login Page
The login page is the entry point to the system.

**Fields:**
- **Email**: Your registered email address
- **Password**: Your account password

**Actions:**
- Click **"Sign In"** to authenticate
- Demo credentials: `superadmin@gims.gov` / `admin123`

### After Successful Login
- You will be redirected to the Dashboard
- A JWT token is stored in your browser for session management
- Your role determines which menu items are visible

### Session Management
- Sessions expire after 24 hours (configurable)
- You will be automatically logged out and redirected to login
- Use "Change Password" in Profile to update credentials

---

## Dashboard

The Dashboard provides an overview of institutional statistics and recent activity.

### Summary Cards
- **Total Employees**: Count of all employees
- **Total Departments**: Count of all departments
- **Total Users**: Count of all system users
- **Total Records**: Count of all administrative records
- **Active Employees**: Currently active employees
- **Inactive Employees**: Inactive/archived employees

### Charts
- **Employees by Department**: Bar chart showing employee distribution
- **Employee Status Distribution**: Pie chart of active/inactive/archived

### Recent Activities
- Shows the 10 most recent system activities
- Displays user, action, entity type, and timestamp
- Click to navigate to relevant module (future enhancement)

### Quick Actions
- **Add Employee**: Navigate to employee creation
- **Add Department**: Navigate to department creation
- **Create Record**: Navigate to record creation
- **Manage Users**: Navigate to user management

---

## User Management

Access: **SUPER_ADMIN**, **ADMIN** roles only

### User List
Displays all system users with:
- Name, username, email
- Role badge
- Status (Active/Inactive)
- Last login timestamp
- Actions: Edit, Activate/Deactivate, Delete

### Creating a User
1. Click **"Add User"** button
2. Fill in required fields:
   - **Username** (unique, 3-50 characters)
   - **Email** (unique, valid format)
   - **Password** (minimum 6 characters)
   - **Full Name**
   - **Role** (dropdown)
   - **Employee** (optional, link to employee record)
3. Click **"Create User"**

### Editing a User
1. Click **Edit** icon on user row
2. Modify fields (password optional - leave blank to keep current)
3. Click **"Update User"**

### Changing User Status
- Click **Activate/Deactivate** toggle icon
- Confirm action
- Users cannot deactivate their own account

### Deleting a User
1. Click **Delete** icon
2. Confirm deletion (soft delete - retains audit trail)
3. Cannot delete own account

---

## Role & Permission Management

Access: **SUPER_ADMIN** role only

### Viewing Roles
Navigate to **Users → Roles & Permissions** to see all roles with their permissions.

### Managing Role Permissions
1. Click on a role to view its permissions
2. Permissions are grouped by category (User, Employee, Department, Record, Activity Log, Dashboard, Report)
3. Check/uncheck permissions
4. Click **"Save Permissions"**

### Default Roles & Permissions

| Permission | SUPER_ADMIN | ADMIN | DEPT_HEAD | OFFICER |
|------------|-------------|-------|-----------|---------|
| user:create | ✓ | ✗ | ✗ | ✗ |
| user:read | ✓ | ✓ | ✗ | ✗ |
| user:update | ✓ | ✓ | ✗ | ✗ |
| user:delete | ✓ | ✗ | ✗ | ✗ |
| user:manage_roles | ✓ | ✗ | ✗ | ✗ |
| employee:create | ✓ | ✓ | ✗ | ✗ |
| employee:read | ✓ | ✓ | ✓ | ✓ |
| employee:update | ✓ | ✓ | ✓ | ✗ |
| employee:delete | ✓ | ✓ | ✗ | ✗ |
| department:create | ✓ | ✓ | ✗ | ✗ |
| department:read | ✓ | ✓ | ✓ | ✗ |
| department:update | ✓ | ✓ | ✗ | ✗ |
| department:delete | ✓ | ✓ | ✗ | ✗ |
| record:create | ✓ | ✓ | ✓ | ✗ |
| record:read | ✓ | ✓ | ✓ | ✓ |
| record:update | ✓ | ✓ | ✓ | ✗ |
| record:delete | ✓ | ✓ | ✗ | ✗ |
| dashboard:view | ✓ | ✓ | ✓ | ✓ |

---

## Employee Management

Access: All roles (varying permissions)

### Employee List
Displays all employees with:
- Employee ID, Name, Email
- Department, Job Title
- Employment Type, Status
- Actions: Edit, Activate/Deactivate, Delete

**Filters:**
- Search by name, ID, email, job title
- Department filter
- Status filter (Active/Inactive/Archived)
- Employment Type filter

### Creating an Employee
1. Click **"Add Employee"**
2. Fill in fields:
   - **Employee ID** (unique, e.g., EMP001)
   - **Full Name**
   - **Email** (optional, unique if provided)
   - **Phone** (optional)
   - **Gender** (Male/Female/Other)
   - **Address** (optional)
   - **Job Title** (optional)
   - **Department** (required)
   - **Employment Type** (Full Time/Part Time/Contract/Temporary/Internship)
   - **Employment Date** (optional)
   - **Status** (Active/Inactive/Archived)
   - **User Account** (optional, link to system user)
3. Click **"Create Employee"**

### Editing an Employee
1. Click **Edit** icon
2. Modify any fields
3. Click **"Update Employee"**

### Changing Employee Status
- Use status dropdown in edit modal, or
- Click **Activate/Deactivate** toggle in list
- Statuses: Active, Inactive, Archived

### Department-Specific View
Department Heads see only employees in their department.

---

## Department Management

Access: **SUPER_ADMIN**, **ADMIN**, **DEPARTMENT_HEAD** (read-only)

### Department List
Displays all departments with:
- Name, Code, Description
- Department Head (if assigned)
- Employee Count
- Status
- Actions: Edit, Delete

### Creating a Department
1. Click **"Add Department"**
2. Fill in fields:
   - **Name** (e.g., "Information Technology")
   - **Code** (unique, short, e.g., "IT")
   - **Description** (optional)
   - **Department Head** (optional, select from employees)
   - **Status** (Active/Inactive)
3. Click **"Create Department"**

### Editing a Department
1. Click **Edit** icon
2. Modify fields
3. Changing head automatically updates employee's department
4. Click **"Update Department"**

### Deleting a Department
- Only possible if no employees assigned
- Click **Delete** icon and confirm

---

## Administrative Records

Access: **SUPER_ADMIN**, **ADMIN**, **DEPARTMENT_HEAD** (create/read/update), **OFFICER** (read-only)

### Record List
Displays all records with:
- Title, Reference Number
- Category, Department
- Status (Draft/Submitted/Approved/Rejected/Archived)
- Record Date
- Actions: Edit, Delete

**Filters:**
- Search by title, reference number, description
- Department filter
- Status filter
- Category filter

### Creating a Record
1. Click **"Create Record"**
2. Fill in fields:
   - **Title** (required)
   - **Reference No** (unique, e.g., "FIN-2024-001")
   - **Category** (optional, e.g., "Financial", "HR", "Legal")
   - **Description** (optional)
   - **Department** (required)
   - **Record Date** (optional)
   - **Status** (Draft/Submitted/Approved/Rejected/Archived)
3. Click **"Create Record"**

### Editing a Record
1. Click **Edit** icon
2. Modify fields
3. Click **"Update Record"**

### Record Workflow
- **Draft**: Initial creation, editable
- **Submitted**: Sent for review
- **Approved**: Finalized
- **Rejected**: Returned for revision
- **Archived**: Historical reference

---

## Activity Logs

Access: **SUPER_ADMIN**, **ADMIN** only

### Activity Log Viewer
Displays audit trail of all system activities:
- User who performed action
- Action type (CREATE, UPDATE, DELETE, LOGIN, etc.)
- Entity type (User, Employee, Department, Record, Role)
- Entity ID
- Description
- IP Address
- Timestamp

**Filters:**
- Search by description, action, entity
- Action type filter
- Entity type filter
- Pagination (15 per page)

### Purpose
- Compliance and audit requirements
- Security monitoring
- Troubleshooting
- Accountability tracking

**Note:** Activity logs are append-only. They cannot be modified or deleted by any user role.

---

## Reports

Access: **SUPER_ADMIN**, **ADMIN**, **DEPARTMENT_HEAD**

### Report Dashboard
Visual analytics including:
- **Employees by Department**: Horizontal bar chart
- **Employee Status Distribution**: Pie chart
- **Summary Statistics**: Total employees, departments, status categories
- **Department Summary Table**: Detailed breakdown with percentages

### Exporting Data
Click **"Export CSV"** on any chart/table to download data for external analysis.

---

## Profile & Password

Access: All authenticated users

### Profile Tab
View and update:
- **Full Name** (editable)
- **Email** (editable)
- **Username** (read-only)
- **Role** (read-only)
- **Status** (read-only)
- **Member Since** (read-only)
- **Last Login** (read-only)

Click **"Save Changes"** to update.

### Change Password Tab
1. Enter **Current Password**
2. Enter **New Password** (minimum 6 characters)
3. **Confirm New Password**
4. Click **"Change Password"**

Password requirements:
- Minimum 6 characters
- Should contain mix of letters, numbers, symbols
- Cannot reuse recent passwords (future enhancement)

---

## Role-Specific Instructions

### SUPER_ADMIN
**Full system access**
- Manage all users, roles, permissions
- Create/delete departments
- Full employee lifecycle
- All records management
- View all activity logs
- Access all reports
- Assign department heads
- System configuration

### ADMIN
**Administrative management**
- Manage users (except role assignment)
- Full department management
- Full employee management
- All records management
- View activity logs
- Access all reports
- Cannot: Create/delete users, manage roles/permissions

### DEPARTMENT_HEAD
**Department-level management**
- View employees in own department
- Update employees in own department
- View own department details
- Create/update records for own department
- View dashboard and reports
- Cannot: Create/delete users, manage departments, view activity logs

### OFFICER
**Read-only operational access**
- View all employees (read-only)
- View all records (read-only)
- View dashboard
- Cannot: Create, update, or delete any records
- Cannot: Access user management, departments, activity logs

---

## Keyboard Shortcuts

| Shortcut | Action |
|----------|--------|
| `Ctrl/Cmd + K` | Focus search (when available) |
| `Esc` | Close modal/dropdown |
| `Tab` | Navigate form fields |
| `Enter` | Submit form |

---

## Troubleshooting

### Common Issues

**Cannot log in**
- Verify email/password
- Check if account is active
- Contact SUPER_ADMIN if locked out

**Missing menu items**
- Menu visibility is role-based
- Contact ADMIN if you need additional permissions

**Data not saving**
- Check required fields (marked with *)
- Verify unique constraints (email, employee ID, etc.)
- Check network connection

**Charts not loading**
- Refresh the page
- Check browser console for errors
- Ensure data exists in system

### Getting Help
1. Check this manual first
2. Contact your department's SUPER_ADMIN or ADMIN
3. For technical issues, contact IT support

---

## Security Best Practices

1. **Never share your password**
2. **Log out when leaving your workstation**
3. **Use strong, unique passwords**
4. **Report suspicious activity immediately**
5. **Keep your browser updated**
6. **Don't use public computers for sensitive operations**