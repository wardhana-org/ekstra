# Backend Structure

This backend is a Go API service. The project is organized so startup code, HTTP routing, configuration, database access, and data models each have a clear place.

## Video draft API

These owner-authenticated routes require an active user account and reuse the
shared strict JSON, CSRF, no-store and diagnostic policies. Wire fields for this
new content API use camelCase; existing auth/platform contracts are unchanged.

| Route | Contract |
| --- | --- |
| `POST /platforms/{platformId}/content` | JSON `{ "contentType": "VIDEO" }`, UUID `Idempotency-Key` header; `{content}` with 201 for creation or 200 for replay |
| `GET /platforms/{platformId}/content` | VIDEO/DRAFT only, descending ID, 20 records; optional positive `beforeId`; `{contents,nextCursor,draftCount,draftLimit}` |
| `GET /content/{contentId}` | Owner's VIDEO record with current version |
| `PATCH /content/{contentId}` | Positive `expectedContentVersion`, optional title and/or summary; `{content}` |
| `DELETE /content/{contentId}` | JSON positive `expectedContentVersion`; version-checked DRAFT removal; 204 on deletion or matching confirmed retry |

`PLATFORM_DRAFT_LIMIT` defaults to **20** and must be a positive integer. It counts
all content kinds in DRAFT for each platform, independently of the 20-row page
size. New creations serialize on the platform row before counting inside their
transaction. Existing creation-key replays bypass admission; a rejected new key
is rolled back and can be retried after capacity is freed. At capacity the API
returns 409 `platform draft limit reached`, while reads and edits remain allowed.
Keep the configured policy consistent across API instances. Existing over-limit
data is not deleted; new creation waits until the count falls below the limit.

Discard removes the content and its post associations, retaining media and storage.
Migration 000011 retains platform/content/version deletion proof for safe retries.
Deleted creation keys still return 404 and never recreate a post. An inactive
platform cannot discard drafts. No storage quota or upload/job is changed.

Drafts begin with “Untitled video,” a `video-{id}` slug (suffix on collision), null
summary and version 1. Title must trim to 1–255 Unicode code points. Omitted
fields remain unchanged; null/blank summary clears it. No-op edits keep the
version; changed metadata increments it once. Metadata writes require DRAFT.
The response contains id, platformId, contentType, title, slug, summary, status,
version, createdAt and updatedAt. No media, attachment, policy, storage or job
record is created by these operations.

The creation ledger and content commit together. Matching keys reuse the original
identity/current state; deleted identities remain not-found. Reusing a key with
a conflicting canonical hash is 409. Unconfirmed commits receive one bounded
primary-resolution attempt before a retryable 503; retry creation with the same
key. Unexpected failures remain generic 500s, with safe internal diagnostics.
Malformed JSON/field types are 400, invalid metadata/key/type is 422, missing
resources are 404 and stale versions/noneditable state are 409.

Migration 000009 constrains platform status to `active`/`inactive` and fails on
unsupported existing values without converting them. Resolve such records before
applying it. An inactive platform allows owner reads, rejects writes with 403 and
remains hidden publicly without changing its saved visibility flag. No status
setter or inactivity scheduler is added. Migration 000010 adds the purpose-specific
creation ledger and draft-list index; original content IDs deliberately survive
content deletion. No object-storage access is needed to run or test this slice.

## Directory Overview

```text
backend/
  cmd/
    api/
      main.go
  internal/
    config/
    database/
    diagnostics/
    handlers/
    middleware/
    models/
    repository/
    routes/
  migrations/
  scripts/
```

## `cmd/api/main.go`

`main.go` is the application entry point. When the backend starts, execution begins here.

It should contain startup wiring only:

- Load configuration.
- Connect to the database.
- Create the Gin router.
- Register routes.
- Start the HTTP server.

It should not contain:

- SQL queries.
- Request validation logic.
- Business rules.
- Large route lists.
- Model definitions.

The goal is for `main.go` to stay small and easy to scan.

## `internal`

`internal` contains application-private Go packages. Go gives this folder special meaning: packages inside `internal` cannot be imported freely by code outside this backend module.

Use `internal` for code that belongs to this backend application, not for public reusable libraries.

## `internal/config`

The config package reads environment variables and turns them into a typed `Config` struct.

It is responsible for:

- Loading local environment values.
- Reading required settings such as database connection values.
- Applying safe defaults such as the local server port.
- Returning clear errors when required settings are missing.

It should not:

- Connect to the database.
- Start the server.
- Know about HTTP routes.
- Contain business logic.

Other packages should avoid calling `os.Getenv` directly unless there is a strong reason. Prefer adding config values here first.

## `internal/database`

The database package creates and verifies the database connection.

It is responsible for:

- Creating the PostgreSQL connection pool.
- Pinging the database during startup.
- Returning the database pool to the application.

It should not:

- Contain SQL queries for specific features.
- Know about users, platforms, roles, or other domain concepts.
- Know about HTTP requests or Gin.

Feature-specific database queries should eventually live in a repository package, not in `internal/database`.

## JSON request bodies

Login, registration, platform creation, and platform updates share a strict JSON
decoder. They require `Content-Type: application/json` (valid parameters such as
`charset=utf-8` are accepted) and at most 64 KiB (65,536 bytes), including any
whitespace. A request must contain one JSON object with supported fields; only
JSON whitespace may follow it. Required-field and email validation still apply.

Unsupported content types return `415` with `{"error":"application/json required"}`.
Oversized bodies return `413` with `{"error":"request too large"}`. Malformed,
non-object, unknown-field, trailing-data, and binding-validation failures return
`400` with `{"error":"invalid request"}`. Login accepts email and password;
registration additionally accepts username. Refresh and logout remain
cookie-based and do not require JSON. Platform updates retain their existing
omitted/null/empty field semantics and endpoint-specific validation.

## Service dependencies

`AuthService` consumes private `userRepository` and `sessionRepository` interfaces;
`PlatformService` consumes `platformRepository`. Each contract lives alongside
its consuming service and contains only the operations it uses. Constructors
accept interface values; existing startup wiring supplies the same concrete
PostgreSQL repository pointers. Compile-time assertions check compatibility.

Service tests provide callback-based substitutes to exercise workflow decisions
without PostgreSQL. AuthService's private time function defaults to `time.Now`;
tests replace it per instance for deterministic UTC timestamps. Hashing and token
generation use the real helpers. Repository input/result types and error contracts
remain shared, and SQL transactions stay in the concrete repositories.

Grow interfaces when the consumer needs another operation. Split them when
consumers develop different responsibilities, rather than mirroring every method
added to a concrete repository or introducing a universal repository interface.

## Request diagnostics

The API writes request diagnostics as JSON to standard error using `log/slog`.
Each request handled by the router's middleware gets a new server-generated
`X-Request-ID`; client-provided IDs are ignored. Match that response header to
`request_id` in the logs. Next.js Server Actions do not expose this header to the
browser, so these IDs currently identify individual backend requests rather than
an end-to-end browser workflow.

INFO completion records include `method`, the matched `route` template (or
`unmatched`), `status`, and `duration_ms`. Unexpected handler or authentication
middleware failures also produce an ERROR record with an `operation`, `error_type`,
and `error_kind`. PostgreSQL failures include `db_code`, `db_table`, and
`db_constraint`. Readiness failures retain their existing 503 response and only
produce a completion record. Expected validation, authentication, and conflict
responses are not ERROR records.

Diagnostics omit query strings, raw paths, request/response headers, client IPs,
bodies, arbitrary error messages, and database connection settings. Unknown
errors retain their Go type but no message; PostgreSQL messages and details are
excluded because they may contain submitted values. Recovered panics include
their type and stack-frame locations, without panic text or request dumps.
Panic recovery returns the generic JSON 500 when the response has not started;
otherwise it aborts without appending a second response. Broken connections are
aborted without another response or failure record.

For local Compose development, inspect the backend container output with:

```powershell
docker compose -f docker-compose.local.dev.yml logs --follow backend
```

The build-mode equivalent uses `docker-compose.local.build.yml`. Startup and
configuration messages retain their existing logging behavior; no external log
collector or frontend request-ID display is configured.

## Route Registration

For now, routes are registered directly in `cmd/api/main.go` so application wiring stays visible while the backend is still small.

Example responsibility:

```go
router.GET("/live", handlers.Live())
router.GET("/ready", handlers.Ready(db))
router.POST("/auth/login", webAuthHandler.Login)
```

Route registration is responsible for:

- Defining API endpoint paths.
- Grouping related endpoints.
- Applying route-level middleware.
- Connecting routes to handler functions.

It should not:

- Parse request bodies.
- Run SQL queries.
- Contain business logic.
- Return JSON responses directly except for very rare cases.

Route registration answers: "Which handler should run for this HTTP request?"

## `internal/handlers`

Handlers are the HTTP layer. In other frameworks, these are often called controllers.

They are responsible for:

- Reading path parameters.
- Reading query parameters.
- Reading and validating JSON request bodies.
- Calling the next layer of the application.
- Choosing HTTP status codes.
- Returning JSON responses.

They should not:

- Contain large SQL queries.
- Own complex business rules.
- Know how tables are joined internally.
- Become large files that handle multiple unrelated features.

For simple endpoints, a handler may call a repository directly. For more complex workflows, a handler should call a service.

## `internal/models`

Models define the core data shapes used by the backend.

They are usually Go structs that match database records or important domain objects.

Example:

```go
type User struct {
	ID       int64  `json:"id" db:"id"`
	Email    string `json:"email" db:"email"`
	Username string `json:"username" db:"username"`
}
```

They are responsible for:

- Giving database/domain data a clear Go type.
- Defining shared field names and types.
- Providing tags for JSON responses and database mapping.

They should not:

- Connect to the database.
- Run queries.
- Handle HTTP requests.
- Contain route definitions.

Keep request/response-specific structs separate when the API shape differs from the database model. For example, a `CreateUserRequest` may include a password, but the `User` model should not expose one.

Platform handlers use named request and response structs and map domain records
to HTTP responses explicitly. Partial-update parsing preserves the difference
between omitted fields and a description explicitly cleared with `null` or an
empty string. The platform decoder retains strict JSON and request-size checks.

## `internal/repository`

Repositories contain database queries for a specific domain.

Example responsibilities:

- `CreateUser`
- `GetUserByEmail`
- `ListPlatforms`
- `AssignRoleToUser`

They are responsible for:

- Executing SQL queries.
- Scanning database rows into models.
- Returning models and errors to handlers or services.
- Keeping table-specific database details out of the HTTP layer.

They should not:

- Know about Gin.
- Read request bodies.
- Choose HTTP status codes.
- Return JSON responses.
- Contain broad business workflows that combine many unrelated actions.

Repositories answer: "How does this application read or write this data in the database?"

## `internal/middleware`

Middleware contains logic that runs before or around handlers.

Common examples:

- Authentication.
- Authorization.
- Request logging.
- CORS, if configured manually.
- Rate limiting.

Middleware is responsible for:

- Checking request-level concerns before the handler runs.
- Adding values to request context when needed.
- Stopping the request early when it is not allowed.

It should not:

- Contain feature-specific business logic.
- Run unrelated database workflows.
- Return normal feature responses.

The API applies Go's cross-origin protection before auth and platform handlers.
Login, registration, and platform mutations with a JSON body require
`Content-Type: application/json`. See the [backend connection map](../docs/map/objects/backend-connection.md)
for the modern browser policy and proxy requirements.

## Future Packages

These packages are not required for every feature, but they become useful as the backend grows.

### `internal/services`

Services contain business workflows that combine multiple steps.

Example responsibilities:

- Registering a user.
- Hashing a password.
- Creating a platform with ownership derived from the authenticated user.
- Checking whether a user can perform an action.

Services sit between handlers and repositories when the logic is more than a simple database call.

Like auth, platform services accept service-owned input structs, validate business
rules, and construct repository input structs internally. Known repository errors
are translated into service errors before handlers choose HTTP status codes.
Each layer keeps its errors in its existing `errors.go` file. Platform service
construction, types, validation, and related management operations are separated
by responsibility.

## Request Flow

A typical request should eventually flow like this:

```text
HTTP request
-> route
-> middleware
-> handler
-> service
-> repository
-> database
-> JSON response
```

For simple endpoints, the service layer can be skipped:

```text
HTTP request
-> route
-> handler
-> repository
-> database
-> JSON response
```

## Migrations

The `migrations` directory contains SQL files that define database schema changes.

Each migration should have:

- An `.up.sql` file for applying the change.
- A `.down.sql` file for rolling the change back.

Do not create tables manually in application startup code. Schema changes should be captured in migrations.

## Integration Tests

Handler tests share an API fixture with explicit route wiring. The integration-only
`internal/testutil` package provisions and cleans up a migrated database per
fixture. Migration tests live in `migrations` and depend only on that database
utility. See [TESTING.md](../TESTING.md) for the isolated runner and required test
database permissions.

## Scripts

The `scripts` directory contains helper scripts for local development.

The migration script should use the same environment variable contract as the API config so local setup stays consistent.

## General Rules

- Keep `main.go` readable.
- Keep route registration in `cmd/api/main.go` while the backend is small.
- Keep HTTP request/response logic in `internal/handlers`.
- Keep database connection setup in `internal/database`.
- Keep table/domain structs in `internal/models`.
- Add repositories when SQL queries start appearing.
- Add services when workflows involve business rules or multiple repositories.
- Do not let one package become a dumping ground.
