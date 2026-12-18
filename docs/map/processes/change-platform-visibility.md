---
type: process
title: Change platform visibility
description: Owner-controlled launch/hide updates and anonymous public-profile lookup.
universe: live
status: stale
verified_on: 2026-12-18
verified_commit: a72c130a76118aa537b5db30f1224e1dc0da3e64
sources: ["frontend/features/platforms/actions.ts","frontend/features/platforms/api.ts","frontend/lib/backend.ts","frontend/app/p/[slug]/page.tsx","backend/cmd/api/main.go","backend/internal/handlers/platform_handler.go","backend/internal/services/platform_management_service.go","backend/internal/repository/platform_repository.go","backend/internal/diagnostics/request.go","backend/internal/diagnostics/errors.go","backend/internal/middleware/diagnostics.go","backend/internal/handlers/response.go","backend/internal/handlers/diagnostics_integration_test.go","backend/internal/handlers/json_request.go","backend/internal/handlers/json_request_test.go","backend/internal/handlers/json_request_integration_test.go"]
consumes: ["../objects/authentication.md", "../objects/creator-platform.md", "../objects/backend-connection.md"]
produces: ["../objects/creator-platform.md"]
---

# Change platform visibility

The owner updates `is_public`; public readers only see an active, public profile.

Shared-JSON claims and affected citations were rechecked against the working
source. Recording the reviewed source commit is pending until these changes are committed.

## Input → Movement → Output

Input is a Make public / Make private action from the owner. Go updates the
owner's platform, and the public lookup observes the saved visibility. Output
is an owner confirmation plus a publicly readable profile or a missing result.

## Why this shape

The browser cannot grant itself access by changing rendering state. Public
visibility is enforced by the database query and returned through uncached reads.

## Steps

1. [Visibility actions](../../../frontend/features/platforms/actions.ts#L40)
   send `PATCH /me/platform` after session checks. The shared action's
   [401 branch](../../../frontend/features/platforms/actions.ts#L21) discards the
   mutation and returns through safe recovery rather than replaying it.
2. The [request-source check](../objects/backend-connection.md) runs before the
   [owner route](../../../backend/cmd/api/main.go#L69). The
   [update handler](../../../backend/internal/handlers/platform_handler.go#L62)
   passes authenticated ownership to the [service](../../../backend/internal/services/platform_management_service.go#L40).
   Unexpected handler failures record safe operation/error diagnostics with the
   backend request ID while preserving generic responses and existing cookies.
3. [Owner-scoped update](../../../backend/internal/repository/platform_repository.go#L84)
   applies `is_public` only to an active platform; other omitted fields retain
   their stored values.
4. [Public frontend read](../../../frontend/features/platforms/api.ts#L44) uses
   anonymous transport. The [public handler](../../../backend/internal/handlers/platform_handler.go#L80)
   and [SQL lookup](../../../backend/internal/repository/platform_repository.go#L103)
   expose only a public, active profile. The [page](../../../frontend/app/p/%5Bslug%5D/page.tsx#L8)
   distinguishes 404 from service unavailability.

```mermaid
flowchart LR
    Owner[Owner action] --> Action[Next.js server action]
    Action --> API[Go authenticated platform update]
    API --> DB[(platforms.is_public)]
    Visitor[Public profile request] --> Lookup[Go public lookup]
    Lookup --> DB
```

## If you change this

- **Hits:** settings actions, partial-update decoding, active-owner enforcement,
  public projection, missing/unavailable UI states and visibility tests.
- **Does not hit:** making a platform public does not publish a video, create a
  membership tier or change refresh-token rotation.

## Surfaces

| Surface | Role |
| --- | --- |
| Owner settings | Writes visibility through the authenticated API |
| Go / PostgreSQL | Enforces owner/status and public-read predicates |
| Anonymous public page | Reads the minimal public profile |

## See

- Objects: [platform](../objects/creator-platform.md), [auth](../objects/authentication.md), [transport](../objects/backend-connection.md).
- Source: [visibility actions](../../../frontend/features/platforms/actions.ts#L40).
- Checks: [API visibility](../../../backend/internal/handlers/platform_integration_test.go#L33),
  [cross-origin visibility update](../../../backend/internal/handlers/csrf_integration_test.go#L57),
  [inactive-platform guard](../../../backend/internal/handlers/platform_integration_test.go#L200),
  [browser launch/hide](../../../frontend/tests/platforms/platforms.spec.ts#L14),
  [no mutation replay](../../../frontend/tests/platforms/platforms.spec.ts#L124), [test commands](../../../TESTING.md).
