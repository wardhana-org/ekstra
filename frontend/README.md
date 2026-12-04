# Ekstra frontend

The frontend uses Next.js App Router, React, and TypeScript. It provides a plain
HTML-first homepage, functional authentication views, and creator platform pages
backed by the Go API.

## Routes

| Route | Purpose |
|---|---|
| `/` | Public homepage and authentication links |
| `/register` | Email, username, password, and password confirmation |
| `/login` | Password login |
| `/account` | Protected account details and logout |
| `/session` | Restore an expired access session using the refresh cookie |
| `/forgot-password` | Explain that password reset is not available yet |
| `/creator` | Protected dashboard for the user's single owned platform |
| `/creator/new` | Create a private platform with a fixed slug |
| `/creator/settings` | Edit saved text details and change public visibility |
| `/p/[slug]` | Anonymous profile of a public, active platform |

Registration and login create a session and redirect to `/account`. Authenticated
visitors to login or registration are redirected to their account. Logout revokes
the backend session and clears the authentication cookies.

Creator routes preserve an allowlisted return destination through login,
registration, and session renewal. They require an active user account. If a
mutation loses authentication, it returns to a safe GET after authentication;
the form is not replayed automatically and unsaved values must be entered again.

Each user owns at most one platform. It starts private; visibility is changed
explicitly in settings, independently of the details form. The slug is permanent.
Descriptions are escaped plain text. Owners preview private profiles in the
dashboard; the public URL returns 404 until the platform is public and active.
Non-active platforms have read-only settings. Image uploads and team management
are future features.

## Minimal styling and JavaScript

Pages use semantic HTML, native links, native form controls, and a small global
stylesheet for readable width, spacing, and form sizing. There are no component
styles, custom fonts, animation libraries, or client-side auth stores.

Forms use Server Actions and work with JavaScript disabled. The only custom client
component automatically submits the session-renewal form once. Without JavaScript,
the same page offers a **Continue session** button. Next.js still ships its own
framework JavaScript when JavaScript is enabled.

## Backend connection and sessions

Server-only modules under `features/auth` and `features/platforms` call the Go API
through the shared helper in `lib/backend.ts`.
`BACKEND_API_URL` must point to the backend origin, without an `/api` suffix. It is
used at runtime for these requests and at build time for the optional `/api/*`
rewrite. Copy `.env.example` to `.env.local` for local development.

Only the access and refresh cookies are forwarded to the backend. Cookie updates
from authentication actions retain the backend's expiry, domain, Secure, and
SameSite settings and are HTTP-only. Tokens are never put in browser storage or
rendered as page data. Use HTTPS and secure backend cookie settings in production.

Session checks are uncached between requests. Refresh conflicts show a retry
message without deleting cookies; upstream failures also preserve the session.
Return destinations for session renewal are restricted to local supported routes.

Server Action requests originate from the Next.js server, so backend IP metadata
currently identifies that server. A trusted forwarding setup is needed before
using client IPs for backend authentication controls.

Password reset and email verification need backend workflows before functional
views can be added. Creator endpoints enforce active-account status; extending
status enforcement across the existing authentication lifecycle and adding rate
limiting remain separate work.

## Running and checking

With a migrated PostgreSQL database and the Go API running:

```powershell
npm ci
Copy-Item .env.example .env.local
npm run dev
```

Open <http://localhost:3000>. The root README documents running the complete stack
through Docker, including the backend connection used inside containers.

```powershell
npm run lint
npm run build
npm start
```

For a manual smoke check, register a user, log out, log in, and visit `/account`.
Repeat with JavaScript disabled. Delete only the browser's `access_token` cookie
to exercise session renewal while retaining `refresh_token`. Check invalid
credentials, duplicate registration, password confirmation, and service failures.

For creator management, create a platform from `/creator`, edit its details, make
it public, and open `/p/your-slug` in a separate browser. Make it private and verify
that URL returns 404. Visibility uses saved details; validation failures return a
clear error and reset creation fields or reload the previously saved settings.

Permanent Playwright tests cover these flows with JavaScript enabled and disabled.
Run the isolated full suite from the repository root with
`node scripts/test-auth.mjs`; see [TESTING.md](../TESTING.md) for setup and reports.
