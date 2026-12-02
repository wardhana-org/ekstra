# A. Initialize upload

[Index](README.md) · [Original section A](VIDEO_UPLOAD_LIFECYCLE.md) · Next: [B. Upload parts](b-upload-parts.md)

**Trigger:** `POST /platforms/{platformId}/uploads`, carrying filename, size, type, resume fingerprint inputs, and an idempotency key.

**Goal:** Reserve one application upload and create its exact S3 multipart upload. Follow A1 → A2 → A3 → A4; A5 handles an uncertain database save.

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
    Hash["Hash initialization request"] --> Reserve["Reserve or load by platform and idempotency key<br/>Compare stored request hash"]
    Reserve --> State{"Reservation result?"}
    State -->|Same key, different request| Conflict["Return 409"]
    State -->|Existing usable or completed session| Existing["Return existing upload and state"]
    State -->|Active initialization lease| Pending["Return 202 initialization pending"]
    State -->|New or retryable claim acquired| Claim["Media ID, upload ID, and lease<br/>Continue to A3"]
```

The key identifies the reservation; the request hash detects a conflicting reuse of that key. A retry keeps the idempotency key but creates a new initialization attempt ID and object key.

## A3. Create the storage upload

```mermaid
flowchart TD
    Attempt["Generate unique initialization attempt ID"] --> Key["Build attempt-specific private object key"]
    Key --> Save["Record attempt ID and key under lease"]
    Save --> Create["S3 CreateMultipartUpload<br/>with configured checksum algorithm"]
    Create --> Result{"Storage result?"}
    Result -->|Retryable or unknown| Retry["Preserve attempt for reconciliation<br/>Mark INITIALIZING_RETRYABLE and release lease<br/>Client retries with same key"]
    Result -->|Permanent failure| Failed["Mark initialization FAILED<br/>Return terminal failure"]
    Result -->|Created| Exact["Receive exact S3 UploadId<br/>Continue to A4"]
```

Object key: `originals/{platformId}/{mediaId}/{initializationAttemptId}/source`.

## A4. Save the exact storage identity

```mermaid
flowchart TD
    Save["Save exact attempt ID, key, and S3 UploadId<br/>Mark UPLOADING"] --> Result{"Database confirms save?"}
    Result -->|Yes| Ready["Return application upload ID,<br/>part size, and expiry<br/>Continue to B"]
    Result -->|Absent or ambiguous response| Recover["Continue to A5"]
```

## A5. Resolve an uncertain database save

```mermaid
flowchart TD
    Read["Reread reservation by upload and attempt ID"] --> Result{"Database result?"}
    Result -->|Exact S3 UploadId recorded| Ready["Return UPLOADING session,<br/>part size, and expiry"]
    Result -->|Confirms UploadId not recorded| Intent["Persist deduplicated ABORT_MULTIPART intent for exact target"]
    Intent --> Abort["Abort that exact S3 UploadId only after intent confirmed"]
    Abort --> Outcome{"Abort definitively confirmed?"}
    Outcome -->|Yes| Retry["Mark INITIALIZING_RETRYABLE and finish confirmed cleanup intent<br/>Release lease; client retries same key"]
    Outcome -->|Unknown| Cleanup["Mark INITIALIZING_RETRYABLE<br/>Retain durable cleanup intent for L3; client retries same key"]
    Result -->|Database unavailable| Preserve["Preserve storage upload; do not abort<br/>Best-effort reconciliation flag<br/>Return 202 initialization pending"]
```

Scheduled recovery for initialization attempts is in [K1 and K2](k-upload-reconciliation.md).
