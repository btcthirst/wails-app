# Implementation Path

## Completed Steps

### Authorization
- [x] Research existing codebase for auth-related code
- [x] Create Implementation Plan
- [x] Backend: Create User entity and repository
- [x] Backend: Implement AuthService (Login, Logout, Check)
- [x] Frontend: Create Login Page
- [x] Frontend: Integrate Login with Backend
- [x] Verify Authorization Flow

### SQLite Integration
- [x] Add SQLite driver dependency
- [x] Implement Database Connection
- [x] Create User Repository (SQLite)
- [x] Update AuthService to use Repository
- [x] Initialize DB in main.go
- [x] Switch to github.com/mattn/go-sqlite3

### Goose Migrations
- [x] Add Goose dependency
- [x] Create SQL migration file
- [x] Update DB init to use Goose

### Cleanup
- [x] Remove HelloWorld.vue

### Registration
- [x] Backend: Add Register method to AuthService
- [x] Frontend: Create Register Component
- [x] Frontend: Integrate Registration Flow

### Logger
- [x] Add lumberjack dependency
- [x] Create logger package
- [x] Initialize logger in main.go
- [x] Replace standard log calls
