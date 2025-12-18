# Reasoning and Key Decisions

## 📋 Project Overview

This document explains the architectural approach, technology choices, and key design decisions made while building this RESTful User Management API with dynamic age calculation.

---

## 🏗️ Architecture Decisions

### 1. Layered Architecture (Clean Architecture Pattern)

**Decision:** Implemented a strict separation of concerns with four distinct layers.

**Reasoning:**
- **Handler Layer** (HTTP): Handles HTTP-specific logic, request parsing, validation
- **Service Layer** (Business Logic): Contains age calculation, data transformation, business rules
- **Repository Layer** (Data Access): Abstracts database operations, wraps SQLC queries
- **Database Layer** (SQLC): Type-safe SQL queries generated at compile-time

**Why?**
- **Testability**: Each layer can be mocked and tested independently
- **Maintainability**: Changes in one layer don't cascade to others
- **Scalability**: Easy to swap implementations (e.g., change database)
- **Clear Responsibilities**: Each layer has a single, well-defined purpose

```
HTTP Request → Handler → Service → Repository → SQLC → Database
```

---

## 🛠️ Technology Choices

### 1. GoFiber (Web Framework)

**Why GoFiber over standard `net/http` or Gin?**
- **Performance**: Built on Fasthttp, one of the fastest HTTP engines
- **Express-like API**: Familiar syntax for developers coming from Node.js
- **Zero Memory Allocation**: Efficient request handling
- **Built-in Middleware**: Easy to add logging, CORS, recovery

**Alternative Considered:** Gin (rejected because Fiber has better performance benchmarks)

---

### 2. SQLC (Database Access)

**Why SQLC over ORMs like GORM?**
- **Type Safety**: Generates Go code from SQL at compile-time - catches errors before runtime
- **Performance**: No reflection overhead, just raw SQL performance
- **SQL Control**: Write actual SQL queries, maintain full control
- **No Magic**: Clear, predictable behavior unlike ORMs with hidden queries
- **Migration-Friendly**: Separate SQL migrations from query generation

**Alternative Considered:** GORM (rejected due to performance overhead and lack of type safety)

**Example Benefit:**
```sql
-- This SQL query
-- name: GetUserByID :one
SELECT id, name, dob FROM users WHERE id = $1;

-- Becomes this type-safe Go function
func (q *Queries) GetUserByID(ctx context.Context, id int32) (User, error)
```

---

### 3. PostgreSQL (Database)

**Why PostgreSQL over MySQL or MongoDB?**
- **DATE Type**: Native `DATE` type perfect for storing birthdays (requirement)
- **ACID Compliance**: Reliable transactions
- **JSON Support**: Can extend with JSON fields later if needed
- **Maturity**: Battle-tested in production environments

---

### 4. Uber Zap (Logging)

**Why Uber Zap over standard `log` package?**
- **Structured Logging**: JSON-formatted logs easy to parse and search
- **Performance**: Zero-allocation logging in production
- **Context Fields**: Add request ID, user ID, etc. to every log
- **Log Levels**: Info, Error, Debug, Warn for better filtering

**Example:**
```go
logger.Info("User created", "userId", 123, "name", "Alice")
// Output: {"timestamp":"...","level":"info","msg":"User created","userId":123,"name":"Alice"}
```

---

### 5. go-playground/validator (Input Validation)

**Why this validator?**
- **Struct Tags**: Declarative validation rules on model structs
- **Custom Validators**: Can add custom validation logic
- **Error Messages**: Detailed validation error feedback

```go
type CreateUserRequest struct {
    Name string `json:"name" validate:"required,min=1,max=255"`
    DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}
```

---

## 🎯 Key Design Decisions

### 1. Dynamic Age Calculation (Core Requirement)

**Decision:** Age is calculated on-the-fly using Go's `time` package, never stored in the database.

**Reasoning:**
- **Always Accurate**: Age updates automatically as time passes
- **Data Integrity**: No stale data - single source of truth (DOB)
- **Storage Efficiency**: Don't store derived data
- **Requirement Compliance**: Assignment explicitly requires dynamic calculation

**Implementation:**
```go
func CalculateAge(dob time.Time) int {
    now := time.Now()
    age := now.Year() - dob.Year()
    
    // Birthday hasn't occurred yet this year
    if now.Month() < dob.Month() || 
       (now.Month() == dob.Month() && now.Day() < dob.Day()) {
        age--
    }
    
    return age
}
```

**Edge Cases Handled:**
- Leap years (handled automatically by `time.Time`)
- Birthday not yet occurred in current year
- Time zones (using server's timezone consistently)

---

### 2. Repository Pattern

**Decision:** Wrapped SQLC-generated code with a Repository interface.

**Why?**
- **Abstraction**: Service layer doesn't know about SQLC
- **Testing**: Easy to create mock repositories
- **Future-Proofing**: Can switch database libraries without changing service layer
- **Context Propagation**: Centralized context handling

```go
type UserRepository interface {
    CreateUser(ctx context.Context, name string, dob time.Time) (*sqlc.User, error)
    GetUserByID(ctx context.Context, id int32) (*sqlc.User, error)
    // ... other methods
}
```

---

### 3. Middleware Stack

**Decision:** Implemented middleware for cross-cutting concerns.

**Order Matters:**
1. **Recovery**: Catch panics first (prevents server crashes)
2. **RequestID**: Generate unique ID for request tracking
3. **Logger**: Log every request with duration
4. **CORS**: Enable cross-origin requests

**RequestID Middleware Benefit:**
- Track requests across distributed logs
- Debug issues by searching for specific request ID
- Added to response headers (`X-Request-ID`)

**Request Duration Logging:**
```go
start := time.Now()
// ... process request
duration := time.Since(start)
logger.Info("Request completed", "duration_ms", duration.Milliseconds())
```

---

### 4. Separation of Models

**Decision:** Separate database models from API request/response models.

**Why?**
- **API Flexibility**: Response includes calculated fields (age) not in database
- **Validation**: API models have validation tags, DB models don't
- **Evolution**: Can change API without changing database schema
- **Security**: Hide internal database fields from API responses

```go
// Database model (generated by SQLC)
type User struct {
    ID        int32
    Name      string
    Dob       time.Time
    CreatedAt sql.NullTime
    UpdatedAt sql.NullTime
}

// API response model
type UserResponse struct {
    ID   int32  `json:"id"`
    Name string `json:"name"`
    DOB  string `json:"dob"`
    Age  int    `json:"age"`  // Calculated field!
}
```

---

### 5. Pagination Implementation

**Decision:** Added pagination to the list users endpoint.

**Why?**
- **Performance**: Don't load thousands of users at once
- **UX**: Better for frontend applications
- **Scalability**: Handles large datasets efficiently
- **Bonus Requirement**: Demonstrates advanced API design

**Query Parameters:**
- `page`: Current page number (default: 1)
- `page_size`: Items per page (default: 10, max: 100)

**Response Metadata:**
```json
{
  "users": [...],
  "total": 150,
  "page": 2,
  "page_size": 10,
  "total_pages": 15
}
```

---

### 6. Error Handling Strategy

**Decision:** Consistent error responses with proper HTTP status codes.

**Status Code Usage:**
- `200 OK`: Successful GET requests
- `201 Created`: Successful POST requests
- `204 No Content`: Successful DELETE (no response body)
- `400 Bad Request`: Validation errors, invalid input
- `404 Not Found`: Resource doesn't exist
- `500 Internal Server Error`: Unexpected server errors

**Error Response Format:**
```json
{
  "error": "User not found",
  "details": {
    "field": "validation error message"
  }
}
```

---

### 7. Date Format Standardization

**Decision:** Use ISO 8601 date format (`YYYY-MM-DD`) consistently.

**Why?**
- **International Standard**: Widely recognized format
- **Unambiguous**: No confusion between MM/DD and DD/MM
- **Sortable**: Lexicographic sorting works correctly
- **Go Compatibility**: Matches Go's `time` package reference layout

**Validation:**
```go
validate:"datetime=2006-01-02"  // Go's reference date format
```

---

## 🐳 Docker & DevOps Decisions

### 1. Multi-Stage Docker Build

**Decision:** Used multi-stage Dockerfile with separate build and runtime stages.

**Why?**
- **Small Image**: Final image ~20MB (vs 300MB+ with full Go toolchain)
- **Security**: Runtime image has minimal attack surface
- **Build Caching**: Dependencies cached separately from source code
- **Fast Rebuilds**: Only rebuild changed layers

```dockerfile
FROM golang:1.24-alpine AS builder  # Build stage
# ... compile application

FROM alpine:latest                   # Runtime stage
COPY --from=builder /app/server .   # Only copy binary
```

---

### 2. Docker Compose Architecture

**Decision:** Single compose file with app + database.

**Services:**
1. **PostgreSQL Container**: Database with auto-initialization
2. **App Container**: Go application with health check dependency

**Why?**
- **One Command Deploy**: `docker-compose up -d` and everything works
- **Auto-Migration**: SQL migration runs when PostgreSQL starts
- **Network Isolation**: Services communicate via internal network
- **Volume Persistence**: Database data survives container restarts
- **Health Checks**: App waits for database to be ready

---

### 3. Port Mapping Strategy

**Decision:** PostgreSQL on 5433, App on 3000.

**Why?**
- **Avoid Conflicts**: Many developers have local PostgreSQL on 5432
- **Standard App Port**: 3000 is common for development servers
- **Flexible**: Easy to change in docker-compose.yml

---

## 🔒 Security & Best Practices

### 1. Environment Variables

**Decision:** All configuration via environment variables, never hardcoded.

**Why?**
- **12-Factor App**: Follow cloud-native best practices
- **Security**: Secrets not in source code
- **Flexibility**: Different configs for dev/staging/prod
- **Docker-Friendly**: Easy to pass via docker-compose or Kubernetes

### 2. Context Propagation

**Decision:** Pass `context.Context` through all layers.

**Why?**
- **Cancellation**: Can cancel long-running operations
- **Timeouts**: Set deadlines for database queries
- **Request Tracing**: Propagate request metadata
- **Best Practice**: Standard Go idiom for request-scoped operations

### 3. Graceful Shutdown

**Decision:** Handle SIGTERM/SIGINT for clean shutdown.

**Why?**
- **In-Flight Requests**: Complete ongoing requests before shutdown
- **Resource Cleanup**: Close database connections properly
- **Zero Downtime**: Important for production deployments
- **Container-Friendly**: Kubernetes/Docker send SIGTERM before killing

---

## 📊 Performance Considerations

### 1. Database Indexing

**Decision:** Added index on `name` field.

**Why?**
- **Search Performance**: If we add name-based search later
- **Low Cost**: Minimal overhead on inserts
- **Future-Proofing**: Better to have it from the start

### 2. Connection Pooling

**Decision:** Use default `database/sql` connection pool.

**Why?**
- **Reuse Connections**: Don't create new connection per request
- **Concurrency**: Handle multiple requests efficiently
- **Resource Management**: Automatic connection lifecycle

---

## 🧪 Testing Strategy (For Future)

**Recommendations for testing:**

1. **Unit Tests**: Test age calculation logic in isolation
2. **Repository Tests**: Use testcontainers with real PostgreSQL
3. **Handler Tests**: Mock service layer, test HTTP responses
4. **Integration Tests**: Test full stack with Docker Compose

---

## 📝 Code Organization Philosophy

### File Naming
- `user_handler.go`, `user_service.go`, `user_repository.go`
- Clear indication of what each file contains
- Consistent naming pattern across layers

### Package Structure
- `internal/`: Not importable by external projects (Go convention)
- Each layer in separate package for clear boundaries
- `cmd/server/`: Application entry point separate from library code

---

## 🎓 Learning Value

This project demonstrates:

1. **Clean Architecture** in Go
2. **Type-safe Database Access** with SQLC
3. **RESTful API Design** best practices
4. **Docker Containerization** for Go applications
5. **Middleware Pattern** for cross-cutting concerns
6. **Dependency Injection** for testable code
7. **Structured Logging** for production systems
8. **Environment-Based Configuration** for 12-factor apps

---

## 🔮 Future Enhancements (Not Implemented)

If extending this project, consider:

1. **Authentication/Authorization**: JWT tokens, API keys
2. **Rate Limiting**: Prevent API abuse
3. **Caching**: Redis for frequently accessed users
4. **Metrics**: Prometheus for monitoring
5. **API Versioning**: `/v1/`, `/v2/` endpoints
6. **GraphQL**: Alternative to REST
7. **Unit Tests**: Comprehensive test coverage
8. **CI/CD Pipeline**: GitHub Actions for automated testing/deployment

---

## ✅ Conclusion

Every decision in this project was made with **production-readiness**, **maintainability**, and **scalability** in mind. The architecture allows for easy testing, modification, and extension while following Go best practices and industry standards.

The core requirement—dynamic age calculation—is implemented efficiently and correctly, updating automatically as time passes without requiring any database updates or background jobs.
