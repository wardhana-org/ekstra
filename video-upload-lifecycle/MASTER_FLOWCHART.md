# Master video upload flowchart

[Process index](README.md) · [Original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md)

This is a process-level map of the existing lifecycle. Follow the solid arrows for the main path. Dotted arrows show optional paths, retries, observation, or scheduled recovery; they are not prerequisites that run in order. Open the lettered pages below for each process's decisions and failure branches.

The four review concerns remain unresolved, as in the original diagram. This flowchart does not incorporate the proposed fixes.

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

Storage lookup semantics, checksum responsibilities, deferred configuration choices, and the review-concern index are documented in the [process index](README.md).
