# K. Scheduled upload reconciliation

[Index](README.md) · Watches: [A](a-initialize-upload.md), [E](e-complete-upload.md)

**Trigger:** Scheduled recovery. K1 and K2 recover the current initialization attempt; K3 inspects stale COMPLETING sessions and review-flagged sessions due for read-only checks. This is proposed behavior. Abandoned historical attempts use [L3 discovery](l-processing-recovery-and-cleanup.md#discover-abandoned-initialization-uploads), not current-session recovery.

### Claim before initialization recovery

```mermaid
flowchart TD
    Find["Select current INITIALIZING or INITIALIZING_RETRYABLE attempts<br/>with expired or released leases"] --> Claim["Atomically claim expected current attempt in eligible parent state<br/>Require expired or released lease using database time<br/>Increment init version; assign owner and expiry"]
    Claim --> Result{"Claim commit confirmed?"}
    Result -->|No or unknown| Skip["Skip storage work; reread unknown claims"]
    Result -->|Yes| Known{"Exact S3 UploadId stored?"}
    Known -->|Yes| K1["Continue K1 with claim and exact identity"]
    Known -->|No| K2["Continue K2 with claim and exact key"]
```

Selection is only a hint. A creator retry can replace the selected attempt before the claim, or another reconciler can claim it first. Only one conditional transaction can acquire the current ownership version. Exclude active leases and UPLOADING or later states. If a lease expires during inspection, renew under the same fence or stop; a storage result does not extend ownership.

Every K1/K2 parent update, retry marker and lease release requires the [initialization fence](README.md#initialization-ownership-and-history). Zero affected rows means ownership was lost; an unknown commit requires a serialized primary reread before acting. Never fall back to an update by upload ID alone.

## K1. Recover initialization with a known S3 UploadId

```mermaid
flowchart TD
    Claim["Confirmed initialization claim with exact stored identity"] --> Inspect["Inspect exact UploadId"]
    Inspect --> Result{"Storage result?"}
    Result -->|Exists| Recover["Init-fenced recovery to UPLOADING<br/>Confirm commit before treating session as usable"]
    Result -->|Definitively absent| Retry["Init-fenced INITIALIZING_RETRYABLE and lease release"]
    Result -->|Unknown| Preserve["Preserve state; do not abort<br/>Init-fenced retry scheduling and lease release"]
```

## K2. Reconcile initialization without a known UploadId

```mermaid
flowchart TD
    Claim["Confirmed initialization claim; no stored UploadId"] --> List["List all multipart pages; filter exact attempt-specific key"]
    List --> Result{"Storage result?"}
    Result -->|Absent| Retry["Init-fenced INITIALIZING_RETRYABLE and lease release<br/>Preserve history for late create results"]
    Result -->|Unknown| Preserve["Preserve state; do not delete<br/>Init-fenced retry scheduling and lease release"]
    Result -->|Orphan UploadIds found| Intent["Under init fence, recheck canonical UploadId still absent<br/>Atomically abandon attempt, set parent retryable<br/>and persist deduplicated exact ABORT_MULTIPART intents"]
    Intent --> Confirm{"Abandonment and intents commit confirmed?"}
    Confirm -->|No or unknown| Stop["No abort; reread claim, identity and intent"]
    Confirm -->|Yes| Abort["For each intent: claim cleanup lease, confirm abandonment<br/>Abort and inspect exact UploadId"]
    Abort --> Record["Finish intent only after confirmed absence<br/>Retain unresolved intents for L3 under cleanup lease<br/>Never reset parent after cleanup"]
```

Never choose an UploadId and associate it using the object key alone. A late initializer observation must not overwrite a canonical identity; the transaction must serialize with identity saves and recheck absence before abandonment. Durable cleanup intents survive a failed abort, an unknown storage response, or a process crash. Once abandonment is confirmed, exact cleanup can continue independently of retry B; it cannot update B's parent state. A momentarily empty listing does not prove an older CreateMultipartUpload call cannot finish later: retain abandoned-attempt discovery in L3.

## K3. Reconcile stale completion

### Acquire ownership and apply the review policy

```mermaid
flowchart TD
    Find["Find stale or review-flagged COMPLETING sessions"] --> Claim["Acquire expired completion lease using database time<br/>Increment version; load manifest, storage identity, call intents and deadline"]
    Claim --> State{"Recovery result?"}
    State -->|Another active owner or claim lost| Skip["Skip without mutating storage"]
    State -->|Manifest missing| Missing["Preserve COMPLETING; flag internal inconsistency for review<br/>Do not complete or delete without verification inputs"]
    State -->|Claim acquired| Deadline["If window elapsed, durably flag operator review<br/>Stop automatic completion submissions"]
    Deadline --> Read["Read final object attributes"]
    Read --> Lookup{"Lookup and verification?"}
    Lookup -->|Found and valid| Recover["Fenced recovery: UPLOADED, unique job and outbox<br/>Clear review flag"]
    Lookup -->|Found and invalid| Cleanup["Atomically mark FAILED and persist exact DELETE_OBJECT intent<br/>Attempt deletion; L3 retries until absence confirmed"]
    Lookup -->|Lookup or verification unknown| Wait["Keep COMPLETING; schedule non-destructive recheck"]
    Lookup -->|Definitively absent| Policy{"Operator-review flag set?"}
    Policy -->|Yes| Review["Keep COMPLETING, objects and review flag<br/>Continue read-only checks; never resubmit completion"]
    Policy -->|No| Resume["Inspect exact multipart upload and all part pages<br/>Continue recovery below"]
```

### Resume the saved manifest or resolve disappearance

```mermaid
flowchart TD
    Inspect["Inspect multipart upload"] --> Result{"Multipart result?"}
    Result -->|Unknown| Wait["Preserve COMPLETING; schedule read-only recheck"]
    Result -->|Absent| Recheck["Recheck final object after multipart disappearance"]
    Result -->|Exists| Validate{"Uploaded parts match saved manifest?"}
    Validate -->|No| Reopen["Fenced return to UPLOADING with creator-safe error<br/>Release claim; new manifest requires new version"]
    Validate -->|Yes| Intent["Persist validated manifest and completion-call intent<br/>Guard owner, version, unexpired lease, deadline not reached and no review flag"]
    Intent --> Guard{"Guarded intent confirmed?"}
    Guard -->|No or unknown| Stop["Do not issue completion; reread guarded state"]
    Guard -->|Yes| Complete["CompleteMultipartUpload with saved manifest and exact UploadId<br/>Parse body and record call outcome"]
    Complete --> Attributes["Read final object attributes"]
    Recheck --> Verify{"Object lookup and verification?"}
    Attributes --> Verify
    Verify -->|Found and valid| Recover["Fenced recovery of UPLOADED, unique job and outbox<br/>Clear review flag"]
    Verify -->|Found and invalid| Cleanup["Atomically mark FAILED and persist DELETE_OBJECT intent<br/>Attempt deletion; L3 retries unresolved cleanup"]
    Verify -->|Absent or unknown| Pending["Preserve COMPLETING and unresolved call intents<br/>Earlier completion may still be in flight<br/>Reconcile again; next deadline check can flag review"]
```

All recovery commits, reopening, review updates, and cleanup-intent creation require the current completion version and owner. Failed or uncertain commits are reread and retried idempotently. Database fencing cannot cancel a storage request already issued by an older owner. Review is an internal flag; creator status remains COMPLETING and completion requests return 202 while pending. A later verified object can recover and clear the flag.

This resolves concerns 1, 2, and the original-deletion portion of concern 4. [E](e-complete-upload.md) documents the same protocol for creator requests.
