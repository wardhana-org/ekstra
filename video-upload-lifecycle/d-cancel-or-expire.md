# D. Cancel or expire an upload

[Index](README.md) · Pending cleanup: [L3](l-processing-recovery-and-cleanup.md#l3-retry-pending-storage-cleanup)

**Trigger:** Creator cancellation or scheduled expiration. D1 and D2 are independent paths; both use D3 after claiming the session.

Both paths use the [session cleanup completion contract](README.md#session-cleanup-completion-contract). Finishing the current multipart abort finishes one exact intent. The session stays pending until all of its required cleanup and historical discovery are conclusively complete.

## D1. Claim a creator cancellation

```mermaid
flowchart TD
    Request["DELETE /uploads/{uploadId}"] --> Auth["Authenticate creator"]
    Auth --> Claim["Guarded transition to CANCEL_PENDING<br/>Set cleanup_pending = true and persist exact ABORT_MULTIPART intent atomically"]
    Claim --> Result{"Transition result?"}
    Result -->|Accepted| Abort["Continue to D3<br/>Terminal target is ABORTED"]
    Result -->|COMPLETING or UPLOADED| Conflict["Return 409<br/>Upload can no longer be cancelled"]
    Result -->|Already terminal| Existing["Return existing result"]
    Result -->|Already CANCEL_PENDING or EXPIRE_PENDING| Pending["Return current pending result; preserve accepted terminal target<br/>Retain existing cleanup work"]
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
    Claim["Confirm durable intent commit; acquire cleanup lease/version<br/>Recheck exact target eligibility"] --> Authorized{"Current cleanup claim and eligible target confirmed?"}
    Authorized -->|Yes| Abort["Abort exact S3 UploadId"]
    Authorized -->|No or unknown| Later
    Abort --> Inspect["Inspect that exact multipart upload"]
    Inspect --> Result{"Storage result?"}
    Result -->|CONFIRMED_NOT_FOUND| Finish["Finish this exact intent under cleanup fence<br/>Run serialized session completion check"]
    Finish -->|Intent commit confirmed| Aggregate{"All session intents finished, discovery settled<br/>and no unresolved operation can add targets?"}
    Aggregate -->|Yes; terminal commit confirmed| Done["CANCEL_PENDING becomes ABORTED or EXPIRE_PENDING becomes EXPIRED<br/>Clear cleanup_pending in the same guarded transaction"]
    Aggregate -->|No or unknown| Keep
    Result -->|VERIFIED_EXISTS| Keep["Keep CANCEL_PENDING or EXPIRE_PENDING<br/>Keep cleanup_pending = true"]
    Result -->|UNKNOWN| Keep
    Finish -->|Intent or final commit unknown| Resolve["Resolve on primary before reporting completion<br/>Preserve pending work while unresolved"]
    Resolve -->|Confirmed result| Aggregate
    Resolve -->|Unresolved within bounded recovery| Keep
    Keep --> Later["Scheduled cleanup retries through L3"]
```

For cancellation, return “upload cancelled” only after the session's ABORTED commit is confirmed. Once cancellation acceptance is confirmed, remaining cleanup or an unresolved finalization returns “cancellation accepted.” A missing canonical multipart upload alone is insufficient: unfinished historical intents or discovery keep the session pending. Expiration follows the same rule with EXPIRE_PENDING and EXPIRED. The cancelled browser flow ends here.

Resolve unknown reservation/intent commits on the primary before destructive storage work; acquire the same cleanup ownership used by L3. A stale owner cannot finish an intent or finalize the session from an earlier observation. Storage absence completes only that exact target; the final session check serializes with cleanup-intent creation and discovery updates. No database transaction spans storage calls.

L3 rechecks pending sessions after intent or discovery progress, including sessions with no remaining due intent. Repeated cancellation returns the accepted pending/terminal result without changing an expiration target, duplicating work or resetting an active/newer attempt. Operator review never substitutes for cleanup proof.
