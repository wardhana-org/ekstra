---
type: object
title: Backend connection
description: Server-side Next.js requests and the browser API proxy boundary to Go.
cluster: core
universe: live
status: verified
verified_on: 2026-12-31
verified_commit: 5fd60a384719bc57f96d9fa5157c85f1f951ca66
entity: frontend/lib/backend.ts
sources: ["frontend/lib/backend.ts","frontend/features/auth/api.ts","frontend/features/platforms/api.ts","frontend/next.config.ts","docker/nginx/local.conf","backend/cmd/api/main.go","backend/internal/middleware/csrf.go","backend/internal/diagnostics/request.go","backend/internal/diagnostics/errors.go","backend/internal/middleware/diagnostics.go","backend/internal/handlers/response.go","backend/internal/handlers/diagnostics_integration_test.go","backend/internal/middleware/diagnostics_test.go","backend/internal/diagnostics/errors_test.go","backend/internal/handlers/json_request.go","backend/internal/handlers/json_request_test.go","backend/internal/handlers/json_request_integration_test.go"]
---

# Backend connection

`requestBackend` is the shared server-side transport to Go; Nginx/Next.js API
rewrites are the separate browser-facing proxy path.

## Why this shape

Claims were rechecked on 2026-12-31 against the draft-management source commit
recorded above.

Feature code shares cookie forwarding, no-store requests, timeouts and transport
error handling. Go routes have no `/api` prefix; public proxy URLs do. Mixing
these two address spaces breaks requests.

## Shape

- Draft actions support DELETE, numeric/null JSON fields and a dedicated `Idempotency-Key`
  option in the existing server-only transport. Cookies remain restricted to
  the existing auth names; callers cannot supply arbitrary credential headers.
  See [draft creation/retry](../processes/manage-video-drafts.md).

- [requestBackend](../../../frontend/lib/backend.ts#L11) uses `BACKEND_API_URL`,
  forwards only the auth cookies and user-agent for authenticated requests,
  disables caching/redirect following and returns `null` for transport failures.
- [Auth adapter](../../../frontend/features/auth/api.ts#L9) selects `/auth/*`
  and request methods; [platform adapter](../../../frontend/features/platforms/api.ts#L44)
  opts out of cookie forwarding for anonymous public-profile reads.
- [Nginx](../../../docker/nginx/local.conf#L9) strips `/api/` when proxying to Go.
  Both proxy locations preserve the public host and port, replace forwarded
  host, and pass browser source headers through.
  [Next.js rewrites](../../../frontend/next.config.ts#L6) cover `/api/*` when
  Next.js is accessed directly. [Go wiring](../../../backend/cmd/api/main.go#L72)
  owns the actual route registration.
- [Go's request-source check](../../../backend/internal/middleware/csrf.go#L10)
  runs before route handlers. It returns `403` on cross-origin mutations the
  library detects using `Sec-Fetch-Site` or the `Origin` fallback. The modern
  browser policy accepts requests missing both headers, as with Next.js server
  calls. Both proxies need to preserve the browser signals for this check.
  The Origin fallback compares the authority against the request Host. Through
  the Next.js rewrite, that Host can be the upstream address, so modern browser
  requests rely on `Sec-Fetch-Site` there.
- [Request middleware](../../../backend/internal/middleware/diagnostics.go#L13)
  assigns a fresh backend request ID and returns `X-Request-ID` before CSRF and
  handlers run. JSON completion records contain route templates, status and
  duration; unexpected errors add safe operation/error attributes. The
  [panic recovery](../../../backend/internal/middleware/diagnostics.go#L26)
  disables Gin's request dumps. Logs exclude headers, cookies, query strings,
  bodies and arbitrary error/panic messages. IDs are not propagated through
  Next.js Server Actions to browser-visible responses.
- [JSON body routes](../../../backend/internal/handlers/json_request.go#L19)
  share a 64 KiB single-object decoder that rejects unknown fields and trailing
  data while preserving endpoint binding validation. CSRF protection and
  protected-route authentication retain their earlier middleware positions.

## Connected to

- **owns:** request transport options and backend address selection.
- **owned-by:** feature-specific auth/platform adapters and actions.
- **joins:** [authentication](authentication.md) and [creator platforms](creator-platform.md).
- **looks-like-but-is-not:** authentication policy or a client-side query cache.

## If you change this

- **Hits:** base URL, cookies, timeout or response behavior affect auth and platform
  callers. Prefix changes affect both proxies and Go route wiring. Keep `null`
  transport errors separate from HTTP 401/404 in callers.
- **Hits:** browser request-source changes affect both API proxy paths and
  mutations in auth and creator settings. Check ordinary Server Actions too.
- **Does not hit:** a proxy destination change does not itself change platform
  visibility SQL or token/session lifetime rules.

## Surfaces

| Surface | Role |
| --- | --- |
| Next.js server modules | Call the shared transport |
| Browser via Nginx / Next.js rewrite | Reach `/api/*` routes |
| Go API | Receives prefix-free routes |

## See

- Source: [requestBackend](../../../frontend/lib/backend.ts#L11).
- Checks: [browser service-failure coverage](../../../frontend/tests/auth/auth.spec.ts#L121),
  [request diagnostics and recovery](../../../backend/internal/middleware/diagnostics_test.go#L38),
  [database-failure correlation](../../../backend/internal/handlers/diagnostics_integration_test.go#L55),
  [platform outage coverage](../../../frontend/tests/platforms/platforms.spec.ts#L99),
  [browser request-source coverage](../../../frontend/tests/auth/csrf.spec.ts#L3),
  [test commands](../../../TESTING.md).
