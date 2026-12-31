---
type: process
title: Login and session renewal
description: Credential login, cookie application, expired-session recovery and conflict handling.
universe: live
status: verified
verified_on: 2026-12-31
verified_commit: 5fd60a384719bc57f96d9fa5157c85f1f951ca66
sources: ["frontend/features/auth/actions.ts","frontend/features/auth/api.ts","frontend/features/auth/session.ts","frontend/features/auth/return-path.ts","frontend/app/session/page.tsx","frontend/tests/auth/auth.spec.ts","backend/internal/handlers/web_auth_handler.go","backend/internal/handlers/auth_refresh_grace_integration_test.go","backend/internal/handlers/auth_username_integration_test.go","backend/internal/services/auth_login_service.go","backend/internal/services/auth_session_service.go","backend/internal/services/auth_token_service.go","backend/internal/repository/auth_session_repository.go","backend/internal/repository/auth_token_lifecycle_repository.go","backend/internal/diagnostics/request.go","backend/internal/diagnostics/errors.go","backend/internal/middleware/diagnostics.go","backend/internal/handlers/response.go","backend/internal/handlers/diagnostics_integration_test.go","backend/internal/handlers/json_request.go","backend/internal/handlers/json_request_test.go","backend/internal/handlers/json_request_integration_test.go","backend/internal/repository/auth_refresh_policy.go","backend/internal/repository/auth_refresh_policy_test.go","backend/internal/services/workflow_dependencies_test.go","backend/internal/services/auth_service.go","backend/internal/services/auth_workflow_test.go","backend/internal/services/auth_token_workflow_test.go"]
consumes: ["../objects/authentication.md", "../objects/backend-connection.md"]
produces: ["../objects/authentication.md"]
---

# Login and session renewal

The browser obtains a database-backed session and recovers expired access through
a separate refresh action.

Claims were rechecked on 2026-12-31 against the draft-management source commit
recorded above.

## Input → Movement → Output

Input is credentials or an existing refresh cookie. Next.js calls the Go auth
workflow, applies response cookies and routes to an allowed destination. Output
is an authenticated page, a safe retry/recovery page, or a login prompt.

## Why this shape

[Draft management](manage-video-drafts.md) adds editor, discard-confirmation and
validated compose destinations to the same return-path policy. Renewal returns to a safe GET,
preserving valid compose identity without replaying creation or metadata writes.

Server Components read auth state; Server Actions write cookies. Concurrent
rotation and service failures need distinct handling to preserve valid cookies.

## Steps

1. [Login action](../../../frontend/features/auth/actions.ts#L14) validates basic
   input and calls the [auth adapter](../../../frontend/features/auth/api.ts#L9).
2. [Go login handler](../../../backend/internal/handlers/web_auth_handler.go#L77)
   runs after the [shared request-source check](../objects/backend-connection.md).
   It checks the [JSON contract](../objects/authentication.md), calls
   [password login](../../../backend/internal/services/auth_login_service.go#L12),
   and returns auth cookies. Login [prepares its session](../../../backend/internal/services/auth_session_service.go#L13)
   and calls the [existing-user transaction wrapper](../../../backend/internal/repository/auth_session_repository.go#L34).
   It shares session insertion with [atomic registration](../objects/authentication.md)
   while leaving the existing account intact if login's session creation fails.
   Next.js [applies those cookies](../../../frontend/features/auth/api.ts#L15).
   [Service workflow tests](../../../backend/internal/services/auth_workflow_test.go#L144)
   substitute repository interfaces to check failures and prevent unwanted session
   creation. Production still uses the concrete repositories and existing transactions.
   Login accepts only email and password in its JSON object; malformed, extra-field
   and oversized requests stop before credential lookup or session creation.
   The new-registration username limit does not restrict login or access for
   existing accounts with longer usernames.
3. [Session reading](../../../frontend/features/auth/session.ts#L18) interprets
   `/auth/me`. A refresh cookie plus missing/invalid access routes through the
   [session page](../../../frontend/app/session/page.tsx#L12).
4. [Refresh action](../../../frontend/features/auth/actions.ts#L54) invokes
   [Go refresh](../../../backend/internal/handlers/web_auth_handler.go#L197).
   After the same request-source check, Go calls the
   [token service](../../../backend/internal/services/auth_token_service.go#L49),
   which runs [transactional rotation](../../../backend/internal/repository/auth_token_lifecycle_repository.go#L28).
   A delayed ancestor-token retry can still receive `409` after its replacement
   rotates normally again, provided the ancestor's original five-second grace
   remains valid. Neither retries nor successor rotations renew that deadline.
   A private [state classifier](../../../backend/internal/repository/auth_refresh_policy.go#L23)
   decides rejection, race or reuse after the invalid-token query. Database reads,
   locks, revocation and security-event writes stay inside the existing transaction.
   Session rejection takes precedence and adds no events or revocation changes.
5. On 409 the action offers recovery without applying replacement/clear cookies;
   on 401 it applies the backend's clearing cookies; on service failure it keeps
   cookies. Success applies new cookies and redirects through the
   [allowed return-path policy](../../../frontend/features/auth/return-path.ts#L1).
   Unexpected Go failures preserve these responses and cookies while recording
   a safe ERROR diagnostic and correlated request completion. Backend request IDs
   are not exposed through the Server Action redirect.

## If you change this

- **Hits:** auth actions, cookie parsing, session-page recovery and browser/API
  tests. Changes to refresh race behavior require both Go and frontend review.
- **Does not hit:** renewal does not replay a rejected creator-platform mutation;
  that action returns to a safe GET as described in [visibility](change-platform-visibility.md).

## Surfaces

| Surface | Role |
| --- | --- |
| Browser / Next.js | Submit, apply cookies, interpret/recover session |
| Go / PostgreSQL | Authenticate and rotate persisted session credentials |

## See

- Objects: [authentication](../objects/authentication.md), [transport](../objects/backend-connection.md).
- Source: [auth actions](../../../frontend/features/auth/actions.ts#L14).
- Checks: [concurrent refresh/reuse](../../../backend/internal/handlers/auth_integration_test.go#L177),
  [retry concurrent with successor rotation](../../../backend/internal/handlers/auth_refresh_grace_integration_test.go#L124),
  [classification and guard precedence](../../../backend/internal/repository/auth_refresh_policy_test.go#L76),
  [invalid-session and replacement states](../../../backend/internal/handlers/auth_refresh_grace_integration_test.go#L83),
  [cross-origin rejection](../../../backend/internal/handlers/csrf_integration_test.go#L12),
  [existing long-username access](../../../backend/internal/handlers/auth_username_integration_test.go#L60),
  [browser renewal](../../../frontend/tests/auth/auth.spec.ts#L74),
  [browser conflict](../../../frontend/tests/auth/auth.spec.ts#L97), [test commands](../../../TESTING.md).
