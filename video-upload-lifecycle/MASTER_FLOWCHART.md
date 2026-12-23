# Complete master video upload flowchart

[Overview and process index](README.md) · [Original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md) · [Source coverage](MASTER_FLOWCHART_COVERAGE.md)

One Mermaid flowchart contains every message, note, branch, loop, optional path, and parallel routine from the original sequence diagram. Actor names on action nodes retain who sends each request or response. A–L are visual groups; H remains within G's concurrent processing attempt through the control-flow edges.

Solid arrows follow the original local control flow. Dotted arrows identify independent triggers, state-dependent handoffs, or cancellation signals. A response ends its request, not the entire lifecycle. A loop's finished edge applies only when its stated condition is satisfied; it is not a shortcut around outstanding work. D's cancellation and scheduled expiration have separate entry paths. Status polling, dispatch, reconciliation, and cleanup run independently. Notes supply context rather than additional executable operations.

The four earlier review resolutions cover saved-manifest completion recovery, storage rechecks and operator review, a shared attempt limit, and durable typed cleanup. See the [resolutions](README.md#review-concerns-and-resolutions). A later audit also adds [initialization fencing](README.md#initialization-ownership-and-history); its other seven findings remain open. This documents intended behavior; the upload pipeline is not implemented yet.

This is intentionally a large reference chart. Use the README for the overview and the A–L pages for focused reading. Up to four consecutive actions share an ordered node, with actor and message text retained for each step. Decisions, loops, parallel boundaries, request exits and cross-process handoffs remain separate. Compact node IDs map to source lines in the coverage report; the coverage check verifies the conversion against the sequence diagram rather than against summaries.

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
aa["Note (API/S3): Storage lookups return FOUND or VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN<br>UNKNOWN never proves absence or authorizes deletion"]:::n
ab["Note (API/DB): Every completion state write requires current completion version and lease owner<br>Reclaim only expired leases using database time<br>Database fencing cannot cancel an already-issued storage request"]:::n
ac["Note (API/DB): Persist manifest per completion version: ordered part numbers, ETags, checksums,<br>expected size and metadata, provider, bucket, key and exact S3 UploadId<br>Retry uses saved manifest, missing parts may reopen UPLOADING with a new version"]:::n
ad["Note (API/S3): Cleanup intents are durable and deduplicated by operation and exact target<br>ABORT_MULTIPART uses provider, bucket, key and UploadId<br>DELETE_OBJECT uses provider, bucket, key and object version when applicable<br>DELETE_ATTEMPT_PREFIX uses provider, bucket, prefix and attempt identity"]:::n
ae["Note (API/DB): Persist cleanup intent atomically with the associated state change before deletion or abort<br>If commit outcome is unknown, reread the intent before storage mutation<br>Lease cleanup work and retain unresolved targets with backoff until confirmed absent"]:::n
af["Note (API/DB): Parent: current init ID/version/owner/expiry<br>History: immutable ID/provider/bucket/key; observed UploadIds"]:::n
ag["Note (API/DB): Init fence: current ID/version/owner, DB-time valid lease, eligible state<br>Retry atomically abandons old ID, creates new ID/key, switches parent and advances ownership<br>Abandonment is irreversible"]:::n
ah["Note (API/S3): Selection is not ownership; no transaction spans storage calls<br>History cannot promote/reset parent<br>Init abort needs durable abandonment and exact-target intent"]:::n
og(["Independent creator actions<br>Start, resume, cancel, complete, poll, or publish"]):::e
oh(["Independent schedules<br>Outbox dispatch, upload reconciliation, processing recovery"]):::e
oi["Creator uploads the original from web Creator Studio.<br>Browser transfers parts directly to private S3-compatible storage.<br>API owns authorization, upload state, jobs, and recovery.<br>Member entitlement checks and HLS playback are a separate lifecycle."]:::n
oj["Browser = Creator Browser<br>API = Backend API<br>DB = PostgreSQL<br>S3 = S3 Storage<br>Dispatcher = Outbox Dispatcher<br>RabbitMQ = RabbitMQ<br>Worker = FFmpeg Worker"]:::n
ok["Multipart ETags are opaque identifiers.<br>Worker-calculated SHA-256 is canonical full-object integrity.<br>ffprobe validates media structure.<br>Lifecycle reaches publication; scheduled recovery is intended to cover incomplete states."]:::n
ol["Status: Proposed architecture. This describes the intended end-to-end lifecycle and is not implemented yet."]:::n
om["the provider-supported multipart checksum algorithm and capabilities;"]:::n
on["the byte ranges and sample size used by the browser resume fingerprint;"]:::n
oo["lease durations, renewal intervals and reconciliation windows based on measured processing times;"]:::n
op["one maximum total processing-attempt count and retry backoff policy;"]:::n
oq["cleanup retry schedules and the internal operator-review reporting destination; and"]:::n
or["RabbitMQ exchange, queue, and routing-key names."]:::n
end

subgraph process_A["A. Initialize upload"]
ai(["A. Initialize upload"]):::e
aj["Browser → API<br>POST /platforms/{platformId}/uploads<br>Note (Browser): Filename, size, type,<br>resume fingerprint inputs,<br>idempotency key<br>API → API<br>Authenticate creator session<br>API → DB<br>Load platform ownership and permissions<br>DB → API<br>Owner or permitted operator"]
ak{"Outcome?"}:::d
al["API → Browser<br>401 or 403"]
am["API → API<br>Validate file type, size, and quota"]
an{"Outcome?"}:::d
ao["API → Browser<br>413 or 422"]
ap["API → API<br>Hash initialization request<br>API → DB<br>Reserve/load initialization in guarded transaction<br>Note (DB): Unique platform ID<br>+ idempotency key<br>+ request hash"]
aq{"Outcome?"}:::d
ar["DB → API<br>Conflicting request hash"]
as["API → Browser<br>409 Idempotency conflict"]
at["DB → API<br>Existing upload and current state"]
au["API → Browser<br>Existing session or terminal result"]
av["DB → API<br>Initialization already in progress"]
aw["API → Browser<br>202 Initialization pending"]
ax["DB → API<br>Reserved media ID and upload ID,<br>initialization transaction still open<br>API → API<br>Generate unique initialization attempt ID<br>API → API<br>Build attempt-specific private object key<br>Note (API): originals/{platformId}/{mediaId}/<br>{initializationAttemptId}/source<br>API → DB<br>Commit: abandon old ID, create ID/key,<br>switch parent, increment version, assign lease"]
ay["DB → API<br>Committed attempt ID/key, init version, owner and expiry<br>Note (API/DB): A retry uses the same idempotency key<br>but creates a new attempt ID and object key<br>Note (API/DB): Close transactions before replies/storage<br>Unknown commit: reread; no storage without confirmed claim<br>API → S3<br>CreateMultipartUpload<br>Note (API): Attempt-specific object key<br>and configured checksum algorithm"]
az{"Outcome?"}:::d
ba["S3 → API<br>Retryable or ambiguous result<br>API → DB<br>Preserve attempt; init-fenced INITIALIZING_RETRYABLE and lease release"]
bb["API → Browser<br>Retry with the same idempotency key"]
bc["S3 → API<br>Non-retryable initialization error<br>API → DB<br>Init-fenced initialization FAILED"]
bd["API → Browser<br>Terminal initialization failure"]
be["S3 → API<br>Exact S3 UploadId<br>API → DB<br>Atomically save exact attempt/UploadId and init-fenced UPLOADING"]
bf{"Outcome?"}:::d
bg["DB → API<br>Session UPLOADING"]
bh["API → Browser<br>Upload ID, part size, expiry"]
bi["API → DB<br>Save late UploadId in history<br>If abandoned, save exact ABORT_MULTIPART intent<br>Note (API/S3): No abort of active attempts; no parent reset<br>Unknown save: reconcile"]
bj["API → Browser<br>202 Initialization pending"]
bk["DB → API<br>Commit outcome unknown<br>API → DB<br>Serialized primary reread: resolve prior save before abandonment"]
bl{"Outcome?"}:::d
bm["DB → API<br>Session UPLOADING"]
bn["API → Browser<br>Upload ID, part size, expiry"]
bo["API → DB<br>Save history; cleanup only if abandoned<br>No parent overwrite/active-attempt abort"]
bp["API → Browser<br>202 Initialization pending"]
bq["DB → API<br>Attempt has no UploadId<br>API → DB<br>Atomically abandon under init fence, set parent retryable,<br>persist exact ABORT_MULTIPART intent<br>API → S3<br>Abort this exact UploadId"]
br{"Outcome?"}:::d
bs["S3 → API<br>Multipart upload absent<br>API → DB<br>Finish confirmed cleanup intent; never reset parent"]
bt["S3 → API<br>Cleanup unresolved<br>API → DB<br>Retain historical cleanup pending; never reset parent"]
bu["API → Browser<br>Retry with the same idempotency key"]
bv["DB → API<br>Reservation state unknown<br>Note (API/S3): Preserve the S3 upload<br>Do not abort or guess<br>API → DB<br>Best-effort flag for reconciliation"]
bw["API → Browser<br>202 Initialization pending"]
end

subgraph process_B["B. Request signed URLs and upload parts"]
bx(["B. Request signed URLs and upload parts"]):::e
by{"Loop: Each batch of required parts"}:::d
bz(["Loop finished"]):::c
ca["Browser → API<br>POST /uploads/{uploadId}/parts/urls<br>Note (Browser): Requested part numbers<br>API → API<br>Authenticate creator<br>API → DB<br>Load and authorize upload session<br>DB → API<br>Session state and ownership"]
cb{"Outcome?"}:::d
cc["API → Browser<br>403 Forbidden"]
cd["API → Browser<br>Upload session unavailable"]
ce["API → Browser<br>Current upload state"]
cf["API → API<br>Validate requested part range"]
cg["API → Browser<br>Short-lived signed PUT URLs"]
ch{"Loop: Each part, possibly in parallel"}:::d
ci(["Loop finished"]):::c
cj["Browser → S3<br>PUT part with provider-supported checksum"]
ck{"Outcome?"}:::d
cl["S3 → Browser<br>ETag and checksum result<br>Note (Browser): Store part number, opaque ETag,<br>and checksum locally"]
cm["S3 → Browser<br>403 Expired signature<br>Browser → API<br>Request replacement URL"]
cn["API → Browser<br>New signed URL"]
co["S3 → Browser<br>Upload error<br>Note (Browser): Retry part with backoff"]
cp["Note (Browser): Calculate and display<br>browser-side upload progress"]:::n
end

subgraph process_C["C. Resume interrupted upload — independent optional path"]
cq(["C. Resume interrupted upload — independent optional path"]):::e
cr{"Browser closed or connection interrupted"}:::d
cs(["Optional path not taken"]):::c
ct["Note (DB): Session remains UPLOADING"]:::n
cu["Browser → API<br>GET /uploads/incomplete<br>API → API<br>Authenticate creator<br>API → DB<br>Find creator's resumable sessions<br>DB → API<br>Incomplete upload sessions"]
cv["API → Browser<br>Resume options<br>Note (Browser): Creator selects original file again"]
cw["Browser → API<br>POST /uploads/{uploadId}/resume<br>Note (Browser): Size, lastModified and sampled SHA-256<br>from beginning, middle and end<br>Filename is informational<br>API → DB<br>Load stored fingerprint and session<br>DB → API<br>Fingerprint, key, UploadId, part size<br>API → API<br>Compare resume fingerprint<br>with the stored fingerprint<br>Note (API): Fingerprint prevents accidental mismatch<br>It is not an integrity guarantee"]
cx{"Outcome?"}:::d
cy["API → Browser<br>409 File does not match upload"]
cz{"Loop: Until every ListParts page is read"}:::d
da(["Loop finished"]):::c
db["API → S3<br>ListParts with continuation marker<br>S3 → API<br>Part page and next marker"]
dc["API → API<br>Build completed and missing part lists"]
dd["API → Browser<br>Part size, completed parts, missing parts<br>Note (Browser): Browser skips completed parts"]
de["Browser → API<br>Request URLs for missing parts<br>API → DB<br>Confirm session still UPLOADING<br>DB → API<br>Session active"]
df["API → Browser<br>New signed URLs"]
dg{"Loop: Each missing part"}:::d
dh(["Loop finished"]):::c
di["Browser → S3<br>PUT missing part with<br>provider-supported checksum<br>S3 → Browser<br>Opaque ETag and checksum result"]
end

subgraph process_D["D. Cancel or expire upload — independent terminal paths"]
dj(["D. Cancel or expire upload — independent terminal paths"]):::e
dk{"Creator requests cancellation"}:::d
dl(["Optional path not taken"]):::c
dm["Browser → API<br>DELETE /uploads/{uploadId}<br>API → API<br>Authenticate creator<br>API → DB<br>Guarded transition to CANCEL_PENDING<br>Note (DB): Set cleanup_pending = true<br>Persist ABORT_MULTIPART intent in the same transaction"]
dn{"Outcome?"}:::d
do["DB → API<br>Session reserved for cancellation<br>API → S3<br>Abort exact UploadId<br>S3 → API<br>Abort response<br>API → S3<br>Inspect exact multipart UploadId"]
dp{"Outcome?"}:::d
dq["S3 → API<br>Multipart upload definitively absent<br>API → DB<br>Mark ABORTED, finish cleanup intent<br>and cleanup_pending = false"]
dr["API → Browser<br>Upload cancelled"]
ds["S3 → API<br>Multipart upload still exists<br>API → DB<br>Keep CANCEL_PENDING<br>and cleanup_pending = true"]
dt["API → Browser<br>Cancellation accepted"]
du["S3 → API<br>Storage result is inconclusive<br>Note (API/S3): Do not infer absence or delete<br>from an unknown result<br>API → DB<br>Keep CANCEL_PENDING<br>and cleanup_pending = true"]
dv["API → Browser<br>Cancellation accepted"]
dw["DB → API<br>Cancellation rejected"]
dx["API → Browser<br>409 Upload can no longer be cancelled"]
dy["DB → API<br>Existing terminal state"]
dz["API → Browser<br>Return existing result"]
ea["Note (Browser): Cancelled flow ends here"]:::n
eb{"Scheduled upload expiration"}:::d
ec(["Optional path not taken"]):::c
ed["API → DB<br>Find expired UPLOADING sessions<br>DB → API<br>Expiration candidates"]
ee{"Loop: Each expiration candidate"}:::d
ef(["Loop finished"]):::c
eg["API → DB<br>Guarded transition to EXPIRE_PENDING<br>Note (DB): Set cleanup_pending = true<br>Persist ABORT_MULTIPART intent in the same transaction"]
eh{"Outcome?"}:::d
ei["DB → API<br>Session reserved for expiration<br>API → S3<br>Abort exact UploadId<br>S3 → API<br>Abort result<br>API → S3<br>Inspect exact multipart UploadId"]
ej{"Outcome?"}:::d
ek["S3 → API<br>Multipart upload definitively absent<br>API → DB<br>Mark EXPIRED, finish cleanup intent<br>and cleanup_pending = false"]
el["S3 → API<br>Multipart upload still exists<br>API → DB<br>Keep EXPIRE_PENDING<br>and cleanup_pending = true"]
em["S3 → API<br>Storage result is inconclusive<br>API → DB<br>Keep EXPIRE_PENDING<br>and cleanup_pending = true"]
en["DB → API<br>Skip candidate"]
end

subgraph process_E["E. Complete, recover, and verify upload"]
eo(["E. Complete, recover, and verify upload"]):::e
ep["Browser → API<br>POST /uploads/{uploadId}/complete<br>Note (Browser): Ordered part numbers,<br>opaque ETags and part checksums<br>API → API<br>Authenticate creator and validate manifest syntax<br>API → DB<br>Authorize and acquire or reclaim completion lease<br>Persist submitted manifest and hash before storage calls<br>Note (DB): Guard UPLOADING to COMPLETING, or reclaim expired COMPLETING lease<br>Increment completion version on reclaim, use saved manifest<br>Record owner, lease expiry and reconciliation deadline<br>DB → API<br>State, saved manifest, exact storage identity,<br>completion version, owner and review flag"]
eq{"Outcome?"}:::d
er["API → Browser<br>Existing media ID and status"]
es["API → Browser<br>Upload cannot be completed"]
et["API → Browser<br>409 Completion manifest conflict"]
eu["API → Browser<br>202 Completion pending"]
ev["API → DB<br>Keep COMPLETING and durably flag operator review<br>Stop automatic completion submissions, retain objects"]
ew["API → Browser<br>202 Completion pending"]
ex["API → S3<br>Read final object attributes<br>S3 → API<br>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ey{"Outcome?"}:::d
ez["API → API<br>Verify size, media metadata,<br>and provider checksum against saved manifest"]
fa{"Outcome?"}:::d
fb["Note (API/S3): Previous S3 completion succeeded<br>but database update did not"]:::n
fc["API → DB<br>Recover upload, job, and outbox transaction<br>Note (DB): Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
fd{"Outcome?"}:::d
fe["DB → API<br>Recovery committed"]
ff["API → Browser<br>202 Media QUEUED"]
fg["DB → API<br>Commit failed or response lost<br>Note (API/DB): Preserve object and reread database outcome<br>Reconciliation retries the idempotent transaction"]
fh["API → Browser<br>503 Retry completion request"]
fi["API → DB<br>Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>API → S3<br>Attempt deletion of positively identified invalid object<br>API → DB<br>Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
fj["API → Browser<br>Upload verification failed"]
fk["API → DB<br>Keep COMPLETING and schedule reconciliation"]
fl["API → Browser<br>202 Completion pending"]
fm{"Loop: Until every ListParts page is read or lookup becomes inconclusive or absent"}:::d
fn(["Loop finished"]):::c
fo["API → S3<br>ListParts with continuation marker<br>S3 → API<br>VERIFIED_EXISTS page,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
fp{"Outcome?"}:::d
fq["API → DB<br>Keep COMPLETING and schedule reconciliation"]
fr["API → Browser<br>202 Completion pending"]
fs["API → S3<br>Recheck final object after multipart disappearance<br>S3 → API<br>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ft{"Outcome?"}:::d
fu["API → API<br>Verify size, metadata and checksum against saved manifest<br>API → DB<br>Recover upload, job, and outbox transaction<br>Note (DB): Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
fv{"Outcome?"}:::d
fw["API → Browser<br>202 Media QUEUED"]
fx["API → Browser<br>503 Retry completion request"]
fy["API → DB<br>Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>API → S3<br>Attempt deletion of positively identified invalid object<br>API → DB<br>Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
fz["API → Browser<br>Upload verification failed"]
ga["API → DB<br>Keep COMPLETING and record unresolved completion outcome<br>An older storage request may still be in flight"]
gb["API → Browser<br>202 Completion pending"]
gc["API → API<br>Validate part count, order, opaque ETags<br>and checksums against saved manifest"]
gd{"Outcome?"}:::d
ge["API → DB<br>Guarded return to UPLOADING, release claim<br>Permit replacement manifest only in a new completion version"]
gf["API → Browser<br>Missing or invalid parts"]
gg["API → DB<br>Persist validated manifest and completion-call intent<br>Require current owner, version, unexpired lease, deadline not reached and no review flag"]
gh{"Outcome?"}:::d
gi["API → API<br>Stop without issuing storage completion<br>Reread ownership and call-intent state"]
gj["API → Browser<br>202 Completion pending"]
gk["API → S3<br>CompleteMultipartUpload using saved manifest and exact UploadId<br>S3 → API<br>Completion response or ambiguous transport outcome<br>API → API<br>Parse response body, do not trust HTTP status alone<br>Record definitive or ambiguous call outcome<br>API → S3<br>Read final object attributes"]
gl["S3 → API<br>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
gm{"Outcome?"}:::d
gn["API → API<br>Verify size, metadata and provider checksum<br>API → DB<br>Commit upload, job, and outbox<br>Note (DB): Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
go{"Outcome?"}:::d
gp["DB → API<br>Transaction committed"]
gq["API → Browser<br>202 Media QUEUED"]
gr["DB → API<br>Commit failed or response lost<br>API → API<br>Preserve object and reread database outcome"]
gs["API → Browser<br>503 Retry completion request"]
gt["API → DB<br>Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>API → S3<br>Attempt deletion of positively identified invalid object<br>API → DB<br>Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
gu["API → Browser<br>Upload verification failed"]
gv["API → DB<br>Keep COMPLETING and schedule reconciliation<br>Do not infer failure from disappearance or timeout"]
gw["API → Browser<br>202 Completion pending"]
gx["API → DB<br>Keep COMPLETING and schedule reconciliation<br>Note (API/S3): Do not inspect multipart state<br>or delete after an unknown object lookup"]
gy["API → Browser<br>202 Completion pending"]
end

subgraph process_F["F. Dispatch processing job through transactional outbox"]
gz(["F. Dispatch processing job through transactional outbox"]):::e
ha{"Loop: Each due publishable outbox event"}:::d
hb(["Loop finished"]):::c
hc["Dispatcher → DB<br>Claim event with dispatcher lease<br>where available_at is at or before database time<br>DB → Dispatcher<br>Event ID, job ID and payload<br>Dispatcher → RabbitMQ<br>Publish persistent message with mandatory routing<br>Note (Dispatcher/RabbitMQ): Durable exchange and queue<br>Explicit routing key and binding<br>Stable event ID and job ID"]
hd{"Outcome?"}:::d
he["RabbitMQ → Dispatcher<br>ACK and routing outcome accepted"]
hf["Dispatcher → DB<br>Mark event PUBLISHED"]
hg{"Outcome?"}:::d
hh["Note (Dispatcher/DB): Event may be published again<br>consumer must be idempotent"]:::n
hi["DB → Dispatcher<br>Event PUBLISHED"]
hj["RabbitMQ → Dispatcher<br>Returned message<br>Dispatcher → DB<br>Release lease and schedule retry"]
hk["RabbitMQ → Dispatcher<br>Publication rejected<br>Dispatcher → DB<br>Release lease and schedule retry"]
hl["RabbitMQ → Dispatcher<br>Publication outcome unknown<br>Dispatcher → DB<br>Release lease and schedule retry"]
end

subgraph process_G["G. Deliver and claim processing job"]
hm(["G. Deliver and claim processing job"]):::e
hn["RabbitMQ → Worker<br>Deliver processing message<br>Note (RabbitMQ): Delivery remains unacknowledged<br>until a durable outcome<br>Note (RabbitMQ/Worker): Manual acknowledgement policy<br>Prefetch equals worker concurrency<br>Consumer timeout exceeds measured maximum duration<br>Unexpected redelivery is controlled by fencing<br>Worker → DB<br>Atomically check due time and shared attempt limit<br>then claim job and create attempt<br>Note (DB): One configured maximum total attempt count across G, H and L<br>Increment once only on successful claim below the limit<br>DB → Worker<br>Job state, attempt ID,<br>lease version and lease result"]
ho{"Outcome?"}:::d
hp["Worker → RabbitMQ<br>ACK duplicate delivery"]
hq["Worker → RabbitMQ<br>ACK duplicate delivery<br>Note (Worker/DB): Active worker continues<br>stale-lease recovery handles abandonment"]
hr["Worker → RabbitMQ<br>ACK early duplicate, durable due outbox event remains"]
hs["Worker → DB<br>Atomically mark FAILED and persist operator-review outcome<br>Do not create attempt or retry event"]
ht{"Outcome?"}:::d
hu["Worker → RabbitMQ<br>ACK delivery after durable failure"]
hv["Worker → RabbitMQ<br>Do not ACK and allow redelivery"]
hw["Note (DB): Attempt ID<br>Lease version<br>Lease owner<br>Lease expiry<br>Attempt count"]:::n
hx["Note (Worker/RabbitMQ): Processing durations are measured<br>before final timeout values are chosen"]:::n
hy(["Run both routines concurrently"]):::p
hz(["Both routines ended"]):::p
ia["Worker → Worker<br>Start renewal immediately after claim<br>Note (Worker): Renew at a configured fraction<br>of the lease duration"]
ib{"Loop: Until the processing attempt ends"}:::d
ic(["Loop finished"]):::c
id["Worker → DB<br>Renew using job ID, attempt ID,<br>and lease version"]
ie{"Outcome?"}:::d
if["DB → Worker<br>Lease extended"]
ig["DB → Worker<br>Renewal outcome inconclusive<br>Worker → Worker<br>Retry renewal with bounded backoff"]
ih["DB → Worker<br>Renewal rejected or unavailable<br>Worker → Worker<br>Cancel processing context<br>Note (Worker): Stop FFmpeg and S3 output operations<br>Do not commit terminal state or schedule retry"]
ii["Worker → Worker<br>Stop renewal when attempt context ends"]
ij["Note (Worker/DB): Every progress and terminal write<br>requires the current attempt ID and lease version"]:::n
ik["Worker → DB<br>Progress = INSPECTING<br>Worker → S3<br>Read private original video<br>S3 → Worker<br>Source video stream<br>Worker → Worker<br>Calculate canonical SHA-256 while reading"]
il["Worker → DB<br>Save canonical checksum using lease version<br>Worker → Worker<br>Inspect source with ffprobe<br>Note (Worker): Integrity hashing is separate from ffprobe<br>Container, codecs, duration,<br>dimensions, frame rate and audio"]
im{"Outcome?"}:::d
in["Worker → DB<br>Conditionally mark FAILED<br>Note (DB): Require current attempt ID<br>and lease version"]
io{"Outcome?"}:::d
ip["DB → Worker<br>Permanent failure committed<br>Worker → RabbitMQ<br>ACK permanent failure"]
iq["DB → Worker<br>Update rejected<br>Worker → RabbitMQ<br>ACK stale attempt"]
ir["Worker → DB<br>Save source metadata using lease version<br>DB → Worker<br>Source metadata stored"]
end

subgraph process_H["H. Transcode and generate attempt-specific outputs"]
is(["H. Transcode and generate attempt-specific outputs"]):::e
it["Worker → DB<br>Progress = TRANSCODING<br>Worker → Worker<br>Select output renditions<br>Worker → Worker<br>Transcode video and audio<br>Worker → Worker<br>Generate HLS master playlist"]
iu["Worker → Worker<br>Generate rendition playlists<br>Worker → Worker<br>Generate poster and thumbnails<br>Worker → DB<br>Progress = UPLOADING_OUTPUTS"]
iv{"Loop: Each required rendition or artifact"}:::d
iw(["Loop finished"]):::c
ix["Worker → S3<br>PUT media/{mediaId}/attempts/{attemptId}/..."]
iy{"Outcome?"}:::d
iz["S3 → Worker<br>Upload successful"]
ja["S3 → Worker<br>Upload error<br>Note (Worker): Required output incomplete"]
jb["Worker → DB<br>Progress = VERIFYING_OUTPUTS<br>Worker → S3<br>Verify attempt output inventory<br>S3 → Worker<br>FOUND inventory,<br>CONFIRMED_NOT_FOUND, or UNKNOWN<br>Worker → Worker<br>Validate HLS manifests and references"]
jc{"Outcome?"}:::d
jd["Worker → DB<br>Progress = FINALIZING<br>Worker → DB<br>Commit active version and READY<br>Note (DB): Require current attempt ID<br>and lease version<br>Save attempt prefix<br>and output metadata"]
je{"Outcome?"}:::d
jf["DB → Worker<br>READY committed"]
jg["Worker → RabbitMQ<br>ACK completed job"]
jh["DB → Worker<br>READY rejected by fencing<br>Worker → S3<br>Leave stale attempt for cleanup<br>Worker → RabbitMQ<br>ACK stale delivery"]
ji["Worker → DB<br>Resolve failure using attempt ID<br>and lease version<br>Note (DB): Use the shared maximum total attempt count<br>Attempt counter is not incremented while scheduling retry"]
jj{"Outcome?"}:::d
jk["DB → Worker<br>Failure update rejected by fencing<br>Note (Worker): Stop without changing job state<br>or scheduling a retry<br>Worker → S3<br>Leave stale attempt for cleanup<br>Worker → RabbitMQ<br>ACK stale delivery"]
jl["DB → Worker<br>Commit RETRYING, next-attempt time<br>and retry outbox event atomically"]
jm["Worker → RabbitMQ<br>ACK original delivery<br>Note (Dispatcher/RabbitMQ): Dispatcher publishes retry later<br>Next claim increments attempt count"]
jn["DB → Worker<br>Commit FAILED using current fencing values<br>Worker → RabbitMQ<br>Reject without requeue<br>Note (RabbitMQ): RabbitMQ routes message<br>to dead-letter queue"]
jo["DB → Worker<br>Failure outcome is not durable<br>Worker → RabbitMQ<br>Do not ACK and allow redelivery"]
end

subgraph process_I["I. Creator status polling runs independently during dispatch and processing"]
jp(["I. Creator status polling runs independently during dispatch and processing"]):::e
jq{"Loop: While media is not READY or FAILED"}:::d
jr(["Loop finished"]):::c
js["Browser → API<br>GET /media/{mediaId}/status<br>API → API<br>Authenticate creator<br>API → DB<br>Read media and processing state<br>DB → API<br>State, milestone and safe progress"]
jt["API → Browser<br>QUEUED, PROCESSING,<br>RETRYING, READY or FAILED"]
ju{"Outcome?"}:::d
jv["API → Browser<br>READY with poster and video metadata"]
jw["API → Browser<br>FAILED with creator-safe error code"]
end

subgraph process_J["J. Creator reviews and publishes content"]
jx(["J. Creator reviews and publishes content"]):::e
jy{"Creator requests publication"}:::d
jz(["Optional path not taken"]):::c
ka["Browser → API<br>POST /content/{contentId}/publish<br>API → API<br>Authenticate creator<br>API → DB<br>Load platform permission and content state<br>DB → API<br>Ownership, role, media and access rules"]
kb{"Outcome?"}:::d
kc["API → Browser<br>403 Forbidden"]
kd["API → Browser<br>409 Media is not ready"]
ke["API → Browser<br>422 Publication requirements not met"]
kf["API → DB<br>Guarded transition DRAFT to PUBLISHED<br>DB → API<br>Content PUBLISHED"]
kg["API → Browser<br>Content published"]
end

subgraph process_K["K. Scheduled upload reconciliation — independent workflow"]
kh(["K. Scheduled upload reconciliation — independent workflow"]):::e
ki["API → DB<br>Select current INITIALIZING/INITIALIZING_RETRYABLE IDs<br>with expired/released leases; not ownership<br>DB → API<br>Candidate upload IDs and expected attempt identities<br>Note (API/DB): Exclude active leases and UPLOADING/later states<br>Abandoned history uses L discovery, never parent recovery"]
kj{"Loop: Each expired initialization attempt"}:::d
kk(["Loop finished"]):::c
kl["API → DB<br>Claim expected current eligible ID: DB-time expired/released lease<br>Increment version; assign owner/expiry<br>DB → API<br>Confirmed claim and exact attempt, or rejected/unknown"]
km{"Outcome?"}:::d
kn["API → API<br>Skip; reread unknown claims before work"]
ko{"Outcome?"}:::d
kp["API → S3<br>Inspect exact UploadId<br>S3 → API<br>VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
kq{"Outcome?"}:::d
kr["API → DB<br>Recover session and mark UPLOADING<br>Note (API/DB): Init-fenced; rejected/unknown writes require reread"]
ks["API → DB<br>Mark INITIALIZING_RETRYABLE"]
kt["Note (API/S3): Preserve the recoverable state<br>and do not abort"]:::n
ku["API → DB<br>Retain for reconciliation retry"]
kv["API → S3<br>List all multipart pages for the<br>exact attempt-specific object key<br>S3 → API<br>VERIFIED_EXISTS list,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
kw{"Outcome?"}:::d
kx["API → DB<br>Mark INITIALIZING_RETRYABLE"]
ky["Note (API/S3): Do not infer absence<br>or delete anything"]:::n
kz["API → DB<br>Retain for reconciliation retry"]
la["Note (API/S3): Never choose one and associate it<br>using the object key alone"]:::n
lb["API → DB<br>Under init fence recheck UploadId absent; atomically abandon,<br>set parent retryable and save exact orphan abort intents"]
lc{"Outcome?"}:::d
ld{"Loop: Each unassociated UploadId"}:::d
le(["Loop finished"]):::c
lf["API → DB<br>Claim exact orphan cleanup intent and reconfirm abandoned eligibility<br>API → S3<br>Abort exact orphaned UploadId<br>S3 → API<br>Abort response<br>API → S3<br>Inspect that exact UploadId"]
lg["S3 → API<br>CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
lh["API → DB<br>Finish/retain intents under cleanup lease; never reset parent"]
li["API → API<br>No abort; reread claim, identity and intent"]
lj["Note (API/DB): K1/K2 parent writes and lease release require init fence<br>Storage observations alone authorize neither state changes nor aborts"]:::n
lk["API → DB<br>Find stale COMPLETING sessions and review-flagged sessions due for read-only checks<br>DB → API<br>Completion candidates"]
ll{"Loop: Each stale completion"}:::d
lm(["Loop finished"]):::c
ln["API → DB<br>Acquire expired completion lease using database time<br>Increment version and load saved manifest, call intents and deadline"]
lo{"Outcome?"}:::d
lp["API → API<br>Skip candidate, do not mutate storage"]
lq["API → DB<br>Preserve COMPLETING and flag internal inconsistency for operator review<br>Note (API/S3): Do not submit completion or delete without verification inputs"]
lr["DB → API<br>Current owner and version, manifest and exact storage identity<br>API → DB<br>If deadline reached, persist operator-review flag<br>and stop automatic completion submissions<br>API → S3<br>Read final object attributes<br>S3 → API<br>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ls{"Outcome?"}:::d
lt["API → API<br>Verify size, media metadata and provider checksum against saved manifest"]
lu{"Outcome?"}:::d
lv["API → DB<br>Recover UPLOADED, job and outbox<br>Note (DB): Fenced transaction, unique job and event<br>Clear review flag only after verified recovery"]
lw["API → DB<br>Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>API → S3<br>Attempt deletion of positively identified invalid object<br>API → DB<br>Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
lx["API → DB<br>Keep COMPLETING and schedule non-destructive recheck"]
ly["API → DB<br>Preserve COMPLETING and objects, retain operator review<br>Schedule only non-destructive storage checks"]
lz["API → S3<br>Inspect exact multipart UploadId and read all part pages<br>S3 → API<br>VERIFIED_EXISTS, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ma{"Outcome?"}:::d
mb["API → API<br>Validate stored manifest against uploaded parts"]
mc{"Outcome?"}:::d
md["API → DB<br>Fenced return to UPLOADING with creator-safe error<br>Release claim, allow new manifest only in a new version"]
me["API → DB<br>Persist validated manifest and completion-call intent<br>Require current owner, version, unexpired lease, deadline not reached and no review flag"]
mf{"Outcome?"}:::d
mg["API → API<br>Stop without issuing completion, reread guarded intent"]
mh["API → S3<br>CompleteMultipartUpload using saved manifest and exact UploadId<br>S3 → API<br>Completion response or ambiguous transport outcome<br>API → API<br>Parse body and record call outcome, HTTP status alone is insufficient<br>API → S3<br>Read final object attributes"]
mi["S3 → API<br>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
mj{"Outcome?"}:::d
mk["API → API<br>Verify size, metadata and checksum against saved manifest"]
ml["API → DB<br>Recover UPLOADED, job and outbox"]
mm["API → DB<br>Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>API → S3<br>Attempt deletion of positively identified invalid object<br>API → DB<br>Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
mn["API → DB<br>Keep COMPLETING and schedule non-destructive recheck"]
mo["API → S3<br>Recheck final object after multipart disappearance<br>S3 → API<br>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
mp{"Outcome?"}:::d
mq["API → API<br>Verify size, metadata and checksum against saved manifest"]
mr["API → DB<br>Recover UPLOADED, job and outbox"]
ms["API → DB<br>Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>API → S3<br>Attempt deletion of positively identified invalid object<br>API → DB<br>Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
mt["API → DB<br>Preserve COMPLETING and unresolved call intents<br>Do not fail while an earlier request may be in flight"]
mu["API → DB<br>Keep COMPLETING and schedule non-destructive recheck"]
mv["API → DB<br>Preserve COMPLETING and retry non-destructive object lookup<br>Note (API/S3): Do not inspect multipart state or delete any object"]
mw["Note (API/DB): Recovery commits, reopening and review updates are fenced<br>Failed or uncertain database commits are reread and retried idempotently<br>Missing manifest is an internal inconsistency: flag review and preserve objects"]:::n
end

subgraph process_L["L. Scheduled processing recovery and cleanup — independent workflow"]
mx(["L. Scheduled processing recovery and cleanup — independent workflow"]):::e
my["API → DB<br>Find expired processing leases<br>DB → API<br>Stale processing attempts"]
mz{"Loop: Each stale processing attempt"}:::d
na(["Loop finished"]):::c
nb["API → DB<br>Atomically fence expired attempt and check shared attempt limit<br>Note (DB): Require expired lease version and database time<br>Do not increment attempt count during recovery"]
nc{"Outcome?"}:::d
nd["API → DB<br>Fence expired attempt and create retry transaction<br>Note (DB): Atomically mark RETRYING and create one due retry outbox event"]
ne["API → DB<br>Atomically mark FAILED and persist operator-review outcome<br>Create no retry event or attempt<br>Note (API/RabbitMQ): Recovery owns no broker delivery and cannot reject one<br>Later duplicate deliveries observe FAILED and are acknowledged"]
nf["API → API<br>Skip or retry recovery, do not schedule uncommitted work"]
ng["API → DB<br>Find abandoned attempt prefixes<br>DB → API<br>Non-active attempt IDs<br>API → DB<br>Persist deduplicated DELETE_ATTEMPT_PREFIX intents<br>only for fenced, abandoned, non-active outputs"]
nh{"Loop: Each abandoned attempt"}:::d
ni(["Loop finished"]):::c
nj["API → DB<br>Claim prefix cleanup intent and reconfirm fenced abandoned eligibility"]
nk{"Outcome?"}:::d
nl["API → S3<br>Delete attempt-specific objects<br>S3 → API<br>Deletion response<br>API → S3<br>Inspect exact attempt prefix<br>S3 → API<br>CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
nm{"Outcome?"}:::d
nn["API → DB<br>Record cleanup complete and finish prefix intent"]
no["API → DB<br>Keep cleanup pending"]
np["API → DB<br>Retain intent for reconciliation without deleting"]
nq["API → DB<br>Claim due typed cleanup intents with a cleanup lease<br>Note (DB): Includes cancellation, expiration, initialization orphans,<br>FAILED original deletions and abandoned output prefixes<br>DB → API<br>Operation, exact target, cleanup identity and lease"]
nr{"Loop: Each leased cleanup intent"}:::d
ns(["Loop finished"]):::c
nt["API → DB<br>Reconfirm cleanup lease and target eligibility"]
nu{"Outcome?"}:::d
nv["API → DB<br>Preserve intent for reconciliation, do not delete or abort"]
nw{"Outcome?"}:::d
nx["API → S3<br>Abort exact provider, bucket, key and UploadId<br>API → S3<br>Inspect that exact multipart UploadId"]
ny["API → S3<br>Delete exact positively identified invalid object and version<br>API → S3<br>Inspect that exact object or version"]
nz["API → S3<br>Delete only fenced abandoned attempt prefix<br>API → S3<br>Inspect exact prefix"]
oa["S3 → API<br>CONFIRMED_NOT_FOUND, VERIFIED_EXISTS, or UNKNOWN"]
ob{"Outcome?"}:::d
oc["API → DB<br>Finish intent using cleanup lease<br>Clear cleanup_pending only when all target intents finished<br>Note (DB): Cancellation becomes ABORTED, expiration becomes EXPIRED<br>Invalid media stays FAILED, cleanup does not republish or recover it"]
od["API → DB<br>Retain intent with bounded backoff and last outcome<br>Do not treat timeout or unknown result as deletion"]
oe["API → DB<br>Confirm separate abandoned-ID discovery lease before storage work<br>API → S3<br>List all multipart pages for exact abandoned keys; include late UploadIds<br>S3 → API<br>Exact orphan UploadIds, confirmed absence, or UNKNOWN<br>API → DB<br>Discovery-fenced: confirm abandonment, save exact abort intents<br>No parent reset; retain while old creates may finish"]
of["S3 → S3<br>Lifecycle rule aborts old incomplete multipart uploads<br>Note (S3): Final safety net for orphaned<br>multipart uploads<br>API → DB<br>Archive old published outbox events<br>API → DB<br>Report dead-letter jobs and durable operator-review outcomes<br>Note (API/S3): Database state, S3 objects, processing attempts,<br>outbox events and RabbitMQ messages are reconciled idempotently"]
end

aa-->ab
ab-->ac
ac-->ad
ad-->ae
ae-->af
af-->ag
ag-->ah
ai-->aj
aj-->ak
ak-->|"Authentication or authorization fails"|al
ak-->|"Creator authorized"|am
am-->an
an-->|"Invalid file or quota exceeded"|ao
an-->|"Request valid"|ap
ap-->aq
aq-->|"Same key used for different request"|ar
ar-->as
aq-->|"Existing usable or completed session"|at
at-->au
aq-->|"Existing initialization lease is active"|av
av-->aw
aq-->|"New or retryable initialization claimed"|ax
ax-->ay
ay-->az
az-->|"S3 initialization fails or outcome is unknown"|ba
ba-->bb
az-->|"S3 initialization fails permanently"|bc
bc-->bd
az-->|"S3 upload created"|be
be-->bf
bf-->|"Database acknowledges update"|bg
bg-->bh
bf-->|"Initialization save rejected by fencing"|bi
bi-->bj
bf-->|"Database response is absent or ambiguous"|bk
bk-->bl
bl-->|"Exact UploadId saved for current UPLOADING attempt"|bm
bm-->bn
bl-->|"Obsolete attempt or another active owner"|bo
bo-->bp
bl-->|"UploadId absent; init fence permits abandonment"|bq
bq-->br
br-->|"Abort is definitively confirmed"|bs
br-->|"Abort outcome is unknown"|bt
bs-->bu
bt-->bu
bl-->|"PostgreSQL reread is unavailable"|bv
bv-->bw
bx-->by
by-->|"Finished"|bz
by-->|"Run / continue"|ca
ca-->cb
cb-->|"Session unauthorized"|cc
cb-->|"Session expired, aborted, or failed"|cd
cb-->|"Session not UPLOADING"|ce
cb-->|"Session active"|cf
cf-->cg
cg-->ch
ch-->|"Finished"|ci
ch-->|"Run / continue"|cj
cj-->ck
ck-->|"Part accepted"|cl
ck-->|"Signed URL expired"|cm
cm-->cn
ck-->|"Transient upload failure"|co
cl-->|"Recheck"|ch
cn-->|"Recheck"|ch
co-->|"Recheck"|ch
ci-->cp
cc-->|"Recheck"|by
cd-->|"Recheck"|by
ce-->|"Recheck"|by
cp-->|"Recheck"|by
cq-->cr
cr-->|"No"|cs
cr-->|"Yes"|ct
ct-->cu
cu-->cv
cv-->cw
cw-->cx
cx-->|"Selected file does not match"|cy
cx-->|"Selected file matches"|cz
cz-->|"Finished"|da
cz-->|"Run / continue"|db
db-->|"Recheck"|cz
da-->dc
dc-->dd
dd-->de
de-->df
df-->dg
dg-->|"Finished"|dh
dg-->|"Run / continue"|di
di-->|"Recheck"|dg
dj-->dk
dk-->|"No"|dl
dk-->|"Yes"|dm
dm-->dn
dn-->|"Transition accepted"|do
do-->dp
dp-->|"CONFIRMED_NOT_FOUND"|dq
dq-->dr
dp-->|"VERIFIED_EXISTS"|ds
ds-->dt
dp-->|"UNKNOWN"|du
du-->dv
dn-->|"Session is COMPLETING or UPLOADED"|dw
dw-->dx
dn-->|"Session already terminal"|dy
dy-->dz
dr-->ea
dt-->ea
dv-->ea
dx-->ea
dz-->ea
dj-->eb
eb-->|"No"|ec
eb-->|"Yes"|ed
ed-->ee
ee-->|"Finished"|ef
ee-->|"Run / continue"|eg
eg-->eh
eh-->|"Transition accepted"|ei
ei-->ej
ej-->|"CONFIRMED_NOT_FOUND"|ek
ej-->|"VERIFIED_EXISTS"|el
ej-->|"UNKNOWN"|em
eh-->|"State changed concurrently"|en
ek-->|"Recheck"|ee
el-->|"Recheck"|ee
em-->|"Recheck"|ee
en-->|"Recheck"|ee
eo-->ep
ep-->eq
eq-->|"Upload already UPLOADED or processing"|er
eq-->|"Upload ABORTED, EXPIRED, or FAILED"|es
eq-->|"Submitted manifest conflicts with active saved manifest"|et
eq-->|"Another completion attempt is active"|eu
eq-->|"Review flag set or reconciliation deadline reached"|ev
ev-->ew
eq-->|"Completion claim acquired"|ex
ex-->ey
ey-->|"FOUND"|ez
ez-->fa
fa-->|"Verification is VALID"|fb
fb-->fc
fc-->fd
fd-->|"Recovery transaction succeeds"|fe
fe-->ff
fd-->|"Recovery transaction fails"|fg
fg-->fh
fa-->|"Verification is INVALID"|fi
fi-->fj
fa-->|"Verification is UNKNOWN"|fk
fk-->fl
ey-->|"CONFIRMED_NOT_FOUND"|fm
fm-->|"Finished"|fn
fm-->|"Run / continue"|fo
fo-->|"Recheck"|fm
fn-->fp
fp-->|"Multipart lookup is UNKNOWN"|fq
fq-->fr
fp-->|"Multipart upload is CONFIRMED_NOT_FOUND"|fs
fs-->ft
ft-->|"Recheck FOUND and verification is VALID"|fu
fu-->fv
fv-->|"Recovery transaction succeeds"|fw
fv-->|"Recovery transaction failed or outcome unknown"|fx
ft-->|"Recheck FOUND and verification is INVALID"|fy
fy-->fz
ft-->|"Recheck absent or lookup or verification UNKNOWN"|ga
ga-->gb
fp-->|"Multipart upload is VERIFIED_EXISTS"|gc
gc-->gd
gd-->|"Parts missing or invalid"|ge
ge-->gf
gd-->|"Parts valid"|gg
gg-->gh
gh-->|"Completion-call guard rejected or database outcome unknown"|gi
gi-->gj
gh-->|"Completion-call intent confirmed"|gk
gk-->gl
gl-->gm
gm-->|"FOUND and verification is VALID"|gn
gn-->go
go-->|"Transaction succeeds"|gp
gp-->gq
go-->|"Transaction fails after S3 success"|gr
gr-->gs
gm-->|"FOUND and verification is INVALID"|gt
gt-->gu
gm-->|"Object absent or lookup or verification UNKNOWN"|gv
gv-->gw
ey-->|"UNKNOWN"|gx
gx-->gy
gz-->ha
ha-->|"Finished"|hb
ha-->|"Run / continue"|hc
hc-->hd
hd-->|"Positive publisher confirm and no mandatory return"|he
he-->hf
hf-->hg
hg-->|"Dispatcher crashes before marking published"|hh
hg-->|"Published state saved"|hi
hd-->|"Mandatory return reports unroutable message"|hj
hd-->|"Publisher sends NACK"|hk
hd-->|"Confirm timeout or connection loss"|hl
hh-->|"Recheck"|ha
hi-->|"Recheck"|ha
hj-->|"Recheck"|ha
hk-->|"Recheck"|ha
hl-->|"Recheck"|ha
hm-->hn
hn-->ho
ho-->|"Job already READY or permanently FAILED"|hp
ho-->|"Another worker owns a valid lease"|hq
ho-->|"Job not due yet"|hr
ho-->|"Attempt limit exhausted before claim"|hs
hs-->ht
ht-->|"Failure transaction committed"|hu
ht-->|"Database transaction failed"|hv
ho-->|"Job claim acquired"|hw
hw-->hx
hx-->hy
hy-->|"Independent lease-renewal routine"|ia
ia-->ib
ib-->|"Finished"|ic
ib-->|"Run / continue"|id
id-->ie
ie-->|"Renewal accepted"|if
ie-->|"Transient failure and retry budget remains"|ig
ie-->|"Ownership cannot be reconfirmed after retries"|ih
if-->|"Recheck"|ib
ig-->|"Recheck"|ib
ih-->|"Recheck"|ib
ic-->ii
ii-->hz
hy-->|"Fenced processing attempt"|ij
ij-->ik
ik-->il
il-->im
im-->|"Source corrupt, unsupported, or over limits"|in
in-->io
io-->|"Worker still owns lease"|ip
io-->|"Worker lease is stale"|iq
im-->|"Source accepted"|ir
ir-->is
is-->it
it-->iu
iu-->iv
iv-->|"Finished"|iw
iv-->|"Run / continue"|ix
ix-->iy
iy-->|"Artifact stored"|iz
iy-->|"Storage failure"|ja
iz-->|"Recheck"|iv
ja-->|"Recheck"|iv
iw-->jb
jb-->jc
jc-->|"Inventory FOUND and all required outputs verify"|jd
jd-->je
je-->|"Current attempt owns lease"|jf
jf-->jg
je-->|"Attempt lost lease"|jh
jc-->|"Output absent, invalid, or lookup UNKNOWN"|ji
ji-->jj
jj-->|"Worker no longer owns lease"|jk
jj-->|"Current attempt and retries remain"|jl
jl-->jm
jj-->|"Current attempt and retry limit exhausted"|jn
jj-->|"Database transaction fails"|jo
ip-->hz
iq-->hz
jg-->hz
jh-->hz
jk-->hz
jm-->hz
jn-->hz
jo-->hz
ip-. "Attempt context ends: stop renewal" .->ic
iq-. "Attempt context ends: stop renewal" .->ic
jg-. "Attempt context ends: stop renewal" .->ic
jh-. "Attempt context ends: stop renewal" .->ic
jk-. "Attempt context ends: stop renewal" .->ic
jm-. "Attempt context ends: stop renewal" .->ic
jn-. "Attempt context ends: stop renewal" .->ic
jo-. "Attempt context ends: stop renewal" .->ic
jp-->jq
jq-->|"Finished"|jr
jq-->|"Run / continue"|js
js-->jt
jt-->|"Recheck"|jq
jr-->ju
ju-->|"Processing completed"|jv
ju-->|"Processing failed"|jw
jx-->jy
jy-->|"No"|jz
jy-->|"Yes"|ka
ka-->kb
kb-->|"Creator lacks publishing permission"|kc
kb-->|"Media is not READY"|kd
kb-->|"Content metadata or access rules invalid"|ke
kb-->|"Publication valid"|kf
kf-->kg
kh-->ki
ki-->kj
kj-->|"Finished"|kk
kj-->|"Run / continue"|kl
kl-->km
km-->|"Claim rejected or outcome unknown"|kn
km-->|"Recovery claim confirmed"|ko
ko-->|"Database stores an exact UploadId"|kp
kp-->kq
kq-->|"VERIFIED_EXISTS"|kr
kq-->|"CONFIRMED_NOT_FOUND"|ks
kq-->|"UNKNOWN"|kt
kt-->ku
ko-->|"Database has no UploadId"|kv
kv-->kw
kw-->|"CONFIRMED_NOT_FOUND"|kx
kw-->|"UNKNOWN"|ky
ky-->kz
kw-->|"VERIFIED_EXISTS with orphan UploadIds"|la
la-->lb
lb-->lc
lc-->|"Abandonment and cleanup intents confirmed"|ld
ld-->|"Finished"|le
ld-->|"Run / continue"|lf
lf-->lg
lg-->|"Recheck"|ld
le-->lh
lc-->|"Guard rejected or database outcome unknown"|li
kn-->|"Recheck"|kj
kr-->|"Recheck"|kj
ks-->|"Recheck"|kj
ku-->|"Recheck"|kj
kx-->|"Recheck"|kj
kz-->|"Recheck"|kj
lh-->|"Recheck"|kj
li-->|"Recheck"|kj
kk-->lj
lj-->lk
lk-->ll
ll-->|"Finished"|lm
ll-->|"Run / continue"|ln
ln-->lo
lo-->|"Another completion owner has a valid lease or claim lost"|lp
lo-->|"Stored completion manifest is missing"|lq
lo-->|"Recovery claim acquired"|lr
lr-->ls
ls-->|"FOUND"|lt
lt-->lu
lu-->|"Verification is VALID"|lv
lu-->|"Verification is INVALID"|lw
lu-->|"Verification is UNKNOWN"|lx
ls-->|"CONFIRMED_NOT_FOUND and operator-review flag set"|ly
ls-->|"CONFIRMED_NOT_FOUND and automatic recovery permitted"|lz
lz-->ma
ma-->|"VERIFIED_EXISTS"|mb
mb-->mc
mc-->|"Parts missing or invalid"|md
mc-->|"Stored manifest is valid"|me
me-->mf
mf-->|"Completion-call guard rejected or database outcome unknown"|mg
mf-->|"Completion-call intent confirmed"|mh
mh-->mi
mi-->mj
mj-->|"FOUND and verification is VALID"|mk
mk-->ml
mj-->|"FOUND and verification is INVALID"|mm
mj-->|"Absent or lookup or verification UNKNOWN"|mn
ma-->|"Multipart upload is CONFIRMED_NOT_FOUND"|mo
mo-->mp
mp-->|"Recheck FOUND and verification is VALID"|mq
mq-->mr
mp-->|"Recheck FOUND and verification is INVALID"|ms
mp-->|"Absent or lookup or verification UNKNOWN"|mt
ma-->|"Multipart lookup is UNKNOWN"|mu
ls-->|"Object lookup is UNKNOWN"|mv
lv-->mw
lw-->mw
lx-->mw
ly-->mw
md-->mw
mg-->mw
ml-->mw
mm-->mw
mn-->mw
mr-->mw
ms-->mw
mt-->mw
mu-->mw
mv-->mw
lp-->|"Recheck"|ll
lq-->|"Recheck"|ll
mw-->|"Recheck"|ll
mx-->my
my-->mz
mz-->|"Finished"|na
mz-->|"Run / continue"|nb
nb-->nc
nc-->|"Retries remain under the shared limit"|nd
nc-->|"Attempt limit exhausted"|ne
nc-->|"Lease changed or recovery transaction failed"|nf
nd-->|"Recheck"|mz
ne-->|"Recheck"|mz
nf-->|"Recheck"|mz
na-->ng
ng-->nh
nh-->|"Finished"|ni
nh-->|"Run / continue"|nj
nj-->nk
nk-->|"Prefix cleanup lease and abandoned eligibility confirmed"|nl
nl-->nm
nm-->|"CONFIRMED_NOT_FOUND"|nn
nm-->|"VERIFIED_EXISTS or UNKNOWN"|no
nk-->|"Prefix lease lost or eligibility unknown"|np
nn-->|"Recheck"|nh
no-->|"Recheck"|nh
np-->|"Recheck"|nh
ni-->nq
nq-->nr
nr-->|"Finished"|ns
nr-->|"Run / continue"|nt
nt-->nu
nu-->|"Target is active, ownership changed, or eligibility unknown"|nv
nu-->|"Cleanup target eligible"|nw
nw-->|"Operation is ABORT_MULTIPART"|nx
nw-->|"Operation is DELETE_OBJECT"|ny
nw-->|"Operation is DELETE_ATTEMPT_PREFIX"|nz
nx-->oa
ny-->oa
nz-->oa
oa-->ob
ob-->|"CONFIRMED_NOT_FOUND"|oc
ob-->|"VERIFIED_EXISTS or UNKNOWN"|od
nv-->|"Recheck"|nr
oc-->|"Recheck"|nr
od-->|"Recheck"|nr
ns-->oe
oe-->of
og-. "New upload" .->ai
og-. "Interrupted upload selected" .->cq
og-. "Creator requests cancellation" .->dj
og-. "Creator submits completion" .->eo
og-. "Creator views media progress" .->jp
og-. "Creator requests publication" .->jx
oh-. "Scheduled expiration" .->dj
oh-. "Due work" .->gz
oh-. "Due work" .->kh
oh-. "Due work" .->mx
bh-. "New UPLOADING session" .->bx
bn-. "New UPLOADING session" .->bx
bb-. "Creator retries same key" .->ai
bu-. "Creator retries same key" .->ai
ff-. "Outbox event becomes due" .->gz
fw-. "Outbox event becomes due" .->gz
gq-. "Outbox event becomes due" .->gz
gf-. "Creator supplies missing parts" .->bx
fh-. "Client retries completion" .->eo
fx-. "Client retries completion" .->eo
gs-. "Client retries completion" .->eo
he-. "Accepted message delivered asynchronously" .->hm
jl-. "Retry outbox event becomes due" .->gz
jf-. "Creator reviews and chooses publication" .->jx
kr-. "Creator continues upload" .->bx
lv-. "Recovered outbox event becomes due" .->gz
ml-. "Recovered outbox event becomes due" .->gz
mr-. "Recovered outbox event becomes due" .->gz
nd-. "Retry outbox event becomes due" .->gz
dt-. "Scheduled pending-abort cleanup" .->mx
dv-. "Scheduled pending-abort cleanup" .->mx
bz-. "All required parts uploaded and creator completes" .->eo
dh-. "All required parts uploaded and creator completes" .->eo
```

## Rebuild or verify

Run `node video-upload-lifecycle/scripts/build-master-flowchart.mjs` from the repository root to regenerate this chart and its coverage report. Add `--check` to verify both files without changing them. The generator rejects unrecognized syntax, unmatched control blocks, missing process letters, missing handoff targets, or uncovered source statements.
