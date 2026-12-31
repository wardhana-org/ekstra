# Video upload lifecycle

Start with the overview below. For every source action, response, note, decision, loop, and parallel routine in one Mermaid flowchart, open the [complete master flowchart](MASTER_FLOWCHART.md). Its [coverage report](MASTER_FLOWCHART_COVERAGE.md) checks the conversion against the [original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md).

The overview groups A–L into the main upload path and independent background processes. Solid arrows show the main path; dotted arrows show optional paths, retries, observation, and recovery. The original sequence diagram and focused process pages remain available. The four earlier review resolutions and all eight original audit findings are addressed at the specification level, including draft creation and media association before publication. The [four follow-up findings](#open-follow-up-audit) now have documented control requirements; implementation, provider qualification and acceptance tests remain pending. The upload pipeline remains unimplemented.

## Intended storage provider

**IDCloudHost managed Object Storage is the intended storage service**, accessed through its S3-compatible API. The browser uploads parts directly to private buckets; the API coordinates authorization, reservation, completion and verification, and workers read/write media through the same storage API. In these documents, **S3** names that API and the selected IDCloudHost service; it does not require AWS-hosted storage or a self-hosted MinIO server.

**Infrastructure decision (2026-12-30):** use IDCloudHost for hosted application infrastructure and managed object storage. Next.js, the Go API, PostgreSQL, RabbitMQ and trusted media workers are planned for IDCloudHost-hosted infrastructure; service products, compute sizing and deployment topology remain to be selected. This is a provider decision, not an implemented deployment or a claim that every component is available as an IDCloudHost-managed service. See the [project architecture](../README.md#planned-hosted-infrastructure).

IDCloudHost operates the storage service; we configure the account, private buckets, credentials, SDK and application-facing endpoint/CORS policy. Retain the service/region/endpoint identity, SDK version, relevant bucket configuration and dated provider documentation or support evidence in qualification records. No underlying storage engine or operator-controlled server version is assumed. The [service page](https://idcloudhost.com/object-storage/) describes S3 compatibility, not proof of every required limit, checksum or recovery/cleanup guarantee. AWS links remain protocol references; verify the required behavior against the selected IDCloudHost service before enabling uploads. The four follow-up findings below remain unresolved.

Local application development remains supported. Real storage qualification requires a separate IDCloudHost development bucket and credentials, uses the actual browser-to-storage path and may incur service charges. Keep production data and credentials separate; offline substitutes do not qualify the managed service. No cloud resources are provisioned by this documentation change.

The [enforced part-size contract](b-upload-parts.md#enforced-part-size-contract) specifies exact per-part bytes, common URL/retry/resume rules and completion checks. Direct uploads must stay disabled until the chosen S3/SDK path proves enforcement. Follow-up finding 1 remains **control specified; S3 qualification pending**, not verified resolved.

The [platform quota contract](a-initialize-upload.md#platform-quota-contract) specifies follow-up finding 2's atomic admission, original/output accounting and proof-based release. It is **atomic quota contract specified; implementation and database acceptance tests pending**. Quota counts original/generated payloads and retained versions/data, with bounded output capacity reserved upfront. Unproven cleanup keeps its quota holds, including after the expiry specified below.

Per-platform allowances, finite output/write-footprint budgets and quota-deferral/reconciliation backoff must be configured before quota admission is enabled. This introduces no quota-management API or chosen production limits.

The [initialization reservation expiry contract](#initialization-reservation-expiry-contract) specifies follow-up finding 3's fixed deadline, fenced retirement and late-upload discovery. Implementation and database/storage race tests remain pending. The [multipart cleanup completion contract](#multipart-cleanup-completion-contract) specifies finding 4's permission closure, write settlement and storage-verification gate. S3 qualification and runtime tests remain pending; expiry alone grants no quota credit.

## Lifecycle overview

```mermaid
flowchart TB
    Start(["Creator starts or resumes a video draft"])

    subgraph Upload["Upload the original video"]
        A["A. Create/reuse draft<br/>Reserve upload and attach PRIMARY"]
        B["B. Upload parts"]
        C["C. Resume interrupted upload"]
        D["D. Cancel or expire upload"]
        E["E. Complete and verify"]
        EndUpload(["ABORTED or EXPIRED"])

        A -->|Session UPLOADING| B
        A -. Reservation expires during initialization .-> D
        B -->|All parts transferred| E
        B -. Interrupted .-> C
        C -->|Matching file and active session| B
        B -. Cancellation or expiration .-> D
        D -->|Session cleanup completion committed| EndUpload
        E -. Reopening confirmed for repair .-> B
    end

    subgraph Processing["Process and publish"]
        F["F. Dispatch processing job"]
        G["G. Claim and inspect"]
        H["H. Generate outputs"]
        Ready["Media READY<br/>Creator reviews current draft"]
        J["J. Validate current attachments<br/>and publish content"]
        Published(["Content PUBLISHED"])

        F -->|Message delivered| G
        G -->|Source accepted| H
        H -->|READY commit succeeds| Ready
        Ready -->|Creator requests publication| J
        J -->|Publication valid| Published
        H -. Retry event due .-> F
    end

    subgraph Background["Independent observation and scheduled work"]
        I["I. Poll status"]
        K["K. Reconcile uploads"]
        L["L. Recover processing<br/>and clean up"]
    end

    Start --> A
    E -->|QUEUED with job and outbox| F
    I -. Reads status .-> Processing
    K -. Initialization recovered .-> B
    K -. Completed object recovered .-> F
    L -. Worker recovery retry due .-> F
    D -. Pending session cleanup or discovery .-> L
```

## How to read the background processes

- **I** reads status independently while F, G, and H run. Polling does not dispatch jobs, advance workers, or publish content. It stops at `READY` or `FAILED`.
- **D** expires INITIALIZING, INITIALIZING_RETRYABLE and UPLOADING reservations at their fixed deadline. It fences current initialization, retains late-upload discovery and uses the existing pending cleanup aggregate before EXPIRED; an active lease never extends the reservation.
- **K** selects unexpired current initialization reservations from A with expired or released ownership leases, then conditionally claims each before storage inspection. Overdue reservations go to D2. It also scans stale `COMPLETING` sessions from E, reclaims ownership while retaining manifest generations and admission history, and resumes completion or pending repair through the shared reopening gate. Storage races and persistent uncertainty retain reconciliation/operator review.
- **L** scans expired worker leases from G/H, abandoned output prefixes from H, and typed cleanup work from initialization, cancellation, expiration, and failed originals. It discovers orphaned multipart uploads for abandoned initialization attempts under separate ownership, without resetting a newer session attempt. Worker recovery checks the same attempt limit as workers. L also covers storage lifecycle housekeeping, outbox archiving, and operator-review reporting.
- **G's lease renewal continues during H.** H is part of the same worker attempt, not a separately claimed job. The trusted worker coordinator owns leases, storage and delivery settlement; isolated media tools receive local files and enforced resource profiles only.

The chart shows successful handoffs and selected alternate routes. Authentication failures, rejected claims, duplicate deliveries, permanent processing failures, uncertain storage results, and database failures are expanded in the process pages. For example, C can reject a mismatched file, D rejects cancellation once completion has started, and J can reject publication without publishing anything.

## Open a process

| Process | Detailed diagrams |
| --- | --- |
| A | [Create/reuse draft, then initialize upload: A0–A5](a-initialize-upload.md) |
| B | [Request URLs and upload parts: B1–B2](b-upload-parts.md) |
| C | [Resume an interrupted upload: C1–C4](c-resume-upload.md) |
| D | [Cancel or expire: D1–D3](d-cancel-or-expire.md) |
| E | [Complete and verify: E1–E5](e-complete-upload.md) |
| F | [Dispatch through the outbox: F1–F2](f-dispatch-job.md) |
| G | [Claim, renew the lease, and inspect: G1–G3](g-claim-and-inspect.md) |
| H | [Generate and finalize outputs: H1–H4](h-generate-outputs.md) |
| I | [Poll status: I1](i-poll-status.md) |
| J | [Publish content: J1](j-publish-content.md) |
| K | [Reconcile uploads: K1–K3](k-upload-reconciliation.md) |
| L | [Recover processing and clean up: L1–L4](l-processing-recovery-and-cleanup.md) |

## Shared rules and terms

- **Upload ID** in API paths identifies the application upload session. **S3 UploadId** identifies one exact multipart upload in storage.
- **FOUND / VERIFIED_EXISTS** means the storage target was positively observed. **CONFIRMED_NOT_FOUND** means definitive absence. **UNKNOWN** means an inconclusive result and never authorizes deletion by itself.
- **Lease** means temporary ownership of work. A **fenced write** checks current identity, version, owner, unexpired lease using database time, and eligible state, so an old owner cannot overwrite newer state. Candidate selection alone grants no ownership.
- **Consumer ACK** settles a RabbitMQ delivery. **Consumer NACK** (`basic.nack`) can request requeueing. **Publisher ACK/NACK** confirms or rejects publication and does not report processing completion. The outbox makes database changes and the intent to publish a message durable together.
- Multipart ETags are opaque identifiers. The worker computes the canonical full-object SHA-256; ffprobe separately checks media structure. A resume fingerprint only catches accidental file mismatches.
- Completion recovery uses immutable manifest generations, independent ownership versions, fenced call admission and a proof-based reopening gate. Lease expiry does not cancel a storage request already issued. Internal operator review preserves COMPLETING and objects; it adds no public route or status field.
- Cleanup intents carry their operation and exact target, are saved before destructive storage work, and remain pending after an unknown result.
- Cancellation and expiration use the [session cleanup completion contract](#session-cleanup-completion-contract): an exact abort finishes one intent; the pending session becomes terminal only when every required intent and historical discovery is conclusively complete.
- Private storage, access checks, idempotency, and guarded state transitions still apply when a diagram calls another subprocess. Each subprocess has only the participants it needs.
- Poster and thumbnail generation in H describes processing artifacts; it does not require multiple post-level thumbnails. The post-level thumbnail limit is a separate content rule.
- A draft, its media and their association are distinct records. The [draft and media association contract](#draft-and-media-association-contract) makes the current required PRIMARY video explicit; media READY never publishes a draft or restores a removed association.

## Draft and media association contract

**Implementation boundary:** the [draft-management slice](../docs/map/processes/manage-video-drafts.md)
implements A0 creation/reopening and versioned title/summary edits in PostgreSQL.
The implemented metadata slice also caps platform-wide drafts at 20 by default
and provides version-checked discard with retained deletion proof. Discard removes
post associations while retaining media/storage; it does not cancel uploads or
credit storage quota. These are application draft-management operations, not
qualification of upload/processing behavior.
The list and metadata API/UI support that prerequisite. Media attachment, upload
reservation, quota, storage, processing and publication below remain proposed.
Drafts can exist without a video; that never authorizes publication. Owner reads
are available for inactive platforms, while creation/editing require an active
platform. Public/private visibility alone does not restrict owner editing.

This contract addresses original finding **8**. A0's creation command is now implemented; the attachment, upload and publication commands below remain proposed. This contract does not claim a complete content editor, media library or deployed pipeline. Separate audio/image workflows and published-content editing/deletion remain outside this slice.

### Distinguish the post, file and association

| Existing record | Responsibility and source |
| --- | --- |
| `contents` | Post identity, platform, title/slug, publication state and optimistic `version`; see [content schema](../backend/migrations/000005_create_content_and_membership_tables.up.sql#L1). |
| `media_assets` | Platform-owned file, processing state and verified media metadata; see [media schema](../backend/migrations/000005_create_content_and_membership_tables.up.sql#L66). |
| `content_assets` | Explicit content/media association with role and required flag; composite foreign keys enforce the same platform, and each content/media pair is unique; see [association schema](../backend/migrations/000005_create_content_and_membership_tables.up.sql#L132). |

The [PRIMARY index](../backend/migrations/000005_create_content_and_membership_tables.up.sql#L343) permits at most one PRIMARY per post. Publication must additionally require that one exists, has `is_required=true`, and references a VIDEO. An empty attachment set cannot pass a universal “all media ready” check. Generated poster/thumbnail files remain processing artifacts; they do not automatically create post-level COVER/THUMBNAIL associations or change their existing limits.

For example, draft **101** is a `contents` row; video **804** is a `media_assets` row; their `content_assets` row assigns video 804 as draft 101's required PRIMARY. Processing can change 804 from PROCESSING to READY while 101 remains DRAFT. Publishing 101 reads its current association, which may have changed since 804 started processing. These IDs are illustrative.

### Proposed draft and attachment commands

| Command | Required identity and result |
| --- | --- |
| `POST /platforms/{platformId}/content` | Authenticate platform editing permission; idempotently create a VIDEO DRAFT. Return confirmed content ID, status and content version. |
| Implemented `DELETE /content/{contentId}` | Supply `expectedContentVersion`; discard an authorized current VIDEO DRAFT, retain deletion proof and media/storage, and return 204 on deletion or matching confirmed retry. |
| Existing proposed `POST /platforms/{platformId}/uploads` | Add `contentId` and `expectedContentVersion` alongside file inputs and the upload idempotency key. A new reservation atomically creates media/upload records and assigns the new media as required PRIMARY. Return the reservation's resulting content version with its existing upload/media identities. |
| `PUT /content/{contentId}/assets/primary` | Supply `expectedContentVersion` and `mediaId`; assign a retained READY VIDEO from the same platform, or use `mediaId=null` to remove PRIMARY. Return the confirmed current content version. |
| Existing proposed `POST /content/{contentId}/publish` | Supply `expectedContentVersion`; validate the current draft, associations, required media and access rules transactionally before publication. |

Create a new draft once per compose operation; reuse an existing authorized DRAFT for later uploads. The initial title is “Untitled video” and the initial slug is `video-{contentId}`; resolve any platform-slug collision with a server-generated suffix under the existing unique constraint before commit. Final title/metadata and access settings can be edited before publication. Draft creation grants no public access and does not silently choose a public access policy. Full content-editor request schemas remain separate work.

Draft creation uses durable idempotency identity scoped to platform, operation and key, with a normalized request hash and retained original content identity. Matching retries return the same record; different inputs with the same key return 409. A deleted draft remains a deleted result on replay, never a new draft. Reauthorize current platform access on every request, including replay. This ledger is a logical persistence requirement, not a claim that an idempotency table or draft API already exists.

Include `contentId` and the original `expectedContentVersion` in the upload request hash. Authenticate and resolve an existing reservation before applying a new attachment precondition: matching replays return their original IDs/outcome and current upload state without reattaching media, repeating a content-version increment or overwriting later edits. Return a reservation's historical resulting content version as such; editors must reload the current draft before a new mutation. A changed request with the same key remains 409. Initialization recovery changes attempts for the same media/upload identity and never modifies content associations.

### Make attachment and publication transactions agree

For a new upload reservation, lock the platform quota account first, then the target content row; check its platform, VIDEO/DRAFT state, editing permission and expected version. Atomically reserve S plus bounded output allowance O with its ledger entries, media/upload records and required PRIMARY association. Replace a prior PRIMARY link and increment `contents.version` once. Database role/uniqueness constraints remain authoritative. Rejected permission, state, version, quota or role checks commit no new charge/reservation/association and issue no storage call. Commit before S3 initialization; a later storage failure leaves the draft attached to that reserved media with its existing recoverable/failed outcome and retained charges.

Explicit assignment/removal uses the same DRAFT/version guard. A retained asset must be READY, VIDEO, from the same platform and free of deletion/cleanup eligibility that prevents use; platform editing permission authorizes reuse, not a supplied media ID or uploader equality alone. A conflicting existing role binding is rejected rather than silently reassigned. Actual attachment changes advance the content version; an unchanged assignment/removal with the current version returns the existing result. Replacing PRIMARY takes effect immediately. The old media is retained, and publication waits for the new required video to become READY. Metadata/access changes must participate in the same version discipline.

Transactions that might change quota balances/ledger lock the platform quota account before any content, media, upload/job or cleanup records. After that lock, content/association mutations, DRAFT deletion and publication serialize on content, then referenced media in stable ID order as needed. Content-only edits/deletion/publication that retain storage make no quota change and keep their existing content-first order. Never acquire quota as a late lock upgrade. Processing and initialization-recovery transactions never acquire a content lock after their own media/upload locks; they never attach media or change post state. Keep transactions short and free of storage/tool calls, preserving existing ownership fences.

Publication rechecks permission, expected content version and current DRAFT state under that lock. Validate the current required PRIMARY VIDEO and every required asset's READY/usable state while holding the media locks; all associations must match the content's platform. Check current metadata and an explicit valid access policy. Then atomically write PUBLISHED, `published_at` and the next content version. Already-PUBLISHED replay returns its existing publication result without rewriting its timestamp/version; reauthorize it, and reject a different supplied version that is not the completed transition's predecessor/current version. Other non-DRAFT states are not new publication candidates. Missing/deleted drafts cannot be recreated by publication.

Missing resources retain not-found behavior; denied permission is 401/403. Stale content version, noneditable state, missing/conflicting PRIMARY or unusable/unready required media is 409; invalid metadata/access policy retains 422. Close rejected transactions before responding. Resolve unknown creation/reservation/attachment/publication commits through serialized primary rereads and their retained identity/version before reporting success or retrying. If newer state prevents confirming the attempted mutation, return the current conflict/pending outcome rather than replaying a write over it. An unresolved creation/reservation cannot authorize a downstream storage call.

### Retain detached media without resurrecting drafts

Deleting a DRAFT is a guarded, version-checked content operation serialized with attachment and publication. The implemented VIDEO-draft DELETE retains version-bound proof for retries. It removes the draft's associations while retaining media and storage; the [existing content foreign-key cascade](../backend/migrations/000005_create_content_and_membership_tables.up.sql#L143) removes links, not the referenced media. If future publication wins the race, DRAFT deletion is rejected; if deletion wins, future reservation/publication cannot use that missing draft. Published-content deletion and other deletion workflows remain outside this implementation.

Removing/replacing an association or deleting its draft does not automatically cancel an already reserved upload, stop processing or delete media. Such uploads can finish into private platform inventory under their existing identities, permissions and fences. Workers never recreate content, restore an old PRIMARY or publish a post. A READY notification is media state; the editor reloads the current draft/association before offering publication. Reuse across drafts is allowed, so deleting one draft cannot delete media used by another.

Detached assets remain private platform inventory and count toward applicable storage quotas; reuse does not create another upload/job. This policy adds no media-library UI/service, expiry timer, automatic orphan collector or general media-deletion command. D still governs explicit upload cancellation. Invalid-source cleanup, abandoned-attempt prefix cleanup and their eligibility/proof requirements remain unchanged; unreferenced READY media alone is not an abandoned processing prefix or deletion authorization. Missing draft associations never bypass active/reference checks or writer-settlement proof.

### Required draft and publication scenarios

These are future runtime acceptance requirements; documentation checks do not execute the APIs, constraints or races.

| Scenario | Required outcome |
| --- | --- |
| New draft, upload reservation, processing and publication succeed | One VIDEO draft, one media/upload reservation and one required PRIMARY; media reaches READY independently, then current-draft publication commits once. |
| Draft/reservation response is lost; matching request is retried | Resolve/reuse original identities; no duplicate draft, media, upload, association or version increment. Conflicting key reuse is 409. |
| Old upload request is replayed after replacement/removal or draft deletion | Preserve the old reservation/result without restoring the link, overwriting newer versions or recreating a draft. |
| Cross-platform, unauthorized, wrong-kind or conflicting-role asset is supplied | Reject before association/storage side effects; preserve existing PRIMARY and authoritative uniqueness constraints. |
| Primary is missing, replacement is processing/FAILED, or a required asset is unusable | Publication is 409 even if a formerly attached video is READY; an empty required set never passes. |
| Access policy is absent/invalid or other publication metadata is invalid | Keep DRAFT and return 422; READY and placeholder draft defaults do not grant public access. |
| Two editors replace media, or stale metadata/access edits arrive | Content-row/version guards permit only the current edit; no lost update or duplicate PRIMARY. |
| Replacement races with publication | Serialize on content; publish only the validated current version/association, or reject the stale operation. |
| Draft deletion races with reservation/publication | Deletion first prevents new use; reservation first may leave retained detached media; publication first prevents DRAFT deletion. Stale versions do not bypass these guards. |
| Processing/initialization recovery completes after detachment/deletion | Update only media/upload state; never recreate the draft, restore links or publish content. |
| A READY asset is reused by two drafts and one is deleted | Keep the media and the other association, preserve private inventory/quota accounting, and create no new processing job. |
| Publication/attachment commit is unknown or publication is repeated | Resolve on primary; no speculative success or overwriting a newer edit. Confirmed publication replay preserves its original timestamp/version. |

## Initialization ownership and history

This is the logical persistence contract for A, K1/K2 and initialization cleanup in L3. It describes proposed records and invariants; it does not add a migration or require these exact SQL names. Use the existing upload session as the parent and preserve separate initialization-attempt history.

| Record | Required information and invariant |
| --- | --- |
| Parent upload session | Current initialization attempt ID, monotonic initialization version, owner, lease expiry and lifecycle state; fixed reservation `expires_at` set on first admission. The idempotency key and request hash identify one reservation. |
| Initialization attempt | Immutable attempt ID, parent ID, provider, bucket and attempt-specific object key; canonical UploadId when durably saved; exact late observations; irreversible abandonment marker, create admission/issuer and SDK-send history, and unresolved-create/discovery status. Retain history when a retry starts. |
| Historical discovery | Attempt identity, discovery version, owner, expiry, next check and outcome. Its lease is independent of the parent's initialization lease. |
| Part permission/proof coverage | Exact attempt/storage identity, open/closed admission, monotonic permission/proof revision, complete potentially issued authorization bounds and covered writer/qualification history; see the multipart contract below. |
| Cleanup intent | Operation, exact storage target, historical attempt identity, cleanup version, owner, expiry and retry outcome; applicable permission/evidence revisions and qualification references. Deduplicate exact targets; claiming an intent does not grant authority over the parent. |

An **initialization fence** requires the expected current attempt ID, initialization version, owner, an unexpired lease checked using database time, an unexpired reservation deadline, and parent state `INITIALIZING` or `INITIALIZING_RETRYABLE`. Check these conditions in the same transaction as each initialization state change, identity save, retry marker, lease renewal/release, or promotion to `UPLOADING`. Saving the canonical UploadId and promotion are atomic. A zero-row update is a lost claim, never permission to retry an unguarded update. Entering cancellation/expiration pending or a terminal state invalidates further initialization writes; late history observations remain allowed.

A creator retry atomically checks eligibility, abandons old attempt A, inserts new attempt B with a new key, switches the parent pointer, increments the version and assigns B's lease. New reservations perform the same operation without a prior attempt. K instead claims the expected current attempt by checking eligible state and an expired/released lease, then increments the version and assigns a recovery owner. Retry and recovery claims serialize on the same parent: only the winning transaction owns the resulting version. No database transaction stays open during storage calls.

An initializer that loses ownership can still append its exact late UploadId to A's history. That observation cannot overwrite the canonical identity, promote the parent or reset B. Conflicting canonical observations require reconciliation. No abort is permitted merely because the initializer lost its lease: another owner may be recovering that same attempt. Abort requires confirmed irreversible abandonment, a durable exact-target intent and a valid cleanup claim. Once A is abandoned it cannot be revived, making its exact cleanup independent of B's state.

An ambiguous database response requires a serialized reread on the primary that resolves the earlier transaction before concluding a save is absent. If exact identity was committed for the current usable attempt, return that session. If absence is confirmed and the initialization fence still holds, abandonment, the retryable parent transition and intent creation happen together. An unavailable database or unresolved ownership means preserve storage and return pending. Only a confirmed intent commit permits cleanup; later cleanup updates its own records and never resets the parent.

Historical discovery lists all multipart pages for A's exact key and incorporates exact late UploadIds. A momentary absence does not settle an older in-flight create call. Preserve discovery until terminal evidence or a documented provider/lifecycle guarantee resolves it; retain bounded-backoff retries and the storage lifecycle safety net. Implementation must select that guarantee and timing before it can mark uncertain discovery complete.

### Required race scenarios

These are implementation acceptance scenarios, not claims that runtime tests already exist.

| Interleaving | Required result |
| --- | --- |
| A's CreateMultipartUpload returns after retry B commits | A's parent save fails its fence. Preserve A's exact UploadId; cleanup A only after confirmed abandonment. B is unchanged. |
| K selects A, then the creator starts B before K claims | K's expected-attempt claim fails. It performs no storage work based on that selection. |
| Two K workers select the same expired attempt | Only one obtains the next ownership version. The loser skips; old-version writes fail. |
| K's lease expires while it inspects storage; another owner claims | K cannot promote, mark retryable, release the newer lease or authorize abandonment. Renew conditionally before expiry or stop and reread. |
| Identity-save acknowledgment is lost, including a still-running save | Resolve the transaction on the primary. A committed current UPLOADING identity is returned; unconfirmed absence never authorizes abort. |
| A cleanup/discovery job runs while B initializes or uploads | Only A's irreversibly abandoned exact targets and historical records change. Completing cleanup never marks B retryable or clears B's work. |

## Initialization reservation expiry contract

This specifies follow-up finding **3** across A, D2, K1/K2 and L3. It extends the existing expiration path to abandoned initialization reservations, without adding a public status, runtime job or migration. These are proposed persistence requirements; implementation and PostgreSQL/S3 acceptance tests remain pending.

### Separate the reservation deadline from ownership leases

On the first successful A3 reservation transaction, persist a server-selected absolute `expires_at` using database time, alongside the upload, immutable size plan and quota hold, before any CreateMultipartUpload call. It is the upload reservation's existing application expiry, returned unchanged when the upload becomes usable. The positive finite lifetime must be configured before admission; the numeric value remains deferred. Missing configuration blocks new admission with safe 503 and no upload/storage side effects.

Initialization retries, K recovery, lease renewal, URL renewal, resume and reconciliation never move this deadline or create a fresh quota reservation. An ownership lease answers who may act now; `expires_at` answers whether new initialization/upload work may still be admitted. An active lease does not extend it. The completion reconciliation deadline is separate.

A retry/new initialization claim and every init-fenced save/promotion require database time strictly before `expires_at`. Recheck state, identity and deadline before dispatch; crossing the deadline still cannot cancel a previously admitted or issued storage request. B/C require unexpired UPLOADING before offering resume or admitting new part permissions; permission expiry must be no later than the reservation deadline. Previously issued permissions/requests are not revoked by a database transition. E's initial UPLOADING → COMPLETING claim also requires an unexpired reservation. Once COMPLETING was validly claimed, its existing completion/repair/review protocol owns recovery: D2 never expires COMPLETING, UPLOADED or processing states. If repair reopens an already expired UPLOADING reservation, no new part/completion admission is allowed; D2 can retire it normally.

An expired/pending/terminal reservation replay returns its original IDs and authoritative current unavailable/pending/terminal state. It never starts another attempt or restores UPLOADING. If the deadline has passed before D2 runs, A/K/B/C/E enforce expiry at admission and route the candidate to D2 rather than presenting an active initialization or usable upload. A fresh upload needs a new idempotency key and ordinary draft, qualification and quota checks; outstanding old holds are still counted.

### Retire initialization under a guarded transaction

D2 scans expired INITIALIZING, INITIALIZING_RETRYABLE and UPLOADING sessions. Selection conveys no ownership. In a short parent-first transaction, recheck the selected current attempt identity/version, eligible state and `DB now >= expires_at`. If accounting can change, acquire the platform quota lock first. Recheck time at the guarded mutation using current database time, not a worker clock or a timestamp cached before waiting for locks. Do not require the old initialization lease to expire: the reservation deadline authorizes retirement, independently of its owner.

Atomically enter EXPIRE_PENDING, set `cleanup_pending=true`, advance/invalidate initialization ownership and close new initialization/part admission. For an initialization parent, irreversibly abandon its current attempt and retain all older history, unresolved create/issuer outcomes and discovery schedules. Persist deduplicated ABORT_MULTIPART intents for every known eligible exact UploadId and schedule discovery for attempts whose possible targets remain unresolved. An attempt without a known UploadId needs discovery, not an invented abort target. Do not abort solely by key or discard attempts with empty listings. For an UPLOADING parent, preserve its canonical exact identity and create the existing abort intent; historical discovery remains required. Repeated expiration is idempotent and cannot change a previously accepted cancellation target.

Serialize creator retries, K recovery, identity saves, initial completion claims and expiry on the parent. A changed selected attempt/version requires a fresh reread/reselection, not retirement of an unchecked successor. If retry B wins before the deadline it inherits the same deadline; D2 may retire B after rechecking B itself. If expiration wins, all old init writes fail, even when their old leases were active. Late callbacks append exact observations to history only and durably feed discovery/cleanup without reopening the parent. They cannot publish success, restore associations or authorize an abort without confirmed abandonment and the normal cleanup fence.

Unknown expiration commits require serialized primary resolution before destructive work or reporting expiration. Confirmed rollback permits a newly guarded retry; a newer state is honored; unresolved outcomes preserve storage and return current pending/unavailable state. Cleanup requires a confirmed exact intent and its independent lease. No database transaction spans a storage operation.

### Finish cleanup and release capacity from evidence

Known IDs use D3/L3; no-ID attempts use L3's independently leased historical discovery, including after expiry and alongside older abandoned attempts. L3 also revisits EXPIRE_PENDING sessions with no due intent. Discovery remains scheduled while any earlier admitted sender/create might still produce an UploadId, even after timeouts, apparent process loss or an empty listing. Closure needs conclusive evidence that senders can no longer dispatch and issued operations are settled, or a verified provider guarantee that supplies that proof. A lease timeout or a configured lifecycle rule alone supplies neither.

Only the existing full session cleanup aggregate permits EXPIRE_PENDING → EXPIRED and clearing `cleanup_pending`: all required intents finished, discovery conclusively settled and no unresolved operation able to introduce another target. Uncertainty can keep the session pending indefinitely, with bounded work/backoff and operator visibility. Expiration prevents continued initialization admission; it does not promise that uncertain storage or quota is immediately reclaimable. Preserve late-observation identity/history through cleanup; any unexpected late target records new cleanup/review work without reopening initialization or silently deleting evidence.

Quota release follows the [quota contract](a-initialize-upload.md#platform-quota-contract), independently of the public state. Proven unallocated future output allowance may be released after future processing is fenced closed and no attempt owns it. The original hold remains until all potential creates/writes are closed and exact targets are conclusively absent or never written. An empty listing, expiry timestamp, terminal state or finished abort alone grants no credit. Follow-up finding 4's [multipart completion gate](#multipart-cleanup-completion-contract) now specifies the required evidence, but its S3 qualification remains pending; retain affected holds and L3 quota reconciliation while uncertain. Do not detach/delete the draft, remove retained media or restore a prior PRIMARY as an expiry side effect.

### Required initialization-expiry scenarios

These are future database/storage integration and race tests, not documentation-check results.

| Scenario | Required outcome |
| --- | --- |
| Creator disappears in INITIALIZING or repeated INITIALIZING_RETRYABLE | The fixed deadline eventually makes D2 eligible without another client request; confirmed expiry retires admission and schedules all required cleanup/discovery. |
| Lease renewals/retries continue or a lease remains active past the deadline | The original deadline is unchanged; new init writes/claims fail and D2 can invalidate the current owner. |
| K repeatedly sees absent/unknown storage, or its inspection crosses the deadline | Before expiry, normal fenced recovery; after expiry, no promotion/retry marker and D2 handles retirement. No absence is invented. |
| Retry B or an identity save wins between D2 selection and claim | Old selection cannot retire unchecked B; reread/reselect its current identity/version and unchanged deadline. |
| Expiry wins against retry, save, or initial completion | Losing transaction creates no new attempt, usable session or completion generation; late UploadIds go to history/cleanup only. |
| Create sender pauses before dispatch or S3 returns an UploadId after expiry | Preserve unresolved history/discovery; clean exact late targets under confirmed abandonment without reopening the parent or premature quota credit. |
| No UploadId is known, or a final discovery pass settles without finding any | Persist no fictional abort; independent discovery and the pending-session pass still run. Finalize only after issuer/operation closure and the aggregate proof. |
| Expiry transaction rolls back, response is lost or another scheduler retries | No cleanup on an unconfirmed commit; primary resolution and guarded deduplication produce one accepted transition/work set. |
| Previously issued part URLs/writes survive expiry | New URLs are denied; keep required storage/ledger holds until the operation-specific settlement proof exists. |
| COMPLETING was validly claimed before expiry; or repair later reopens UPLOADING | Completion retains its own recovery/review protocol. Reopened expired UPLOADING cannot admit new writes/completion and becomes a D2 candidate. |
| Matching idempotency key is replayed after expiry or the draft was deleted | Return the original current outcome, never extend/revive/recharge that reservation, recreate a draft or restore an association. |
| Cleanup/discovery is unresolved, repeated or eventually conclusively settled | Keep EXPIRE_PENDING while uncertain; final aggregate transitions once to EXPIRED. Release only independently proven ledger entries once. |

## Multipart cleanup completion contract

This specifies follow-up finding **4** for every ABORT_MULTIPART intent in A5, D3, K2 and L3, including initialization orphans and late UploadIds. It preserves direct browser uploads, existing pending/terminal statuses and existing scheduled cleanup. It adds no runtime implementation, migration, upload proxy or service. **Settlement contract specified; S3 qualification and database/storage acceptance tests pending.**

### Retain every permission before it can leave the API

For each exact provider/bucket/key/UploadId and initialization attempt, retain durable part-permission admission state, a monotonic permission/proof revision, all potentially issued permissions' effective expiry bounds, and the qualification profile/configuration identity. A durable maximum expiry is sufficient only when its coverage of every issuance and writer is established. Retain unknown outcomes and relevant server/SDK writers too; the browser's progress, abort notification or upload-request count is not a complete server-side write history. These are logical persistence requirements, not mandated table names.

B1 must serialize permission admission with cancellation, expiration, abandonment and cleanup on the owning parent, then the exact attempt/permission records. Require the current exact UploadId, unexpired UPLOADING, current qualification and valid byte/quota plan. Bind part numbers, constraints and absolute expiry; persist the issuance coverage/revision **before** any URL can be returned. An unknown commit returns no permission until primary resolution. A committed response that is lost is still potentially issued. Renewal, resume and repair use this same operation; they cannot bypass or shorten the recorded maximum.

A paused API execution must never generate a later expiry from a fresh TTL after recording an earlier bound. Any later signing/response uses the recorded immutable scope and deadline; it cannot extend admission after closure. A URL prepared privately before commit is not returned until that exact admission is confirmed. No browser receives broad credentials or another untracked way to write parts. If another trusted writer can use this UploadId, its admission and every possible SDK retry must also be covered. Missing/incomplete permission or writer history is uncertainty, never proof that no permission escaped.

The guarded cancellation/expiration transaction closes new part-permission admission for its target; irreversible initialization abandonment closes it for that historical attempt only. Advance the proof revision and persist the exact abort intent with that closure. Historical cleanup must not close the newer active attempt's admission. Closure prevents new permissions; it does not revoke existing URLs or stop already admitted requests.

### Qualify the managed storage settlement mechanism

Before new upload admission, storage initialization or part-permission issuance, require retained qualification evidence for both exact-size enforcement and this cleanup contract on the selected IDCloudHost service/endpoint, SDK version and browser-facing endpoint/proxy configuration. Unsupported, missing, changed or unknown qualification returns safe 503 with no new upload reservation, initialization or part permission. Preserve existing identities, holds and recovery/cleanup. No alternate transfer architecture or guessed production duration is selected here.

Retain profiles covering earlier permissions and in-flight traffic during rollout. A new profile's stronger cutoff/drain assumptions cannot be applied retroactively to older requests without verified compatibility across their original admission path and current cleanup deployment. Missing compatibility keeps the relevant proof unresolved; changing configuration cannot erase prior authorizations or holds.

The profile must establish a concrete way to prove both **no further part data can be committed for this exact UploadId** and **all its part storage has been reclaimed**. Accept a documented and tested provider operation that conclusively fences/drains existing and future writes and confirms reclamation, or a qualified sequence combining all of the following:

1. New permission/writer admission is durably closed; every potentially issued authorization has become unusable for starting another write, or an authoritative provider fence blocks it. Cover credentials, URL replay/parallel reuse and all server/SDK writers. The profile defines effective expiry and clock-skew handling.
2. All requests admitted before that cutoff are conclusively settled. A storage-enforced upper bound can be used only if verified to cover queued requests, stalled/slow bodies, retries, processing and durable side effects across the actual deployment; calculate its deadline conservatively from the latest possible admission. An API/browser timeout, connection close, elapsed lease or ordinary proxy timeout alone is not such a guarantee.
3. After settlement, run the qualified exact-target abort/re-abort and verification sequence. Read every required ListParts page and any provider-required reclamation evidence. The profile must explain how hidden/incomplete part data is covered and what an absent UploadId means. An empty listing or NoSuchUpload before settlement is not final proof; repeat verification after settlement. Unknown/inconsistent observations remain unresolved.

Repeated empty scans, a quiet period or a configured incomplete-upload lifecycle rule alone never establish these guarantees. If the selected S3 path cannot provide qualified evidence, keep new admission disabled and existing cleanup pending; do not invent a time limit that makes it safe. A verified no-permission/no-writer history can eliminate the part-writer uncertainty for an initialization orphan, but it still needs qualified abort/reclamation evidence. Missing history cannot take that shortcut.

[AWS's abort documentation](https://docs.aws.amazon.com/AmazonS3/latest/API/API_AbortMultipartUpload.html) describes in-flight part uploads potentially succeeding after abort and repeated cleanup being necessary. This motivates the qualification requirement; it is not evidence of the selected IDCloudHost service's behavior or a universal drain-time formula.

### Use the same durable gate in D3 and L3

After a confirmed exact intent and current cleanup lease/eligibility check, an early abort may reduce storage while permission/writer settlement remains unresolved. Record its outcome, but do not finish the intent. D3 can return the accepted pending result and leave bounded work to L3; never wait out a permission lifetime or hold a database transaction open across storage calls. L3 revisits the unfinished intent even after the canonical multipart upload is absent, retaining the issuance/history/proof state, due time, bounded backoff and operator visibility. Repeated aborts remain exact-target operations under a current cleanup claim.

Persist the evidence's exact target, closed-admission revision, covered permissions/writers, qualification identity, cutoff/settlement proof and post-settlement abort/verification outcomes with an evidence revision. The final transaction rechecks the current cleanup identity/version/owner and DB-time lease, immutable target and eligibility, unchanged admission/evidence revisions and applicable qualified proof. If quota may change, acquire platform quota before parent/intent/ledger records; otherwise use parent-first serialization. Evidence or configuration changes require reevaluation, not a stale proof accepted by an old cleaner. No storage call runs under those locks.

Only confirmed settlement **and** post-settlement reclamation proof finish ABORT_MULTIPART. Then apply the full session aggregate; CANCEL_PENDING/EXPIRE_PENDING stays pending while any required intent or discovery remains unresolved. Quota credit is a separate idempotent ledger decision from the same eligible proof; include any other retained/uncertain footprint before releasing its hold. Resolve unknown intent/session/accounting commits together on the primary before reporting completion or repeating deltas. A lost lease or changed proof never authorizes an unguarded finish.

Do not treat NoSuchUpload as authority to delete a completed original, another UploadId or an active/referenced object. Initialization discovery still accounts for other late create results independently. Completed-original deletion and abandoned processing-prefix cleanup keep their own target/proof contracts. Preserve necessary history until every related cleanup/accounting obligation is resolved; terminal status, retry exhaustion and operator review supply no missing proof.

### Required multipart cleanup acceptance scenarios

These require isolated PostgreSQL and the actual selected S3/SDK/endpoint configuration, with controlled request pauses and faults. Documentation checks do not execute them or establish qualification.

| Scenario | Required outcome |
| --- | --- |
| Cancel/expire while parallel part PUTs are stalled before, during or after body transfer | No premature intent/session completion or quota credit; qualified settlement and subsequent reclamation cover every admitted request. |
| Abort returns success or NoSuchUpload while a prior request remains unresolved | Retain the unfinished intent and schedule L3 despite apparent absence; re-abort/verify after settlement as required by the qualified profile. |
| A still-valid URL is replayed or used concurrently after cancellation | The issued authorization remains covered; admission closure alone never proves settlement. |
| URL renewal/resume races with cancellation, expiry or historical abandonment | Parent/target serialization either records the permission before closure or denies it; cleanup sees its correct maximum expiry/revision, without closing a newer target. |
| Permission admission commits but response is lost; API pauses before signing/returning | Treat it as potentially issued; delayed execution cannot sign a fresh later expiry or escape the recorded scope. |
| There is an unknown issuance commit, missing writer history or untracked broad authorization | No speculative no-writer proof; preserve target/hold and block unqualified issuance until coverage is established. |
| A configured timeout elapses but a queued/stalled request or SDK retry can still commit | Reject that timeout as settlement evidence; keep cleanup pending. |
| Part verification is empty before settlement, paginated, partial, unavailable or inconsistent | Empty early/partial evidence cannot finish; require the profile's complete post-settlement verification and reclamation guarantee. |
| Initialization orphan has conclusively never had part permissions/writers | Use the qualified no-writer path for that exact ID; retain separate unresolved-create discovery and reclaim only its proven footprint. |
| Lease/proof/configuration changes during inspection, or cleaners compete | Stale completion fails; another owner reevaluates retained evidence and only the current fenced decision can finish once. |
| Intent/session/ledger commit rolls back or its response is lost | Primary resolution preserves one durable result; no premature success, lost work or duplicate quota credit. |
| Qualification is absent or service/SDK/bucket/endpoint configuration changes | Block new admission/init/permissions safely; existing unresolved cleanup remains scheduled and charged without speculative deletion. |

## Session cleanup completion contract

This contract addresses original finding **7** across D and L3. It defines logical persistence and completion rules for the proposed pipeline; it adds no running cleanup job, migration, public field, endpoint or status. The accepted cancellation/expiration target remains immutable while cleanup runs.

### Scope the aggregate to its owning session

Cleanup intents and retained initialization/discovery history must retain their owning upload-session identity as well as each exact immutable target and historical attempt identity. The session aggregate covers all required cleanup for that session, including abandoned initialization attempts from before its current multipart upload. Other sessions and active/referenced media are outside destructive cleanup eligibility. An eligible historical target can be cleaned while a newer attempt is active, without changing the newer attempt's lifecycle state.

`cleanup_pending` is a summary, not a work queue or evidence of storage absence. Pending intents and unresolved discovery retain their durable schedules and history. An empty set of unfinished known intents does not prove completion when an older create call can still reveal another UploadId. The existing initialization-discovery evidence requirements apply; neither elapsed time nor lifecycle configuration without conclusive evidence supplies missing proof.

### Claim cancellation before cleanup

R1 supports cancellation in INITIALIZING, INITIALIZING_RETRYABLE and UPLOADING. Authenticate current platform access, then serialize the claim on the parent with retries, recovery, identity saves and completion. Recheck the current attempt/version and eligible state under the lock; a stale selection cannot cancel an unchecked successor. Take quota first if accounting may change. An active initialization lease does not prevent cancellation, and a passed reservation deadline does not change an already accepted cancellation/expiration target.

In one transaction, enter CANCEL_PENDING with accepted target ABORTED, set `cleanup_pending=true`, invalidate initialization ownership, close target part admission and advance the proof revision. For initialization states, irreversibly abandon the current attempt; retain every older attempt, issuer/create outcome and discovery schedule. Persist deduplicated abort intents only for known eligible exact UploadIds, and discovery work for unresolved attempts even when none has a known ID. UPLOADING retains its canonical exact identity and normal abort intent. No database transaction spans storage calls.

Resolve an unknown claim commit on the primary before aborting or reporting cancellation success. Confirmed rollback permits a newly guarded retry; a newer state is honored. COMPLETING/UPLOADED reject cancellation; repeated pending/terminal requests return their existing result and preserve an accepted EXPIRE_PENDING target. If completion commits first, cancellation cannot delete its storage; if cancellation commits first, old initialization/completion writes lose their guards.

Late initialization responses append exact UploadIds to history and durably feed the existing discovery/cleanup paths. They cannot promote/reset CANCEL_PENDING, restore content links or bypass cleanup ownership. Known targets use D3; no-ID attempts use L3 discovery and its independent pending-session pass. A fully proven aggregate can later commit ABORTED, including when discovery conclusively settles without producing an abort target. Until then return the existing cancellation-accepted outcome. Keep quota holds until their separate release evidence is sufficient.

### Use one guarded completion rule

Both the synchronous D path and L3 use the same session-completion operation. A session is complete only when **every required exact-target intent is durably finished, every relevant historical discovery is conclusively settled, and no unresolved operation can introduce another cleanup target**. Intent completion still requires its operation-specific eligibility and absence evidence, including the [multipart settlement/reclamation gate](#multipart-cleanup-completion-contract) and the post-settlement inventory proof for a prefix. Uncertain evidence makes the aggregate incomplete.

Serialize child intent creation/completion, relevant discovery/late-observation updates and the final session check on the owning session before child rows. When a transaction might also change quota, take the platform quota lock first, then the session and children; never upgrade to quota after holding those locks. Transactions with no quota change retain their parent-first order. Check child identity/version/owner, database-time unexpired lease and operation-specific evidence where applicable. Historical discovery keeps its independent fence; these serialization locks grant no initialization or cleanup ownership. Never hold these transactions across storage calls.

The finalizer rereads current session state and the complete relevant intent/discovery set under that lock. It never relies on an earlier selection, an unchecked count or a stale snapshot. If complete, atomically change CANCEL_PENDING to ABORTED or EXPIRE_PENDING to EXPIRED and clear `cleanup_pending`. Otherwise preserve the accepted pending state and `cleanup_pending=true`. For an owner in another lifecycle state, update only its own cleanup summary when the full aggregate is confirmed; FAILED stays FAILED and an active/newer attempt's lifecycle is unchanged. Finishing one intent may commit while the session remains pending. The terminal finalizer requires the expected current pending state and accepted target; historical cleanup cannot reset the parent or republish media.

Resolve unknown intent/finalization commits by serialized primary reread before reporting completion or repeating state changes. A stale cleanup owner cannot finish from an earlier absence observation. Only a confirmed ABORTED commit permits the creator-facing “upload cancelled” result. After confirmed cancellation acceptance, remaining work or unresolved finalization retains “cancellation accepted.” Repeated requests return the accepted pending/terminal result without changing an expiration target or duplicating cleanup work.

### Revisit pending sessions independently of due intents

L3's scheduled pass also rechecks CANCEL_PENDING and EXPIRE_PENDING sessions through the same guarded operation, even when no unfinished intent is due. This lets settled discovery finish a session without requiring another abort or a new scheduler/service. The intent loop and discovery job keep their existing independent ownership; discovery writes its own history, and only the session finalizer performs the pending-to-terminal transition.

Outstanding storage/DB uncertainty keeps the session pending indefinitely with bounded work, durable backoff and operator visibility. Operator review, a retry cap, an empty listing or completion of only the current multipart abort cannot clear the aggregate. Prefix writer-settlement rules and local sandbox/workspace cleanup remain separate requirements.

### Required session-cleanup scenarios

These are future runtime acceptance requirements. Documentation checks do not execute storage or database races.

| Scenario | Required outcome |
| --- | --- |
| Current abort is the only required cleanup; settlement/reclamation proof and commit confirmed | Finish its exact intent, reach ABORTED or EXPIRED through the guarded aggregate check, and clear the flag atomically with that terminal update. |
| Current multipart is absent but its write-settlement proof or another session intent is unfinished/UNKNOWN | Finish only independently proven intents; retain CANCEL_PENDING/EXPIRE_PENDING and `cleanup_pending=true`. |
| All known intents finished but an abandoned initialization create/discovery is unresolved | Keep the aggregate pending; retain discovery and incorporate any late UploadId as exact cleanup work. |
| Discovery finally settles with no unfinished/due intent | L3's independent pending-session check commits the terminal outcome; no synthetic intent or extra abort is needed. |
| Intent creation or late discovery races with finalization | Parent serialization orders the transactions; unresolved discovery or newly required work prevents an incomplete session from becoming terminal. |
| Cleaners compete, a cleanup lease expires, or a stale observation arrives | Only a current fenced completion can finish an exact intent; no earlier selection or count permits clearing the session flag. |
| Intent/finalization commits but its response is lost | Primary resolution preserves the committed result; no speculative terminal response, duplicate state transition or loss of pending work. |
| Historical cleanup runs while a newer attempt is active, or media is FAILED | Historical records may progress under their own fences; the owner's summary clears only on complete aggregate proof, while active/newer lifecycle state and FAILED are preserved. |
| Cancellation is repeated while pending or after completion | Return the accepted state without duplicating work or changing an expiration target; report cancellation complete only after confirmed ABORTED. |
| Cancel INITIALIZING/INITIALIZING_RETRYABLE while CreateMultipartUpload is paused or its result unknown | Fence/abandon the current attempt and retain discovery without a fictional abort. A late ID becomes exact cleanup work, never a parent revival. |
| Cancellation races with retry B, K recovery, identity save or completion | Serialize and recheck the current identity/version. Only the winning eligible transition acts; completion first rejects cancellation, cancellation first blocks later initialization/completion. |
| Cancellation claim rolls back or acknowledgment is lost | Resolve on the primary; no destructive work or success from an unconfirmed claim. Repeated work remains deduplicated. |
| Prefix is empty but its writer-settlement proof is missing | Its intent and owning aggregate stay unfinished; the generic session gate cannot bypass L2's proof requirements. |

## Worker failure and delivery policy

This shared contract applies to G1–G3, H1–H4 and the worker-to-L1 handoff in the [original sequence](VIDEO_UPLOAD_LIFECYCLE.md). It reuses the existing job identity, ownership fence, attempt prefixes, outbox and recovery scheduler. These are proposed implementation requirements, not working endpoints or passing runtime tests.

### Classify failures before choosing an outcome

| Classification | Evidence and required handling |
| --- | --- |
| Retryable operational failure | Temporary source/storage/network failure, interrupted download, recoverable tool execution fault, or retryable database failure. Make safe bounded local retries; if necessary, atomically schedule a new processing attempt while authorized and below the shared limit. |
| Confirmed invalid media | Inspection of the complete source proves corruption, an unsupported format, or a configured media-limit violation. Commit permanent FAILED with a creator-safe media reason; retrying the same bytes will not help. |
| Permanent operational failure | A confirmed configuration, permission or executable problem that cannot succeed by repeating the same operation. Commit FAILED with an operational reason and operator review while authorized. Do not label it invalid media. |
| Confirmed processing-budget breach | Trusted runtime evidence establishes an enforced per-job processing/output limit was reached. Use permanent operational FAILED with a safe “processing limit exceeded” reason and operator visibility; create no retry event and reject without requeue after commit. A tool exit code or claimed cause alone is insufficient. |
| Confirmed lost ownership | Authoritative state establishes a different owner/version, an expired lease, or a terminal state. Stop this attempt; never change the newer attempt or schedule a competing retry. Confirm the durable continuation before ACK. |
| Unknown database outcome | Timeout, lost response or connection loss leaves a claim, renewal or transaction unresolved. Resolve on the primary within the bounded recovery window. Uncertainty alone permits neither ACK nor a new retry event or destructive cleanup. |

A nonzero ffprobe/FFmpeg exit is not enough to classify media as invalid. Verify whether the complete input was available and whether the failure came from the media, temporary disk, execution environment, or cancellation. Unclassified errors use bounded operational recovery and operator visibility, never a guessed invalid-media result.

| Boundary | Requirement |
| --- | --- |
| Claim | No downloads or processing without a confirmed claim. Resolve an uncertain claim using its job/attempt identity; resume that claim only if valid, rather than incrementing the count again. |
| Download, hash and inspection | Do not accept a partial-stream digest or inspect a failed download as proof of bad media. Restart interrupted downloads from the original source for local retry. Required checksum and source-metadata commits must be confirmed before dependent processing. |
| Transcode, artifacts and output verification | A failed prerequisite skips its dependent stages and enters H4. Retry only retryable tool faults, using clean restricted invocations; confirmed processing-budget breaches are permanent. Repeated storage PUTs use the same intended bytes and exact attempt target, then verify. Unknown inventory is not successful verification or proof of invalid source media. |
| Progress | Milestone/progress reporting is optional and coalescible. A reporting failure may be skipped while ownership remains valid; this never bypasses required writes or lease deadlines. |
| Finalization | Atomically save the active attempt prefix, output metadata and READY under the worker fence. Preserve candidate outputs until the transaction and ownership are resolved. |

### Ownership, deadlines and database resolution

Required writes check the expected job, attempt ID, version and owner, an unexpired lease using database time, and eligible state in the same transaction. Zero affected rows require a state check when the rejection reason is unclear; they are not a database-unavailable result or proof that another owner exists. All required G/H operations stop their stage on failure and enter H4 before any dependent step runs.

Local connection, operation and transaction retries use capped exponential backoff with jitter. Each retry must fit within the remaining operation budget, overall attempt deadline and conservative safe lease window. Set the local safe lease deadline from confirmed grants using monotonic time and a safety margin; an unknown renewal response grants no assumed extension. Renewal can extend the safe lease window but cannot extend the overall attempt deadline. No database transaction stays open during backoff, storage requests or media processing.

An unknown transaction is resolved by a serialized primary read that waits for the earlier transaction to finish before concluding it did not commit. Bound that wait too. Examine the job state, attempt/version, active prefix/metadata and any due retry event as applicable. If READY committed, return the durable completion disposition. If a required write rolled back and the same attempt remains authorized, retry it idempotently; finalization can reuse its verified outputs. If ownership changed or expired, stop. If resolution remains unavailable, stop and hand back the delivery. Do not retry the whole pipeline or create a second claim merely because a commit acknowledgment was lost.

Required writes include claim, checksum, source metadata, retry scheduling and terminal transitions. Same-attempt operation retries do not increment the total processing-attempt count. New successful claims do. H4 and L1 enforce the existing shared maximum; retry exhaustion records an operational reason and operator review rather than falsely blaming the source video.

### Settle each delivery once

One delivery coordinator owns ACK/NACK/reject for its channel and delivery tag. Renewal signals cancellation to that coordinator and the processing context; it never settles independently. Stop new tool/storage admission and perform bounded local shutdown before settling a claimed attempt; unconfirmed native termination follows the isolation contract's quarantine policy. A committed outcome wins over a concurrent renewal error once confirmed; otherwise unresolved ownership takes the safe handoff path. Database fencing does not cancel requests already issued to storage. Active or uncertain output prefixes must not be deleted based only on a local error.

| Confirmed durable condition | Delivery disposition |
| --- | --- |
| READY, including a resolved lost response | ACK. |
| Permanent invalid-media FAILED | ACK after the failure commit is confirmed. |
| RETRYING, next-attempt time and one retry outbox event committed together | ACK original delivery; F publishes the retry when due. |
| Terminal duplicate, another valid owner, a durable due retry event, or a confirmed expired PROCESSING attempt recoverable by L1 | ACK obsolete/duplicate delivery without changing that state. A not-due delivery is ACKed only after confirming an independent pending due outbox continuation; the delivery being ACKed cannot be its only continuation. |
| Owned attempt permanently fails operationally or exhausts the limit | Confirm FAILED with operational reason and operator review, then reject without requeue to the configured dead-letter route. |
| G1 detects exhaustion before a new claim | Retain its existing policy: confirm FAILED plus operator review, then ACK; no attempt or retry event is created. |
| Required outcome or ownership cannot be resolved within the bounded recovery window | Stop the attempt, preserve outputs, then individually `basic.nack(requeue=true, multiple=false)`. Never ACK based on an unknown outcome. |

NACK is a recovery handoff, not a new processing attempt or a delayed-job scheduler. While PostgreSQL is available, processing retries use the durable outbox and due time. Requeue only after the bounded local recovery/backoff window, avoiding immediate retry loops. If the channel is unavailable or settlement is lost, close/discard that channel and recover its consumer; unacknowledged deliveries are requeued by RabbitMQ. Never reuse an old delivery tag on a new channel. Duplicate delivery after an uncertain ACK/reject is safe through G1's authoritative state checks. Closing a shared channel affects all of its unacknowledged deliveries, so cancel its associated local attempts as part of that channel failure.

### Shared outages and parallel recovery

For sustained PostgreSQL unavailability, affected workers pause intake by cancelling their consumers. Previously delivered or in-flight messages still require bounded handling and explicit settlement; cancellation alone does not requeue them. Deliveries arriving while paused are handed back individually without claiming new work. Use individual NACKs for handoff on a healthy channel. Resume subscriptions only after primary health probes succeed, with backoff/jitter between failed probes. A database outage alone never establishes job ownership. Workers that can still reach PostgreSQL may continue independently under their own leases.

Prefetch remains equal to worker concurrency. The consumer acknowledgment timeout must exceed the maximum attempt duration plus bounded resolution, stop/handoff time and a margin. Broker redelivery limits are separate from the processing-attempt count; configure dead-letter handling and operator reporting so unresolved deliveries are observable instead of silently discarded.

A redelivery can arrive before the abandoned worker's lease expires. G1 keeps its existing duplicate ACK policy after confirming the active owner; L1 remains responsible if that owner stops. L1 waits for database-time expiry, rechecks current state, fences the old attempt, and commits one due retry event or durable exhaustion outcome. If PostgreSQL is down, neither a new worker nor L1 may claim work; both wait for recovery. A former owner cannot resume authorized writes after a newer version is established. L1 owns no broker delivery and never ACKs or rejects one.

Record operation, stage, job/attempt/version, failure classification, retry count, last confirmed lease, disposition and unresolved outcomes in internal diagnostics. Report sustained dependency outages, dead-letter jobs, exhaustion and prolonged unresolved recovery through the existing operator-review mechanism. Creator responses retain safe failure reasons.

Broker semantics: [RabbitMQ acknowledgments, requeueing and channel failure](https://www.rabbitmq.com/docs/confirms), and [consumer cancellation and dependency unavailability](https://www.rabbitmq.com/docs/consumers). The application policy above chooses when to use those mechanisms.

### Required worker failure scenarios

This table defines future runtime acceptance scenarios. Actor names and timings are illustrative; it does not claim runtime tests already exist.

| Scenario | Required durable state, delivery and ownership behavior |
| --- | --- |
| Claim fails before any write | No processing and no count increment. Bounded connection recovery, then explicit NACK if unresolved; pause intake for sustained outage. |
| Claim commits but response is lost | Resolve the same claim. Resume only with confirmed valid ownership; do not create a second attempt or count increment. Otherwise confirm continuation or NACK unresolved delivery. |
| Download times out or ends early | No partial checksum/invalid-media conclusion. Bounded full-download retry within the same attempt; then fenced RETRYING plus one event before ACK, or operational exhaustion before reject. |
| Complete source is demonstrably corrupt/unsupported | Confirm media FAILED before ACK. A failed failure-state write uses database resolution, not a speculative ACK. |
| Tool cannot start, host disk fills, or a tool is cancelled | Classify the operational cause or lost ownership. Permanent faults get FAILED plus review before reject; transient faults use bounded retry/outbox. A confirmed per-job quota breach follows the permanent processing-budget policy. Never continue dependent stages. |
| Checksum or source-metadata persistence fails | Block dependent processing; retry/resolve while authorized. Unknown outcome at deadline preserves state and explicitly NACKs. Optional progress may be skipped independently. |
| Output PUT or inventory lookup is unknown | Reconcile/retry the exact attempt target and intended bytes; no READY without verification. Failure schedules one durable retry or hands back unresolved delivery. Preserve uncertain outputs. |
| Finalization rolls back, same lease remains valid | Retry finalization with verified outputs in the same attempt; count unchanged. Confirm READY before ACK. |
| Finalization commits but response is lost, or transaction is still running | Serialized primary resolution establishes READY before ACK. Until resolved, preserve outputs; no duplicate retry event or cleanup. NACK if the bounded window expires. |
| Lease expires during database recovery; another worker takes over | Old attempt stops; all old-version writes fail. Confirm durable continuation before stale ACK, otherwise NACK. Only the later successful claim increments count. |
| Renewal cancellation races with successful finalization | Coordinator resolves durable state and settles once; READY ACK wins if committed. Renewal never independently NACKs the delivery. |
| Worker crashes after claim or before settlement; ACK is lost | RabbitMQ redelivery passes through G1. Terminal state ACKs; active owner prevents competing processing; L1 recovers confirmed expiry once. |
| Multiple workers select the same expired attempt | Conditional fencing permits one recovery transition and one due outbox event. Other workers reread/skip; no competing state change or count increment in L1. |
| Shared PostgreSQL outage | Pause affected intake; no claims or assumed renewals. Outstanding work stops by its safe deadline and is explicitly handed back. Probe with backoff/jitter; L1/outbox resume from durable state after recovery. |
| Attempt limit reached through repeated operational interruptions | G/H/L apply the same total count; persist operational FAILED and review without another retry. Worker-owned exhaustion rejects after commit; G1/L1 retain their documented dispositions. |

## Abandoned output cleanup contract

This contract addresses original finding **4** for `DELETE_ATTEMPT_PREFIX` in L2 and L3. It keeps the existing output uploads, credentials and attempt-specific prefixes. The cleanup intent may sweep abandoned objects while writes are unresolved, but an empty prefix alone never proves cleanup is complete. These are proposed persistence and worker requirements, not a new migration, public status or HTTP field.

### Establish eligibility and writer settlement separately

Deletion requires a confirmed, irreversibly abandoned attempt and an exact provider/bucket/prefix that is not referenced by active media. Serialize abandonment and eligibility checks with finalization on the primary. If a READY commit, active reference or ownership outcome is unknown, preserve the prefix; an old selection or a local error cannot authorize deletion. Once abandoned, the attempt cannot be revived or its prefix reused by a later attempt.

Final completion also requires two independently established facts:

1. **Writer closed:** the actual attempt writer has permanently disabled new write/retry admission, cancelled queued work and joined its write tasks, including SDK retries. No task may later issue another write for that attempt.
2. **Issued writes settled:** every previously issued storage write has a conclusive storage outcome. A successful complete PUT or a definitive pre-acceptance rejection can establish an individual outcome; a lost response, transport cancellation or timeout cannot. Finding the intended bytes during reconciliation does not prove that every earlier concurrent PUT has finished.

The writer may report closure during bounded shutdown after H succeeds or fails. Another worker or reconciler cannot infer it from lease expiry or a presumed process crash. A writer-closed report without settled-write evidence leaves settlement unknown. No fixed quiet period, elapsed SDK deadline, repeated empty scans, processing-attempt limit or broker disposition supplies the missing proof. This design introduces no unsupported provider-side completion deadline or attempt-scoped storage permissions.

Reports are append-only historical evidence tied to the exact attempt and original writer identity/version. They may arrive after ownership changes but cannot change the parent job, current owner, active prefix or READY state. Missing, conflicting or unconfirmed evidence remains unresolved and requires reconciliation; a later worker cannot assert that an earlier writer drained.

### Retain evidence and cleanup responsibility

| Logical record | Required information |
| --- | --- |
| Attempt history | Exact immutable provider/bucket/prefix/attempt identity; confirmed abandonment; original writer identity; separate writer-closed and issued-write-settlement evidence with provenance/revision. Preserve unresolved operations and late reports. |
| Prefix cleanup intent | Existing operation and exact target, cleanup lease/version, evidence revision used for a final scan, full scan outcome, last sweep/error, next check and operator-review state. Missing proof defaults to unresolved. |

These are logical requirements rather than mandated SQL names. Existing cleanup-intent deduplication and persistence-before-deletion rules remain. Retain the intent and necessary attempt history until completion can be proven; unresolved records must not expire through archival or a retry cap.

Closure reporting fits within the existing bounded stop/handoff budget. If tasks do not drain, storage outcomes stay ambiguous, or the evidence write cannot be confirmed, preserve that uncertainty for L2/L3. Do not wait indefinitely or change the existing ACK/NACK decision for the processing delivery. In particular, failure to save optional historical closure evidence cannot invalidate an already confirmed READY outcome; it only prevents proving later prefix cleanup complete.

### Sweep repeatedly and finish only after a final scan

An eligible cleanup owner can delete currently visible abandoned objects before writer settlement is known. Inspect per-object deletion results, retain failures and sweep again with capped backoff. Unknown eligibility stops deletion; unknown writer settlement permits an eligible sweep but prevents final completion. Neither path may touch a newer attempt or an active prefix.

For final completion, read confirmed closure/settlement evidence on the primary **before starting** a fresh inventory. Enumerate the complete exact prefix across every page, delete remaining objects and repeat until a complete inventory definitively proves absence under the selected provider's semantics. If versioning is enabled or suspended, include retained object versions and delete markers and delete their exact version IDs; an empty current-object listing is insufficient. Handle mixed deletion results, retention restrictions, access denial, invalid responses and unknown inventory as unresolved until positively reconciled. See [S3 version inventory](https://docs.aws.amazon.com/AmazonS3/latest/API/API_ListObjectVersions.html) and [per-object deletion results](https://docs.aws.amazon.com/AmazonS3/latest/API/API_DeleteObjects.html).

The final database transaction checks the current cleanup identity/version/owner and database-time unexpired lease, exact abandoned target, absence of active references, and the evidence revision used for the completed post-settlement scan. Only then finish the prefix intent and apply existing aggregate cleanup rules. Proof that arrives during or after an earlier empty scan requires a new scan; do not relabel the earlier observation as post-settlement. Resolve a lost completion acknowledgment on the primary before repeating state changes. No transaction remains open across storage work.

If objects remain, storage is unknown or proof is missing, retain the durable intent and periodic full-prefix reconciliation. This may remain pending indefinitely. Prolonged uncertainty or persistent permission/retention failures flags operator review while sweeps remain scheduled with bounded work and backoff; review or retry exhaustion does not silently close or suspend them. Record attempt, target, proof state/revision, last scan, next check and unresolved duration in internal diagnostics.

The existing lifecycle rule for incomplete multipart uploads does not clean up completed output objects. Add no broad expiration rule that could delete active media. Cleanup ownership loss, unknown commits or missing writer evidence never authorizes changing a newer job state.

### Required output-cleanup scenarios

These are future runtime acceptance scenarios; the documentation checks do not execute storage races.

| Scenario | Required outcome |
| --- | --- |
| An old PUT completes after deletion and an empty scan | Keep intent pending without settlement proof; a later sweep discovers and deletes the late object. Never record final completion from the earlier scan. |
| Old worker pauses before issuing a queued PUT, then resumes after fencing | No inferred closure. Retain old-attempt reconciliation; later writes cannot change the newer attempt or become active. |
| Graceful writer closure and all writes have conclusive outcomes | Save exact historical evidence, then run a fresh complete inventory. Finish only after verified absence and the fenced final database check. |
| SDK timeout, cancellation or presumed worker death | These do not establish storage settlement. Even repeated empty scans leave the intent scheduled and pending. |
| Writer closed but one write has an unknown outcome | Keep settlement unresolved; visible abandoned objects may be swept, but final completion is forbidden. |
| Closure evidence for attempt A arrives while B runs | Append evidence only to A. Reconcile A under its cleanup lease without changing B or its outputs. |
| Closure proof arrives during an empty scan | Start a new full scan after reading the proof. Do not finish using the pre-proof scan. |
| READY/finalization is unresolved or the prefix is actively referenced | Preserve objects; resolve authoritative state before deciding abandonment or deletion eligibility. |
| Two cleaners race or a cleanup lease expires | Only the current owner/version can finish. A stale scan cannot authorize an unguarded state update. |
| Final cleanup commit succeeds but its response is lost | Reread and preserve the committed outcome; repeat safely only after authoritative resolution. |
| Inventory is paginated/versioned, or deletion partly fails | Visit every page and relevant version/marker. Retain unresolved targets and errors; no completion from a current-only or partial listing. |
| Evidence persistence fails or uncertainty persists beyond review threshold | Leave proof unknown and cleanup scheduled, without blocking worker settlement indefinitely. Retain history and backoff sweeps; operator review does not imply completion. |

## Completion repair and manifest generations

This contract addresses original finding **5** in E3 and K3. It preserves part repair only when no earlier completion request can still succeed or be sent later. The manifest here is the ordered multipart-completion input, not an HLS playlist. These are proposed logical persistence requirements; they add no runtime implementation, migration, endpoint, public status or HTTP field.

### Keep manifest identity separate from ownership

| Logical record | Required identity and invariant |
| --- | --- |
| Manifest generation | Immutable generation ID/hash, ordered part numbers/ETags/checksums, expected size/metadata, and exact provider/bucket/key/S3 UploadId. Old generations and their manifests remain retained. |
| Completion ownership | Current owner, monotonic fencing version, database-time lease expiry, eligible upload state and existing review/deadline controls. Reclamation advances ownership while retaining the same generation and manifest. |
| Generation admission and repair | Open/closed completion-call admission, durable repair-pending state and closure revision. Closing a generation is irreversible; reclamation never reopens it or clears pending repair. |
| Call/dispatch history | Unique call identity, generation/hash and exact storage identity, original issuer/ownership version, confirmed admission, all possible dispatches/SDK retries, conclusive or unknown outcomes, issuer-closure evidence and revision/provenance. Preserve history across ownership versions and generations for the same multipart upload. |
| Reopening proof | Admission closure, complete history revision, settled non-successful calls and closed issuers, plus fresh final-object and exact multipart observations obtained after that proof. Bind the final guarded transition to this evidence. |

An initial completion claim binds the submitted manifest to its reserved generation before any storage calls. Reclaiming COMPLETING changes ownership, not that binding. A different submitted manifest remains a `409` conflict until a safe reopening commits. A matching manifest does not bypass closed admission or pending repair. Internal generation IDs and ownership versions are not new client request fields.

### Admit every potentially executable call

Persist a call intent atomically with checks for current owner/version, unexpired database-time lease, eligible COMPLETING state, matching generation and exact storage identity, open admission, deadline not reached and no review flag. No storage call follows an unconfirmed admission commit; resolve it on the primary before proceeding. A confirmed commit may be recovered as the same intent instead of creating another record that hides its earlier possibility of dispatch.

Track all SDK transport attempts under that admitted call, including retries whose responses were lost. Outside a pending repair, existing same-manifest completion recovery can admit another guarded call under the same generation. It cannot replace the manifest. Once repair closes admission, no new intent is admitted for that generation, even under a newer owner.

An intent committed before closure may still dispatch later: its original execution could be paused between admission and the storage request. Admission closure, database fencing and lease expiry do not cancel that possibility or an already-issued request. Keep every admitted call unresolved until its actual issuer has permanently stopped dispatch/retry work and all of its transport attempts are accounted for. Other owners cannot infer that an earlier issuer stopped from a timeout, presumed crash or an absent dispatch marker.

### Close admission, then prove reopening safe

When parts mismatch **or repair is already pending**, the current owner atomically closes generation admission, records repair pending and reads consistent call history on the primary. Serialize this transaction with call admission on the same completion record. If admission wins the race, its intent is included in the proof requirement; if closure wins, the new intent is rejected and cannot authorize storage work. Resolve unknown database commits before assuming either outcome. No database transaction spans storage calls or backoff.

| Historical condition after admission closure | Reopening authority |
| --- | --- |
| Consistently empty, complete admission history | No call could have been sent under the admission-before-dispatch rule. This permits pre-call repair after the fresh storage checks and final fence. Missing or unavailable history is not the same as a proven empty history. |
| Call conclusively never issued; actual issuer permanently closed | May contribute to proof if no queued dispatch or SDK retry can still run. An absent response or dispatch marker alone is insufficient. |
| Every transport attempt conclusively failed; actual issuer closed | May contribute to proof. Parse the full provider response; a final failed retry does not resolve an earlier timed-out request. |
| Any admitted call, sender, transport outcome or evidence record remains unknown | Keep COMPLETING, saved generation and repair pending. Do not accept a replacement manifest, submit another completion under the closed generation, or infer failure from elapsed time. |
| Any completion success is confirmed | Do not reopen that multipart upload. Preserve its manifest and use existing object verification/recovery. A missing or contradictory object observation is an inconsistency to reconcile/review, not proof of non-success. |

Use provider-documented no-effect failure semantics for a conclusively non-successful outcome. Parsing a response is necessary but not sufficient: a generic server error or transport exception does not supply that proof by itself. Preserve UNKNOWN when the provider contract cannot establish the outcome.

Late issuer/outcome reports are append-only historical evidence tied to the exact call, generation and storage identity. They cannot change the current owner, parent state, admission closure or active manifest. Missing, conflicting or incomplete evidence blocks reopening. Proof covers all earlier ownership versions and all relevant generations for the exact multipart upload, not just the current claim.

Only after every admitted call is proven never sent or conclusively non-successful, and all admitted issuers are closed, perform fresh storage checks. First read final-object attributes. If the object exists, keep COMPLETING and schedule the existing E2/K3 retained-manifest verification/recovery path on the next normal pass; no repair is advertised. If the lookup is UNKNOWN, preserve state and do not inspect multipart state. Only confirmed object absence permits checking that the exact multipart upload still exists. NoSuchUpload, absent/unknown multipart state or inconsistent history remains pending under the existing reconciliation/review policy.

The final reopening transaction requires current owner/version/generation, an unexpired database-time lease, eligible COMPLETING state, closed admission and repair pending, unchanged proof/history revision, fresh absent-object/live-multipart observations, no review flag and deadline not reached. Recheck these conditions together. If the fence or evidence changed, reread and preserve state instead of making an unguarded update.

On success, atomically change to UPLOADING, advance the manifest generation and ownership fence, release the owner/lease and clear active repair pending. Retain the old closed generation, manifests, calls and proof. Reserve the next generation without binding a replacement manifest; E1 binds and activates its admission only when a later completion claim saves the new manifest. The same manifest bytes may be submitted again under the new generation without reviving the old one.

A lost reopening acknowledgment must be resolved on the primary before reporting repair availability. Return the existing missing/invalid-parts response only after confirmed reopening; otherwise completion remains `202` pending. B/C can resume repair or issue new part URLs only after authoritative UPLOADING state is confirmed. Existing signed part URLs are not revoked by this rule, and storage requests already issued remain outside database fencing.

### Preserve pending repair and review behavior

Pending repair and closed admission survive ownership reclamation and later part observations. Even if parts now match the old manifest, E3/K3 must revisit the reopening gate rather than submit another call under the closed generation. Once the gate succeeds, the creator can repair/recheck parts and submit the replacement through the existing API.

Unknown outcomes remain COMPLETING with bounded reconciliation/backoff and the existing operator-review deadline; lease expiry, repeated absence checks or a quiet period never prove settlement. Reaching the deadline stops automatic completion submissions and reopening. Operator review does not waive proof or justify destructive cleanup; existing verified object recovery can still recover and clear the flag. No automatic fresh multipart upload, forced reupload, speculative deletion or false FAILED transition is introduced.

Record generation/hash, exact storage identity, ownership version, admission/repair state, call/SDK-attempt identity, issuer/outcome evidence, proof revision and blocked-reopen reason in internal diagnostics. Report unresolved senders, incomplete history, inconsistent success observations and prolonged pending repair through the existing operator-review mechanism. Creator responses retain existing safe shapes and statuses.

### Required completion-repair scenarios

These are future runtime acceptance scenarios. Document checks do not execute storage races.

| Scenario | Required outcome |
| --- | --- |
| Parts mismatch before any admitted call | Close admission and prove the history empty; fresh absent object plus live multipart and a valid final fence permit UPLOADING with a new generation. |
| Complete call definitively failed; every issuer and SDK attempt settled | Preserve repair: confirm fresh storage state and reopen atomically. Retain the old closed generation/history. |
| Admitted sender pauses before dispatch, then a new owner takes over | Keep the intent potentially executable until its original issuer is conclusively closed. Lease expiry/reclamation cannot authorize reopening. |
| Earlier call or its response is unknown | Retain COMPLETING, manifest and pending repair; no replacement manifest or new call under the closed generation. |
| Last SDK retry fails but an earlier request timed out | The earlier request remains unresolved; do not classify the whole call as conclusively non-successful. |
| Call admission races with repair closure | Admission first means a recorded call that must settle; closure first rejects admission before any storage call. |
| Claim is reclaimed or parts later match during pending repair | Ownership version changes but generation, closed admission and repair intent remain. Revisit the gate instead of resubmitting completion. |
| Old completion succeeds after its response was lost | Recover the object using its retained manifest and unique job/outbox path; never judge it against an unaccepted replacement. |
| Admission or historical-outcome commit is ambiguous | Resolve its authoritative outcome. Missing or unavailable history never becomes proof that no call was sent. |
| Reopening commits but acknowledgment is lost | Reread the generation and UPLOADING state before advertising repair. Do not advance generation twice or discard old history. |
| Lease expires, review is set or deadline passes during proof/storage checks | Final fence rejects automatic reopening; preserve COMPLETING and pending repair or honor a confirmed later state. |
| Object lookup is unknown, multipart is absent, or success evidence contradicts absence | No unsafe reopen or speculative cleanup. Keep existing reconciliation/review behavior and inspect multipart only after confirmed object absence. |
| New manifest or repair URL request arrives before the gate commits | Preserve existing conflict/current-state behavior: different manifest is 409, pending completion stays 202, and new repair URLs require confirmed UPLOADING. After reopening, bind the replacement to the new generation. |
| Stale issuer reports against an older owner/version or wrong identity | Accept only validated historical evidence for the exact retained call; never restore admission, replace a manifest or change newer ownership. |

## Isolated media execution contract

This contract addresses original finding **6**. It applies to video, audio and image processing when their handlers are enabled; the detailed A–L sequence remains the proposed **video** workflow. It introduces no running worker, audio/image workflow, Compose deployment, migration, public endpoint, request field or status. The Linux-container reference boundary below is required before a handler can process files; numeric budgets remain measured pre-deployment requirements rather than permissive defaults.

### Initial worker structure and deployment

Start with one worker application deployed on a Linux worker node with a container runtime. W and P in the diagrams identify responsibilities and a security boundary: W runs in the trusted application, and P represents the temporary tool containers that application supervises. The initial layout is:

```text
Worker deployment on a Linux node
|-- Worker application (W)
|   |-- Job orchestration: claim, renew, retry, finalize and settle
|   |-- Media runner: launch, supervise and stop restricted invocations
|   `-- Artifact handling: stage inputs, validate/seal outputs and upload
`-- Container runtime
    `-- Temporary ffprobe/FFmpeg invocations (P)
```

The media runner is an internal module called by job orchestration. It owns approved container launch, enforced profiles, deadlines, whole-invocation termination and independent runtime evidence. Artifact handling accepts results through the validation and sealing boundary below. These responsibilities fit within the same worker application; the diagram introduces no separate media-runner API or long-running P service. Runtime-control privileges stay with the trusted launcher, outside P.

Implement video processing first, with conservative concurrency, one approved pinned tool image and fixed probe/processing profiles. Each tool invocation gets its own clean restricted container. Select finite measured budgets and verify enforcement before enabling consumption; starting small preserves every isolation, shutdown and output-validation requirement below. Audio/image workflows and archive, DRM and moderation integrations remain later work under the shared policy.

Increase worker instances or concurrency only within the existing aggregate capacity and ownership rules. The internal runner boundary keeps container mechanics out of job orchestration as that implementation grows. This section defines the proposed starting structure; it adds no runtime deployment or processing implementation.

### Separate coordination from native media parsing

**W is the trusted worker coordinator.** It reserves execution capacity, claims/renews jobs, downloads complete bounded originals, hashes bytes, persists required state, validates bounded results, uploads accepted files and settles deliveries. **P is isolated media execution.** It runs ffprobe, FFmpeg or an approved future processor against local inputs. It has no database, broker, storage or worker-control credentials and makes no application state transitions.

Use disposable, clean container invocations associated with the attempt and stage; only one native invocation runs at a time per attempt. FFmpeg's internal threads remain explicitly bounded. A later invocation does not inherit mutable state from an earlier parser. It may receive only approved sealed read-only inputs; native output is accepted through the trusted collection boundary below. Every native parser/validator uses this boundary, including the first ffprobe and any later media inspection used to validate generated files. Hashing bytes in W does not decode them.

| Logical interface | Required contract |
| --- | --- |
| Execution input | Job/attempt/stage identity, server-generated immutable input reference and expected size/hash, approved profile/version and image digest, server-controlled arguments and expected output scope. Creator data cannot choose a command, runtime setting, mount or credential. |
| Tool payload | Bounded, untrusted probe JSON, logs or artifact files. Validate types, counts, lengths and configured media-policy ranges; retain only required metadata. Payload cannot establish ownership, successful termination or a limit-breach cause. |
| Runtime evidence | Independently obtained launcher/runtime identity, effective profile, start/stop state, termination/limit cause and bounded usage information. A child's JSON, stderr or exit code is not authoritative evidence that all processes stopped or a specific resource cap was hit. |
| Accepted output | A sealed inventory of validated regular files and required metadata, copied into trusted staging after native execution is confirmed stopped. Only W can upload this inventory and request fenced finalization. |

Before staging input, enforce its expected actual byte count and maximum size against a quota-backed private attempt workspace. Complete the download/hash and required checksum persistence before dependent inspection. Use a server-generated local filename, never the uploaded filename as a command/path component. Declared MIME, extension and database media-kind availability do not authorize a format or prove its contents safe.

### Hardened Linux-container reference profile

| Boundary | Mandatory setting or behavior |
| --- | --- |
| Identity and privileges | Non-root execution, dropped Linux capabilities, no privilege escalation, enforced syscall/security policy and isolated process/mount/IPC/network namespaces. No privileged mode, host namespaces, device/GPU passthrough or arbitrary image/runtime selection. |
| Filesystem | Minimal read-only root and read-only approved input; writable private quota-backed scratch/output only. No sensitive host filesystem, other attempts, worker home/configuration, runtime-control socket or broad shared volume. Approved job-file mounts are the sole workspace exception. |
| Secrets and descriptors | Explicit minimal environment and descriptor allowlists, closed stdin, no inherited application/cloud/DRM credentials or control-plane handles. Keep launcher privileges outside P and expose only approved execution profiles to it. |
| Network and formats | Deny networking at the runtime boundary independently of tool flags. Use explicit file-only protocols and approved input format/stream allowlists. No direct object-store URL, remote/nested resource fetch, user-supplied playlist/script/configuration or decoder-driven privilege expansion. Standard output/error collection does not enable a media pipe/network protocol. |
| Commands and toolchain | Direct argument-array execution without a shell. Fixed binary, image digest, approved options and output templates; validate any numeric policy parameters before constructing arguments. Use maintained pinned tool builds with an update/revalidation process. Tool output cannot inject subsequent flags, filenames or configuration. |
| Readiness | Verify the runtime actually supports and enforces every required isolation/quota setting before enabling consumption. A missing policy, unlimited/invalid budget or unsupported enforcement fails readiness. Never fall back to an unrestricted local process. |

These are requirements for the reference deployment, not claims that a container alone provides perfect isolation. Other runtimes must meet the same contract and be reviewed before use. See [Docker security controls](https://docs.docker.com/engine/security/) and [FFmpeg protocol allowlists](https://ffmpeg.org/ffmpeg-protocols.html).

### Enforce finite profiles and reserve capacity

Configure distinct probe and processing profiles per supported media kind. Each profile requires hard CPU and memory limits, disabled or explicitly bounded swap, process/thread and descriptor bounds, source/temp/output byte and inode/file-count quotas, metadata/log bounds, and real elapsed-time deadlines. No implicit unlimited values are accepted. A per-file size limit does not replace an aggregate filesystem quota, and periodic size monitoring does not replace enforcement.

| Media kind | Additional validated media-policy limits |
| --- | --- |
| Video | Duration, width/height and decoded-pixel workload, frame rate/frame count, allowed streams/codecs, and bounded rendition/artifact/segment counts. |
| Audio | Duration, stream/channel count, sample rate, allowed formats/codecs and bounded output variants. |
| Image | Dimensions, decoded pixels, frames/pages/animation workload and allowed formats; a small compressed input does not waive decoded-work limits. Image processor selection and upload workflow remain later work. |

Bound probe JSON before parsing it. Bound and drain stdout/stderr and runtime log sinks with capped buffers/rotation; oversized structured output fails validation and diagnostic text is truncated without blocking the supervisor. Do not store arbitrary media tags or raw file contents as diagnostics. Runtime CPU/memory/filesystem/process limits remain independent of tool-specific flags.

Reserve all required execution/staging capacity **before the database claim**. Across every worker on a node, admitted attempt reservations, retained/quarantined workspaces and coordinator/runtime headroom must fit allocatable CPU, RAM and storage. Prefetch/configured concurrency cannot exceed budgeted slots. Preserve sufficient coordinator capacity for lease renewal and cancellation. Capacity or sandbox unavailability pauses affected intake and uses existing bounded unclaimed-delivery handoff; no processing-attempt count is incremented before a successful claim. A runtime failure discovered after claiming is operational and follows H4 without an unsafe parser fallback.

### Watchdog, shutdown and permanent limit failures

Use a trusted external monotonic watchdog. Start stopping early enough to reserve termination/reaping time before the earliest stage deadline, overall attempt deadline or current safe lease cutoff. Only a confirmed renewal may extend the lease cutoff; neither child progress nor renewal extends the stage/overall attempt budget. FFmpeg's `-timelimit` measures CPU user time and is not the required wall-clock watchdog. See [FFmpeg timing options](https://ffmpeg.org/ffmpeg.html).

On cancellation, lease uncertainty or a deadline, stop admitting work, request termination and then force termination of the entire invocation/process tree within the bounded stop budget. Independently confirm all its native processes have stopped before collecting outputs or reusing that execution slot. A successful parent exit alone is insufficient. If stop cannot be confirmed, quarantine the slot/workspace, keep its resource reservation charged, pause the affected worker and escalate. Do not collect/publish its artifacts or claim it stopped; complete the trusted coordinator's bounded recovery/handoff using authoritative job state.

A trusted runtime-confirmed processing/output-budget breach is a **permanent operational outcome**, not evidence of corrupt media. H4 records a safe “processing limit exceeded” FAILED reason and operator visibility under the current fence, then rejects without requeue after confirmation. Schedule no processing retry for that durable failure. G1 duplicates and L1 recovery honor terminal FAILED. Preserve the cause during bounded database resolution; unknown persistence or lost ownership follows existing recovery and never authorizes an unguarded FAILED write or speculative ACK. This is a permanent-failure policy, not a claim of exactly-once execution when an outcome could not be durably recorded.

An unknown kill, host eviction, startup/enforcement fault or process error is not automatically a per-input budget breach. Use independently established cause and existing operational retry/review rules. A lease-cutoff cancellation follows ownership handling; do not mislabel it as a processing-limit violation. Confirmed media-format/duration/dimension policy violations retain the existing media-failure route. Unsafe generated artifacts use permanent operational failure/review; no retry may weaken the security profile.

### Validate and seal outputs before storage access

After trusted stop confirmation, inspect the output tree without following links or escaping its descriptor-relative root. Reject absolute/traversal paths, symlinks/hardlinks, FIFOs/devices/sockets and unexpected file names/types. Enforce total bytes, file count and the approved expected inventory. Copy accepted regular files into coordinator-only sealed staging; P must not retain write access to data W later uploads. Validate probe metadata and any text manifests with bounded parsers; any native verification runs in another restricted invocation.

Validate HLS references as canonical relative references to the accepted inventory. Reject external/scheme-relative URLs, absolute paths, traversal or unapproved resources; do not fetch references during validation. Resource/path/schema checks happen before upload, with existing storage inventory and final verification still required before READY. No file generated by P becomes an executable instruction or trusted runtime configuration.

Local workspace cleanup is separate from S3 cleanup. Release an input/scratch/staging workspace only after native processes and trusted readers/storage users have released it; retain uncertain local work for supervised reconciliation with bounded work and operator visibility. A reaped sandbox does not prove W's already-issued storage PUTs settled, finish a `DELETE_ATTEMPT_PREFIX` intent or waive the existing post-settlement cleanup proof. Never delete an active/uncertain workspace or reuse a quarantined slot because its processing delivery was settled.

Record attempt/stage, profile/image version, trusted runtime cause, bounded usage, stop state, slot/workspace disposition and safe failure reason in internal diagnostics. Creator responses use existing safe FAILED shapes, never raw parser output or credentials.

### Future handlers and integrations

Video, audio and image handlers share this execution contract; this update implements or specifies no separate audio/image upload workflow and selects no image processor. A new handler must supply its finite profile and readiness/acceptance checks before enabling processing.

ZIP/archive processing is unsupported now, including a ZIP renamed as a media file; do not extract it. Future archive work requires a separately reviewed bounded extractor, expanded-byte/file/nesting limits, traversal/link protection and independent validation of each extracted media item. Existing DOCUMENT/OTHER database kinds do not automatically enable archive processing or trust extracted files.

DRM packaging and moderation remain future explicit adapters. A local component parsing media needs an approved execution profile. Credential/key-bearing stages require separately scoped handling; external services require explicit trusted adapters, approved access, bounded requests/results and provider selection. Do not enable parser networking or inject application/DRM credentials as a shortcut. Add no DRM/moderation provider calls, gates or statuses in this update.

### Required isolated-execution scenarios

These are future runtime acceptance requirements; documentation checks do not exercise a deployed sandbox.

| Scenario | Required outcome |
| --- | --- |
| First ffprobe sees an uploaded source | Isolation, quotas and input completion/hash prerequisites are enforced before parsing; no unrestricted pre-inspection process. |
| Capacity/profile/enforcement is unavailable before claim | Pause intake and use bounded unclaimed handoff; no count increment, download/parse or fallback execution. |
| Source/arguments/MIME are attacker-controlled | Fixed server paths/options and explicit format checks prevent command/runtime selection; unsupported or renamed ZIP is not extracted. |
| Tool attempts network, secret, host or cross-attempt access | Runtime isolation denies it; no application/DRM credentials, host/runtime socket or other job workspace is exposed. |
| Probe metadata or stderr/log output grows excessively | Structured metadata is bounded and rejected if oversized; log sinks remain capped/drained without starving renewal. |
| CPU/time, RAM/swap, process/FD, disk/byte or inode/file cap is reached | Enforcement contains the job; an independently confirmed budget breach becomes permanent operational FAILED with safe limit reason, no retry event and rejection after durable confirmation. |
| Child reports success but a descendant still runs | No collection or READY based on the child's claim; trusted runtime reaps the entire invocation first. |
| Ownership/lease cutoff cancels processing | Watchdog stops the native invocation under the safe deadline; use H4 ownership handling, not a fabricated media/budget failure. |
| Native termination cannot be confirmed | Quarantine charged slot/workspace, pause affected worker and escalate; no artifact publication, destructive local cleanup or capacity reuse. |
| Output contains traversal, links, special files or external HLS references | Trusted collection rejects it before upload; no out-of-root read or unsafe reference is fetched. |
| Child tries to modify results during upload | Collection occurs only after stop, and sealed staging is inaccessible to P; upload only the validated inventory. |
| Concurrent jobs approach node capacity | Admission preserves aggregate reservations/headroom and bounded prefetch; one job cannot consume another's reserved workspace or renewal capacity. |
| Budget-failure database commit is unknown or response lost | Resolve under existing H4 policy; no speculative ACK, competing retry or stale FAILED write. A confirmed durable terminal result prevents G1/L1 retry. |
| Sandbox stopped but a coordinator storage PUT is unresolved | Keep local-reader and S3-write evidence separate; existing abandoned-prefix reconciliation cannot finish from native stop alone. |
| Future audio/image, archive, DRM or moderation adapter is proposed | Require the shared boundary and separately reviewed profile/integration contract; do not imply new workflows/providers are implemented or bypass caps. |

## Later audit: initialization, worker recovery, cleanup, completion repair and isolation

Finding 1 is addressed in this proposed documentation by the contract above, [A2–A5](a-initialize-upload.md#a2-reserve-or-reuse-an-initialization), [K's initialization claims](k-upload-reconciliation.md#claim-before-initialization-recovery), and [L3 historical discovery](l-processing-recovery-and-cleanup.md#discover-abandoned-initialization-uploads). The original sequence and generated master include the same rules.

Findings **2 and 3** are addressed together at the specification level by the [worker failure and delivery policy](#worker-failure-and-delivery-policy), G/H failure paths, and L1 handoff. Finding **4** is addressed by the [abandoned output cleanup contract](#abandoned-output-cleanup-contract), H's historical closure reporting and the L2/L3 completion gates. Finding **5** is addressed by the [completion repair and manifest-generation contract](#completion-repair-and-manifest-generations) and the shared E3/K3 reopening gate. Finding **6** is addressed by the [isolated media execution contract](#isolated-media-execution-contract) and the G/H coordinator/sandbox boundary. Finding **7** is addressed by the [session cleanup completion contract](#session-cleanup-completion-contract) and the shared D/L3 aggregate gate, including unresolved historical discovery. Finding **8** is addressed by the [draft and media association contract](#draft-and-media-association-contract), A0/reservation and J's current-association publication checks. All eight original findings are addressed at the specification level; the pipeline remains unimplemented and requires runtime validation. Preserve these original finding numbers. The four resolutions below refer to an earlier review.

## Open follow-up audit

These are separate from the eight original findings documented above. Selecting IDCloudHost managed storage does not resolve them or establish its behavior:

1. **[P1] Enforced part byte limits — control specified; S3 qualification pending:** the [shared contract](b-upload-parts.md#enforced-part-size-contract) defines exact full/final sizes and fail-closed admission/URL issuance. It remains open until real S3/SDK qualification proves the selected enforcement mechanism; no version or unverified header mechanism is selected here.
2. **[P2] Atomic platform quota — atomic quota contract specified; implementation and database acceptance tests pending:** the [shared contract](a-initialize-upload.md#platform-quota-contract) defines quota-first S+O reservation, idempotent accounting transfers, deferred processing and proof-based release across original/generated/retained data. Numeric limits and runtime tests remain pending; initialization expiry and missing multipart-settlement proof never grant quota credit.
3. **[P2] Initialization expiry — contract specified; implementation and database/storage race tests pending:** the [shared expiry contract](#initialization-reservation-expiry-contract) defines a fixed reservation deadline, fenced EXPIRE_PENDING retirement of initialization states, retained late UploadId discovery and proof-based cleanup/quota release. See [D2](d-cancel-or-expire.md#d2-claim-scheduled-expiration) and [K2](k-upload-reconciliation.md#k2-reconcile-initialization-without-a-known-uploadid). Finding 4's settlement contract now applies; S3 qualification remains pending.
4. **[P2] Multipart abort settlement — contract specified; S3 qualification and runtime tests pending:** the [shared contract](#multipart-cleanup-completion-contract) defines durable permission coverage/closure, qualified write settlement and post-settlement reclamation before exact intent/session completion or corresponding quota credit. D3/L3 retain pending work while uncertain. AWS abort semantics motivate the requirement but do not establish the selected IDCloudHost service's guarantees; direct-upload admission requires qualification.

## Review concerns and resolutions

| Concern | Resolution and detailed diagrams |
| --- | --- |
| 1. Completion stuck after a crash | Persist the manifest and completion-call intent; reclaim expired ownership and resume validated completion. [E1](e-complete-upload.md#e1-claim-completion), [K3](k-upload-reconciliation.md#k3-reconcile-stale-completion) |
| 2. Completion races with storage lookups | Recheck the final object after multipart disappearance; preserve ambiguous outcomes. After the reconciliation window, flag operator review and continue read-only checks without resubmitting completion. [E3](e-complete-upload.md#e3-discover-and-validate-parts), [K3](k-upload-reconciliation.md#k3-reconcile-stale-completion) |
| 3. Worker crashes bypass the retry limit | Enforce one maximum total attempt count in claiming, normal failure, and expired-lease recovery. Exhaustion creates durable FAILED and operator-review state without another retry. [G1](g-claim-and-inspect.md#g1-receive-and-claim), [H4](h-generate-outputs.md#h4-resolve-processing-failures), [L1](l-processing-recovery-and-cleanup.md#l1-recover-expired-processing-leases) |
| 4. Failed original deletion has no retry | Persist typed cleanup intents before storage mutation; retry exact multipart aborts, invalid-object deletions, and abandoned-prefix cleanup until absence is confirmed. [L3](l-processing-recovery-and-cleanup.md#l3-retry-pending-storage-cleanup) |

## Bounded audit R1–R4

The read-only audit used source commit `e82b3a0b92ac87a8dac72cc715359a50ef3a1ac1`. These findings are separate from the earlier audit numbering. Documentation checks do not establish runtime implementation or S3 qualification.

| Finding | Status |
| --- | --- |
| R1: cancellation during initialization | Contract specified in D1 and the shared cancellation claim; database/storage race tests remain implementation acceptance requirements. |
| R2: bounded resume error handling | C3/C4 specify bounded complete listing, authoritative-state rereads and safe 409/503 outcomes without replacement identities or lifecycle/quota mutations; runtime acceptance tests remain pending. |
| R3: canonical inspection prerequisite guards | Canonical G now branches explicitly before dependent checksum/probe/metadata work, matching G3; existing H4/quarantine policy is unchanged. |
| R4: original sequence text-size validation | Two-space nesting and sequence semicolon encoding preserve decoded statements; every lifecycle Mermaid block has strict text/encoding checks. All 47 blocks passed pinned-browser SVG rendering; see [verification](DIAGRAM_RENDER_CHECK.md). |

## Configuration still deferred

IDCloudHost managed Object Storage is selected; the account, service/region/endpoint identity, SDK version and bucket/CORS configuration remain deferred. The hosted-infrastructure decision does not choose instance sizes or deployment topology. Implementation must obtain provider documentation/support evidence and verify the service's multipart checksum algorithm and capabilities, browser fingerprint sample ranges and size, measured lease and renewal timings, reconciliation windows, the shared maximum total attempt count, retry and cleanup backoff, internal operator-review reporting, and RabbitMQ exchange, queue, and routing-key names. Worker operation/attempt/recovery budgets, safe lease margins, health-probe timing, acknowledgment timeout and broker redelivery/dead-letter policy must satisfy the relationships above. Also document provider-specific complete inventory/version deletion semantics, closure-evidence persistence, cleanup sweep budgets/backoff and the prolonged-uncertainty review threshold. Completion-call dispatch/SDK instrumentation and issuer-closure evidence must establish complete history; missing proof stays pending. None supplies a time-based substitute for missing write/call settlement proof. Isolated media handlers remain disabled until finite measured profiles, actual quota/security enforcement, image/tool versions, format allowlists, capacity headroom and watchdog/reaping budgets are supplied and validated; defaults do not imply production readiness. Member entitlement checks and HLS playback belong to the separate video-delivery lifecycle.
