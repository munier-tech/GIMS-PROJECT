# System Architecture

## Architecture Overview

GIMS follows a clean, layered architecture with clear separation of concerns between the frontend (React.js) and backend (Go/Gin). The system implements a RESTful API architecture with JWT-based authentication and role-based access control.

```
┌─────────────────────────────────────────────────────────────────┐
│                        CLIENT LAYER                             │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐             │
│  │   Browser   │  │   Mobile    │  │  API Client │             │
│  │  (React)    │  │  (Responsive)│  │  (Postman)  │             │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘             │
└─────────┼────────────────┼────────────────┼─────────────────────┘
          │                │                │
          ▼                ▼                ▼
┌─────────────────────────────────────────────────────────────────┐
│                        API GATEWAY                              │
│                    (Gin HTTP Router)                            │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐             │
│  │   CORS      │  │   Auth      │  │   Rate      │             │
│  │   Middleware│  │   Middleware│  │   Limiting  │             │
│  └─────────────┘  └─────────────┘  └─────────────┘             │
└────────────────────────────┬────────────────────────────────────┘
                             │
          ┌──────────────────┼──────────────────┐
          ▼                  ▼                  ▼
┌──────────────────┐ ┌──────────────────┐ ┌──────────────────┐
│  Auth Module     │ │  Core Modules    │ │  System Modules  │
│  (Login, JWT,    │ │  (Users, Roles,  │ │  (Dashboard,     │
│   Password)      │ │   Employees,     │ │   Activity Logs, │
│                  │ │   Departments,   │ │   Reports)       │
│                  │ │   Records)       │ │                  │
└────────┬─────────┘ └────────┬─────────┘ └────────┬─────────┘
         │                    │                    │
         ▼                    ▼                    ▼
┌─────────────────────────────────────────────────────────────────┐
│                      SERVICE LAYER                              │
│  Business Logic, Validation, Orchestration, Audit Logging      │
└────────────────────────────┬────────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────┐
│                      REPOSITORY LAYER                           │
│  Data Access, Query Building, Transaction Management           │
└────────────────────────────┬────────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────┐
│                      DATA LAYER                                 │
│              PostgreSQL Database (GORM ORM)                     │
└─────────────────────────────────────────────────────────────────┘
```

## Component Descriptions

### Frontend (React.js + Vite)
- **Pages**: Route-level components for each feature module
- **Components**: Reusable UI components (Layout, Sidebar, Header, Tables, Forms, Modals)
- **Context**: Global state management (AuthContext for authentication)
- **Services**: API client (Axios) with interceptors for auth and error handling
- **Hooks**: Custom hooks for data fetching and UI logic
- **Store**: Zustand for lightweight client-side state when needed

### Backend (Go + Gin)
- **Routes**: HTTP route registration and grouping
- **Middleware**: Cross-cutting concerns (auth, CORS, logging, RBAC)
- **Handlers**: HTTP request/response handling, input binding, serialization
- **Services**: Business logic, validation, transaction orchestration, audit logging
- **Repositories**: Data access layer, query building, database operations
- **Models**: GORM database entities with relationships
- **DTOs**: Data transfer objects for request/response validation
- **Helpers**: Utility functions (password, JWT, response formatting)
- **Config**: Environment-based configuration management
- **Infra**: Database initialization and connection pooling

## Request Flow

```
HTTP Request
    │
    ▼
┌─────────────┐
│   Routes    │  ← URL matching, route grouping
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Middleware  │  ← CORS, Auth verification, RBAC checks
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  Handlers   │  ← Request binding, validation, response formatting
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  Services   │  ← Business logic, validation, transactions, audit
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Repositories│  ← Database queries, data mapping
└──────┬──────┘
       │
       ▼
┌─────────────┐
│    GORM     │  ← ORM operations, connection pooling
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ PostgreSQL  │  ← Data persistence, constraints, indexes
└─────────────┘
```

## Authentication Flow

```mermaid
sequenceDiagram
    participant Client
    participant AuthHandler
    participant AuthService
    participant UserRepo
    participant JWT
    participant ActivityRepo

    Client->>AuthHandler: POST /api/v1/auth/login {email, password}
    AuthHandler->>AuthService: Login(req, ip, userAgent)
    AuthService->>UserRepo: GetByEmail(email)
    UserRepo-->>AuthService: User (with Role)
    AuthService->>AuthService: Verify bcrypt password
    AuthService->>JWT: GenerateToken(user)
    JWT-->>AuthService: Signed JWT
    AuthService->>UserRepo: Update LastLogin
    AuthService->>ActivityRepo: Create(LOGIN)
    AuthService-->>AuthHandler: {token, user}
    AuthHandler-->>Client: 200 OK {token, user}

    Client->>ProtectedEndpoint: GET /api/v1/... Authorization: Bearer <token>
    AuthMiddleware->>JWT: ValidateToken(token)
    JWT-->>AuthMiddleware: Claims {user_id, role, ...}
    AuthMiddleware->>Context: Set user_id, role, email
    AuthMiddleware->>RBACMiddleware: Check permission
    RBACMiddleware-->>Handler: Allow/Deny
    Handler->>Service: Business logic
    Service->>Repo: Database operations
    Service->>ActivityRepo: Create audit log
    Handler-->>Client: 200 OK {data}
```

## Database Architecture

The system uses PostgreSQL with GORM for object-relational mapping. Key architectural decisions:

1. **Soft Deletes**: All entities use `gorm.DeletedAt` for soft deletion
2. **Timestamps**: Automatic `CreatedAt` and `UpdatedAt` on all entities
3. **Indexes**: Strategic indexes on foreign keys, search columns, and filter columns
4. **Constraints**: Database-level unique constraints, foreign keys, NOT NULL
5. **Relationships**: Explicit foreign keys with GORM associations

### Key Relationships

- `User` → `Role` (Many-to-One)
- `User` → `Employee` (One-to-One, optional)
- `Role` ↔ `Permission` (Many-to-Many via `role_permissions`)
- `Department` → `Employee` (One-to-Many)
- `Department` → `Record` (One-to-Many)
- `Department` → `Employee` (One-to-One for Head)
- `User` → `ActivityLog` (One-to-Many)
- `Record` → `User` (Many-to-One for CreatedBy)

## Security Architecture

### Authentication
- JWT tokens with HS256 signing
- 24-hour default expiration (configurable)
- Token validation on every protected request
- Secure password hashing with bcrypt (cost 10)

### Authorization
- Role-Based Access Control (RBAC) with permissions
- Permission matrix defined per role
- Middleware-enforced permission checks
- Backend-only authorization (no client-side trust)

### Data Protection
- Passwords never returned in API responses
- JWT secrets from environment variables
- CORS restricted to configured origins
- Parameterized queries prevent SQL injection
- Audit logging for all sensitive operations

## Deployment Architecture

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   Load Balancer │────▶│  Frontend Pod   │     │  Frontend Pod   │
│   (nginx/HAProxy)   │  (React/Vite)   │     │  (React/Vite)   │
└─────────────────┘     └─────────────────┘     └─────────────────┘
                                │
                                ▼
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   API Gateway   │────▶│  Backend Pod    │     │  Backend Pod    │
│   (Kong/Traefik)    │  (Go/Gin)       │     │  (Go/Gin)       │
└─────────────────┘     └────────┬────────┘     └────────┬────────┘
                                 │                       │
                                 ▼                       ▼
                        ┌─────────────────────────────────────────┐
                        │         PostgreSQL Primary              │
                        │    (with Read Replicas for scaling)     │
                        └─────────────────────────────────────────┘
```

## Scalability Considerations

1. **Stateless Backend**: Horizontal scaling via container replication
2. **Database Connection Pooling**: Configurable pool sizes
3. **Read Replicas**: For reporting and dashboard queries
4. **Caching Layer**: Redis for session/cache (future enhancement)
5. **CDN**: For static frontend assets
6. **Background Jobs**: For report generation, exports (future enhancement)

## Technology Stack Summary

| Layer | Technology | Version |
|-------|------------|---------|
| Frontend Framework | React.js | 18.2 |
| Build Tool | Vite | 5.1 |
| Styling | Tailwind CSS | 3.4 |
| Routing | React Router DOM | 6.22 |
| State Management | Zustand | 4.5 |
| HTTP Client | Axios | 1.6 |
| Charts | Recharts | 2.12 |
| Icons | Lucide React | 0.330 |
| Backend Framework | Gin | 1.9 |
| ORM | GORM | 1.25 |
| Database | PostgreSQL | 14+ |
| Auth | JWT (golang-jwt) | 5.2 |
| Password Hashing | bcrypt | golang.org/x/crypto |
| Config | godotenv | 1.5 |