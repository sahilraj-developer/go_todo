# Todo API - Basics & Architecture Guide

## Project Overview

This is a **RESTful Todo API** built with Go that demonstrates a clean, modular architecture. It uses **MongoDB** as the database and **Gorilla Mux** for routing.

---

## Architecture & Project Structure

```
d:\go\3/
├── main.go                    # Application entry point
├── go.mod                     # Go module dependencies
├── README.md                  # This file
├── server/
│   ├── database/
│   │   └── database.go       # MongoDB connection & initialization
│   ├── handlers/
│   │   └── handlers.go       # HTTP request handlers (CRUD logic)
│   ├── middleware/
│   │   └── middleware.go     # HTTP middleware (logging)
│   ├── models/
│   │   └── models.go         # Data structures
│   └── router/
│       └── router.go         # Route definitions & setup
```

---

## How It Works: Complete Flow

### 1. **Application Startup** (`main.go`)
```go
func main() {
    r := router.New()  // Initialize router with all routes
    log.Println("listening on :8080")
    http.ListenAndServe(":8080", r)  // Start HTTP server
}
```
- The app starts by calling `router.New()` which sets up all HTTP routes
- Server listens on port `8080`
- All incoming requests pass through the middleware then to handlers

---

### 2. **Database Connection** (`server/database/database.go`)

**When the app starts:**
1. `init()` function runs automatically (before `main()`)
2. Creates MongoDB client connection to `localhost:27017`
3. Connects to database `test` and collection `todolist`
4. Exports `Collection` variable for handlers to use

```
MongoDB Server (localhost:27017)
    ↓
    └─→ Database: "test"
            ↓
            └─→ Collection: "todolist"
                    ↓
                    └─→ Stores documents like:
                        {
                          "_id": ObjectId(...),
                          "title": "Buy groceries",
                          "status": false
                        }
```

---

### 3. **Data Model** (`server/models/models.go`)

Defines the structure of a Todo item:

```go
type ToDoList struct {
    ID     primitive.ObjectID  // Unique MongoDB ID
    Title  string              // Task description
    Status bool                // true = completed, false = pending
}
```

---

### 4. **Request Routing** (`server/router/router.go`)

Routes requests to the appropriate handler:

```
Incoming HTTP Request
    ↓
Middleware (Logging) - logs method & path
    ↓
Gorilla Mux Router - matches route
    ↓
Handler Function - processes request
    ↓
Response (JSON)
```

**Available Routes:**

| Method | Endpoint | Handler | Action |
|--------|----------|---------|--------|
| GET | `/api/tasks` | GetAllTask | Fetch all tasks |
| POST | `/api/tasks` | CreateTask | Create new task |
| PUT | `/api/tasks/{id}/complete` | TaskComplete | Mark task as done |
| PUT | `/api/tasks/{id}/undo` | UndoTask | Mark task as pending |
| DELETE | `/api/tasks/{id}` | DeleteTask | Delete one task |
| DELETE | `/api/tasks/all` | DeleteAllTask | Delete all tasks |
| GET | `/` | Health Check | Server health |

---

### 5. **Request Handling** (`server/handlers/handlers.go`)

Each handler follows this pattern:

**Example: GET /api/tasks (GetAllTask)**

```
1. Set response headers (Content-Type, CORS)
   ↓
2. Query MongoDB collection: collection.Find(filter)
   ↓
3. Decode results from BSON to Go structs
   ↓
4. Encode results to JSON
   ↓
5. Send response to client
```

**Example: POST /api/tasks (CreateTask)**

```
1. Parse JSON body → models.ToDoList struct
   ↓
2. Insert into MongoDB: collection.InsertOne()
   ↓
3. Return created task as JSON
```

**Example: PUT /api/tasks/{id}/complete (TaskComplete)**

```
1. Extract ID from URL: mux.Vars(r)["id"]
   ↓
2. Convert to MongoDB ObjectID
   ↓
3. Create filter: {"_id": objectId}
   ↓
4. Create update: {"$set": {"status": true}}
   ↓
5. Execute: collection.UpdateOne(filter, update)
   ↓
6. Return updated count
```

---

### 6. **Middleware** (`server/middleware/middleware.go`)

Logs every incoming request:

```go
Logging Middleware:
    Receives request
    ↓
    Prints: GET /api/tasks
    ↓
    Calls next handler
    ↓
    Returns response
```

---

## Complete Request-Response Flow Example

### Creating a new task:

```
Client Request:
    POST /api/tasks
    Content-Type: application/json
    {
        "title": "Learn Go",
        "status": false
    }

        ↓
    [main.go starts server]
        ↓
    [router.New() sets up routes]
        ↓
    [Request hits Logging Middleware]
        ↓
    [Middleware logs: "POST /api/tasks"]
        ↓
    [Router matches route to CreateTask handler]
        ↓
    [CreateTask handler]:
        ├─ Parse JSON body
        ├─ Insert into MongoDB
        ├─ Set response headers
        └─ Encode result to JSON
        ↓
    [Response to client]:
    200 OK
    Content-Type: application/json
    {
        "id": "60d5ec4c9b1234567890abcd",
        "title": "Learn Go",
        "status": false
    }
```

---

## MongoDB Query Examples

### Get all tasks
```javascript
db.todolist.find({})
```

### Create a task
```javascript
db.todolist.insertOne({
    "title": "Buy groceries",
    "status": false
})
```

### Mark task as complete
```javascript
db.todolist.updateOne(
    { "_id": ObjectId("60d5ec4c9b1234567890abcd") },
    { "$set": { "status": true } }
)
```

### Delete a task
```javascript
db.todolist.deleteOne({ "_id": ObjectId("60d5ec4c9b1234567890abcd") })
```

---

## Dependencies

- **go.mongodb.org/mongo-driver** - MongoDB driver
- **github.com/gorilla/mux** - HTTP router
- **Go 1.25.0**

---

## Run the Project

### Prerequisites
- MongoDB running on `localhost:27017`
- Go 1.25.0+

### Commands

```bash
# Install dependencies
go mod tidy

# Build the project
go build ./...

# Run the server
go run .

# Or directly run the compiled binary
.\3.exe
```

### Test an endpoint

```bash
# Get all tasks
curl http://localhost:8080/api/tasks

# Create a task
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn Go","status":false}'

# Mark task as complete (replace ID with actual task ID)
curl -X PUT http://localhost:8080/api/tasks/60d5ec4c9b1234567890abcd/complete

# Delete a task
curl -X DELETE http://localhost:8080/api/tasks/60d5ec4c9b1234567890abcd
```

---

## Key Concepts Used

1. **Modular Architecture** - Each responsibility in its own package
2. **Dependency Injection** - Database connection shared via package variable
3. **RESTful API** - Standard HTTP methods (GET, POST, PUT, DELETE)
4. **Middleware** - Cross-cutting concerns (logging)
5. **CORS** - Allows requests from any origin
6. **Error Handling** - Checks errors at each step
7. **Context** - Used for MongoDB operations (cancellation, timeouts)

---

## Improvement Ideas

- [ ] Add authentication (JWT)
- [ ] Add request validation
- [ ] Add error response structure
- [ ] Add database connection pooling
- [ ] Add unit tests
- [ ] Add API documentation (Swagger)
- [ ] Implement graceful shutdown
- [ ] Add environment configuration file

