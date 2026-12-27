# G. Deliver, claim, and inspect a processing job

[Index](README.md) · Previous: [F](f-dispatch-job.md) · Next: [H](h-generate-outputs.md) · Recovery: [L1](l-processing-recovery-and-cleanup.md#l1-recover-expired-processing-leases)

**Trigger:** RabbitMQ delivers a processing message. G1 claims work. Once claimed, G2 runs **in parallel** with G3 and all of H. This is proposed behavior.

The [shared worker failure and delivery policy](README.md#worker-failure-and-delivery-policy) and [isolated media execution contract](README.md#isolated-media-execution-contract) govern every required operation below. W is the trusted coordinator; P runs native tools with local inputs and enforced limits, without application credentials or networking. A failed prerequisite skips dependent steps. One coordinator settles once; renewal only signals cancellation. H4 resolves G/H failures, including errors before transcoding.

## G1. Receive and claim

```mermaid
flowchart TD
    Delivery["Receive delivery; leave unacknowledged"] --> Admission["Validate enforced profile and reserve host execution/staging capacity"]
    Admission --> Capacity{"Sandbox and capacity admission available?"}
    Capacity -->|No| Handoff
    Capacity -->|Yes| Claim["Quota-first transaction: recheck job/due/attempt limit<br/>Assign allocatable output budget to exact attempt; reserve additional capacity if needed<br/>Claim and increment count only on success; commit ledger/counters together"]
    Claim --> Result{"Confirmed job/claim result?"}
    Result -->|READY or permanently FAILED| Duplicate["Coordinator ACKs duplicate"]
    Result -->|Another valid owner| Active["ACK duplicate; owner continues<br/>L1 recovers abandonment after expiry"]
    Result -->|Expired PROCESSING attempt confirmed recoverable by L1| Expired["ACK obsolete delivery; L1 fences expiry and schedules continuation"]
    Result -->|Not due; due outbox event confirmed| Early["ACK early duplicate"]
    Result -->|Eligible but quota unavailable or account durably blocked| Defer["Keep QUEUED/RETRYING; set future due time and one deduplicated outbox event<br/>No attempt/count increment or budget grant; release unused host admission"]
    Defer --> Deferred{"Deferred state/outbox commit confirmed?"}
    Deferred -->|Yes| WaitAck["Coordinator ACKs only after independent continuation is durable"]
    Deferred -->|No or unknown| Resolve
    Result -->|Limit exhausted before claim| Failed["Commit FAILED and operator review<br/>No new attempt or retry event"]
    Failed --> Durable{"Commit confirmed?"}
    Durable -->|Yes| Ack["Coordinator ACKs durable pre-claim failure"]
    Durable -->|No or unknown| Resolve["Bounded serialized primary resolution<br/>Resolve claim/state before repeating writes"]
    Result -->|Database error or unknown claim| Resolve
    Resolve --> Recovery{"Resolution result?"}
    Recovery -->|Confirmed authoritative result| Result
    Recovery -->|Unresolved; time remains| Backoff["Capped backoff with jitter"]
    Backoff --> Resolve
    Recovery -->|Recovery window exhausted| Handoff["No processing; pause affected intake for DB/capacity/sandbox unavailability<br/>Coordinator basic.nack requeue=true multiple=false"]
    Result -->|Claim acquired or same valid claim recovered| Start["Receive job, attempt, version, owner, expiry and count<br/>Start G2 alongside G3/H"]
```

The recovery budget covers repeated claim/state resolution, not just each individual database call. If a claim committed but its response was lost, recover that same attempt before doing work; do not create another claim or count increment. Unknown outcomes do not prove a stale lease. A not-due job without a confirmed durable continuation requires reconciliation, not an early ACK.

Capacity admission precedes the claim and attempt-count increment. Reserve profiles, staging quotas and headroom across all workers sharing a node; quarantined workspaces/slots remain charged. No capacity or missing enforcement means bounded unclaimed handoff and paused intake, not an unrestricted parser. Release an unused reservation after a duplicate/rejected claim; after claiming, release it only under the execution/workspace lifecycle. Runtime setup failures after claiming use H4's operational policy.

Host capacity and [platform storage quota](a-initialize-upload.md#platform-quota-contract) are separate budgets. Allocate unspent admission O to the new attempt without charging it twice. Never reassign an earlier attempt's uncertain hold to its successor; reserve additional footprint under the quota lock before a new claim if needed. The transaction takes quota first, then existing job/media/ledger locks, and rechecks all job/due/ownership conditions before changing count or capacity.

If quota is unavailable but an eligible job can be durably deferred, keep its QUEUED/RETRYING state with a future due time and exactly one independent due outbox continuation. Use bounded delay/backoff and diagnostics for prolonged waits; do not create a new processing status, scheduler or processing attempt. A duplicate sees the authoritative state/event. If accounting or the defer commit is unresolved, grant no budget and use existing primary resolution/NACK handling. Lease renewal and read-only duplicate checks never create another original charge or release an old hold.

Use manual acknowledgments and prefetch equal to budgeted worker concurrency. The consumer timeout exceeds bounded pre-claim admission, maximum attempt duration, resolution, stop/handoff time and a margin. Settlement belongs to the original delivery's channel and tag. Channel failure cancels associated local attempts and requeues outstanding deliveries; an old tag cannot settle a delivery on a replacement channel. A lost consumer settlement can cause redelivery; G1 must resolve it through durable job state.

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
    Result -->|Ownership lost or stop/reap cutoff reached| Cancel["Cancel processing context; terminate/reap the native invocation<br/>Stop new storage operations; signal coordinator, never settle here<br/>Quarantine an unconfirmed native stop"]
    Cancel --> Resolve["H4 resolves state within bounded recovery window<br/>No unauthorized terminal write or competing retry"]
```

Use confirmed grants to establish a local monotonic safe deadline with a margin; retries must also fit within the operation and overall attempt budgets. Renewal does not extend the overall attempt deadline. Worker-fenced writes require current identity/version/owner, eligible state and a database-time unexpired lease. Database fencing cannot cancel already-issued storage requests.

The external execution watchdog reserves termination/reaping time before the earliest stage/attempt deadline or safe lease cutoff. Confirmed renewals may extend only the lease cutoff. Stop the whole native process tree, not just its parent. If native stop cannot be confirmed within budget, quarantine the charged slot/workspace, pause affected intake and escalate; no collection, READY or capacity reuse follows. This is an ownership/containment event, not automatic proof of a media or processing-budget violation.

A renewal error can race with a successful READY commit. The coordinator confirms durable state and settles once after bounded shutdown, quarantining any unconfirmed native stop. A confirmed terminal commit is not undone by a later cancellation signal; unresolved state follows the explicit handoff path. Renewal retries do not increment processing-attempt count.

## G3. Hash and inspect the source

The canonical sequence uses the same explicit prerequisite branches below: incomplete input skips checksum persistence and parsing; an unconfirmed checksum write skips ffprobe; unconfirmed native stop skips metadata collection/validation and dependent H stages. Each path rejoins the existing H4/coordinator policy while G2 remains responsible for renewal. These are existing safety requirements, not new failure dispositions.

```mermaid
flowchart TD
    Inspect["Optional progress INSPECTING"] --> Download["Read original into capped private staging<br/>Verify actual expected bytes; hash while reading"]
    Download --> Stream{"Complete source received?"}
    Stream -->|No or unknown| Operational["Operational failure; discard partial digest<br/>H4; do not run dependent inspection"]
    Stream -->|Yes| Hash["Persist full-source SHA-256 under worker fence"]
    Hash --> Saved{"Required commit confirmed?"}
    Saved -->|No or unknown| Resolve["H4: retry/resolve required write<br/>No dependent processing until confirmed"]
    Saved -->|Yes| Probe["Run ffprobe in a clean restricted local-file container<br/>Enforce resource/security profile before first parse"]
    Probe --> Runtime{"Trusted runtime confirms native invocation stopped?"}
    Runtime -->|No or unknown| Quarantine["Quarantine slot/workspace; pause intake; H4<br/>No metadata collection or dependent processing"]
    Runtime -->|Yes| Validate["Validate bounded untrusted JSON against schema and media policy<br/>Use independent runtime evidence for limit/exit cause"]
    Validate --> Valid{"Inspection outcome?"}
    Valid -->|Confirmed processing-budget breach| Budget["H4: permanent operational FAILED with safe limit reason<br/>No retry event; reject without requeue after confirmed commit"]
    Valid -->|Execution/environment fault or cancellation| Operational
    Valid -->|Evidence of corrupt, unsupported or over-limit media| Invalid["H4: permanent invalid-media disposition<br/>Commit FAILED before ACK"]
    Valid -->|Supported and within limits| Metadata["Persist source metadata under worker fence"]
    Metadata --> Stored{"Required commit confirmed?"}
    Stored -->|Yes| Next["Continue H; G2 keeps renewing"]
    Stored -->|No or unknown| Resolve
```

Hashing establishes full-object integrity; ffprobe checks container, codecs, duration, dimensions, frame rate and audio. Neither substitutes for the other. An interrupted stream is not evidence of corrupt media; local retries restart the download and hash from the original. A tool's exit code must be interpreted alongside the input and execution error. Permissions, missing tools and temporary-disk failures are operational causes.

W stages server-named immutable input and retains DB/broker/storage access outside P. P gets read-only approved input, a quota-backed private scratch/output scope, fixed argument arrays and explicit file-only/format allowlists. It receives no application secrets, network access, runtime socket or unrelated host/job files. Resource and security enforcement apply to ffprobe itself; no unrestricted inspection runs first to decide whether sandboxing is needed.

Use the runtime's independently obtained stop/cause evidence, not JSON/stderr claims or an exit code alone. Bound structured metadata, stream/field counts and diagnostics before parsing/storing them. A trusted budget breach is permanent operational failure with a safe “processing limit exceeded” reason, distinct from proven unsupported/corrupt/over-policy media. Unknown kills, host pressure and setup faults retain operational recovery. No handler may be enabled with missing/unlimited or unenforceable profiles.

Same-attempt retries follow the shared budgets and do not increment count. Once a required persistence error is resolved, resume only from the authorized stage with its prerequisites confirmed. Optional progress can be coalesced/skipped while ownership remains valid; checksum, metadata and lease checks cannot.
