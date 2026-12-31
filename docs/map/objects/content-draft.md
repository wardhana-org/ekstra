---
type: object
title: Content draft
description: Owner-private VIDEO post metadata with retained creation identity and optimistic versions.
cluster: core
universe: live
status: verified
verified_on: 2026-12-31
verified_commit: 5fd60a384719bc57f96d9fa5157c85f1f951ca66
entity: backend/internal/models/content_model.go
sources: ["backend/internal/models/content_model.go","backend/internal/repository/content_repository.go","backend/internal/services/content_service.go","backend/internal/handlers/content_handler.go","backend/migrations/000009_enforce_platform_status.up.sql","backend/migrations/000010_create_draft_creation_requests.up.sql","backend/internal/services/content_service_test.go","backend/internal/handlers/content_integration_test.go","frontend/features/content/types.ts","frontend/features/content/api.ts","frontend/features/content/actions.ts","backend/internal/repository/content_resolution_integration_test.go","backend/internal/handlers/content_handler_test.go","backend/internal/config/config.go","backend/internal/config/draft_limit_test.go","backend/internal/repository/content_deletion_repository.go","backend/internal/handlers/draft_limit_integration_test.go","backend/migrations/000011_create_draft_deletions.up.sql"]
---

# Content draft

Claims were rechecked on 2026-12-31 against the draft-management source commit
recorded above.

`ContentDraft` is a VIDEO post in `contents`, not a file. Creation starts DRAFT
at version 1 with “Untitled video” and a generated slug. The
[model](../../../backend/internal/models/content_model.go#L6) exposes only post
identity, metadata, state/version and timestamps. No media, attachment, quota,
storage or processing record is created by draft operations.

## Why this shape

The [creation ledger](../../../backend/migrations/000010_create_draft_creation_requests.up.sql#L1)
and new content commit together. Its immutable original ID intentionally has no
content foreign key, so deleting a draft cannot erase retry identity. Platform
deletion may remove the entire namespace. The operation is fixed by this table;
the key and canonical request hash detect replays/conflicts without a universal
idempotency framework.

## Shape

- Admission has a configurable platform-wide DRAFT cap, default 20. Creation
  locks the platform before counting all draft kinds in the same transaction.
  Replays bypass the count; rejected requests do not retain a creation key.
  List responses include draftCount/draftLimit for UI display; pagination is
  independent. Existing over-limit data is retained, and editing remains allowed.
- [Discard](../../../backend/internal/repository/content_deletion_repository.go#L1)
  uses content/version/state and platform permission guards. Its
  [deletion tombstone](../../../backend/migrations/000011_create_draft_deletions.up.sql#L1)
  makes an exact-version retry safe while preventing resurrection through the
  creation ledger. Post associations cascade; referenced media/storage is retained.

- [Creation](../../../backend/internal/repository/content_repository.go#L77)
  serializes concurrent matching keys; a default slug collision gets a suffix.
  Replay returns current metadata, never resets or resurrects a draft.
- [Metadata updates](../../../backend/internal/repository/content_repository.go#L238)
  lock content before checking platform permission. Current VIDEO/DRAFT/version
  is required; actual changes advance version once, no-ops preserve it.
- [Service boundary](../../../backend/internal/services/content_service.go#L25)
  consumes a five-operation interface; production supplies the concrete SQL
  repository. Title counts Unicode code points, summary clearing preserves field
  presence, and embedded NULs are rejected before SQL.
- Owner reads require an active account and allow either platform status.
  Writes require an active platform under the permission-row lock. This
  [status constraint](../../../backend/migrations/000009_enforce_platform_status.up.sql#L1)
  does not add inactivity automation or a status-changing API.
- Unknown commits receive bounded primary resolution without a new creation.
  Unconfirmed outcomes remain retryable, never reported as success.

## Connected to

- **owned-by:** [creator platform](creator-platform.md).
- **joins:** [authentication](authentication.md), [backend transport](backend-connection.md).
- **looks-like-but-is-not:** `media_assets`, a PRIMARY attachment, READY media or a published post.
- **process:** [manage video drafts](../processes/manage-video-drafts.md).

## If you change this

- **Hits:** creation hashes, ledger retention, optimistic metadata edits, future
  upload/association/publication guards, DTO parsing and browser retries.
- **Does not hit:** draft creation never qualifies storage or begins A1–A5.

## See

- [Workflow tests](../../../backend/internal/services/content_service_test.go#L1).
- [PostgreSQL/API regressions](../../../backend/internal/handlers/content_integration_test.go#L1).
- [Lifecycle contract](../../../video-upload-lifecycle/README.md#draft-and-media-association-contract).

Primary lookup regressions also exercise confirmed creation/edit resolution, unknown identities, deleted identities and newer edits: [resolution tests](../../../backend/internal/repository/content_resolution_integration_test.go#L1).
