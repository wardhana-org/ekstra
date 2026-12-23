# L. Scheduled processing recovery and cleanup

[Index](README.md) · Watches: [A](a-initialize-upload.md), [D](d-cancel-or-expire.md), [E](e-complete-upload.md), [G](g-claim-and-inspect.md), [H](h-generate-outputs.md), [K](k-upload-reconciliation.md)

**Trigger:** Scheduled recovery and maintenance. L1–L4 are independent jobs. Cleanup intent, operation and exact target are durable; a boolean cleanup_pending flag alone is not the work queue.

## L1. Recover expired processing leases

```mermaid
flowchart TD
    Find["Find expired processing leases"] --> Fence["Atomically check expired lease version and database time<br/>Fence old attempt and check shared maximum total attempt count"]
    Fence --> Result{"Recovery outcome?"}
    Result -->|Retries remain| Retry["Atomically mark RETRYING and create one due retry outbox event<br/>Do not increment attempt count"]
    Retry --> Dispatch["F dispatches; G increments count only on successful claim below limit"]
    Result -->|Limit exhausted| Failed["Atomically mark FAILED and persist operator-review outcome<br/>Create no attempt or retry event"]
    Result -->|Lease changed or transaction failed| Skip["Skip or retry recovery<br/>Do not publish uncommitted work"]
```

G, H, and L share one configured maximum total attempt count. Recovery owns no RabbitMQ delivery and cannot reject one into a dead-letter queue. A later duplicate delivery sees FAILED and is acknowledged. The durable operator-review outcome makes scheduler-detected exhaustion visible. This resolves concern 3.

## L2. Clean abandoned attempt outputs

```mermaid
flowchart TD
    Find["Find fenced abandoned prefixes that are not active media outputs"] --> Intent["Persist deduplicated DELETE_ATTEMPT_PREFIX intent"]
    Intent --> Claim["Claim intent and reconfirm abandoned eligibility"]
    Claim --> Guard{"Lease and abandoned eligibility confirmed?"}
    Guard -->|Yes| Delete["Delete only the exact attempt prefix and inspect it"]
    Guard -->|No or unknown| Preserve["Retain intent; do not delete"]
    Delete --> Result{"Storage result?"}
    Result -->|Confirmed absent| Done["Finish prefix intent and record cleanup complete"]
    Result -->|Still present or unknown| Pending["Retain intent for L3 with backoff"]
```

## L3. Retry pending storage cleanup

```mermaid
flowchart TD
    Claim["Claim due typed cleanup intents with a cleanup lease"] --> Guard{"Lease and target eligibility confirmed?"}
    Guard -->|No, active target, or unknown| Preserve["Preserve for reconciliation; do not mutate storage"]
    Guard -->|Yes| Operation{"Operation?"}
    Operation -->|ABORT_MULTIPART| Abort["Abort exact provider, bucket, key and UploadId<br/>Inspect exact multipart upload"]
    Operation -->|DELETE_OBJECT| Object["Delete exact positively identified invalid object and version<br/>Inspect exact object or version"]
    Operation -->|DELETE_ATTEMPT_PREFIX| Prefix["Delete fenced abandoned non-active prefix<br/>Inspect exact prefix"]
    Abort --> Result{"Storage result?"}
    Object --> Result
    Prefix --> Result
    Result -->|Confirmed absent| Done["Finish intent under cleanup lease<br/>Clear cleanup_pending only after all target intents finish"]
    Result -->|Still present or unknown| Retry["Retain intent, last outcome and bounded backoff"]
```

Intents include initialization orphans, cancellation, expiration, failed originals, and abandoned processing outputs. Persist intent atomically with the associated state change **before** destructive storage operations. If the database commit response is lost, reread and confirm the intent before acting. Deduplicate by operation and exact target; persist provider, bucket and key/prefix plus UploadId, object version when applicable, or attempt identity.

Cancellation becomes ABORTED and expiration becomes EXPIRED after confirmed cleanup. Invalid media remains FAILED while cleanup is pending or complete; cleanup never republishes it. An unknown result or timeout is never proof of deletion. This resolves concern 4.

### Discover abandoned initialization uploads

```mermaid
flowchart TD
    Find["Find durably abandoned initialization attempts<br/>Claim separate discovery lease and version"] --> Guard{"Discovery claim confirmed?"}
    Guard -->|No or unknown| Stop["Skip storage work; reread unknown claim"]
    Guard -->|Yes| List["List all multipart pages and filter exact historical key<br/>Include exact UploadIds from late initializer responses"]
    List --> Persist["Under discovery fence, recheck irreversible abandonment<br/>Persist deduplicated exact ABORT_MULTIPART intents"]
    Persist --> Commit{"Intent commit confirmed?"}
    Commit -->|No or unknown| Preserve["Preserve target; reread; no abort"]
    Commit -->|Yes| Cleanup["L3 claims each cleanup intent separately<br/>Abort exact historical UploadId; retain unknown outcomes"]
    Cleanup --> Retain["Keep discovery pending while an older create call may finish<br/>Update only discovery and cleanup records; never reset parent"]
```

This job handles old initialization attempt A even while current attempt B has an active lease or is UPLOADING. An active **parent** does not protect an irreversibly abandoned **historical target** from cleanup; another owner of the same non-abandoned attempt does. Discovery and cleanup have their own ownership fences and never claim the parent's initialization lease.

A single empty listing or completion of all currently known intents does not settle an unresolved CreateMultipartUpload request: its UploadId might appear later. Keep the historical record and repeat discovery until terminal evidence or a documented provider/lifecycle guarantee settles that uncertainty. A retry must not erase A's discovery work. Storage lifecycle housekeeping remains the final safety net. Do not report all initialization cleanup complete while such discovery remains unresolved.

## L4. Run storage and record maintenance

```mermaid
flowchart TD
    Schedule["Independent schedules"] --> Storage["Storage lifecycle aborts old incomplete multipart uploads"]
    Schedule --> Outbox["Archive old PUBLISHED outbox events"]
    Schedule --> Review["Report dead-letter jobs and durable operator-review outcomes"]
```

Storage lifecycle rules are a final safety net for incomplete multipart uploads, not deletion of completed original objects. Timing, backoff, attempt limits and reporting destinations remain deferred configuration.
