# Code Standards

These standards describe how backend services are written.

## Project layout

Each service is its own Go module inside the `backend/` workspace (`backend/go.work`) and shares code through `backend/shared`.

```
backend/
├── go.work                 # Workspace including every service + shared
├── shared/                 # Code shared between services
│   ├── config/             # Environment configuration loading
│   ├── database/           # DB connection / teardown
│   ├── logging/            # slog logger factory
│   └── models/             # GORM models (single source of truth for the schema)
└── <service>/
    ├── Dockerfile
    ├── go.mod              # module backend/<service>, replace backend/shared => ../shared
    ├── main.go             # Bootstrapping only
    ├── routes/             # Route registration + dependency wiring
    ├── controllers/        # HTTP layer
    ├── services/           # Business logic
    └── repositories/       # Database access
```

- The module name is `backend/<service>`; the shared module is referenced as `backend/shared` with a `replace` directive pointing to `../shared`.
- One file per resource per layer, named `<resource>_<layer>.go`, e.g. `case_controller.go`, `case_service.go`, `case_repository.go`, `case_routes.go`.
- Package names match their directory: `routes`, `controllers`, `services`, `repositories`.

## Layered architecture

Requests flow strictly through four layers. A layer only talks to the layer directly below it.

```
routes  →  controllers  →  services  →  repositories  →  database (GORM)
```

| Layer        | Responsibility | Must not |
| ------------ | -------------- | -------- |
| Routes       | Construct the dependency chain for a resource and register its endpoints | Contain request handling logic |
| Controllers  | Parse and validate request input, call the service, map results/errors to HTTP responses | Access the database or `gorm.DB` directly |
| Services     | Business logic and orchestration | Know about Gin / HTTP |
| Repositories | Execute queries via GORM and return models | Contain business rules or HTTP concerns |

Even when a service method is a pure pass-through to the repository, it still exists, so business logic has a clear place to live later.

### Struct and constructor pattern

Every layer component is a struct holding its dependency in an exported field, created through a `New<Name>` constructor that returns a pointer.

```go
type CaseRepository struct {
	DB *gorm.DB
}

func NewCaseRepository(db *gorm.DB) *CaseRepository {
	return &CaseRepository{
		DB: db,
	}
}
```

| Layer      | Type name           | Dependency field          | Receiver name |
| ---------- | ------------------- | ------------------------- | ------------- |
| Repository | `<Resource>Repository` | `DB *gorm.DB`          | `repo`        |
| Service    | `<Resource>Service`    | `Repo *repositories.<Resource>Repository` | `s` |
| Controller | `<Resource>Controller` | `Service *services.<Resource>Service`     | `ctrl` |

Controller receivers use `ctrl` so that `c` stays reserved for `*gin.Context`.

## Routes

- One exported function per resource: `<Resource>Routes(r *gin.Engine, db *gorm.DB)`.
- The function wires repository → service → controller, creates a route group and registers handlers.
- Nested resources are expressed in the path: cases belong to a module, so they live under `/modules/:moduleId/cases`.
- Path parameters are named `<resource>Id` (`:moduleId`, `:caseId`) — never a bare `:id`, so nested routes stay unambiguous.

```go
func CaseRoutes(r *gin.Engine, db *gorm.DB) {
	caseRepo := repositories.NewCaseRepository(db)

	caseService := services.NewCaseService(caseRepo)

	caseController := controllers.NewCaseController(caseService)

	cases := r.Group("/modules/:moduleId/cases")

	cases.GET("/", caseController.GetCases)

	cases.GET("/:caseId", caseController.GetCase)
}
```

Each `<Resource>Routes` function is called from `main.go`.

## Controllers

### Handler naming

Handlers are methods on the controller named after the action and resource:

- `Get<Resources>` — list (e.g. `GetModules`, `GetCases`)
- `Get<Resource>` — single item (e.g. `GetModule`, `GetCase`)

Follow the same pattern for future actions (`Create<Resource>`, `Update<Resource>`, `Delete<Resource>`).

### Input parsing

- Parse every ID path parameter with `uuid.Parse` before calling the service. On failure, respond `400 Bad Request` and return immediately.
- Parse all parameters of a nested route, including the parent ID (`moduleId` in case handlers), and pass them on to the service so lookups are scoped to the parent.

```go
moduleId, err := uuid.Parse(c.Param("moduleId"))
if err != nil {
	c.JSON(http.StatusBadRequest, gin.H{
		"error": "Invalid module id",
	})
	return
}
```

### Error handling and status codes

Check errors in this order and `return` after every error response:

| Situation | Check | Status | Message |
| --------- | ----- | ------ | ------- |
| Malformed path parameter | `uuid.Parse` error | `400 Bad Request` | `"Invalid <resource> id"` |
| Single record not found  | `errors.Is(err, gorm.ErrRecordNotFound)` | `404 Not Found` | `"<Resource> not found"` |
| Any other error          | `err != nil` | `500 Internal Server Error` | `"Failed to retrieve <resource(s)>"` |
| Success                  | — | `200 OK` | The model or slice, serialized directly |

- Error bodies always have the shape `{"error": "<message>"}`, built with `gin.H`.
- Messages are short, start with a capital letter and have no trailing period.
- Never return raw error strings (`err.Error()`) to the client; they can leak internal details.
- The not-found check must come **before** the generic `err != nil` check.
- List endpoints return `200` with an empty array when nothing matches; they do not return `404`.
- Use the `http.Status*` constants, never numeric literals.

## Services

- Methods mirror the repository method names (`GetCases`, `GetCase`) and accept typed arguments (`uuid.UUID`), never raw strings from the request.
- Services return `models.*` values and plain `error`s; they are unaware of HTTP status codes and Gin.
- Business rules and coordination between multiple repositories belong here.

## Repositories

- Declare the result variable, run the query, and return the value together with `.Error`:

```go
func (repo *CaseRepository) GetCase(moduleId uuid.UUID, id uuid.UUID) (models.Case, error) {
	var foundCase models.Case

	err := repo.DB.Where("module_uuid = ?", moduleId).Where("uuid = ?", id).First(&foundCase).Error

	return foundCase, err
}
```

- Use `Find` for lists and `First` for single records. `First` returns `gorm.ErrRecordNotFound`, which the controller maps to `404`.
- Always use parameter placeholders (`"uuid = ?", id`); never build SQL with string concatenation or `fmt.Sprintf`.
- Scope child lookups by their parent key (`module_uuid = ?`) so a child can't be fetched through the wrong parent.
- Single records are returned by value (`models.Case`), lists as slices (`[]models.Case`).

## Models

- All GORM models live in `backend/shared/models`; services do not define their own database models.
- Primary keys are `UUID uuid.UUID` with `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`.
- Foreign keys are named `<Relation>UUID` (column `<relation>_uuid`).
- Nullable columns are pointer types (`*string`, `*int32`, `*uuid.UUID`); required columns are value types with `not null`.
- JSON tags use `snake_case`; relation fields use `omitempty`.
- Each model defines `TableName()` explicitly and is registered in `models.All()`.

## Naming

- Exported identifiers: `PascalCase`; unexported and local variables: `camelCase`.
- Name local variables after what they hold (`modules`, `module`, `cases`). When the natural name is a Go keyword, prefix it (`foundCase` instead of `case`).
- ID variables follow the route parameter names: `moduleId`, `caseId`. Within a single-resource method the resource's own ID may be named `id`.

## Formatting and imports

- All code is formatted with `gofmt` (tabs for indentation).
- Imports are grouped into two blocks separated by a blank line, each sorted alphabetically:
  1. Standard library and internal packages (`backend/...`)
  2. Third-party packages

```go
import (
	"backend/courses/services"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)
```

- Use blank lines to separate logical steps inside a function (declare, query, return; or parse, call, respond).

## Bootstrapping (`main.go`)

`main.go` only sets up infrastructure and registers routes, in this order:

1. Create a logger with `logging.New(serviceName)`, where `serviceName` is a package-level `const`.
2. Load configuration with `config.Load()`.
3. Create a cancellable context with `signal.NotifyContext` for `SIGINT`/`SIGTERM`.
4. Connect to the database with `database.Connect` and `defer database.Close(db)`.
5. Create the Gin engine and call each `<Resource>Routes` function.
6. Start the server on `":" + cfg.Port`.

Startup failures are logged with the structured logger (`logger.Error("message", "error", err)`) followed by `os.Exit(1)`. Log messages are lowercase.

## Configuration

- Configuration comes from environment variables, loaded through `backend/shared/config` (which also reads `.env` files for local development).
- Required variables (e.g. `DATABASE_URL`) cause `config.Load()` to return an error; optional ones have defaults (`PORT` defaults to `8080`).
- Never hard-code credentials or connection strings.

## Docker

Each service has a multi-stage `Dockerfile` built with `backend/` as the build context:

1. `base` — `golang:<version>-alpine`
2. `deps` — copy only `go.mod`/`go.sum` of the service and `shared`, then `go mod download` (cached layer)
3. `build` — copy sources and build a static binary: `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`
4. `runtime` — `gcr.io/distroless/static-debian12:nonroot`, exposing port `8080`

## API documentation (Bruno)

- Every endpoint has a matching request in the Bruno collection under `bruno/Nurse-Training-App/<service>/`.
- The folder structure mirrors the URL structure (e.g. `courses/modules/cases/`).
- Requests are named after what they return: `all <resources>` for lists, `:id` for single items.
- Requests use `auth: inherit` so authentication is configured once at the collection/folder level.

## Checklist: adding a new resource

1. Add or update the model in `backend/shared/models` and register it in `models.All()`.
2. Create `repositories/<resource>_repository.go` with the struct, constructor and query methods.
3. Create `services/<resource>_service.go` wrapping the repository.
4. Create `controllers/<resource>_controller.go` with input parsing and the error mapping above.
5. Create `routes/<resource>_routes.go` wiring the layers and registering endpoints.
6. Call `routes.<Resource>Routes(r, db)` in `main.go`.
7. Add Bruno requests for every new endpoint.
8. Run `gofmt` and make sure the service builds.
