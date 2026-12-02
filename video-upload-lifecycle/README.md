# Video upload lifecycle, divided into processes

Start here, then open a lettered page. Each page breaks that process into smaller numbered diagrams so you can follow one decision at a time.

For one diagram connecting all A–L processes, open the [master flowchart](MASTER_FLOWCHART.md). The [original master sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md) shows the participant-by-participant interactions.

These pages describe the proposed architecture in [the original lifecycle](VIDEO_UPLOAD_LIFECYCLE.md). They reorganize its existing behavior; they do not implement the system or resolve the four review concerns. The original document is retained unchanged. Review notes in E, K, and L identify the unresolved branches separately from the diagrams.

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
