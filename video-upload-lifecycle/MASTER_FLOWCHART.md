# Complete master video upload flowchart

[Overview and process index](README.md) · [Original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md) · [Source coverage](MASTER_FLOWCHART_COVERAGE.md)

One Mermaid flowchart contains every message, note, branch, loop, optional path, and parallel routine from the original sequence diagram. Action nodes use the original participant codes; the actor legend gives their full names. A–L are visual groups; H remains within G's concurrent processing attempt through the control-flow edges.

Solid arrows follow the original local control flow. Dotted arrows identify independent triggers, state-dependent handoffs, or cancellation signals. A response ends its request, not the entire lifecycle. A loop's finished edge applies only when its stated condition is satisfied; it is not a shortcut around outstanding work. D's cancellation and scheduled expiration have separate entry paths. Status polling, dispatch, reconciliation, and cleanup run independently. Notes supply context rather than additional executable operations.

The four earlier review resolutions cover saved-manifest completion recovery, storage rechecks and operator review, a shared attempt limit, and durable typed cleanup. See the [resolutions](README.md#review-concerns-and-resolutions). The later audit adds [initialization fencing](README.md#initialization-ownership-and-history), combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy), and finding 4's [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract). Original findings 5–8 remain open. This documents intended behavior; the upload pipeline is not implemented yet.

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
aa["Note (A/S): Storage lookups return FOUND or VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN<br>UNKNOWN never proves absence or authorizes deletion"]:::n
ab["Note (A/D): Every completion state write requires current completion version and lease owner<br>Reclaim only expired leases using database time<br>Database fencing cannot cancel an already-issued storage request"]:::n
ac["Note (A/D): Persist manifest per completion version: ordered part numbers, ETags, checksums,<br>expected size and metadata, provider, bucket, key and exact S3 UploadId<br>Retry uses saved manifest, missing parts may reopen UPLOADING with a new version"]:::n
ad["Note (A/S): Cleanup intents are durable and deduplicated by operation and exact target<br>ABORT_MULTIPART uses provider, bucket, key and UploadId<br>DELETE_OBJECT uses provider, bucket, key and object version when applicable<br>DELETE_ATTEMPT_PREFIX uses provider, bucket, prefix and attempt identity"]:::n
ae["Note (A/D): Persist cleanup intent atomically with the associated state change before deletion or abort<br>If commit outcome is unknown, reread the intent before storage mutation<br>Lease cleanup work and retain unresolved targets with backoff until confirmed absent"]:::n
af["Note (A/D): Parent: current init ID/version/owner/expiry<br>History: immutable ID/provider/bucket/key; observed UploadIds"]:::n
ag["Note (A/D): Init fence: current ID/version/owner, DB-time valid lease, eligible state<br>Retry atomically abandons old ID, creates new ID/key, switches parent and advances ownership<br>Abandonment is irreversible"]:::n
ah["Note (A/S): Selection is not ownership; no transaction spans storage calls<br>History cannot promote/reset parent<br>Init abort needs durable abandonment and exact-target intent"]:::n
ou(["Independent creator actions<br>Start, resume, cancel, complete, poll, or publish"]):::e
ov(["Independent schedules<br>Outbox dispatch, upload reconciliation, processing recovery"]):::e
ow["Creator uploads the original from web Creator Studio.<br>Browser transfers parts directly to private S3-compatible storage.<br>API owns authorization, upload state, jobs, and recovery.<br>Member entitlement checks and HLS playback are a separate lifecycle."]:::n
ox["C = Creator Browser<br>A = Backend API<br>D = PostgreSQL<br>S = S3 Storage<br>O = Outbox Dispatcher<br>Q = RabbitMQ<br>W = FFmpeg Worker"]:::n
oy["Multipart ETags are opaque identifiers.<br>Worker-calculated SHA-256 is canonical full-object integrity.<br>ffprobe validates media structure.<br>Lifecycle reaches publication; scheduled recovery is intended to cover incomplete states."]:::n
oz["Status: Proposed architecture. This describes the intended end-to-end lifecycle and is not implemented yet."]:::n
pa["the provider-supported multipart checksum algorithm and capabilities;"]:::n
pb["the byte ranges and sample size used by the browser resume fingerprint;"]:::n
pc["lease durations, renewal intervals and reconciliation windows based on measured processing times;"]:::n
pd["one maximum total processing-attempt count and retry backoff policy;"]:::n
pe["cleanup retry schedules and the internal operator-review reporting destination; and"]:::n
pf["RabbitMQ exchange, queue, and routing-key names."]:::n
end

subgraph process_A["A. Initialize upload"]
ai(["A. Initialize upload"]):::e
aj["C → A<br>POST /platforms/{platformId}/uploads<br>Note (C): Filename, size, type,<br>resume fingerprint inputs,<br>idempotency key<br>A → A<br>Authenticate creator session<br>A → D<br>Load platform ownership and permissions<br>D → A<br>Owner or permitted operator"]
ak{"Outcome?"}:::d
al["A → C<br>401 or 403"]
am["A → A<br>Validate file type, size, and quota"]
an{"Outcome?"}:::d
ao["A → C<br>413 or 422"]
ap["A → A<br>Hash initialization request<br>A → D<br>Reserve/load initialization in guarded transaction<br>Note (D): Unique platform ID<br>+ idempotency key<br>+ request hash"]
aq{"Outcome?"}:::d
ar["D → A<br>Conflicting request hash"]
as["A → C<br>409 Idempotency conflict"]
at["D → A<br>Existing upload and current state"]
au["A → C<br>Existing session or terminal result"]
av["D → A<br>Initialization already in progress"]
aw["A → C<br>202 Initialization pending"]
ax["D → A<br>Reserved media ID and upload ID,<br>initialization transaction still open<br>A → A<br>Generate unique initialization attempt ID<br>A → A<br>Build attempt-specific private object key<br>Note (A): originals/{platformId}/{mediaId}/<br>{initializationAttemptId}/source<br>A → D<br>Commit: abandon old ID, create ID/key,<br>switch parent, increment version, assign lease"]
ay["D → A<br>Committed attempt ID/key, init version, owner and expiry<br>Note (A/D): A retry uses the same idempotency key<br>but creates a new attempt ID and object key<br>Note (A/D): Close transactions before replies/storage<br>Unknown commit: reread; no storage without confirmed claim<br>A → S<br>CreateMultipartUpload<br>Note (A): Attempt-specific object key<br>and configured checksum algorithm"]
az{"Outcome?"}:::d
ba["S → A<br>Retryable or ambiguous result<br>A → D<br>Preserve attempt; init-fenced INITIALIZING_RETRYABLE and lease release"]
bb["A → C<br>Retry with the same idempotency key"]
bc["S → A<br>Non-retryable initialization error<br>A → D<br>Init-fenced initialization FAILED"]
bd["A → C<br>Terminal initialization failure"]
be["S → A<br>Exact S3 UploadId<br>A → D<br>Atomically save exact attempt/UploadId and init-fenced UPLOADING"]
bf{"Outcome?"}:::d
bg["D → A<br>Session UPLOADING"]
bh["A → C<br>Upload ID, part size, expiry"]
bi["A → D<br>Save late UploadId in history<br>If abandoned, save exact ABORT_MULTIPART intent<br>Note (A/S): No abort of active attempts; no parent reset<br>Unknown save: reconcile"]
bj["A → C<br>202 Initialization pending"]
bk["D → A<br>Commit outcome unknown<br>A → D<br>Serialized primary reread: resolve prior save before abandonment"]
bl{"Outcome?"}:::d
bm["D → A<br>Session UPLOADING"]
bn["A → C<br>Upload ID, part size, expiry"]
bo["A → D<br>Save history; cleanup only if abandoned<br>No parent overwrite/active-attempt abort"]
bp["A → C<br>202 Initialization pending"]
bq["D → A<br>Attempt has no UploadId<br>A → D<br>Atomically abandon under init fence, set parent retryable,<br>persist exact ABORT_MULTIPART intent<br>A → S<br>Abort this exact UploadId"]
br{"Outcome?"}:::d
bs["S → A<br>Multipart upload absent<br>A → D<br>Finish confirmed cleanup intent; never reset parent"]
bt["S → A<br>Cleanup unresolved<br>A → D<br>Retain historical cleanup pending; never reset parent"]
bu["A → C<br>Retry with the same idempotency key"]
bv["D → A<br>Reservation state unknown<br>Note (A/S): Preserve the S3 upload<br>Do not abort or guess<br>A → D<br>Best-effort flag for reconciliation"]
bw["A → C<br>202 Initialization pending"]
end

subgraph process_B["B. Request signed URLs and upload parts"]
bx(["B. Request signed URLs and upload parts"]):::e
by{"Loop: Each batch of required parts"}:::d
bz(["Loop finished"]):::c
ca["C → A<br>POST /uploads/{uploadId}/parts/urls<br>Note (C): Requested part numbers<br>A → A<br>Authenticate creator<br>A → D<br>Load and authorize upload session<br>D → A<br>Session state and ownership"]
cb{"Outcome?"}:::d
cc["A → C<br>403 Forbidden"]
cd["A → C<br>Upload session unavailable"]
ce["A → C<br>Current upload state"]
cf["A → A<br>Validate requested part range"]
cg["A → C<br>Short-lived signed PUT URLs"]
ch{"Loop: Each part, possibly in parallel"}:::d
ci(["Loop finished"]):::c
cj["C → S<br>PUT part with provider-supported checksum"]
ck{"Outcome?"}:::d
cl["S → C<br>ETag and checksum result<br>Note (C): Store part number, opaque ETag,<br>and checksum locally"]
cm["S → C<br>403 Expired signature<br>C → A<br>Request replacement URL"]
cn["A → C<br>New signed URL"]
co["S → C<br>Upload error<br>Note (C): Retry part with backoff"]
cp["Note (C): Calculate and display<br>browser-side upload progress"]:::n
end

subgraph process_C["C. Resume interrupted upload — independent optional path"]
cq(["C. Resume interrupted upload — independent optional path"]):::e
cr{"Browser closed or connection interrupted"}:::d
cs(["Optional path not taken"]):::c
ct["Note (D): Session remains UPLOADING"]:::n
cu["C → A<br>GET /uploads/incomplete<br>A → A<br>Authenticate creator<br>A → D<br>Find creator's resumable sessions<br>D → A<br>Incomplete upload sessions"]
cv["A → C<br>Resume options<br>Note (C): Creator selects original file again"]
cw["C → A<br>POST /uploads/{uploadId}/resume<br>Note (C): Size, lastModified and sampled SHA-256<br>from beginning, middle and end<br>Filename is informational<br>A → D<br>Load stored fingerprint and session<br>D → A<br>Fingerprint, key, UploadId, part size<br>A → A<br>Compare resume fingerprint<br>with the stored fingerprint<br>Note (A): Fingerprint prevents accidental mismatch<br>It is not an integrity guarantee"]
cx{"Outcome?"}:::d
cy["A → C<br>409 File does not match upload"]
cz{"Loop: Until every ListParts page is read"}:::d
da(["Loop finished"]):::c
db["A → S<br>ListParts with continuation marker<br>S → A<br>Part page and next marker"]
dc["A → A<br>Build completed and missing part lists"]
dd["A → C<br>Part size, completed parts, missing parts<br>Note (C): Browser skips completed parts"]
de["C → A<br>Request URLs for missing parts<br>A → D<br>Confirm session still UPLOADING<br>D → A<br>Session active"]
df["A → C<br>New signed URLs"]
dg{"Loop: Each missing part"}:::d
dh(["Loop finished"]):::c
di["C → S<br>PUT missing part with<br>provider-supported checksum<br>S → C<br>Opaque ETag and checksum result"]
end

subgraph process_D["D. Cancel or expire upload — independent terminal paths"]
dj(["D. Cancel or expire upload — independent terminal paths"]):::e
dk{"Creator requests cancellation"}:::d
dl(["Optional path not taken"]):::c
dm["C → A<br>DELETE /uploads/{uploadId}<br>A → A<br>Authenticate creator<br>A → D<br>Guarded transition to CANCEL_PENDING<br>Note (D): Set cleanup_pending = true<br>Persist ABORT_MULTIPART intent in the same transaction"]
dn{"Outcome?"}:::d
do["D → A<br>Session reserved for cancellation<br>A → S<br>Abort exact UploadId<br>S → A<br>Abort response<br>A → S<br>Inspect exact multipart UploadId"]
dp{"Outcome?"}:::d
dq["S → A<br>Multipart upload definitively absent<br>A → D<br>Mark ABORTED, finish cleanup intent<br>and cleanup_pending = false"]
dr["A → C<br>Upload cancelled"]
ds["S → A<br>Multipart upload still exists<br>A → D<br>Keep CANCEL_PENDING<br>and cleanup_pending = true"]
dt["A → C<br>Cancellation accepted"]
du["S → A<br>Storage result is inconclusive<br>Note (A/S): Do not infer absence or delete<br>from an unknown result<br>A → D<br>Keep CANCEL_PENDING<br>and cleanup_pending = true"]
dv["A → C<br>Cancellation accepted"]
dw["D → A<br>Cancellation rejected"]
dx["A → C<br>409 Upload can no longer be cancelled"]
dy["D → A<br>Existing terminal state"]
dz["A → C<br>Return existing result"]
ea["Note (C): Cancelled flow ends here"]:::n
eb{"Scheduled upload expiration"}:::d
ec(["Optional path not taken"]):::c
ed["A → D<br>Find expired UPLOADING sessions<br>D → A<br>Expiration candidates"]
ee{"Loop: Each expiration candidate"}:::d
ef(["Loop finished"]):::c
eg["A → D<br>Guarded transition to EXPIRE_PENDING<br>Note (D): Set cleanup_pending = true<br>Persist ABORT_MULTIPART intent in the same transaction"]
eh{"Outcome?"}:::d
ei["D → A<br>Session reserved for expiration<br>A → S<br>Abort exact UploadId<br>S → A<br>Abort result<br>A → S<br>Inspect exact multipart UploadId"]
ej{"Outcome?"}:::d
ek["S → A<br>Multipart upload definitively absent<br>A → D<br>Mark EXPIRED, finish cleanup intent<br>and cleanup_pending = false"]
el["S → A<br>Multipart upload still exists<br>A → D<br>Keep EXPIRE_PENDING<br>and cleanup_pending = true"]
em["S → A<br>Storage result is inconclusive<br>A → D<br>Keep EXPIRE_PENDING<br>and cleanup_pending = true"]
en["D → A<br>Skip candidate"]
end

subgraph process_E["E. Complete, recover, and verify upload"]
eo(["E. Complete, recover, and verify upload"]):::e
ep["C → A<br>POST /uploads/{uploadId}/complete<br>Note (C): Ordered part numbers,<br>opaque ETags and part checksums<br>A → A<br>Authenticate creator and validate manifest syntax<br>A → D<br>Authorize and acquire or reclaim completion lease<br>Persist submitted manifest and hash before storage calls<br>Note (D): Guard UPLOADING to COMPLETING, or reclaim expired COMPLETING lease<br>Increment completion version on reclaim, use saved manifest<br>Record owner, lease expiry and reconciliation deadline<br>D → A<br>State, saved manifest, exact storage identity,<br>completion version, owner and review flag"]
eq{"Outcome?"}:::d
er["A → C<br>Existing media ID and status"]
es["A → C<br>Upload cannot be completed"]
et["A → C<br>409 Completion manifest conflict"]
eu["A → C<br>202 Completion pending"]
ev["A → D<br>Keep COMPLETING and durably flag operator review<br>Stop automatic completion submissions, retain objects"]
ew["A → C<br>202 Completion pending"]
ex["A → S<br>Read final object attributes<br>S → A<br>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ey{"Outcome?"}:::d
ez["A → A<br>Verify size, media metadata,<br>and provider checksum against saved manifest"]
fa{"Outcome?"}:::d
fb["Note (A/S): Previous S3 completion succeeded<br>but database update did not"]:::n
fc["A → D<br>Recover upload, job, and outbox transaction<br>Note (D): Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
fd{"Outcome?"}:::d
fe["D → A<br>Recovery committed"]
ff["A → C<br>202 Media QUEUED"]
fg["D → A<br>Commit failed or response lost<br>Note (A/D): Preserve object and reread database outcome<br>Reconciliation retries the idempotent transaction"]
fh["A → C<br>503 Retry completion request"]
fi["A → D<br>Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A → S<br>Attempt deletion of positively identified invalid object<br>A → D<br>Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
fj["A → C<br>Upload verification failed"]
fk["A → D<br>Keep COMPLETING and schedule reconciliation"]
fl["A → C<br>202 Completion pending"]
fm{"Loop: Until every ListParts page is read or lookup becomes inconclusive or absent"}:::d
fn(["Loop finished"]):::c
fo["A → S<br>ListParts with continuation marker<br>S → A<br>VERIFIED_EXISTS page,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
fp{"Outcome?"}:::d
fq["A → D<br>Keep COMPLETING and schedule reconciliation"]
fr["A → C<br>202 Completion pending"]
fs["A → S<br>Recheck final object after multipart disappearance<br>S → A<br>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ft{"Outcome?"}:::d
fu["A → A<br>Verify size, metadata and checksum against saved manifest<br>A → D<br>Recover upload, job, and outbox transaction<br>Note (D): Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
fv{"Outcome?"}:::d
fw["A → C<br>202 Media QUEUED"]
fx["A → C<br>503 Retry completion request"]
fy["A → D<br>Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A → S<br>Attempt deletion of positively identified invalid object<br>A → D<br>Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
fz["A → C<br>Upload verification failed"]
ga["A → D<br>Keep COMPLETING and record unresolved completion outcome<br>An older storage request may still be in flight"]
gb["A → C<br>202 Completion pending"]
gc["A → A<br>Validate part count, order, opaque ETags<br>and checksums against saved manifest"]
gd{"Outcome?"}:::d
ge["A → D<br>Guarded return to UPLOADING, release claim<br>Permit replacement manifest only in a new completion version"]
gf["A → C<br>Missing or invalid parts"]
gg["A → D<br>Persist validated manifest and completion-call intent<br>Require current owner, version, unexpired lease, deadline not reached and no review flag"]
gh{"Outcome?"}:::d
gi["A → A<br>Stop without issuing storage completion<br>Reread ownership and call-intent state"]
gj["A → C<br>202 Completion pending"]
gk["A → S<br>CompleteMultipartUpload using saved manifest and exact UploadId<br>S → A<br>Completion response or ambiguous transport outcome<br>A → A<br>Parse response body, do not trust HTTP status alone<br>Record definitive or ambiguous call outcome<br>A → S<br>Read final object attributes"]
gl["S → A<br>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
gm{"Outcome?"}:::d
gn["A → A<br>Verify size, metadata and provider checksum<br>A → D<br>Commit upload, job, and outbox<br>Note (D): Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
go{"Outcome?"}:::d
gp["D → A<br>Transaction committed"]
gq["A → C<br>202 Media QUEUED"]
gr["D → A<br>Commit failed or response lost<br>A → A<br>Preserve object and reread database outcome"]
gs["A → C<br>503 Retry completion request"]
gt["A → D<br>Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A → S<br>Attempt deletion of positively identified invalid object<br>A → D<br>Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
gu["A → C<br>Upload verification failed"]
gv["A → D<br>Keep COMPLETING and schedule reconciliation<br>Do not infer failure from disappearance or timeout"]
gw["A → C<br>202 Completion pending"]
gx["A → D<br>Keep COMPLETING and schedule reconciliation<br>Note (A/S): Do not inspect multipart state<br>or delete after an unknown object lookup"]
gy["A → C<br>202 Completion pending"]
end

subgraph process_F["F. Dispatch processing job through transactional outbox"]
gz(["F. Dispatch processing job through transactional outbox"]):::e
ha{"Loop: Each due publishable outbox event"}:::d
hb(["Loop finished"]):::c
hc["O → D<br>Claim event with dispatcher lease<br>where available_at is at or before database time<br>D → O<br>Event ID, job ID and payload<br>O → Q<br>Publish persistent message with mandatory routing<br>Note (O/Q): Durable exchange and queue<br>Explicit routing key and binding<br>Stable event ID and job ID"]
hd{"Outcome?"}:::d
he["Q → O<br>ACK and routing outcome accepted"]
hf["O → D<br>Mark event PUBLISHED"]
hg{"Outcome?"}:::d
hh["Note (O/D): Event may be published again<br>consumer must be idempotent"]:::n
hi["D → O<br>Event PUBLISHED"]
hj["Q → O<br>Returned message<br>O → D<br>Release lease and schedule retry"]
hk["Q → O<br>Publication rejected<br>O → D<br>Release lease and schedule retry"]
hl["Q → O<br>Publication outcome unknown<br>O → D<br>Release lease and schedule retry"]
end

subgraph process_G["G. Deliver and claim processing job"]
hm(["G. Deliver and claim processing job"]):::e
hn["Q → W<br>Deliver processing message<br>Note (W/Q): One delivery coordinator settles once; renewal only signals cancellation<br>Manual ACK; prefetch equals concurrency; timeout covers attempt and handoff budgets<br>Note (W/D): Worker fence: job/attempt/version/owner, DB-time valid lease, eligible state<br>Local retries use bounded backoff/jitter and operation/attempt/lease deadlines<br>Only a successful new claim increments the shared G/H/L attempt count<br>Note (W/D): Required operations stop their stage on error and use H4; never run dependent steps<br>Progress/closure reporting optional; checksum/source metadata and terminal writes required<br>Unknown commits: bounded serialized primary resolution before repeating writes<br>Note (W/Q): Unresolved recovery: stop work, preserve outputs, individual basic.nack requeue=true multiple=false<br>Sustained DB outage: pause intake; resume after health probes with backoff/jitter<br>Channel loss requeues unacked deliveries; cancellation alone does not<br>W → D<br>Claim due job below shared attempt limit; create attempt atomically<br>D → W<br>Confirmed claim/state after bounded resolution, or unresolved"]
ho{"Outcome?"}:::d
hp["W → W<br>Do not process; pause intake if DB unavailable<br>W → Q<br>basic.nack requeue=true multiple=false"]
hq["W → Q<br>ACK duplicate delivery"]
hr["W → Q<br>ACK duplicate delivery<br>Note (W/D): Current owner continues; L1 recovers abandonment after expiry"]
hs["W → Q<br>ACK obsolete delivery; L1 fences expiry and schedules continuation"]
ht["W → Q<br>ACK early duplicate, durable due outbox event remains"]
hu["W → D<br>Commit FAILED and operator review; no new attempt or retry event"]
hv{"Outcome?"}:::d
hw["W → Q<br>ACK delivery after durable failure"]
hx["W → Q<br>basic.nack requeue=true multiple=false"]
hy["Note (D): Job/attempt/version/owner/expiry/count<br>Resolve uncertain claims without creating another attempt"]:::n
hz(["Run both routines concurrently"]):::p
ia(["Both routines ended"]):::p
ib["W → W<br>Start renewal immediately after claim"]
ic{"Loop: Until the processing attempt ends"}:::d
id(["Loop finished"]):::c
ie["W → D<br>Renew current job/attempt/version/owner before safe lease deadline"]
if{"Outcome?"}:::d
ig["D → W<br>Lease extended"]
ih["W → W<br>Bounded renewal backoff with jitter; unknown response grants no extension"]
ii["W → W<br>Cancel attempt; stop tools and new storage operations; signal coordinator<br>Note (W/D): No unauthorized state writes or competing retries; H4 resolves disposition"]
ij["W → W<br>Stop renewal when attempt context ends"]
ik["W → D<br>Optional progress INSPECTING<br>W → S<br>Read private original video<br>S → W<br>Complete stream or operational failure<br>W → W<br>Calculate full-source SHA-256 while reading"]
il["W → D<br>Persist canonical checksum under worker fence<br>W → W<br>Inspect complete source with ffprobe<br>Note (W): Hashing is separate from media inspection<br>Check container, codecs, duration, dimensions, frame rate and audio"]
im{"Outcome?"}:::d
in["W → W<br>Classify failure for H4; skip dependent processing<br>Note (W/D): Invalid media requires evidence; tool exit alone is insufficient<br>Downloads, temp disk and execution faults are operational"]
io["W → D<br>Persist source metadata under worker fence; H starts only after confirmation"]
ip{"Outcome?"}:::d
iq["W → W<br>Resolve required write in H4; skip H until confirmed"]
end

subgraph process_H["H. Transcode and generate attempt-specific outputs"]
ir(["H. Transcode and generate attempt-specific outputs"]):::e
is["W → D<br>Optional progress TRANSCODING<br>W → W<br>Select output renditions<br>W → W<br>Transcode video and audio<br>W → W<br>Generate HLS master and rendition playlists"]
it["W → W<br>Generate poster and thumbnails"]
iu{"Outcome?"}:::d
iv["W → W<br>Classify failure for H4; skip upload and finalization"]
iw["W → D<br>Optional progress UPLOADING_OUTPUTS"]
ix{"Loop: Each required rendition or artifact"}:::d
iy(["Loop finished"]):::c
iz["W → S<br>PUT media/{mediaId}/attempts/{attemptId}/..."]
ja{"Outcome?"}:::d
jb["S → W<br>Upload successful"]
jc["S → W<br>Upload error; required output incomplete"]
jd["W → D<br>Optional progress VERIFYING_OUTPUTS<br>W → S<br>Verify attempt output inventory<br>S → W<br>FOUND inventory, CONFIRMED_NOT_FOUND, or UNKNOWN<br>W → W<br>Validate HLS manifests and references"]
je{"Outcome?"}:::d
jf["W → D<br>Optional progress FINALIZING<br>W → D<br>Atomically commit active prefix, output metadata and READY under worker fence"]
jg{"Outcome?"}:::d
jh["D → W<br>READY committed"]
ji["W → W<br>Bounded finalization retry using verified outputs; unresolved result uses H4"]
jj["W → W<br>Stop; preserve outputs; H4 verifies durable continuation"]
jk["W → W<br>Preserve outputs; H4 resolves transaction on primary before any retry"]
jl["W → W<br>Classify operational/output failure for H4"]
jm{"Any G/H failure, cancellation or unresolved outcome"}:::d
jn(["Optional path not taken"]):::c
jo["W → D<br>H4 resolve transaction/state; apply worker fence and shared attempt limit<br>Note (W/D): Same-attempt retries do not increment count<br>Unknown outcomes cannot authorize retry events, output deletion or ACK"]
jp{"Outcome?"}:::d
jq["D → W<br>READY committed"]
jr["D → W<br>FAILED with creator-safe media reason"]
js["D → W<br>Commit RETRYING, next-attempt time<br>and retry outbox event atomically"]
jt["D → W<br>FAILED with operational reason and operator review"]
ju["D → W<br>Durable terminal, owner, due event or L1-recoverable expired attempt"]
jv["W → W<br>Stop; preserve outputs; pause intake if DB unavailable"]
jw["W → W<br>End processing context; stop local work and signal renewal to stop<br>W → D<br>Best-effort attempt-only closure/settlement evidence; missing proof stays UNKNOWN"]
jx["W → W<br>Coordinator settles once after local work and renewal stop"]
jy{"Outcome?"}:::d
jz["W → Q<br>ACK original or obsolete delivery"]
ka["W → Q<br>Reject without requeue; configured dead-letter route"]
kb["W → Q<br>basic.nack requeue=true multiple=false"]
end

subgraph process_I["I. Creator status polling runs independently during dispatch and processing"]
kc(["I. Creator status polling runs independently during dispatch and processing"]):::e
kd{"Loop: While media is not READY or FAILED"}:::d
ke(["Loop finished"]):::c
kf["C → A<br>GET /media/{mediaId}/status<br>A → A<br>Authenticate creator<br>A → D<br>Read media and processing state<br>D → A<br>State, milestone and safe progress"]
kg["A → C<br>QUEUED, PROCESSING,<br>RETRYING, READY or FAILED"]
kh{"Outcome?"}:::d
ki["A → C<br>READY with poster and video metadata"]
kj["A → C<br>FAILED with creator-safe error code"]
end

subgraph process_J["J. Creator reviews and publishes content"]
kk(["J. Creator reviews and publishes content"]):::e
kl{"Creator requests publication"}:::d
km(["Optional path not taken"]):::c
kn["C → A<br>POST /content/{contentId}/publish<br>A → A<br>Authenticate creator<br>A → D<br>Load platform permission and content state<br>D → A<br>Ownership, role, media and access rules"]
ko{"Outcome?"}:::d
kp["A → C<br>403 Forbidden"]
kq["A → C<br>409 Media is not ready"]
kr["A → C<br>422 Publication requirements not met"]
ks["A → D<br>Guarded transition DRAFT to PUBLISHED<br>D → A<br>Content PUBLISHED"]
kt["A → C<br>Content published"]
end

subgraph process_K["K. Scheduled upload reconciliation — independent workflow"]
ku(["K. Scheduled upload reconciliation — independent workflow"]):::e
kv["A → D<br>Select current INITIALIZING/INITIALIZING_RETRYABLE IDs<br>with expired/released leases; not ownership<br>D → A<br>Candidate upload IDs and expected attempt identities<br>Note (A/D): Exclude active leases and UPLOADING/later states<br>Abandoned history uses L discovery, never parent recovery"]
kw{"Loop: Each expired initialization attempt"}:::d
kx(["Loop finished"]):::c
ky["A → D<br>Claim expected current eligible ID: DB-time expired/released lease<br>Increment version; assign owner/expiry<br>D → A<br>Confirmed claim and exact attempt, or rejected/unknown"]
kz{"Outcome?"}:::d
la["A → A<br>Skip; reread unknown claims before work"]
lb{"Outcome?"}:::d
lc["A → S<br>Inspect exact UploadId<br>S → A<br>VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
ld{"Outcome?"}:::d
le["A → D<br>Recover session and mark UPLOADING<br>Note (A/D): Init-fenced; rejected/unknown writes require reread"]
lf["A → D<br>Mark INITIALIZING_RETRYABLE"]
lg["Note (A/S): Preserve the recoverable state<br>and do not abort"]:::n
lh["A → D<br>Retain for reconciliation retry"]
li["A → S<br>List all multipart pages for the<br>exact attempt-specific object key<br>S → A<br>VERIFIED_EXISTS list,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
lj{"Outcome?"}:::d
lk["A → D<br>Mark INITIALIZING_RETRYABLE"]
ll["Note (A/S): Do not infer absence<br>or delete anything"]:::n
lm["A → D<br>Retain for reconciliation retry"]
ln["Note (A/S): Never choose one and associate it<br>using the object key alone"]:::n
lo["A → D<br>Under init fence recheck UploadId absent; atomically abandon,<br>set parent retryable and save exact orphan abort intents"]
lp{"Outcome?"}:::d
lq{"Loop: Each unassociated UploadId"}:::d
lr(["Loop finished"]):::c
ls["A → D<br>Claim exact orphan cleanup intent and reconfirm abandoned eligibility<br>A → S<br>Abort exact orphaned UploadId<br>S → A<br>Abort response<br>A → S<br>Inspect that exact UploadId"]
lt["S → A<br>CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
lu["A → D<br>Finish/retain intents under cleanup lease; never reset parent"]
lv["A → A<br>No abort; reread claim, identity and intent"]
lw["Note (A/D): K1/K2 parent writes and lease release require init fence<br>Storage observations alone authorize neither state changes nor aborts"]:::n
lx["A → D<br>Find stale COMPLETING sessions and review-flagged sessions due for read-only checks<br>D → A<br>Completion candidates"]
ly{"Loop: Each stale completion"}:::d
lz(["Loop finished"]):::c
ma["A → D<br>Acquire expired completion lease using database time<br>Increment version and load saved manifest, call intents and deadline"]
mb{"Outcome?"}:::d
mc["A → A<br>Skip candidate, do not mutate storage"]
md["A → D<br>Preserve COMPLETING and flag internal inconsistency for operator review<br>Note (A/S): Do not submit completion or delete without verification inputs"]
me["D → A<br>Current owner and version, manifest and exact storage identity<br>A → D<br>If deadline reached, persist operator-review flag<br>and stop automatic completion submissions<br>A → S<br>Read final object attributes<br>S → A<br>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
mf{"Outcome?"}:::d
mg["A → A<br>Verify size, media metadata and provider checksum against saved manifest"]
mh{"Outcome?"}:::d
mi["A → D<br>Recover UPLOADED, job and outbox<br>Note (D): Fenced transaction, unique job and event<br>Clear review flag only after verified recovery"]
mj["A → D<br>Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A → S<br>Attempt deletion of positively identified invalid object<br>A → D<br>Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
mk["A → D<br>Keep COMPLETING and schedule non-destructive recheck"]
ml["A → D<br>Preserve COMPLETING and objects, retain operator review<br>Schedule only non-destructive storage checks"]
mm["A → S<br>Inspect exact multipart UploadId and read all part pages<br>S → A<br>VERIFIED_EXISTS, CONFIRMED_NOT_FOUND, or UNKNOWN"]
mn{"Outcome?"}:::d
mo["A → A<br>Validate stored manifest against uploaded parts"]
mp{"Outcome?"}:::d
mq["A → D<br>Fenced return to UPLOADING with creator-safe error<br>Release claim, allow new manifest only in a new version"]
mr["A → D<br>Persist validated manifest and completion-call intent<br>Require current owner, version, unexpired lease, deadline not reached and no review flag"]
ms{"Outcome?"}:::d
mt["A → A<br>Stop without issuing completion, reread guarded intent"]
mu["A → S<br>CompleteMultipartUpload using saved manifest and exact UploadId<br>S → A<br>Completion response or ambiguous transport outcome<br>A → A<br>Parse body and record call outcome, HTTP status alone is insufficient<br>A → S<br>Read final object attributes"]
mv["S → A<br>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
mw{"Outcome?"}:::d
mx["A → A<br>Verify size, metadata and checksum against saved manifest"]
my["A → D<br>Recover UPLOADED, job and outbox"]
mz["A → D<br>Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A → S<br>Attempt deletion of positively identified invalid object<br>A → D<br>Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
na["A → D<br>Keep COMPLETING and schedule non-destructive recheck"]
nb["A → S<br>Recheck final object after multipart disappearance<br>S → A<br>FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
nc{"Outcome?"}:::d
nd["A → A<br>Verify size, metadata and checksum against saved manifest"]
ne["A → D<br>Recover UPLOADED, job and outbox"]
nf["A → D<br>Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A → S<br>Attempt deletion of positively identified invalid object<br>A → D<br>Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
ng["A → D<br>Preserve COMPLETING and unresolved call intents<br>Do not fail while an earlier request may be in flight"]
nh["A → D<br>Keep COMPLETING and schedule non-destructive recheck"]
ni["A → D<br>Preserve COMPLETING and retry non-destructive object lookup<br>Note (A/S): Do not inspect multipart state or delete any object"]
nj["Note (A/D): Recovery commits, reopening and review updates are fenced<br>Failed or uncertain database commits are reread and retried idempotently<br>Missing manifest is an internal inconsistency: flag review and preserve objects"]:::n
end

subgraph process_L["L. Scheduled processing recovery and cleanup — independent workflow"]
nk(["L. Scheduled processing recovery and cleanup — independent workflow"]):::e
nl["A → D<br>Find expired PROCESSING candidates<br>D → A<br>Stale processing attempts"]
nm{"Loop: Each stale processing attempt"}:::d
nn(["Loop finished"]):::c
no["A → D<br>Recheck PROCESSING, expected expired version and shared limit atomically<br>Note (D): DB-time expiry; no count increment<br>Resolve unknown commits on primary before repeating transitions"]
np{"Outcome?"}:::d
nq["A → D<br>Fence expired attempt and create retry transaction<br>Note (D): Atomically mark RETRYING and create one due retry outbox event"]
nr["A → D<br>Atomically mark FAILED and persist operator-review outcome<br>Create no retry event or attempt<br>Note (A/Q): Recovery owns no broker delivery and cannot reject one<br>Later duplicate deliveries observe FAILED and are acknowledged"]
ns["A → A<br>Reread unknown commit; bounded backoff during outage; no uncommitted publication"]
nt["Note (A/S): Prefix sweeps may run while writes are unresolved; completion needs proof<br>Require abandoned/non-active target, closed writer, settled writes and a later full empty scan<br>Expiry/cancellation/timeout/quiet time cannot establish closure"]:::n
nu["A → D<br>Find abandoned attempt prefixes<br>D → A<br>Non-active attempt IDs<br>A → D<br>Persist deduplicated DELETE_ATTEMPT_PREFIX intents<br>only for fenced, abandoned, non-active outputs"]
nv{"Loop: Each abandoned attempt"}:::d
nw(["Loop finished"]):::c
nx["A → D<br>Claim prefix cleanup intent and reconfirm fenced abandoned eligibility"]
ny{"Outcome?"}:::d
nz["A → S<br>Delete exact prefix objects/versions; inspect each result<br>S → A<br>Deletion response<br>A → S<br>Inspect all prefix pages/versions; final scan must follow settlement proof<br>S → A<br>CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
oa{"Outcome?"}:::d
ob["A → D<br>Fenced finish; recheck abandonment, active refs and scan proof"]
oc["A → D<br>Retain intent; repeat sweeps with backoff; flag prolonged uncertainty"]
od["A → D<br>Retain intent for reconciliation without deleting"]
oe["A → D<br>Claim due typed cleanup intents with a cleanup lease<br>Note (D): Includes cancellation, expiration, initialization orphans,<br>FAILED original deletions and abandoned output prefixes<br>D → A<br>Operation, exact target, cleanup identity and lease"]
of{"Loop: Each leased cleanup intent"}:::d
og(["Loop finished"]):::c
oh["A → D<br>Reconfirm cleanup lease and target eligibility"]
oi{"Outcome?"}:::d
oj["A → D<br>Preserve intent for reconciliation, do not delete or abort"]
ok{"Outcome?"}:::d
ol["A → S<br>Abort exact provider, bucket, key and UploadId<br>A → S<br>Inspect that exact multipart UploadId"]
om["A → S<br>Delete exact positively identified invalid object and version<br>A → S<br>Inspect that exact object or version"]
on["A → S<br>Delete only abandoned/non-active prefix objects/versions<br>A → S<br>Full prefix scan; require prior writer-settlement proof to finish"]
oo["S → A<br>CONFIRMED_NOT_FOUND, VERIFIED_EXISTS, or UNKNOWN"]
op{"Outcome?"}:::d
oq["A → D<br>Finish intent using cleanup lease<br>Clear cleanup_pending only when all target intents finished<br>Note (D): Cancellation becomes ABORTED, expiration becomes EXPIRED<br>Invalid media stays FAILED, cleanup does not republish or recover it"]
or["A → D<br>Retain intent with bounded backoff and last outcome<br>Do not treat timeout or unknown result as deletion"]
os["A → D<br>Confirm separate abandoned-ID discovery lease before storage work<br>A → S<br>List all multipart pages for exact abandoned keys; include late UploadIds<br>S → A<br>Exact orphan UploadIds, confirmed absence, or UNKNOWN<br>A → D<br>Discovery-fenced: confirm abandonment, save exact abort intents<br>No parent reset; retain while old creates may finish"]
ot["S → S<br>Lifecycle rule aborts old incomplete multipart uploads<br>Note (S): Final safety net for orphaned<br>multipart uploads<br>A → D<br>Archive old published outbox events<br>A → D<br>Report dead-letter jobs and durable operator-review outcomes<br>Note (A/S): Database state, S3 objects, processing attempts,<br>outbox events and RabbitMQ messages are reconciled idempotently"]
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
ho-->|"Claim unresolved or database unavailable after bounded recovery"|hp
ho-->|"Job already READY or permanently FAILED"|hq
ho-->|"Another worker owns a valid lease"|hr
ho-->|"Confirmed expired PROCESSING attempt recoverable by L1"|hs
ho-->|"Job not due yet"|ht
ho-->|"Attempt limit exhausted before claim"|hu
hu-->hv
hv-->|"Failure commit confirmed after bounded resolution"|hw
hv-->|"Failed or unresolved database outcome"|hx
ho-->|"Job claim acquired"|hy
hy-->hz
hz-->|"Independent lease-renewal routine"|ib
ib-->ic
ic-->|"Finished"|id
ic-->|"Run / continue"|ie
ie-->if
if-->|"Renewal accepted"|ig
if-->|"Transient failure within operation, attempt and safe lease budgets"|ih
if-->|"Ownership lost or safe deadline reached"|ii
ig-->|"Recheck"|ic
ih-->|"Recheck"|ic
ii-->|"Recheck"|ic
id-->ij
ij-->ia
hz-->|"Fenced processing attempt"|ik
ik-->il
il-->im
im-->|"Invalid source or read/inspection/required-write failure"|in
im-->|"Source inspection accepted"|io
io-->ip
ip-->|"Source-metadata commit failed or unresolved"|iq
ip-->|"Source-metadata commit confirmed"|ir
ir-->is
is-->it
it-->iu
iu-->|"Generation operation fails or attempt cancelled"|iv
iu-->|"Generation succeeds"|iw
iw-->ix
ix-->|"Finished"|iy
ix-->|"Run / continue"|iz
iz-->ja
ja-->|"Artifact stored"|jb
ja-->|"Storage failure"|jc
jb-->|"Recheck"|ix
jc-->|"Recheck"|ix
iy-->jd
jd-->je
je-->|"Inventory FOUND and all required outputs verify"|jf
jf-->jg
jg-->|"READY commit confirmed"|jh
jg-->|"Confirmed rollback and same attempt remains authorized"|ji
jg-->|"Confirmed ownership rejection"|jj
jg-->|"Commit response lost or database error"|jk
je-->|"Output absent, invalid, or lookup UNKNOWN"|jl
in-->jm
iq-->jm
iv-->jm
jh-->jm
ji-->jm
jj-->jm
jk-->jm
jl-->jm
jm-->|"No"|jn
jm-->|"Yes"|jo
jo-->jp
jp-->|"READY confirmed by resolution"|jq
jp-->|"Permanent invalid-media failure committed"|jr
jp-->|"Current retryable failure and retry transaction committed"|js
jp-->|"Permanent operational failure or exhausted limit committed"|jt
jp-->|"Confirmed terminal duplicate or recoverable stale ownership"|ju
jp-->|"Database/ownership outcome remains unresolved after bounded recovery"|jv
jq-->jw
jr-->jw
js-->jw
jt-->jw
ju-->jw
jv-->jw
jn-->jw
jw-->ia
jw-. "Attempt context ends: stop renewal" .->id
ia-->jx
jx-->jy
jy-->|"READY, media failure, retry or durable duplicate/continuation confirmed"|jz
jy-->|"Operational FAILED and operator-review commit confirmed"|ka
jy-->|"No confirmed durable disposition"|kb
kc-->kd
kd-->|"Finished"|ke
kd-->|"Run / continue"|kf
kf-->kg
kg-->|"Recheck"|kd
ke-->kh
kh-->|"Processing completed"|ki
kh-->|"Processing failed"|kj
kk-->kl
kl-->|"No"|km
kl-->|"Yes"|kn
kn-->ko
ko-->|"Creator lacks publishing permission"|kp
ko-->|"Media is not READY"|kq
ko-->|"Content metadata or access rules invalid"|kr
ko-->|"Publication valid"|ks
ks-->kt
ku-->kv
kv-->kw
kw-->|"Finished"|kx
kw-->|"Run / continue"|ky
ky-->kz
kz-->|"Claim rejected or outcome unknown"|la
kz-->|"Recovery claim confirmed"|lb
lb-->|"Database stores an exact UploadId"|lc
lc-->ld
ld-->|"VERIFIED_EXISTS"|le
ld-->|"CONFIRMED_NOT_FOUND"|lf
ld-->|"UNKNOWN"|lg
lg-->lh
lb-->|"Database has no UploadId"|li
li-->lj
lj-->|"CONFIRMED_NOT_FOUND"|lk
lj-->|"UNKNOWN"|ll
ll-->lm
lj-->|"VERIFIED_EXISTS with orphan UploadIds"|ln
ln-->lo
lo-->lp
lp-->|"Abandonment and cleanup intents confirmed"|lq
lq-->|"Finished"|lr
lq-->|"Run / continue"|ls
ls-->lt
lt-->|"Recheck"|lq
lr-->lu
lp-->|"Guard rejected or database outcome unknown"|lv
la-->|"Recheck"|kw
le-->|"Recheck"|kw
lf-->|"Recheck"|kw
lh-->|"Recheck"|kw
lk-->|"Recheck"|kw
lm-->|"Recheck"|kw
lu-->|"Recheck"|kw
lv-->|"Recheck"|kw
kx-->lw
lw-->lx
lx-->ly
ly-->|"Finished"|lz
ly-->|"Run / continue"|ma
ma-->mb
mb-->|"Another completion owner has a valid lease or claim lost"|mc
mb-->|"Stored completion manifest is missing"|md
mb-->|"Recovery claim acquired"|me
me-->mf
mf-->|"FOUND"|mg
mg-->mh
mh-->|"Verification is VALID"|mi
mh-->|"Verification is INVALID"|mj
mh-->|"Verification is UNKNOWN"|mk
mf-->|"CONFIRMED_NOT_FOUND and operator-review flag set"|ml
mf-->|"CONFIRMED_NOT_FOUND and automatic recovery permitted"|mm
mm-->mn
mn-->|"VERIFIED_EXISTS"|mo
mo-->mp
mp-->|"Parts missing or invalid"|mq
mp-->|"Stored manifest is valid"|mr
mr-->ms
ms-->|"Completion-call guard rejected or database outcome unknown"|mt
ms-->|"Completion-call intent confirmed"|mu
mu-->mv
mv-->mw
mw-->|"FOUND and verification is VALID"|mx
mx-->my
mw-->|"FOUND and verification is INVALID"|mz
mw-->|"Absent or lookup or verification UNKNOWN"|na
mn-->|"Multipart upload is CONFIRMED_NOT_FOUND"|nb
nb-->nc
nc-->|"Recheck FOUND and verification is VALID"|nd
nd-->ne
nc-->|"Recheck FOUND and verification is INVALID"|nf
nc-->|"Absent or lookup or verification UNKNOWN"|ng
mn-->|"Multipart lookup is UNKNOWN"|nh
mf-->|"Object lookup is UNKNOWN"|ni
mi-->nj
mj-->nj
mk-->nj
ml-->nj
mq-->nj
mt-->nj
my-->nj
mz-->nj
na-->nj
ne-->nj
nf-->nj
ng-->nj
nh-->nj
ni-->nj
mc-->|"Recheck"|ly
md-->|"Recheck"|ly
nj-->|"Recheck"|ly
nk-->nl
nl-->nm
nm-->|"Finished"|nn
nm-->|"Run / continue"|no
no-->np
np-->|"Retries remain under the shared limit"|nq
np-->|"Attempt limit exhausted"|nr
np-->|"State/lease changed or recovery outcome unresolved"|ns
nq-->|"Recheck"|nm
nr-->|"Recheck"|nm
ns-->|"Recheck"|nm
nn-->nt
nt-->nu
nu-->nv
nv-->|"Finished"|nw
nv-->|"Run / continue"|nx
nx-->ny
ny-->|"Prefix cleanup lease and abandoned eligibility confirmed"|nz
nz-->oa
oa-->|"Prefix absent in full post-settlement scan; closure proof confirmed"|ob
oa-->|"Objects remain, storage UNKNOWN or writer settlement unproven"|oc
ny-->|"Prefix lease lost or eligibility unknown"|od
ob-->|"Recheck"|nv
oc-->|"Recheck"|nv
od-->|"Recheck"|nv
nw-->oe
oe-->of
of-->|"Finished"|og
of-->|"Run / continue"|oh
oh-->oi
oi-->|"Target is active, ownership changed, or eligibility unknown"|oj
oi-->|"Cleanup target eligible"|ok
ok-->|"Operation is ABORT_MULTIPART"|ol
ok-->|"Operation is DELETE_OBJECT"|om
ok-->|"Operation is DELETE_ATTEMPT_PREFIX"|on
ol-->oo
om-->oo
on-->oo
oo-->op
op-->|"CONFIRMED_NOT_FOUND and prefix post-settlement scan proven when applicable"|oq
op-->|"Storage unresolved or prefix settlement proof missing"|or
oj-->|"Recheck"|of
oq-->|"Recheck"|of
or-->|"Recheck"|of
og-->os
os-->ot
ou-. "New upload" .->ai
ou-. "Interrupted upload selected" .->cq
ou-. "Creator requests cancellation" .->dj
ou-. "Creator submits completion" .->eo
ou-. "Creator views media progress" .->kc
ou-. "Creator requests publication" .->kk
ov-. "Scheduled expiration" .->dj
ov-. "Due work" .->gz
ov-. "Due work" .->ku
ov-. "Due work" .->nk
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
js-. "Retry outbox event becomes due" .->gz
jh-. "Creator reviews and chooses publication" .->kk
jq-. "Creator reviews and chooses publication" .->kk
le-. "Creator continues upload" .->bx
mi-. "Recovered outbox event becomes due" .->gz
my-. "Recovered outbox event becomes due" .->gz
ne-. "Recovered outbox event becomes due" .->gz
nq-. "Retry outbox event becomes due" .->gz
dt-. "Scheduled pending-abort cleanup" .->nk
dv-. "Scheduled pending-abort cleanup" .->nk
bz-. "All required parts uploaded and creator completes" .->eo
dh-. "All required parts uploaded and creator completes" .->eo
```

## Rebuild or verify

Run `node video-upload-lifecycle/scripts/build-master-flowchart.mjs` from the repository root to regenerate this chart and its coverage report. Add `--check` to verify both files without changing them. The generator rejects unrecognized syntax, unmatched control blocks, missing process letters, missing handoff targets, or uncovered source statements.
