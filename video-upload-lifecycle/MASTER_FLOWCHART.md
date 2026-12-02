# Complete master video upload flowchart

[Overview and process index](README.md) · [Original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md) · [Source coverage](MASTER_FLOWCHART_COVERAGE.md)

One Mermaid flowchart contains every message, note, branch, loop, optional path, and parallel routine from the original sequence diagram. Actor names on action nodes retain who sends each request or response. A–L are visual groups; H remains within G's concurrent processing attempt through the control-flow edges.

Solid arrows follow the original local control flow. Dotted arrows identify independent triggers, state-dependent handoffs, or cancellation signals. A response ends its request, not the entire lifecycle. A loop's finished edge applies only when its stated condition is satisfied; it is not a shortcut around outstanding work. D's cancellation and scheduled expiration have separate entry paths. Status polling, dispatch, reconciliation, and cleanup run independently. Notes supply context rather than additional executable operations.

The existing four review concerns are deliberately retained. In particular, K still preserves an existing multipart upload without explicitly resuming completion, and L still lacks the proposed retry-limit and failed-original deletion branches. See the [review-concern index](README.md#open-review-concerns). No proposed fix is silently inserted.

This is intentionally a large reference chart. Use the README for the overview and the A–L pages for focused reading. Source node IDs use the original line number (for example, `s27`), and the coverage check below verifies the conversion against the original rather than against the summaries.

```mermaid
---
config:
  flowchart:
    nodeSpacing: 30
    rankSpacing: 40
---
flowchart TB
    classDef default fill:#eef6ff,stroke:#335d85,color:#152a40;
    classDef note fill:#fff9df,stroke:#b5a363,color:#3a3318;
    classDef decision fill:#fff0df,stroke:#a76a2d,color:#442b15;
    classDef entry fill:#e8f5ec,stroke:#477e55,color:#183b22;
    classDef control fill:#f0edf8,stroke:#7a6b9a,color:#32294b;
    classDef parallel fill:#e5f7f7,stroke:#367f7f,color:#174040;

subgraph process_RULES["Entry points, shared rules, and deferred configuration"]
s20["Note (API/S3): Storage lookups return FOUND or VERIFIED_EXISTS,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN<br/>UNKNOWN never proves absence or authorizes deletion"]:::note
browser(["Independent creator actions<br/>Start, resume, cancel, complete, poll, or publish"]):::entry
scheduler(["Independent schedules<br/>Outbox dispatch, upload reconciliation, processing recovery"]):::entry
scope["Creator uploads the original from web Creator Studio.<br/>Browser transfers parts directly to private S3-compatible storage.<br/>API owns authorization, upload state, jobs, and recovery.<br/>Member entitlement checks and HLS playback are a separate lifecycle."]:::note
actors["Browser = Creator Browser<br/>API = Backend API<br/>DB = PostgreSQL<br/>S3 = S3 Storage<br/>Dispatcher = Outbox Dispatcher<br/>RabbitMQ = RabbitMQ<br/>Worker = FFmpeg Worker"]:::note
integrity["Multipart ETags are opaque identifiers.<br/>Worker-calculated SHA-256 is canonical full-object integrity.<br/>ffprobe validates media structure.<br/>Lifecycle reaches publication; scheduled recovery is intended to cover incomplete states."]:::note
prose3["Status: Proposed architecture. This describes the intended end-to-end lifecycle and is not implemented yet."]:::note
prose722["the provider-supported multipart checksum algorithm and capabilities;"]:::note
prose723["the byte ranges and sample size used by the browser resume fingerprint;"]:::note
prose724["lease durations and renewal intervals based on measured processing times; and"]:::note
prose725["RabbitMQ exchange, queue, and routing-key names."]:::note
end

subgraph process_A["A. Initialize upload"]
section_A(["A. Initialize upload"]):::entry
s24["Browser → API<br/>POST /platforms/{platformId}/uploads<br/><br/>Note (Browser): Filename, size, type,<br/>resume fingerprint inputs,<br/>idempotency key"]
s27["API → API<br/>Authenticate creator session"]
s28["API → DB<br/>Load platform ownership and permissions"]
s29["DB → API<br/>Owner or permitted operator"]
s31{"Outcome?"}:::decision
s32["API → Browser<br/>401 or 403"]
s34["API → API<br/>Validate file type, size, and quota"]
s36{"Outcome?"}:::decision
s37["API → Browser<br/>413 or 422"]
s39["API → API<br/>Hash initialization request"]
s40["API → DB<br/>Reserve or load initialization<br/><br/>Note (DB): Unique platform ID<br/>+ idempotency key<br/>+ request hash"]
s43{"Outcome?"}:::decision
s44["DB → API<br/>Conflicting request hash"]
s45["API → Browser<br/>409 Idempotency conflict"]
s47["DB → API<br/>Existing upload and current state"]
s48["API → Browser<br/>Existing session or terminal result"]
s50["DB → API<br/>Initialization already in progress"]
s51["API → Browser<br/>202 Initialization pending"]
s53["DB → API<br/>Media ID, upload ID,<br/>and initialization lease"]
s54["API → API<br/>Generate unique initialization attempt ID"]
s55["API → API<br/>Build attempt-specific private object key<br/><br/>Note (API): originals/{platformId}/{mediaId}/<br/>{initializationAttemptId}/source"]
s57["API → DB<br/>Record attempt ID and object key under lease"]
s58["DB → API<br/>Initialization attempt reserved<br/><br/>Note (API/DB): A retry uses the same idempotency key<br/>but creates a new attempt ID and object key"]
s61["API → S3<br/>CreateMultipartUpload<br/><br/>Note (API): Attempt-specific object key<br/>and configured checksum algorithm"]
s64{"Outcome?"}:::decision
s65["S3 → API<br/>Retryable or ambiguous result"]
s66["API → DB<br/>Preserve attempt for reconciliation<br/>mark INITIALIZING_RETRYABLE<br/>and release initialization lease"]
s67["API → Browser<br/>Retry with the same idempotency key"]
s69["S3 → API<br/>Non-retryable initialization error"]
s70["API → DB<br/>Mark initialization FAILED"]
s71["API → Browser<br/>Terminal initialization failure"]
s73["S3 → API<br/>Exact S3 UploadId"]
s75["API → DB<br/>Save exact attempt ID, object key,<br/>UploadId and mark UPLOADING"]
s77{"Outcome?"}:::decision
s78["DB → API<br/>Session UPLOADING"]
s79["API → Browser<br/>Upload ID, part size, expiry"]
s81["DB → API<br/>Commit outcome unknown"]
s82["API → DB<br/>Reread reservation by upload ID<br/>and initialization attempt ID"]
s84{"Outcome?"}:::decision
s85["DB → API<br/>Session UPLOADING"]
s86["API → Browser<br/>Upload ID, part size, expiry"]
s88["DB → API<br/>Attempt has no UploadId"]
s89["API → S3<br/>Abort this exact UploadId"]
s91{"Outcome?"}:::decision
s92["S3 → API<br/>Multipart upload absent"]
s93["API → DB<br/>Mark INITIALIZING_RETRYABLE<br/>and release lease"]
s95["S3 → API<br/>Cleanup unresolved"]
s96["API → DB<br/>Mark INITIALIZING_RETRYABLE<br/>with cleanup pending"]
s99["API → Browser<br/>Retry with the same idempotency key"]
s101["DB → API<br/>Reservation state unknown<br/><br/>Note (API/S3): Preserve the S3 upload<br/>Do not abort or guess"]
s103["API → DB<br/>Best-effort flag for reconciliation"]
s104["API → Browser<br/>202 Initialization pending"]
end

subgraph process_B["B. Request signed URLs and upload parts"]
section_B(["B. Request signed URLs and upload parts"]):::entry
s114{"Loop: Each batch of required parts"}:::decision
s114_done(["Loop finished"]):::control
s115["Browser → API<br/>POST /uploads/{uploadId}/parts/urls<br/><br/>Note (Browser): Requested part numbers"]
s118["API → API<br/>Authenticate creator"]
s119["API → DB<br/>Load and authorize upload session"]
s120["DB → API<br/>Session state and ownership"]
s122{"Outcome?"}:::decision
s123["API → Browser<br/>403 Forbidden"]
s125["API → Browser<br/>Upload session unavailable"]
s127["API → Browser<br/>Current upload state"]
s129["API → API<br/>Validate requested part range"]
s130["API → Browser<br/>Short-lived signed PUT URLs"]
s132{"Loop: Each part, possibly in parallel"}:::decision
s132_done(["Loop finished"]):::control
s133["Browser → S3<br/>PUT part with provider-supported checksum"]
s135{"Outcome?"}:::decision
s136["S3 → Browser<br/>ETag and checksum result<br/><br/>Note (Browser): Store part number, opaque ETag,<br/>and checksum locally"]
s139["S3 → Browser<br/>403 Expired signature"]
s140["Browser → API<br/>Request replacement URL"]
s141["API → Browser<br/>New signed URL"]
s143["S3 → Browser<br/>Upload error<br/><br/>Note (Browser): Retry part with backoff"]
s148["Note (Browser): Calculate and display<br/>browser-side upload progress"]:::note
end

subgraph process_C["C. Resume interrupted upload — independent optional path"]
section_C(["C. Resume interrupted upload — independent optional path"]):::entry
s154{"Browser closed or connection interrupted"}:::decision
s154_skip(["Optional path not taken"]):::control
s155["Note (DB): Session remains UPLOADING"]:::note
s157["Browser → API<br/>GET /uploads/incomplete"]
s158["API → API<br/>Authenticate creator"]
s159["API → DB<br/>Find creator's resumable sessions"]
s160["DB → API<br/>Incomplete upload sessions"]
s161["API → Browser<br/>Resume options<br/><br/>Note (Browser): Creator selects original file again"]
s165["Browser → API<br/>POST /uploads/{uploadId}/resume<br/><br/>Note (Browser): Size, lastModified and sampled SHA-256<br/>from beginning, middle and end<br/>Filename is informational"]
s168["API → DB<br/>Load stored fingerprint and session"]
s169["DB → API<br/>Fingerprint, key, UploadId, part size"]
s170["API → API<br/>Compare resume fingerprint<br/>with the stored fingerprint<br/><br/>Note (API): Fingerprint prevents accidental mismatch<br/>It is not an integrity guarantee"]
s173{"Outcome?"}:::decision
s174["API → Browser<br/>409 File does not match upload"]
s176{"Loop: Until every ListParts page is read"}:::decision
s176_done(["Loop finished"]):::control
s177["API → S3<br/>ListParts with continuation marker"]
s178["S3 → API<br/>Part page and next marker"]
s181["API → API<br/>Build completed and missing part lists"]
s182["API → Browser<br/>Part size, completed parts, missing parts<br/><br/>Note (Browser): Browser skips completed parts"]
s186["Browser → API<br/>Request URLs for missing parts"]
s187["API → DB<br/>Confirm session still UPLOADING"]
s188["DB → API<br/>Session active"]
s189["API → Browser<br/>New signed URLs"]
s191{"Loop: Each missing part"}:::decision
s191_done(["Loop finished"]):::control
s192["Browser → S3<br/>PUT missing part with<br/>provider-supported checksum"]
s193["S3 → Browser<br/>Opaque ETag and checksum result"]
end

subgraph process_D["D. Cancel or expire upload — independent terminal paths"]
section_D(["D. Cancel or expire upload — independent terminal paths"]):::entry
s200{"Creator requests cancellation"}:::decision
s200_skip(["Optional path not taken"]):::control
s201["Browser → API<br/>DELETE /uploads/{uploadId}"]
s202["API → API<br/>Authenticate creator"]
s203["API → DB<br/>Guarded transition to CANCEL_PENDING<br/><br/>Note (DB): Set cleanup_pending = true"]
s206{"Outcome?"}:::decision
s207["DB → API<br/>Session reserved for cancellation"]
s208["API → S3<br/>Abort exact UploadId"]
s209["S3 → API<br/>Abort response"]
s210["API → S3<br/>Inspect exact multipart UploadId"]
s212{"Outcome?"}:::decision
s213["S3 → API<br/>Multipart upload definitively absent"]
s214["API → DB<br/>Mark ABORTED<br/>and cleanup_pending = false"]
s215["API → Browser<br/>Upload cancelled"]
s217["S3 → API<br/>Multipart upload still exists"]
s218["API → DB<br/>Keep CANCEL_PENDING<br/>and cleanup_pending = true"]
s219["API → Browser<br/>Cancellation accepted"]
s221["S3 → API<br/>Storage result is inconclusive<br/><br/>Note (API/S3): Do not infer absence or delete<br/>from an unknown result"]
s223["API → DB<br/>Keep CANCEL_PENDING<br/>and cleanup_pending = true"]
s224["API → Browser<br/>Cancellation accepted"]
s227["DB → API<br/>Cancellation rejected"]
s228["API → Browser<br/>409 Upload can no longer be cancelled"]
s230["DB → API<br/>Existing terminal state"]
s231["API → Browser<br/>Return existing result"]
s234["Note (Browser): Cancelled flow ends here"]:::note
s237{"Scheduled upload expiration"}:::decision
s237_skip(["Optional path not taken"]):::control
s238["API → DB<br/>Find expired UPLOADING sessions"]
s239["DB → API<br/>Expiration candidates"]
s241{"Loop: Each expiration candidate"}:::decision
s241_done(["Loop finished"]):::control
s242["API → DB<br/>Guarded transition to EXPIRE_PENDING<br/><br/>Note (DB): Set cleanup_pending = true"]
s245{"Outcome?"}:::decision
s246["DB → API<br/>Session reserved for expiration"]
s247["API → S3<br/>Abort exact UploadId"]
s248["S3 → API<br/>Abort result"]
s249["API → S3<br/>Inspect exact multipart UploadId"]
s251{"Outcome?"}:::decision
s252["S3 → API<br/>Multipart upload definitively absent"]
s253["API → DB<br/>Mark EXPIRED<br/>and cleanup_pending = false"]
s255["S3 → API<br/>Multipart upload still exists"]
s256["API → DB<br/>Keep EXPIRE_PENDING<br/>and cleanup_pending = true"]
s258["S3 → API<br/>Storage result is inconclusive"]
s259["API → DB<br/>Keep EXPIRE_PENDING<br/>and cleanup_pending = true"]
s262["DB → API<br/>Skip candidate"]
end

subgraph process_E["E. Complete, recover, and verify upload"]
section_E(["E. Complete, recover, and verify upload"]):::entry
s269["Browser → API<br/>POST /uploads/{uploadId}/complete<br/><br/>Note (Browser): Ordered part numbers,<br/>opaque ETags and part checksums"]
s272["API → API<br/>Authenticate creator"]
s273["API → DB<br/>Authorize and claim completion attempt<br/><br/>Note (DB): Guarded UPLOADING<br/>to COMPLETING transition"]
s276["DB → API<br/>State, object key, UploadId,<br/>completion version"]
s278{"Outcome?"}:::decision
s279["API → Browser<br/>Existing media ID and status"]
s281["API → Browser<br/>Upload cannot be completed"]
s283["API → Browser<br/>202 Completion pending"]
s285["API → S3<br/>Read final object attributes"]
s286["S3 → API<br/>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
s288{"Outcome?"}:::decision
s289["API → API<br/>Verify size, media metadata,<br/>and provider checksum"]
s291{"Outcome?"}:::decision
s292["Note (API/S3): Previous S3 completion succeeded<br/>but database update did not"]:::note
s293["API → DB<br/>Recover upload, job, and outbox transaction<br/><br/>Note (DB): Upload = UPLOADED<br/>Media = QUEUED<br/>Job created once<br/>Outbox event created once"]
s296{"Outcome?"}:::decision
s297["DB → API<br/>Recovery committed"]
s298["API → Browser<br/>202 Media QUEUED"]
s300["DB → API<br/>Commit failed<br/><br/>Note (API/DB): Object remains safe in S3<br/>reconciliation will retry"]
s302["API → Browser<br/>503 Retry completion request"]
s305["API → S3<br/>Delete positively identified invalid object"]
s306["API → DB<br/>Mark upload and media FAILED"]
s307["API → Browser<br/>Upload verification failed"]
s309["API → DB<br/>Keep COMPLETING and schedule reconciliation<br/><br/>Note (API/S3): Do not delete when verification<br/>is inconclusive"]
s311["API → Browser<br/>202 Completion pending"]
s314["Note (API/S3): Only a definitive absence permits<br/>inspection of the multipart upload"]:::note
s316{"Loop: Until every ListParts page is read"}:::decision
s316_done(["Loop finished"]):::control
s317["API → S3<br/>ListParts with continuation marker"]
s318["S3 → API<br/>VERIFIED_EXISTS page,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN"]
s321{"Outcome?"}:::decision
s322["API → DB<br/>Keep COMPLETING and schedule reconciliation"]
s323["API → Browser<br/>202 Completion pending"]
s325["API → DB<br/>Mark FAILED with storage-state error"]
s326["API → Browser<br/>Upload state could not be recovered"]
s328["API → API<br/>Validate part count, order,<br/>opaque ETags and checksums"]
s330{"Outcome?"}:::decision
s331["API → DB<br/>Guarded return to UPLOADING"]
s332["API → Browser<br/>Missing or invalid parts"]
s334["API → S3<br/>CompleteMultipartUpload"]
s335["S3 → API<br/>Completion response<br/><br/>Note (API): Parse response body<br/>do not trust HTTP status alone"]
s339["API → S3<br/>Read final object attributes"]
s340["S3 → API<br/>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
s342{"Outcome?"}:::decision
s343["API → API<br/>Verify size, media metadata,<br/>and provider checksum"]
s344["API → DB<br/>Commit upload, job, and outbox<br/><br/>Note (DB): Upload = UPLOADED<br/>Media = QUEUED<br/>Unique job ID<br/>Unique outbox event"]
s347{"Outcome?"}:::decision
s348["DB → API<br/>Transaction committed"]
s349["API → Browser<br/>202 Media QUEUED"]
s351["DB → API<br/>Commit failed<br/><br/>Note (API/DB): Session remains COMPLETING<br/>object recovered on retry"]
s353["API → Browser<br/>503 Retry completion request"]
s356["API → S3<br/>Delete positively identified invalid object"]
s357["API → DB<br/>Mark upload and media FAILED"]
s358["API → Browser<br/>Upload verification failed"]
s360["API → S3<br/>Inspect exact multipart UploadId"]
s361["S3 → API<br/>VERIFIED_EXISTS,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN"]
s362["API → DB<br/>Keep COMPLETING and schedule reconciliation"]
s363["API → Browser<br/>202 Completion pending"]
s365["API → DB<br/>Keep COMPLETING and schedule reconciliation<br/><br/>Note (API/S3): Do not inspect or delete<br/>after an unknown result"]
s367["API → Browser<br/>202 Completion pending"]
s372["API → DB<br/>Keep COMPLETING and schedule reconciliation<br/><br/>Note (API/S3): Do not inspect multipart state<br/>or delete any object"]
s374["API → Browser<br/>202 Completion pending"]
end

subgraph process_F["F. Dispatch processing job through transactional outbox"]
section_F(["F. Dispatch processing job through transactional outbox"]):::entry
s380{"Loop: Each due publishable outbox event"}:::decision
s380_done(["Loop finished"]):::control
s381["Dispatcher → DB<br/>Claim event with dispatcher lease<br/>where available_at is at or before database time"]
s382["DB → Dispatcher<br/>Event ID, job ID and payload"]
s384["Dispatcher → RabbitMQ<br/>Publish persistent message with mandatory routing<br/><br/>Note (Dispatcher/RabbitMQ): Durable exchange and queue<br/>Explicit routing key and binding<br/>Stable event ID and job ID"]
s387{"Outcome?"}:::decision
s388["RabbitMQ → Dispatcher<br/>ACK and routing outcome accepted"]
s390["Dispatcher → DB<br/>Mark event PUBLISHED"]
s392{"Outcome?"}:::decision
s393["Note (Dispatcher/DB): Event may be published again<br/>consumer must be idempotent"]:::note
s395["DB → Dispatcher<br/>Event PUBLISHED"]
s398["RabbitMQ → Dispatcher<br/>Returned message"]
s399["Dispatcher → DB<br/>Release lease and schedule retry"]
s401["RabbitMQ → Dispatcher<br/>Publication rejected"]
s402["Dispatcher → DB<br/>Release lease and schedule retry"]
s404["RabbitMQ → Dispatcher<br/>Publication outcome unknown"]
s405["Dispatcher → DB<br/>Release lease and schedule retry"]
end

subgraph process_G["G. Deliver and claim processing job"]
section_G(["G. Deliver and claim processing job"]):::entry
s411["RabbitMQ → Worker<br/>Deliver processing message<br/><br/>Note (RabbitMQ): Delivery remains unacknowledged<br/>until a durable outcome<br/>Note (RabbitMQ/Worker): Manual acknowledgement policy<br/>Prefetch equals worker concurrency<br/>Consumer timeout exceeds measured maximum duration<br/>Unexpected redelivery is controlled by fencing"]
s416["Worker → DB<br/>Atomically claim job and create attempt<br/><br/>Note (DB): Increment attempt count once<br/>only when claim succeeds"]
s418["DB → Worker<br/>Job state, attempt ID,<br/>lease version and lease result"]
s420{"Outcome?"}:::decision
s421["Worker → RabbitMQ<br/>ACK duplicate delivery"]
s423["Worker → RabbitMQ<br/>ACK duplicate delivery<br/><br/>Note (Worker/DB): Active worker continues<br/>stale-lease recovery handles abandonment"]
s426["Note (DB): Attempt ID<br/>Lease version<br/>Lease owner<br/>Lease expiry<br/>Attempt count"]:::note
s427["Note (Worker/RabbitMQ): Processing durations are measured<br/>before final timeout values are chosen"]:::note
s429(["Run both routines concurrently"]):::parallel
s429_join(["Both routines ended"]):::parallel
s430["Worker → Worker<br/>Start renewal immediately after claim<br/><br/>Note (Worker): Renew at a configured fraction<br/>of the lease duration"]
s433{"Loop: Until the processing attempt ends"}:::decision
s433_done(["Loop finished"]):::control
s434["Worker → DB<br/>Renew using job ID, attempt ID,<br/>and lease version"]
s436{"Outcome?"}:::decision
s437["DB → Worker<br/>Lease extended"]
s439["DB → Worker<br/>Renewal outcome inconclusive"]
s440["Worker → Worker<br/>Retry renewal with bounded backoff"]
s442["DB → Worker<br/>Renewal rejected or unavailable"]
s443["Worker → Worker<br/>Cancel processing context<br/><br/>Note (Worker): Stop FFmpeg and S3 output operations<br/>Do not commit terminal state or schedule retry"]
s447["Worker → Worker<br/>Stop renewal when attempt context ends"]
s449["Note (Worker/DB): Every progress and terminal write<br/>requires the current attempt ID and lease version"]:::note
s450["Worker → DB<br/>Progress = INSPECTING"]
s451["Worker → S3<br/>Read private original video"]
s452["S3 → Worker<br/>Source video stream"]
s453["Worker → Worker<br/>Calculate canonical SHA-256 while reading"]
s454["Worker → DB<br/>Save canonical checksum using lease version"]
s456["Worker → Worker<br/>Inspect source with ffprobe<br/><br/>Note (Worker): Integrity hashing is separate from ffprobe<br/>Container, codecs, duration,<br/>dimensions, frame rate and audio"]
s459{"Outcome?"}:::decision
s460["Worker → DB<br/>Conditionally mark FAILED<br/><br/>Note (DB): Require current attempt ID<br/>and lease version"]
s463{"Outcome?"}:::decision
s464["DB → Worker<br/>Permanent failure committed"]
s465["Worker → RabbitMQ<br/>ACK permanent failure"]
s467["DB → Worker<br/>Update rejected"]
s468["Worker → RabbitMQ<br/>ACK stale attempt"]
s471["Worker → DB<br/>Save source metadata using lease version"]
s472["DB → Worker<br/>Source metadata stored"]
end

subgraph process_H["H. Transcode and generate attempt-specific outputs"]
section_H(["H. Transcode and generate attempt-specific outputs"]):::entry
s476["Worker → DB<br/>Progress = TRANSCODING"]
s477["Worker → Worker<br/>Select output renditions"]
s478["Worker → Worker<br/>Transcode video and audio"]
s479["Worker → Worker<br/>Generate HLS master playlist"]
s480["Worker → Worker<br/>Generate rendition playlists"]
s481["Worker → Worker<br/>Generate poster and thumbnails"]
s483["Worker → DB<br/>Progress = UPLOADING_OUTPUTS"]
s485{"Loop: Each required rendition or artifact"}:::decision
s485_done(["Loop finished"]):::control
s486["Worker → S3<br/>PUT media/{mediaId}/attempts/{attemptId}/..."]
s488{"Outcome?"}:::decision
s489["S3 → Worker<br/>Upload successful"]
s491["S3 → Worker<br/>Upload error<br/><br/>Note (Worker): Required output incomplete"]
s496["Worker → DB<br/>Progress = VERIFYING_OUTPUTS"]
s497["Worker → S3<br/>Verify attempt output inventory"]
s498["S3 → Worker<br/>FOUND inventory,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN"]
s500["Worker → Worker<br/>Validate HLS manifests and references"]
s502{"Outcome?"}:::decision
s503["Worker → DB<br/>Progress = FINALIZING"]
s505["Worker → DB<br/>Commit active version and READY<br/><br/>Note (DB): Require current attempt ID<br/>and lease version<br/>Save attempt prefix<br/>and output metadata"]
s508{"Outcome?"}:::decision
s509["DB → Worker<br/>READY committed"]
s510["Worker → RabbitMQ<br/>ACK completed job"]
s512["DB → Worker<br/>READY rejected by fencing"]
s513["Worker → S3<br/>Leave stale attempt for cleanup"]
s514["Worker → RabbitMQ<br/>ACK stale delivery"]
s517["Worker → DB<br/>Resolve failure using attempt ID<br/>and lease version<br/><br/>Note (DB): Attempt counter is not<br/>incremented while scheduling retry"]
s520{"Outcome?"}:::decision
s521["DB → Worker<br/>Failure update rejected by fencing<br/><br/>Note (Worker): Stop without changing job state<br/>or scheduling a retry"]
s523["Worker → S3<br/>Leave stale attempt for cleanup"]
s524["Worker → RabbitMQ<br/>ACK stale delivery"]
s526["DB → Worker<br/>Commit RETRYING, next-attempt time<br/>and retry outbox event atomically"]
s527["Worker → RabbitMQ<br/>ACK original delivery<br/><br/>Note (Dispatcher/RabbitMQ): Dispatcher publishes retry later<br/>Next claim increments attempt count"]
s530["DB → Worker<br/>Commit FAILED using current fencing values"]
s531["Worker → RabbitMQ<br/>Reject without requeue<br/><br/>Note (RabbitMQ): RabbitMQ routes message<br/>to dead-letter queue"]
s534["DB → Worker<br/>Failure outcome is not durable"]
s535["Worker → RabbitMQ<br/>Do not ACK and allow redelivery"]
end

subgraph process_I["I. Creator status polling runs independently during dispatch and processing"]
section_I(["I. Creator status polling runs independently during dispatch and processing"]):::entry
s544{"Loop: While media is not READY or FAILED"}:::decision
s544_done(["Loop finished"]):::control
s545["Browser → API<br/>GET /media/{mediaId}/status"]
s546["API → API<br/>Authenticate creator"]
s547["API → DB<br/>Read media and processing state"]
s548["DB → API<br/>State, milestone and safe progress"]
s549["API → Browser<br/>QUEUED, PROCESSING,<br/>RETRYING, READY or FAILED"]
s552{"Outcome?"}:::decision
s553["API → Browser<br/>READY with poster and video metadata"]
s555["API → Browser<br/>FAILED with creator-safe error code"]
end

subgraph process_J["J. Creator reviews and publishes content"]
section_J(["J. Creator reviews and publishes content"]):::entry
s560{"Creator requests publication"}:::decision
s560_skip(["Optional path not taken"]):::control
s561["Browser → API<br/>POST /content/{contentId}/publish"]
s562["API → API<br/>Authenticate creator"]
s563["API → DB<br/>Load platform permission and content state"]
s564["DB → API<br/>Ownership, role, media and access rules"]
s566{"Outcome?"}:::decision
s567["API → Browser<br/>403 Forbidden"]
s569["API → Browser<br/>409 Media is not ready"]
s571["API → Browser<br/>422 Publication requirements not met"]
s573["API → DB<br/>Guarded transition DRAFT to PUBLISHED"]
s574["DB → API<br/>Content PUBLISHED"]
s575["API → Browser<br/>Content published"]
end

subgraph process_K["K. Scheduled upload reconciliation — independent workflow"]
section_K(["K. Scheduled upload reconciliation — independent workflow"]):::entry
s581["API → DB<br/>Find initialization reservations<br/>whose leases have expired"]
s582["DB → API<br/>Expired initialization attempts only<br/><br/>Note (API/DB): Active initialization leases<br/>are never cleanup candidates"]
s585{"Loop: Each expired initialization attempt"}:::decision
s585_done(["Loop finished"]):::control
s586{"Outcome?"}:::decision
s587["API → S3<br/>Inspect exact UploadId"]
s588["S3 → API<br/>VERIFIED_EXISTS,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN"]
s590{"Outcome?"}:::decision
s591["API → DB<br/>Recover session and mark UPLOADING"]
s593["API → DB<br/>Mark INITIALIZING_RETRYABLE"]
s595["Note (API/S3): Preserve the recoverable state<br/>and do not abort"]:::note
s596["API → DB<br/>Retain for reconciliation retry"]
s599["API → S3<br/>List multipart sessions for the<br/>attempt-specific object key"]
s600["S3 → API<br/>VERIFIED_EXISTS list,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN"]
s602{"Outcome?"}:::decision
s603["API → DB<br/>Mark INITIALIZING_RETRYABLE"]
s605["Note (API/S3): Do not infer absence<br/>or delete anything"]:::note
s606["API → DB<br/>Retain for reconciliation retry"]
s608["Note (API/S3): Never choose one and associate it<br/>using the object key alone"]:::note
s610{"Loop: Each unassociated UploadId"}:::decision
s610_done(["Loop finished"]):::control
s611["API → S3<br/>Abort exact orphaned UploadId"]
s612["S3 → API<br/>Abort response"]
s613["API → S3<br/>Inspect that exact UploadId"]
s614["S3 → API<br/>CONFIRMED_NOT_FOUND,<br/>VERIFIED_EXISTS, or UNKNOWN"]
s617["API → DB<br/>Mark INITIALIZING_RETRYABLE<br/>and retain cleanup pending as needed"]
s622["API → DB<br/>Find stale COMPLETING sessions"]
s623["DB → API<br/>Completion candidates"]
s625{"Loop: Each stale completion"}:::decision
s625_done(["Loop finished"]):::control
s626["API → S3<br/>Read final object attributes"]
s627["S3 → API<br/>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
s629{"Outcome?"}:::decision
s630["API → API<br/>Verify size, media metadata,<br/>and provider checksum"]
s632{"Outcome?"}:::decision
s633["API → DB<br/>Recover UPLOADED, job and outbox"]
s635["API → S3<br/>Delete positively identified invalid object"]
s636["S3 → API<br/>Deletion response"]
s637["API → DB<br/>Mark FAILED<br/>and retain cleanup pending as needed"]
s639["API → DB<br/>Keep COMPLETING and retry reconciliation"]
s642["API → S3<br/>Inspect exact multipart UploadId"]
s643["S3 → API<br/>VERIFIED_EXISTS,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN"]
s645{"Outcome?"}:::decision
s646["API → DB<br/>Keep recoverable completion state"]
s648["API → DB<br/>Mark FAILED for investigation"]
s650["API → DB<br/>Keep COMPLETING and retry reconciliation"]
s653["Note (API/S3): Do not inspect multipart state<br/>or delete any object"]:::note
s654["API → DB<br/>Keep COMPLETING and retry reconciliation"]
end

subgraph process_L["L. Scheduled processing recovery and cleanup — independent workflow"]
section_L(["L. Scheduled processing recovery and cleanup — independent workflow"]):::entry
s660["API → DB<br/>Find expired processing leases"]
s661["DB → API<br/>Stale processing attempts"]
s663{"Loop: Each stale processing attempt"}:::decision
s663_done(["Loop finished"]):::control
s664["API → DB<br/>Fence expired attempt and create retry transaction<br/><br/>Note (DB): Require expired lease version<br/>Mark RETRYING<br/>Do not increment attempt count<br/>Create retry outbox event"]
s668["API → DB<br/>Find abandoned attempt prefixes"]
s669["DB → API<br/>Non-active attempt IDs"]
s671{"Loop: Each abandoned attempt"}:::decision
s671_done(["Loop finished"]):::control
s672["API → S3<br/>Delete attempt-specific objects"]
s673["S3 → API<br/>Deletion response"]
s674["API → S3<br/>Inspect exact attempt prefix"]
s675["S3 → API<br/>CONFIRMED_NOT_FOUND,<br/>VERIFIED_EXISTS, or UNKNOWN"]
s677{"Outcome?"}:::decision
s678["API → DB<br/>Record cleanup complete"]
s680["API → DB<br/>Keep cleanup pending"]
s684["API → DB<br/>Find sessions with cleanup_pending<br/><br/>Note (DB): CANCEL_PENDING or<br/>EXPIRE_PENDING"]
s686["DB → API<br/>Unfinished S3 cleanup operations"]
s688{"Loop: Each cleanup-pending session"}:::decision
s688_done(["Loop finished"]):::control
s689["API → S3<br/>Abort exact UploadId"]
s690["S3 → API<br/>Abort result"]
s691["API → S3<br/>Inspect exact multipart UploadId"]
s692["S3 → API<br/>CONFIRMED_NOT_FOUND,<br/>VERIFIED_EXISTS, or UNKNOWN"]
s694{"Outcome?"}:::decision
s695["API → DB<br/>Clear cleanup_pending and<br/>mark ABORTED or EXPIRED"]
s697["API → DB<br/>Keep cleanup_pending = true"]
s699["Note (API/S3): Never treat an unknown result<br/>as proof of deletion"]:::note
s700["API → DB<br/>Keep cleanup_pending = true"]
s704["S3 → S3<br/>Lifecycle rule aborts old incomplete multipart uploads<br/><br/>Note (S3): Final safety net for orphaned<br/>multipart uploads"]
s707["API → DB<br/>Archive old published outbox events"]
s708["API → DB<br/>Report dead-letter jobs for operator review<br/><br/>Note (API/S3): Database state, S3 objects, processing attempts,<br/>outbox events and RabbitMQ messages are reconciled idempotently"]
end

section_A --> s24
s24 --> s27
s27 --> s28
s28 --> s29
s29 --> s31
s31 -->|"Authentication or authorization fails"| s32
s31 -->|"Creator authorized"| s34
s34 --> s36
s36 -->|"Invalid file or quota exceeded"| s37
s36 -->|"Request valid"| s39
s39 --> s40
s40 --> s43
s43 -->|"Same key used for different request"| s44
s44 --> s45
s43 -->|"Existing usable or completed session"| s47
s47 --> s48
s43 -->|"Existing initialization lease is active"| s50
s50 --> s51
s43 -->|"New or retryable initialization claimed"| s53
s53 --> s54
s54 --> s55
s55 --> s57
s57 --> s58
s58 --> s61
s61 --> s64
s64 -->|"S3 initialization fails or outcome is unknown"| s65
s65 --> s66
s66 --> s67
s64 -->|"S3 initialization fails permanently"| s69
s69 --> s70
s70 --> s71
s64 -->|"S3 upload created"| s73
s73 --> s75
s75 --> s77
s77 -->|"Database acknowledges update"| s78
s78 --> s79
s77 -->|"Database response is absent or ambiguous"| s81
s81 --> s82
s82 --> s84
s84 -->|"PostgreSQL stores the exact UploadId"| s85
s85 --> s86
s84 -->|"PostgreSQL confirms UploadId was not recorded"| s88
s88 --> s89
s89 --> s91
s91 -->|"Abort is definitively confirmed"| s92
s92 --> s93
s91 -->|"Abort outcome is unknown"| s95
s95 --> s96
s93 --> s99
s96 --> s99
s84 -->|"PostgreSQL reread is unavailable"| s101
s101 --> s103
s103 --> s104
section_B --> s114
s114 -->|"Finished"| s114_done
s114 -->|"Run / continue"| s115
s115 --> s118
s118 --> s119
s119 --> s120
s120 --> s122
s122 -->|"Session unauthorized"| s123
s122 -->|"Session expired, aborted, or failed"| s125
s122 -->|"Session not UPLOADING"| s127
s122 -->|"Session active"| s129
s129 --> s130
s130 --> s132
s132 -->|"Finished"| s132_done
s132 -->|"Run / continue"| s133
s133 --> s135
s135 -->|"Part accepted"| s136
s135 -->|"Signed URL expired"| s139
s139 --> s140
s140 --> s141
s135 -->|"Transient upload failure"| s143
s136 -->|"Recheck"| s132
s141 -->|"Recheck"| s132
s143 -->|"Recheck"| s132
s132_done --> s148
s123 -->|"Recheck"| s114
s125 -->|"Recheck"| s114
s127 -->|"Recheck"| s114
s148 -->|"Recheck"| s114
section_C --> s154
s154 -->|"No"| s154_skip
s154 -->|"Yes"| s155
s155 --> s157
s157 --> s158
s158 --> s159
s159 --> s160
s160 --> s161
s161 --> s165
s165 --> s168
s168 --> s169
s169 --> s170
s170 --> s173
s173 -->|"Selected file does not match"| s174
s173 -->|"Selected file matches"| s176
s176 -->|"Finished"| s176_done
s176 -->|"Run / continue"| s177
s177 --> s178
s178 -->|"Recheck"| s176
s176_done --> s181
s181 --> s182
s182 --> s186
s186 --> s187
s187 --> s188
s188 --> s189
s189 --> s191
s191 -->|"Finished"| s191_done
s191 -->|"Run / continue"| s192
s192 --> s193
s193 -->|"Recheck"| s191
section_D --> s200
s200 -->|"No"| s200_skip
s200 -->|"Yes"| s201
s201 --> s202
s202 --> s203
s203 --> s206
s206 -->|"Transition accepted"| s207
s207 --> s208
s208 --> s209
s209 --> s210
s210 --> s212
s212 -->|"CONFIRMED_NOT_FOUND"| s213
s213 --> s214
s214 --> s215
s212 -->|"VERIFIED_EXISTS"| s217
s217 --> s218
s218 --> s219
s212 -->|"UNKNOWN"| s221
s221 --> s223
s223 --> s224
s206 -->|"Session is COMPLETING or UPLOADED"| s227
s227 --> s228
s206 -->|"Session already terminal"| s230
s230 --> s231
s215 --> s234
s219 --> s234
s224 --> s234
s228 --> s234
s231 --> s234
section_D --> s237
s237 -->|"No"| s237_skip
s237 -->|"Yes"| s238
s238 --> s239
s239 --> s241
s241 -->|"Finished"| s241_done
s241 -->|"Run / continue"| s242
s242 --> s245
s245 -->|"Transition accepted"| s246
s246 --> s247
s247 --> s248
s248 --> s249
s249 --> s251
s251 -->|"CONFIRMED_NOT_FOUND"| s252
s252 --> s253
s251 -->|"VERIFIED_EXISTS"| s255
s255 --> s256
s251 -->|"UNKNOWN"| s258
s258 --> s259
s245 -->|"State changed concurrently"| s262
s253 -->|"Recheck"| s241
s256 -->|"Recheck"| s241
s259 -->|"Recheck"| s241
s262 -->|"Recheck"| s241
section_E --> s269
s269 --> s272
s272 --> s273
s273 --> s276
s276 --> s278
s278 -->|"Upload already UPLOADED or processing"| s279
s278 -->|"Upload ABORTED, EXPIRED, or FAILED"| s281
s278 -->|"Another completion attempt is active"| s283
s278 -->|"Completion claim acquired"| s285
s285 --> s286
s286 --> s288
s288 -->|"FOUND"| s289
s289 --> s291
s291 -->|"Verification is VALID"| s292
s292 --> s293
s293 --> s296
s296 -->|"Recovery transaction succeeds"| s297
s297 --> s298
s296 -->|"Recovery transaction fails"| s300
s300 --> s302
s291 -->|"Verification is INVALID"| s305
s305 --> s306
s306 --> s307
s291 -->|"Verification is UNKNOWN"| s309
s309 --> s311
s288 -->|"CONFIRMED_NOT_FOUND"| s314
s314 --> s316
s316 -->|"Finished"| s316_done
s316 -->|"Run / continue"| s317
s317 --> s318
s318 -->|"Recheck"| s316
s316_done --> s321
s321 -->|"Multipart lookup is UNKNOWN"| s322
s322 --> s323
s321 -->|"Multipart upload is CONFIRMED_NOT_FOUND"| s325
s325 --> s326
s321 -->|"Multipart upload is VERIFIED_EXISTS"| s328
s328 --> s330
s330 -->|"Parts missing or invalid"| s331
s331 --> s332
s330 -->|"Parts valid"| s334
s334 --> s335
s335 --> s339
s339 --> s340
s340 --> s342
s342 -->|"FOUND and verification is VALID"| s343
s343 --> s344
s344 --> s347
s347 -->|"Transaction succeeds"| s348
s348 --> s349
s347 -->|"Transaction fails after S3 success"| s351
s351 --> s353
s342 -->|"FOUND and verification is INVALID"| s356
s356 --> s357
s357 --> s358
s342 -->|"CONFIRMED_NOT_FOUND"| s360
s360 --> s361
s361 --> s362
s362 --> s363
s342 -->|"Lookup or verification is UNKNOWN"| s365
s365 --> s367
s288 -->|"UNKNOWN"| s372
s372 --> s374
section_F --> s380
s380 -->|"Finished"| s380_done
s380 -->|"Run / continue"| s381
s381 --> s382
s382 --> s384
s384 --> s387
s387 -->|"Positive publisher confirm and no mandatory return"| s388
s388 --> s390
s390 --> s392
s392 -->|"Dispatcher crashes before marking published"| s393
s392 -->|"Published state saved"| s395
s387 -->|"Mandatory return reports unroutable message"| s398
s398 --> s399
s387 -->|"Publisher sends NACK"| s401
s401 --> s402
s387 -->|"Confirm timeout or connection loss"| s404
s404 --> s405
s393 -->|"Recheck"| s380
s395 -->|"Recheck"| s380
s399 -->|"Recheck"| s380
s402 -->|"Recheck"| s380
s405 -->|"Recheck"| s380
section_G --> s411
s411 --> s416
s416 --> s418
s418 --> s420
s420 -->|"Job already READY or permanently FAILED"| s421
s420 -->|"Another worker owns a valid lease"| s423
s420 -->|"Job claim acquired"| s426
s426 --> s427
s427 --> s429
s429 -->|"Independent lease-renewal routine"| s430
s430 --> s433
s433 -->|"Finished"| s433_done
s433 -->|"Run / continue"| s434
s434 --> s436
s436 -->|"Renewal accepted"| s437
s436 -->|"Transient failure and retry budget remains"| s439
s439 --> s440
s436 -->|"Ownership cannot be reconfirmed after retries"| s442
s442 --> s443
s437 -->|"Recheck"| s433
s440 -->|"Recheck"| s433
s443 -->|"Recheck"| s433
s433_done --> s447
s447 --> s429_join
s429 -->|"Fenced processing attempt"| s449
s449 --> s450
s450 --> s451
s451 --> s452
s452 --> s453
s453 --> s454
s454 --> s456
s456 --> s459
s459 -->|"Source corrupt, unsupported, or over limits"| s460
s460 --> s463
s463 -->|"Worker still owns lease"| s464
s464 --> s465
s463 -->|"Worker lease is stale"| s467
s467 --> s468
s459 -->|"Source accepted"| s471
s471 --> s472
s472 --> section_H
section_H --> s476
s476 --> s477
s477 --> s478
s478 --> s479
s479 --> s480
s480 --> s481
s481 --> s483
s483 --> s485
s485 -->|"Finished"| s485_done
s485 -->|"Run / continue"| s486
s486 --> s488
s488 -->|"Artifact stored"| s489
s488 -->|"Storage failure"| s491
s489 -->|"Recheck"| s485
s491 -->|"Recheck"| s485
s485_done --> s496
s496 --> s497
s497 --> s498
s498 --> s500
s500 --> s502
s502 -->|"Inventory FOUND and all required outputs verify"| s503
s503 --> s505
s505 --> s508
s508 -->|"Current attempt owns lease"| s509
s509 --> s510
s508 -->|"Attempt lost lease"| s512
s512 --> s513
s513 --> s514
s502 -->|"Output absent, invalid, or lookup UNKNOWN"| s517
s517 --> s520
s520 -->|"Worker no longer owns lease"| s521
s521 --> s523
s523 --> s524
s520 -->|"Current attempt and retries remain"| s526
s526 --> s527
s520 -->|"Current attempt and retry limit exhausted"| s530
s530 --> s531
s520 -->|"Database transaction fails"| s534
s534 --> s535
s465 --> s429_join
s468 --> s429_join
s510 --> s429_join
s514 --> s429_join
s524 --> s429_join
s527 --> s429_join
s531 --> s429_join
s535 --> s429_join
s465 -. "Attempt context ends: stop renewal" .-> s433_done
s468 -. "Attempt context ends: stop renewal" .-> s433_done
s510 -. "Attempt context ends: stop renewal" .-> s433_done
s514 -. "Attempt context ends: stop renewal" .-> s433_done
s524 -. "Attempt context ends: stop renewal" .-> s433_done
s527 -. "Attempt context ends: stop renewal" .-> s433_done
s531 -. "Attempt context ends: stop renewal" .-> s433_done
s535 -. "Attempt context ends: stop renewal" .-> s433_done
section_I --> s544
s544 -->|"Finished"| s544_done
s544 -->|"Run / continue"| s545
s545 --> s546
s546 --> s547
s547 --> s548
s548 --> s549
s549 -->|"Recheck"| s544
s544_done --> s552
s552 -->|"Processing completed"| s553
s552 -->|"Processing failed"| s555
section_J --> s560
s560 -->|"No"| s560_skip
s560 -->|"Yes"| s561
s561 --> s562
s562 --> s563
s563 --> s564
s564 --> s566
s566 -->|"Creator lacks publishing permission"| s567
s566 -->|"Media is not READY"| s569
s566 -->|"Content metadata or access rules invalid"| s571
s566 -->|"Publication valid"| s573
s573 --> s574
s574 --> s575
section_K --> s581
s581 --> s582
s582 --> s585
s585 -->|"Finished"| s585_done
s585 -->|"Run / continue"| s586
s586 -->|"Database stores an exact UploadId"| s587
s587 --> s588
s588 --> s590
s590 -->|"VERIFIED_EXISTS"| s591
s590 -->|"CONFIRMED_NOT_FOUND"| s593
s590 -->|"UNKNOWN"| s595
s595 --> s596
s586 -->|"Database has no UploadId"| s599
s599 --> s600
s600 --> s602
s602 -->|"CONFIRMED_NOT_FOUND"| s603
s602 -->|"UNKNOWN"| s605
s605 --> s606
s602 -->|"VERIFIED_EXISTS with orphan UploadIds"| s608
s608 --> s610
s610 -->|"Finished"| s610_done
s610 -->|"Run / continue"| s611
s611 --> s612
s612 --> s613
s613 --> s614
s614 -->|"Recheck"| s610
s610_done --> s617
s591 -->|"Recheck"| s585
s593 -->|"Recheck"| s585
s596 -->|"Recheck"| s585
s603 -->|"Recheck"| s585
s606 -->|"Recheck"| s585
s617 -->|"Recheck"| s585
s585_done --> s622
s622 --> s623
s623 --> s625
s625 -->|"Finished"| s625_done
s625 -->|"Run / continue"| s626
s626 --> s627
s627 --> s629
s629 -->|"FOUND"| s630
s630 --> s632
s632 -->|"Verification is VALID"| s633
s632 -->|"Verification is INVALID"| s635
s635 --> s636
s636 --> s637
s632 -->|"Verification is UNKNOWN"| s639
s629 -->|"CONFIRMED_NOT_FOUND"| s642
s642 --> s643
s643 --> s645
s645 -->|"VERIFIED_EXISTS"| s646
s645 -->|"CONFIRMED_NOT_FOUND"| s648
s645 -->|"UNKNOWN"| s650
s629 -->|"UNKNOWN"| s653
s653 --> s654
s633 -->|"Recheck"| s625
s637 -->|"Recheck"| s625
s639 -->|"Recheck"| s625
s646 -->|"Recheck"| s625
s648 -->|"Recheck"| s625
s650 -->|"Recheck"| s625
s654 -->|"Recheck"| s625
section_L --> s660
s660 --> s661
s661 --> s663
s663 -->|"Finished"| s663_done
s663 -->|"Run / continue"| s664
s664 -->|"Recheck"| s663
s663_done --> s668
s668 --> s669
s669 --> s671
s671 -->|"Finished"| s671_done
s671 -->|"Run / continue"| s672
s672 --> s673
s673 --> s674
s674 --> s675
s675 --> s677
s677 -->|"CONFIRMED_NOT_FOUND"| s678
s677 -->|"VERIFIED_EXISTS or UNKNOWN"| s680
s678 -->|"Recheck"| s671
s680 -->|"Recheck"| s671
s671_done --> s684
s684 --> s686
s686 --> s688
s688 -->|"Finished"| s688_done
s688 -->|"Run / continue"| s689
s689 --> s690
s690 --> s691
s691 --> s692
s692 --> s694
s694 -->|"CONFIRMED_NOT_FOUND"| s695
s694 -->|"VERIFIED_EXISTS"| s697
s694 -->|"UNKNOWN"| s699
s699 --> s700
s695 -->|"Recheck"| s688
s697 -->|"Recheck"| s688
s700 -->|"Recheck"| s688
s688_done --> s704
s704 --> s707
s707 --> s708
browser -. "New upload" .-> section_A
browser -. "Interrupted upload selected" .-> section_C
browser -. "Creator requests cancellation" .-> section_D
browser -. "Creator submits completion" .-> section_E
browser -. "Creator views media progress" .-> section_I
browser -. "Creator requests publication" .-> section_J
scheduler -. "Scheduled expiration" .-> section_D
scheduler -. "Due work" .-> section_F
scheduler -. "Due work" .-> section_K
scheduler -. "Due work" .-> section_L
s79 -. "New UPLOADING session" .-> section_B
s86 -. "New UPLOADING session" .-> section_B
s67 -. "Creator retries same key" .-> section_A
s99 -. "Creator retries same key" .-> section_A
s298 -. "Outbox event becomes due" .-> section_F
s349 -. "Outbox event becomes due" .-> section_F
s332 -. "Creator supplies missing parts" .-> section_B
s302 -. "Client retries completion" .-> section_E
s353 -. "Client retries completion" .-> section_E
s388 -. "Accepted message delivered asynchronously" .-> section_G
s526 -. "Retry outbox event becomes due" .-> section_F
s509 -. "Creator reviews and chooses publication" .-> section_J
s591 -. "Creator continues upload" .-> section_B
s633 -. "Recovered outbox event becomes due" .-> section_F
s664 -. "Retry outbox event becomes due" .-> section_F
s219 -. "Scheduled pending-abort cleanup" .-> section_L
s224 -. "Scheduled pending-abort cleanup" .-> section_L
s114_done -. "All required parts uploaded and creator completes" .-> section_E
s191_done -. "All required parts uploaded and creator completes" .-> section_E
```

## Rebuild or verify

Run `node video-upload-lifecycle/scripts/build-master-flowchart.mjs` from the repository root to regenerate this chart and its coverage report. Add `--check` to verify both files without changing them. The generator rejects unrecognized syntax, unmatched control blocks, missing process letters, missing handoff targets, or uncovered source statements.
