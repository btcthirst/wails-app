# Project Recommendations

## Security
- ~~**Password Hashing**: Currently, passwords are stored in plain text. Implement hashing (e.g., using `bcrypt` or `argon2`) before storing passwords in the database.~~
- **Input Validation**: Add validation for registration and login inputs to prevent injection attacks and ensure data integrity.

## Frontend Architecture
- **Vue Router**: Implement `vue-router` to manage navigation between screens (Login, Register, Dashboard) instead of using conditional rendering in `App.vue`.
- **State Management**: Integrate `Pinia` for better state management, especially for user sessions and global application state.
- **UI Component Library**: Consider using a UI library like PrimeVue, Vuetify, or Element Plus to speed up development and ensure a consistent design.

## Backend Architecture
- **Configuration Management**: Move configuration values (database path, log file path, etc.) to a configuration file or environment variables.
- **Context Propagation**: Update service and repository methods to accept `context.Context` for better control over cancellation and timeouts.
- **Error Handling**: Define custom error types for better error handling and presentation to the user.

## Testing
- **Unit Tests**: Add unit tests for backend services (`AuthService`) and repositories (`UserRepository`).
- **Frontend Tests**: Implement component tests using `Vitest` and `Vue Test Utils`.
- **Integration Tests**: Add integration tests to verify the interaction between the frontend and backend.

## DevOps
- **CI/CD**: Set up GitHub Actions for automated building, linting, and testing on push.
- **Linting**: Enforce code style using `golangci-lint` for Go and `ESLint`/`Prettier` for Vue.
