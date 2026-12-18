---
type: process
title: Create a creator platform
description: An active authenticated user creates one private platform with a unique slug.
universe: live
status: stale
verified_on: 2026-12-18
verified_commit: a72c130a76118aa537b5db30f1224e1dc0da3e64
sources: ["frontend/features/platforms/actions.ts","frontend/features/platforms/api.ts","backend/cmd/api/main.go","backend/internal/middleware/auth.go","backend/internal/handlers/platform_handler.go","backend/internal/handlers/platform_request.go","backend/internal/services/platform_management_service.go","backend/internal/repository/platform_repository.go","backend/migrations/000008_enforce_single_platform_owner.up.sql","backend/internal/diagnostics/request.go","backend/internal/diagnostics/errors.go","backend/internal/middleware/diagnostics.go","backend/internal/handlers/response.go","backend/internal/handlers/diagnostics_integration_test.go","backend/internal/handlers/json_request.go","backend/internal/handlers/json_request_test.go","backend/internal/handlers/json_request_integration_test.go"]
consumes: ["../objects/authentication.md", "../objects/backend-connection.md"]
produces: ["../objects/creator-platform.md"]
---

# Create a creator platform

An authenticated active user supplies profile details and receives one owned,
private platform.

Shared-JSON claims and affected citations were rechecked against the working
source. Recording the reviewed source commit is pending until these changes are committed.

## Input → Movement → Output

Input is name, slug and optional description. Next.js sends the mutation; Go
derives ownership, validates and persists it. Output is the owned platform and a
creator-page redirect, or a conflict/validation/recovery response.

## Why this shape

The client cannot choose the owner. An application precheck gives a useful error,
while database uniqueness closes concurrent creation races.

## Steps

1. [createPlatform](../../../frontend/features/platforms/actions.ts#L34) uses the
   shared mutation action and [creator-session checks](../../../frontend/features/platforms/api.ts#L23).
2. [Route wiring](../../../backend/cmd/api/main.go#L69) applies the
   [request-source check](../objects/backend-connection.md) before
   [active-user middleware](../../../backend/internal/middleware/auth.go#L21).
3. [Create handler](../../../backend/internal/handlers/platform_handler.go#L35)
   uses [strict decoding](../../../backend/internal/handlers/json_request.go#L19)
   and obtains owner ID from authenticated state.
   Unexpected authentication or handler failures retain generic responses and
   record safe diagnostics through the shared backend request context.
4. [Service](../../../backend/internal/services/platform_management_service.go#L11)
   normalizes input and checks existing ownership. [Repository](../../../backend/internal/repository/platform_repository.go#L56)
   inserts private/active defaults and translates unique conflicts. The
   [owner constraint](../../../backend/migrations/000008_enforce_single_platform_owner.up.sql#L1)
   supplies the concurrent guard.
5. [Frontend response handling](../../../frontend/features/platforms/actions.ts#L14)
   redirects success, displays slug/ownership errors or sends 401 to session
   recovery without automatically replaying the mutation.

## If you change this

- **Hits:** create form/action, input validation, error translation, SQL constraints
  and ownership/concurrent-creation tests. Schema/cardinality changes need a migration.
- **Does not hit:** creating the private platform does not make it public; follow
  [visibility](change-platform-visibility.md) for that separate mutation.

## Surfaces

| Surface | Role |
| --- | --- |
| Creator form / server action | Collects input and interprets errors |
| Go platform workflow / PostgreSQL | Authorizes, validates and persists ownership |

## See

- Objects: [platform](../objects/creator-platform.md), [auth](../objects/authentication.md), [transport](../objects/backend-connection.md).
- Source: [create action](../../../frontend/features/platforms/actions.ts#L34).
- Checks: [API platform tests](../../../backend/internal/handlers/platform_integration_test.go#L33),
  [cross-origin mutation coverage](../../../backend/internal/handlers/csrf_integration_test.go#L12),
  [concurrent ownership](../../../backend/migrations/platform_ownership_integration_test.go#L55),
  [browser creation](../../../frontend/tests/platforms/platforms.spec.ts#L14), [test commands](../../../TESTING.md).
