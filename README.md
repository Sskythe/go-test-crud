```
myapp/
├── main.go                    # Application entry point
├── models/
│   └── user.go               # User data model
├── database/
│   └── database.go           # Database connection and initialization
├── repository/
│   └── user_repository.go    # Data access layer (CRUD operations)
└── controllers/
    └── user_controller.go    # HTTP request handlers
```

## Prerequisites

- Go 1.21 or higher
- No additional dependencies required (pure Go implementation)

## Installation

1. **Clone or navigate to the project directory**:
   ```bash
   cd c:\Users\itzzs\OneDrive\Desktop\Golang\webapp\myapp
   ```

2. **Install dependencies**:
   ```bash
   go mod tidy
   ```

## Running the Application

Start the server:
```bash
go run .
```

The server will start on `http://localhost:8080`

You should see output like:
```
2026/02/08 11:06:46 Database initialized successfully
[GIN-debug] Listening and serving HTTP on :8080
```

## API Endpoints

### 1. Create User
**POST** `/users`

**Request Body**:
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "age": 30
}
```

**Example**:
```bash
curl -X POST http://localhost:8080/users -H "Content-Type: application/json" -d "{\"name\":\"John Doe\",\"email\":\"john@example.com\",\"age\":30}"
```

**Response** (201 Created):
```json
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "age": 30
}
```

---

### 2. Get All Users
**GET** `/users`

**Example**:
```bash
curl http://localhost:8080/users
```

**Response** (200 OK):
```json
[
  {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "age": 30
  },
  {
    "id": 2,
    "name": "Jane Smith",
    "email": "jane@example.com",
    "age": 25
  }
]
```

---

### 3. Get User by ID
**GET** `/users/:id`

**Example**:
```bash
curl http://localhost:8080/users/1
```

**Response** (200 OK):
```json
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "age": 30
}
```

---

### 4. Get User by Name
**GET** `/users/name/:name`

**Example**:
```bash
curl http://localhost:8080/users/name/John%20Doe
```

**Response** (200 OK):
```json
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "age": 30
}
```

---

### 5. Update User
**PUT** `/users/:id`

**Request Body**:
```json
{
  "name": "John Updated",
  "email": "john.updated@example.com",
  "age": 31
}
```

**Example**:
```bash
curl -X PUT http://localhost:8080/users/1 -H "Content-Type: application/json" -d "{\"name\":\"John Updated\",\"email\":\"john.updated@example.com\",\"age\":31}"
```

**Response** (200 OK):
```json
{
  "id": 1,
  "name": "John Updated",
  "email": "john.updated@example.com",
  "age": 31
}
```

---

### 6. Delete User
**DELETE** `/users/:id`

**Example**:
```bash
curl -X DELETE http://localhost:8080/users/1
```

**Response** (200 OK):
```json
{
  "message": "user deleted successfully"
}
```

## Error Responses

### 400 Bad Request
```json
{
  "error": "invalid user ID"
}
```

### 404 Not Found
```json
{
  "error": "user not found"
}
```

### 500 Internal Server Error
```json
{
  "error": "error message details"
}
```

## Database

The application uses SQLite as its database. The database file (`myapp.db`) is automatically created in the project directory when you first run the application.

### Database Schema

**users** table:
| Column | Type    | Constraints              |
|--------|---------|--------------------------|
| id     | INTEGER | PRIMARY KEY AUTOINCREMENT|
| name   | TEXT    | NOT NULL                 |
| email  | TEXT    | NOT NULL                 |
| age    | INTEGER |                          |

## Building for Production

To build a standalone executable:
```bash
go build -o myapp.exe
```

Then run:
```bash
./myapp.exe
```

## Testing with Postman

1. Import the following endpoints into Postman
2. Set the base URL to `http://localhost:8080`
3. Use the examples above for each endpoint

## Dependencies

- **github.com/gin-gonic/gin** - Web framework
- **modernc.org/sqlite** - Pure Go SQLite driver (no CGO required)

## Architecture

This application follows the MVC pattern:

- **Models** (`models/`): Define data structures
- **Controllers** (`controllers/`): Handle HTTP requests and responses
- **Repository** (`repository/`): Data access layer for database operations
- **Database** (`database/`): Database connection and initialization

## Troubleshooting

### Port already in use
If port 8080 is already in use, you can change it in `main.go`:
```go
router.Run(":8081")  // Change to any available port
```

### Database locked
If you get a "database is locked" error, make sure only one instance of the application is running.

## License

This is a simple educational project for learning Go and CRUD operations.

## Author

Created as a simple CRUD application example using Go, Gin, and SQLite.
