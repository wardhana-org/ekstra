# G. Deliver, claim, and inspect a processing job

[Index](README.md) · Previous: [F](f-dispatch-job.md) · Next: [H](h-generate-outputs.md) · Recovery: [L1](l-processing-recovery-and-cleanup.md#l1-recover-expired-processing-leases)

**Trigger:** RabbitMQ delivers a processing message. G1 claims work. Once claimed, G2 runs **in parallel** with G3 and all of H; it is not a prerequisite that finishes before processing starts.

## G1. Receive and claim

```mermaid
flowchart TD
    Delivery["RabbitMQ delivers message<br/>Leave delivery unacknowledged"] --> Claim["Atomically check due time and shared maximum total attempt count<br/>Claim only below limit; increment only on successful claim"]
    Claim --> Result{"Job and lease result?"}
    Result -->|Already READY or permanently FAILED| Duplicate["ACK duplicate delivery"]
    Result -->|Another worker owns valid lease| Active["ACK duplicate<br/>Active worker continues; L1 recovers abandonment"]
    Result -->|Job not due| Early["ACK early duplicate; durable due outbox event remains"]
    Result -->|Limit exhausted before claim| Failed["Atomically mark FAILED and persist operator-review outcome<br/>No new attempt or retry event"]
    Failed --> Durable{"Failure commit confirmed?"}
    Durable -->|Yes| Ack["ACK after durable failure"]
    Durable -->|No| Redelivery["Do not ACK; allow redelivery"]
    Result -->|Claim acquired| Start["Receive attempt ID, lease version,<br/>owner, expiry, and attempt count<br/>Start G2 alongside G3 and H"]
```

Use manual acknowledgements and prefetch equal to worker concurrency. The consumer timeout exceeds measured maximum processing duration. Unexpected redeliveries are controlled by fencing.

## G2. Renew the lease alongside processing

```mermaid
flowchart TD
    Start["Start renewal immediately after claim"] --> Renew["Renew at configured fraction of lease duration<br/>Send job ID, attempt ID, and lease version"]
    Renew --> Result{"Renewal result?"}
    Result -->|Accepted| Continue{"Attempt still running?"}
    Continue -->|Yes| Renew
    Continue -->|No| Stop["Stop renewal"]
    Result -->|Transient failure and retry budget remains| Backoff["Retry renewal with bounded backoff"]
    Backoff --> Renew
    Result -->|Ownership cannot be reconfirmed| Cancel["Cancel processing context<br/>Stop FFmpeg and storage output operations<br/>Do not commit terminal state or schedule retry"]
```

Every progress and terminal write in G3 and H requires the current attempt ID and lease version. Renewal retries are separate from the job's processing-attempt limit.

## G3. Hash and inspect the source

```mermaid
flowchart TD
    Inspect["Progress INSPECTING<br/>Read private original video"] --> Hash["Calculate canonical SHA-256 while reading<br/>Save checksum with lease version"]
    Hash --> Probe["Inspect with ffprobe: container, codecs,<br/>duration, dimensions, frame rate, and audio"]
    Probe --> Valid{"Source supported and within limits?"}
    Valid -->|Yes| Metadata["Save source metadata with lease version<br/>Continue H while G2 keeps renewing"]
    Valid -->|Corrupt, unsupported, or over limits| Fail["Conditionally mark FAILED<br/>Require current attempt ID and lease version"]
    Fail --> Own{"Still owns lease?"}
    Own -->|Yes| Ack["Permanent failure committed<br/>ACK permanent failure"]
    Own -->|No| Stale["Update rejected<br/>ACK stale attempt"]
```

Hashing checks the bytes; ffprobe checks media structure. Neither substitutes for the other.
