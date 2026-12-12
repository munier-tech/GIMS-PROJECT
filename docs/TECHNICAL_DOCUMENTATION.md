# Technical Documentation

## Technology Stack

### Frontend
- **React.js** 18.2 - Component-based UI library
- **Vite** 5.1 - Fast build tool and dev server
- **Tailwind CSS** 3.4 - Utility-first CSS framework
- **React Router DOM** 6.22 - Client-side routing
- **Axios** 1.6 - HTTP client with interceptors
- **Zustand** 4.5 - Lightweight state management
- **Lucide React** 0.330 - Icon library
- **Recharts** 2.12 - Charting library
- **React Hook Form** 7.50 - Form validation
- **date-fns** 3.3 - Date formatting utilities

### Backend
- **Go** 1.22 - Programming language
- **Gin** 1.9 - HTTP web framework
- **GORM** 1.25 - ORM library
- **PostgreSQL** 14+ - Primary database
- **golang-jwt/jwt/v5** 5.2 - JWT implementation
- **golang.org/x/crypto** - bcrypt password hashing
- **godotenv** 1.5 - Environment configuration

### Development Tools
- **Git** - Version control
- **Postman** - API testing
- **pg_dump/pg_restore** - Database backup/restore
- **ESLint** - JavaScript linting

## Project Structure

### Backend (`/backend`)
```
backend/
├── main.go                 # Application entry point
├── go.mod                  # Go module definition
├── go.sum                  # Dependency checksums
├── .env.example            # Environment template
├── config/
│   └── config.go          # Configuration loading
├── infra/
│   └── database.go        # Database initialization
├── models/
│   ├── user.go            # User model
│   ├── role.go            # Role model
│   ├── permission.go      # Permission model
│   ├── role_permission.go # Role-Permission junction
│   ├── department.go      # Department model
│   ├── employee.go        # Employee model
│   ├── record.go          # Record model
│   └── activity_log.go    # Activity log model
├── dto/
│   ├── auth_dto.go        # Auth request/response
│   ├── user_dto.go        # User request/response
│   ├── employee_dto.go    # Employee request/response
│   ├── department_dto.go  # Department request/response
│   └── record_dto.go      # Record request/response
├── routes/
│   └── routes.go          # Route registration
├── handlers/
│   ├── auth_handler.go    # Auth endpoints
│   ├── user_handler.go    # User/Role endpoints
│   ├── department_handler.go # Department endpoints
│   ├── employee_handler.go # Employee endpoints
│   ├── record_handler.go  # Record endpoints
│   ├── dashboard_handler.go # Dashboard endpoints
│   └── activity_handler.go # Activity log endpoints
├── service/
│   ├── auth_service.go    # Auth business logic
│   ├── user_service.go    # User business logic
│   ├── role_service.go    # Role business logic
│   ├── department_service.go # Department business logic
│   ├── employee_service.go # Employee business logic
│   ├── record_service.go  # Record business logic
│   └── dashboard_service.go # Dashboard business logic
├── repo/
│   ├── user_repo.go       # User data access
│   ├── role_repo.go       # Role data access
│   ├── permission_repo.go # Permission data access
│   ├── department_repo.go # Department data access
│   ├── employee_repo.go   # Employee data access
│   ├── record_repo.go     # Record data access
│   └── activity_repo.go   # Activity log data access
├── middleware/
│   ├── auth_middleware.go # JWT auth & RBAC
│   └── cors_middleware.go # CORS handling
├── helpers/
│   ├── password.go        # bcrypt utilities
│   ├── jwt.go             # JWT utilities
│   └── response.go        # Response formatting
├── constants/
│   └── constants.go       # Application constants
└── docs/
    └── swagger/           # Swagger documentation (future)
```

### Frontend (`/frontend`)
```
frontend/
├── index.html             # HTML entry point
├── package.json           # Dependencies
├── vite.config.js         # Vite configuration
├── tailwind.config.js     # Tailwind configuration
├── postcss.config.js      # PostCSS configuration
├── public/
│   └── favicon.svg        # Application icon
└── src/
    ├── main.jsx           # React entry point
    ├── App.jsx            # Root component & routing
    ├── index.css          # Global styles & Tailwind
    ├── context/
    │   └── AuthContext.jsx # Authentication state
    ├── services/
    │   └── api.js         # Axios instance & interceptors
    ├── components/
    │   ├── Layout.jsx     # Main layout wrapper
    │   ├── Sidebar.jsx    # Navigation sidebar
    │   └── Header.jsx     # Top header bar
    └── pages/
        ├── Login.jsx      # Login page
        ├── Dashboard.jsx  # Dashboard with charts
        ├── Users.jsx      # User management
        ├── Departments.jsx # Department management
        ├── Employees.jsx  # Employee management
        ├── Records.jsx    # Records management
        ├── ActivityLogs.jsx # Activity log viewer
        ├── Reports.jsx    # Reports & analytics
        └── Profile.jsx    # User profile & password
```

## Installation

### Prerequisites
- Go 1.22+
- Node.js 18+
- PostgreSQL 14+
- Git

### Backend Setup

1. **Navigate to backend directory:**
   ```bash
   cd backend
   ```

2. **Copy environment template:**
   ```bash
   cp .env.example .env
   ```

3. **Configure `.env`:**
   ```env
   APP_ENV=development
   APP_PORT=8080
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=postgres
   DB_NAME=gims_db
   DB_SSL_MODE=disable
   JWT_SECRET=your-super-secret-jwt-key-min-32-chars
   JWT_EXPIRE_HOURS=24
   CORS_ORIGIN=http://localhost:5173
   ```

4. **Create database:**
   ```sql
   CREATE DATABASE gims_db;
   ```

5. **Install dependencies:**
   ```bash
   go mod tidy
   ```

6. **Run backend:**
   ```bash
   go run main.go
   ```

   Server starts at `http://localhost:8080`

### Frontend Setup

1. **Navigate to frontend directory:**
   ```bash
   cd frontend
   ```

2. **Install dependencies:**
   ```bash
   npm install
   ```

3. **Run development server:**
   ```bash
   npm run dev
   ```

   Application available at `http://localhost:5173`

### Production Build

**Backend:**
```bash
go build -o gims-server main.go
./gims-server
```

**Frontend:**
```bash
npm run build
# Output in dist/ directory - serve with nginx
```

## Configuration

### Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `APP_ENV` | Environment (development/production) | development | No |
| `APP_PORT` | HTTP server port | 8080 | No |
| `DB_HOST` | PostgreSQL host | localhost | Yes |
| `DB_PORT` | PostgreSQL port | 5432 | Yes |
| `DB_USER` | Database username | postgres | Yes |
| `DB_PASSWORD` | Database password | postgres | Yes |
| `DB_NAME` | Database name | gims_db | Yes |
| `DB_SSL_MODE` | SSL mode (disable/require/verify-full) | disable | No |
| `JWT_SECRET` | JWT signing secret (min 32 chars) | - | Yes |
| `JWT_EXPIRE_HOURS` | Token expiration in hours | 24 | No |
| `CORS_ORIGIN` | Allowed frontend origin | http://localhost:5173 | No |

### Database Configuration

The application uses GORM's `AutoMigrate` for development. On first run, it creates all tables and seeds default data:

- 4 Roles (SUPER_ADMIN, ADMIN, DEPARTMENT_HEAD, OFFICER)
- 21 Permissions across 6 categories
- Role-Permission assignments
- Default SUPER_ADMIN user (superadmin@gims.gov / admin123)

## Database Setup

### PostgreSQL Installation

**Ubuntu/Debian:**
```bash
sudo apt update && sudo apt install postgresql postgresql-contrib
sudo systemctl start postgresql
sudo -u postgres psql -c "CREATE DATABASE gims_db;"
```

**macOS (Homebrew):**
```bash
brew install postgresql
brew services start postgresql
createdb gims_db
```

**Windows:**
Download installer from postgresql.org

### Connection String Format
```
host=localhost port=5432 user=postgres password=postgres dbname=gims_db sslmode=disable TimeZone=UTC
```

### Connection Pool Settings (in `infra/database.go`)
```go
sqlDB.SetMaxIdleConns(10)
sqlDB.SetMaxOpenConns(100)
sqlDB.SetConnMaxLifetime(time.Hour)
```

## Running the Application

### Development Mode

**Terminal 1 - Backend:**
```bash
cd backend
go run main.go
```

**Terminal 2 - Frontend:**
```bash
cd frontend
npm run dev
```

Access at `http://localhost:5173`

### Default Login Credentials
- **Email:** superadmin@gims.gov
- **Password:** admin123

### Health Check
```bash
curl http://localhost:8080/health
# Returns: {"status":"ok"}
```

## Testing

### Backend Tests
```bash
cd backend
go test ./...
go test -v ./service/...
go test -v ./repo/...
```

### API Testing with Postman

Import the Postman collection (create from API_DOCUMENTATION.md) and test:

1. **Auth Flow:** Login → Get token → Use token for protected endpoints
2. **CRUD Operations:** Test all Create, Read, Update, Delete endpoints
3. **Permissions:** Test with different user roles
4. **Validation:** Test invalid inputs, missing fields
5. **Edge Cases:** Duplicate emails, invalid IDs, soft deletes

### Frontend Testing
```bash
cd frontend
npm run lint
npm run build
```

### Database Tests
- Verify unique constraints (duplicate emails, usernames, codes)
- Test foreign key integrity (cascade, restrict, set null)
- Verify soft deletes (records remain with deleted_at)
- Test backup/restore procedures

## Deployment Considerations

### Docker Support (Future)
```dockerfile
# Backend
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o gims-server main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/gims-server .
COPY --from=builder /app/.env .
EXPOSE 8080
CMD ["./gims-server"]
```

```dockerfile
# Frontend
FROM node:18-alpine AS builder
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM nginx:alpine
COPY --from=builder /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
```

### Production Checklist

- [ ] Strong JWT_SECRET (64+ random characters)
- [ ] PostgreSQL SSL enabled (verify-full)
- [ ] CORS_ORIGIN set to production domain
- [ ] APP_ENV=production
- [ ] Database connection pooling tuned
- [ ] Log aggregation configured
- [ ] Monitoring/alerting (Prometheus, Grafana)
- [ ] Automated backups scheduled
- [ ] SSL/TLS certificates for HTTPS
- [ ] Rate limiting enabled
- [ ] Security headers (CSP, HSTS, etc.)

### Nginx Configuration (Frontend)
```nginx
server {
    listen 80;
    server_name gims.example.com;
    root /usr/share/nginx/html;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    location /api {
        proxy_pass http://backend:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

## Security Hardening

1. **JWT Secret**: Use 64+ character random string
2. **Database**: Use dedicated user with minimal privileges
3. **Network**: Backend not directly exposed, only via API Gateway
4. **Headers**: Implement security headers in production
5. **Audit**: Regular review of activity_logs
6. **Updates**: Keep dependencies updated

## Monitoring

### Health Endpoints
- `GET /health` - Basic health check
- `GET /api/v1/auth/me` - Auth system health

### Key Metrics
- Request latency (p50, p95, p99)
- Error rates by endpoint
- Database connection pool usage
- Active user sessions
- Background job queue depth

## Troubleshooting

### Common Issues

**Database Connection Failed**
- Verify PostgreSQL is running
- Check credentials in `.env`
- Ensure database `gims_db` exists
- Check firewall/network connectivity

**JWT Token Invalid**
- Verify JWT_SECRET matches between deployments
- Check token expiration (JWT_EXPIRE_HOURS)
- Ensure system clocks are synchronized

**CORS Errors**
- Verify CORS_ORIGIN matches frontend URL exactly
- Check for trailing slashes
- Ensure credentials: true if using cookies

**Migration Issues**
- Check GORM auto-migrate logs
- Verify foreign key constraints
- Run `go run main.go` with debug logging

### Log Locations
- Backend: Stdout (structured logging)
- Frontend: Browser DevTools Console
- Database: PostgreSQL logs (`/var/log/postgresql/`)

## Performance Optimization

### Database
- Add indexes for frequent query patterns
- Use connection pooling
- Consider read replicas for reporting
- Partition large tables (activity_logs)

### Backend
- Enable Gin release mode (`gin.SetMode(gin.ReleaseMode)`)
- Implement caching for dashboard data
- Use database transactions for consistency
- Profile with `go tool pprof`

### Frontend
- Code splitting with React.lazy()
- Memoize expensive computations
- Optimize re-renders with React.memo
- Compress build output (gzip/brotli)