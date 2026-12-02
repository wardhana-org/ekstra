# E. Complete, recover, and verify an upload

[Index](README.md) · Previous: [B](b-upload-parts.md) · Next: [F](f-dispatch-job.md) · Recovery: [K3](k-upload-reconciliation.md#k3-reconcile-stale-completion)

**Trigger:** POST /uploads/{uploadId}/complete with ordered part numbers, opaque ETags, and checksums. E and K use the same completion protocol and fenced database transitions. Storage requests already issued can continue after the database lease expires.

## E1. Claim completion

```mermaid
flowchart TD
    Request["Authenticate and authorize creator<br/>Validate submitted manifest syntax"] --> Claim["Acquire lease or reclaim expired COMPLETING lease using database time<br/>Save manifest, hash, owner, version, expiry and reconciliation deadline"]
    Claim --> Result{"Claim result?"}
    Result -->|Already uploaded or processing| Existing["Return existing media ID and status"]
    Result -->|Aborted, expired or failed| Reject["Cannot complete"]
    Result -->|Conflicting active manifest| Conflict["409 completion manifest conflict"]
    Result -->|Another active owner| Pending["202 completion pending"]
    Result -->|Review flag or deadline reached| Review["Keep COMPLETING and flag operator review<br/>Stop automatic completion calls; preserve objects<br/>Return 202"]
    Result -->|Acquired| Context["Load saved manifest and exact storage identity<br/>Continue E2"]
```

The manifest is immutable within a completion version: ordered part numbers, ETags, checksums, expected size and metadata, provider, bucket, key, and exact S3 UploadId. Reclamation increments the version and uses the saved manifest. A different manifest is permitted only after missing parts reopen UPLOADING, under a new version. Every state write requires the current completion owner and version.

## E2. Check for an already completed object

```mermaid
flowchart TD
    Read["Read final object attributes"] --> Result{"Lookup and manifest verification?"}
    Result -->|Found and valid| Commit["Recover through E5"]
    Result -->|Found and invalid| Failed["Atomically mark FAILED and persist exact DELETE_OBJECT intent<br/>Attempt deletion only after durable intent is confirmed<br/>Finish intent only after confirmed absence; otherwise L3 retries"]
    Result -->|Definitively absent| Parts["Continue E3"]
    Result -->|Lookup or verification unknown| Wait["Keep COMPLETING; schedule reconciliation<br/>Do not delete or inspect multipart state after unknown object lookup<br/>Return 202"]
```

## E3. Discover and validate parts

```mermaid
flowchart TD
    List["Read ListParts pages until finished, absent, or inconclusive"] --> Result{"Multipart result?"}
    Result -->|Unknown| Wait["Keep COMPLETING; schedule reconciliation; return 202"]
    Result -->|Absent| Recheck["Recheck final object after multipart disappearance"]
    Recheck --> Verify{"Object lookup and verification?"}
    Verify -->|Found and valid| Commit["Recover through E5"]
    Verify -->|Found and invalid| Cleanup["Mark FAILED with durable DELETE_OBJECT intent<br/>Attempt exact deletion; L3 retries unresolved cleanup"]
    Verify -->|Absent or unknown| Preserve["Preserve COMPLETING and unresolved call intents<br/>Earlier completion may still be in flight<br/>Return 202; K handles deadline and operator review"]
    Result -->|Exists| Valid{"Parts match saved manifest?"}
    Valid -->|No| Reopen["Fenced return to UPLOADING and release claim<br/>Permit new manifest only in new completion version<br/>Report missing or invalid parts"]
    Valid -->|Yes| Complete["Continue E4"]
```

Two absence observations at different times are not proof of failed completion. The final-object recheck also applies when a storage API reports NoSuchUpload. No automatic failure or destructive cleanup follows an unresolved completion outcome.

## E4. Complete the multipart upload in storage

```mermaid
flowchart TD
    Intent["Persist validated manifest and completion-call intent<br/>Guard current owner, version, unexpired lease, deadline not reached and no review flag"] --> Guard{"Intent and ownership confirmed?"}
    Guard -->|No or database result unknown| Stop["Do not issue storage completion<br/>Reread guarded state; return 202"]
    Guard -->|Yes| Complete["CompleteMultipartUpload using saved manifest and exact UploadId"]
    Complete --> Parse["Parse body and record definitive or ambiguous call outcome<br/>HTTP success alone is insufficient"]
    Parse --> Inspect["Read final object attributes"]
    Inspect --> Result{"Lookup and manifest verification?"}
    Result -->|Found and valid| Commit["Continue E5"]
    Result -->|Found and invalid| Cleanup["Atomically mark FAILED with exact DELETE_OBJECT intent<br/>Attempt deletion; retry unknown or failed cleanup through L3"]
    Result -->|Absent or unknown| Wait["Preserve COMPLETING and schedule reconciliation<br/>Do not infer failure from timeout or disappearance<br/>Return 202"]
```

## E5. Commit upload, job, and outbox together

```mermaid
flowchart TD
    Transaction["Fenced transaction: upload UPLOADED, media QUEUED<br/>Create unique job and outbox event; clear operator-review flag"] --> Result{"Commit confirmed?"}
    Result -->|Yes| Queued["202 media QUEUED; F dispatches when due"]
    Result -->|Failed or response lost| Recover["Preserve object and reread database outcome<br/>503 retry completion; K retries idempotently"]
```

Resolved concerns 1 and 2: the saved manifest enables recovery after a crash before completion; rechecks and the pending/review path handle ambiguous completion without falsely declaring failure. Numeric timing remains deferred configuration.
