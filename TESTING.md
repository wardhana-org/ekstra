# Authentication and creator platform tests

The permanent suite checks auth at three levels. Unit tests exercise password
hashing, password limits, malformed hashes, and token generation. API integration
tests run the actual handlers, services, repositories, and migrations against
PostgreSQL. Browser tests exercise the production Next.js build against the real
Go API, both with JavaScript enabled and disabled. The same runner includes creator
platform unit, database/API, and browser tests.

## Run the complete suite

Install Node.js 24+, Go matching `backend/go.mod` or newer, and Docker Desktop
(Linux containers). Start Docker, then install the frontend dependencies and a
test browser once:

```powershell
cd frontend
npm ci
npx playwright install chromium
cd ..
node scripts/test-auth.mjs
```

On Linux, use `npx playwright install --with-deps chromium` to install browser OS
dependencies too. An installed Microsoft Edge can be used on Windows instead of
downloading Chromium:

```powershell
$env:AUTH_TEST_BROWSER_CHANNEL = 'msedge'
node scripts/test-auth.mjs
```

The runner creates a uniquely named PostgreSQL container, with its data in
temporary memory storage and its port bound to loopback. It uses separate databases
for integration-test administration and browser tests. The shared integration
utility creates a separate `ekstra_auth_test_fixture_*` database for each fixture,
applies all checked-in migrations, then closes its connections and drops that
database in test cleanup. Database-level isolation keeps migration catalog checks
independent even when different test packages run concurrently.

`TEST_DATABASE_URL` must identify an administration database whose name starts
with `ekstra_auth_test_`. Its role needs `CREATEDB` and permission to remove its
own test databases; the runner's disposable PostgreSQL instance provides these.
Explicit integration runs fail if configuration is missing instead of silently
skipping tests. A failed test runs the same cleanup as a passing test.

The runner lints and builds the frontend, runs Go tests and `go vet`, and checks
the local Nginx configuration in a disposable container. Nginx uses echo
upstreams to verify the public host and port, forwarded host, source headers,
and API prefix handling. The runner starts temporary API, proxy, and standalone
Next.js processes on available loopback ports for the browser suite.
It does not connect to the development database or reuse existing app servers.
It stops its processes and removes its containers and temporary files after
success, failure, or Ctrl+C. A forcibly terminated runner may require removing the
`ekstra-auth-test-<uuid>` container manually. Docker's downloaded image cache remains.
Do not run the suite alongside a development process that shares `frontend/.next`.

Go's race detector runs on Linux, including CI. Windows runs the same behavioral
tests without `-race`, avoiding a dependency on a separate C compiler toolchain.

## What is covered

| Layer | Behaviors |
|---|---|
| Auth units | Independent password salts, correct/wrong passwords, byte and Unicode boundaries, malformed or excessive Argon2 parameters, rehash detection, token format and known SHA-256 digest, fixed-time refresh-grace boundaries and replacement states, invalid usernames rejected before repository access |
| HTTP diagnostics units | Generated request IDs, correlation and safe completion fields, expected versus unexpected failures, wrapped error classification, panic recovery before/after response writing, broken connections, and exclusion of request secrets and error/panic text |
| JSON decoding units | Supported media types, exactly one object, unknown fields, type and binding validation, JSON whitespace, exact 64 KiB boundary, unknown Content-Length, and unreadable bodies |
| API and PostgreSQL | Registration validation and duplicates, atomic registration rollback and retry, concurrent registration conflicts, generic login failures, hashed secret storage, safe public responses, independent sessions, token type confusion, expiry and revocation, concurrent refresh, refresh reuse and security events, absolute lifetime, logout replay rejection, refresh transaction rollback, cookie attributes, generic database failures |
| Browser | Homepage/navigation, account protection, registration and confirmation errors, duplicate email/username, login failures and success, session persistence, logout and revoked-token replay, renewal, safe return URLs, invalid refresh, conflict recovery, service failure and retry, separation between browser sessions |
| Browser request protection | Cross-origin mutation rejection before cookie or database changes, independent JSON media-type checks, direct Go and Next.js rewrite coverage, and working same-origin and server-to-server requests |
| Creator platform units | Name length and Unicode boundaries, lowercase slug normalization and URL-safe syntax, description normalization |
| Creator platform API/PostgreSQL | Private creation defaults, strict JSON and body limits, owner isolation, active-account checks, immutable fields, partial edits, immediate visibility changes, minimal public responses, concurrent ownership/slug conflicts, inactive platforms, generic database failures |
| Creator platform browser | Private creation, saved-details editing, launch/hide, escaped profile text, fixed slug, duplicate slug feedback, login/registration return paths, creator session renewal, outage retry, and no automatic mutation replay |

Handler tests use a neutral API fixture and explicit route wiring. Ownership
constraint and migration rollback tests live alongside migrations and use the
database utility directly, without starting an auth or HTTP fixture. Focused
service tests verify repository-error translation and workflow decisions; API regressions preserve
omitted/null/empty PATCH semantics and the existing response fields.

Service workflow tests use private consumer-owned repository interfaces and
handwritten callback substitutes. An unconfigured method call fails the test;
substitutes supply outcomes without simulating SQL or transactions. These tests
run with `go test ./...` without database configuration or Docker. Auth tests use
a fixed per-instance clock and real password/token helpers, checking early exits,
wrapped-error translation, persistence failures, normalized inputs, metadata,
raw-token/hash correspondence, and repository-returned expiration caps. Platform
tests cover ownership checks, creation conflicts, normalized inputs, partial-update
field presence, and read/update errors. Existing PostgreSQL tests remain responsible
for constraints, atomicity, locking and concurrency; workflow substitutes do not
establish those guarantees.

Registration regressions install test-only failure triggers in each fixture's
isolated database. Failures at password-provider, session, access-token and
refresh-token insertion must leave no account or session records and issue no
cookies. Removing the trigger must allow the exact same credentials to register
and authenticate. Concurrent email/username conflicts must leave one complete
account, provider, session and token pair.

Username regressions accept 32 Unicode code points and reject 33, including
supplementary characters, and preserve the original 101-character rejection case.
API tests verify trimming before counting, no cookies or registration records on
rejection, complete accounts and `/auth/me` access at the boundary, and continued
login/session access for existing longer usernames. Browser tests check the same
32/33 boundary with JavaScript enabled and disabled. The form displays the limit;
the frontend action and Go service enforce it without counting UTF-16 units as
characters. Generated browser usernames stay short enough for prefixed variants.

Request diagnostics use a separate JSON log buffer per API fixture, without
changing global loggers. Database-failure regressions verify one ERROR record
and one correlated INFO completion for auth handlers, protected-route middleware,
and platform handlers. Registration failure triggers also verify diagnostic
context. Tests retain generic error bodies and cookie preservation, while
readiness, validation and conflict responses only receive completion records.

Login and registration strict-JSON regressions reject unknown fields, trailing
data, invalid payloads, unsupported content types and bodies over 64 KiB without
creating or revoking records or issuing cookies. Valid requests exactly at the
limit still authenticate. Rejections retain request IDs and INFO completion
records without ERROR diagnostics or leaked credentials. Login test payloads
contain only email and password; a username is explicitly tested as unsupported.
Platform regressions retain strict decoding and omitted/null/empty PATCH behavior.

Browser flows use the real backend. A test-only proxy can return HTTP 503 for a
specific test's token to exercise server-side failure handling without stopping
the shared API or interfering with other tests. That proxy lives under
`frontend/tests/support` and is started only by the test runner.
It can also reject one token's platform mutation with HTTP 401 to verify that
session recovery never automatically replays an edit.

Tests use fresh browser contexts and unique users. Assertions wait for visible
outcomes; they do not use arbitrary sleeps. The reuse test changes the persisted
grace deadline to exercise expiry without waiting five seconds. Failures are not
automatically retried or treated as passes.

Refresh-grace regressions rotate through multiple generations and retry ancestor
tokens within their original windows. They verify `409` without new tokens,
cookie changes, deadline extensions or session revocation, including a retry
concurrent with its successor's rotation. Expiring only an ancestor's deadline
must still trigger reuse detection even when a newer deadline is in the future.
Logout, session expiry, non-rotation revocations and invalid replacement links
remain rejected. The browser conflict test rotates twice in a separate client
before recovering the original browser with the latest credentials.

Invalid-refresh policy unit tests use explicit timestamps to verify race/reuse
classification and rejection precedence for unrevoked tokens, revoked sessions,
and exact/past idle or absolute expiration. Each rejection guard is tested against
otherwise-valid grace and otherwise-reuse states. The original grace-predicate
cases remain covered. PostgreSQL session-rejection cases compare complete session,
token and security-event snapshots to verify that rejection performs no writes.

## Video draft coverage (no object storage)

Draft-limit regressions configure the production default of 20, race two requests
for slot 20, verify replay/editing at capacity, count other content kinds and
verify discard frees exactly one slot. A pagination-only fixture overrides its
limit to exercise more than one page. Config units reject zero/invalid limits.
Discard tests cover owner/inactive/version guards, rollback, exact-version
retries, retained creation identity and retained media. Browser coverage includes
cap display and explicit discard/keep confirmation with JavaScript on and off.

The same isolated runner discovers content service tests, PostgreSQL/API tests,
platform-status/ledger migration tests and `frontend/tests/content/drafts.spec.ts`.
Draft acceptance requires PostgreSQL, the API, frontend and browser only; it does
not need IDCloudHost, storage credentials, RabbitMQ or FFmpeg. It does not qualify
the storage service or establish upload/processing acceptance.

Coverage includes atomic creation failure/retry, concurrent idempotency, retained
deleted identities, slug collisions, Unicode title bounds, metadata no-ops and
clearing, optimistic edit conflicts, owner isolation, actual inactive-platform
database guards, pagination, malformed/oversized/cross-origin requests and safe
diagnostics. Migration tests check both status values, unsupported existing
values and down/up round trips. Unit substitutes cover dependency failures and
unconfirmed-write error translation without simulating SQL.

Browser tests run with JavaScript enabled and disabled. The test-only proxy can
consume a committed draft creation response and replace it with 503, proving that
the preserved compose key reopens one draft. It can also override one token's
platform response to exercise read-only UI; real database tests separately prove
inactive-platform authorization. These controls exist only in the test proxy.

## Faster checks and reports

The unit tests need neither Docker nor a running application:

```powershell
cd backend
go test ./...
```

This command does **not** run the PostgreSQL tests: those have the `integration`
build tag. Use the full runner for authentication acceptance checks.

Playwright keeps an HTML report under `frontend/playwright-report` and failure
screenshots/traces under `frontend/test-results`; both are ignored by Git.

```powershell
cd frontend
npm run test:auth:report
```

Reports can contain test passwords and session cookies. Use only disposable test
accounts. GitHub Actions runs the suite on pushes and pull requests and retains
browser artifacts for seven days; repository access controls apply to those files.

When changing auth behavior, add a regression case at the lowest useful layer and
add a browser case when the user's visible flow changes. These tests cover the
implemented auth behavior; they are not a penetration test or a substitute for
rate limiting, account-status enforcement, email verification, or password reset.
