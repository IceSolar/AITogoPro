# AGENTS.md — goTweets

## Project Overview

Go REST API for tweets/posts using Gin framework, MySQL, and JWT authentication. Follows clean architecture: Handler → Service → Repository, organized by feature domain (`post`, `comment`, `user`).

- **Module**: `go-tweets`
- **Go version**: 1.23.4
- **Framework**: Gin (`github.com/gin-gonic/gin`)
- **Database**: MySQL via `database/sql` (no ORM)
- **Auth**: JWT (`github.com/golang-jwt/jwt/v5`) + bcrypt

## Build & Run

```bash
go build -o go-tweets ./cmd/   # Build binary (use -o to avoid dir conflict)
go run ./cmd/main.go           # Run dev server (requires .env with MySQL config)
```

No Makefile or Dockerfile exists. App reads config from `.env` via godotenv.

## Testing

No test files exist yet. Use standard `testing` package. Commands:

```bash
go test ./...                                          # Run all tests
go test -v ./internal/service/post/                    # Tests in one package
go test -run TestCreatePost ./internal/service/post/   # Single test by name
go test -v -count=1 ./...                              # No cache, verbose
```

When writing tests, mock interfaces (`IPostService`, `IUserRepository`, etc.) — the architecture is designed for it.

## Linting & Formatting

No linter config exists. Run these before committing:

```bash
gofmt -w .                          # Format code
go vet ./...                         # Static analysis
goimports -w .                       # Format + organize imports (if installed)
```

If `golangci-lint` is installed: `golangci-lint run ./...`

## Swagger / API Docs

API documentation is auto-generated using [swaggo/swag](https://github.com/swaggo/swag). Swagger UI is served at `/swagger/index.html`.

```bash
~/go/bin/swag init -g cmd/main.go -o docs   # Regenerate docs after changing annotations
```

- Annotations live as comments above each handler function (e.g. `// @Summary`, `// @Router`)
- DTO structs in `internal/dto/` get schema definitions via `// Description` comments
- Generated files: `docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml`
- Use `dto.MessageResponse` (not `gin.H`) in swagger `@Success`/`@Failure` annotations

## Code Style

### Imports

Group imports in this order, separated by blank lines:
1. Standard library
2. Third-party (`github.com/...`)
3. Internal project (`go-tweets/...`)

Alias conventions for internal imports:
- Handlers: `postHandler "go-tweets/internal/handler/post"`
- Services: `postSrv "go-tweets/internal/service/post"`
- Repositories: `postRepo "go-tweets/internal/repository/post"`

### Naming

| Element | Convention | Example |
|---------|-----------|---------|
| Interfaces | `I` prefix, PascalCase | `IPostService`, `IUserRepository` |
| Structs | PascalCase | `PostModel`, `UserRepository` |
| Constructors | `New` prefix | `NewHandler`, `NewPostService` |
| Files | snake_case | `create_post.go`, `get_all_post.go` |
| Unexported fields | camelCase | `postRepo`, `cfg` |
| JSON tags | snake_case | `json:"post_id"`, `json:"refresh_token"` |
| Error messages | lowercase, no punctuation | `"tweet not found"`, `"user already exists"` |

### Error Handling

Services return `(result, statusCode int, error)` — HTTP status codes are determined in the service layer:

```go
func (s *postService) CreatePost(ctx context.Context, req *dto.CreateOrUpdatePostReq, userId int64) (int64, int, error) {
    if err != nil {
        return 0, http.StatusInternalServerError, err
    }
    return insertId, http.StatusCreated, nil
}
```

Handlers consume the status code directly: `c.JSON(statusCode, gin.H{"message": err.Error()})`

- Use `errors.New()` for simple errors
- Use `fmt.Errorf("...: %w", err)` for wrapping
- Handle `sql.ErrNoRows` explicitly in repositories

### Context

Pass `context.Context` through all layers. Extract in handlers via `c.Request.Context()`. Use `ExecContext`/`QueryContext`/`QueryRowContext` for DB calls.

### Variable Declarations

Use `var` blocks for multiple declarations within functions:

```go
var (
    ctx = c.Request.Context()
    req dto.CreateOrUpdatePostReq
)
```

### SQL

- Use `?` placeholders (MySQL style)
- Store queries as local string variables
- `QueryRowContext` for single rows, `QueryContext` for multiple

## Architecture

```
cmd/main.go              → Entry point, route wiring
internal/
  config/                → Env config loading
  dto/                   → Request/response structs
  handler/{post,comment,user}/  → HTTP handlers + route registration
  middleware/            → JWT auth middleware
  model/                 → Domain models (DB row structs)
  repository/{post,comment,user}/ → Data access (interface + impl)
  service/{post,comment,user}/    → Business logic (interface + impl)
pkg/                     → Shared utilities (DB connection, JWT, refresh tokens)
```

Each feature domain has: `handler.go` (routes) + one file per endpoint. Repository interfaces define all data methods; service interfaces define business operations.

## Known Issues to Be Aware Of

- Filename typo: `internal/middleware/middlerware.go`
- Function typo: `ConnectMyAQL` in `pkg/internalsql/mysql.go` (should be `ConnectMySQL`)
- Debug `fmt.Println` statements left in production code
- `store_post.go:12` — returns `0, nil` on error instead of `0, err` (bug)
- `.env` contains credentials and has no `.gitignore` to exclude it
