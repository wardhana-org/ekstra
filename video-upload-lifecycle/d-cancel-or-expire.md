# D. Cancel or expire an upload

[Index](README.md) · Pending cleanup: [L3](l-processing-recovery-and-cleanup.md#l3-retry-pending-storage-cleanup)

**Trigger:** Creator cancellation or scheduled expiration. D1 and D2 are independent paths; both use D3 after claiming the session.

## D1. Claim a creator cancellation

```mermaid
flowchart TD
    Request["DELETE /uploads/{uploadId}"] --> Auth["Authenticate creator"]
    Auth --> Claim["Guarded transition to CANCEL_PENDING<br/>Set cleanup_pending = true and persist exact ABORT_MULTIPART intent atomically"]
    Claim --> Result{"Transition result?"}
    Result -->|Accepted| Abort["Continue to D3<br/>Terminal target is ABORTED"]
    Result -->|COMPLETING or UPLOADED| Conflict["Return 409<br/>Upload can no longer be cancelled"]
    Result -->|Already terminal| Existing["Return existing result"]
```

## D2. Claim scheduled expiration

```mermaid
flowchart TD
    Find["Find expired UPLOADING sessions"] --> Candidate["For each candidate, attempt guarded<br/>transition to EXPIRE_PENDING<br/>Set cleanup_pending = true and persist exact ABORT_MULTIPART intent atomically"]
    Candidate --> Result{"Transition result?"}
    Result -->|Accepted| Abort["Continue to D3<br/>Terminal target is EXPIRED"]
    Result -->|State changed concurrently| Skip["Skip candidate"]
```

## D3. Abort and verify the multipart upload

```mermaid
flowchart TD
    Abort["Confirm durable cleanup intent<br/>Abort exact S3 UploadId"] --> Inspect["Inspect that exact multipart upload"]
    Inspect --> Result{"Storage result?"}
    Result -->|CONFIRMED_NOT_FOUND| Done["Mark ABORTED or EXPIRED<br/>Finish intent; clear cleanup_pending only when all target cleanup is confirmed"]
    Result -->|VERIFIED_EXISTS| Keep["Keep CANCEL_PENDING or EXPIRE_PENDING<br/>Keep cleanup_pending = true"]
    Result -->|UNKNOWN| Keep
    Keep --> Later["Scheduled cleanup retries through L3"]
```

For cancellation, a confirmed abort returns “upload cancelled”; pending cleanup returns “cancellation accepted.” An unknown result is not proof of deletion. The cancelled browser flow ends here.
