# Ekstra

Ekstra is an early-stage membership platform inspired by Patreon. The project
currently provides the backend foundation for user authentication, platforms,
and role-based access control, together with a plain public homepage, functional
authentication views, and creator platform setup and management.

> **Project status:** early development. Password authentication and secure
> session rotation, frontend authentication views, and creator platform setup are
> implemented. Content publishing, memberships, and payments are not yet implemented.
> Authentication and creator platforms have unit, database integration, and browser tests.

## Contents

- [Goals](#goals)
- [Scope](#scope)
- [Non-goals](#non-goals)
- [Current implementation](#current-implementation)
- [Architecture](#architecture)
- [Repository structure](#repository-structure)
- [Running locally](#running-locally)
- [Docker development and build modes](#docker-development-and-build-modes)
- [Database migrations](#database-migrations)
- [Configuration](#configuration)
- [HTTP endpoints](#http-endpoints)
- [Database schema](#database-schema)
- [Development](#development)
- [Roadmap](#roadmap)

## Goals

- Build a modern, professional, mobile-first platform where creators can
  publish, manage, and monetize digital creative works.
- Support multiple content formats, including videos, images, written content,
  recipes, books, PDFs, and other downloadable files.
- Make recurring memberships the primary monetization model so creators can
  develop predictable and sustainable income.
- Allow creators to supplement membership income by selling individual pieces
  of content as one-time purchases.
- Give creators control over their membership offerings, prices, benefits, and
  content-access rules.
- Allow each user to own at most one creator platform.
- Give members a convenient way to discover creators, purchase content, manage
  memberships, and access everything available to them.
- Provide creators with understandable analytics for evaluating audience
  growth, content performance, membership health, and revenue.
- Serve independent creators through a deliberately single-owner Standard plan
  in which only the platform owner can access creator-management tools.
- Allow established creators to operate as professional teams through a higher
  plan with invited operators, role management, granular permissions, audit
  history, and more sophisticated analytics.
- Preserve the platform owner's ultimate authority over ownership, payouts,
  operator access, security, and other critical platform settings.
- Protect creator ownership by treating purchases as access to or licences for
  creative works unless a creator explicitly offers different terms.
- Maintain secure accounts, content access, payments, sessions, and transparent
  records of platform fees and creator earnings.

## Scope

## Non-goals

## Current implementation

Implemented:

- Password registration and login.
- Argon2id password hashing.
- Opaque access and refresh tokens stored as hashes.
- HTTP-only authentication cookies.
- Refresh-token rotation, race handling, and reuse detection.
- Session revocation during logout.
- Authentication security-event records.
- PostgreSQL tables for users, platforms, RBAC, sessions, and tokens.
- Liveness and database-readiness endpoints.
- Plain homepage, registration, login, protected account view, logout, and session restoration.
- Private creator platform creation, owner settings, manual public visibility, and public profile pages.
- Creator video draft creation, listing, reopening and version-checked title/summary editing, without file uploads.
- Two platform statuses: active (editable) and inactive (owner-readable, read-only and publicly hidden).
- Local development and production-like Docker Compose configurations.
- Permanent authentication tests and a GitHub Actions workflow; see [TESTING.md](TESTING.md).

Not yet implemented:

- Password reset and email verification workflows.
- Platform operator invitations and permission management.
- Membership tiers, subscriptions, and payments.
- Video file uploads, content publication and member feeds.
- Administrative interfaces.
- Production deployment and operational monitoring.

## Architecture

```mermaid
flowchart LR
    Browser[Browser] --> Nginx[Nginx]
    Nginx -->|All other paths| Frontend[Next.js frontend]
    Nginx -->|/api/*| Backend[Go API]
    Frontend -.->|Server-side API requests| Backend
    Backend --> Database[(PostgreSQL)]
```

Nginx provides one local entry point. Requests under `/api/` are forwarded to
the Go backend with the `/api` prefix removed. All other requests are forwarded
to Next.js. The frontend also defines an `/api/:path*` rewrite for situations
where it is accessed without Nginx.

The backend follows this request flow:

```text
HTTP route -> handler -> service -> repository -> PostgreSQL
```

- Handlers parse HTTP requests and select response status codes.
- Services implement authentication and session workflows.
- Repositories own SQL queries and transactions.
- Migrations are the source of truth for the database schema.

The proposed end-to-end media pipeline is documented in
[`VIDEO_UPLOAD_LIFECYCLE.md`](video-upload-lifecycle/VIDEO_UPLOAD_LIFECYCLE.md).

### Planned hosted infrastructure

**Provider decision (2026-12-30): IDCloudHost** for application hosting and
managed S3-compatible Object Storage. The Next.js frontend, Go API, PostgreSQL,
RabbitMQ and media workers are planned for IDCloudHost-hosted infrastructure.
Specific service products, instance sizes, topology and deployment automation
remain to be selected; this does not claim an existing deployment or managed
database/broker availability.

Media originals and generated files will use private buckets in
[IDCloudHost Object Storage](https://idcloudhost.com/object-storage/). We configure
the buckets, access credentials and application integration while IDCloudHost
operates the storage service. The [video lifecycle](video-upload-lifecycle/README.md#intended-storage-provider)
owns the upload, verification and cleanup requirements; S3 compatibility does not
establish that all required guarantees are supported.

Development services can run locally while real storage tests connect to a
separate IDCloudHost development bucket. Those tests require active storage
access and may incur charges. The
[implementation roadmap](docs/map/video-pipeline-roadmap.md) keeps storage
qualification as the first milestone before dependent upload behavior is enabled.

## Repository structure

```text
ekstra/
  backend/
    cmd/api/                 API entry point and route registration
    internal/auth/           Password and token primitives
    internal/config/         Environment configuration
    internal/database/       PostgreSQL connection setup
    internal/handlers/       HTTP handlers and responses
    internal/models/         Database and domain structures
    internal/repository/     SQL queries and transactions
    internal/services/       Authentication workflows
    migrations/              Versioned PostgreSQL migrations
    scripts/                 Local migration helper
  docker/nginx/              Local reverse-proxy configuration
  frontend/
    app/                     Next.js App Router entry points
    features/                Feature-specific components and server auth workflows
    public/                  Static assets
  docker-compose.local.dev.example.yml
  docker-compose.local.build.example.yml
```

More detailed component conventions are documented in
[`backend/README.md`](backend/README.md) and
[`frontend/README.md`](frontend/README.md). Frontend code conventions are in
[`frontend/AGENTS.md`](frontend/AGENTS.md).

For source-backed feature navigation and change-impact guidance, start with the
[system map](docs/map/AGENTS.md). Run `node docs/map/_tools/map.mjs check` to
validate its links, generated indexes, and reviewed source revisions.

## Running locally

### Prerequisites

- Docker Desktop with Docker Compose.
- PowerShell for the commands shown below.

Go and Node.js are not required on the host when the complete stack is run
through Docker.

### Daily development

Create a local Compose file:

```powershell
Copy-Item docker-compose.local.dev.example.yml docker-compose.local.dev.yml
```

Start PostgreSQL, apply the migrations, and then start the application:

```powershell
docker compose -f docker-compose.local.dev.yml up --detach db

docker compose -f docker-compose.local.dev.yml `
  --profile tools run --rm migrate

docker compose -f docker-compose.local.dev.yml up
```

The local services are available at:

| Service | Address |
|---|---|
| Application | <http://localhost:8080> |
| Backend liveness | <http://localhost:8080/api/live> |
| Backend readiness | <http://localhost:8080/api/ready> |
| PostgreSQL | `localhost:5433` |

`NGINX_PORT` and `POSTGRES_PORT` can be set before starting Compose to replace
the default host ports.

Stop the stack with:

```powershell
docker compose -f docker-compose.local.dev.yml down
```

Named volumes preserve the database, Go caches, and frontend dependencies.
Add `--volumes` only when those local volumes should also be deleted.

## Docker development and build modes

The repository provides two Compose configurations for different jobs.

| | Development mode | Build mode |
|---|---|---|
| File | `docker-compose.local.dev.example.yml` | `docker-compose.local.build.example.yml` |
| Purpose | Daily coding and fast feedback | Production-like local verification |
| Frontend | `next dev` with hot reload | Compiled standalone Next.js server |
| Backend | `go run ./cmd/api` | Compiled Go binary |
| Source code | Bind-mounted into containers | Copied into container images |
| Dependencies | Installed or downloaded when containers start | Installed during image builds |
| Code changes | Reflected without rebuilding | Require an image rebuild |
| Runtime images | Node and Go development images | Minimal application runtime images |

Use development mode while editing the application. Use build mode to confirm
that the Dockerfiles and production builds work without source mounts or
development servers.

To run build mode:

```powershell
Copy-Item docker-compose.local.build.example.yml docker-compose.local.build.yml

docker compose -f docker-compose.local.build.yml up --detach db

docker compose -f docker-compose.local.build.yml `
  --profile tools run --rm migrate

docker compose -f docker-compose.local.build.yml up --build
```

Both modes use Nginx, PostgreSQL, the same backend environment contract, and an
optional migration service. Do not run both modes simultaneously with their
default ports.

## Database migrations

Migrations do not run automatically when the application starts. Apply them
before using endpoints that access application tables.

The Docker migration service uses the migration files from
`backend/migrations`:

```powershell
docker compose -f docker-compose.local.dev.yml `
  --profile tools run --rm migrate
```

When the `migrate` command is installed on the host, the PowerShell helper can
also be used from the backend directory:

```powershell
cd backend
Copy-Item .env.example .env
./scripts/migrate.ps1 up
```

Available helper commands are `up`, `down`, `create`, and `force`. Review a
rollback before running `down`, and use `force` only to repair a known migration
state.

Current migrations:

| Version | Purpose |
|---|---|
| `000001` | Users, password providers, platforms, and RBAC tables |
| `000002` | Authentication sessions and tokens |
| `000003` | Refresh-token lifecycle metadata and security events |
| `000004` | Correct password and external-provider uniqueness rules |
| `000005` | Creator content, media assets, access rules, memberships, offers, and tags |
| `000006` | Enforce platform-wide IDR pricing using whole-rupiah amounts |
| `000007` | Enforce complete and unambiguous authentication provider records |
| `000008` | Limit each user to owning at most one creator platform |
| `000009` | Constrain platform status to active/inactive without automatic conversion |
| `000010` | Atomic draft-creation ledger and paginated video-draft index |
| `000011` | Retain version-bound draft-deletion proof for safe discard retries |

## Configuration

### Backend

The backend reads `backend/.env` during direct local execution and environment
variables in containers.

| Variable | Required | Default | Purpose |
|---|---:|---|---|
| `APP_ENV` | No | `local` | Application environment |
| `APP_PORT` | No | `8080` | Backend HTTP port |
| `DB_HOST` | Yes | — | PostgreSQL host |
| `DB_PORT` | Yes | — | PostgreSQL port |
| `DB_USER` | Yes | — | PostgreSQL user |
| `DB_PASSWORD` | Yes | — | PostgreSQL password |
| `DB_NAME` | Yes | — | PostgreSQL database |
| `DB_SSLMODE` | No | `disable` | PostgreSQL SSL mode |
| `TRUSTED_PROXIES` | No | none | Comma-separated trusted proxy addresses or CIDRs |
| `AUTH_COOKIE_SECURE` | No | `true` in production | Require HTTPS for authentication cookies |
| `AUTH_COOKIE_DOMAIN` | No | current host | Authentication cookie domain |
| `AUTH_COOKIE_SAME_SITE` | No | `lax` | `default`, `lax`, `strict`, or `none` |

See [`backend/.env.example`](backend/.env.example) for a local template.

### Frontend

| Variable | Default | Purpose |
|---|---|---|
| `BACKEND_API_URL` | `http://localhost:8080` | Backend destination for server API requests and Next.js API rewrites |

The Compose files set this to the backend container address.

## HTTP endpoints

Through Nginx, backend routes are exposed under `/api`.

| Method | Public path | Purpose |
|---|---|---|
| `GET` | `/api/live` | Process liveness check |
| `GET` | `/api/ready` | Database readiness check |
| `POST` | `/api/auth/register` | Create a password user and session |
| `POST` | `/api/auth/login` | Create a session from password credentials |
| `GET` | `/api/auth/me` | Return the authenticated user |
| `POST` | `/api/auth/refresh` | Rotate the refresh token and issue new cookies |
| `POST` | `/api/auth/logout` | Revoke the current session and clear cookies |
| `POST` | `/api/platforms` | Create the authenticated user's private creator platform |
| `GET` | `/api/me/platform` | Return the authenticated owner's platform |
| `PATCH` | `/api/me/platform` | Update the owner's details or visibility |
| `GET` | `/api/public/platforms/:slug` | Return a public, active platform's public profile |
| `POST` | `/api/platforms/:platformId/content` | Idempotently create a VIDEO draft |
| `GET` | `/api/platforms/:platformId/content` | Paginate the owner's VIDEO drafts |
| `GET` | `/api/content/:contentId` | Read the owner's saved video metadata |
| `PATCH` | `/api/content/:contentId` | Save title/summary with expectedContentVersion |
| `DELETE` | `/api/content/:contentId` | Discard a draft with expectedContentVersion; retain media |

Video draft endpoints save only post metadata; uploading/attaching a video is
not implemented. See the [draft API contract](backend/README.md#video-draft-api)
and [A0 implementation boundary](video-upload-lifecycle/a-initialize-upload.md#a0-create-or-reuse-a-video-draft).

Each platform has a default **20-draft cap** across content kinds, configurable
through the positive `PLATFORM_DRAFT_LIMIT` backend setting. The UI displays the
server-supplied count/limit. Creation retries do not spend another slot; confirmed
discard frees a slot. Existing drafts remain readable/editable at capacity.

The authentication endpoints use HTTP-only `access_token` and `refresh_token`
cookies. Access tokens expire after 15 minutes, refresh tokens after 30 days,
and sessions have a 90-day absolute lifetime.

Platform owner endpoints require an authenticated, active user. Creation accepts
`name`, `slug`, and optional `description`; the owner is always derived from the
session. Responses use a `{ "platform": ... }` envelope. New platforms are private
and active. Names have 1–255 characters; slugs have 1–255 ASCII letters/digits
separated by single hyphens and are normalized to lowercase. Descriptions are
plain text; blank descriptions are stored as `NULL`.

`PATCH /api/me/platform` accepts `name`, `description`, and `is_public`; omitted
fields remain unchanged. An empty or `null` description clears it. The slug,
owner, ID, and status cannot be changed through these endpoints. Mutations require
`application/json`, reject unknown fields, and have a 64 KiB body limit. Invalid
input returns `400`, an invalid session `401`, disallowed management `403`, an
absent platform `404`, ownership/slug conflicts `409`, oversized bodies `413`,
and unsupported content types `415`. Unexpected service failures return a generic
`500` without clearing authentication cookies.

Non-active platforms are read-only for their owner. Public responses contain only
`id`, `name`, `slug`, and `description`; private, non-active, and missing platforms
all return `404`, including when the owner visits the public URL. Platform API and
frontend reads are uncached, so subsequent requests immediately reflect visibility
changes. Apply migrations through `000008` before using these endpoints.

## Database schema

```mermaid
erDiagram
    users {
        bigint id PK
        string email UK
        string username UK
        string status
        timestamp created_at
        timestamp updated_at
    }

    user_auth_providers {
        bigint id PK
        bigint user_id FK
        string provider
        string provider_user_id
        text password_hash
        timestamp created_at
        timestamp updated_at
    }

    auth_sessions {
        bigint id PK
        bigint user_id FK
        string client_type
        string device_name
        text user_agent
        text ip_address
        timestamp created_at
        timestamp last_seen_at
        timestamp expires_at
        timestamp absolute_expires_at
        timestamp revoked_at
        string revoked_reason
        timestamp reuse_detected_at
    }

    auth_tokens {
        bigint id PK
        bigint session_id FK
        text token_hash UK
        string token_type
        int generation
        timestamp created_at
        timestamp expires_at
        timestamp used_at
        bigint replaced_by_token_id FK
        timestamp reuse_grace_expires_at
        timestamp revoked_at
        string revoked_reason
    }

    auth_security_events {
        bigint id PK
        bigint user_id FK
        bigint session_id FK
        bigint token_id FK
        string event_type
        text ip_address
        text user_agent
        jsonb metadata
        timestamp created_at
    }

    platforms {
        bigint id PK
        bigint owner_user_id FK, UK
        string name
        string slug UK
        text description
        boolean is_public
        string status
        timestamp created_at
        timestamp updated_at
    }

    rbac_roles {
        bigint id PK
        string name
        string code UK
        string scope_type
        timestamp created_at
        timestamp updated_at
    }

    rbac_permissions {
        bigint id PK
        string name
        string code UK
        timestamp created_at
        timestamp updated_at
    }

    rbac_role_permissions {
        bigint id PK
        bigint role_id FK
        bigint permission_id FK
        timestamp created_at
    }

    rbac_user_roles {
        bigint id PK
        bigint user_id FK
        bigint role_id FK
        timestamp created_at
    }

    platform_operators {
        bigint id PK
        bigint user_id FK
        bigint platform_id FK
        bigint role_id FK
        timestamp created_at
    }

    contents {
        bigint id PK
        bigint platform_id FK
        bigint created_by_user_id FK
        bigint updated_by_user_id FK
        string content_type
        string title
        string slug
        text summary
        string status
        timestamp scheduled_for
        timestamp published_at
        timestamp archived_at
        bigint version
        timestamp created_at
        timestamp updated_at
    }

    content_draft_creation_requests {
        bigint platform_id PK, FK
        uuid creation_key PK
        string request_hash
        bigint original_content_id
        timestamp created_at
    }

    content_draft_deletions {
        bigint content_id PK
        bigint platform_id FK
        bigint deleted_version
        timestamp deleted_at
    }

    content_bodies {
        bigint id PK
        bigint content_id FK, UK
        string body_format
        text body_text
        jsonb body_json
        timestamp created_at
        timestamp updated_at
    }

    media_assets {
        bigint id PK
        bigint platform_id FK
        bigint uploaded_by_user_id FK
        string media_kind
        string original_filename
        string mime_type
        bigint byte_size
        string status
        string storage_provider
        string storage_bucket
        text original_object_key UK
        string provider_checksum_algorithm
        text provider_checksum
        string sha256_checksum
        int width
        int height
        bigint duration_ms
        int page_count
        jsonb metadata
        string failure_code
        timestamp ready_at
        timestamp deleted_at
        timestamp created_at
        timestamp updated_at
    }

    content_assets {
        bigint id PK
        bigint platform_id FK
        bigint content_id FK
        bigint media_asset_id FK
        string asset_role
        int sort_order
        boolean is_required
        text caption
        text alt_text
        timestamp created_at
    }

    content_access_policies {
        bigint id PK
        bigint content_id FK, UK
        string access_mode
        string membership_scope
        string preview_mode
        timestamp created_at
        timestamp updated_at
    }

    membership_tiers {
        bigint id PK
        bigint platform_id FK
        string name
        string slug
        text description
        bigint price_amount
        string currency
        string billing_interval
        int billing_interval_count
        string status
        int sort_order
        timestamp created_at
        timestamp updated_at
        timestamp archived_at
    }

    membership_tier_benefits {
        bigint id PK
        bigint membership_tier_id FK
        text description
        int sort_order
        timestamp created_at
        timestamp updated_at
    }

    content_membership_tiers {
        bigint platform_id FK
        bigint content_id PK, FK
        bigint membership_tier_id PK, FK
        timestamp created_at
    }

    content_offers {
        bigint id PK
        bigint content_id FK
        bigint created_by_user_id FK
        bigint price_amount
        string currency
        string status
        int access_duration_days
        timestamp sale_starts_at
        timestamp sale_ends_at
        timestamp created_at
        timestamp updated_at
        timestamp archived_at
    }

    tags {
        bigint id PK
        bigint platform_id FK
        string name
        string slug
        timestamp created_at
    }

    content_tags {
        bigint platform_id FK
        bigint content_id PK, FK
        bigint tag_id PK, FK
        timestamp created_at
    }

    users ||--o{ user_auth_providers : authenticates_with
    users ||--o{ auth_sessions : signs_in_with
    users ||--o{ auth_security_events : associated_with
    users ||--o| platforms : owns
    users ||--o{ rbac_user_roles : has
    users ||--o{ platform_operators : operates
    users ||--o{ contents : creates
    users ||--o{ media_assets : uploads
    users ||--o{ content_offers : configures

    auth_sessions ||--o{ auth_tokens : issues
    auth_sessions ||--o{ auth_security_events : records
    auth_tokens o|--o{ auth_tokens : replaces
    auth_tokens ||--o{ auth_security_events : triggers

    platforms ||--o{ platform_operators : has
    platforms ||--o{ contents : owns
    platforms ||--o{ content_draft_creation_requests : retains_creation_identity
    platforms ||--o{ content_draft_deletions : retains_deletion_proof
    platforms ||--o{ media_assets : owns
    platforms ||--o{ membership_tiers : offers
    platforms ||--o{ tags : defines

    rbac_roles ||--o{ rbac_user_roles : assigned_to
    rbac_roles ||--o{ platform_operators : assigned_to
    rbac_roles ||--o{ rbac_role_permissions : has

    rbac_permissions ||--o{ rbac_role_permissions : included_in

    contents ||--o| content_bodies : has
    contents ||--o{ content_assets : includes
    media_assets ||--o{ content_assets : attached_as
    contents ||--o| content_access_policies : governed_by
    contents ||--o{ content_membership_tiers : grants
    membership_tiers ||--o{ content_membership_tiers : unlocks
    membership_tiers ||--o{ membership_tier_benefits : lists
    contents ||--o| content_offers : sold_through
    contents ||--o{ content_tags : tagged_with
    tags ||--o{ content_tags : assigned_as
```

### Platform ownership

Each user may own zero or one platform. Every platform has exactly one owner.
Migration `000008` enforces this with `UNIQUE (owner_user_id)` on `platforms`,
including private and inactive platforms. Operator assignments are independent of
ownership and are not limited by this constraint.

The migration fails if existing users own multiple platforms; it does not delete
platforms or choose an owner automatically. Resolve duplicate ownership records
before applying it. Rolling back `000008` removes the ownership limit.

### Pricing currency

Ekstra prices are denominated exclusively in Indonesian rupiah (`IDR`). Creators
choose the numerical price but cannot select a currency. `price_amount` stores a
whole-rupiah integer without a decimal component, so `50000` represents
`Rp50.000`. Membership tiers and individual content offers retain the fixed
`currency` field so monetary records remain explicit, while the database defaults
and constrains it to `IDR`.

### Authentication data lifecycle

- Raw passwords are never stored. Password providers store Argon2id hashes.
- Password-provider records require a nonblank hash and no external provider ID.
- External-provider records require a nonblank provider ID and no password hash.
- Raw access and refresh tokens are returned only through HTTP-only cookies.
- The database stores SHA-256 token hashes rather than raw tokens.
- Refreshing creates a new access token and refresh token in one transaction.
- A rotated refresh token points to its replacement and has a short race grace
  period for concurrent browser requests.
- Reuse outside the grace behavior revokes the session and records a security
  event.
- Logging out revokes the session and its active tokens.

## Development

### Backend checks

Run from `backend` when Go is installed locally:

```powershell
go test ./...
go vet ./...
gofmt -w .
```

`go test ./...` runs password, token, and password-policy unit tests. The complete
auth suite also exercises PostgreSQL and the browser. From the repository root,
run `node scripts/test-auth.mjs` after the setup in [TESTING.md](TESTING.md).

### Frontend checks

Run from `frontend` when Node.js dependencies are installed:

```powershell
npm run lint
npm run build
```

Frontend code should follow the project conventions in
[`frontend/AGENTS.md`](frontend/AGENTS.md).

## Roadmap

Near-term work includes:

1. Expand regression coverage as authentication and creator features grow.
2. Enforce account status and add authentication abuse protection.
3. Add password reset and email verification workflows.
4. Implement platform operator invitations and permissions.
5. Define membership tiers and subscription behavior.
6. Select and integrate a payment provider.
7. Add creator publishing and member-facing content.
8. Define production deployment, monitoring, backups, and secret management.
