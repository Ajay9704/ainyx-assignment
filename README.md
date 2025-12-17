# User Management API

A RESTful API built with GoFiber for managing users with dynamic age calculation.

## Project Structure

I've organized this project following clean architecture principles:

```
.
├── cmd/
│   └── server/
│       └── main.go          # Entry point
├── config/                  # Configuration handling
├── db/                      # Database related files
│   ├── migrations/          # Database migrations
│   ├── queries/             # SQL queries
│   └── sqlc/               # Generated SQLC code
├── internal/
│   ├── handler/            # HTTP handlers
│   ├── repository/         # Database repository layer
│   ├── service/            # Business logic
│   ├── routes/             # Route registration
│   ├── middleware/         # Custom middleware
│   ├── models/             # Data models
│   └── logger/             # Logging setup
└── Dockerfile              # Docker configuration
```

## Why Dynamic Age Calculation?

I chose to calculate age dynamically rather than storing it in the database because:

1. **Data Integrity**: Age changes over time, so storing it would require constant updates
2. **Accuracy**: Calculating on-demand ensures the age is always accurate
3. **Storage Efficiency**: No redundant data storage
4. **Consistency**: Eliminates the possibility of stale age data

The age calculation handles:
- Leap years automatically through Go's time package
- Birthdays that haven't occurred yet this year
- Edge cases around month and day boundaries

## API Endpoints

### Create User
```
POST /api/users
```
Request Body:
```json
{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Get User by ID
```
GET /api/users/{id}
```
Response:
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 33
}
```

### Update User
```
PUT /api/users/{id}
```
Request Body:
```json
{
  "name": "Alice Smith",
  "dob": "1990-05-10"
}
```

### Delete User
```
DELETE /api/users/{id}
```

## Getting Started

### Prerequisites
- Go 1.24+
- PostgreSQL
- Docker (optional)

### Environment Variables
```
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=userdb
DB_SSL_MODE=disable
```

### Running Locally

1. **Install dependencies**:
   ```bash
   go mod tidy
   ```

2. **Run database migrations**:
   ```bash
   # Install migrate tool if not already installed
   go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
   
   # Run migrations
   migrate -database "postgres://postgres:password@localhost:5432/userdb?sslmode=disable" -path db/migrations up
   ```

3. **Generate SQLC code**:
   ```bash
   # Install sqlc if not already installed
   go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
   
   # Generate code
   sqlc generate
   ```

4. **Start the server**:
   ```bash
   go run cmd/server/main.go
   ```

### Using Docker

1. **Build the image**:
   ```bash
   docker build -t user-api .
   ```

2. **Run the container**:
   ```bash
   docker run -p 8080:8080 user-api
   ```

## Testing

Run unit tests:
```bash
go test ./...
```

## Key Features

- **Clean Architecture**: Separation of concerns with distinct layers
- **Validation**: Request validation using go-playground/validator
- **Logging**: Structured logging with Uber Zap
- **Middleware**: Request ID injection, duration logging, panic recovery
- **Graceful Shutdown**: Proper cleanup on termination signals
- **Error Handling**: Comprehensive error handling throughout
- **Containerization**: Docker support for easy deployment

## Design Decisions

1. **Repository Pattern**: Abstracted database operations for testability
2. **Service Layer**: Contains business logic (age calculation) separate from HTTP concerns
3. **Handler Layer**: Only responsible for HTTP request/response handling
4. **Dependency Injection**: Loose coupling between components
5. **Structured Logging**: Human-readable logs for debugging and monitoring
6. **Validation**: Centralized request validation with clear error messages

This architecture makes the application maintainable, testable, and scalable.