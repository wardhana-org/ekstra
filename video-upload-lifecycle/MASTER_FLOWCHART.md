# Complete master video upload flowchart

[Overview and process index](README.md) · [Original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md) · [Source coverage](MASTER_FLOWCHART_COVERAGE.md)

One Mermaid flowchart contains every message, note, branch, loop, optional path, and parallel routine from the original sequence diagram. Actor names on action nodes retain who sends each request or response. A–L are visual groups; H remains within G's concurrent processing attempt through the control-flow edges.

Solid arrows follow the original local control flow. Dotted arrows identify independent triggers, state-dependent handoffs, or cancellation signals. A response ends its request, not the entire lifecycle. A loop's finished edge applies only when its stated condition is satisfied; it is not a shortcut around outstanding work. D's cancellation and scheduled expiration have separate entry paths. Status polling, dispatch, reconciliation, and cleanup run independently. Notes supply context rather than additional executable operations.

The four reviewed gaps are resolved in the proposed architecture: saved-manifest completion recovery, storage rechecks and operator review, a shared attempt limit, and durable typed cleanup. See the [resolutions](README.md#review-concerns-and-resolutions). This documents intended behavior; the upload pipeline is not implemented yet.

This is intentionally a large reference chart. Use the README for the overview and the A–L pages for focused reading. Up to four consecutive actions share an ordered node, with actor and message text retained for each step. Decisions, loops, parallel boundaries, request exits and cross-process handoffs remain separate. Source node IDs use source line numbers, and the coverage check verifies the conversion against the sequence diagram rather than against summaries.

```mermaid
---
config:
  flowchart:
    nodeSpacing: 30
    rankSpacing: 40
---
flowchart TB
    classDef default fill:#eef6ff,stroke:#335d85,color:#152a40;
    classDef n fill:#fff9df,stroke:#b5a363,color:#3a3318;
    classDef d fill:#fff0df,stroke:#a76a2d,color:#442b15;
    classDef e fill:#e8f5ec,stroke:#477e55,color:#183b22;
    classDef c fill:#f0edf8,stroke:#7a6b9a,color:#32294b;
    classDef p fill:#e5f7f7,stroke:#367f7f,color:#174040;

subgraph process_RULES["Entry points, shared rules, and deferred configuration"]
s20["Note (API/S3): Storage lookups return FOUND or VERIFIED_EXISTS,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN<br/>UNKNOWN never proves absence or authorizes deletion"]:::n
s22["Note (API/DB): Every completion state write requires current completion version and lease owner<br/>Reclaim only expired leases using database time<br/>Database fencing cannot cancel an already-issued storage request"]:::n
s23["Note (API/DB): Persist manifest per completion version: ordered part numbers, ETags, checksums,<br/>expected size and metadata, provider, bucket, key and exact S3 UploadId<br/>Retry uses saved manifest, missing parts may reopen UPLOADING with a new version"]:::n
s24["Note (API/S3): Cleanup intents are durable and deduplicated by operation and exact target<br/>ABORT_MULTIPART uses provider, bucket, key and UploadId<br/>DELETE_OBJECT uses provider, bucket, key and object version when applicable<br/>DELETE_ATTEMPT_PREFIX uses provider, bucket, prefix and attempt identity"]:::n
s25["Note (API/DB): Persist cleanup intent atomically with the associated state change before deletion or abort<br/>If commit outcome is unknown, reread the intent before storage mutation<br/>Lease cleanup work and retain unresolved targets with backoff until confirmed absent"]:::n
browser(["Independent creator actions<br/>Start, resume, cancel, complete, poll, or publish"]):::e
scheduler(["Independent schedules<br/>Outbox dispatch, upload reconciliation, processing recovery"]):::e
scope["Creator uploads the original from web Creator Studio.<br/>Browser transfers parts directly to private S3-compatible storage.<br/>API owns authorization, upload state, jobs, and recovery.<br/>Member entitlement checks and HLS playback are a separate lifecycle."]:::n
actors["Browser = Creator Browser<br/>API = Backend API<br/>DB = PostgreSQL<br/>S3 = S3 Storage<br/>Dispatcher = Outbox Dispatcher<br/>RabbitMQ = RabbitMQ<br/>Worker = FFmpeg Worker"]:::n
integrity["Multipart ETags are opaque identifiers.<br/>Worker-calculated SHA-256 is canonical full-object integrity.<br/>ffprobe validates media structure.<br/>Lifecycle reaches publication; scheduled recovery is intended to cover incomplete states."]:::n
prose3["Status: Proposed architecture. This describes the intended end-to-end lifecycle and is not implemented yet."]:::n
prose820["the provider-supported multipart checksum algorithm and capabilities;"]:::n
prose821["the byte ranges and sample size used by the browser resume fingerprint;"]:::n
prose822["lease durations, renewal intervals and reconciliation windows based on measured processing times;"]:::n
prose823["one maximum total processing-attempt count and retry backoff policy;"]:::n
prose824["cleanup retry schedules and the internal operator-review reporting destination; and"]:::n
prose825["RabbitMQ exchange, queue, and routing-key names."]:::n
end

subgraph process_A["A. Initialize upload"]
pA(["A. Initialize upload"]):::e
s29["Browser → API<br/>POST /platforms/{platformId}/uploads<br/>Note (Browser): Filename, size, type,<br/>resume fingerprint inputs,<br/>idempotency key<br/>API → API<br/>Authenticate creator session<br/>API → DB<br/>Load platform ownership and permissions<br/>DB → API<br/>Owner or permitted operator"]
s36{"Outcome?"}:::d
s37["API → Browser<br/>401 or 403"]
s39["API → API<br/>Validate file type, size, and quota"]
s41{"Outcome?"}:::d
s42["API → Browser<br/>413 or 422"]
s44["API → API<br/>Hash initialization request<br/>API → DB<br/>Reserve or load initialization<br/>Note (DB): Unique platform ID<br/>+ idempotency key<br/>+ request hash"]
s48{"Outcome?"}:::d
s49["DB → API<br/>Conflicting request hash"]
s50["API → Browser<br/>409 Idempotency conflict"]
s52["DB → API<br/>Existing upload and current state"]
s53["API → Browser<br/>Existing session or terminal result"]
s55["DB → API<br/>Initialization already in progress"]
s56["API → Browser<br/>202 Initialization pending"]
s58["DB → API<br/>Media ID, upload ID,<br/>and initialization lease<br/>API → API<br/>Generate unique initialization attempt ID<br/>API → API<br/>Build attempt-specific private object key<br/>Note (API): originals/{platformId}/{mediaId}/<br/>{initializationAttemptId}/source<br/>API → DB<br/>Record attempt ID and object key under lease"]
s63["DB → API<br/>Initialization attempt reserved<br/>Note (API/DB): A retry uses the same idempotency key<br/>but creates a new attempt ID and object key<br/>API → S3<br/>CreateMultipartUpload<br/>Note (API): Attempt-specific object key<br/>and configured checksum algorithm"]
s69{"Outcome?"}:::d
s70["S3 → API<br/>Retryable or ambiguous result<br/>API → DB<br/>Preserve attempt for reconciliation<br/>mark INITIALIZING_RETRYABLE<br/>and release initialization lease"]
s72["API → Browser<br/>Retry with the same idempotency key"]
s74["S3 → API<br/>Non-retryable initialization error<br/>API → DB<br/>Mark initialization FAILED"]
s76["API → Browser<br/>Terminal initialization failure"]
s78["S3 → API<br/>Exact S3 UploadId<br/>API → DB<br/>Save exact attempt ID, object key,<br/>UploadId and mark UPLOADING"]
s82{"Outcome?"}:::d
s83["DB → API<br/>Session UPLOADING"]
s84["API → Browser<br/>Upload ID, part size, expiry"]
s86["DB → API<br/>Commit outcome unknown<br/>API → DB<br/>Reread reservation by upload ID<br/>and initialization attempt ID"]
s89{"Outcome?"}:::d
s90["DB → API<br/>Session UPLOADING"]
s91["API → Browser<br/>Upload ID, part size, expiry"]
s93["DB → API<br/>Attempt has no UploadId<br/>API → DB<br/>Persist deduplicated ABORT_MULTIPART intent for this exact UploadId<br/>API → S3<br/>Abort this exact UploadId"]
s97{"Outcome?"}:::d
s98["S3 → API<br/>Multipart upload absent<br/>API → DB<br/>Mark INITIALIZING_RETRYABLE, finish cleanup intent<br/>and release lease"]
s101["S3 → API<br/>Cleanup unresolved<br/>API → DB<br/>Mark INITIALIZING_RETRYABLE<br/>with cleanup pending"]
s105["API → Browser<br/>Retry with the same idempotency key"]
s107["DB → API<br/>Reservation state unknown<br/>Note (API/S3): Preserve the S3 upload<br/>Do not abort or guess<br/>API → DB<br/>Best-effort flag for reconciliation"]
s110["API → Browser<br/>202 Initialization pending"]
end

subgraph process_B["B. Request signed URLs and upload parts"]
pB(["B. Request signed URLs and upload parts"]):::e
s120{"Loop: Each batch of required parts"}:::d
l120(["Loop finished"]):::c
s121["Browser → API<br/>POST /uploads/{uploadId}/parts/urls<br/>Note (Browser): Requested part numbers<br/>API → API<br/>Authenticate creator<br/>API → DB<br/>Load and authorize upload session<br/>DB → API<br/>Session state and ownership"]
s128{"Outcome?"}:::d
s129["API → Browser<br/>403 Forbidden"]
s131["API → Browser<br/>Upload session unavailable"]
s133["API → Browser<br/>Current upload state"]
s135["API → API<br/>Validate requested part range"]
s136["API → Browser<br/>Short-lived signed PUT URLs"]
s138{"Loop: Each part, possibly in parallel"}:::d
l138(["Loop finished"]):::c
s139["Browser → S3<br/>PUT part with provider-supported checksum"]
s141{"Outcome?"}:::d
s142["S3 → Browser<br/>ETag and checksum result<br/>Note (Browser): Store part number, opaque ETag,<br/>and checksum locally"]
s145["S3 → Browser<br/>403 Expired signature<br/>Browser → API<br/>Request replacement URL"]
s147["API → Browser<br/>New signed URL"]
s149["S3 → Browser<br/>Upload error<br/>Note (Browser): Retry part with backoff"]
s154["Note (Browser): Calculate and display<br/>browser-side upload progress"]:::n
end

subgraph process_C["C. Resume interrupted upload — independent optional path"]
pC(["C. Resume interrupted upload — independent optional path"]):::e
s160{"Browser closed or connection interrupted"}:::d
s160_skip(["Optional path not taken"]):::c
s161["Note (DB): Session remains UPLOADING"]:::n
s163["Browser → API<br/>GET /uploads/incomplete<br/>API → API<br/>Authenticate creator<br/>API → DB<br/>Find creator's resumable sessions<br/>DB → API<br/>Incomplete upload sessions"]
s167["API → Browser<br/>Resume options<br/>Note (Browser): Creator selects original file again"]
s171["Browser → API<br/>POST /uploads/{uploadId}/resume<br/>Note (Browser): Size, lastModified and sampled SHA-256<br/>from beginning, middle and end<br/>Filename is informational<br/>API → DB<br/>Load stored fingerprint and session<br/>DB → API<br/>Fingerprint, key, UploadId, part size<br/>API → API<br/>Compare resume fingerprint<br/>with the stored fingerprint<br/>Note (API): Fingerprint prevents accidental mismatch<br/>It is not an integrity guarantee"]
s179{"Outcome?"}:::d
s180["API → Browser<br/>409 File does not match upload"]
s182{"Loop: Until every ListParts page is read"}:::d
l182(["Loop finished"]):::c
s183["API → S3<br/>ListParts with continuation marker<br/>S3 → API<br/>Part page and next marker"]
s187["API → API<br/>Build completed and missing part lists"]
s188["API → Browser<br/>Part size, completed parts, missing parts<br/>Note (Browser): Browser skips completed parts"]
s192["Browser → API<br/>Request URLs for missing parts<br/>API → DB<br/>Confirm session still UPLOADING<br/>DB → API<br/>Session active"]
s195["API → Browser<br/>New signed URLs"]
s197{"Loop: Each missing part"}:::d
l197(["Loop finished"]):::c
s198["Browser → S3<br/>PUT missing part with<br/>provider-supported checksum<br/>S3 → Browser<br/>Opaque ETag and checksum result"]
end

subgraph process_D["D. Cancel or expire upload — independent terminal paths"]
pD(["D. Cancel or expire upload — independent terminal paths"]):::e
s206{"Creator requests cancellation"}:::d
s206_skip(["Optional path not taken"]):::c
s207["Browser → API<br/>DELETE /uploads/{uploadId}<br/>API → API<br/>Authenticate creator<br/>API → DB<br/>Guarded transition to CANCEL_PENDING<br/>Note (DB): Set cleanup_pending = true<br/>Persist ABORT_MULTIPART intent in the same transaction"]
s212{"Outcome?"}:::d
s213["DB → API<br/>Session reserved for cancellation<br/>API → S3<br/>Abort exact UploadId<br/>S3 → API<br/>Abort response<br/>API → S3<br/>Inspect exact multipart UploadId"]
s218{"Outcome?"}:::d
s219["S3 → API<br/>Multipart upload definitively absent<br/>API → DB<br/>Mark ABORTED, finish cleanup intent<br/>and cleanup_pending = false"]
s221["API → Browser<br/>Upload cancelled"]
s223["S3 → API<br/>Multipart upload still exists<br/>API → DB<br/>Keep CANCEL_PENDING<br/>and cleanup_pending = true"]
s225["API → Browser<br/>Cancellation accepted"]
s227["S3 → API<br/>Storage result is inconclusive<br/>Note (API/S3): Do not infer absence or delete<br/>from an unknown result<br/>API → DB<br/>Keep CANCEL_PENDING<br/>and cleanup_pending = true"]
s230["API → Browser<br/>Cancellation accepted"]
s233["DB → API<br/>Cancellation rejected"]
s234["API → Browser<br/>409 Upload can no longer be cancelled"]
s236["DB → API<br/>Existing terminal state"]
s237["API → Browser<br/>Return existing result"]
s240["Note (Browser): Cancelled flow ends here"]:::n
s243{"Scheduled upload expiration"}:::d
s243_skip(["Optional path not taken"]):::c
s244["API → DB<br/>Find expired UPLOADING sessions<br/>DB → API<br/>Expiration candidates"]
s247{"Loop: Each expiration candidate"}:::d
l247(["Loop finished"]):::c
s248["API → DB<br/>Guarded transition to EXPIRE_PENDING<br/>Note (DB): Set cleanup_pending = true<br/>Persist ABORT_MULTIPART intent in the same transaction"]
s251{"Outcome?"}:::d
s252["DB → API<br/>Session reserved for expiration<br/>API → S3<br/>Abort exact UploadId<br/>S3 → API<br/>Abort result<br/>API → S3<br/>Inspect exact multipart UploadId"]
s257{"Outcome?"}:::d
s258["S3 → API<br/>Multipart upload definitively absent<br/>API → DB<br/>Mark EXPIRED, finish cleanup intent<br/>and cleanup_pending = false"]
s261["S3 → API<br/>Multipart upload still exists<br/>API → DB<br/>Keep EXPIRE_PENDING<br/>and cleanup_pending = true"]
s264["S3 → API<br/>Storage result is inconclusive<br/>API → DB<br/>Keep EXPIRE_PENDING<br/>and cleanup_pending = true"]
s268["DB → API<br/>Skip candidate"]
end

subgraph process_E["E. Complete, recover, and verify upload"]
pE(["E. Complete, recover, and verify upload"]):::e
s275["Browser → API<br/>POST /uploads/{uploadId}/complete<br/>Note (Browser): Ordered part numbers,<br/>opaque ETags and part checksums<br/>API → API<br/>Authenticate creator and validate manifest syntax<br/>API → DB<br/>Authorize and acquire or reclaim completion lease<br/>Persist submitted manifest and hash before storage calls<br/>Note (DB): Guard UPLOADING to COMPLETING, or reclaim expired COMPLETING lease<br/>Increment completion version on reclaim, use saved manifest<br/>Record owner, lease expiry and reconciliation deadline<br/>DB → API<br/>State, saved manifest, exact storage identity,<br/>completion version, owner and review flag"]
s282{"Outcome?"}:::d
s283["API → Browser<br/>Existing media ID and status"]
s285["API → Browser<br/>Upload cannot be completed"]
s287["API → Browser<br/>409 Completion manifest conflict"]
s289["API → Browser<br/>202 Completion pending"]
s291["API → DB<br/>Keep COMPLETING and durably flag operator review<br/>Stop automatic completion submissions, retain objects"]
s292["API → Browser<br/>202 Completion pending"]
s294["API → S3<br/>Read final object attributes<br/>S3 → API<br/>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
s297{"Outcome?"}:::d
s298["API → API<br/>Verify size, media metadata,<br/>and provider checksum against saved manifest"]
s299{"Outcome?"}:::d
s300["Note (API/S3): Previous S3 completion succeeded<br/>but database update did not"]:::n
s301["API → DB<br/>Recover upload, job, and outbox transaction<br/>Note (DB): Require current completion version and owner<br/>Upload = UPLOADED, media = QUEUED<br/>Unique job and outbox event, clear operator-review flag"]
s303{"Outcome?"}:::d
s304["DB → API<br/>Recovery committed"]
s305["API → Browser<br/>202 Media QUEUED"]
s307["DB → API<br/>Commit failed or response lost<br/>Note (API/DB): Preserve object and reread database outcome<br/>Reconciliation retries the idempotent transaction"]
s309["API → Browser<br/>503 Retry completion request"]
s312["API → DB<br/>Atomically mark upload and media FAILED<br/>and persist exact DELETE_OBJECT cleanup intent<br/>API → S3<br/>Attempt deletion of positively identified invalid object<br/>API → DB<br/>Finish intent only if absence confirmed<br/>otherwise retain cleanup pending with backoff"]
s315["API → Browser<br/>Upload verification failed"]
s317["API → DB<br/>Keep COMPLETING and schedule reconciliation"]
s318["API → Browser<br/>202 Completion pending"]
s321{"Loop: Until every ListParts page is read or lookup becomes inconclusive or absent"}:::d
l321(["Loop finished"]):::c
s322["API → S3<br/>ListParts with continuation marker<br/>S3 → API<br/>VERIFIED_EXISTS page,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN"]
s325{"Outcome?"}:::d
s326["API → DB<br/>Keep COMPLETING and schedule reconciliation"]
s327["API → Browser<br/>202 Completion pending"]
s329["API → S3<br/>Recheck final object after multipart disappearance<br/>S3 → API<br/>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
s331{"Outcome?"}:::d
s332["API → API<br/>Verify size, metadata and checksum against saved manifest<br/>API → DB<br/>Recover upload, job, and outbox transaction<br/>Note (DB): Require current completion version and owner<br/>Upload = UPLOADED, media = QUEUED<br/>Unique job and outbox event, clear operator-review flag"]
s335{"Outcome?"}:::d
s336["API → Browser<br/>202 Media QUEUED"]
s338["API → Browser<br/>503 Retry completion request"]
s341["API → DB<br/>Atomically mark upload and media FAILED<br/>and persist exact DELETE_OBJECT cleanup intent<br/>API → S3<br/>Attempt deletion of positively identified invalid object<br/>API → DB<br/>Finish intent only if absence confirmed<br/>otherwise retain cleanup pending with backoff"]
s344["API → Browser<br/>Upload verification failed"]
s346["API → DB<br/>Keep COMPLETING and record unresolved completion outcome<br/>An older storage request may still be in flight"]
s347["API → Browser<br/>202 Completion pending"]
s350["API → API<br/>Validate part count, order, opaque ETags<br/>and checksums against saved manifest"]
s351{"Outcome?"}:::d
s352["API → DB<br/>Guarded return to UPLOADING, release claim<br/>Permit replacement manifest only in a new completion version"]
s353["API → Browser<br/>Missing or invalid parts"]
s355["API → DB<br/>Persist validated manifest and completion-call intent<br/>Require current owner, version, unexpired lease, deadline not reached and no review flag"]
s356{"Outcome?"}:::d
s357["API → API<br/>Stop without issuing storage completion<br/>Reread ownership and call-intent state"]
s358["API → Browser<br/>202 Completion pending"]
s360["API → S3<br/>CompleteMultipartUpload using saved manifest and exact UploadId<br/>S3 → API<br/>Completion response or ambiguous transport outcome<br/>API → API<br/>Parse response body, do not trust HTTP status alone<br/>Record definitive or ambiguous call outcome<br/>API → S3<br/>Read final object attributes"]
s364["S3 → API<br/>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
s365{"Outcome?"}:::d
s366["API → API<br/>Verify size, metadata and provider checksum<br/>API → DB<br/>Commit upload, job, and outbox<br/>Note (DB): Require current completion version and owner<br/>Upload = UPLOADED, media = QUEUED<br/>Unique job and outbox event, clear operator-review flag"]
s369{"Outcome?"}:::d
s370["DB → API<br/>Transaction committed"]
s371["API → Browser<br/>202 Media QUEUED"]
s373["DB → API<br/>Commit failed or response lost<br/>API → API<br/>Preserve object and reread database outcome"]
s375["API → Browser<br/>503 Retry completion request"]
s378["API → DB<br/>Atomically mark upload and media FAILED<br/>and persist exact DELETE_OBJECT cleanup intent<br/>API → S3<br/>Attempt deletion of positively identified invalid object<br/>API → DB<br/>Finish intent only if absence confirmed<br/>otherwise retain cleanup pending with backoff"]
s381["API → Browser<br/>Upload verification failed"]
s383["API → DB<br/>Keep COMPLETING and schedule reconciliation<br/>Do not infer failure from disappearance or timeout"]
s384["API → Browser<br/>202 Completion pending"]
s390["API → DB<br/>Keep COMPLETING and schedule reconciliation<br/>Note (API/S3): Do not inspect multipart state<br/>or delete after an unknown object lookup"]
s392["API → Browser<br/>202 Completion pending"]
end

subgraph process_F["F. Dispatch processing job through transactional outbox"]
pF(["F. Dispatch processing job through transactional outbox"]):::e
s398{"Loop: Each due publishable outbox event"}:::d
l398(["Loop finished"]):::c
s399["Dispatcher → DB<br/>Claim event with dispatcher lease<br/>where available_at is at or before database time<br/>DB → Dispatcher<br/>Event ID, job ID and payload<br/>Dispatcher → RabbitMQ<br/>Publish persistent message with mandatory routing<br/>Note (Dispatcher/RabbitMQ): Durable exchange and queue<br/>Explicit routing key and binding<br/>Stable event ID and job ID"]
s405{"Outcome?"}:::d
s406["RabbitMQ → Dispatcher<br/>ACK and routing outcome accepted"]
s408["Dispatcher → DB<br/>Mark event PUBLISHED"]
s410{"Outcome?"}:::d
s411["Note (Dispatcher/DB): Event may be published again<br/>consumer must be idempotent"]:::n
s413["DB → Dispatcher<br/>Event PUBLISHED"]
s416["RabbitMQ → Dispatcher<br/>Returned message<br/>Dispatcher → DB<br/>Release lease and schedule retry"]
s419["RabbitMQ → Dispatcher<br/>Publication rejected<br/>Dispatcher → DB<br/>Release lease and schedule retry"]
s422["RabbitMQ → Dispatcher<br/>Publication outcome unknown<br/>Dispatcher → DB<br/>Release lease and schedule retry"]
end

subgraph process_G["G. Deliver and claim processing job"]
pG(["G. Deliver and claim processing job"]):::e
s429["RabbitMQ → Worker<br/>Deliver processing message<br/>Note (RabbitMQ): Delivery remains unacknowledged<br/>until a durable outcome<br/>Note (RabbitMQ/Worker): Manual acknowledgement policy<br/>Prefetch equals worker concurrency<br/>Consumer timeout exceeds measured maximum duration<br/>Unexpected redelivery is controlled by fencing<br/>Worker → DB<br/>Atomically check due time and shared attempt limit<br/>then claim job and create attempt<br/>Note (DB): One configured maximum total attempt count across G, H and L<br/>Increment once only on successful claim below the limit<br/>DB → Worker<br/>Job state, attempt ID,<br/>lease version and lease result"]
s438{"Outcome?"}:::d
s439["Worker → RabbitMQ<br/>ACK duplicate delivery"]
s441["Worker → RabbitMQ<br/>ACK duplicate delivery<br/>Note (Worker/DB): Active worker continues<br/>stale-lease recovery handles abandonment"]
s444["Worker → RabbitMQ<br/>ACK early duplicate, durable due outbox event remains"]
s446["Worker → DB<br/>Atomically mark FAILED and persist operator-review outcome<br/>Do not create attempt or retry event"]
s447{"Outcome?"}:::d
s448["Worker → RabbitMQ<br/>ACK delivery after durable failure"]
s450["Worker → RabbitMQ<br/>Do not ACK and allow redelivery"]
s453["Note (DB): Attempt ID<br/>Lease version<br/>Lease owner<br/>Lease expiry<br/>Attempt count"]:::n
s454["Note (Worker/RabbitMQ): Processing durations are measured<br/>before final timeout values are chosen"]:::n
s456(["Run both routines concurrently"]):::p
s456_join(["Both routines ended"]):::p
s457["Worker → Worker<br/>Start renewal immediately after claim<br/>Note (Worker): Renew at a configured fraction<br/>of the lease duration"]
s460{"Loop: Until the processing attempt ends"}:::d
l460(["Loop finished"]):::c
s461["Worker → DB<br/>Renew using job ID, attempt ID,<br/>and lease version"]
s463{"Outcome?"}:::d
s464["DB → Worker<br/>Lease extended"]
s466["DB → Worker<br/>Renewal outcome inconclusive<br/>Worker → Worker<br/>Retry renewal with bounded backoff"]
s469["DB → Worker<br/>Renewal rejected or unavailable<br/>Worker → Worker<br/>Cancel processing context<br/>Note (Worker): Stop FFmpeg and S3 output operations<br/>Do not commit terminal state or schedule retry"]
s474["Worker → Worker<br/>Stop renewal when attempt context ends"]
s476["Note (Worker/DB): Every progress and terminal write<br/>requires the current attempt ID and lease version"]:::n
s477["Worker → DB<br/>Progress = INSPECTING<br/>Worker → S3<br/>Read private original video<br/>S3 → Worker<br/>Source video stream<br/>Worker → Worker<br/>Calculate canonical SHA-256 while reading"]
s481["Worker → DB<br/>Save canonical checksum using lease version<br/>Worker → Worker<br/>Inspect source with ffprobe<br/>Note (Worker): Integrity hashing is separate from ffprobe<br/>Container, codecs, duration,<br/>dimensions, frame rate and audio"]
s486{"Outcome?"}:::d
s487["Worker → DB<br/>Conditionally mark FAILED<br/>Note (DB): Require current attempt ID<br/>and lease version"]
s490{"Outcome?"}:::d
s491["DB → Worker<br/>Permanent failure committed<br/>Worker → RabbitMQ<br/>ACK permanent failure"]
s494["DB → Worker<br/>Update rejected<br/>Worker → RabbitMQ<br/>ACK stale attempt"]
s498["Worker → DB<br/>Save source metadata using lease version<br/>DB → Worker<br/>Source metadata stored"]
end

subgraph process_H["H. Transcode and generate attempt-specific outputs"]
pH(["H. Transcode and generate attempt-specific outputs"]):::e
s503["Worker → DB<br/>Progress = TRANSCODING<br/>Worker → Worker<br/>Select output renditions<br/>Worker → Worker<br/>Transcode video and audio<br/>Worker → Worker<br/>Generate HLS master playlist"]
s507["Worker → Worker<br/>Generate rendition playlists<br/>Worker → Worker<br/>Generate poster and thumbnails<br/>Worker → DB<br/>Progress = UPLOADING_OUTPUTS"]
s512{"Loop: Each required rendition or artifact"}:::d
l512(["Loop finished"]):::c
s513["Worker → S3<br/>PUT media/{mediaId}/attempts/{attemptId}/..."]
s515{"Outcome?"}:::d
s516["S3 → Worker<br/>Upload successful"]
s518["S3 → Worker<br/>Upload error<br/>Note (Worker): Required output incomplete"]
s523["Worker → DB<br/>Progress = VERIFYING_OUTPUTS<br/>Worker → S3<br/>Verify attempt output inventory<br/>S3 → Worker<br/>FOUND inventory,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN<br/>Worker → Worker<br/>Validate HLS manifests and references"]
s529{"Outcome?"}:::d
s530["Worker → DB<br/>Progress = FINALIZING<br/>Worker → DB<br/>Commit active version and READY<br/>Note (DB): Require current attempt ID<br/>and lease version<br/>Save attempt prefix<br/>and output metadata"]
s535{"Outcome?"}:::d
s536["DB → Worker<br/>READY committed"]
s537["Worker → RabbitMQ<br/>ACK completed job"]
s539["DB → Worker<br/>READY rejected by fencing<br/>Worker → S3<br/>Leave stale attempt for cleanup<br/>Worker → RabbitMQ<br/>ACK stale delivery"]
s544["Worker → DB<br/>Resolve failure using attempt ID<br/>and lease version<br/>Note (DB): Use the shared maximum total attempt count<br/>Attempt counter is not incremented while scheduling retry"]
s547{"Outcome?"}:::d
s548["DB → Worker<br/>Failure update rejected by fencing<br/>Note (Worker): Stop without changing job state<br/>or scheduling a retry<br/>Worker → S3<br/>Leave stale attempt for cleanup<br/>Worker → RabbitMQ<br/>ACK stale delivery"]
s553["DB → Worker<br/>Commit RETRYING, next-attempt time<br/>and retry outbox event atomically"]
s554["Worker → RabbitMQ<br/>ACK original delivery<br/>Note (Dispatcher/RabbitMQ): Dispatcher publishes retry later<br/>Next claim increments attempt count"]
s557["DB → Worker<br/>Commit FAILED using current fencing values<br/>Worker → RabbitMQ<br/>Reject without requeue<br/>Note (RabbitMQ): RabbitMQ routes message<br/>to dead-letter queue"]
s561["DB → Worker<br/>Failure outcome is not durable<br/>Worker → RabbitMQ<br/>Do not ACK and allow redelivery"]
end

subgraph process_I["I. Creator status polling runs independently during dispatch and processing"]
pI(["I. Creator status polling runs independently during dispatch and processing"]):::e
s571{"Loop: While media is not READY or FAILED"}:::d
l571(["Loop finished"]):::c
s572["Browser → API<br/>GET /media/{mediaId}/status<br/>API → API<br/>Authenticate creator<br/>API → DB<br/>Read media and processing state<br/>DB → API<br/>State, milestone and safe progress"]
s576["API → Browser<br/>QUEUED, PROCESSING,<br/>RETRYING, READY or FAILED"]
s579{"Outcome?"}:::d
s580["API → Browser<br/>READY with poster and video metadata"]
s582["API → Browser<br/>FAILED with creator-safe error code"]
end

subgraph process_J["J. Creator reviews and publishes content"]
pJ(["J. Creator reviews and publishes content"]):::e
s587{"Creator requests publication"}:::d
s587_skip(["Optional path not taken"]):::c
s588["Browser → API<br/>POST /content/{contentId}/publish<br/>API → API<br/>Authenticate creator<br/>API → DB<br/>Load platform permission and content state<br/>DB → API<br/>Ownership, role, media and access rules"]
s593{"Outcome?"}:::d
s594["API → Browser<br/>403 Forbidden"]
s596["API → Browser<br/>409 Media is not ready"]
s598["API → Browser<br/>422 Publication requirements not met"]
s600["API → DB<br/>Guarded transition DRAFT to PUBLISHED<br/>DB → API<br/>Content PUBLISHED"]
s602["API → Browser<br/>Content published"]
end

subgraph process_K["K. Scheduled upload reconciliation — independent workflow"]
pK(["K. Scheduled upload reconciliation — independent workflow"]):::e
s608["API → DB<br/>Find initialization reservations<br/>whose leases have expired<br/>DB → API<br/>Expired initialization attempts only<br/>Note (API/DB): Active initialization leases<br/>are never cleanup candidates"]
s612{"Loop: Each expired initialization attempt"}:::d
l612(["Loop finished"]):::c
s613{"Outcome?"}:::d
s614["API → S3<br/>Inspect exact UploadId<br/>S3 → API<br/>VERIFIED_EXISTS,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN"]
s617{"Outcome?"}:::d
s618["API → DB<br/>Recover session and mark UPLOADING"]
s620["API → DB<br/>Mark INITIALIZING_RETRYABLE"]
s622["Note (API/S3): Preserve the recoverable state<br/>and do not abort"]:::n
s623["API → DB<br/>Retain for reconciliation retry"]
s626["API → S3<br/>List multipart sessions for the<br/>attempt-specific object key<br/>S3 → API<br/>VERIFIED_EXISTS list,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN"]
s629{"Outcome?"}:::d
s630["API → DB<br/>Mark INITIALIZING_RETRYABLE"]
s632["Note (API/S3): Do not infer absence<br/>or delete anything"]:::n
s633["API → DB<br/>Retain for reconciliation retry"]
s635["Note (API/S3): Never choose one and associate it<br/>using the object key alone"]:::n
s637{"Loop: Each unassociated UploadId"}:::d
l637(["Loop finished"]):::c
s638["API → DB<br/>Persist deduplicated ABORT_MULTIPART intent for exact orphan<br/>API → S3<br/>Abort exact orphaned UploadId<br/>S3 → API<br/>Abort response<br/>API → S3<br/>Inspect that exact UploadId"]
s642["S3 → API<br/>CONFIRMED_NOT_FOUND,<br/>VERIFIED_EXISTS, or UNKNOWN"]
s645["API → DB<br/>Mark INITIALIZING_RETRYABLE<br/>and retain cleanup pending as needed"]
s650["API → DB<br/>Find stale COMPLETING sessions and review-flagged sessions due for read-only checks<br/>DB → API<br/>Completion candidates"]
s653{"Loop: Each stale completion"}:::d
l653(["Loop finished"]):::c
s654["API → DB<br/>Acquire expired completion lease using database time<br/>Increment version and load saved manifest, call intents and deadline"]
s655{"Outcome?"}:::d
s656["API → API<br/>Skip candidate, do not mutate storage"]
s658["API → DB<br/>Preserve COMPLETING and flag internal inconsistency for operator review<br/>Note (API/S3): Do not submit completion or delete without verification inputs"]
s661["DB → API<br/>Current owner and version, manifest and exact storage identity<br/>API → DB<br/>If deadline reached, persist operator-review flag<br/>and stop automatic completion submissions<br/>API → S3<br/>Read final object attributes<br/>S3 → API<br/>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
s665{"Outcome?"}:::d
s666["API → API<br/>Verify size, media metadata and provider checksum against saved manifest"]
s667{"Outcome?"}:::d
s668["API → DB<br/>Recover UPLOADED, job and outbox<br/>Note (DB): Fenced transaction, unique job and event<br/>Clear review flag only after verified recovery"]
s671["API → DB<br/>Atomically mark upload and media FAILED<br/>and persist exact DELETE_OBJECT cleanup intent<br/>API → S3<br/>Attempt deletion of positively identified invalid object<br/>API → DB<br/>Finish intent only if absence confirmed<br/>otherwise retain cleanup pending with backoff"]
s675["API → DB<br/>Keep COMPLETING and schedule non-destructive recheck"]
s678["API → DB<br/>Preserve COMPLETING and objects, retain operator review<br/>Schedule only non-destructive storage checks"]
s680["API → S3<br/>Inspect exact multipart UploadId and read all part pages<br/>S3 → API<br/>VERIFIED_EXISTS, CONFIRMED_NOT_FOUND, or UNKNOWN"]
s682{"Outcome?"}:::d
s683["API → API<br/>Validate stored manifest against uploaded parts"]
s684{"Outcome?"}:::d
s685["API → DB<br/>Fenced return to UPLOADING with creator-safe error<br/>Release claim, allow new manifest only in a new version"]
s687["API → DB<br/>Persist validated manifest and completion-call intent<br/>Require current owner, version, unexpired lease, deadline not reached and no review flag"]
s688{"Outcome?"}:::d
s689["API → API<br/>Stop without issuing completion, reread guarded intent"]
s691["API → S3<br/>CompleteMultipartUpload using saved manifest and exact UploadId<br/>S3 → API<br/>Completion response or ambiguous transport outcome<br/>API → API<br/>Parse body and record call outcome, HTTP status alone is insufficient<br/>API → S3<br/>Read final object attributes"]
s695["S3 → API<br/>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
s696{"Outcome?"}:::d
s697["API → API<br/>Verify size, metadata and checksum against saved manifest"]
s698["API → DB<br/>Recover UPLOADED, job and outbox"]
s700["API → DB<br/>Atomically mark upload and media FAILED<br/>and persist exact DELETE_OBJECT cleanup intent<br/>API → S3<br/>Attempt deletion of positively identified invalid object<br/>API → DB<br/>Finish intent only if absence confirmed<br/>otherwise retain cleanup pending with backoff"]
s704["API → DB<br/>Keep COMPLETING and schedule non-destructive recheck"]
s709["API → S3<br/>Recheck final object after multipart disappearance<br/>S3 → API<br/>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
s711{"Outcome?"}:::d
s712["API → API<br/>Verify size, metadata and checksum against saved manifest"]
s713["API → DB<br/>Recover UPLOADED, job and outbox"]
s715["API → DB<br/>Atomically mark upload and media FAILED<br/>and persist exact DELETE_OBJECT cleanup intent<br/>API → S3<br/>Attempt deletion of positively identified invalid object<br/>API → DB<br/>Finish intent only if absence confirmed<br/>otherwise retain cleanup pending with backoff"]
s719["API → DB<br/>Preserve COMPLETING and unresolved call intents<br/>Do not fail while an earlier request may be in flight"]
s722["API → DB<br/>Keep COMPLETING and schedule non-destructive recheck"]
s725["API → DB<br/>Preserve COMPLETING and retry non-destructive object lookup<br/>Note (API/S3): Do not inspect multipart state or delete any object"]
s728["Note (API/DB): Recovery commits, reopening and review updates are fenced<br/>Failed or uncertain database commits are reread and retried idempotently<br/>Missing manifest is an internal inconsistency: flag review and preserve objects"]:::n
end

subgraph process_L["L. Scheduled processing recovery and cleanup — independent workflow"]
pL(["L. Scheduled processing recovery and cleanup — independent workflow"]):::e
s734["API → DB<br/>Find expired processing leases<br/>DB → API<br/>Stale processing attempts"]
s737{"Loop: Each stale processing attempt"}:::d
l737(["Loop finished"]):::c
s738["API → DB<br/>Atomically fence expired attempt and check shared attempt limit<br/>Note (DB): Require expired lease version and database time<br/>Do not increment attempt count during recovery"]
s740{"Outcome?"}:::d
s741["API → DB<br/>Fence expired attempt and create retry transaction<br/>Note (DB): Atomically mark RETRYING and create one due retry outbox event"]
s744["API → DB<br/>Atomically mark FAILED and persist operator-review outcome<br/>Create no retry event or attempt<br/>Note (API/RabbitMQ): Recovery owns no broker delivery and cannot reject one<br/>Later duplicate deliveries observe FAILED and are acknowledged"]
s747["API → API<br/>Skip or retry recovery, do not schedule uncommitted work"]
s751["API → DB<br/>Find abandoned attempt prefixes<br/>DB → API<br/>Non-active attempt IDs<br/>API → DB<br/>Persist deduplicated DELETE_ATTEMPT_PREFIX intents<br/>only for fenced, abandoned, non-active outputs"]
s755{"Loop: Each abandoned attempt"}:::d
l755(["Loop finished"]):::c
s756["API → DB<br/>Claim prefix cleanup intent and reconfirm fenced abandoned eligibility"]
s757{"Outcome?"}:::d
s758["API → S3<br/>Delete attempt-specific objects<br/>S3 → API<br/>Deletion response<br/>API → S3<br/>Inspect exact attempt prefix<br/>S3 → API<br/>CONFIRMED_NOT_FOUND,<br/>VERIFIED_EXISTS, or UNKNOWN"]
s763{"Outcome?"}:::d
s764["API → DB<br/>Record cleanup complete and finish prefix intent"]
s766["API → DB<br/>Keep cleanup pending"]
s769["API → DB<br/>Retain intent for reconciliation without deleting"]
s773["API → DB<br/>Claim due typed cleanup intents with a cleanup lease<br/>Note (DB): Includes cancellation, expiration, initialization orphans,<br/>FAILED original deletions and abandoned output prefixes<br/>DB → API<br/>Operation, exact target, cleanup identity and lease"]
s777{"Loop: Each leased cleanup intent"}:::d
l777(["Loop finished"]):::c
s778["API → DB<br/>Reconfirm cleanup lease and target eligibility"]
s779{"Outcome?"}:::d
s780["API → DB<br/>Preserve intent for reconciliation, do not delete or abort"]
s782{"Outcome?"}:::d
s783["API → S3<br/>Abort exact provider, bucket, key and UploadId<br/>API → S3<br/>Inspect that exact multipart UploadId"]
s786["API → S3<br/>Delete exact positively identified invalid object and version<br/>API → S3<br/>Inspect that exact object or version"]
s789["API → S3<br/>Delete only fenced abandoned attempt prefix<br/>API → S3<br/>Inspect exact prefix"]
s792["S3 → API<br/>CONFIRMED_NOT_FOUND, VERIFIED_EXISTS, or UNKNOWN"]
s793{"Outcome?"}:::d
s794["API → DB<br/>Finish intent using cleanup lease<br/>Clear cleanup_pending only when all target intents finished<br/>Note (DB): Cancellation becomes ABORTED, expiration becomes EXPIRED<br/>Invalid media stays FAILED, cleanup does not republish or recover it"]
s797["API → DB<br/>Retain intent with bounded backoff and last outcome<br/>Do not treat timeout or unknown result as deletion"]
s802["S3 → S3<br/>Lifecycle rule aborts old incomplete multipart uploads<br/>Note (S3): Final safety net for orphaned<br/>multipart uploads<br/>API → DB<br/>Archive old published outbox events<br/>API → DB<br/>Report dead-letter jobs and durable operator-review outcomes<br/>Note (API/S3): Database state, S3 objects, processing attempts,<br/>outbox events and RabbitMQ messages are reconciled idempotently"]
end

s20-->s22
s22-->s23
s23-->s24
s24-->s25
pA-->s29
s29-->s36
s36-->|"Authentication or authorization fails"|s37
s36-->|"Creator authorized"|s39
s39-->s41
s41-->|"Invalid file or quota exceeded"|s42
s41-->|"Request valid"|s44
s44-->s48
s48-->|"Same key used for different request"|s49
s49-->s50
s48-->|"Existing usable or completed session"|s52
s52-->s53
s48-->|"Existing initialization lease is active"|s55
s55-->s56
s48-->|"New or retryable initialization claimed"|s58
s58-->s63
s63-->s69
s69-->|"S3 initialization fails or outcome is unknown"|s70
s70-->s72
s69-->|"S3 initialization fails permanently"|s74
s74-->s76
s69-->|"S3 upload created"|s78
s78-->s82
s82-->|"Database acknowledges update"|s83
s83-->s84
s82-->|"Database response is absent or ambiguous"|s86
s86-->s89
s89-->|"PostgreSQL stores the exact UploadId"|s90
s90-->s91
s89-->|"PostgreSQL confirms UploadId was not recorded"|s93
s93-->s97
s97-->|"Abort is definitively confirmed"|s98
s97-->|"Abort outcome is unknown"|s101
s98-->s105
s101-->s105
s89-->|"PostgreSQL reread is unavailable"|s107
s107-->s110
pB-->s120
s120-->|"Finished"|l120
s120-->|"Run / continue"|s121
s121-->s128
s128-->|"Session unauthorized"|s129
s128-->|"Session expired, aborted, or failed"|s131
s128-->|"Session not UPLOADING"|s133
s128-->|"Session active"|s135
s135-->s136
s136-->s138
s138-->|"Finished"|l138
s138-->|"Run / continue"|s139
s139-->s141
s141-->|"Part accepted"|s142
s141-->|"Signed URL expired"|s145
s145-->s147
s141-->|"Transient upload failure"|s149
s142-->|"Recheck"|s138
s147-->|"Recheck"|s138
s149-->|"Recheck"|s138
l138-->s154
s129-->|"Recheck"|s120
s131-->|"Recheck"|s120
s133-->|"Recheck"|s120
s154-->|"Recheck"|s120
pC-->s160
s160-->|"No"|s160_skip
s160-->|"Yes"|s161
s161-->s163
s163-->s167
s167-->s171
s171-->s179
s179-->|"Selected file does not match"|s180
s179-->|"Selected file matches"|s182
s182-->|"Finished"|l182
s182-->|"Run / continue"|s183
s183-->|"Recheck"|s182
l182-->s187
s187-->s188
s188-->s192
s192-->s195
s195-->s197
s197-->|"Finished"|l197
s197-->|"Run / continue"|s198
s198-->|"Recheck"|s197
pD-->s206
s206-->|"No"|s206_skip
s206-->|"Yes"|s207
s207-->s212
s212-->|"Transition accepted"|s213
s213-->s218
s218-->|"CONFIRMED_NOT_FOUND"|s219
s219-->s221
s218-->|"VERIFIED_EXISTS"|s223
s223-->s225
s218-->|"UNKNOWN"|s227
s227-->s230
s212-->|"Session is COMPLETING or UPLOADED"|s233
s233-->s234
s212-->|"Session already terminal"|s236
s236-->s237
s221-->s240
s225-->s240
s230-->s240
s234-->s240
s237-->s240
pD-->s243
s243-->|"No"|s243_skip
s243-->|"Yes"|s244
s244-->s247
s247-->|"Finished"|l247
s247-->|"Run / continue"|s248
s248-->s251
s251-->|"Transition accepted"|s252
s252-->s257
s257-->|"CONFIRMED_NOT_FOUND"|s258
s257-->|"VERIFIED_EXISTS"|s261
s257-->|"UNKNOWN"|s264
s251-->|"State changed concurrently"|s268
s258-->|"Recheck"|s247
s261-->|"Recheck"|s247
s264-->|"Recheck"|s247
s268-->|"Recheck"|s247
pE-->s275
s275-->s282
s282-->|"Upload already UPLOADED or processing"|s283
s282-->|"Upload ABORTED, EXPIRED, or FAILED"|s285
s282-->|"Submitted manifest conflicts with active saved manifest"|s287
s282-->|"Another completion attempt is active"|s289
s282-->|"Review flag set or reconciliation deadline reached"|s291
s291-->s292
s282-->|"Completion claim acquired"|s294
s294-->s297
s297-->|"FOUND"|s298
s298-->s299
s299-->|"Verification is VALID"|s300
s300-->s301
s301-->s303
s303-->|"Recovery transaction succeeds"|s304
s304-->s305
s303-->|"Recovery transaction fails"|s307
s307-->s309
s299-->|"Verification is INVALID"|s312
s312-->s315
s299-->|"Verification is UNKNOWN"|s317
s317-->s318
s297-->|"CONFIRMED_NOT_FOUND"|s321
s321-->|"Finished"|l321
s321-->|"Run / continue"|s322
s322-->|"Recheck"|s321
l321-->s325
s325-->|"Multipart lookup is UNKNOWN"|s326
s326-->s327
s325-->|"Multipart upload is CONFIRMED_NOT_FOUND"|s329
s329-->s331
s331-->|"Recheck FOUND and verification is VALID"|s332
s332-->s335
s335-->|"Recovery transaction succeeds"|s336
s335-->|"Recovery transaction failed or outcome unknown"|s338
s331-->|"Recheck FOUND and verification is INVALID"|s341
s341-->s344
s331-->|"Recheck absent or lookup or verification UNKNOWN"|s346
s346-->s347
s325-->|"Multipart upload is VERIFIED_EXISTS"|s350
s350-->s351
s351-->|"Parts missing or invalid"|s352
s352-->s353
s351-->|"Parts valid"|s355
s355-->s356
s356-->|"Completion-call guard rejected or database outcome unknown"|s357
s357-->s358
s356-->|"Completion-call intent confirmed"|s360
s360-->s364
s364-->s365
s365-->|"FOUND and verification is VALID"|s366
s366-->s369
s369-->|"Transaction succeeds"|s370
s370-->s371
s369-->|"Transaction fails after S3 success"|s373
s373-->s375
s365-->|"FOUND and verification is INVALID"|s378
s378-->s381
s365-->|"Object absent or lookup or verification UNKNOWN"|s383
s383-->s384
s297-->|"UNKNOWN"|s390
s390-->s392
pF-->s398
s398-->|"Finished"|l398
s398-->|"Run / continue"|s399
s399-->s405
s405-->|"Positive publisher confirm and no mandatory return"|s406
s406-->s408
s408-->s410
s410-->|"Dispatcher crashes before marking published"|s411
s410-->|"Published state saved"|s413
s405-->|"Mandatory return reports unroutable message"|s416
s405-->|"Publisher sends NACK"|s419
s405-->|"Confirm timeout or connection loss"|s422
s411-->|"Recheck"|s398
s413-->|"Recheck"|s398
s416-->|"Recheck"|s398
s419-->|"Recheck"|s398
s422-->|"Recheck"|s398
pG-->s429
s429-->s438
s438-->|"Job already READY or permanently FAILED"|s439
s438-->|"Another worker owns a valid lease"|s441
s438-->|"Job not due yet"|s444
s438-->|"Attempt limit exhausted before claim"|s446
s446-->s447
s447-->|"Failure transaction committed"|s448
s447-->|"Database transaction failed"|s450
s438-->|"Job claim acquired"|s453
s453-->s454
s454-->s456
s456-->|"Independent lease-renewal routine"|s457
s457-->s460
s460-->|"Finished"|l460
s460-->|"Run / continue"|s461
s461-->s463
s463-->|"Renewal accepted"|s464
s463-->|"Transient failure and retry budget remains"|s466
s463-->|"Ownership cannot be reconfirmed after retries"|s469
s464-->|"Recheck"|s460
s466-->|"Recheck"|s460
s469-->|"Recheck"|s460
l460-->s474
s474-->s456_join
s456-->|"Fenced processing attempt"|s476
s476-->s477
s477-->s481
s481-->s486
s486-->|"Source corrupt, unsupported, or over limits"|s487
s487-->s490
s490-->|"Worker still owns lease"|s491
s490-->|"Worker lease is stale"|s494
s486-->|"Source accepted"|s498
s498-->pH
pH-->s503
s503-->s507
s507-->s512
s512-->|"Finished"|l512
s512-->|"Run / continue"|s513
s513-->s515
s515-->|"Artifact stored"|s516
s515-->|"Storage failure"|s518
s516-->|"Recheck"|s512
s518-->|"Recheck"|s512
l512-->s523
s523-->s529
s529-->|"Inventory FOUND and all required outputs verify"|s530
s530-->s535
s535-->|"Current attempt owns lease"|s536
s536-->s537
s535-->|"Attempt lost lease"|s539
s529-->|"Output absent, invalid, or lookup UNKNOWN"|s544
s544-->s547
s547-->|"Worker no longer owns lease"|s548
s547-->|"Current attempt and retries remain"|s553
s553-->s554
s547-->|"Current attempt and retry limit exhausted"|s557
s547-->|"Database transaction fails"|s561
s491-->s456_join
s494-->s456_join
s537-->s456_join
s539-->s456_join
s548-->s456_join
s554-->s456_join
s557-->s456_join
s561-->s456_join
s491-. "Attempt context ends: stop renewal" .->l460
s494-. "Attempt context ends: stop renewal" .->l460
s537-. "Attempt context ends: stop renewal" .->l460
s539-. "Attempt context ends: stop renewal" .->l460
s548-. "Attempt context ends: stop renewal" .->l460
s554-. "Attempt context ends: stop renewal" .->l460
s557-. "Attempt context ends: stop renewal" .->l460
s561-. "Attempt context ends: stop renewal" .->l460
pI-->s571
s571-->|"Finished"|l571
s571-->|"Run / continue"|s572
s572-->s576
s576-->|"Recheck"|s571
l571-->s579
s579-->|"Processing completed"|s580
s579-->|"Processing failed"|s582
pJ-->s587
s587-->|"No"|s587_skip
s587-->|"Yes"|s588
s588-->s593
s593-->|"Creator lacks publishing permission"|s594
s593-->|"Media is not READY"|s596
s593-->|"Content metadata or access rules invalid"|s598
s593-->|"Publication valid"|s600
s600-->s602
pK-->s608
s608-->s612
s612-->|"Finished"|l612
s612-->|"Run / continue"|s613
s613-->|"Database stores an exact UploadId"|s614
s614-->s617
s617-->|"VERIFIED_EXISTS"|s618
s617-->|"CONFIRMED_NOT_FOUND"|s620
s617-->|"UNKNOWN"|s622
s622-->s623
s613-->|"Database has no UploadId"|s626
s626-->s629
s629-->|"CONFIRMED_NOT_FOUND"|s630
s629-->|"UNKNOWN"|s632
s632-->s633
s629-->|"VERIFIED_EXISTS with orphan UploadIds"|s635
s635-->s637
s637-->|"Finished"|l637
s637-->|"Run / continue"|s638
s638-->s642
s642-->|"Recheck"|s637
l637-->s645
s618-->|"Recheck"|s612
s620-->|"Recheck"|s612
s623-->|"Recheck"|s612
s630-->|"Recheck"|s612
s633-->|"Recheck"|s612
s645-->|"Recheck"|s612
l612-->s650
s650-->s653
s653-->|"Finished"|l653
s653-->|"Run / continue"|s654
s654-->s655
s655-->|"Another completion owner has a valid lease or claim lost"|s656
s655-->|"Stored completion manifest is missing"|s658
s655-->|"Recovery claim acquired"|s661
s661-->s665
s665-->|"FOUND"|s666
s666-->s667
s667-->|"Verification is VALID"|s668
s667-->|"Verification is INVALID"|s671
s667-->|"Verification is UNKNOWN"|s675
s665-->|"CONFIRMED_NOT_FOUND and operator-review flag set"|s678
s665-->|"CONFIRMED_NOT_FOUND and automatic recovery permitted"|s680
s680-->s682
s682-->|"VERIFIED_EXISTS"|s683
s683-->s684
s684-->|"Parts missing or invalid"|s685
s684-->|"Stored manifest is valid"|s687
s687-->s688
s688-->|"Completion-call guard rejected or database outcome unknown"|s689
s688-->|"Completion-call intent confirmed"|s691
s691-->s695
s695-->s696
s696-->|"FOUND and verification is VALID"|s697
s697-->s698
s696-->|"FOUND and verification is INVALID"|s700
s696-->|"Absent or lookup or verification UNKNOWN"|s704
s682-->|"Multipart upload is CONFIRMED_NOT_FOUND"|s709
s709-->s711
s711-->|"Recheck FOUND and verification is VALID"|s712
s712-->s713
s711-->|"Recheck FOUND and verification is INVALID"|s715
s711-->|"Absent or lookup or verification UNKNOWN"|s719
s682-->|"Multipart lookup is UNKNOWN"|s722
s665-->|"Object lookup is UNKNOWN"|s725
s668-->s728
s671-->s728
s675-->s728
s678-->s728
s685-->s728
s689-->s728
s698-->s728
s700-->s728
s704-->s728
s713-->s728
s715-->s728
s719-->s728
s722-->s728
s725-->s728
s656-->|"Recheck"|s653
s658-->|"Recheck"|s653
s728-->|"Recheck"|s653
pL-->s734
s734-->s737
s737-->|"Finished"|l737
s737-->|"Run / continue"|s738
s738-->s740
s740-->|"Retries remain under the shared limit"|s741
s740-->|"Attempt limit exhausted"|s744
s740-->|"Lease changed or recovery transaction failed"|s747
s741-->|"Recheck"|s737
s744-->|"Recheck"|s737
s747-->|"Recheck"|s737
l737-->s751
s751-->s755
s755-->|"Finished"|l755
s755-->|"Run / continue"|s756
s756-->s757
s757-->|"Prefix cleanup lease and abandoned eligibility confirmed"|s758
s758-->s763
s763-->|"CONFIRMED_NOT_FOUND"|s764
s763-->|"VERIFIED_EXISTS or UNKNOWN"|s766
s757-->|"Prefix lease lost or eligibility unknown"|s769
s764-->|"Recheck"|s755
s766-->|"Recheck"|s755
s769-->|"Recheck"|s755
l755-->s773
s773-->s777
s777-->|"Finished"|l777
s777-->|"Run / continue"|s778
s778-->s779
s779-->|"Target is active, ownership changed, or eligibility unknown"|s780
s779-->|"Cleanup target eligible"|s782
s782-->|"Operation is ABORT_MULTIPART"|s783
s782-->|"Operation is DELETE_OBJECT"|s786
s782-->|"Operation is DELETE_ATTEMPT_PREFIX"|s789
s783-->s792
s786-->s792
s789-->s792
s792-->s793
s793-->|"CONFIRMED_NOT_FOUND"|s794
s793-->|"VERIFIED_EXISTS or UNKNOWN"|s797
s780-->|"Recheck"|s777
s794-->|"Recheck"|s777
s797-->|"Recheck"|s777
l777-->s802
browser-. "New upload" .->pA
browser-. "Interrupted upload selected" .->pC
browser-. "Creator requests cancellation" .->pD
browser-. "Creator submits completion" .->pE
browser-. "Creator views media progress" .->pI
browser-. "Creator requests publication" .->pJ
scheduler-. "Scheduled expiration" .->pD
scheduler-. "Due work" .->pF
scheduler-. "Due work" .->pK
scheduler-. "Due work" .->pL
s84-. "New UPLOADING session" .->pB
s91-. "New UPLOADING session" .->pB
s72-. "Creator retries same key" .->pA
s105-. "Creator retries same key" .->pA
s305-. "Outbox event becomes due" .->pF
s336-. "Outbox event becomes due" .->pF
s371-. "Outbox event becomes due" .->pF
s353-. "Creator supplies missing parts" .->pB
s309-. "Client retries completion" .->pE
s338-. "Client retries completion" .->pE
s375-. "Client retries completion" .->pE
s406-. "Accepted message delivered asynchronously" .->pG
s553-. "Retry outbox event becomes due" .->pF
s536-. "Creator reviews and chooses publication" .->pJ
s618-. "Creator continues upload" .->pB
s668-. "Recovered outbox event becomes due" .->pF
s698-. "Recovered outbox event becomes due" .->pF
s713-. "Recovered outbox event becomes due" .->pF
s741-. "Retry outbox event becomes due" .->pF
s225-. "Scheduled pending-abort cleanup" .->pL
s230-. "Scheduled pending-abort cleanup" .->pL
l120-. "All required parts uploaded and creator completes" .->pE
l197-. "All required parts uploaded and creator completes" .->pE
```

## Rebuild or verify

Run `node video-upload-lifecycle/scripts/build-master-flowchart.mjs` from the repository root to regenerate this chart and its coverage report. Add `--check` to verify both files without changing them. The generator rejects unrecognized syntax, unmatched control blocks, missing process letters, missing handoff targets, or uncovered source statements.
