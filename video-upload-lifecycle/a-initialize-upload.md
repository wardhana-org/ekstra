# A. Initialize upload

[Index](README.md) · [Original section A](VIDEO_UPLOAD_LIFECYCLE.md) · Next: [B. Upload parts](b-upload-parts.md)

**Trigger:** Create/reuse an authorized VIDEO draft, then `POST /platforms/{platformId}/uploads`, carrying filename, size, type, resume fingerprint inputs, `contentId`, `expectedContentVersion`, and an upload idempotency key.

**Goal:** Establish the draft and its required PRIMARY association, reserve one application upload, then create its exact S3 multipart upload. For a new compose operation A0 establishes/reuses the draft; follow A1 → A2 → A3 → A4; A5 handles an uncertain database save. Matching initialization retries skip A0 and enter A1 with the original upload request, including after draft deletion. This is proposed behavior, not an implemented endpoint.

All initialization writes use the [initialization fence](README.md#initialization-ownership-and-history): current attempt ID, version, owner, database-time unexpired lease, and eligible parent state. A rejected or uncertain write requires a primary reread; it cannot authorize storage mutation or a success response.

## A0. Create or reuse a video draft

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
    State -->|Existing usable or completed session| Existing["Close transaction; return original IDs and current upload state<br/>No reattachment or repeated content-version increment"]
    State -->|Active initialization lease| Pending["Close transaction; return 202 initialization pending"]
    State -->|New reservation| Draft["Require qualified exact-size MinIO configuration<br/>Lock content; check platform, editing permission, VIDEO/DRAFT and expected version<br/>Check quota/size plan; keep transaction open for atomic reservation in A3"]
    Draft -->|Checks pass| Claim["Continue to A3 with reserved IDs<br/>No storage call yet"]
    Draft -->|Rejected| Reject["Rollback; 401/403, 404, 409 or quota 413/422<br/>No new media/upload/association or storage operation"]
    Draft -->|Qualification unavailable or unknown| Disabled["503 upload temporarily unavailable<br/>No new media/upload/PRIMARY or storage initialization; preserve existing state"]
    State -->|Eligible initialization retry of existing reservation| Qualified{"Current MinIO/SDK exact-size configuration qualified?"}
    Qualified -->|No or unknown| Disabled
    Qualified -->|Yes| Retry["Retain original media/upload, immutable size plan and historical content identity<br/>Continue A3 under init fence; do not change associations"]
```

The key identifies the reservation; the request hash includes `contentId` and the original `expectedContentVersion` to detect conflicting reuse. Reauthorize platform access on replay, then resolve the existing reservation before testing a new attachment precondition. A matching replay cannot restore an old PRIMARY after replacement/removal or draft deletion. Its recorded resulting content version is historical; reload the draft before a new edit. Existing reservations are not charged quota again on replay.

An initialization retry keeps the application media/upload and idempotency key but creates a new initialization attempt ID and object key. It never reattaches media, increments content version or requires the old draft/version to remain editable. Reserved uploads can continue after detachment/deletion under existing platform permissions and upload fences. An expired lease permits a guarded claim; merely observing expiry does not grant ownership.

The [enforced part-size contract](b-upload-parts.md#enforced-part-size-contract) owns the immutable admitted size S, server-selected part size P and derived exact part lengths. Validate a supported positive/overflow-safe plan before a new reservation, and persist S/P with that reservation. Enforce the MinIO qualification prerequisite before new media/upload/PRIMARY creation or initialization retry; missing/unverified configuration returns safe 503. A0's existing draft is preserved. Read-only matching replays can still return original IDs/current state without issuing new permissions. This does not add platform-wide atomic quota accounting; follow-up finding 2 remains open.

## A3. Create the storage upload

```mermaid
flowchart TD
    Attempt["Generate unique attempt ID and private object key"] --> Save["New reservation: persist immutable S/P with media/upload and required PRIMARY under draft lock<br/>Replace prior PRIMARY and increment content version once<br/>New/retry: abandon prior init attempt if present; insert/switch attempt<br/>Increment init version, assign owner/lease and commit"]
    Save --> Confirm{"Claim commit confirmed?"}
    Confirm -->|No or unknown| Reread["Reread primary; no storage without confirmed ownership<br/>Return pending if ownership cannot be established"]
    Confirm -->|Yes| Qualified{"Current exact-size configuration still qualified?"}
    Qualified -->|No or unknown| Disabled["503; preserve committed reservation under existing fences<br/>Issue no MinIO initialization call"]
    Qualified -->|Yes| Create["MinIO CreateMultipartUpload<br/>with configured checksum algorithm; no open DB transaction"]
    Create --> Result{"Storage result?"}
    Result -->|Retryable or unknown| Retry["Preserve attempt for reconciliation<br/>Init-fenced INITIALIZING_RETRYABLE and lease release<br/>Client retries with same key"]
    Result -->|Permanent failure| Failed["Init-fenced initialization FAILED<br/>Return terminal failure only after confirmed state write"]
    Result -->|Created| Exact["Receive exact S3 UploadId<br/>Continue to A4"]
```

Object key: `originals/{platformId}/{mediaId}/{initializationAttemptId}/source`. For a new reservation, content/media/upload/PRIMARY creation and content-version advancement are atomic; its guarded transaction is rolled back on a role/uniqueness failure. Initialization retries change only upload/attempt state. No transaction spans storage. Return the confirmed media/upload identities and the reservation's resulting content version; matching retries do not advertise that historical version as the editor's current one.

Once reservation commits, a storage initialization failure leaves the same media attached with its recoverable/failed outcome; it does not restore the previous PRIMARY or roll back an unrelated later content edit. The old media remains private platform inventory. Abandonment is irreversible; old attempt A can never become current again after retry B starts. If a failure-state update loses its fence, reread instead of changing or reporting B's outcome.

## A4. Save the exact storage identity

```mermaid
flowchart TD
    Save["Atomically save exact attempt and S3 UploadId<br/>Promote parent to UPLOADING under initialization fence"] --> Result{"Database result?"}
    Result -->|Commit confirmed| Ready["Return upload/media IDs, reservation content version, part size and expiry<br/>Continue to B; reload current draft before another edit"]
    Result -->|Fence rejected| History["Preserve exact late UploadId in attempt history<br/>Never promote or reset parent"]
    History --> Pending["Only durable abandonment permits an exact cleanup intent<br/>Never abort an attempt controlled by another owner<br/>Return 202; reconcile uncertain saves"]
    Result -->|Absent or ambiguous response| Recover["Continue to A5"]
```

Saving a late observation is not permission to change the current session. Observations preserve exact provider, bucket, key, attempt ID and UploadId without overwriting an existing canonical identity. Conflicting observations require reconciliation.

## A5. Resolve an uncertain database save

```mermaid
flowchart TD
    Read["Serialize primary reread of parent and attempt<br/>Resolve prior save transaction before considering abandonment"] --> Result{"Confirmed state?"}
    Result -->|Exact UploadId saved for current UPLOADING attempt| Ready["Return original upload/media IDs and reservation content version<br/>Return usable session, part size and expiry; never reattach"]
    Result -->|Obsolete attempt or another active owner| History["Preserve exact observation in history<br/>Cleanup only after confirmed abandonment<br/>No parent overwrite or active-attempt abort; return 202"]
    Result -->|UploadId absent and init fence valid| Intent["Atomically abandon attempt, set parent retryable<br/>and persist deduplicated exact ABORT_MULTIPART intent"]
    Intent --> Confirm{"Abandonment and intent commit confirmed?"}
    Confirm -->|No or unknown| Preserve["Preserve storage; reread; return 202 pending"]
    Confirm -->|Yes| Abort["Claim cleanup intent and reconfirm abandoned eligibility<br/>Abort exact S3 UploadId; inspect result"]
    Abort --> Outcome{"Absence confirmed?"}
    Outcome -->|Yes| Retry["Finish intent under cleanup lease<br/>Client retries same key; never reset parent"]
    Outcome -->|No or unknown| Cleanup["Retain intent for L3<br/>Client retries same key; never reset parent"]
    Result -->|Unavailable or unresolved ownership| Preserve
```

A plain unlocked read that sees no UploadId is insufficient: the original save could still be committing. Resolve that transaction through serialization on the primary, then perform the guarded abandonment and intent creation together. No storage abort follows an unconfirmed database outcome. Cleanup completion only changes the historical intent, even if a newer attempt has since started.

Scheduled recovery of the current attempt is in [K1 and K2](k-upload-reconciliation.md). Discovery and cleanup of already abandoned attempts is in [L3](l-processing-recovery-and-cleanup.md#discover-abandoned-initialization-uploads).
