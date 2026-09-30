# Development Guidelines — ResumeForge

## Go Backend Patterns

### Module Structure (every feature follows this)
Each domain under `internal/` has exactly these files:
- `interfaces.go` — Repository and Service interfaces only
- `repository.go` — DB access implementing Repository interface
- `service.go` — Business logic implementing Service interface
- `handler.go` — Gin HTTP handlers, no business logic
- `module.go` — Constructor wiring (repo → service → handler)
- `route.go` — Route registration
- `models/` — Request/response/DB model structs

### Dependency Injection Pattern
```go
// module.go pattern
func Bootstrap(rg *gin.RouterGroup, db *gorm.DB) {
    repo := NewRepository(db)
    svc := NewService(repo)
    h := NewHandler(svc)
    RegisterRoutes(rg, h)
}
```

### Service Layer Pattern
- Services accept pointer-to-request structs: `func (s *service) DoThing(req *models.XRequest) (*models.XResponse, error)`
- Always check existence before mutation (FindByID → mutate → Update)
- Map domain errors to `apperrors.*` sentinel errors — never return raw DB errors
- Private struct `service` implements public `Service` interface
- Constructor returns the interface type: `func NewService(...) Service`

```go
// Standard service method pattern
func (s *service) UpdateResume(id string, userID uint, req *models.UpdateResumeRequest) (*models.ResumeResponse, error) {
    resume, err := s.repo.FindByID(id, userID)
    if err != nil {
        return nil, apperrors.ErrNotFound
    }
    // apply partial updates (only non-empty fields)
    if req.Title != "" { resume.Title = req.Title }
    resume.UpdatedAt = time.Now()
    if err := s.repo.Update(resume); err != nil {
        return nil, apperrors.ErrInternalServer
    }
    resp := models.ToResumeResponse(resume)
    return &resp, nil
}
```

### Handler Layer Pattern
- Bind JSON → call service → handle error or send success
- Use `c.ShouldBindJSON` for request binding
- On bind error: `utils.SendError(c, http.StatusBadRequest, err.Error())`
- On service error: `apperrors.Handle(c, err)` (maps sentinel errors to HTTP codes)
- On success: `utils.SendSuccess(c, statusCode, constants.MsgXxx, data)`

```go
func (h *Handler) Create(c *gin.Context) {
    var req models.CreateRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.SendError(c, http.StatusBadRequest, err.Error())
        return
    }
    resp, err := h.svc.Create(&req)
    if err != nil {
        apperrors.Handle(c, err)
        return
    }
    utils.SendSuccess(c, http.StatusCreated, constants.MsgCreated, resp)
}
```

### API Response Shape
All responses use `utils.APIResponse`:
```json
{ "success": true,  "message": "...", "data": { ... } }
{ "success": false, "message": "..." }
```
Never construct raw `gin.H{}` responses — always use `utils.SendSuccess` / `utils.SendError`.

### Error Handling
- Sentinel errors defined in `common/errors/errors.go` as package-level `var`
- Import alias: `apperrors "resume_builder/common/errors"`
- `apperrors.Handle(c, err)` maps sentinel → HTTP status automatically
- Ignore non-critical cleanup errors with `_ = s.repo.DeleteOTPsByEmail(email)`

### Config Access
- Global singleton: `config.App.*`
- Loaded once at startup via `config.Load()`
- All env vars have fallback defaults in `getEnv` / `getEnvInt`

### Naming Conventions
- Packages: lowercase single word matching directory name (`auth`, `resume`, `config`)
- Interfaces: PascalCase without `I` prefix (`Service`, `Repository`, `EmailService`)
- Private implementations: camelCase (`service`, `repository`)
- Constructors: `New<Type>` returning the interface
- Model converters: `To<ResponseType>` functions (e.g., `models.ToResumeResponse`)
- UUID for string IDs: `uuid.NewString()`

### Route Grouping
```go
// All routes under /api/v1
api := r.Group("/api/v1")
auth.Bootstrap(api, database.DB)
resume.Bootstrap(api, database.DB)
```

### Middleware Stack (applied globally in order)
1. `middleware.Recovery()` — panic recovery
2. `middleware.Logger()` — request logging
3. `middleware.CORS()` — CORS headers
4. `middleware.RateLimit()` — rate limiting
5. `middleware.Auth()` — JWT auth (applied per-route group)

---

## Flutter Frontend Patterns

### State Management
- Use Riverpod providers for all state
- Feature logic lives under `features/<domain>/`
- Shared widgets in `core/widgets/`

### HTTP Client
- Dio instance configured in `core/network/`
- Use interceptors for auth token injection and error handling

### Routing
- go_router for all navigation
- Route definitions in `app/router/`

### Storage
- shared_preferences wrapped in `core/storage/` — never use directly

### Project Conventions
- Feature-first folder structure under `lib/features/`
- `app/theme/` for all ThemeData — no inline colors or text styles
- `app/constants/` for string constants
- Dart SDK ^3.11.1, Flutter material design enabled
