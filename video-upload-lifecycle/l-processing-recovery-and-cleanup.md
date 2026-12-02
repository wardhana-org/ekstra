# L. Scheduled processing recovery and cleanup

[Index](README.md) · Watches: [D](d-cancel-or-expire.md), [G](g-claim-and-inspect.md), [H](h-generate-outputs.md)

**Trigger:** Scheduled recovery and maintenance. L1–L4 are independent jobs, not four steps that must finish in order.

## L1. Recover expired processing leases

```mermaid
flowchart TD
    Find["Find expired processing leases"] --> Each["For each stale processing attempt"]
    Each --> Fence["Fence expired attempt<br/>Require expired lease version"]
    Fence --> Transaction["Atomically mark RETRYING<br/>Create retry outbox event<br/>Do not increment attempt count"]
    Transaction --> Dispatch["F dispatches retry<br/>G increments count on successful claim"]
```

**Review concern 3:** This reproduces the original recovery path. Unlike H4, it has no “retry limit exhausted” decision. Repeated worker crashes can keep scheduling attempts; a terminal branch still needs to be specified.

## L2. Clean abandoned attempt outputs

```mermaid
flowchart TD
    Find["Find abandoned attempt prefixes<br/>Receive non-active attempt IDs"] --> Delete["Delete attempt-specific objects"]
    Delete --> Inspect["Inspect exact attempt prefix"]
    Inspect --> Result{"Storage result?"}
    Result -->|CONFIRMED_NOT_FOUND| Done["Record cleanup complete"]
    Result -->|VERIFIED_EXISTS or UNKNOWN| Pending["Keep cleanup pending"]
```

Targets are attempt-specific output prefixes from H, not shared object paths. The source calls these attempts abandoned/non-active; it does not expand the database selection predicate.

## L3. Retry cancellation and expiration cleanup

```mermaid
flowchart TD
    Find["Find cleanup_pending sessions<br/>in CANCEL_PENDING or EXPIRE_PENDING"] --> Abort["Abort exact S3 UploadId"]
    Abort --> Inspect["Inspect exact multipart UploadId"]
    Inspect --> Result{"Storage result?"}
    Result -->|CONFIRMED_NOT_FOUND| Done["Clear cleanup_pending<br/>Mark ABORTED or EXPIRED"]
    Result -->|VERIFIED_EXISTS| Pending["Keep cleanup_pending = true"]
    Result -->|UNKNOWN| Pending
```

**Review concern 4:** This loop handles multipart aborts for D. It does not cover a completed invalid original object whose deletion failed in K3. A separate completed-object deletion operation and retry path are missing. Unknown results must never be treated as proof of deletion.

## L4. Run storage and record maintenance

```mermaid
flowchart TD
    Schedule["Independent maintenance schedules"] --> Storage["Storage lifecycle rule aborts<br/>old incomplete multipart uploads"]
    Schedule --> Outbox["Archive old PUBLISHED outbox events"]
    Schedule --> DLQ["Report dead-letter jobs<br/>for operator review"]
```

The storage lifecycle rule is a final safety net for orphaned multipart uploads. It does not clean completed original objects or replace application recovery. Recovery and cleanup must reconcile database state, storage objects, processing attempts, outbox events, and broker messages idempotently.
