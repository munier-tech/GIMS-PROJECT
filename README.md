# Government Institutional Management System (GIMS)

A comprehensive full-stack web application for government institutions to manage employees, departments, users, administrative records, attendance, document approvals, notifications, and institutional activities with secure authentication and role-based access control.

## Features

### Core Modules
- **Authentication & Authorization**: JWT-based auth with bcrypt password hashing, role-based access control (RBAC)
- **User Management**: Create, read, update, delete users with role assignment and profile pictures
- **Role & Permission Management**: Granular permissions system with 4 predefined roles (UI for assignment; enforcement via middleware)
- **Employee Management**: Complete employee lifecycle with department assignment, user linking, and status tracking
- **Department Management**: Organizational structure with department heads (assigned by employee or user)
- **Administrative Records**: Document/record management with workflow statuses (draft → submitted → under_review → approved/rejected/archived) and file attachments
- **Document Approvals**: Formal approval workflow with submit, review, approve, reject (with required comment), resubmit, and full audit history
- **Attendance Tracking**: Daily attendance with check-in/check-out, work hours calculation, duplicate prevention, and department-scoped reporting
- **Notifications**: User notifications with unread count, mark-as-read, and delete
- **Activity Logs**: Comprehensive audit trail for all administrative actions
- **Dashboard & Reports**: Real-time statistics with charts (Recharts), 4 report types (Records, Employees, Departments, Department Masters) with filters, summaries, pagination, and Excel/PDF export
- **System Settings**: Key-value configuration (institution name, tagline, contact info, logo) with public endpoint for login page
- **Profile Management**: User profile editing, password change, and profile picture upload (JPEG/PNG/WebP, ≤10MB, MIME validation)

### Security Features
- bcrypt password hashing (cost factor 10)
- JWT tokens with HS256 signing and configurable expiration (default 24h)
- Role-based permissions enforced on backend via middleware
- Input validation and sanitization on both frontend and backend
- SQL injection prevention via parameterized GORM queries
- CORS configuration with single allowed origin
- Secure environment variable management (validated at startup)
- Soft deletes for data recovery with partial unique indexes
- File upload validation (extension allow-list, MIME sniffing, size limits)

### Technical Highlights
- Clean architecture with separation of concerns (Handlers → Services → Repositories)
- RESTful API design with consistent response format
- PostgreSQL with GORM ORM, proper indexing, constraints, and circular FK handling
- Responsive React frontend with Tailwind CSS (mobile-first, off-canvas sidebar)
- Comprehensive documentation (API, Schema, Architecture, User Manual, Database Backup Guide)

## Technology Stack

### Frontend
- React 18.2
- Vite 5.4
- Tailwind CSS 3.4
- React Router DOM 6.22
- Axios 1.6
- Zustand 4.5
- Lucide React 0.330
- Recharts 2.12
- React Hook Form 7.50
- date-fns 3.3

### Backend
- Go 1.26+
- Gin 1.9
- GORM 1.25
- PostgreSQL 14+
- golang-jwt/jwt/v5 5.2
- golang.org/x/crypto (bcrypt)
- godotenv 1.5
- Excelize (Excel export)
- gofpdf (PDF export)

### Database
- PostgreSQL 14+ with partial unique indexes for soft-delete support

## Project Structure

```
GIMS PROJECT/
├── backend/                 # Go/Gin backend
│   ├── main.go             # Entry point
│   ├── go.mod              # Dependencies
│   ├── go.sum              # Dependency checksums
│   ├── .env.example        # Environment template
│   ├── config/             # Configuration loading & validation
│   ├── infra/              # Database initialization
│   ├── models/             # GORM models
│   ├── dto/                # Data transfer objects (request/response)
│   ├── routes/             # Route registration
│   ├── handlers/           # HTTP handlers
│   ├── service/            # Business logic
│   ├── repo/               # Data access layer
│   ├── middleware/         # Auth, CORS, RBAC
│   ├── helpers/            # Utilities (JWT, bcrypt, responses)
│   ├── constants/          # Application constants
│   └── uploads/            # Runtime file storage (gitignored)
│       ├── avatars/        # Profile pictures
│       ├── logo/           # Institution logo
│       └── records/        # Record attachments
├── frontend/               # React/Vite frontend
│   ├── package.json        # Dependencies
│   ├── package-lock.json   # Lockfile
│   ├── vite.config.js      # Vite config (proxies /api to backend)
│   ├── tailwind.config.js  # Tailwind config
│   ├── postcss.config.js   # PostCSS config
│   ├── index.html          # HTML entry
│   ├── public/             # Static assets (favicon)
│   └── src/
│       ├── main.jsx        # React entry
│       ├── App.jsx         # Routing & route protection
│       ├── index.css       # Global styles (Tailwind + custom)
│       ├── context/        # React context (Auth)
│       ├── services/       # API client (Axios)
│       ├── components/     # Reusable components (Layout, Sidebar, Header, Avatar)
│       ├── pages/          # Page components (Dashboard, Users, Roles, Departments, Employees, Records, Notifications, Attendance, Approvals, ActivityLogs, Reports, Settings, Profile, Login)
│       ├── hooks/          # Custom hooks
│       ├── store/          # Zustand stores
│       └── utils/          # Utilities
├── docs/                   # Documentation
│   ├── SYSTEM_REQUIREMENTS.md
│   ├── SYSTEM_ARCHITECTURE.md
│   ├── DATABASE_SCHEMA.md
│   ├── API_DOCUMENTATION.md
│   ├── TECHNICAL_DOCUMENTATION.md
│   ├── USER_MANUAL.md
│   └── DATABASE_BACKUP_GUIDE.md
├── .gitignore              # Git ignore rules
└── README.md               # This file
```

## Prerequisites

- Go 1.26+
- Node.js 18+
- PostgreSQL 14+
- Git

## Quick Start

### 1. Clone and Setup Backend

```bash
cd backend
cp .env.example .env
# Edit .env with your database credentials and a strong JWT_SECRET
go mod tidy
```

### 2. Create Database

```sql
CREATE DATABASE gims_db;
```

### 3. Run Backend

```bash
go run main.go
# Server starts at http://localhost:8000
# Health check: http://localhost:8000/health
```

### 4. Setup Frontend

```bash
cd frontend
npm install
npm run dev
# Application at http://localhost:5173
# Vite proxies /api/* to http://localhost:8000
```

### 5. Default Login

- **Email**: superadmin@gims.gov
- **Password**: admin123

> **Note**: Only the SUPER_ADMIN user is seeded on first run. Create ADMIN, DEPARTMENT_HEAD, and OFFICER accounts via the Users page after logging in as SUPER_ADMIN.

## Environment Variables

### Backend (`.env`)

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `APP_ENV` | Environment mode (`development` or `production`) | `development` | No |
| `APP_PORT` | HTTP server port | `8000` | No |
| `DB_HOST` | PostgreSQL host | `localhost` | **Yes** |
| `DB_PORT` | PostgreSQL port | `5432` | **Yes** |
| `DB_USER` | Database user | `postgres` | **Yes** |
| `DB_PASSWORD` | Database password | — | **Yes** |
| `DB_NAME` | Database name | `gims_db` | **Yes** |
| `DB_SSL_MODE` | SSL mode (`disable`, `require`, `verify-full`) | `disable` | No |
| `JWT_SECRET` | JWT signing secret (≥32 chars for production) | — | **Yes** |
| `JWT_EXPIRE_HOURS` | Token expiration in hours | `24` | No |
| `CORS_ORIGIN` | Frontend origin for CORS | `http://localhost:5173` | **Yes** |
| `UPLOAD_DIR` | Root directory for file uploads | `uploads` | No |
| `UPLOAD_MAX_MB` | Maximum upload size in MB | `10` | No |

## API Endpoints

All endpoints are prefixed with `/api/v1`. Authentication required unless marked **Public**.

### Authentication
| Method | Endpoint | Auth | Permission | Description |
|--------|----------|------|------------|-------------|
| POST | `/auth/login` | No | — | User login |
| POST | `/auth/logout` | Yes | — | User logout |
| GET | `/auth/me` | Yes | — | Current user profile |
| POST | `/auth/change-password` | Yes | — | Change password |

### Users
| Method | Endpoint | Auth | Permission | Description |
|--------|----------|------|------------|-------------|
| GET | `/users` | Yes | `user:read` | List users (paginated, searchable) |
| GET | `/users/:id` | Yes | `user:read` | Get user by ID |
| POST | `/users` | Yes | `user:create` | Create user |
| PUT | `/users/:id` | Yes | `user:update` | Update user |
| PATCH | `/users/:id/status` | Yes | `user:manage_status` | Update user status |
| DELETE | `/users/:id` | Yes | `user:delete` | Delete user (soft) |
| POST | `/users/me/profile-picture` | Yes | (self) | Upload profile picture |
| DELETE | `/users/me/profile-picture` | Yes | (self) | Remove profile picture |
| GET | `/users/:id/profile-picture` | **Public** | — | Serve profile picture |
| GET | `/users/roles` | Yes | `user:read` | List roles |
| GET | `/users/permissions` | Yes | `user:read` | List permissions |
| PUT | `/roles/:id/permissions` | Yes | `user:manage_roles` | Assign permissions to role |

### Departments
| Method | Endpoint | Auth | Permission | Description |
|--------|----------|------|------------|-------------|
| GET | `/departments` | Yes | `department:read` | List departments |
| GET | `/departments/simple` | Yes | `department:read` | List active departments (id/name/code) |
| POST | `/departments` | Yes | `department:create` | Create department |
| GET | `/departments/:id` | Yes | `department:read` | Get department |
| PUT | `/departments/:id` | Yes | `department:update` | Update department |
| DELETE | `/departments/:id` | Yes | `department:delete` | Delete department (blocked if employees exist) |

### Employees
| Method | Endpoint | Auth | Permission | Description |
|--------|----------|------|------------|-------------|
| GET | `/employees` | Yes | `employee:read` | List employees |
| GET | `/employees/statistics` | Yes | `employee:read` | Employee statistics |
| GET | `/employees/department/:id` | Yes | `employee:read` | Employees by department |
| POST | `/employees` | Yes | `employee:create` | Create employee |
| GET | `/employees/:id` | Yes | `employee:read` | Get employee |
| PUT | `/employees/:id` | Yes | `employee:update` | Update employee |
| PATCH | `/employees/:id/status` | Yes | `employee:manage_status` | Update status |
| DELETE | `/employees/:id` | Yes | `employee:delete` | Delete employee (soft) |

### Records
| Method | Endpoint | Auth | Permission | Description |
|--------|----------|------|------------|-------------|
| GET | `/records` | Yes | `record:read` | List records |
| POST | `/records` | Yes | `record:create` | Create record |
| GET | `/records/:id` | Yes | `record:read` | Get record |
| PUT | `/records/:id` | Yes | `record:update` | Update record |
| DELETE | `/records/:id` | Yes | `record:delete` | Delete record |
| POST | `/records/:id/attachment` | Yes | `record:update` | Upload attachment |
| GET | `/records/:id/download` | Yes | `record:download` | Download attachment |
| DELETE | `/records/:id/attachment` | Yes | `record:update` | Remove attachment |

### Document Approvals
| Method | Endpoint | Auth | Permission | Description |
|--------|----------|------|------------|-------------|
| GET | `/approvals` | Yes | `approval:read` | List approvals |
| GET | `/approvals/report` | Yes | `approval:read` | Approval report |
| GET | `/approvals/records/:id` | Yes | `approval:read` | Approval detail for record |
| POST | `/approvals/records/:id/submit` | Yes | `approval:submit` | Submit for approval |
| POST | `/approvals/records/:id/review` | Yes | `approval:review` | Review (submitted → under_review) |
| POST | `/approvals/records/:id/approve` | Yes | `approval:approve` | Approve (under_review → approved) |
| POST | `/approvals/records/:id/reject` | Yes | `approval:reject` | Reject (requires comment) |

### Attendance
| Method | Endpoint | Auth | Permission | Description |
|--------|----------|------|------------|-------------|
| GET | `/attendance` | Yes | `attendance:read` | List attendance |
| GET | `/attendance/summary` | Yes | `attendance:read` | Attendance summary |
| GET | `/attendance/report` | Yes | `attendance:report` | Attendance report |
| POST | `/attendance` | Yes | `attendance:create` | Create attendance |
| POST | `/attendance/check-in` | Yes | `attendance:create` | Check in |
| POST | `/attendance/check-out` | Yes | `attendance:update` | Check out |
| GET | `/attendance/:id` | Yes | `attendance:read` | Get attendance |
| PUT | `/attendance/:id` | Yes | `attendance:update` | Update attendance |
| DELETE | `/attendance/:id` | Yes | `attendance:delete` | Delete attendance |

### Notifications
| Method | Endpoint | Auth | Permission | Description |
|--------|----------|------|------------|-------------|
| GET | `/notifications` | Yes | `notification:read` | List notifications |
| GET | `/notifications/unread-count` | Yes | `notification:read` | Unread count |
| PATCH | `/notifications/read-all` | Yes | `notification:update` | Mark all read |
| PATCH | `/notifications/:id/read` | Yes | `notification:update` | Mark one read |
| DELETE | `/notifications/:id` | Yes | `notification:update` | Delete notification |

### Settings
| Method | Endpoint | Auth | Permission | Description |
|--------|----------|------|------------|-------------|
| GET | `/settings/public` | **Public** | — | Public settings (login page) |
| GET | `/settings/logo` | **Public** | — | Institution logo |
| GET | `/settings` | Yes | `settings:view` | All settings |
| PUT | `/settings` | Yes | `settings:update` | Update settings |
| POST | `/settings/logo` | Yes | `settings:update` | Upload logo |

### Dashboard
| Method | Endpoint | Auth | Permission | Description |
|--------|----------|------|------------|-------------|
| GET | `/dashboard/summary` | Yes | `dashboard:view` | Summary stats |
| GET | `/dashboard/employee-statistics` | Yes | `dashboard:view` | Chart data |
| GET | `/dashboard/recent-activities` | Yes | `dashboard:view` | Recent activities |

### Reports
| Method | Endpoint | Auth | Permission | Description |
|--------|----------|------|------------|-------------|
| GET | `/reports/records` | Yes | `report:view` | Records report |
| GET | `/reports/records/export` | Yes | `report:view` | Export records (XLSX/PDF) |
| GET | `/reports/employees` | Yes | `report:view` | Employees report |
| GET | `/reports/employees/export` | Yes | `report:view` | Export employees (XLSX/PDF) |
| GET | `/reports/departments` | Yes | `report:view` | Departments report |
| GET | `/reports/departments/export` | Yes | `report:view` | Export departments (XLSX/PDF) |
| GET | `/reports/department-masters` | Yes | `report:view` | Department masters report |
| GET | `/reports/department-masters/export` | Yes | `report:view` | Export masters (XLSX/PDF) |

### Activity Logs
| Method | Endpoint | Auth | Permission | Description |
|--------|----------|------|------------|-------------|
| GET | `/activity-logs` | Yes | `activity_log:read` | List activity logs |

## User Roles

| Role | Description | Key Permissions |
|------|-------------|-----------------|
| **SUPER_ADMIN** | Full system access | All 39 permissions including user/role/permission management |
| **ADMIN** | Management access (no user creation, no role/permission edits) | 31 permissions: dept/employee/record/attendance/approval/report/settings |
| **DEPARTMENT_HEAD** | Department-scoped access | 21 permissions: own dept employees/records/attendance/approvals/reports |
| **OFFICER** | Limited read access | 11 permissions: basic reads, own attendance, approval submit |

> **Important**: Permission enforcement uses a hard-coded role→permission map in `backend/middleware/auth_middleware.go`. The database `role_permissions` table and Roles UI are cosmetic; changes there do not affect API enforcement.

## Database Backup

See [DATABASE_BACKUP_GUIDE.md](docs/DATABASE_BACKUP_GUIDE.md) for complete procedures.

### Quick Commands

**Full Backup (Custom Format - Recommended):**
```bash
pg_dump -U postgres -d gims_db -F c -Z 6 -j 4 -f gims_backup_$(date +%Y%m%d_%H%M%S).dump
```

**Schema Only:**
```bash
pg_dump -U postgres -d gims_db --schema-only -f gims_schema_$(date +%Y%m%d_%H%M%S).sql
```

**Restore (New Database):**
```bash
createdb -U postgres gims_restore
pg_restore -U postgres -d gims_restore -j 4 -v gims_backup_20240115_000000.dump
```

**Restore (Replace Existing - DESTRUCTIVE):**
```bash
psql -U postgres -c "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = 'gims_db' AND pid <> pg_backend_pid();"
dropdb -U postgres gims_db
createdb -U postgres gims_db
pg_restore -U postgres -d gims_db -j 4 -v gims_backup_latest.dump
cd backend && go run main.go  # Run migrations
```

## Documentation

- [System Requirements](docs/SYSTEM_REQUIREMENTS.md)
- [System Architecture](docs/SYSTEM_ARCHITECTURE.md)
- [Database Schema](docs/DATABASE_SCHEMA.md)
- [API Documentation](docs/API_DOCUMENTATION.md)
- [Technical Documentation](docs/TECHNICAL_DOCUMENTATION.md)
- [User Manual](docs/USER_MANUAL.md)
- [Database Backup Guide](docs/DATABASE_BACKUP_GUIDE.md)

## Testing

### Backend
```bash
cd backend
go fmt ./...
go vet ./...
go test ./... -timeout 30s
# Note: No test files currently exist
```

### Frontend
```bash
cd frontend
npm run build
# ESLint config not present; lint script will fail until configured
```

## Deployment

### Production Checklist
- [ ] Strong `JWT_SECRET` (64+ random chars)
- [ ] PostgreSQL SSL enabled (`DB_SSL_MODE=require` or `verify-full`)
- [ ] `CORS_ORIGIN` set to production domain
- [ ] `APP_ENV=production`
- [ ] Database connection pooling tuned
- [ ] Automated backups configured
- [ ] SSL/TLS certificates (reverse proxy)
- [ ] Rate limiting enabled (e.g., nginx `limit_req` on `/auth/login`)
- [ ] Monitoring/alerting setup
- [ ] Persistent volume mounted at `UPLOAD_DIR` for avatars, records, logo
- [ ] Rotate any credentials that were in `.env` during development
- [ ] Remove demo credentials from Login page for production

### Docker (Example)
```bash
# Backend
docker build -t gims-backend ./backend

# Frontend
docker build -t gims-frontend ./frontend
```

## Troubleshooting

| Issue | Solution |
|-------|----------|
| `go: cannot find main module` | Run `go mod tidy` in `backend/` |
| `Error loading .env file` | Ensure `.env` exists in `backend/` with all required variables |
| `Failed to connect to PostgreSQL` | Verify DB credentials, host, port; ensure PostgreSQL is running |
| `CORS error` | Check `CORS_ORIGIN` matches frontend URL exactly (including port) |
| `JWT secret too short` | Use ≥32 character random string for `JWT_SECRET` |
| `Profile picture upload fails` | Ensure `UPLOAD_DIR` exists and is writable; check `UPLOAD_MAX_MB` |
| `Duplicate key error on soft-deleted record` | Partial unique indexes allow reuse; ensure GORM soft delete is working |
| `Frontend build chunk size warning` | Acceptable; consider code-splitting with `React.lazy` for optimization |

## Security Considerations

- **Never commit `.env`** — contains JWT secret, DB password
- **Rotate credentials** if `.env` was ever committed
- **Use HTTPS in production** — terminate TLS at reverse proxy
- **Enable rate limiting** on login endpoint
- **Validate file uploads** on both frontend and backend (already implemented)
- **Keep dependencies updated** — run `go list -m -u all` and `npm audit`
- **Restrict database access** — use least-privilege DB user
- **Audit logs** — monitor `activity_logs` for suspicious activity

## Future Improvements

- Unify RBAC: make middleware read `role_permissions` table instead of hard-coded map
- Add refresh token rotation with short-lived access tokens
- Implement rate limiting and brute-force protection
- Add unit/integration tests (backend and frontend)
- Code-split frontend with `React.lazy` for smaller bundles
- Add segregation of duties (prevent DH from approving own records)
- Implement proper versioned migrations (golang-migrate, Atlas)
- Add password complexity policy and breach checking
- Email notifications for approvals, password reset
- Multi-language (i18n) support
- Dark mode toggle

## Contributing

1. Fork the repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For technical issues or questions:
- Check documentation in `/docs`
- Review API documentation
- Check logs for error details
- Contact system administrator

## Acknowledgments

- Built with Go, React, PostgreSQL
- UI components styled with Tailwind CSS
- Icons by Lucide
- Charts by Recharts
- PDF generation by gofpdf
- Excel generation by Excelize