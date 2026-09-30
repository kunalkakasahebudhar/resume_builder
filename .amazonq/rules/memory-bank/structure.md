# Project Structure — ResumeForge

## Top-Level Layout
```
resume_builder/
├── go_backend/          # Go REST API server
├── frontend_admin/      # Flutter admin portal (multi-platform)
├── frontend_userside/   # Flutter user portal (multi-platform)
├── docs/                # API requirements and Swagger docs
└── .amazonq/rules/      # Amazon Q memory bank
```

## go_backend/
```
cmd/api/main.go          # Entry point — wires modules, starts Gin server
common/
  config/config.go       # Env-based config loading
  constants/             # HTTP status codes, message strings
  database/connection.go # GORM MySQL connection
  errors/                # Custom error types + Gin error handler
  middleware/            # auth, cors, logger, rate_limit, recovery
  utils/                 # jwt, otp, password, response, validator, file
internal/
  auth/                  # Register, login, OTP, refresh token
  resume/                # Resume CRUD + section management
  template/              # Template listing
migrations/              # DB migration scripts
```

### Backend Architectural Pattern
- Feature modules: each domain (auth, resume, template) has handler / service / repository / interfaces / module / route files
- Dependency injection via module constructors
- Repository pattern separates DB access from business logic
- Common utilities shared across all modules

## frontend_admin/ & frontend_userside/
Both Flutter apps share the same internal structure:
```
lib/
  main.dart              # App entry point
  app/
    app.dart             # Root widget
    router/              # go_router route definitions
    theme/               # ThemeData
  core/
    network/             # Dio HTTP client setup
    storage/             # shared_preferences wrappers
    utils/               # helpers
    widgets/             # shared UI components
  features/
    admin/ or user/      # Feature screens and logic (Riverpod providers)
```

### Flutter Architectural Pattern
- Riverpod for state management
- go_router for declarative routing
- Dio for HTTP with interceptors
- Feature-first folder organization under `features/`

## Key Relationships
- frontend_userside ↔ go_backend: REST API (auth, resumes, templates, AI tools)
- frontend_admin ↔ go_backend: REST API (admin template/user management)
- go_backend ↔ MySQL: GORM ORM
