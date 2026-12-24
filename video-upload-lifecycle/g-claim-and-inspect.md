# G. Deliver, claim, and inspect a processing job

[Index](README.md) · Previous: [F](f-dispatch-job.md) · Next: [H](h-generate-outputs.md) · Recovery: [L1](l-processing-recovery-and-cleanup.md#l1-recover-expired-processing-leases)

**Trigger:** RabbitMQ delivers a processing message. G1 claims work. Once claimed, G2 runs **in parallel** with G3 and all of H. This is proposed behavior.

The [shared worker failure and delivery policy](README.md#worker-failure-and-delivery-policy) governs every required operation below. A failed prerequisite stops its stage and skips dependent steps. One delivery coordinator settles once; renewal only signals cancellation. H4 is the common resolver for G/H failures, including errors before transcoding starts.

## G1. Receive and claim

```mermaid
flowchart TD
    Delivery["Receive delivery; leave unacknowledged"] --> Claim["Atomically check due time and shared attempt limit<br/>Claim and increment count only on success"]
    Claim --> Result{"Confirmed job/claim result?"}
    Result -->|READY or permanently FAILED| Duplicate["Coordinator ACKs duplicate"]
    Result -->|Another valid owner| Active["ACK duplicate; owner continues<br/>L1 recovers abandonment after expiry"]
    Result -->|Expired PROCESSING attempt confirmed recoverable by L1| Expired["ACK obsolete delivery; L1 fences expiry and schedules continuation"]
    Result -->|Not due; due outbox event confirmed| Early["ACK early duplicate"]
    Result -->|Limit exhausted before claim| Failed["Commit FAILED and operator review<br/>No new attempt or retry event"]
    Failed --> Durable{"Commit confirmed?"}
    Durable -->|Yes| Ack["Coordinator ACKs durable pre-claim failure"]
    Durable -->|No or unknown| Resolve["Bounded serialized primary resolution<br/>Resolve claim/state before repeating writes"]
    Result -->|Database error or unknown claim| Resolve
    Resolve --> Recovery{"Resolution result?"}
    Recovery -->|Confirmed authoritative result| Result
    Recovery -->|Unresolved; time remains| Backoff["Capped backoff with jitter"]
    Backoff --> Resolve
    Recovery -->|Recovery window exhausted| Handoff["No processing; pause intake if DB unavailable<br/>Coordinator basic.nack requeue=true multiple=false"]
    Result -->|Claim acquired or same valid claim recovered| Start["Receive job, attempt, version, owner, expiry and count<br/>Start G2 alongside G3/H"]
```

The recovery budget covers repeated claim/state resolution, not just each individual database call. If a claim committed but its response was lost, recover that same attempt before doing work; do not create another claim or count increment. Unknown outcomes do not prove a stale lease. A not-due job without a confirmed durable continuation requires reconciliation, not an early ACK.

Use manual acknowledgments and prefetch equal to worker concurrency. The consumer timeout exceeds the maximum attempt duration plus bounded resolution, stop/handoff time and a margin. Settlement belongs to the original delivery's channel and tag. Channel failure cancels associated local attempts and requeues outstanding deliveries; an old tag cannot settle a delivery on a replacement channel. A lost consumer settlement can cause redelivery; G1 must resolve it through durable job state.

## G2. Renew the lease alongside processing

```mermaid
flowchart TD
    Start["Start renewal after confirmed claim"] --> Renew["Renew current job, attempt, version and owner<br/>Before conservative safe lease deadline"]
    Renew --> Result{"Renewal result?"}
    Result -->|Confirmed extension| Continue{"Attempt context still running?"}
    Continue -->|Yes| Renew
    Continue -->|No| Stop["Stop renewal"]
    Result -->|Transient or unknown; all budgets remain| Backoff["Bounded backoff with jitter<br/>Unknown response grants no assumed extension"]
    Backoff --> Renew
    Result -->|Ownership lost or safe deadline reached| Cancel["Cancel processing context<br/>Stop tools and new storage operations<br/>Signal delivery coordinator; never settle here"]
    Cancel --> Resolve["H4 resolves state within bounded recovery window<br/>No unauthorized terminal write or competing retry"]
```

Use confirmed grants to establish a local monotonic safe deadline with a margin; retries must also fit within the operation and overall attempt budgets. Renewal does not extend the overall attempt deadline. Worker-fenced writes require current identity/version/owner, eligible state and a database-time unexpired lease. Database fencing cannot cancel already-issued storage requests.

A renewal error can race with a successful READY commit. The coordinator confirms durable state and settles once after local work stops. A confirmed terminal commit is not undone by a later cancellation signal; unresolved state follows the explicit handoff path. Renewal retries do not increment processing-attempt count.

## G3. Hash and inspect the source

```mermaid
flowchart TD
    Inspect["Optional progress INSPECTING"] --> Download["Read private original; hash bytes while reading"]
    Download --> Stream{"Complete source received?"}
    Stream -->|No or unknown| Operational["Operational failure; discard partial digest<br/>H4; do not run dependent inspection"]
    Stream -->|Yes| Hash["Persist full-source SHA-256 under worker fence"]
    Hash --> Saved{"Required commit confirmed?"}
    Saved -->|No or unknown| Resolve["H4: retry/resolve required write<br/>No dependent processing until confirmed"]
    Saved -->|Yes| Probe["Run ffprobe on complete source"]
    Probe --> Valid{"Inspection outcome?"}
    Valid -->|Execution/environment fault or cancellation| Operational
    Valid -->|Evidence of corrupt, unsupported or over-limit media| Invalid["H4: permanent invalid-media disposition<br/>Commit FAILED before ACK"]
    Valid -->|Supported and within limits| Metadata["Persist source metadata under worker fence"]
    Metadata --> Stored{"Required commit confirmed?"}
    Stored -->|Yes| Next["Continue H; G2 keeps renewing"]
    Stored -->|No or unknown| Resolve
```

Hashing establishes full-object integrity; ffprobe checks container, codecs, duration, dimensions, frame rate and audio. Neither substitutes for the other. An interrupted stream is not evidence of corrupt media; local retries restart the download and hash from the original. A tool's exit code must be interpreted alongside the input and execution error. Permissions, missing tools and temporary-disk failures are operational causes.

Same-attempt retries follow the shared budgets and do not increment count. Once a required persistence error is resolved, resume only from the authorized stage with its prerequisites confirmed. Optional progress can be coalesced/skipped while ownership remains valid; checksum, metadata and lease checks cannot.
