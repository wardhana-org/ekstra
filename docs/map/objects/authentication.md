---
type: object
title: Authentication
description: Database-backed users, sessions and opaque tokens with browser cookie handling.
cluster: core
universe: live
status: verified
verified_on: 2026-12-31
verified_commit: 5fd60a384719bc57f96d9fa5157c85f1f951ca66
entity: backend/internal/services/auth_service.go
sources: ["backend/internal/services/auth_service.go","backend/internal/services/auth_login_service.go","backend/internal/services/auth_register_service.go","backend/internal/services/auth_register_service_test.go","backend/internal/services/errors.go","backend/internal/services/auth_session_service.go","backend/internal/services/auth_token_service.go","backend/internal/services/auth_constants.go","backend/internal/handlers/web_auth_handler.go","backend/internal/handlers/json_request.go","backend/internal/handlers/auth_registration_integration_test.go","backend/internal/handlers/auth_username_integration_test.go","backend/internal/handlers/auth_refresh_grace_integration_test.go","backend/internal/models/auth_token_model.go","backend/internal/repository/user_repository.go","backend/internal/repository/auth_session_repository.go","backend/internal/repository/auth_token_lifecycle_repository.go","backend/internal/repository/auth_refresh_policy_test.go","backend/internal/middleware/auth.go","frontend/features/auth/session.ts","frontend/features/auth/api.ts","frontend/features/auth/actions.ts","frontend/features/auth/constants.ts","frontend/features/auth/components/auth-form.tsx","frontend/features/auth/return-path.ts","frontend/features/auth/types.ts","frontend/tests/auth/auth.spec.ts","frontend/tests/auth/fixtures.ts","frontend/tests/auth/username.spec.ts","backend/internal/diagnostics/request.go","backend/internal/diagnostics/errors.go","backend/internal/middleware/diagnostics.go","backend/internal/handlers/response.go","backend/internal/handlers/diagnostics_integration_test.go","backend/internal/handlers/json_request_test.go","backend/internal/handlers/json_request_integration_test.go","backend/internal/handlers/auth_integration_test.go","backend/internal/handlers/csrf_integration_test.go","backend/internal/repository/auth_refresh_policy.go","backend/internal/services/workflow_dependencies_test.go","backend/internal/services/auth_workflow_test.go","backend/internal/services/auth_token_workflow_test.go"]
---

# Authentication

`AuthService` manages database-backed authentication; the frontend `Session`
union represents the browser's interpreted state, not a database session row.

Claims were rechecked on 2026-12-31 against the draft-management source commit
recorded above.

## Why this shape

The [return-path policy](../../../frontend/features/auth/return-path.ts#L1)
also accepts fixed content routes, safe positive numeric editor IDs with optional
`/discard`, and only a validated compose UUID query on the new-draft route. External/encoded arbitrary
destinations are not accepted. [Draft management](../processes/manage-video-drafts.md)
uses the existing session workflow and never automatically replays a mutation.

Token validity depends on persisted session state, enabling revocation and refresh
reuse detection. A backend outage must remain distinguishable from an invalid
session so the browser does not discard credentials on a transient error.

## Shape

- [Service dependencies](../../../backend/internal/services/auth_service.go#L11)
  are private consumer-owned `userRepository` and `sessionRepository` interfaces,
  each exposing the four operations AuthService uses. Existing constructors receive
  the same concrete PostgreSQL repositories; compile-time assertions check them.
  A private per-service time function defaults to `time.Now` and supplies UTC
  timestamps for preparation, access authentication, refresh and logout. Test
  substitutes exercise workflows without moving SQL or transaction ownership.

- [Registration](../../../backend/internal/services/auth_register_service.go#L13)
  prepares the password hash and session before calling the
  [atomic account-and-session operation](../../../backend/internal/repository/user_repository.go#L117).
  Its one transaction inserts the user, password provider, session and both
  tokens; an insert failure rolls them all back, allowing identical credentials
  to be retried.
- New registrations trim usernames and reject more than 32 Unicode code points
  before repository access, password hashing or session preparation. The
  [handler](../../../backend/internal/handlers/web_auth_handler.go#L293) returns
  `400` with `username must be 32 characters or fewer`. Existing longer usernames
  retain login and session access; PostgreSQL's 100-character column is unchanged.
  The [frontend action](../../../frontend/features/auth/actions.ts#L27) uses the
  same code-point limit, while the [form](../../../frontend/features/auth/components/auth-form.tsx#L14)
  displays it without a native UTF-16 `maxLength` restriction.
- [Login](../../../backend/internal/services/auth_login_service.go#L12) continues
  through [session creation](../../../backend/internal/services/auth_session_service.go#L13).
  Both workflows share [session preparation](../../../backend/internal/services/auth_session_service.go#L31)
  and the [transaction-scoped insert helper](../../../backend/internal/repository/auth_session_repository.go#L52).
  Login's [repository wrapper](../../../backend/internal/repository/auth_session_repository.go#L34)
  owns a transaction for an existing user's session. Raw tokens reach the cookie
  handler only after commit; persistence receives token hashes.
- [Access authentication](../../../backend/internal/services/auth_token_service.go#L13)
  uses [database token/session checks](../../../backend/internal/repository/auth_session_repository.go#L151).
  [Refresh rotation](../../../backend/internal/repository/auth_token_lifecycle_repository.go#L28)
  owns transactional replacement and concurrent/reused-token handling.
- Each rotated refresh token retains its original five-second retry deadline.
  The [grace predicate](../../../backend/internal/repository/auth_refresh_policy.go#L46)
  permits an unexpired replacement that is active or normally rotated with a
  successor link. Replacement records must be refresh tokens in the same session.
  Later rotations never extend ancestor deadlines. A qualifying retry records a
  race and returns `409` without tokens, cookies, or session-lifetime changes.
  Session revocation and expiration take precedence; reuse outside the original
  deadline retains the existing session-revocation behavior.
- The private [invalid-refresh classifier](../../../backend/internal/repository/auth_refresh_policy.go#L23)
  receives loaded state and an explicit time. Unrevoked tokens and revoked/expired
  sessions reject before grace or reuse classification. The repository loads this
  state under its existing locks, then applies the decision in the same transaction:
  rejection writes nothing, grace records a race, and reuse revokes and records
  its event. Normal rotation, SQL constraints and transaction boundaries are unchanged.
- [Lifetime constants](../../../backend/internal/services/auth_constants.go#L5)
  define token/session durations. [Cookie handling](../../../backend/internal/handlers/web_auth_handler.go#L119)
  owns HTTP-only browser cookies; frontend [cookie forwarding](../../../frontend/features/auth/api.ts#L15)
  runs in Server Actions.
- Login and registration use the [shared strict JSON decoder](../../../backend/internal/handlers/json_request.go#L19):
  at most 64 KiB, exactly one object, no unknown fields, and preserved required-field
  and email validation. Unsupported content types return `415`, oversized bodies
  `413`, and invalid JSON/fields `400`, using generic error messages. Valid JSON
  whitespace is allowed; charset parameters remain supported. Refresh and logout use only cookies.
  All four go through the [shared request-source policy](backend-connection.md).
- [Frontend session reading](../../../frontend/features/auth/session.ts#L18)
  distinguishes authenticated, anonymous, refresh-needed and unavailable.
  [Creator middleware](../../../backend/internal/middleware/auth.go#L21)
  additionally requires an active user.
- Unexpected auth handler and creator-authentication failures emit one ERROR
  through [shared diagnostics](../../../backend/internal/handlers/response.go#L18),
  correlated with the response's backend request ID and completion log.
  [Expected auth errors](../../../backend/internal/handlers/diagnostics_integration_test.go#L119)
  only log completion; generic error responses and cookie behavior are preserved.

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

- Source: [AuthService](../../../backend/internal/services/auth_service.go#L28).
- Checks: [API integration tests](../../../backend/internal/handlers/auth_integration_test.go#L38),
  [registration workflow failures](../../../backend/internal/services/auth_workflow_test.go#L21),
  [login workflows](../../../backend/internal/services/auth_workflow_test.go#L144),
  [refresh workflows](../../../backend/internal/services/auth_token_workflow_test.go#L76),
  [successive-rotation grace](../../../backend/internal/handlers/auth_refresh_grace_integration_test.go#L14),
  [original-deadline reuse](../../../backend/internal/handlers/auth_refresh_grace_integration_test.go#L57),
  [grace boundary units](../../../backend/internal/repository/auth_refresh_policy_test.go#L8),
  [classification and guard precedence](../../../backend/internal/repository/auth_refresh_policy_test.go#L76),
  [registration rollback and retry](../../../backend/internal/handlers/auth_registration_integration_test.go#L14),
  [concurrent registration conflicts](../../../backend/internal/handlers/auth_registration_integration_test.go#L66),
  [early username rejection](../../../backend/internal/services/auth_register_service_test.go#L9),
  [username boundaries and trimming](../../../backend/internal/handlers/auth_username_integration_test.go#L12),
  [existing long-username access](../../../backend/internal/handlers/auth_username_integration_test.go#L60),
  [browser username boundaries](../../../frontend/tests/auth/username.spec.ts#L3),
  [auth media-type coverage](../../../backend/internal/handlers/csrf_integration_test.go#L65),
  [decoder boundaries and validation](../../../backend/internal/handlers/json_request_test.go#L14),
  [strict auth JSON and preserved state](../../../backend/internal/handlers/json_request_integration_test.go#L13),
  [browser auth tests](../../../frontend/tests/auth/auth.spec.ts#L14),
  [test commands](../../../TESTING.md).
