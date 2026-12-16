---
type: object
title: Authentication
description: Database-backed users, sessions and opaque tokens with browser cookie handling.
cluster: core
universe: live
status: verified
verified_on: 2026-12-16
verified_commit: e78fba10d4cbcdc40dd8305661e2201b04b1eaa8
entity: backend/internal/services/auth_service.go
sources: ["backend/internal/services/auth_service.go", "backend/internal/services/auth_login_service.go", "backend/internal/services/auth_register_service.go", "backend/internal/services/auth_session_service.go", "backend/internal/services/auth_token_service.go", "backend/internal/services/auth_constants.go", "backend/internal/handlers/web_auth_handler.go", "backend/internal/handlers/json_request.go", "backend/internal/repository/auth_session_repository.go", "backend/internal/repository/auth_token_lifecycle_repository.go", "backend/internal/middleware/auth.go", "frontend/features/auth/session.ts", "frontend/features/auth/api.ts", "frontend/features/auth/actions.ts", "frontend/features/auth/return-path.ts", "frontend/features/auth/types.ts"]
---

# Authentication

`AuthService` manages database-backed authentication; the frontend `Session`
union represents the browser's interpreted state, not a database session row.

## Why this shape

Token validity depends on persisted session state, enabling revocation and refresh
reuse detection. A backend outage must remain distinguishable from an invalid
session so the browser does not discard credentials on a transient error.

## Shape

- [Login](../../../backend/internal/services/auth_login_service.go#L12) and
  [registration](../../../backend/internal/services/auth_register_service.go#L12)
  create sessions through [session creation](../../../backend/internal/services/auth_session_service.go#L12).
  Raw tokens are returned to the cookie handler; token hashes are persisted.
- [Access authentication](../../../backend/internal/services/auth_token_service.go#L14)
  uses [database token/session checks](../../../backend/internal/repository/auth_session_repository.go#L143).
  [Refresh rotation](../../../backend/internal/repository/auth_token_lifecycle_repository.go#L28)
  owns transactional replacement and concurrent/reused-token handling.
- [Lifetime constants](../../../backend/internal/services/auth_constants.go#L5)
  define token/session durations. [Cookie handling](../../../backend/internal/handlers/web_auth_handler.go#L123)
  owns HTTP-only browser cookies; frontend [cookie forwarding](../../../frontend/features/auth/api.ts#L15)
  runs in Server Actions.
- Login and registration require [JSON Content-Type](../../../backend/internal/handlers/json_request.go#L10)
  and return `415` for unsupported values. Refresh and logout use only cookies.
  All four go through the [shared request-source policy](backend-connection.md).
- [Frontend session reading](../../../frontend/features/auth/session.ts#L18)
  distinguishes authenticated, anonymous, refresh-needed and unavailable.
  [Creator middleware](../../../backend/internal/middleware/auth.go#L20)
  additionally requires an active user.

## Connected to

- **owns:** credential/session orchestration and frontend session interpretation.
- **owned-by:** Go auth routes and Next.js auth actions.
- **joins:** [backend connection](backend-connection.md) and [creator platform](creator-platform.md).
- **looks-like-but-is-not:** a platform ownership record or implemented password-reset service.
- **process:** [login and renewal](../processes/login-and-session-renewal.md).

## If you change this

- **Hits:** cookie names/attributes affect frontend forwarding and Go middleware;
  refresh errors affect session recovery; token rules affect persistence and tests.
  Recheck creator access when changing active-account/session behavior.
- **Does not hit:** a session lifetime change does not itself change platform
  ownership cardinality or implement memberships/payments.

## Surfaces

| Surface | Role |
| --- | --- |
| Browser / Next.js auth actions | Send credentials, apply cookies, route recovery |
| Go auth handlers/services/repositories | Validate, create, rotate and revoke |
| Creator middleware | Reads access-session/user state |

## See

- Source: [AuthService](../../../backend/internal/services/auth_service.go#L5).
- Checks: [API integration tests](../../../backend/internal/handlers/auth_integration_test.go#L33),
  [auth media-type coverage](../../../backend/internal/handlers/csrf_integration_test.go#L65),
  [browser auth tests](../../../frontend/tests/auth/auth.spec.ts#L14),
  [test commands](../../../TESTING.md).
