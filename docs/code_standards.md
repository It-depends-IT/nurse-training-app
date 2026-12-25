# Code Standards

These standards describe how backend services are written.

## Project layout

Each service is its own Go module inside the `backend/` workspace (`backend/go.work`) and shares code through `backend/shared`.

```
backend/
├── go.work                 # Workspace including every service + shared
├── shared/                 # Code shared between services
│   ├── audit/              # Passes who is behind a change to the audit triggers
│   ├── authtoken/          # JWT issuing, verification and revocation
│   ├── config/             # Environment configuration loading
│   ├── database/           # DB connection / teardown
│   ├── httpapi/            # Huma config (OpenAPI) and the auth middleware
│   ├── logging/            # slog logger factory
│   ├── models/             # GORM models (single source of truth for the schema)
│   │   └── enums/          # Postgres enum types
│   ├── queue/              # RabbitMQ topology, messages, publisher and consumer loop
│   ├── storage/            # S3 object storage
│   ├── turnstile/          # Cloudflare Turnstile token verification
│   ├── util/               # Password hashing, one-time email tokens, Dutch date formatting
│   └── rbac/               # Resolves a user's effective permissions from their roles
├── auth/                   # Registration, email verification, login, 2FA, passkeys, password reset
├── cms/                    # Content management (CRUD for every resource)
├── courses/                # Course content and progress for trainees
├── queue-worker/           # Background jobs (see "Background jobs")
├── db-manager/             # Runs migrations and the optional seed, then exits
├── docs/                   # Swagger UI combining the OpenAPI specs of all services
├── integration/            # Black-box tests against the whole stack (run.sh)
└── <service>/
    ├── Dockerfile          # Production image
    ├── Dockerfile.dev      # Development image with hot reload (air)
    ├── .air.toml
    ├── go.mod              # module backend/<service>, replace backend/shared => ../shared
    ├── main.go             # Bootstrapping only
    ├── routes/             # Dependency wiring + operation registration
    ├── controllers/        # HTTP layer
    ├── services/           # Business logic
    └── repositories/       # Database access
```

- The module name is `backend/<service>`; the shared module is referenced as `backend/shared` with a `replace` directive pointing to `../shared`.
- One file per resource per layer, named `<resource>_<layer>.go`, e.g. `case_controller.go`, `case_service.go`, `case_repository.go`, `case_routes.go`.
- Helpers shared by one layer live in a file named after the package: `controllers/controllers.go` (input/output types, error mapping), `repositories/repositories.go` (query helpers), `services/services.go` (sentinel errors, small helpers).
- Package names match their directory: `routes`, `controllers`, `services`, `repositories`.

## Layered architecture

Requests flow strictly through four layers. A layer only talks to the layer directly below it.

```
routes  →  controllers  →  services  →  repositories  →  database (GORM)
```

| Layer        | Responsibility                                                                 | Must not                                  |
| ------------ | ------------------------------------------------------------------------------ | ----------------------------------------- |
| Routes       | Construct the dependency chain for a resource and register its Huma operations | Contain request handling logic            |
| Controllers  | Map typed Huma input to service calls and service results/errors to responses  | Access the database or `gorm.DB` directly |
| Services     | Business logic and orchestration                                               | Know about Huma, Gin or HTTP status codes |
| Repositories | Execute queries via GORM and return models                                     | Contain business rules or HTTP concerns   |

Even when a service method is a pure pass-through to the repository, it still exists, so business logic has a clear place to live later.

### Struct and constructor pattern

Every layer component is a struct holding its dependencies in exported fields, created through a `New<Name>` constructor that returns a pointer.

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

| Layer      | Type name              | Dependency field                          | Receiver name |
| ---------- | ---------------------- | ----------------------------------------- | ------------- |
| Repository | `<Resource>Repository` | `DB *gorm.DB`                             | `repo`        |
| Service    | `<Resource>Service`    | `Repo *repositories.<Resource>Repository` | `s`           |
| Controller | `<Resource>Controller` | `Service *services.<Resource>Service`     | `ctrl`        |
| Consumer   | `<Resource>Consumer`   | `Service *services.<Resource>Service`     | `consumer`    |

- A service that needs more than its own repository gets one field per dependency, named after it: `ProgressRepo`, `ModuleRepo`, `Certificates`, `Tokens`, `Logger`.
- Dependencies on infrastructure outside the service (queue publisher, object storage) are small interfaces declared in the `services` package that uses them (`CertificatePublisher`, `CertificateStorage`), so the service doesn't depend on the concrete client.
- Constructors with many parameters put each parameter on its own line.

## Routes

- One exported function per resource: `<Resource>Routes(api huma.API, db *gorm.DB, ...)`. Extra dependencies (token manager, publisher, storage, logger) are added as parameters.
- The function wires repository → service → controller, creates a `huma.NewGroup` for the resource, tags it and registers each operation with `huma.Register`.
- When several route files need the same service, build it in one unexported helper (`newCertificateService`) instead of duplicating the wiring.

```go
func CaseRoutes(api huma.API, db *gorm.DB) {
	caseRepo := repositories.NewCaseRepository(db)
	caseService := services.NewCaseService(caseRepo)
	caseController := controllers.NewCaseController(caseService)

	cases := huma.NewGroup(api, "/cases")
	cases.UseSimpleModifier(huma.OperationTags("Cases"))
	httpapi.RequirePermission(cases, enums.PermissionResourceCases)

	huma.Register(cases, huma.Operation{
		OperationID: "GetCase",
		Method:      http.MethodGet,
		Path:        "/{id}",
		Summary:     "Get a case",
		Errors:      []int{http.StatusNotFound},
	}, caseController.GetCase)
}
```

### Operations

- `OperationID` equals the controller method name (`GetCases`, `PostCase`, `StartCase`). It is also the name of the Bruno request.
- `Summary` is a short sentence in sentence case without a trailing period ("List cases", "Replace a case"). Add a `Description` when the behaviour isn't obvious: ordering, side effects, when a `409` happens.
- `Errors` lists every error status the operation can return besides `500` (and besides `401`, which `RequireAuth` adds), so it shows up in the OpenAPI spec.
- `POST` that creates a resource sets `DefaultStatus: http.StatusCreated`; `DELETE` and operations without a response body set `DefaultStatus: http.StatusNoContent`.
- Tags are the plural resource name in sentence case (`"Company departments"`), set once on the group.
- Use the `http.Method*` and `http.Status*` constants, never string or numeric literals.

### Paths

- Paths are lowercase, plural and kebab-case: `/cases`, `/company-departments`, `/user-case-progress`.
- Path parameters use Huma's `{param}` syntax. A flat CRUD resource uses `{id}` for its own ID. Nested routes and composite keys name every parameter `<resource>Id` (`{moduleId}`, `{caseId}`, `{userId}/{departmentId}`) so they stay unambiguous; `courses` names all its parameters this way.
- Nested resources are expressed in the path: in `courses`, cases live under `/modules/{moduleId}/cases` and questions under `/modules/{moduleId}/cases/{caseId}/questions`.
- Actions that aren't CRUD are a verb sub-path on the resource: `POST /{caseId}/start`, `POST /{questionId}/submit`, `GET /{certificateId}/download`.
- Collection routes register `Path: ""`, not `"/"`.

### Authentication

Protected operations are registered on a group that has `httpapi.RequireAuth` applied. It reads the access token from the `__Host-session` cookie (the `Authorization` header is ignored), rejects revoked tokens and inactive users with `401`, rejects state-changing requests that a browser marks as cross-origin with `403` (CSRF, see [ADR-013](./ADR/ADR-013.md)), and adds the security requirement to the OpenAPI spec.

The login endpoints set the cookie with `httpapi.NewSessionCookie` and never return the token in the body; `/logout` deletes it with `httpapi.ExpiredSessionCookie`. Return the cookie in a ``SetCookie []http.Cookie `header:"Set-Cookie"` `` output field: a slice, because huma writes an empty `http.Cookie` as an empty header.

Every access token `authtoken.Manager` issues is recorded in the `tokens` table together with the login method (password or passkey) and the client's IP address and User-Agent, which `httpapi.TrackClient` puts in the request context. An access token is only accepted while its row exists and `revoked_at` is null, so logging out, ending a session, resetting a password and setting a user to `INACTIVE` all revoke by setting `revoked_at`; a reactivated user logs in again. Deleting a user (or their company) deletes their token rows. Expired rows are deleted when a new token is issued. The short-lived 2FA and passkey challenge tokens aren't stored; they are only checked by signature, purpose and expiry.

- `cms` and `courses` protect their whole `/api/<service>` group in `main.go`.
- `auth` creates a `public` and an `authenticated` group per route file and registers each operation on the right one.

### Bot protection (Turnstile)

Every `auth` endpoint except sessions, roles (including user roles), `/me`, `/logout` and `/2fa/*` needs a [Cloudflare Turnstile](https://developers.cloudflare.com/turnstile/) token in the `X-Turnstile-Token` header. `main.go` applies `httpapi.RequireTurnstile` to one group and passes it to `PasskeyRoutes`, `PasswordResetRoutes` and `EmailVerificationRoutes`; `SessionRoutes`, `RoleRoutes` and `UserRoleRoutes` get the plain `/api/auth` group. `AuthRoutes` also gets the plain group and the verifier, and applies `RequireTurnstile` only to its `public` group (register and login). Register new auth routes on the group that matches.

- The token is checked with Cloudflare's siteverify API before authentication, together with the client's IP address. A missing, invalid, expired or already used token is `400`; while siteverify is unavailable the request is `503`.
- A token can only be verified once, so the frontend needs a new one for every request, also for the second step of a login (`/login/2fa`, `/passkey/complete-login`).
- `TURNSTILE_SECRET_KEY` is required. Locally it defaults to Cloudflare's always-passing test key, which accepts the dummy token `XXXX.DUMMY.TOKEN.XXXX`.

### Authorization (RBAC)

RBAC only applies to `cms` and to the role endpoints of `auth`. `courses` only needs `httpapi.RequireAuth` and scopes every query to the current user.

Every CMS resource group is protected by a permission, right after the group is created. The group (or a parent) must also use `httpapi.RequireAuth` followed by `httpapi.LoadPermissions`. `RequireAuth` doesn't load permissions, so a request that never checks them doesn't pay for the query; without `LoadPermissions` the user has no permissions and every check fails.

```go
modules := huma.NewGroup(api, "/modules")
modules.UseSimpleModifier(huma.OperationTags("Modules"))
httpapi.RequirePermission(modules, enums.PermissionResourceModules)
```

- `RequirePermission` needs read access by default and write access for `POST`, `PUT`, `PATCH` and `DELETE`; write access includes read access.
- Resources live in `enums.PermissionResource`. Add a value there when a new resource needs its own permission.
- Endpoints only general admins may use (e.g. managing companies) use `httpapi.RequireGeneralAdmin` instead.
- Roles, permissions and role assignments are managed by the `auth` service under `/companies/{companyId}/...`. Tenant scoping and the rule that users can only grant permissions they have themselves are enforced in its services.
- `rbac.Permissions.Can` always takes the company the access is for, so a company admin is never treated as an admin of another company. `RequirePermission` checks the user's own company.
- `RequirePermission` doesn't know which company a row belongs to. CMS repositories take the user's `rbac.Permissions` and limit every query to their company with the helpers in `repositories/scope.go`: `inCompany` for reads, updates and deletes, and `checkInCompany` for every UUID a written row references. General admins aren't limited. `withoutProtectedUsers` keeps users from changing or deleting admins whose role they couldn't assign: general admins can only be changed by general admins, company admins only by company admins.
- Users can't move to another company: `PUT /users/{id}` rejects a different `company_uuid` with `422`.
- A user can only be in departments of their own company: `POST /user-departments` rejects another company's department with `422`, also for a general admin, who can reach both. Check such links explicitly, because the company scope doesn't.
- Default roles (`is_default`) are assigned to users created in the CMS, and to self-registered users once they have verified their email address (see "Email verification"). Registering alone doesn't prove that they own the address.
- Built-in roles: a **general admin** can do everything in every company, a **company admin** everything in their own company. Every other role is a custom role of one company and grants only its configured permissions.

## Controllers

Controllers are Huma handlers: `func(ctx context.Context, in *Input) (*Output, error)`. Huma parses and validates path parameters and bodies from the input struct, so controllers never parse request data themselves.

### Handler naming

Handlers are methods on the controller named after the action and resource:

| Method             | Action                                                                                                                  | Example                                              |
| ------------------ | ----------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------- |
| `Get<Resources>`   | List                                                                                                                    | `GetModules`, `GetCases`                             |
| `Get<Resource>`    | Single item (`Get<Resource>ByID` when the name equals the list, e.g. `GetUserCaseProgressByID`, and for composite keys) | `GetModule`, `GetCase`, `GetUserDepartmentByID`      |
| `Post<Resource>`   | Create                                                                                                                  | `PostCase`                                           |
| `Update<Resource>` | Replace (`PUT`)                                                                                                         | `UpdateCase`                                         |
| `Delete<Resource>` | Delete                                                                                                                  | `DeleteCase`                                         |
| `<Verb><Resource>` | Any other action                                                                                                        | `StartCase`, `SubmitQuestion`, `DownloadCertificate` |

### Input and output types

- Shared generic types live in `controllers/controllers.go`: `IDInput` (`{id}` path parameter), `BodyInput[T]`, `IDBodyInput[T]` and `Output[T]` with its constructor `output(body)`. Handlers without input take `_ *struct{}`.
- Inputs with other path parameters are named `<Resource>IDInput` (`ModuleIDInput`, `CaseIDInput`) or `<Resource>Key` for composite keys, with `path:"<name>"` and a `doc:` tag on every field.
- Request bodies are `<Resource>Input` structs (or `<Action>Request` in `auth`). They contain only the fields a client may set: never the primary key or server-managed fields. A CMS input converts to a model with an unexported `model(id uuid.UUID)` method; `PostX` passes `uuid.Nil` so the database generates the ID.
- Validate with Huma tags on the input struct (`maxLength`, `minLength`, `minimum`, `pattern`), matching the column constraints.
- Optional body fields are pointers with `json:"<name>,omitempty" nullable:"true"`, so clients can send `null`.
- Responses that combine a model with extra data get a `<Resource>Response` struct that embeds the model (`CaseResponse` embeds `models.Case` and adds `progress`). Non-model responses are `<Action>Response` structs with `json` and `doc` tags.
- File downloads return an output struct with `header:"Content-Type"` / `header:"Content-Disposition"` fields and `Body []byte`, and declare the media type in the operation's `Responses`.

### Handler flow

```go
func (ctrl *CaseController) GetCase(ctx context.Context, in *CaseIDInput) (*Output[CaseResponse], error) {
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	foundCase, err := ctrl.Service.GetCase(userId, in.ModuleID, in.CaseID)
	if err != nil {
		return nil, apiError(err, "case")
	}

	return output(caseResponse(foundCase)), nil
}
```

- Get the current user from the context with `currentUserID(ctx)` / `currentAuth(ctx)`, which wrap `httpapi.CurrentAuth`. Never take a user ID from the request for "my" data.
- In `cms`, `PostX` returns the result of `GetX` too, so it contains the same relations.
- `UpdateX` writes the full row and then returns the result of `GetX`, so the response contains the stored state.
- `DeleteX` returns `nil, nil` (with `DefaultStatus: 204`).

### Error handling and status codes

Errors are returned as RFC 9457 `application/problem+json` through Huma's `huma.Error<code>...` helpers. Each service maps errors in a single function in `controllers.go`, and every handler passes service errors through it:

| Service   | Function                              | Used for                                    |
| --------- | ------------------------------------- | ------------------------------------------- |
| `cms`     | `dbError(err, resource)`              | Database errors                             |
| `courses` | `apiError(err, resource)`             | Database errors and service sentinel errors |
| `auth`    | `authError(err)`, `passkeyError(err)` | Authentication and passkey errors           |

| Situation                      | Check                                        | Status                                                                       |
| ------------------------------ | -------------------------------------------- | ---------------------------------------------------------------------------- |
| Invalid path parameter or body | Huma validation                              | `422 Unprocessable Entity` (automatic)                                       |
| Missing or invalid token       | `RequireAuth`                                | `401 Unauthorized` (automatic)                                               |
| Record not found               | `errors.Is(err, gorm.ErrRecordNotFound)`     | `404 Not Found`, `"<resource> not found"`                                    |
| Unique constraint violated     | `errors.Is(err, gorm.ErrDuplicatedKey)`      | `409 Conflict`, `"<resource> already exists"`                                |
| Foreign key violated           | `errors.Is(err, gorm.ErrForeignKeyViolated)` | `422 Unprocessable Entity`                                                   |
| Business rule violated         | `errors.Is(err, services.Err...)`            | `409` for a conflicting state, `422` for invalid input, `401`/`403` for auth |
| Anything else                  | `default`                                    | `500 Internal Server Error`, `"internal server error"`                       |

- `database.Connect` enables GORM's `TranslateError`, which is what makes `ErrDuplicatedKey` and `ErrForeignKeyViolated` available.
- Messages are lowercase without a trailing period (`"case not found"`), following Go error string conventions.
- Only the message of a service's own sentinel error (`err.Error()` of `services.Err...`) may be sent to the client. Never send other errors' messages: they can leak internal details. Unexpected errors become the generic `500`.
- List endpoints return `200` with an empty array when nothing matches; they do not return `404`.

## Services

- Methods mirror the repository method names (`GetCases`, `GetCase`, `CreateCase`) and accept typed arguments (`uuid.UUID`, models), never raw request data.
- Services return `models.*` values or service-level result structs (`CaseWithProgress`, `SubmitResult`) and plain `error`s. They don't know about Huma, Gin or HTTP status codes.
- Business rule failures are sentinel errors declared in one `var` block (`services.go`, or the top of the service file): `ErrCaseCompleted = errors.New("case is already completed")`. The message is meant for the client.
- Wrap errors with context when passing them up: `fmt.Errorf("create certificate: %w", err)`.
- Business rules and coordination between multiple repositories belong here.
- A side effect that must not fail the request (issuing a certificate after a case is completed) is logged with the service's `Logger` instead of returned.

## Repositories

- Declare the result variable, run the query, and return the value together with `.Error`:

```go
func (repo *CaseRepository) GetCase(userId uuid.UUID, moduleId uuid.UUID, id uuid.UUID) (models.Case, error) {
	var foundCase models.Case

	err := repo.DB.Where("module_uuid = ?", moduleId).
		Where("module_uuid IN (?)", userModuleIDs(repo.DB, userId)).
		Where("uuid = ?", id).
		First(&foundCase).Error

	return foundCase, err
}
```

- Use `Find` for lists and `First` for single records. `First` returns `gorm.ErrRecordNotFound`, which the controller maps to `404`.
- Initialise lists as an empty slice (`cases := []models.Case{}`) so an empty result serializes as `[]`, not `null`.
- Single records are returned by value (`models.Case`), lists as slices (`[]models.Case`). Create and update take a pointer, so the generated ID is written back.
- Always use parameter placeholders (`"uuid = ?", id`); never build SQL with string concatenation or `fmt.Sprintf`. Break long query chains over several lines, one call per line.
- Scope child lookups by their parent key (`module_uuid = ?`) so a child can't be fetched through the wrong parent.
- In user-facing services (`courses`, `auth`) scope every query to the current user, e.g. with `userModuleIDs` for content of the user's departments, or `user_uuid = ?` for the user's own records. Data that isn't the user's is reported as not found.
- In `cms`, reads embed the direct relations of a row (`module` in a case, but not the module's `department`) through the repository's `embedded` query. It uses `withRelations` (`repositories/scope.go`), which leaves out relations the user has no read permission for, so a plain `Preload` must not be used for them.
- In `cms`, list filters are query parameters named after the column (`?module_uuid=`), declared in a `Get<Resources>Params` struct in `dto`. Filter on UUIDs with `filterUUID`, which ignores filters the client left out.
- `PUT /cases/{id}/complete` updates questions, options and terms in place (`upsertAll`) and only deletes the ones that were left out. Never delete and recreate questions: it clears `current_question_uuid` of users who are answering them.
- In `cms`, updates use `updateAll` (replaces every column, returns `ErrRecordNotFound` instead of inserting like `Save`) and deletes use `deleteWhere` (returns `ErrRecordNotFound` when nothing was deleted). See "Soft deletes" under Models.
- Omit associations on writes (`Omit(clause.Associations)`) so nested structs are never inserted implicitly.
- Make concurrent writes safe in the database rather than with read-then-write in Go: use `clause.OnConflict` for upserts and "create once" (`CreateCertificate` returns whether a row was created), conditional updates for state transitions, and `repo.DB.Transaction` when several writes must succeed together.

## Models

- All GORM models live in `backend/shared/models`; services do not define their own database models.
- Primary keys are `UUID uuid.UUID` with `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`.
- Foreign keys are named `<Relation>UUID` (column `<relation>_uuid`). The relation field is a pointer with `foreignKey`, `references` and an explicit `constraint:OnDelete:...`.
- Nullable columns are pointer types (`*string`, `*int32`, `*uuid.UUID`); required columns are value types with `not null`. Every column has an explicit `type:`.
- JSON tags use `snake_case`; relation fields use `omitempty`. Fields that must never be serialized use `json:"-"`.
- Add a `doc:` tag where the meaning of a field isn't obvious; it ends up in the OpenAPI spec. Pointer fields without `omitempty` are marked nullable in the spec automatically.
- New models get a `CreatedAt` (`created_at`), filled in by the database. `updateAll` never overwrites it. Models that can be edited also get an `UpdatedAt` (`updated_at`), which GORM sets on every `Update`/`Updates`. An `OnConflict` upsert has to set it itself. Use `UpdateColumn` in data migrations, so they don't change it.
- Named indexes follow `idx_<table>_<columns>` (`idx_options_question`).
- Each model defines `TableName()` explicitly and is registered in `models.All()`.
- Each struct used in the controller to recieve or send data must be added under the dto folder with their respective `ToModel()` function.

### Soft deletes

Models managed in the CMS, and module certificates, have a `DeletedAt gorm.DeletedAt` column. Deleting such a row sets `deleted_at`, and GORM leaves it out of every query on the model. The `auth` models (roles, user roles, passkeys, tokens, password resets, email verifications) don't have it and are really deleted.

- The database only applies `OnDelete` constraints when a row is really deleted. `deleteWhere` and `deleteOthers` (`cms/repositories/delete.go`) apply them instead, reading them from the models: `CASCADE` deletes the dependent rows, `SET NULL` clears the reference. Never call `Delete` directly on a soft-deleted model in `cms`.
- GORM doesn't filter tables in a raw `Joins`. Add `AND <table>.deleted_at IS NULL` to the join condition.
- Foreign keys accept references to deleted rows, so check every referenced UUID with `checkInCompany`, also for general admins.
- Unique indexes need `where:deleted_at IS NULL`, so the value can be used again after a delete. Rows whose primary key consists of foreign keys are created with `createLink`, which first removes the deleted row with the same key.
- Deleting an asset still removes its file from storage.

### Content status

Modules, cases and theories have a `status` (`enums.ContentStatus`):

- `PUBLISHED`: visible to trainees.
- `CONCEPT`: a draft, only visible in the CMS. This is the default for new content.
- `ARCHIVED`: soft-deleted. `deleteWhere` sets it together with `deleted_at`, also on rows deleted by a cascade. Clients can't set it.

`courses` must only return `PUBLISHED` content, and content in a module that isn't published is hidden too. Cases that aren't published don't count towards completing a module. CMS lists leave out archived rows unless `?status=ARCHIVED` asks for them (`filterStatus`); every other CMS endpoint treats them as not found. Apply `filterStatus` before the company scope (`inCompany`): the parents of an archived row can be deleted too, so the scope has to include deleted rows as well. Updates use `updateContent`, which keeps the stored status when the client leaves it out.

### Audit logs

`audit_logs` records who changed what, see [ADR-014](./ADR/ADR-014.md). Triggers write the entries, so a resource needs no logging code of its own:

- `db-manager` adds the trigger to every table in `models.All()`. Exclude a table, or a column that changes without meaning, in `db-manager/audit.go`, with the reason.
- Repository methods that write take a `ctx` first and use `repo.DB.WithContext(ctx)`. That is how the entry gets its actor, IP address and operation; without it they are null. `httpapi.TrackClient` and `httpapi.RequireAuth` fill the context. In a flow without a session, call `audit.WithActor` once the user has proven who they are.
- A side effect that must still happen after the client disconnects (issuing a certificate) gets `context.WithoutCancel(ctx)`, which keeps the actor.
- Columns with `json:"-"` are logged as `[REDACTED]`, except timestamps. Give every secret column that tag.
- The company of an entry is found through `company_uuid`, `user_uuid`, `role_uuid`, `department_uuid`, `module_uuid`, `case_uuid` or `question_uuid` (`audit_company_uuid` in `db-manager/audit.sql`). Extend it for a table that has none of them, or only general admins see its entries.
- Record events that don't change a row with `audit.Record`. Never put passwords, tokens or codes in it. Groups that check permissions use `httpapi.AuditDenials` after `httpapi.RequireAuth`.
- Never add a way to change or delete entries. The only exception is `AuditLogRepository.PruneAuditLogs` in `queue-worker`, which deletes entries older than `AUDIT_LOG_RETENTION_MONTHS` (at least 1; empty keeps them forever). A trigger rejects everything else, also deleting entries younger than a month while pruning.

### Enums

Enums are Postgres enum types defined in `backend/shared/models/enums`, one file per enum:

```go
type CaseType string

const (
	CaseTypeCase CaseType = "CASE"
	CaseTypeTest CaseType = "TEST"
)

var CaseTypeEnum = Enum{
	Name: "case_type",
	Values: []string{
		string(CaseTypeCase),
		string(CaseTypeTest),
	},
}

func (CaseType) EnumValues() []string { return CaseTypeEnum.Values }
```

- Values are `UPPER_SNAKE_CASE`; the Postgres type name is `snake_case` and is used in the model's `gorm:"type:<name>"` tag.
- Register the enum in `enums.All()` (for the migration) and with `registerEnum` in `httpapi.Config` (for the OpenAPI spec).

### Migrations and seed data

- Services never migrate. `db-manager` runs once before the services start: it creates enum types and adds new enum values, creates/alters tables, and then adds foreign keys, so tables may reference each other circularly.
- Demo data lives in `db-manager/seed.go` and only runs with `SEED_DATABASE=true` on an empty database.

## Naming

- Exported identifiers: `PascalCase`; unexported and local variables: `camelCase`.
- Name local variables after what they hold (`modules`, `module`, `cases`, `progress`). When the natural name is a Go keyword, use `foundCase` (or `caseModel` in `cms`) instead of `case`.
- ID variables and parameters are named after their resource: `userId`, `moduleId`, `caseId`. Within a single-resource method the resource's own ID may be named `id`. Struct fields use Go initialisms (`ModuleID`, `CertificateUUID`).

## Formatting and imports

- All code is formatted with `gofmt` (tabs for indentation).
- Imports are grouped into two blocks separated by a blank line, each sorted alphabetically:
  1. Standard library and internal packages (`backend/...`)
  2. Third-party packages

```go
import (
	"backend/courses/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)
```

- Use blank lines to separate logical steps inside a function (get user, call service, respond; or declare, query, return).
- Comments explain why, not what. Exported helpers whose behaviour isn't obvious from the name get a doc comment (`updateAll`, `IsModuleCompleted`).

## Logging

- Every service creates one logger with `logging.New(serviceName)` and passes it down where needed.
- Log with structured key/value pairs: `logger.Error("failed to send certificate, retrying", "error", err, "delay", retryDelay)`. Messages are lowercase.
- Add context once with `logger.With("certificate_uuid", id)` instead of repeating it.
- Use `Info` for normal lifecycle events, `Warn` for recoverable problems and `Error` for failures.

## Bootstrapping (`main.go`)

`main.go` only sets up infrastructure and registers routes, in this order:

1. Create a logger with `logging.New(serviceName)`, where `serviceName` is a package-level `const`.
2. Load configuration with `config.Load()` and validate the variables only this service needs.
3. Create a cancellable context with `signal.NotifyContext` for `SIGINT`/`SIGTERM`.
4. Connect to the database with `database.Connect(ctx, url, logger, database.ServiceOptions)` and `defer database.Close(db)`. It waits for the database with backoff; `db-manager` uses `database.MigrationOptions`.
5. Create the remaining dependencies: `authtoken.NewManager`, queue publisher, storage, mailer, WebAuthn, Turnstile verifier.
6. Build the router in `newRouter(...)`: create the Gin engine with `httpserver.NewRouter()` (logging, recovery, request deadline and `/livez`), register the readiness check on `health.Path`, the Huma API with `humagin.New(r, httpapi.Config(title, version, description, "/api/<service>"))`, a `huma.NewGroup(api, "/api/<service>")` (with `httpapi.RequireAuth` when the whole service is protected), and call each `<Resource>Routes` function.
7. Start the server with `httpserver.Run(ctx, cfg.Port, r, logger)`, which applies server timeouts and drains in-flight requests on shutdown. Never use `r.Run`.

Startup failures are logged with the structured logger (`logger.Error("failed to ...", "error", err)`) followed by `os.Exit(1)`. Optional infrastructure that can recover later (the RabbitMQ publisher reconnects on first publish) logs a `Warn` and continues.

Health endpoints: `/livez` only says the process is running and is the liveness probe; `/healthz` checks the dependencies the service cannot work without (only the database) and is the readiness probe and the HAProxy health check. Don't add optional dependencies such as RabbitMQ to `/healthz`: the service still works without them.

Every API is served under `/api/<service>`, which is how HAProxy routes requests. Each service exposes its OpenAPI spec at `/api/<service>/openapi.json` (and `openapi-3.0.json`); the `docs` service combines them into one Swagger UI at `/api/docs`.

## Configuration

- Configuration comes from environment variables, loaded through `backend/shared/config` (which also reads `.env` files for local development). Add new variables to `config.Config`, `.env.example` and `docker-compose.yml`.
- Every variable read by `config.Load()` can also be given as `<NAME>_FILE`, the path of a file holding the value (trailing newlines are stripped). Kubernetes uses this to mount secrets as files, e.g. `DATABASE_URL_FILE` and `JWT_SECRET_FILE`. Setting both `<NAME>` and `<NAME>_FILE` is an error. Read new variables with `env.get` so they support this too.
- `config.Load()` only fails on `DATABASE_URL` or malformed values. Each service checks what it needs itself: `authtoken.NewManager` requires a `JWT_SECRET` of at least 32 characters, `turnstile.NewVerifier` requires `TURNSTILE_SECRET_KEY`, `storage.New` requires `S3_BUCKET`, and `auth`, `cms`, `courses` and `queue-worker` check `RABBITMQ_URL` and SMTP settings in `main.go`.
- Optional variables have defaults (`PORT` defaults to `8080`, `SMTP_PORT` to `587`, `S3_REGION` to `us-east-1`).
- Never hard-code credentials or connection strings.

## Docker

All images are built with `backend/` as the build context.

The production `Dockerfile` is multi-stage:

1. `base` — `golang:<version>-alpine`
2. `deps` — copy only `go.mod`/`go.sum` of the service and `shared`, then `go mod download` (cached layer)
3. `build` — copy sources and build a static binary: `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`
4. `runtime` — `gcr.io/distroless/static-debian12:nonroot`, exposing port `8080`

Long-running services also have a `Dockerfile.dev` and `.air.toml`, used by `docker-compose.yml`: the `backend/` directory is mounted at `/src` and `air` rebuilds the service when a `.go` file in the service or `shared` changes.

### Go modules

Images are built without `go.work`, so every module's `go.mod`/`go.sum` must list all of its own dependencies. Run `go mod tidy` in each module you change; the pre-commit hook (`git config core.hooksPath .hooks`) and CI (`check-go-mod`) fail when a module isn't tidy.

## API documentation (Bruno)

Every endpoint has a matching request in the Bruno collection at `bruno/Nurse-Training-App/`. The `cms` collection is the reference for these conventions.

### Structure

```
bruno/Nurse-Training-App/
├── opencollection.yml          # Collection-wide auth: Cookie: __Host-session={{token}}
├── environments/               # local, testing, staging, production
└── <service>/
    ├── folder.yml
    └── <resource_folder>/      # One folder per resource, plural snake_case
        ├── folder.yml
        ├── Get<Resources>.yml
        ├── Get<Resource>.yml
        ├── Post<Resource>.yml
        ├── Update<Resource>.yml
        ├── Delete<Resource>.yml
        └── <nested_resource>/  # Nested routes get nested folders
```

- Each service has its own top-level folder, and each resource gets one folder inside it, named after its route path in `snake_case` (`/company-departments` → `company_departments`, `/theories` → `theories`, `/user-case-progress` → `user_case_progress`). Nested routes are nested folders, mirroring the URL (`courses/modules/cases/questions`).
- Every folder has a `folder.yml` whose `name` matches the directory name and which sets `request.auth: inherit`:

```yaml
info:
  name: company_departments
  type: folder
  seq: 1

request:
  auth: inherit
```

### Requests

Each request file is named after the operation's `OperationID` (`<Action><Resource>.yml`, PascalCase). The display `name` is the same words separated by spaces (`GetUserDepartmentByID.yml` → `Get User Department By ID`). Files are ordered with `seq`:

| `seq` | File                   | `name`              | Method   | URL                                      |
| ----- | ---------------------- | ------------------- | -------- | ---------------------------------------- |
| 1     | `Get<Resources>.yml`   | `Get <Resources>`   | `GET`    | `{{<service>_base_url}}/<resources>`     |
| 2     | `Get<Resource>.yml`    | `Get <Resource>`    | `GET`    | `{{<service>_base_url}}/<resources>/:id` |
| 3     | `Post<Resource>.yml`   | `Post <Resource>`   | `POST`   | `{{<service>_base_url}}/<resources>`     |
| 4     | `Update<Resource>.yml` | `Update <Resource>` | `PUT`    | `{{<service>_base_url}}/<resources>/:id` |
| 5     | `Delete<Resource>.yml` | `Delete <Resource>` | `DELETE` | `{{<service>_base_url}}/<resources>/:id` |

Only add the requests for endpoints that exist; a read-only resource has just the two `Get` requests. Other actions (`StartCase`, `SubmitQuestion`, `DownloadCertificate`) follow the same naming and continue the `seq` numbering.

- **Base URL:** always start from the service's environment variable (`{{auth_base_url}}`, `{{cms_base_url}}`, `{{courses_base_url}}`), which already includes `/api/<service>`. Never hard-code `localhost` URLs. Quote the URL, since it starts with `{{`. Add new variables to every file in `environments/`.
- **Path parameters:** use Bruno's `:param` syntax with the same names as the route (`:id`, or `:moduleId`, `:caseId`, `:userId/:departmentId`), and declare every parameter under `params` with `type: path`, so it can be filled in from the Params tab.
- **Body:** requests that send a body include an example JSON body (`body.type: json`) with every field the input accepts.
- **Auth:** protected requests use `auth: inherit`; the collection sends the header `Cookie: __Host-session={{token}}`. Public endpoints (`Register`, `Login`, `LoginTwoFactor`) leave `auth` out. Requests that log in read the token from the `__Host-session` cookie in the `Set-Cookie` response header with an after-response script and store it with `bru.setVar("token", ...)` (see `auth/Login.yml`).
- **Turnstile:** `auth` requests that need a Turnstile token send the header `X-Turnstile-Token: "{{turnstile_token}}"`. Every environment sets `turnstile_token` to the dummy token, which only the test secret key accepts.
- **Settings:** keep Bruno's default `settings` block.

```yaml
info:
  name: Get Case
  type: http
  seq: 2

http:
  method: GET
  url: "{{cms_base_url}}/cases/:id"
  params:
    - name: id
      value: ""
      type: path
  auth: inherit

settings:
  encodeUrl: true
  timeout: 0
  followRedirects: true
  maxRedirects: 5
  forwardAuthorizationHeader: false
```

## Background jobs (`queue-worker`)

Work that shouldn't block a request, such as sending email, goes through RabbitMQ and is handled by the `queue-worker` service. Work that runs on a schedule instead of after a request, such as course reminders, is started by `queue-worker` itself: it writes the rows and publishes their messages like an API service would, so the same outbox and consumer rules apply.

- Queues, their arguments and message types are declared once in `backend/shared/queue`. Publishers and consumers both declare the topology, so neither depends on the other starting first. Queues are durable quorum queues; messages are persistent and published with confirms.
- Messages are JSON and carry IDs, not data: the worker loads the current state from the database.
- Publishing happens after the database write has committed, with a timeout (`publishTimeout`). A failed publish must never lose work: record in the database whether the message was accepted (e.g. `module_certificates.queued_at`) so the worker's reconciler can queue it again.
- Handlers must be idempotent, because a message can be delivered more than once. Record progress in the database (e.g. `module_certificates.sent_at`) and skip work that is already done.
- The worker mirrors the HTTP layering with `consumers/` in place of controllers: a consumer decodes the message, calls a service and then:
  - acks on success, or when the record no longer exists;
  - holds the message while a dependency's circuit breaker is open (up to `maxHold`), so an outage doesn't use up deliveries;
  - requeues after `retryDelay` on other errors (likely transient);
  - rejects malformed messages and permanent failures (`mailer.ErrPermanent`) without requeueing.

  A message that is delivered 5 times is dead-lettered to `<queue>.dead`.

- Files are stored in S3 through `backend/shared/storage` and recorded as an `Asset`, whose `path` is the object key. Object keys and asset paths are internal and are never returned to clients (`Path` has `json:"-"`); serve files through an endpoint that checks ownership.
- Uploaded assets (logos, question and option images) are on the public CDN. A service that returns them calls `storage.Links.Register(db)` at startup, and every asset it loads, also as a preloaded relation, gets its CDN link in `url`. Generated assets, like certificates, are in the private bucket and get no `url`.

### Module certificates

1. A module has `certificate_enabled` (CMS: `PUT /modules/{id}`). Enabling it only affects users who complete the module from then on, unless the request sets `issue_existing_certificates`: then `cms` also issues certificates (steps 2–3) to users who already completed it. With `certificate_validity_months` (1–1200) its certificates expire that many months after they were issued; without it they don't. `expires_at` is fixed when the certificate is issued, so changing the module only affects later certificates. See step 5 for what happens then.
2. Every answer, right or wrong, returns the `explanation` of the chosen option as feedback. A case is `COMPLETED` when it was passed and `FAILED` when a wrong answer ended it; a failed case is retried by starting it again. When a user completes the last case of such a module, `courses` creates a `module_certificates` row (at most one valid one per user and module), publishes a `CertificateMessage` to the `certificates` queue and sets `queued_at`. If publishing fails, the certificate reconciler in `queue-worker` queues it later (see [resilience.md](./resilience.md)).
3. `queue-worker` renders the PDF (in Dutch) with the colors and logo of the user's company (`company_brandings`), stores it in S3, links it as the certificate's asset, emails it to the user and sets `sent_at`. The logo is read from the CDN bucket; without branding the default blue is used. The PDF is generated once, so later branding changes don't affect existing certificates.
4. Users list their certificates through `GET /api/courses/certificates` and download the PDF through `GET /api/courses/certificates/{certificateId}/download`, which responds `409` while the PDF is still being generated.
5. When a certificate expires, the trainee has to do every case of the module again. Every minute, the certificate expirer in `queue-worker` puts the cases they completed before the expiry date back to `NOT_STARTED`, so the module counts as unfinished everywhere, also for the course reminders. It skips trainees who can't do the module again: inactive users, users who left the department, and modules that aren't published or no longer give certificates. Passing every case again issues a new certificate (steps 2–3). Only cases passed after the expiry date count, so repeating the module early doesn't extend a certificate. The expired certificate is kept, with `renewed_at` set; the unique index `idx_module_certificates_current` only covers certificates that weren't renewed.

### Password reset

1. `POST /api/auth/password/forgot` creates a `password_resets` row (valid for 1 hour), publishes a `PasswordResetMessage` to the `password-resets` queue and sets `queued_at`. It always responds `204`, also for unknown or inactive email addresses, so it can't be used to find out who has an account. At most one reset is created per user per minute. If publishing fails it still responds `204`: the reconciler in `queue-worker` queues unsent, unexpired resets that weren't queued within a minute (see [resilience.md](./resilience.md)).
   The request's `Origin` header is stored on the row only when it exactly matches one of `WEBAUTHN_RP_ORIGINS` (the origins the frontend is served from). Never build links from an unchecked request header: anyone can request a reset for any email address, so an attacker could otherwise send a genuine reset email whose link hands the token to their own site.
2. `queue-worker` generates the token, stores only its SHA-256 hash (`util.NewPasswordResetToken`), emails it to the user and sets `sent_at`. With a stored origin the email links to `<origin>/reset-password?token=<token>`, and always contains the token itself as well. Generating it in the worker keeps the token out of the queue. A redelivered message that wasn't marked as sent yet replaces the token, so only the last email works.
3. `POST /api/auth/password/reset` takes the token, `password` and `password_confirmation`. It sets the password and marks the reset, and every other open reset of the user, as used in one transaction. It also sets the user's `password_changed_at`. An unknown, expired or used token is `401`; a confirmation that doesn't match is `422`.
4. `authtoken.Authenticate` rejects tokens issued before `password_changed_at` (`IssuedBeforePasswordChange`), so a reset logs out every existing session in every service. `LoginTwoFactor` rejects 2FA challenges issued before it, since they prove the old password. Anything else that changes a password must set `password_changed_at` too, and `cms` must never overwrite it (it is omitted from `UpdateUser`).

### Email verification

1. `POST /api/auth/register` takes the email address and names, but no password. It creates the user and an `email_verifications` row (valid for 24 hours) in one transaction, then publishes an `EmailVerificationMessage` to the `email-verifications` queue and sets `queued_at`. A failed publish doesn't fail the registration: the reconciler queues it later, like password resets. The `Origin` header is checked against `WEBAUTHN_RP_ORIGINS` in the same way as for password resets.
2. `queue-worker` generates the token, stores only its SHA-256 hash (`util.NewOneTimeToken`), emails it to the user and sets `sent_at`. With a stored origin the email links to `<origin>/verify-email?token=<token>`.
3. `POST /api/auth/email/verify` takes the token, `password` and `password_confirmation`. In one transaction it sets the user's `email_verified_at` and password, marks every open verification of the user as used and assigns the company's default roles. An unknown, expired or used token is `401`, an inactive user `403` and a confirmation that doesn't match `422`.
4. `POST /api/auth/email/resend` sends a new verification. Like `/password/forgot` it always responds `204`, also for unknown, inactive or already verified addresses, and creates at most one verification per user per minute.

- The password is set at verification, not at registration, so someone who registers another person's address never knows its password: only the owner of the address receives the token, and can get a new one with `/email/resend`.
- An address can only be registered once: registering it again is `409`, also before it is verified. Users who made a mistake while registering (for example in their name) ask a company admin to fix or remove the account in the CMS.
- Logging in with a password or passkey (`checkCanLogIn`) responds `403` until `email_verified_at` is set. The check runs after the password or passkey was verified, so it doesn't reveal which addresses have an account.
- Users created in the CMS are verified when they are created, because the admin vouches for the address. `cms` must never overwrite `email_verified_at` (it is omitted from `UpdateUser`).
- `db-manager` marks every user that existed before the column was added as verified, once, in the migration that adds it.

### Course reminders

Trainees who stop working on their training get an email listing the modules they haven't finished.

1. Each company has at most one course reminder setting (CMS: `/course-reminder-settings`, permission `COURSE_REMINDERS`): `enabled`, `send_hour` (0–23, Dutch time), `inactivity_days`, `interval_days` and `max_reminders`. Without a setting, or while it is disabled, the company's trainees get no reminders. There is no deploy or restart involved: the worker reads the settings on every run.
2. A scheduler in `queue-worker` runs every `COURSE_REMINDER_CHECK_INTERVAL` (default 5 minutes). From `send_hour` on, it creates a `course_reminders` row for every trainee of an enabled company who:
   - is active (not `INACTIVE`), verified and not deleted;
   - has an unfinished module: a published module of one of their departments with a published case they haven't completed, which they have had for at least `inactivity_days` (counted from the later of the module's and the department membership's `created_at`), so a new module doesn't trigger a reminder at once;
   - made no progress for `inactivity_days`: their last `user_case_progress.updated_at`, or their `created_at` when they have none;
   - wasn't reminded in the last `interval_days`;
   - got fewer than `max_reminders` reminders since their last progress, so progress starts the count again.

   Days are calendar days in Dutch time, counted from midnight, so a trainee who is due is reminded in the first run after `send_hour`, however late in the day they were last active, and at most once a day. Scheduling holds a Postgres advisory lock, so worker replicas never schedule the same reminder twice. The scheduler publishes a `CourseReminderMessage` to the `course-reminders` queue for each row and sets `queued_at`. What fails to publish is queued later by the reconciler (see [resilience.md](./resilience.md)).
3. The worker checks again when it sends: if the trainee can no longer be reminded (inactive, deleted, the setting disabled or deleted, every module finished since), it deletes the row instead, so it doesn't count towards the interval and maximum. Otherwise it emails the trainee their unfinished modules as they are at that moment, with how many cases of each they completed (in Dutch), and sets `sent_at`. With `FRONTEND_URL` set the email links to it.

`queue-worker` consumes every queue in its own goroutine, so a slow job in one queue doesn't hold up the others.

## Resilience

Calls to anything outside the process go through `backend/shared/resilience` (failsafe-go), see [ADR-009](./ADR/ADR-009.md) and [resilience.md](./resilience.md).

- Give each external dependency one `resilience.Guard`, created next to its client (`queue.Publisher`, `storage.Storage`, `mailer.Mailer`), with its options in a package-level `var <name>Policy = resilience.Options{...}`.
- Set `IsFailure` so answers from a healthy dependency (not found, permanent rejections) neither trip the breaker nor get retried.
- Pass the guard's context to the call: `guard.Run(ctx, func(ctx context.Context) error { ... })`. A call that ignores the context isn't bounded by the timeout.
- Don't stack retries: if the client already retries (the AWS SDK does), leave `MaxRetries` at 0.
- Map `resilience.ErrUnavailable` and `resilience.ErrTimeout` to `503` in controllers.
- Retry only idempotent work, or make it idempotent first.
- Don't let a failed publish lose work: keep the job's state on its row (`queued_at`, `sent_at`), set `queued_at` after the broker confirmed the message, and register the table with the worker's reconciler (`services.Watch` with an `Outbox`). The request then succeeds even while RabbitMQ is down.

## Integration tests

`backend/integration` holds black-box tests of the whole backend. `run.sh` builds the production images, starts the complete stack with docker compose and runs the tests against it over HTTP, like the frontend does. Next to the HTTP responses, the tests check the emails in Mailpit, the dead-letter queues in RabbitMQ and the rows in Postgres. The [README](../backend/integration/README.md) has the commands, the ports and the layout.

```sh
backend/integration/run.sh                     # start the stack, run every test, remove the stack
backend/integration/run.sh -run TestPasskey    # extra arguments go to `go test`
NTA_IT_KEEP=1 backend/integration/run.sh       # leave the stack running...
NTA_IT_REUSE=1 backend/integration/run.sh      # ...and test against it again
```

- The stack is its own compose project (`nta-integration`) with its own ports and volumes (`compose.override.yml`), so it runs next to the development stack and never touches its data. It starts from empty volumes with `SEED_DATABASE=true`.
- `run.sh` ignores `.env`. Settings the tests depend on (JWT secret, WebAuthn origin, Turnstile key, CDN URL) are pinned in the `x-test-env` block of `compose.override.yml`; pin a new setting there when a test depends on it.
- The stack needs internet access: Turnstile tokens are checked by Cloudflare, with its test keys. Two extra `auth` instances cover the failure cases: one with the always-failing key, one that can't reach Cloudflare.
- The `integration-tests` job in `.github/workflows/pr.yml` runs `run.sh` on every pull request and uploads the service logs when it fails. It doesn't build: it downloads the image artifacts of `build-images`, loads each as `nta-integration-<service>:<sha>` and sets `NTA_IT_IMAGE_TAG=<sha>`, so `run.sh` starts the stack with `--no-build` on the same images that are scanned. Locally the images are built and tagged `local`.
- `backend/integration` is a Go module like the others (`backend/integration`, in `go.work`), so keep it tidy. It has no binary and no image.

### Writing integration tests

- Test the documented behaviour: this document, [resilience.md](./resilience.md) and the operation descriptions. Don't adjust an assertion to what the code happens to do; a test that fails because the code is wrong stays red until the code is fixed. Undocumented behaviour that a test pins down gets a comment saying so.
- Every test calls `t.Parallel()` and creates its own data, starting with `env.NewCompany(t)`, so tests can't see each other's rows. Never change the seed data; only log in as the seed admin to set up other data.
- Tests that stop containers or inspect shared queues (`resilience_test.go`, `worker_test.go`) don't call `t.Parallel()`. Go runs them before the parallel tests resume, so they have the stack to themselves.
- Set up through the API, with the fixtures in `harness/fixtures.go` (`NewUser` with options like `AsCompanyAdmin()` or `WithPermissions(...)`, `NewRole`, `BuildCase`, `NewTraining`). Use the database only for what the API can't do: setting a password without the email flow, or backdating a row to make it expire.
- Assert the status and, for errors, the `detail`: `res.ExpectProblem(http.StatusUnprocessableEntity, "the start question must be a question of this case")`. A bare `Expect(status)` is fine when the detail is a generic validation error.
- Wait for asynchronous work (emails, queued jobs, certificates) with `harness.Eventually` or `env.Mail.WaitFor`. Use a fixed sleep only to show that something does *not* happen (`env.Mail.ExpectCount`), or to get past the one-second precision of timestamps.
- For every endpoint, cover:
  - the happy path, including what the response must not contain (secrets, object keys);
  - every documented error, with its status and detail;
  - permissions: no access, read access trying to write, and access to another resource;
  - company isolation: other companies' rows are `404`, references to them `422`, and they are left unchanged;
  - cache invalidation, when the response is cached: a change shows up at once in every service that caches it.
- Name tests after the behaviour they check (`TestDeletingContentArchivesItAndEverythingBelow`), one file per area: `auth_*`, `cms_*`, `courses_test.go`, `worker_test.go`, `platform_test.go`, `resilience_test.go`.
- Run `gofmt` and `go vet ./...` in `backend/integration`, and run the tests you changed with `NTA_IT_REUSE=1` against a stack started with `NTA_IT_KEEP=1`.

## Checklist: adding a new resource

1. Add or update the model in `backend/shared/models` and register it in `models.All()`. For a new enum, add it to `enums.All()` and `httpapi.Config`.
2. Create `repositories/<resource>_repository.go` with the struct, constructor and query methods.
3. Create `services/<resource>_service.go` wrapping the repository, with sentinel errors for business rules.
4. Create `controllers/<resource>_controller.go` with the input/response types and handlers, and map new sentinel errors in the service's error function.
5. Create `routes/<resource>_routes.go` wiring the layers, protecting the group with `httpapi.RequirePermission` and registering the operations with `OperationID`, `Summary` and `Errors`.
6. Call `routes.<Resource>Routes(...)` in `newRouter` in `main.go`.
7. Add Bruno requests for every new endpoint.
8. Check that changes show up in `GET /api/cms/audit-logs` with the right company, actor and without secrets (see [Audit logs](#audit-logs)).
9. Add integration tests in `backend/integration` that cover what [Writing integration tests](#writing-integration-tests) lists, and add the resource to `cmsResources` in `cms_rbac_test.go` when it is a CMS collection.
10. Run `gofmt`, `go mod tidy` in each changed module, and make sure the service builds (`go build -o /dev/null ./...`, so no binary is written into the module directory).

## Checklist: adding a new service

1. Create `backend/<service>` with `go.mod` (`module backend/<service>`, `replace backend/shared => ../shared`) and add it to `backend/go.work`.
2. Add `Dockerfile` (and `Dockerfile.dev` + `.air.toml` for long-running services).
3. Add the service to `docker-compose.yml`, to both matrices in `.github/workflows/ci.yml` and `.github/workflows/pr.yml`, and to the images the `integration-tests` job loads.
4. For an HTTP API: serve it under `/api/<service>`, add a route in `haproxy/haproxy_dev.cfg`, add its spec to `DOCS_UPSTREAMS` for the `docs` service, and add a Bruno folder and `<service>_base_url` to every environment.
5. Add it to `backend/integration/compose.override.yml` with its port and its image (`nta-integration-<service>:${NTA_IT_IMAGE_TAG:-local}`), its health and OpenAPI checks to `backend/integration/platform_test.go`, and tests for its endpoints.
6. Add `/backend/<service>/<service>` to `.gitignore` and `<service>/<service>` to `backend/.dockerignore`, so a binary from a plain `go build` is never committed or sent to Docker.
