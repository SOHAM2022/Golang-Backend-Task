# 🚀 User API - Go Backend Development

A RESTful API built with Go for managing users with **dynamic age calculation** based on date of birth.

## ✨ Features

- ✅ Full CRUD operations for user management
- ✅ **Dynamic age calculation** using Go's `time` package (not stored in DB!)
- ✅ Type-safe database queries with **SQLC**
- ✅ Input validation with **go-playground/validator**
- ✅ Structured logging with **Uber Zap**
- ✅ Request ID tracking for debugging
- ✅ Request duration logging
- ✅ Pagination support
- ✅ Clean error handling with proper HTTP status codes

## 🛠️ Tech Stack

- **Go 1.25+** - Programming language
- **GoFiber** - Fast HTTP web framework
- **PostgreSQL** - Database
- **SQLC** - Type-safe SQL code generator
- **Uber Zap** - High-performance structured logging
- **go-playground/validator** - Request validation

## 🏗️ Architecture

```
Handler Layer (HTTP) 
    ↓
Service Layer (Business Logic + Age Calculation)
    ↓
Repository Layer (Database Operations)
    ↓
SQLC (Type-safe SQL)
    ↓
PostgreSQL Database
```

## 📁 Project Structure

```
├── cmd/server/           # Application entry point
├── config/               # Configuration management
├── db/
│   ├── migrations/       # SQL schema migrations
│   ├── queries/          # SQLC SQL queries
│   └── sqlc/             # Generated type-safe code
├── internal/
│   ├── handler/          # HTTP handlers
│   ├── logger/           # Logging setup
│   ├── middleware/       # Request ID, logging, CORS
│   ├── models/           # Request/response DTOs
│   ├── repository/       # Database operations
│   ├── routes/           # Route definitions
│   └── service/          # Business logic
├── .env.example          # Environment template
└── sqlc.yaml             # SQLC configuration
```

## 🚀 Quick Start

### Option 1: Using Docker (Recommended) 🐳

**Prerequisites:** Docker and Docker Compose installed

1. **Clone the repository**
```bash
git clone <your-repo-url>
cd "Go - Backend Development Task"
```

2. **Start the application**
```bash
docker-compose up -d
```

That's it! The application and PostgreSQL database will start automatically.
- API: `http://localhost:3000`
- Database: `localhost:5433` (mapped to avoid conflict with local PostgreSQL)

**Note:** If you don't have a local PostgreSQL running, you can change port `5433` back to `5432` in `docker-compose.yml`.

3. **View logs**
```bash
docker-compose logs -f app
```

4. **Stop the application**
```bash
docker-compose down
```

5. **Stop and remove volumes (clean slate)**
```bash
docker-compose down -v
```

---

### Option 2: Local Development (Without Docker)

**Prerequisites:** Go 1.25+, PostgreSQL, SQLC

1. **Clone the repository**
```bash
git clone <your-repo-url>
cd "Go - Backend Development Task"
```

2. **Install dependencies**
```bash
go mod download
```

3. **Setup PostgreSQL database**
```bash
createdb userdb
psql -d userdb -f db/migrations/001_create_users_table.sql
```

4. **Configure environment**
```bash
cp .env.example .env
# Edit .env with your database credentials
```

5. **Run the server**
```bash
go run cmd/server/main.go
```

Server will start at `http://localhost:3000`

## 📌 API Endpoints

Base URL: `http://localhost:3000/api/v1`

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/users` | Create new user |
| GET | `/users/:id` | Get user by ID (with calculated age!) |
| GET | `/users?page=1&page_size=10` | List all users with pagination |
| PUT | `/users/:id` | Update user |
| DELETE | `/users/:id` | Delete user |

### Example: Create User

**Request:**
```bash
POST /api/v1/users
Content-Type: application/json

{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

**Response (201 Created):**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

### Example: Get User

**Request:**
```bash
GET /api/v1/users/1
```

**Response (200 OK):**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

**Note:** Age is calculated **dynamically** every time - it's never stored in the database!

## 🎯 Key Implementation Details

### Dynamic Age Calculation

```go
func CalculateAge(dob time.Time) int {
    now := time.Now()
    age := now.Year() - dob.Year()
    
    // Adjust if birthday hasn't occurred this year yet
    if now.Month() < dob.Month() || 
       (now.Month() == dob.Month() && now.Day() < dob.Day()) {
        age--
    }
    
    return age
}
```

Age is computed on-the-fly using Go's `time` package - ensuring it's always current!

### Type-Safe Database Queries

Using **SQLC**, SQL queries are converted to type-safe Go code at compile time:

```sql
-- name: GetUserByID :one
SELECT id, name, dob FROM users WHERE id = $1;
```

Becomes:
```go
func (q *Queries) GetUserByID(ctx context.Context, id int32) (User, error)
```

No runtime errors from typos in SQL!

## ✅ Requirements Checklist

- ✅ Store `dob` in database as DATE
- ✅ Return `age` calculated dynamically using `time` package
- ✅ Use SQLC for database access layer
- ✅ Validate inputs with `go-playground/validator`
- ✅ Log key actions with Uber Zap
- ✅ Clean HTTP status codes and error handling
- ✅ **Bonus:** Pagination for list endpoint
- ✅ **Bonus:** Request ID injection in responses (X-Request-ID header)
- ✅ **Bonus:** Request duration logging

## 🧪 Testing

Use Postman, cURL, or the included test script:

```bash
# Using cURL
curl -X POST http://localhost:3000/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","dob":"1990-05-10"}'

# Get user (notice the calculated age!)
curl http://localhost:3000/api/v1/users/1
```

## � Docker Commands

```bash
# Build and start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down

# Rebuild after code changes
docker-compose up -d --build

# Remove all data (fresh start)
docker-compose down -v

# Execute commands in running container
docker-compose exec app sh
```

## 📝 Environment Variables

```env
DB_HOST=localhost          # Use 'postgres' when running with Docker
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=userdb
SERVER_PORT=3000
```

**Note:** When using Docker Compose, environment variables are configured automatically in `docker-compose.yml`.

## 🔧 Development

Generate SQLC code after modifying SQL queries:

```bash
sqlc generate
```

### Local Development Workflow

1. Make code changes
2. Run `go run cmd/server/main.go` to test locally
3. Or rebuild Docker: `docker-compose up -d --build`


