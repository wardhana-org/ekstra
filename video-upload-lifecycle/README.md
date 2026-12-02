# Video upload lifecycle

Start with the overview below. For every source action, response, note, decision, loop, and parallel routine in one Mermaid flowchart, open the [complete master flowchart](MASTER_FLOWCHART.md). Its [coverage report](MASTER_FLOWCHART_COVERAGE.md) checks the conversion against the [original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md).

The overview groups A–L into the main upload path and independent background processes. Solid arrows show the main path; dotted arrows show optional paths, retries, observation, and recovery. The original sequence diagram and focused process pages remain available. The four proposed fixes remain separate review notes.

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
- **K** scans expired initialization attempts from A and stale `COMPLETING` sessions from E. It can recover known uploads or already completed objects. Its unfinished-completion branch still has review concerns 1 and 2.
- **L** scans expired worker leases from G/H, abandoned output prefixes from H, and pending cancellation/expiration cleanup from D. It also covers storage lifecycle housekeeping, outbox archiving, and dead-letter reporting. Review concerns 3 and 4 still apply.
- **G's lease renewal continues during H.** H is part of the same worker attempt, not a separately claimed job.

The chart shows successful handoffs and selected alternate routes. Authentication failures, rejected claims, duplicate deliveries, permanent processing failures, uncertain storage results, and database failures are expanded in the process pages. For example, C can reject a mismatched file, D rejects cancellation once completion has started, and J can reject publication without publishing anything.

## Detailed process index

Each page below breaks a lettered process into small numbered diagrams.

## 1. Upload the original

```mermaid
flowchart LR
    A["A. Initialize"] --> B["B. Upload parts"]
    B --> E["E. Complete and verify"]
    B -. interruption .-> C["C. Resume"]
    C --> B
    B -. cancellation or expiration .-> D["D. Cancel or expire"]
```

| Page | Smaller processes | Trigger and result |
| --- | --- | --- |
| [A. Initialize upload](a-initialize-upload.md) | A1 Validate; A2 Reserve; A3 Create multipart upload; A4 Save result; A5 Resolve uncertain save | New upload request → usable upload session, existing result, retry, or failure |
| [B. Upload parts](b-upload-parts.md) | B1 Get signed URLs; B2 Transfer and retry parts | Active session → parts stored privately |
| [C. Resume upload](c-resume-upload.md) | C1 Find sessions; C2 Check selected file; C3 Discover and upload missing parts | Interrupted upload → continue B |
| [D. Cancel or expire](d-cancel-or-expire.md) | D1 Claim cancellation; D2 Claim expiration; D3 Abort and verify | Accepted cancellation or expiration → terminal state or pending cleanup |
| [E. Complete and verify](e-complete-upload.md) | E1 Claim; E2 Check existing object; E3 Validate parts; E4 Complete in storage; E5 Commit database state | Completion request → queued media, pending recovery, or failure |

## 2. Process and publish

```mermaid
flowchart LR
    E["E. Media QUEUED"] --> F["F. Dispatch job"]
    F --> G["G. Claim and inspect"]
    G --> H["H. Produce outputs"]
    H --> J["J. Publish READY media"]
    H -. retry event .-> F
```

| Page | Smaller processes | Trigger and result |
| --- | --- | --- |
| [F. Dispatch through outbox](f-dispatch-job.md) | F1 Claim and publish; F2 Record outcome | Due outbox event → broker delivery or scheduled publication retry |
| [G. Claim and inspect](g-claim-and-inspect.md) | G1 Claim job; G2 Renew lease in parallel; G3 Hash and inspect source | Delivered message → owned processing attempt or duplicate acknowledgement |
| [H. Generate outputs](h-generate-outputs.md) | H1 Transcode; H2 Upload and verify; H3 Finalize; H4 Resolve failure | Accepted source → READY, retry, permanent failure, or stale attempt |
| [I. Poll status](i-poll-status.md) | I1 Poll until terminal | Runs independently while dispatch and processing continue |
| [J. Publish content](j-publish-content.md) | J1 Validate and publish | Creator request → PUBLISHED or a validation error |

H is nested inside G's fenced processing attempt in the original diagram. It is a separate page here for readability; G2 lease renewal remains active throughout H. I observes progress; it does not trigger processing or publication.

## 3. Independent recovery and cleanup

| Page | Smaller processes | What it watches |
| --- | --- | --- |
| [K. Upload reconciliation](k-upload-reconciliation.md) | K1 Initialization with known UploadId; K2 Initialization without UploadId; K3 Stale completion | Expired initialization leases and stale COMPLETING sessions |
| [L. Processing recovery and cleanup](l-processing-recovery-and-cleanup.md) | L1 Expired processing leases; L2 Abandoned outputs; L3 Pending aborts; L4 Maintenance | Abandoned workers, attempt objects, cleanup flags, and retained records |

C and D are optional alternatives, not mandatory steps after B. K and L run on schedules alongside the main flow. A waiting or retry result ends the current request; the browser or a scheduled process can return later.

## Shared rules and terms

- **Upload ID** in API paths identifies the application upload session. **S3 UploadId** identifies one exact multipart upload in storage.
- **FOUND / VERIFIED_EXISTS** means the storage target was positively observed. **CONFIRMED_NOT_FOUND** means definitive absence. **UNKNOWN** means an inconclusive result and never authorizes deletion by itself.
- **Lease** means temporary ownership of work. A **fenced write** checks the current attempt ID and lease version so an old worker cannot overwrite newer state.
- **ACK** acknowledges a RabbitMQ delivery. **NACK** is a negative publisher confirmation. The outbox makes database changes and the intent to publish a message durable together.
- Multipart ETags are opaque identifiers. The worker computes the canonical full-object SHA-256; ffprobe separately checks media structure. A resume fingerprint only catches accidental file mismatches.
- Private storage, access checks, idempotency, and guarded state transitions still apply when a diagram calls another subprocess. Each subprocess has only the participants it needs.
- Poster and thumbnail generation in H describes processing artifacts; it does not require multiple post-level thumbnails. The post-level thumbnail limit is a separate content rule.

## Open review concerns

| Concern | Where to inspect |
| --- | --- |
| 1. Stale completion has no explicit action to resume completion | [K3](k-upload-reconciliation.md#k3-reconcile-stale-completion), with completion claims in [E1](e-complete-upload.md#e1-claim-completion) |
| 2. Object absence followed by multipart absence can race with completion | [E3](e-complete-upload.md#e3-discover-and-validate-parts) and [K3](k-upload-reconciliation.md#k3-reconcile-stale-completion) |
| 3. Expired-worker recovery has no retry-limit branch | [L1](l-processing-recovery-and-cleanup.md#l1-recover-expired-processing-leases), compared with [H4](h-generate-outputs.md#h4-resolve-output-failure) |
| 4. Failed original-object deletion has no scheduled retry branch | [K3](k-upload-reconciliation.md#k3-reconcile-stale-completion), compared with [L3](l-processing-recovery-and-cleanup.md#l3-retry-cancellation-and-expiration-cleanup) |

## Configuration still deferred

As in the original document, implementation must select the storage provider's multipart checksum algorithm and capabilities, browser fingerprint sample ranges and size, measured lease and renewal timings, and RabbitMQ exchange, queue, and routing-key names. Member entitlement checks and HLS playback belong to the separate video-delivery lifecycle.
