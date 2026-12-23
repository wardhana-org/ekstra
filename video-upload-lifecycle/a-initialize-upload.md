# A. Initialize upload

[Index](README.md) · [Original section A](VIDEO_UPLOAD_LIFECYCLE.md) · Next: [B. Upload parts](b-upload-parts.md)

**Trigger:** `POST /platforms/{platformId}/uploads`, carrying filename, size, type, resume fingerprint inputs, and an idempotency key.

**Goal:** Reserve one application upload and create its exact S3 multipart upload. Follow A1 → A2 → A3 → A4; A5 handles an uncertain database save. This is proposed behavior, not an implemented endpoint.

All initialization writes use the [initialization fence](README.md#initialization-ownership-and-history): current attempt ID, version, owner, database-time unexpired lease, and eligible parent state. A rejected or uncertain write requires a primary reread; it cannot authorize storage mutation or a success response.

## A1. Authenticate and validate

```mermaid
flowchart TD
    Request["Initialization request"] --> Auth{"Authenticated and permitted<br/>owner or operator?"}
    Auth -->|No| Deny["Return 401 or 403"]
    Auth -->|Yes| Validate{"File type, size,<br/>and quota valid?"}
    Validate -->|No| Invalid["Return 413 or 422"]
    Validate -->|Yes| Reserve["Continue to A2"]
```

## A2. Reserve or reuse an initialization

```mermaid
flowchart TD
    Hash["Hash initialization request"] --> Reserve["Begin guarded reservation transaction<br/>Load by platform and idempotency key; compare request hash"]
    Reserve --> State{"Reservation result?"}
    State -->|Same key, different request| Conflict["Close transaction; return 409"]
    State -->|Existing usable or completed session| Existing["Close transaction; return existing upload and state"]
    State -->|Active initialization lease| Pending["Close transaction; return 202 initialization pending"]
    State -->|New or eligible retry| Claim["Keep transaction open with reserved IDs<br/>Continue to A3; no storage call yet"]
```

The key identifies the reservation; the request hash detects a conflicting reuse. A retry keeps the application upload and idempotency key but creates a new initialization attempt ID and object key. An expired lease permits a guarded claim; merely observing expiry does not grant ownership.

## A3. Create the storage upload

```mermaid
flowchart TD
    Attempt["Generate unique attempt ID and private object key"] --> Save["In reservation transaction: abandon prior attempt if present<br/>Insert new attempt; switch current pointer; increment version<br/>Assign owner and lease expiry; commit"]
    Save --> Confirm{"Claim commit confirmed?"}
    Confirm -->|No or unknown| Reread["Reread primary; no storage without confirmed ownership<br/>Return pending if ownership cannot be established"]
    Confirm -->|Yes| Create["S3 CreateMultipartUpload<br/>with configured checksum algorithm; no open DB transaction"]
    Create --> Result{"Storage result?"}
    Result -->|Retryable or unknown| Retry["Preserve attempt for reconciliation<br/>Init-fenced INITIALIZING_RETRYABLE and lease release<br/>Client retries with same key"]
    Result -->|Permanent failure| Failed["Init-fenced initialization FAILED<br/>Return terminal failure only after confirmed state write"]
    Result -->|Created| Exact["Receive exact S3 UploadId<br/>Continue to A4"]
```

Object key: `originals/{platformId}/{mediaId}/{initializationAttemptId}/source`. The transaction covers the reservation and attempt switch, not the storage call. Abandonment is irreversible; old attempt A can never become current again after retry B starts. If a failure-state update loses its fence, reread instead of changing or reporting B's outcome.

## A4. Save the exact storage identity

```mermaid
flowchart TD
    Save["Atomically save exact attempt and S3 UploadId<br/>Promote parent to UPLOADING under initialization fence"] --> Result{"Database result?"}
    Result -->|Commit confirmed| Ready["Return application upload ID, part size and expiry<br/>Continue to B"]
    Result -->|Fence rejected| History["Preserve exact late UploadId in attempt history<br/>Never promote or reset parent"]
    History --> Pending["Only durable abandonment permits an exact cleanup intent<br/>Never abort an attempt controlled by another owner<br/>Return 202; reconcile uncertain saves"]
    Result -->|Absent or ambiguous response| Recover["Continue to A5"]
```

Saving a late observation is not permission to change the current session. Observations preserve exact provider, bucket, key, attempt ID and UploadId without overwriting an existing canonical identity. Conflicting observations require reconciliation.

## A5. Resolve an uncertain database save

```mermaid
flowchart TD
    Read["Serialize primary reread of parent and attempt<br/>Resolve prior save transaction before considering abandonment"] --> Result{"Confirmed state?"}
    Result -->|Exact UploadId saved for current UPLOADING attempt| Ready["Return usable session, part size and expiry"]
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
