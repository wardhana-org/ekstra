# Video upload lifecycle

Start with the overview below. For every source action, response, note, decision, loop, and parallel routine in one Mermaid flowchart, open the [complete master flowchart](MASTER_FLOWCHART.md). Its [coverage report](MASTER_FLOWCHART_COVERAGE.md) checks the conversion against the [original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md).

The overview groups A–L into the main upload path and independent background processes. Solid arrows show the main path; dotted arrows show optional paths, retries, observation, and recovery. The original sequence diagram and focused process pages remain available. The four review resolutions are incorporated into the proposed architecture and summarized below. The upload pipeline remains unimplemented.

## Lifecycle overview

```mermaid
flowchart TB
    Start(["Creator selects a video"])

    subgraph Upload["Upload the original video"]
        A["A. Initialize upload"]
        B["B. Upload parts"]
        C["C. Resume interrupted upload"]
        D["D. Cancel or expire upload"]
        E["E. Complete and verify"]
        EndUpload(["ABORTED or EXPIRED"])

        A -->|Session UPLOADING| B
        B -->|All parts transferred| E
        B -. Interrupted .-> C
        C -->|Matching file and active session| B
        B -. Cancellation or expiration .-> D
        D -->|Abort confirmed| EndUpload
        E -. Missing or invalid parts .-> B
    end

    subgraph Processing["Process and publish"]
        F["F. Dispatch processing job"]
        G["G. Claim and inspect"]
        H["H. Generate outputs"]
        Ready["Media READY<br/>Creator reviews video"]
        J["J. Validate and publish content"]
        Published(["Content PUBLISHED"])

        F -->|Message delivered| G
        G -->|Source accepted| H
        H -->|READY commit succeeds| Ready
        Ready -->|Creator requests publication| J
        J -->|Publication valid| Published
        H -. Retry event due .-> F
    end

    subgraph Background["Independent observation and scheduled work"]
        I["I. Poll status"]
        K["K. Reconcile uploads"]
        L["L. Recover processing<br/>and clean up"]
    end

    Start --> A
    E -->|QUEUED with job and outbox| F
    I -. Reads status .-> Processing
    K -. Initialization recovered .-> B
    K -. Completed object recovered .-> F
    L -. Worker recovery retry due .-> F
    D -. Pending abort cleanup .-> L
```

## How to read the background processes

- **I** reads status independently while F, G, and H run. Polling does not dispatch jobs, advance workers, or publish content. It stops at `READY` or `FAILED`.
- **K** scans expired initialization attempts from A and stale `COMPLETING` sessions from E. It can recover known uploads or already completed objects. It reclaims expired completion leases, resumes saved manifests, rechecks storage races, and flags persistent uncertainty for operator review.
- **L** scans expired worker leases from G/H, abandoned output prefixes from H, and typed cleanup work from initialization, cancellation, expiration, and failed originals. Recovery checks the same attempt limit as workers. It also covers storage lifecycle housekeeping, outbox archiving, and operator-review reporting.
- **G's lease renewal continues during H.** H is part of the same worker attempt, not a separately claimed job.

The chart shows successful handoffs and selected alternate routes. Authentication failures, rejected claims, duplicate deliveries, permanent processing failures, uncertain storage results, and database failures are expanded in the process pages. For example, C can reject a mismatched file, D rejects cancellation once completion has started, and J can reject publication without publishing anything.

## Open a process

| Process | Detailed diagrams |
| --- | --- |
| A | [Initialize upload: A1–A5](a-initialize-upload.md) |
| B | [Request URLs and upload parts: B1–B2](b-upload-parts.md) |
| C | [Resume an interrupted upload: C1–C3](c-resume-upload.md) |
| D | [Cancel or expire: D1–D3](d-cancel-or-expire.md) |
| E | [Complete and verify: E1–E5](e-complete-upload.md) |
| F | [Dispatch through the outbox: F1–F2](f-dispatch-job.md) |
| G | [Claim, renew the lease, and inspect: G1–G3](g-claim-and-inspect.md) |
| H | [Generate and finalize outputs: H1–H4](h-generate-outputs.md) |
| I | [Poll status: I1](i-poll-status.md) |
| J | [Publish content: J1](j-publish-content.md) |
| K | [Reconcile uploads: K1–K3](k-upload-reconciliation.md) |
| L | [Recover processing and clean up: L1–L4](l-processing-recovery-and-cleanup.md) |

## Shared rules and terms

- **Upload ID** in API paths identifies the application upload session. **S3 UploadId** identifies one exact multipart upload in storage.
- **FOUND / VERIFIED_EXISTS** means the storage target was positively observed. **CONFIRMED_NOT_FOUND** means definitive absence. **UNKNOWN** means an inconclusive result and never authorizes deletion by itself.
- **Lease** means temporary ownership of work. A **fenced write** checks the current attempt ID and lease version so an old worker cannot overwrite newer state.
- **ACK** acknowledges a RabbitMQ delivery. **NACK** is a negative publisher confirmation. The outbox makes database changes and the intent to publish a message durable together.
- Multipart ETags are opaque identifiers. The worker computes the canonical full-object SHA-256; ffprobe separately checks media structure. A resume fingerprint only catches accidental file mismatches.
- Completion recovery uses an immutable manifest per version and fenced ownership. Lease expiry does not cancel a storage request already issued. Internal operator review preserves COMPLETING and objects; it adds no public route or status field.
- Cleanup intents carry their operation and exact target, are saved before destructive storage work, and remain pending after an unknown result.
- Private storage, access checks, idempotency, and guarded state transitions still apply when a diagram calls another subprocess. Each subprocess has only the participants it needs.
- Poster and thumbnail generation in H describes processing artifacts; it does not require multiple post-level thumbnails. The post-level thumbnail limit is a separate content rule.

## Review concerns and resolutions

| Concern | Resolution and detailed diagrams |
| --- | --- |
| 1. Completion stuck after a crash | Persist the manifest and completion-call intent; reclaim expired ownership and resume validated completion. [E1](e-complete-upload.md#e1-claim-completion), [K3](k-upload-reconciliation.md#k3-reconcile-stale-completion) |
| 2. Completion races with storage lookups | Recheck the final object after multipart disappearance; preserve ambiguous outcomes. After the reconciliation window, flag operator review and continue read-only checks without resubmitting completion. [E3](e-complete-upload.md#e3-discover-and-validate-parts), [K3](k-upload-reconciliation.md#k3-reconcile-stale-completion) |
| 3. Worker crashes bypass the retry limit | Enforce one maximum total attempt count in claiming, normal failure, and expired-lease recovery. Exhaustion creates durable FAILED and operator-review state without another retry. [G1](g-claim-and-inspect.md#g1-receive-and-claim), [H4](h-generate-outputs.md#h4-resolve-output-failure), [L1](l-processing-recovery-and-cleanup.md#l1-recover-expired-processing-leases) |
| 4. Failed original deletion has no retry | Persist typed cleanup intents before storage mutation; retry exact multipart aborts, invalid-object deletions, and abandoned-prefix cleanup until absence is confirmed. [L3](l-processing-recovery-and-cleanup.md#l3-retry-pending-storage-cleanup) |

## Configuration still deferred

As in the original document, implementation must select the storage provider's multipart checksum algorithm and capabilities, browser fingerprint sample ranges and size, measured lease and renewal timings, reconciliation windows, the shared maximum total attempt count, retry and cleanup backoff, internal operator-review reporting, and RabbitMQ exchange, queue, and routing-key names. Member entitlement checks and HLS playback belong to the separate video-delivery lifecycle.
