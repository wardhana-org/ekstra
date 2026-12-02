# H. Transcode and generate attempt-specific outputs

[Index](README.md) · Previous: [G](g-claim-and-inspect.md) · Next: [J](j-publish-content.md) · Retry dispatch: [F](f-dispatch-job.md)

**Trigger:** G3 accepts the source. This is still the same fenced worker attempt; [G2](g-claim-and-inspect.md#g2-renew-the-lease-alongside-processing) continues renewing throughout H.

## H1. Transcode and generate artifacts

```mermaid
flowchart TD
    Progress["Progress TRANSCODING"] --> Select["Select output renditions"]
    Select --> Transcode["Transcode video and audio"]
    Transcode --> Playlists["Generate HLS master and rendition playlists"]
    Playlists --> Images["Generate poster and thumbnails"]
    Images --> Next["Continue to H2"]
```

The source does not specify how many thumbnail artifacts are generated. These are media-processing artifacts, separate from the optional single thumbnail assigned to a post.

## H2. Upload and verify outputs

```mermaid
flowchart TD
    Start["Progress UPLOADING_OUTPUTS"] --> Put["PUT each required rendition or artifact<br/>under the attempt-specific prefix"]
    Put --> Result{"Artifact stored?"}
    Result -->|Yes| Inventory["After required upload attempts:<br/>Progress VERIFYING_OUTPUTS"]
    Result -->|Storage failure| Incomplete["Record required output as incomplete"]
    Incomplete --> Inventory
    Inventory --> Verify["Verify output inventory<br/>Validate HLS manifests and references"]
    Verify --> Complete{"Inventory FOUND and<br/>all required outputs verified?"}
    Complete -->|Yes| Finalize["Continue to H3"]
    Complete -->|Absent, invalid, or UNKNOWN| Failure["Continue to H4"]
```

Output prefix: `media/{mediaId}/attempts/{attemptId}/...`. A stale attempt writes to its own prefix rather than overwriting another attempt's outputs.

## H3. Finalize the active media version

```mermaid
flowchart TD
    Finalizing["Progress FINALIZING"] --> Commit["Commit active version and READY<br/>Save attempt prefix and output metadata<br/>Require current attempt ID and lease version"]
    Commit --> Result{"Current attempt owns lease?"}
    Result -->|Yes| Ready["READY committed<br/>ACK completed job"]
    Result -->|No| Stale["READY rejected by fencing<br/>Leave stale output for cleanup<br/>ACK stale delivery"]
```

## H4. Resolve output failure

```mermaid
flowchart TD
    Resolve["Resolve failure with attempt ID and lease version<br/>Use shared maximum total attempt count<br/>Do not increment attempt count here"] --> Result{"Fenced database outcome?"}
    Result -->|No longer owns lease| Stale["Do not change job or schedule retry<br/>Leave stale output for cleanup<br/>ACK stale delivery"]
    Result -->|Owns lease and retries remain| Retry["Atomically commit RETRYING,<br/>next-attempt time, and retry outbox event<br/>ACK original delivery"]
    Retry --> Later["F dispatches when due<br/>Next successful claim increments attempt count"]
    Result -->|Owns lease and retries exhausted| Fail["Commit FAILED with fencing values<br/>Reject without requeue<br/>RabbitMQ routes to dead-letter queue"]
    Result -->|Database transaction fails| Redelivery["Outcome not durable<br/>Do not ACK; allow redelivery"]
```

This uses the same configured maximum total attempt count as G1 claiming and [L1](l-processing-recovery-and-cleanup.md#l1-recover-expired-processing-leases) crash recovery. H can reject its own delivery into the dead-letter queue after durable failure; L1 owns no broker delivery and instead records an operator-review outcome.
