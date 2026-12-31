# Video pipeline implementation roadmap

**Status: A0 draft prerequisite implemented and verified.** Source commit
`5fd60a384719bc57f96d9fa5157c85f1f951ca66` was reviewed on 2026-12-31.
All five upload milestones remain planned; no video upload or processing implementation is claimed.
The [draft-management card](processes/manage-video-drafts.md) owns the implemented
storage-independent flow. Design/source baseline
reviewed: `d742f2551a0ceda76f0a58baf18908c370b9fdd8` on 2026-12-27.

This page owns the implementation order and milestone progress. The
[video lifecycle](../../video-upload-lifecycle/README.md) owns behavioral
contracts; its A–L letters identify runtime processes, not development order.
The [map boundaries](CONTEXT.md#boundaries) distinguish proposed work from live
code. Current [API wiring](../../backend/cmd/api/main.go#L47) connects auth, platform
and draft-metadata functionality; existing content/media tables alone are not a pipeline.

## Inputs

- Working: the next incomplete milestone below and its linked lifecycle pages.
- Reference: shared contracts in the lifecycle overview, the relevant existing
  [map cards](AGENTS.md), [testing guide](../../TESTING.md) and
  [map maintenance rules](_meta/schema.md).
- Read only the contracts needed for the current slice. Check their current
  source before implementation; this baseline does not verify later edits.

## Implementation order and progress

Build small working slices with their recovery and cleanup paths. Completing A
while postponing all of K/L would create storage operations without a safe way
to resolve uncertainty or clean up abandoned work. Each milestone's checks must
pass before dependent work advances.

| Order | Milestone | A–L coverage | Status |
| --- | --- | --- | --- |
| 0 | Create/list/reopen/edit/discard video draft metadata without storage | A0 and shared content-version rules only | Implemented and verified |
| 1 | Qualify the storage assumptions | Storage contracts behind A–E, K/L | Planned |
| 2 | Initialize and safely abandon uploads | A, D, initialization portions of K/L | Planned |
| 3 | Transfer and complete an original | B, C, E, completion portions of K/L | Planned |
| 4 | Process one video profile safely | F, G, H, processing portions of L | Planned |
| 5 | Expose status and publishing | I, J, full lifecycle integration | Planned |

### 0. Storage-independent draft prerequisite

Create, list, reopen, edit title/summary and explicitly discard owner-authorized VIDEO drafts.
New draft creation has a configurable platform-wide cap, default 20; idempotent
replays bypass it, and confirmed discard frees capacity without removing media.
Use atomic retained creation identities and optimistic versions. Platforms are
active/editable or inactive/read-only independently of public/private visibility.
See [draft management](processes/manage-video-drafts.md) for source and tests.
This prerequisite creates no media/upload/association, quota hold or storage call.
It may be built before milestone 1; A1 onward remains gated by storage qualification.
The existing isolated acceptance runner covers this slice without object storage.

### 1. Qualify the storage assumptions

Use IDCloudHost managed Object Storage under the
[hosted-infrastructure decision](../../README.md#planned-hosted-infrastructure).
Record the service/region/endpoint identity, SDK version, private development
bucket and CORS configuration, and dated provider documentation/support evidence.
IDCloudHost operates the storage service; no self-hosted storage server is planned.
The application and test runner can run locally against the remote development
bucket; real service usage may incur charges. Build an isolated qualification
harness that tests the actual browser-to-storage path, exact part sizes including the final part,
multipart completion and the evidence required for abort/write settlement and
reclamation. Preserve reproducible configuration and results. Offline substitutes
can exercise application logic, but only the actual managed service can establish
its behavior. Keep credentials out of browser code, reports and committed files.

**Check:** demonstrate the [part-size contract](../../video-upload-lifecycle/b-upload-parts.md#enforced-part-size-contract)
and [multipart cleanup contract](../../video-upload-lifecycle/README.md#multipart-cleanup-completion-contract)
for the selected configuration. Missing proof blocks enabling direct uploads;
record the gap and resolve the design before building dependent behavior around
an unsupported guarantee. S3 compatibility alone is not qualification.

### 2. Initialize and safely abandon uploads

Implement the persistence and API path for draft/media association, platform-wide
quota reservation, initialization attempts, idempotency and ownership fences.
Include cancellation during initialization, fixed reservation expiry, uncertain
create/save outcomes, late UploadIds, durable discovery and exact-target cleanup.
Keep quota release subject to its own proof.

**Check:** real PostgreSQL/S3 tests cover successful initialization, duplicate
and concurrent requests, quota contention, cancellation/expiry racing with
initialization, lost responses and late storage results. Verify the contracts in
[A](../../video-upload-lifecycle/a-initialize-upload.md),
[D](../../video-upload-lifecycle/d-cancel-or-expire.md),
[K](../../video-upload-lifecycle/k-upload-reconciliation.md) and
[L](../../video-upload-lifecycle/l-processing-recovery-and-cleanup.md).

### 3. Transfer and complete an original

Implement constrained part permissions and browser transfers, bounded resume,
manifest validation, completion ownership/call history and safe repair/recovery.
Atomically commit the verified original, quota transition, unique processing job
and outbox event. Include invalid-original cleanup and unknown database/storage
outcomes. The slice can end with a durable queued job before dispatch is enabled.

**Check:** exercise [B](../../video-upload-lifecycle/b-upload-parts.md),
[C](../../video-upload-lifecycle/c-resume-upload.md) and
[E](../../video-upload-lifecycle/e-complete-upload.md), including wrong-sized
parts, interrupted/paginated resume, competing completion/cancellation, lost
completion responses and lost transaction acknowledgments. K/L recovery must
preserve the winning state, storage identities and quota holds without duplicate
jobs or speculative cleanup.

### 4. Process one video profile safely

Start with one worker application, one approved pinned tool image, finite enforced
profiles and a minimal output configuration. Implement outbox dispatch, RabbitMQ
delivery/settlement, job claims, lease renewal, restricted inspection/transcoding,
artifact validation and durable finalization. Include bounded retries, attempt
limits, crash recovery, uncertain writes, output cleanup and capacity quarantine.

**Check:** satisfy [F](../../video-upload-lifecycle/f-dispatch-job.md),
[G](../../video-upload-lifecycle/g-claim-and-inspect.md),
[H](../../video-upload-lifecycle/h-generate-outputs.md), processing recovery in
[L](../../video-upload-lifecycle/l-processing-recovery-and-cleanup.md) and the
[isolated execution contract](../../video-upload-lifecycle/README.md#isolated-media-execution-contract).
Test real broker redelivery, database/storage outages, worker termination, stale
ownership, invalid media, enforced resource limits and unconfirmed native stop.
Do not enable consumption before isolation and finite budgets are verified.

### 5. Expose status and publishing

Finish authorized status polling, publication guards and the browser flow against
confirmed durable states. Basic status visibility may be added earlier for
development; UI polish need not block the preceding slices.

**Check:** exercise [I](../../video-upload-lifecycle/i-poll-status.md) and
[J](../../video-upload-lifecycle/j-publish-content.md), including access denial,
failed/pending media and changed required associations. Run end-to-end success,
interruption, resume, cancellation and recovery scenarios. READY alone must not
publish a draft. Keep delivery/entitlements and additional media workflows under
their separately documented scope.

## Outputs and check

For each implementation slice:

1. Implement its database changes and application behavior together with the
   recovery/cleanup necessary for the operations it introduces.
2. Run meaningful unit/workflow tests and real dependency integration tests for
   successful paths, concurrency, lost responses and process failures. The current
   auth acceptance runner does not establish video coverage; add and document
   video-specific commands and fixtures as the harnesses are built.
3. Review code against the linked contracts. Record configuration, test commands,
   results and unresolved blockers. A missing required dependency/test remains
   incomplete acceptance, not a passing milestone.
4. Update this page's milestone status and evidence links. Use Planned, In progress
   or Implemented and verified; only the final status means all milestone checks
   passed. Add source-backed map cards as real code becomes available, following
   the schema's source-commit/date rules rather than treating this roadmap as a
   verified implementation card.
5. Run `node docs/map/_tools/map.mjs index`, then
   `node docs/map/_tools/map.mjs check`. If lifecycle diagrams change, also run
   their [generator, tests and actual render checks](../../video-upload-lifecycle/DIAGRAM_RENDER_CHECK.md).
6. Commit the reviewed slice before starting the next dependent milestone.

All A–L processes and their shared contracts remain acceptance coverage. Starting
with one video profile reduces feature scope, not fencing, quota, cleanup or
isolation requirements. ZIP, separate audio/image workflows, DRM and moderation
integrations remain later work under the existing lifecycle scope.
