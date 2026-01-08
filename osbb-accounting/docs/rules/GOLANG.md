# Golang Rules and Guidelines

This document outlines the coding standards, conventions, and best practices for Golang development within this project. Adhering to these rules ensures code consistency, readability, and maintainability.

## 1. General Philosophy

- **Simplicity**: Prefer simple, straightforward code over clever, complex solutions.
- **Readability**: Code is read more often than it is written. Write code that is easy to understand.
- **Standardization**: Follow standard Go conventions as defined in [Effective Go](https://go.dev/doc/effective_go) and [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments).

## 2. Project Structure

We follow a standard Go project layout:

- **`main.go`**: The main application entry point.
- **`pkg/`**: Library code that is ok to use by external applications (if any).
- **`internal/`**: Private application and library code. This is where most of the business logic should reside to prevent import by other projects.
- **`frontend/`**: Contains the frontend source code (HTML/CSS/JS/TS).

## 3. Formatting and Style

- **Gofmt**: All Go code must be formatted using `gofmt` (or `goimports`).
- **Naming Conventions**:
  - **Package Names**: Short, concise, lowercase, single word. Avoid underscores or mixedCaps.
  - **Exported Identifiers**: Use `PascalCase`.
  - **Unexported Identifiers**: Use `camelCase`.
  - **Acronyms**: Keep acronyms consistent (e.g., `ServeHTTP`, `ID`, `URL`), not `ServeHttp`, `Id`, `Url`.
- **Imports**: Group imports into standard library, third-party, and internal project imports.

## 4. Error Handling

- **Explicit Checks**: Always check errors. Never ignore them using `_` unless you have a very good reason and document it.
- **Return Errors**: Functions should return errors rather than panicking. Panic only in `main` or `init` functions during startup if the application cannot proceed.
- **Wrapping**: Use `fmt.Errorf("...: %w", err)` to wrap errors with context. This allows the caller to unwrap and check the original error if needed.
- **Sentinel Errors**: Define exported error variables for specific error conditions that callers might need to check (e.g., `ErrNotFound`).

## 5. Logging

- **Structured Logging**: Use the standard `log/slog` package for structured logging.
- **Levels**: Use appropriate log levels (`Debug`, `Info`, `Warn`, `Error`).
- **Context**: Include relevant context (fields) in log messages to make debugging easier.

## 6. Testing

- **Table-Driven Tests**: Use table-driven tests for testing multiple scenarios of a single function.
- **Location**: Test files should be located next to the code they test, named `filename_test.go`.
- **Package**: Use `package foo_test` for black-box testing (testing only exported API) or `package foo` for white-box testing (testing internals).

## 7. Wails Specifics

- **Services**: Structs that are bound to the frontend should be clearly marked.
- **Context**: Be mindful of the context passed to Wails services.
- **Events**: Use typed events where possible.

## 8. Linters

- **golangci-lint**: We recommend using `golangci-lint` with standard linters enabled (`govet`, `errcheck`, `staticcheck`, etc.).
