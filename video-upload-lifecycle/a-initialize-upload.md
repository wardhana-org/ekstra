# A. Initialize upload

[Index](README.md) · [Original section A](VIDEO_UPLOAD_LIFECYCLE.md) · Next: [B. Upload parts](b-upload-parts.md)

**Trigger:** Create/reuse an authorized VIDEO draft, then `POST /platforms/{platformId}/uploads`, carrying filename, size, type, resume fingerprint inputs, `contentId`, `expectedContentVersion`, and an upload idempotency key.

**Goal:** Establish the draft and its required PRIMARY association, reserve one application upload, then create its exact S3 multipart upload. For a new compose operation A0 establishes/reuses the draft; follow A1 → A2 → A3 → A4; A5 handles an uncertain database save. Matching initialization retries skip A0 and enter A1 with the original upload request, including after draft deletion. This is proposed behavior, not an implemented endpoint.

All initialization writes use the [initialization fence](README.md#initialization-ownership-and-history): current attempt ID, version, owner, database-time unexpired lease and reservation deadline, and eligible parent state. A rejected or uncertain write requires a primary reread; it cannot authorize storage mutation or a success response. The [expiry contract](README.md#initialization-reservation-expiry-contract) owns the fixed deadline and D2 retirement path. A's qualification gate covers both B's exact-size enforcement and the [multipart cleanup contract](README.md#multipart-cleanup-completion-contract); unavailable cleanup qualification also blocks new admission/init safely.

## A0. Create or reuse a video draft

**Implementation boundary:** A0 creation/reopening plus list and versioned
title/summary edits are implemented in the [draft-management slice](../docs/map/processes/manage-video-drafts.md).
The diagram below remains its behavioral contract. A1–A5, quota, media/PRIMARY
association and storage initialization are still proposed; a saved draft has no
video attachment until the later upload reservation transaction is implemented.

```mermaid
flowchart TD
    Compose["Creator starts or resumes composition"] --> Existing{"Authorized draft ID already available?"}
    Existing -->|Yes| Load["Reload current VIDEO DRAFT and content version"]
    Existing -->|No| Create["POST /platforms/{platformId}/content<br/>Authenticate platform editing permission; bind draft idempotency key/hash"]
    Create --> Result{"Confirmed creation/replay outcome?"}
    Result -->|New| Draft["Commit VIDEO DRAFT with valid initial title/slug<br/>Return content ID, status and version"]
    Result -->|Matching existing key| Replay["Return original identity/current state<br/>Never recreate a deleted draft"]
    Result -->|Different request with same key| Conflict["409; no new draft"]
    Result -->|Missing/deleted or unauthorized| Reject["404 or 401/403; stop"]
    Result -->|Unknown commit| Resolve["Resolve original operation on primary<br/>No duplicate draft or downstream upload while unresolved"]
    Resolve -->|Confirmed| Result
    Resolve -->|Still unresolved| Wait["Retain retryable/pending outcome; stop this path"]
    Load --> Ready["Use current editable draft/version for A1<br/>Existing non-DRAFT state cannot accept a new upload"]
    Draft --> Ready
    Replay --> Load
```

Follow the [draft and media association contract](README.md#draft-and-media-association-contract): create once per compose operation with “Untitled video” and a unique server-generated `video-{contentId}` slug, then edit final metadata/access settings separately. Creation alone grants no public access. Distinguish the draft's idempotency key from each upload's key. Retained deleted identity prevents a lost creation response from recreating a deleted draft.

## A1. Authenticate and validate

```mermaid
flowchart TD
    Request["Initialization request"] --> Auth{"Authenticated and permitted<br/>owner or operator?"}
    Auth -->|No| Deny["Return 401 or 403"]
    Auth -->|Yes| Validate{"File type and server-derived size plan valid?<br/>New-reservation quota and qualification are checked in A2"}
    Validate -->|No| Invalid["Return 413 or 422"]
    Validate -->|Yes| Reserve["Continue to A2"]
```

## A2. Reserve or reuse an initialization

```mermaid
flowchart TD
    Hash["Hash file inputs, contentId and original expectedContentVersion"] --> Reserve["Begin guarded reservation transaction<br/>Load by platform and upload idempotency key; compare request hash"]
    Reserve --> State{"Reservation result?"}
    State -->|Same key, different request| Conflict["Close transaction; return 409"]
    State -->|Existing unexpired usable or completed session| Existing["Close transaction; return original IDs and current upload state<br/>No reattachment or repeated content-version increment"]
    State -->|Expired or already pending/terminal reservation| Expired["Close transaction; return original IDs/current unavailable or accepted outcome<br/>No new attempt; due eligible sessions go to D2"]
    State -->|Unexpired reservation with active initialization lease| Pending["Close transaction; return 202 initialization pending"]
    State -->|New reservation| Draft["Require qualified S3, configured finite lifetime and original/output budgets<br/>Lock platform quota before content; recheck idempotency, platform, permission, VIDEO/DRAFT and version<br/>Reserve S plus bounded O; keep transaction open for atomic reservation in A3"]
    Draft -->|Checks pass| Claim["Continue to A3 with reserved IDs<br/>No storage call yet"]
    Draft -->|Rejected| Reject["Rollback; 401/403, 404, 409 or quota 413/422<br/>No new media/upload/association or storage operation"]
    Draft -->|Qualification/accounting unavailable or unknown| Disabled["503 upload temporarily unavailable<br/>No new charge/media/upload/PRIMARY or storage initialization; preserve existing state"]
    State -->|Eligible initialization retry of existing reservation| Qualified{"Reservation unexpired, exact-size configuration qualified and original quota hold valid?"}
    Qualified -->|No or unknown| Disabled
    Qualified -->|Yes| Retry["Retain original media/upload, immutable size plan and historical content identity<br/>Continue A3 under init fence; do not change associations"]
```

The key identifies the reservation; the request hash includes `contentId` and the original `expectedContentVersion` to detect conflicting reuse. Reauthorize platform access on replay, then resolve the existing reservation before testing a new attachment precondition. A matching replay cannot restore an old PRIMARY after replacement/removal or draft deletion. Its recorded resulting content version is historical; reload the draft before a new edit. Existing reservations are not charged quota again on replay.

An initialization retry keeps the application media/upload and idempotency key but creates a new initialization attempt ID and object key. It never reattaches media, increments content version or requires the old draft/version to remain editable. Reserved uploads can continue after detachment/deletion under existing platform permissions, upload fences and the original fixed deadline. An expired ownership lease permits a guarded claim only while the reservation is unexpired; merely observing lease expiry does not grant ownership. An expired reservation goes to D2 and cannot be revived with its old idempotency key.

The [enforced part-size contract](b-upload-parts.md#enforced-part-size-contract) owns immutable S/P and exact part lengths. The [platform quota contract](#platform-quota-contract) below owns shared capacity: a new reservation atomically holds S plus bounded output budget O before any storage call. Resolve/recheck idempotency under the quota lock so matching retries never reserve twice. Validate a supported positive/overflow-safe plan and configured budget before reservation; qualification/accounting uncertainty returns safe 503 with no new upload side effects. A0's existing draft is preserved. Read-only matching replays can still return original IDs/current state without issuing new permissions.

## A3. Create the storage upload

```mermaid
flowchart TD
    Attempt["Generate unique attempt ID and private object key"] --> Save["New reservation: commit fixed DB-time expires_at, quota ledger/counters for S+O, immutable S/P, media/upload and required PRIMARY<br/>Replace prior PRIMARY and increment content version once<br/>New/retry: check deadline; abandon prior init attempt if present; insert/switch attempt<br/>Increment init version, assign owner/lease and commit without extending expires_at"]
    Save --> Confirm{"Claim commit confirmed?"}
    Confirm -->|No or unknown| Reread["Reread primary; no storage without confirmed ownership<br/>Return pending if ownership cannot be established"]
    Confirm -->|Yes| Eligible{"Current ownership/state/deadline confirmed?"}
    Eligible -->|No or unknown| Stop["Reread primary; no initialization dispatch<br/>Overdue eligible reservation goes to D2; return current state"]
    Eligible -->|Yes| Qualified{"Current S3 size/cleanup configuration still qualified?"}
    Qualified -->|No or unknown| Disabled["503; preserve committed reservation under existing fences<br/>Issue no S3 initialization call"]
    Qualified -->|Yes| Create["S3 CreateMultipartUpload<br/>with configured checksum algorithm; no open DB transaction"]
    Create --> Result{"Storage result?"}
    Result -->|Retryable or unknown| Retry["Preserve attempt for reconciliation<br/>Init-fenced INITIALIZING_RETRYABLE and lease release<br/>Client retries with same key"]
    Result -->|Permanent failure| Failed["Init-fenced initialization FAILED<br/>Return terminal failure only after confirmed state write"]
    Result -->|Created| Exact["Receive exact S3 UploadId<br/>Continue to A4"]
```

Object key: `originals/{platformId}/{mediaId}/{initializationAttemptId}/source`. A new reservation commits the quota ledger/counters, content/media/upload/PRIMARY creation and content-version advancement atomically; any rejected check, role/uniqueness failure or transaction rollback restores the prior quota and draft. Initialization retries reuse existing holds and change only upload/attempt state. No transaction spans storage. Return the confirmed media/upload identities and the reservation's resulting content version; matching retries do not advertise that historical version as the editor's current one.

Persist the absolute reservation `expires_at` in that first transaction before storage, using a configured finite lifetime and database time. Missing lifetime configuration fails new admission safely with 503. Keep it unchanged on retry/recovery and return the same expiry in A4/A5; never compute a fresh deadline when S3 finally responds. Retain create admission/issuer and SDK-send history for every possible dispatch/retry so expiry discovery can establish closure; ambiguity remains unresolved. If the deadline elapses before dispatch/save, stop new initialization and let D2 retire the reservation. Previously admitted/issued calls remain possible and their late exact identities must be preserved even after the initialization fence fails.

Once reservation commits, a storage initialization failure leaves the same media attached with its recoverable/failed outcome; it does not restore the previous PRIMARY or roll back an unrelated later content edit. The old media remains private platform inventory. Abandonment is irreversible; old attempt A can never become current again after retry B starts. If a failure-state update loses its fence, reread instead of changing or reporting B's outcome.

## A4. Save the exact storage identity

```mermaid
flowchart TD
    Save["Atomically save exact attempt and S3 UploadId<br/>Promote parent to UPLOADING under initialization fence"] --> Result{"Database result?"}
    Result -->|Commit confirmed| Ready["Return upload/media IDs, reservation content version, part size and expiry<br/>Continue to B; reload current draft before another edit"]
    Result -->|Fence rejected| History["Preserve exact late UploadId in attempt history<br/>Never promote or reset parent"]
    History --> Pending["Only durable abandonment permits an exact cleanup intent<br/>Never abort an attempt controlled by another owner<br/>Reread and return current pending/unavailable state; no revival"]
    Result -->|Absent or ambiguous response| Recover["Continue to A5"]
```

Saving a late observation is not permission to change the current session. Observations preserve exact provider, bucket, key, attempt ID and UploadId without overwriting an existing canonical identity. Conflicting observations require reconciliation.

[D1 cancellation](d-cancel-or-expire.md#d1-claim-a-creator-cancellation) can fence/abandon initialization before an UploadId is known. A late A3/A4 result then feeds historical discovery/exact cleanup without changing CANCEL_PENDING; it cannot return a usable session or restart initialization. A matching idempotency replay returns the current accepted outcome.

## A5. Resolve an uncertain database save

```mermaid
flowchart TD
    Read["Serialize primary reread of parent and attempt<br/>Resolve prior save transaction before considering abandonment"] --> Result{"Confirmed state?"}
    Result -->|Exact UploadId saved for current unexpired UPLOADING attempt| Ready["Return original upload/media IDs and reservation content version<br/>Return usable session, part size and unchanged expiry; never reattach"]
    Result -->|Obsolete, overdue, pending/terminal or another active owner| History["Preserve exact observation in history<br/>Cleanup only after confirmed abandonment<br/>No parent overwrite or active-attempt abort; return current state, route due eligible session to D2"]
    Result -->|UploadId absent and init fence valid| Intent["Atomically abandon attempt, set parent retryable<br/>and persist deduplicated exact ABORT_MULTIPART intent"]
    Intent --> Confirm{"Abandonment and intent commit confirmed?"}
    Confirm -->|No or unknown| Preserve["Preserve storage; reread; return 202 pending"]
    Confirm -->|Yes| Abort["Claim cleanup intent and reconfirm abandoned eligibility<br/>Abort exact S3 UploadId; inspect result"]
    Abort --> Outcome{"Qualified multipart settlement and post-settlement reclamation confirmed?"}
    Outcome -->|Yes| Retry["Finish intent under cleanup lease<br/>Client retries same key; never reset parent"]
    Outcome -->|No or unknown, even if UploadId absent| Cleanup["Retain intent for L3<br/>Client retries same key; never reset parent"]
    Result -->|Unavailable or unresolved ownership| Preserve
```

A plain unlocked read that sees no UploadId is insufficient: the original save could still be committing. Resolve that transaction through serialization on the primary, then perform the guarded abandonment and intent creation together. No storage abort follows an unconfirmed database outcome. Cleanup completion only changes the historical intent, even if a newer attempt has since started.

A5 uses the same full multipart gate as D3/L3, including post-settlement abort/verification when required by the qualified profile. Its no-permission/no-writer shortcut requires conclusive durable coverage, not just absence of a currently visible UploadId. Irreversible abandonment closes part admission for this exact historical attempt and advances its proof revision; it never closes a newer attempt's permissions.

Scheduled recovery of the current attempt is in [K1 and K2](k-upload-reconciliation.md). Discovery and cleanup of already abandoned attempts is in [L3](l-processing-recovery-and-cleanup.md#discover-abandoned-initialization-uploads).

## Platform quota contract

This is the proposed shared contract for follow-up finding **2**. Atomic quota admission is specified; implementation and PostgreSQL acceptance tests remain pending. It adds no migration, running quota service, quota-management API or public processing status. Findings 1 and 4 still require S3 qualification against their size/cleanup contracts; finding 3 has an [expiry contract](README.md#initialization-reservation-expiry-contract). Documented controls do not establish runtime behavior.

### Count stored payloads and persistent reservations

Quota counts original and generated object payload bytes, retained media, retained object versions and cleanup-pending data. Each stored object/version is charged once to its owning platform, independent of the number of content associations. Worker scratch files and S3's internal metadata/redundancy overhead are infrastructure capacity concerns outside this logical quota. A shared bucket's aggregate quota or an API-process mutex cannot replace platform-wide admission in PostgreSQL.

| Logical record | Required information and invariant |
| --- | --- |
| Platform quota account | Platform identity, configured allowance Q, accounted usage U, outstanding reservations R and accounting health/revision. Use bounded integer bytes; normal admission requires nonnegative balances and `U + R <= Q`. |
| Durable charge/reservation ledger | Stable platform/upload/media identity; original or output-budget purpose; exact target/version, write/attempt identity where applicable; allocated/used/held/released amounts and guarded state/version. Counter deltas and matching ledger transitions commit together. Deduplicate original upload admission by its durable idempotency identity. |
| Admission budget | Immutable admitted original S and finite server-selected output allowance O with processing-profile version. O bounds the first attempt's supported storage footprint, including permitted retry/version amplification. Numeric Q/O limits remain configuration, never an implicit unlimited default. |

U represents verified stored payloads, including retained/cleanup-pending versions. R holds unused future capacity and sufficient capacity for written but unresolved/unfinalized data and possible late writes. A byte is represented by its used charge or its hold, not both. Unknown outcomes cannot create free capacity. Ledger targets remain immutable even after a draft is deleted or an attempt is replaced.

For example, with Q = 1 GB and no existing commitments, two admissions each needing 700 MB in total S+O cannot both succeed. The first committed reservation leaves 300 MB; the second is denied. The values illustrate admission accounting and do not select production limits.

### Reserve once under a platform-wide lock

Authenticate first; read-only idempotency replays may return existing state without changing quota. Every transaction that might change balances or their ledger must lock the platform quota row **before** content, media, upload/job, cleanup-parent or ledger-child locks. Recheck the idempotency identity under that lock before creating a new charge. Then follow the existing content/media/parent-before-child order and ownership fences. Never acquire quota as a late lock upgrade after those records are held. Different platforms use different quota rows.

For a new reservation, validate the configured size/profile and current draft preconditions, require `S + O <= Q - U - R`, and atomically increase R and create its ledger entries with media/upload/PRIMARY and the next content version. The profile/allowance is server-controlled; the upload request gains no client-selected quota field. Insufficient quota uses the existing 413/422 quota-validation response. Failure or rollback commits none of these changes and issues no storage initialization. Commit before any storage or tool operation; the short quota lock is not held during file transfer.

Missing configuration, unknown accounting, unavailable quota records or detected counter/ledger drift fail new admission safely with 503. Preserve existing charges and report drift for review; never clamp a negative balance, silently reconstruct free quota from an empty listing or grant an overdraft. Resolve an uncertain admission commit on the primary before another reserve/init call. Matching retries, lease renewal, resume and new content references do not create another original charge or reuse capacity already held by another attempt.

### Transfer accounting with upload and processing state

After verified original completion, E5/K3 atomically transfer the original's admitted S from its existing reservation into U with UPLOADED/QUEUED, the unique job and outbox. O remains reserved for processing. Resolve an unknown commit as one workflow/ledger transition; never repeat only its counter delta.

G1 allocates available output budget to an exact attempt in the same quota-first transaction as a successful job claim/count increment. Reusing unallocated O does not increase platform R again. A prior attempt's held/uncertain capacity is not available to its successor. If a new attempt needs additional capacity, atomically reserve it first. Initial retries retain the original S/P/O identity; profile growth or larger output footprints need an explicit extra reservation before spending them.

When an otherwise eligible QUEUED/RETRYING job lacks allocatable quota, G1 creates no processing attempt and increments no attempt count. Release unused host admission, retain that job state, and atomically set a future due time with one deduplicated outbox continuation. ACK the current delivery only after that independent continuation commits. Unknown persistence uses existing bounded primary resolution and NACK/handoff; unavailable accounting never grants a budget. Use bounded delay/backoff and report prolonged quota waits; no new public status, scheduler or queue is introduced.

Before each storage write, the trusted coordinator requires sufficient capacity assigned to its exact footprint. Retained versions and potentially additional copies from SDK retries count too: extra version/target footprint must be reserved before dispatch. An opaque retry path that can exceed its allowance is not enabled until its maximum footprint is budgeted. A same-key application replay is not another upload, while a real additional stored version is another charge. Reconcile unknown writes without spending a different attempt's hold.

H finalization atomically transfers verified output bytes from the allocated reservation into U with READY and active-prefix metadata. Retain the remaining hold for any unresolved footprint; release only the provably unused amount under the release rules below. A verified current inventory or READY alone does not settle every issued storage write. Permanent failure or retry keeps known stored bytes and unresolved holds charged while existing retirement/cleanup proceeds. These accounting transactions retain current worker identity/version/owner, eligible state and DB-time lease checks.

### Release only capacity that can no longer be consumed

Use quota-first, fenced, idempotent ledger transitions alongside confirmed cleanup/accounting updates. A releasable target must be conclusively absent, or its capacity conclusively never written/unallocated, with all authority and possible late writes that could consume it closed. Check immutable target/version/attempt identity, current cleanup ownership and proof revision where applicable. Update the ledger and the correct U/R delta together exactly once; stale owners and repeated cleanup observations grant no credit.

Unallocated future allowance may be released only after a fenced end to future processing and proof that no attempt owns it. Used targets and assigned writer holds need their operation-specific absence/settlement evidence. Partial release is allowed only for independently proven entries; unresolved entries retain their full necessary holds. READY, FAILED, ABORTED, EXPIRED, a finished cleanup intent or an empty inventory is not sufficient by itself.

Retained media remains charged after detachment/replacement or draft deletion; another draft's reference creates no extra copy or charge. This contract adds no media-deletion command, automatic retention expiry or broad storage deletion. Follow-up finding 4's [multipart proof gate](README.md#multipart-cleanup-completion-contract) is specified but still needs S3 qualification/runtime validation: do not infer quota credit from an abort/NoSuchUpload observation or the session's terminal status. D2's initialization expiry retires admission and schedules discovery/cleanup; it never silently expires quota. Pending or terminal reservations retain every necessary unresolved hold under the release rules above.

L3's existing scheduled work also rechecks pending ledger-release candidates independently of unfinished intents or pending session states, so a late proof can release a hold after the parent becomes terminal. Bound work/backoff, preserve necessary history and report prolonged holds. This is reconciliation within existing scheduled work, not another service. Record Q/U/R, quota denials, outstanding-hold age, deferred jobs, drift and unresolved deltas through existing diagnostics/operator review. PostgreSQL/S3 observations remain outside long-held transactions; apply only confirmed evidence under the final guards.

### Required quota acceptance scenarios

These are future PostgreSQL-backed API/worker tests with isolated fixtures, plus storage integration where release evidence matters. Documentation checks do not execute them.

| Scenario | Required result |
| --- | --- |
| Two API instances admit 700 MB S+O each against 1 GB on different drafts | Exactly one complete admission; the other is denied, with no extra charge, association or storage call. |
| Uploads belong to different platforms | Each account admits independently; no global application mutex or cross-platform balance. |
| Draft/role/uniqueness check fails or reservation transaction rolls back | Restore both prior quota and draft; commit no partial media/upload/PRIMARY or ledger entry. |
| Admission response is lost, the original transaction is still resolving, or the key is replayed | Resolve/reuse one original reservation; never charge again or restore a removed attachment. |
| Original/output state transitions commit or their responses are lost | U/R transfer and ledger/workflow commit together once; total commitments are conserved except proven releases or explicit added capacity. |
| Media is retained, reused or referenced by two drafts | Count each stored object/version once; detachment/deletion does not release it. |
| Retry follows an uncertain previous attempt or needs more output/version footprint | Do not spend the prior hold; reserve additional capacity before claim/write or durably defer without attempt-count increment. |
| Quota deferral commits, is redelivered, or its commit is unknown | One pending due continuation; ACK only after durable confirmation, otherwise existing resolution/handoff. |
| Cleanup is confirmed, repeated, stale or races with a late writer report | Credit independently proven entries once; stale/unknown evidence never frees quota. |
| Current inventory is empty or READY/ABORTED is confirmed while write settlement is unknown | Retain the required hold and schedule reconciliation; no credit from parent status alone. |
| Retained versions or SDK retries can create additional payload copies | Count/reserve each possible footprint before dispatch and keep versions charged until their qualified deletion. |
| Configuration is missing or counters/ledger disagree | Block new admission, preserve charges and emit review diagnostics; no implicit unlimited quota or negative counter repair. |
