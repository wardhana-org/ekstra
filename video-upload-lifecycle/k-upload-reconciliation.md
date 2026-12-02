# K. Scheduled upload reconciliation

[Index](README.md) · Watches: [A. Initialization](a-initialize-upload.md), [E. Completion](e-complete-upload.md)

**Trigger:** A scheduled recovery run. K1 and K2 handle expired initialization leases; K3 independently handles stale `COMPLETING` sessions. Active initialization leases are never cleanup candidates.

## K1. Recover initialization with a known S3 UploadId

```mermaid
flowchart TD
    Find["Find initialization reservations<br/>whose leases expired"] --> Known{"Exact S3 UploadId stored?"}
    Known -->|No| Other["Continue to K2"]
    Known -->|Yes| Inspect["Inspect exact S3 UploadId"]
    Inspect --> Result{"Storage result?"}
    Result -->|VERIFIED_EXISTS| Recover["Recover session and mark UPLOADING"]
    Result -->|CONFIRMED_NOT_FOUND| Retry["Mark INITIALIZING_RETRYABLE"]
    Result -->|UNKNOWN| Preserve["Preserve recoverable state<br/>Do not abort; retry reconciliation later"]
```

## K2. Reconcile initialization without a known UploadId

```mermaid
flowchart TD
    List["List multipart sessions for<br/>the attempt-specific object key"] --> Result{"Storage result?"}
    Result -->|CONFIRMED_NOT_FOUND| Retry["Mark INITIALIZING_RETRYABLE"]
    Result -->|UNKNOWN| Preserve["Preserve state; retry later<br/>Do not infer absence or delete"]
    Result -->|VERIFIED_EXISTS with orphan UploadIds| Orphans["For each unassociated UploadId:<br/>abort that exact upload, then inspect it"]
    Orphans --> Record["Mark INITIALIZING_RETRYABLE<br/>Retain cleanup pending as needed"]
```

Never select an UploadId and associate it with the application session using the object key alone. Exact orphan inspection can return confirmed absence, verified existence, or an unknown result; unresolved cleanup remains pending.

## K3. Reconcile stale completion

```mermaid
flowchart TD
    Find["Find stale COMPLETING sessions"] --> Read["Read final object attributes"]
    Read --> Result{"Storage result?"}
    Result -->|FOUND| Verify{"Size, metadata,<br/>and provider checksum valid?"}
    Verify -->|VALID| Recover["Recover UPLOADED, job, and outbox"]
    Verify -->|INVALID| Delete["Delete positively identified invalid object<br/>Mark FAILED; retain cleanup pending as needed"]
    Verify -->|UNKNOWN| Wait["Keep COMPLETING<br/>Retry reconciliation"]
    Result -->|CONFIRMED_NOT_FOUND| Inspect["Inspect exact multipart UploadId"]
    Inspect --> Multipart{"Multipart result?"}
    Multipart -->|VERIFIED_EXISTS| Keep["Keep recoverable completion state"]
    Multipart -->|CONFIRMED_NOT_FOUND| Fail["Mark FAILED for investigation"]
    Multipart -->|UNKNOWN| Wait
    Result -->|UNKNOWN| Unknown["Keep COMPLETING; retry later<br/>Do not inspect multipart state or delete"]
```

This is the existing recovery behavior, including the following unresolved review concerns:

1. **No explicit resumption:** “Keep recoverable completion state” has no next action to reacquire ownership and complete the multipart upload. A crash before the completion call can leave this branch waiting. The completion manifest and reclaim rules also need definition in E1.
2. **Absence race:** “Mark FAILED” follows two separate lookups. Completion can finish between them. A final-object recheck and resolution of an in-flight completion are not shown.
3. **Cleanup coverage (review concern 4):** The invalid-object branch can set cleanup pending after a failed or uncertain deletion. L3 only retries cancellation/expiration multipart aborts; it does not retry deletion of this completed original object.

These notes locate the concerns; the diagrams do not silently add the proposed fixes.
