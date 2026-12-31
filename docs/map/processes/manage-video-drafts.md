---
type: process
title: Manage video drafts
description: A0 creation/reopening and versioned metadata editing with no storage dependency.
universe: live
status: verified
verified_on: 2026-12-31
verified_commit: 5fd60a384719bc57f96d9fa5157c85f1f951ca66
sources: ["backend/cmd/api/main.go","backend/internal/handlers/content_handler.go","backend/internal/services/content_service.go","backend/internal/repository/content_repository.go","backend/internal/handlers/content_integration_test.go","backend/migrations/platform_status_integration_test.go","frontend/app/creator/content/page.tsx","frontend/app/creator/content/new/page.tsx","frontend/app/creator/content/[contentId]/page.tsx","frontend/features/content/api.ts","frontend/features/content/actions.ts","frontend/features/auth/return-path.ts","frontend/lib/backend.ts","frontend/tests/content/drafts.spec.ts","frontend/tests/support/backend-proxy.mjs","frontend/app/creator/content/[contentId]/discard/page.tsx","backend/internal/repository/content_deletion_repository.go","backend/internal/handlers/draft_limit_integration_test.go"]
consumes: ["../objects/authentication.md","../objects/creator-platform.md","../objects/backend-connection.md"]
produces: ["../objects/content-draft.md"]
---

# Manage video drafts

Claims were rechecked on 2026-12-31 against the draft-management source commit
recorded above. This implements the storage-independent A0 prerequisite; video
upload and processing remain planned.

## Input → Movement → Output

An active account opens Content from its owned creator dashboard. Server-rendered
pages and explicit Server Actions call the owner-scoped Go API. PostgreSQL saves
or returns draft metadata and versions, without storage credentials or file bytes.

## Steps

1. [List](../../../frontend/app/creator/content/page.tsx#L1) reads VIDEO/DRAFT rows,
   newest ID first, 20 per page. Each owner sees only their platform's records.
   The backend also supplies the platform count and limit (default 20). Only new
   creation is blocked at capacity; retrying an existing key is not new admission.
2. [New video](../../../frontend/app/creator/content/new/page.tsx#L1) retains a
   compose UUID in its URL/form. GET creates no database records. An explicit
   [creation action](../../../frontend/features/content/actions.ts#L23) sends the
   UUID as Idempotency-Key and preserves it across unconfirmed responses/retries.
3. [Go creation](../../../backend/internal/handlers/content_handler.go#L69)
   uses the [atomic ledger/content operation](../../../backend/internal/repository/content_repository.go#L77).
   Deleted identities remain missing; matching requests reuse current state.
4. The [editor](../../../frontend/app/creator/content/[contentId]/page.tsx#L1)
   reads current metadata. Explicit saves submit expectedContentVersion; the
   [service](../../../backend/internal/services/content_service.go#L84) validates
   fields before guarded SQL. A conflict reloads saved data and requires review;
   no rejected mutation is automatically replayed.
5. Inactive platforms retain owner list/detail reads without creation/save/discard
   controls. Go enforces actual write restrictions. Public/private alone does
   not restrict an active owner's draft work; no draft becomes public here.
6. [Return paths](../../../frontend/features/auth/return-path.ts#L1) accept the
   fixed content routes, safe positive editor IDs with optional `/discard`, and
   only the validated compose query. Login/renewal returns to GET, preserving the compose intent when valid.

## Why this shape

An explicit discard confirmation lets an active platform owner free a slot.
DELETE checks the submitted content version; stale or non-DRAFT deletion is a
conflict. Confirmed retries use retained deletion proof. This removes post data
and associations without touching media, storage or upload/processing state.

This follows the HTML-first creator workflow, including no-JavaScript forms.
Transient errors, empty lists, forbidden/missing records and stale versions are
distinct. The transport forwards only auth cookies and a dedicated idempotency
header; arbitrary headers and raw upstream diagnostics never become form data.

## If you change this

- **Hits:** auth destination validation, Server Action retries, shared transport
  JSON types, platform-status guards and both API/browser coverage.
- **Does not hit:** no A1–A5 reservation, B/C transfer, D/K/L cleanup, processing,
  I polling or J publication is implemented by this prerequisite.

## See

- [A0 contract](../../../video-upload-lifecycle/a-initialize-upload.md#a0-create-or-reuse-a-video-draft).
- [Acceptance tests](../../../frontend/tests/content/drafts.spec.ts#L1) run in both
  browser projects. Lost-response simulation consumes a real committed result;
  inactive UI simulation overrides only the test proxy's platform response.
  [Database tests](../../../backend/internal/handlers/content_integration_test.go#L1)
  establish actual authorization, transactions and concurrency independently.
- [Test commands](../../../TESTING.md#video-draft-coverage-no-object-storage).
