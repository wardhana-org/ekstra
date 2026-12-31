---
type: object
title: Creator platform
description: Owner-managed creator identity, profile and public visibility.
cluster: core
universe: live
status: verified
verified_on: 2026-12-31
verified_commit: 5fd60a384719bc57f96d9fa5157c85f1f951ca66
entity: backend/internal/models/platform_model.go
sources: ["backend/internal/models/platform_model.go","backend/internal/handlers/platform_handler.go","backend/internal/handlers/platform_request.go","backend/internal/handlers/json_request.go","backend/internal/handlers/platform_types.go","backend/internal/services/platform_management_service.go","backend/internal/services/platform_validation.go","backend/internal/repository/platform_repository.go","backend/internal/middleware/auth.go","backend/migrations/000008_enforce_single_platform_owner.up.sql","frontend/features/platforms/types.ts","frontend/features/platforms/api.ts","frontend/features/platforms/actions.ts","backend/internal/diagnostics/request.go","backend/internal/diagnostics/errors.go","backend/internal/middleware/diagnostics.go","backend/internal/handlers/response.go","backend/internal/handlers/diagnostics_integration_test.go","backend/internal/handlers/json_request_test.go","backend/internal/handlers/json_request_integration_test.go","backend/internal/services/workflow_dependencies_test.go","backend/internal/services/platform_service.go","backend/internal/services/platform_workflow_test.go","backend/migrations/000009_enforce_platform_status.up.sql","backend/migrations/platform_status_integration_test.go"]
---

# Creator platform

`Platform` is the creator's owned profile; `PublicPlatform` is the smaller
anonymous response shape.

## Why this shape

Claims were rechecked on 2026-12-31 against the draft-management source commit
recorded above.

Ownership comes from authenticated user state. Database uniqueness enforces one
platform per user even under concurrent creation; public responses expose a
deliberate subset instead of leaking the owner-management record.

## Shape

- Platform status is constrained to `active`/`inactive` by
  [migration 000009](../../../backend/migrations/000009_enforce_platform_status.up.sql#L1).
  It is independent of public/private visibility. Inactive platforms retain owner
  reads, reject writes and remain publicly hidden without rewriting `is_public`.
  No inactivity automation or creator status setter exists. The
  [migration regression](../../../backend/migrations/platform_status_integration_test.go#L1)
  rejects unsupported existing values without silently converting them.
- [Video draft management](../processes/manage-video-drafts.md) follows those
  same permissions; drafts do not become public when a platform becomes public.

- [PlatformService](../../../backend/internal/services/platform_service.go#L10)
  consumes a private four-operation `platformRepository` interface. Production
  still supplies the existing SQL repository; callback substitutes test application
  decisions without PostgreSQL. [Workflow tests](../../../backend/internal/services/platform_workflow_test.go#L13)
  cover early exits, conflicts, normalization, partial updates and read/update
  failures. Database constraints and concurrency remain integration-test concerns.

- [Platform types](../../../backend/internal/models/platform_model.go#L5) separate
  public fields from ownership, visibility, status and timestamps.
- [Create handler](../../../backend/internal/handlers/platform_handler.go#L35)
  derives the owner from middleware. [Creation](../../../backend/internal/repository/platform_repository.go#L56)
  defaults to private and active; [migration 000008](../../../backend/migrations/000008_enforce_single_platform_owner.up.sql#L1)
  enforces unique ownership.
- [Shared JSON decoding](../../../backend/internal/handlers/json_request.go#L19)
  enforces the same 64 KiB, single-object, unknown-field and content-type policies
  for platform mutations and login/registration. Required binding tags are
  validated; platform-specific validation remains in the existing service.
  [Update field parsing](../../../backend/internal/handlers/platform_request.go#L11)
  distinguishes omission from explicit description clearing. The
  [service](../../../backend/internal/services/platform_management_service.go#L40)
  passes partial updates to [owner-scoped SQL](../../../backend/internal/repository/platform_repository.go#L84).
- [Public lookup](../../../backend/internal/repository/platform_repository.go#L103)
  requires a public, active platform. [Frontend reads](../../../frontend/features/platforms/api.ts#L30)
  distinguish missing, forbidden and service-unavailable responses.
- Unexpected [handler failures](../../../backend/internal/handlers/platform_handler.go#L20)
  retain generic responses while recording a static platform operation and safe
  diagnostic attributes. Authentication failures are recorded by middleware
  before the handler runs. [Database regressions](../../../backend/internal/handlers/diagnostics_integration_test.go#L95)
  check correlation without exposing database details or changing cookies.

## Connected to

- **owns:** creator identity/profile and visibility rules.
- **owned-by:** authenticated owner user, enforced through [authentication](authentication.md).
- **joins:** [backend connection](backend-connection.md) for frontend reads/mutations.
- **looks-like-but-is-not:** creator content, subscriptions, an operator team or payment account.
- **processes:** [creation](../processes/create-platform.md) and
  [visibility](../processes/change-platform-visibility.md).

## If you change this

- **Hits:** profile shape affects Go response projection, frontend types/validators
  and rendering. Ownership/cardinality affects service checks, SQL constraints,
  creator routing and concurrent-creation tests. Visibility affects public lookup,
  settings actions and launch/hide tests.
- **Does not hit:** changing a profile description does not alter token rotation;
  making a platform public does not publish content or grant paid access.

## Surfaces

| Surface | Role |
| --- | --- |
| Creator pages and server actions | Read/manage the owner's platform |
| Go platform handler/service/repository | Validate, project and persist |
| Public profile page | Reads the public projection by slug |

## See

- Source: [Platform model](../../../backend/internal/models/platform_model.go#L13).
- Checks: [platform API tests](../../../backend/internal/handlers/platform_integration_test.go#L33),
  [ownership/migration tests](../../../backend/migrations/platform_ownership_integration_test.go#L36),
  [browser tests](../../../frontend/tests/platforms/platforms.spec.ts#L14),
  [test commands](../../../TESTING.md).
