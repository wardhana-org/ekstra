# Complete master video upload flowchart

[Overview and process index](README.md) · [Original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md) · [Source coverage](MASTER_FLOWCHART_COVERAGE.md)

One Mermaid flowchart contains every message, note, branch, loop, optional path, and parallel routine from the original sequence diagram. Actions use sender→receiver prefixes; notes use bracketed actor codes, including inside ordered nodes. The actor legend gives their full names and separates trusted coordinator W from isolated tools P. A–L are visual groups; H remains within G's concurrent processing attempt through the control-flow edges.

Solid arrows follow the original local control flow. Dotted arrows identify independent triggers, state-dependent handoffs, or cancellation signals. A response ends its request, not the entire lifecycle. A loop's finished edge applies only when its stated condition is satisfied; it is not a shortcut around outstanding work. D's cancellation and scheduled expiration have separate entry paths. Status polling, dispatch, reconciliation, and cleanup run independently. Notes supply context rather than additional executable operations.

The four earlier review resolutions cover saved-manifest completion recovery, storage rechecks and operator review, a shared attempt limit, and durable typed cleanup. See the [resolutions](README.md#review-concerns-and-resolutions). The later audit adds [initialization fencing](README.md#initialization-ownership-and-history), combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy), finding 4's [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract), finding 5's [completion-repair gate](README.md#completion-repair-and-manifest-generations), and finding 6's [isolated media execution contract](README.md#isolated-media-execution-contract). Original findings 7–8 remain open. This documents intended behavior; the upload pipeline is not implemented yet.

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
aa["[A/S] Storage lookups return FOUND or VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN<br>UNKNOWN never proves absence or authorizes deletion"]:::n
ab["[A/D] Completion writes require owner/version, DB-time unexpired lease and eligible state<br>Reclaim only expired leases; fencing cannot cancel issued storage requests"]:::n
ac["[A/D] Immutable manifest generation: ordered parts/ETags/checksums, expected size/metadata,<br>provider/bucket/key/UploadId; reclaim advances ownership version only<br>Call history covers every issuer/version and SDK send; repair closes admission<br>Reopen needs closed issuers, non-successful settled calls and fresh absent object/live multipart<br>Unknown stays COMPLETING; retain old generations and proof"]:::n
ad["[A/S] Cleanup intents are durable and deduplicated by operation and exact target<br>ABORT_MULTIPART uses provider, bucket, key and UploadId<br>DELETE_OBJECT uses provider, bucket, key and object version when applicable<br>DELETE_ATTEMPT_PREFIX uses provider, bucket, prefix and attempt identity"]:::n
ae["[A/D] Persist cleanup intent atomically with the associated state change before deletion or abort<br>If commit outcome is unknown, reread the intent before storage mutation<br>Lease cleanup work and retain unresolved targets with backoff until confirmed absent"]:::n
af["[A/D] Parent: current init ID/version/owner/expiry<br>History: immutable ID/provider/bucket/key; observed UploadIds"]:::n
ag["[A/D] Init fence: current ID/version/owner, DB-time valid lease, eligible state<br>Retry atomically abandons old ID, creates new ID/key, switches parent and advances ownership<br>Abandonment is irreversible"]:::n
ah["[A/S] Selection is not ownership; no transaction spans storage calls<br>History cannot promote/reset parent<br>Init abort needs durable abandonment and exact-target intent"]:::n
pa(["Independent creator actions<br>Start, resume, cancel, complete, poll, or publish"]):::e
pb(["Independent schedules<br>Outbox dispatch, upload reconciliation, processing recovery"]):::e
pc["Creator uploads the original from web Creator Studio.<br>Browser transfers parts directly to private S3-compatible storage.<br>API owns authorization, upload state, jobs, and recovery.<br>Member entitlement checks and HLS playback are a separate lifecycle."]:::n
pd["C = Creator Browser<br>A = Backend API<br>D = PostgreSQL<br>S = S3 Storage<br>O = Outbox Dispatcher<br>Q = RabbitMQ<br>W = Trusted Worker Coordinator<br>P = Isolated Media Tools"]:::n
pe["Multipart ETags are opaque identifiers.<br>Worker-calculated SHA-256 is canonical full-object integrity.<br>ffprobe validates media structure.<br>Lifecycle reaches publication; scheduled recovery is intended to cover incomplete states."]:::n
pf["Status: Proposed architecture. This describes the intended end-to-end lifecycle and is not implemented yet."]:::n
pg["the provider-supported multipart checksum algorithm and capabilities;"]:::n
ph["the byte ranges and sample size used by the browser resume fingerprint;"]:::n
pi["lease durations, renewal intervals and reconciliation windows based on measured processing times;"]:::n
pj["one maximum total processing-attempt count and retry backoff policy;"]:::n
pk["cleanup retry schedules and the internal operator-review reporting destination; and"]:::n
pl["RabbitMQ exchange, queue, and routing-key names."]:::n
end

subgraph process_A["A. Initialize upload"]
ai(["A. Initialize upload"]):::e
aj["C→A: POST /platforms/{platformId}/uploads<br>[C] Filename, size, type,<br>resume fingerprint inputs,<br>idempotency key<br>A→A: Authenticate creator session<br>A→D: Load platform ownership and permissions<br>D→A: Owner or permitted operator"]
ak{"Outcome?"}:::d
al["A→C: 401 or 403"]
am["A→A: Validate file type, size, and quota"]
an{"Outcome?"}:::d
ao["A→C: 413 or 422"]
ap["A→A: Hash initialization request<br>A→D: Reserve/load initialization in guarded transaction<br>[D] Unique platform ID<br>+ idempotency key<br>+ request hash"]
aq{"Outcome?"}:::d
ar["D→A: Conflicting request hash"]
as["A→C: 409 Idempotency conflict"]
at["D→A: Existing upload and current state"]
au["A→C: Existing session or terminal result"]
av["D→A: Initialization already in progress"]
aw["A→C: 202 Initialization pending"]
ax["D→A: Reserved media ID and upload ID,<br>initialization transaction still open<br>A→A: Generate unique initialization attempt ID<br>A→A: Build attempt-specific private object key<br>[A] originals/{platformId}/{mediaId}/<br>{initializationAttemptId}/source<br>A→D: Commit: abandon old ID, create ID/key,<br>switch parent, increment version, assign lease"]
ay["D→A: Committed attempt ID/key, init version, owner and expiry<br>[A/D] A retry uses the same idempotency key<br>but creates a new attempt ID and object key<br>[A/D] Close transactions before replies/storage<br>Unknown commit: reread; no storage without confirmed claim<br>A→S: CreateMultipartUpload<br>[A] Attempt-specific object key<br>and configured checksum algorithm"]
az{"Outcome?"}:::d
ba["S→A: Retryable or ambiguous result<br>A→D: Preserve attempt; init-fenced INITIALIZING_RETRYABLE and lease release"]
bb["A→C: Retry with the same idempotency key"]
bc["S→A: Non-retryable initialization error<br>A→D: Init-fenced initialization FAILED"]
bd["A→C: Terminal initialization failure"]
be["S→A: Exact S3 UploadId<br>A→D: Atomically save exact attempt/UploadId and init-fenced UPLOADING"]
bf{"Outcome?"}:::d
bg["D→A: Session UPLOADING"]
bh["A→C: Upload ID, part size, expiry"]
bi["A→D: Save late UploadId in history<br>If abandoned, save exact ABORT_MULTIPART intent<br>[A/S] No abort of active attempts; no parent reset<br>Unknown save: reconcile"]
bj["A→C: 202 Initialization pending"]
bk["D→A: Commit outcome unknown<br>A→D: Serialized primary reread: resolve prior save before abandonment"]
bl{"Outcome?"}:::d
bm["D→A: Session UPLOADING"]
bn["A→C: Upload ID, part size, expiry"]
bo["A→D: Save history; cleanup only if abandoned<br>No parent overwrite/active-attempt abort"]
bp["A→C: 202 Initialization pending"]
bq["D→A: Attempt has no UploadId<br>A→D: Atomically abandon under init fence, set parent retryable,<br>persist exact ABORT_MULTIPART intent<br>A→S: Abort this exact UploadId"]
br{"Outcome?"}:::d
bs["S→A: Multipart upload absent<br>A→D: Finish confirmed cleanup intent; never reset parent"]
bt["S→A: Cleanup unresolved<br>A→D: Retain historical cleanup pending; never reset parent"]
bu["A→C: Retry with the same idempotency key"]
bv["D→A: Reservation state unknown<br>[A/S] Preserve the S3 upload<br>Do not abort or guess<br>A→D: Best-effort flag for reconciliation"]
bw["A→C: 202 Initialization pending"]
end

subgraph process_B["B. Request signed URLs and upload parts"]
bx(["B. Request signed URLs and upload parts"]):::e
by{"Loop: Each batch of required parts"}:::d
bz(["Loop finished"]):::c
ca["C→A: POST /uploads/{uploadId}/parts/urls<br>[C] Requested part numbers<br>A→A: Authenticate creator<br>A→D: Load and authorize upload session<br>D→A: Session state and ownership"]
cb{"Outcome?"}:::d
cc["A→C: 403 Forbidden"]
cd["A→C: Upload session unavailable"]
ce["A→C: Current upload state"]
cf["A→A: Validate requested part range"]
cg["A→C: Short-lived signed PUT URLs"]
ch{"Loop: Each part, possibly in parallel"}:::d
ci(["Loop finished"]):::c
cj["C→S: PUT part with provider-supported checksum"]
ck{"Outcome?"}:::d
cl["S→C: ETag and checksum result<br>[C] Store part number, opaque ETag,<br>and checksum locally"]
cm["S→C: 403 Expired signature<br>C→A: Request replacement URL"]
cn["A→C: New signed URL"]
co["S→C: Upload error<br>[C] Retry part with backoff"]
cp["[C] Calculate and display<br>browser-side upload progress"]:::n
end

subgraph process_C["C. Resume interrupted upload — independent optional path"]
cq(["C. Resume interrupted upload — independent optional path"]):::e
cr{"Browser closed or connection interrupted"}:::d
cs(["Optional path not taken"]):::c
ct["[D] Session remains UPLOADING"]:::n
cu["C→A: GET /uploads/incomplete<br>A→A: Authenticate creator<br>A→D: Find creator's resumable sessions<br>D→A: Incomplete upload sessions"]
cv["A→C: Resume options<br>[C] Creator selects original file again"]
cw["C→A: POST /uploads/{uploadId}/resume<br>[C] Size, lastModified and sampled SHA-256<br>from beginning, middle and end<br>Filename is informational<br>A→D: Load stored fingerprint and session<br>D→A: Fingerprint, key, UploadId, part size<br>A→A: Compare resume fingerprint<br>with the stored fingerprint<br>[A] Fingerprint prevents accidental mismatch<br>It is not an integrity guarantee"]
cx{"Outcome?"}:::d
cy["A→C: 409 File does not match upload"]
cz{"Loop: Until every ListParts page is read"}:::d
da(["Loop finished"]):::c
db["A→S: ListParts with continuation marker<br>S→A: Part page and next marker"]
dc["A→A: Build completed and missing part lists"]
dd["A→C: Part size, completed parts, missing parts<br>[C] Browser skips completed parts"]
de["C→A: Request URLs for missing parts<br>A→D: Confirm session still UPLOADING<br>D→A: Session active"]
df["A→C: New signed URLs"]
dg{"Loop: Each missing part"}:::d
dh(["Loop finished"]):::c
di["C→S: PUT missing part with<br>provider-supported checksum<br>S→C: Opaque ETag and checksum result"]
end

subgraph process_D["D. Cancel or expire upload — independent terminal paths"]
dj(["D. Cancel or expire upload — independent terminal paths"]):::e
dk{"Creator requests cancellation"}:::d
dl(["Optional path not taken"]):::c
dm["C→A: DELETE /uploads/{uploadId}<br>A→A: Authenticate creator<br>A→D: Guarded transition to CANCEL_PENDING<br>[D] Set cleanup_pending = true<br>Persist ABORT_MULTIPART intent in the same transaction"]
dn{"Outcome?"}:::d
do["D→A: Session reserved for cancellation<br>A→S: Abort exact UploadId<br>S→A: Abort response<br>A→S: Inspect exact multipart UploadId"]
dp{"Outcome?"}:::d
dq["S→A: Multipart upload definitively absent<br>A→D: Mark ABORTED, finish cleanup intent<br>and cleanup_pending = false"]
dr["A→C: Upload cancelled"]
ds["S→A: Multipart upload still exists<br>A→D: Keep CANCEL_PENDING<br>and cleanup_pending = true"]
dt["A→C: Cancellation accepted"]
du["S→A: Storage result is inconclusive<br>[A/S] Do not infer absence or delete<br>from an unknown result<br>A→D: Keep CANCEL_PENDING<br>and cleanup_pending = true"]
dv["A→C: Cancellation accepted"]
dw["D→A: Cancellation rejected"]
dx["A→C: 409 Upload can no longer be cancelled"]
dy["D→A: Existing terminal state"]
dz["A→C: Return existing result"]
ea["[C] Cancelled flow ends here"]:::n
eb{"Scheduled upload expiration"}:::d
ec(["Optional path not taken"]):::c
ed["A→D: Find expired UPLOADING sessions<br>D→A: Expiration candidates"]
ee{"Loop: Each expiration candidate"}:::d
ef(["Loop finished"]):::c
eg["A→D: Guarded transition to EXPIRE_PENDING<br>[D] Set cleanup_pending = true<br>Persist ABORT_MULTIPART intent in the same transaction"]
eh{"Outcome?"}:::d
ei["D→A: Session reserved for expiration<br>A→S: Abort exact UploadId<br>S→A: Abort result<br>A→S: Inspect exact multipart UploadId"]
ej{"Outcome?"}:::d
ek["S→A: Multipart upload definitively absent<br>A→D: Mark EXPIRED, finish cleanup intent<br>and cleanup_pending = false"]
el["S→A: Multipart upload still exists<br>A→D: Keep EXPIRE_PENDING<br>and cleanup_pending = true"]
em["S→A: Storage result is inconclusive<br>A→D: Keep EXPIRE_PENDING<br>and cleanup_pending = true"]
en["D→A: Skip candidate"]
end

subgraph process_E["E. Complete, recover, and verify upload"]
eo(["E. Complete, recover, and verify upload"]):::e
ep["C→A: POST /uploads/{uploadId}/complete<br>[C] Ordered part numbers,<br>opaque ETags and part checksums<br>A→A: Authenticate creator and validate manifest syntax<br>A→D: Authorize and claim completion; save manifest/hash for a new generation<br>[D] Guard UPLOADING to COMPLETING, or reclaim expired COMPLETING lease<br>Advance owner version; retain saved generation and admission/repair state<br>Record owner, expiry and reconciliation deadline<br>D→A: State, saved manifest/storage identity,<br>generation, owner version and admission/repair/review state"]
eq{"Outcome?"}:::d
er["A→C: Existing media ID and status"]
es["A→C: Upload cannot be completed"]
et["A→C: 409 Completion manifest conflict"]
eu["A→C: 202 Completion pending"]
ev["A→D: Keep COMPLETING and durably flag operator review<br>Stop automatic completion submissions, retain objects"]
ew["A→C: 202 Completion pending"]
ex["A→S: Read final object attributes<br>S→A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ey{"Outcome?"}:::d
ez["A→A: Verify size, media metadata,<br>and provider checksum against saved manifest"]
fa{"Outcome?"}:::d
fb["[A/S] Previous S3 completion succeeded<br>but database update did not"]:::n
fc["A→D: Recover upload, job, and outbox transaction<br>[D] Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
fd{"Outcome?"}:::d
fe["D→A: Recovery committed"]
ff["A→C: 202 Media QUEUED"]
fg["D→A: Commit failed or response lost<br>[A/D] Preserve object and reread database outcome<br>Reconciliation retries the idempotent transaction"]
fh["A→C: 503 Retry completion request"]
fi["A→D: Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S: Attempt deletion of positively identified invalid object<br>A→D: Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
fj["A→C: Upload verification failed"]
fk["A→D: Keep COMPLETING and schedule reconciliation"]
fl["A→C: 202 Completion pending"]
fm{"Loop: Until every ListParts page is read or lookup becomes inconclusive or absent"}:::d
fn(["Loop finished"]):::c
fo["A→S: ListParts with continuation marker<br>S→A: VERIFIED_EXISTS page,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
fp{"Outcome?"}:::d
fq["A→D: Keep COMPLETING and schedule reconciliation"]
fr["A→C: 202 Completion pending"]
fs["A→S: Recheck final object after multipart disappearance<br>S→A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ft{"Outcome?"}:::d
fu["A→A: Verify size, metadata and checksum against saved manifest<br>A→D: Recover upload, job, and outbox transaction<br>[D] Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
fv{"Outcome?"}:::d
fw["A→C: 202 Media QUEUED"]
fx["A→C: 503 Retry completion request"]
fy["A→D: Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S: Attempt deletion of positively identified invalid object<br>A→D: Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
fz["A→C: Upload verification failed"]
ga["A→D: Keep COMPLETING and record unresolved completion outcome<br>An older storage request may still be in flight"]
gb["A→C: 202 Completion pending"]
gc["A→A: Validate part count, order, opaque ETags<br>and checksums against saved manifest"]
gd{"Outcome?"}:::d
ge["A→D: Close generation admission; record repair pending; read issuer/call history<br>A→S: After proven quiescence: recheck object, then multipart only if object absent<br>A→D: Set UPLOADING only with safe proof; atomically advance generation/fence and release owner"]
gf{"Outcome?"}:::d
gg["A→C: Missing or invalid parts"]
gh["A→D: Keep COMPLETING and old manifest; reconcile without new calls"]
gi["A→C: 202 Completion pending"]
gj["A→D: Persist call intent for saved generation and exact storage identity<br>Guard owner/version/valid lease, open admission, deadline and no review flag"]
gk{"Outcome?"}:::d
gl["A→A: Stop without issuing storage completion<br>Reread ownership and call-intent state"]
gm["A→C: 202 Completion pending"]
gn["A→S: CompleteMultipartUpload using saved manifest and exact UploadId<br>S→A: Completion response or ambiguous transport outcome<br>A→A: Parse response body, do not trust HTTP status alone<br>Record definitive or ambiguous call outcome<br>A→S: Read final object attributes"]
go["S→A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
gp{"Outcome?"}:::d
gq["A→A: Verify size, metadata and provider checksum<br>A→D: Commit upload, job, and outbox<br>[D] Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
gr{"Outcome?"}:::d
gs["D→A: Transaction committed"]
gt["A→C: 202 Media QUEUED"]
gu["D→A: Commit failed or response lost<br>A→A: Preserve object and reread database outcome"]
gv["A→C: 503 Retry completion request"]
gw["A→D: Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S: Attempt deletion of positively identified invalid object<br>A→D: Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
gx["A→C: Upload verification failed"]
gy["A→D: Keep COMPLETING and schedule reconciliation<br>Do not infer failure from disappearance or timeout"]
gz["A→C: 202 Completion pending"]
ha["A→D: Keep COMPLETING and schedule reconciliation<br>[A/S] Do not inspect multipart state<br>or delete after an unknown object lookup"]
hb["A→C: 202 Completion pending"]
end

subgraph process_F["F. Dispatch processing job through transactional outbox"]
hc(["F. Dispatch processing job through transactional outbox"]):::e
hd{"Loop: Each due publishable outbox event"}:::d
he(["Loop finished"]):::c
hf["O→D: Claim event with dispatcher lease<br>where available_at is at or before database time<br>D→O: Event ID, job ID and payload<br>O→Q: Publish persistent message with mandatory routing<br>[O/Q] Durable exchange and queue<br>Explicit routing key and binding<br>Stable event ID and job ID"]
hg{"Outcome?"}:::d
hh["Q→O: ACK and routing outcome accepted"]
hi["O→D: Mark event PUBLISHED"]
hj{"Outcome?"}:::d
hk["[O/D] Event may be published again<br>consumer must be idempotent"]:::n
hl["D→O: Event PUBLISHED"]
hm["Q→O: Returned message<br>O→D: Release lease and schedule retry"]
hn["Q→O: Publication rejected<br>O→D: Release lease and schedule retry"]
ho["Q→O: Publication outcome unknown<br>O→D: Release lease and schedule retry"]
end

subgraph process_G["G. Deliver and claim processing job"]
hp(["G. Deliver and claim processing job"]):::e
hq["Q→W: Deliver processing message<br>[W/Q] One delivery coordinator settles once; renewal only signals cancellation<br>Manual ACK; prefetch equals concurrency; timeout covers admission/attempt/handoff budgets<br>[W/D] Worker fence: job/attempt/version/owner, DB-time valid lease, eligible state<br>Local retries use bounded backoff/jitter and operation/attempt/lease deadlines<br>Only a successful new claim increments the shared G/H/L attempt count<br>[W/D] Required operations stop their stage on error and use H4; never run dependent steps<br>Progress/closure reporting optional; checksum/source metadata and terminal writes required<br>Unknown commits: bounded serialized primary resolution before repeating writes<br>[W/Q] Unresolved recovery: stop work, preserve outputs, individual basic.nack requeue=true multiple=false<br>Sustained DB outage: pause intake; resume after health probes with backoff/jitter<br>Channel loss requeues unacked deliveries; cancellation alone does not<br>W→W: Reserve enforced sandbox capacity; unavailable admission uses unclaimed handoff<br>W→D: If admitted, claim due job below shared attempt limit; create attempt atomically<br>D→W: Confirmed claim/state after bounded resolution, or unresolved"]
hr{"Outcome?"}:::d
hs["W→W: Do not process; pause intake if DB, capacity or sandbox unavailable<br>W→Q: basic.nack requeue=true multiple=false"]
ht["W→Q: ACK duplicate delivery"]
hu["W→Q: ACK duplicate delivery<br>[W/D] Current owner continues; L1 recovers abandonment after expiry"]
hv["W→Q: ACK obsolete delivery; L1 fences expiry and schedules continuation"]
hw["W→Q: ACK early duplicate, durable due outbox event remains"]
hx["W→D: Commit FAILED and operator review; no new attempt or retry event"]
hy{"Outcome?"}:::d
hz["W→Q: ACK delivery after durable failure"]
ia["W→Q: basic.nack requeue=true multiple=false"]
ib["[D] Job/attempt/version/owner/expiry/count<br>Resolve uncertain claims without creating another attempt"]:::n
ic(["Run both routines concurrently"]):::p
id(["Both routines ended"]):::p
ie["W→W: Start renewal immediately after claim"]
if{"Loop: Until the processing attempt ends"}:::d
ig(["Loop finished"]):::c
ih["W→D: Renew current job/attempt/version/owner before safe lease deadline"]
ii{"Outcome?"}:::d
ij["D→W: Lease extended"]
ik["W→W: Bounded renewal backoff with jitter; unknown response grants no extension"]
il["W→W: Cancel attempt; reap P and stop new storage work; signal coordinator<br>[W/D] No unauthorized state writes or competing retries; H4 resolves disposition"]
im["W→W: Stop renewal when attempt context ends"]
in["W→D: Optional progress INSPECTING<br>W→S: Read original into capped private staging; verify complete expected bytes<br>S→W: Complete stream or operational failure<br>W→W: Calculate full-source SHA-256 while reading"]
io["W→D: Persist canonical checksum under worker fence<br>[W/P] P: no network/secrets; non-root, read-only source and quota-backed scratch<br>Enforce CPU/RAM/swap/PIDs/FD/disk/inode/log/wall-time profiles before parsing<br>W stages bytes; P results untrusted; prove P stopped before collection<br>Confirmed budget breach: permanent operational FAILED, safe limit reason, no retry<br>Unknown stop: quarantine slot/workspace; pause intake<br>W→P: Run ffprobe in restricted local-file sandbox<br>P→W: Bounded untrusted JSON; obtain runtime evidence independently<br>W→W: Confirm runtime stop; validate bounded probe schema and media policy<br>[W] Hashing is separate from media inspection<br>Check container, codecs, duration, dimensions, frame rate and audio"]
ip{"Outcome?"}:::d
iq["W→W: Classify failure for H4; skip dependent processing<br>[W/D] Invalid media requires evidence; tool exit alone is insufficient<br>Downloads, temp disk and execution faults are operational"]
ir["W→D: Persist source metadata under worker fence; H starts only after confirmation"]
is{"Outcome?"}:::d
it["W→W: Resolve required write in H4; skip H until confirmed"]
end

subgraph process_H["H. Transcode and generate attempt-specific outputs"]
iu(["H. Transcode and generate attempt-specific outputs"]):::e
iv["W→D: Optional progress TRANSCODING<br>W→W: Select output renditions<br>W→P: Transcode video and audio under the enforced profile<br>W→P: Generate HLS master and rendition playlists"]
iw["W→P: Generate poster and thumbnails<br>P→W: Untrusted artifacts/result; runtime must confirm sandbox stopped<br>W→W: Collect only after trusted stop proof; seal safe files; reject paths/links"]
ix{"Outcome?"}:::d
iy["W→W: Classify failure for H4; skip upload and finalization"]
iz["W→D: Optional progress UPLOADING_OUTPUTS"]
ja{"Loop: Each required rendition or artifact"}:::d
jb(["Loop finished"]):::c
jc["W→S: PUT media/{mediaId}/attempts/{attemptId}/..."]
jd{"Outcome?"}:::d
je["S→W: Upload successful"]
jf["S→W: Upload error; required output incomplete"]
jg["W→D: Optional progress VERIFYING_OUTPUTS<br>W→S: Verify attempt output inventory<br>S→W: FOUND inventory, CONFIRMED_NOT_FOUND, or UNKNOWN<br>W→W: Validate HLS manifests and references"]
jh{"Outcome?"}:::d
ji["W→D: Optional progress FINALIZING<br>W→D: Atomically commit active prefix, output metadata and READY under worker fence"]
jj{"Outcome?"}:::d
jk["D→W: READY committed"]
jl["W→W: Bounded finalization retry using verified outputs; unresolved result uses H4"]
jm["W→W: Stop; preserve outputs; H4 verifies durable continuation"]
jn["W→W: Preserve outputs; H4 resolves transaction on primary before any retry"]
jo["W→W: Classify operational/output failure for H4"]
jp{"Any G/H failure, cancellation or unresolved outcome"}:::d
jq(["Optional path not taken"]):::c
jr["W→D: H4 resolve transaction/state; apply worker fence and shared attempt limit<br>[W/D] Same-attempt retries do not increment count<br>Unknown outcomes cannot authorize retry events, output deletion or ACK"]
js{"Outcome?"}:::d
jt["D→W: READY committed"]
ju["D→W: FAILED with creator-safe media reason"]
jv["D→W: Commit RETRYING, next-attempt time<br>and retry outbox event atomically"]
jw["D→W: FAILED with operational reason and operator review"]
jx["D→W: Durable terminal, owner, due event or L1-recoverable expired attempt"]
jy["W→W: Stop; preserve outputs; pause intake if DB unavailable"]
jz["W→W: End processing context; stop local work and signal renewal to stop<br>W→D: Best-effort attempt-only closure/settlement evidence; missing proof stays UNKNOWN"]
ka["W→W: Coordinator settles once after local work and renewal stop"]
kb{"Outcome?"}:::d
kc["W→Q: ACK original or obsolete delivery"]
kd["W→Q: Reject without requeue; configured dead-letter route"]
ke["W→Q: basic.nack requeue=true multiple=false"]
end

subgraph process_I["I. Creator status polling runs independently during dispatch and processing"]
kf(["I. Creator status polling runs independently during dispatch and processing"]):::e
kg{"Loop: While media is not READY or FAILED"}:::d
kh(["Loop finished"]):::c
ki["C→A: GET /media/{mediaId}/status<br>A→A: Authenticate creator<br>A→D: Read media and processing state<br>D→A: State, milestone and safe progress"]
kj["A→C: QUEUED, PROCESSING,<br>RETRYING, READY or FAILED"]
kk{"Outcome?"}:::d
kl["A→C: READY with poster and video metadata"]
km["A→C: FAILED with creator-safe error code"]
end

subgraph process_J["J. Creator reviews and publishes content"]
kn(["J. Creator reviews and publishes content"]):::e
ko{"Creator requests publication"}:::d
kp(["Optional path not taken"]):::c
kq["C→A: POST /content/{contentId}/publish<br>A→A: Authenticate creator<br>A→D: Load platform permission and content state<br>D→A: Ownership, role, media and access rules"]
kr{"Outcome?"}:::d
ks["A→C: 403 Forbidden"]
kt["A→C: 409 Media is not ready"]
ku["A→C: 422 Publication requirements not met"]
kv["A→D: Guarded transition DRAFT to PUBLISHED<br>D→A: Content PUBLISHED"]
kw["A→C: Content published"]
end

subgraph process_K["K. Scheduled upload reconciliation — independent workflow"]
kx(["K. Scheduled upload reconciliation — independent workflow"]):::e
ky["A→D: Select current INITIALIZING/INITIALIZING_RETRYABLE IDs<br>with expired/released leases; not ownership<br>D→A: Candidate upload IDs and expected attempt identities<br>[A/D] Exclude active leases and UPLOADING/later states<br>Abandoned history uses L discovery, never parent recovery"]
kz{"Loop: Each expired initialization attempt"}:::d
la(["Loop finished"]):::c
lb["A→D: Claim expected current eligible ID: DB-time expired/released lease<br>Increment version; assign owner/expiry<br>D→A: Confirmed claim and exact attempt, or rejected/unknown"]
lc{"Outcome?"}:::d
ld["A→A: Skip; reread unknown claims before work"]
le{"Outcome?"}:::d
lf["A→S: Inspect exact UploadId<br>S→A: VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
lg{"Outcome?"}:::d
lh["A→D: Recover session and mark UPLOADING<br>[A/D] Init-fenced; rejected/unknown writes require reread"]
li["A→D: Mark INITIALIZING_RETRYABLE"]
lj["[A/S] Preserve the recoverable state<br>and do not abort"]:::n
lk["A→D: Retain for reconciliation retry"]
ll["A→S: List all multipart pages for the<br>exact attempt-specific object key<br>S→A: VERIFIED_EXISTS list,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
lm{"Outcome?"}:::d
ln["A→D: Mark INITIALIZING_RETRYABLE"]
lo["[A/S] Do not infer absence<br>or delete anything"]:::n
lp["A→D: Retain for reconciliation retry"]
lq["[A/S] Never choose one and associate it<br>using the object key alone"]:::n
lr["A→D: Under init fence recheck UploadId absent; atomically abandon,<br>set parent retryable and save exact orphan abort intents"]
ls{"Outcome?"}:::d
lt{"Loop: Each unassociated UploadId"}:::d
lu(["Loop finished"]):::c
lv["A→D: Claim exact orphan cleanup intent and reconfirm abandoned eligibility<br>A→S: Abort exact orphaned UploadId<br>S→A: Abort response<br>A→S: Inspect that exact UploadId"]
lw["S→A: CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
lx["A→D: Finish/retain intents under cleanup lease; never reset parent"]
ly["A→A: No abort; reread claim, identity and intent"]
lz["[A/D] K1/K2 parent writes and lease release require init fence<br>Storage observations alone authorize neither state changes nor aborts"]:::n
ma["A→D: Find stale COMPLETING sessions and review-flagged sessions due for read-only checks<br>D→A: Completion candidates"]
mb{"Loop: Each stale completion"}:::d
mc(["Loop finished"]):::c
md["A→D: Claim expired completion lease with DB time; advance owner version<br>Load saved generation, admission/repair state, call history and deadline"]
me{"Outcome?"}:::d
mf["A→A: Skip candidate, do not mutate storage"]
mg["A→D: Preserve COMPLETING and flag internal inconsistency for operator review<br>[A/S] Do not submit completion or delete without verification inputs"]
mh["D→A: Owner/version, retained generation/storage identity and admission/repair state<br>A→D: If deadline reached, persist operator-review flag<br>and stop automatic completion submissions<br>A→S: Read final object attributes<br>S→A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
mi{"Outcome?"}:::d
mj["A→A: Verify size, media metadata and provider checksum against saved manifest"]
mk{"Outcome?"}:::d
ml["A→D: Recover UPLOADED, job and outbox<br>[D] Fenced transaction, unique job and event<br>Clear review flag only after verified recovery"]
mm["A→D: Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S: Attempt deletion of positively identified invalid object<br>A→D: Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
mn["A→D: Keep COMPLETING and schedule non-destructive recheck"]
mo["A→D: Preserve COMPLETING and objects, retain operator review<br>Schedule only non-destructive storage checks"]
mp["A→S: Inspect exact multipart UploadId and read all part pages<br>S→A: VERIFIED_EXISTS, CONFIRMED_NOT_FOUND, or UNKNOWN"]
mq{"Outcome?"}:::d
mr["A→A: Validate stored manifest against uploaded parts"]
ms{"Outcome?"}:::d
mt["A→D: Close generation admission; record repair pending; read issuer/call history<br>A→S: After proven quiescence: recheck object, then multipart only if object absent<br>A→D: Set UPLOADING only with safe proof; atomically advance generation/fence and release owner"]
mu{"Outcome?"}:::d
mv["D→A: UPLOADING reopened for repair"]
mw["A→D: Keep COMPLETING and old manifest; reconcile without new calls"]
mx["A→D: Persist call intent for saved generation and exact storage identity<br>Guard owner/version/valid lease, open admission, deadline and no review flag"]
my{"Outcome?"}:::d
mz["A→A: Stop without issuing completion, reread guarded intent"]
na["A→S: CompleteMultipartUpload using saved manifest and exact UploadId<br>S→A: Completion response or ambiguous transport outcome<br>A→A: Parse body and record call outcome, HTTP status alone is insufficient<br>A→S: Read final object attributes"]
nb["S→A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
nc{"Outcome?"}:::d
nd["A→A: Verify size, metadata and checksum against saved manifest"]
ne["A→D: Recover UPLOADED, job and outbox"]
nf["A→D: Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S: Attempt deletion of positively identified invalid object<br>A→D: Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
ng["A→D: Keep COMPLETING and schedule non-destructive recheck"]
nh["A→S: Recheck final object after multipart disappearance<br>S→A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ni{"Outcome?"}:::d
nj["A→A: Verify size, metadata and checksum against saved manifest"]
nk["A→D: Recover UPLOADED, job and outbox"]
nl["A→D: Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S: Attempt deletion of positively identified invalid object<br>A→D: Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
nm["A→D: Preserve COMPLETING and unresolved call intents<br>Do not fail while an earlier request may be in flight"]
nn["A→D: Keep COMPLETING and schedule non-destructive recheck"]
no["A→D: Preserve COMPLETING and retry non-destructive object lookup<br>[A/S] Do not inspect multipart state or delete any object"]
np["[A/D] Recovery commits, reopening and review updates are fenced<br>Failed or uncertain database commits are reread and retried idempotently<br>Missing manifest is an internal inconsistency: flag review and preserve objects"]:::n
end

subgraph process_L["L. Scheduled processing recovery and cleanup — independent workflow"]
nq(["L. Scheduled processing recovery and cleanup — independent workflow"]):::e
nr["A→D: Find expired PROCESSING candidates<br>D→A: Stale processing attempts"]
ns{"Loop: Each stale processing attempt"}:::d
nt(["Loop finished"]):::c
nu["A→D: Recheck PROCESSING, expected expired version and shared limit atomically<br>[D] DB-time expiry; no count increment<br>Resolve unknown commits on primary before repeating transitions"]
nv{"Outcome?"}:::d
nw["A→D: Fence expired attempt and create retry transaction<br>[D] Atomically mark RETRYING and create one due retry outbox event"]
nx["A→D: Atomically mark FAILED and persist operator-review outcome<br>Create no retry event or attempt<br>[A/Q] Recovery owns no broker delivery and cannot reject one<br>Later duplicate deliveries observe FAILED and are acknowledged"]
ny["A→A: Reread unknown commit; bounded backoff during outage; no uncommitted publication"]
nz["[A/S] Prefix sweeps may run while writes are unresolved; completion needs proof<br>Require abandoned/non-active target, closed writer, settled writes and a later full empty scan<br>Expiry/cancellation/timeout/quiet time cannot establish closure"]:::n
oa["A→D: Find abandoned attempt prefixes<br>D→A: Non-active attempt IDs<br>A→D: Persist deduplicated DELETE_ATTEMPT_PREFIX intents<br>only for fenced, abandoned, non-active outputs"]
ob{"Loop: Each abandoned attempt"}:::d
oc(["Loop finished"]):::c
od["A→D: Claim prefix cleanup intent and reconfirm fenced abandoned eligibility"]
oe{"Outcome?"}:::d
of["A→S: Delete exact prefix objects/versions; inspect each result<br>S→A: Deletion response<br>A→S: Inspect all prefix pages/versions; final scan must follow settlement proof<br>S→A: CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
og{"Outcome?"}:::d
oh["A→D: Fenced finish; recheck abandonment, active refs and scan proof"]
oi["A→D: Retain intent; repeat sweeps with backoff; flag prolonged uncertainty"]
oj["A→D: Retain intent for reconciliation without deleting"]
ok["A→D: Claim due typed cleanup intents with a cleanup lease<br>[D] Includes cancellation, expiration, initialization orphans,<br>FAILED original deletions and abandoned output prefixes<br>D→A: Operation, exact target, cleanup identity and lease"]
ol{"Loop: Each leased cleanup intent"}:::d
om(["Loop finished"]):::c
on["A→D: Reconfirm cleanup lease and target eligibility"]
oo{"Outcome?"}:::d
op["A→D: Preserve intent for reconciliation, do not delete or abort"]
oq{"Outcome?"}:::d
or["A→S: Abort exact provider, bucket, key and UploadId<br>A→S: Inspect that exact multipart UploadId"]
os["A→S: Delete exact positively identified invalid object and version<br>A→S: Inspect that exact object or version"]
ot["A→S: Delete only abandoned/non-active prefix objects/versions<br>A→S: Full prefix scan; require prior writer-settlement proof to finish"]
ou["S→A: CONFIRMED_NOT_FOUND, VERIFIED_EXISTS, or UNKNOWN"]
ov{"Outcome?"}:::d
ow["A→D: Finish intent using cleanup lease<br>Clear cleanup_pending only when all target intents finished<br>[D] Cancellation becomes ABORTED, expiration becomes EXPIRED<br>Invalid media stays FAILED, cleanup does not republish or recover it"]
ox["A→D: Retain intent with bounded backoff and last outcome<br>Do not treat timeout or unknown result as deletion"]
oy["A→D: Confirm separate abandoned-ID discovery lease before storage work<br>A→S: List all multipart pages for exact abandoned keys; include late UploadIds<br>S→A: Exact orphan UploadIds, confirmed absence, or UNKNOWN<br>A→D: Discovery-fenced: confirm abandonment, save exact abort intents<br>No parent reset; retain while old creates may finish"]
oz["S→S: Lifecycle rule aborts old incomplete multipart uploads<br>[S] Final safety net for orphaned<br>multipart uploads<br>A→D: Archive old published outbox events<br>A→D: Report dead-letter jobs and durable operator-review outcomes<br>[A/S] Database state, S3 objects, processing attempts,<br>outbox events and RabbitMQ messages are reconciled idempotently"]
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
gd-->|"Parts missing/invalid or repair already pending"|ge
ge-->gf
gf-->|"Reopening committed; proof valid, object absent and multipart live"|gg
gf-->|"Reopen gate not satisfied or database outcome unresolved"|gh
gh-->gi
gd-->|"Parts valid"|gj
gj-->gk
gk-->|"Completion-call guard rejected or database outcome unknown"|gl
gl-->gm
gk-->|"Completion-call intent confirmed"|gn
gn-->go
go-->gp
gp-->|"FOUND and verification is VALID"|gq
gq-->gr
gr-->|"Transaction succeeds"|gs
gs-->gt
gr-->|"Transaction fails after S3 success"|gu
gu-->gv
gp-->|"FOUND and verification is INVALID"|gw
gw-->gx
gp-->|"Object absent or lookup or verification UNKNOWN"|gy
gy-->gz
ey-->|"UNKNOWN"|ha
ha-->hb
hc-->hd
hd-->|"Finished"|he
hd-->|"Run / continue"|hf
hf-->hg
hg-->|"Positive publisher confirm and no mandatory return"|hh
hh-->hi
hi-->hj
hj-->|"Dispatcher crashes before marking published"|hk
hj-->|"Published state saved"|hl
hg-->|"Mandatory return reports unroutable message"|hm
hg-->|"Publisher sends NACK"|hn
hg-->|"Confirm timeout or connection loss"|ho
hk-->|"Recheck"|hd
hl-->|"Recheck"|hd
hm-->|"Recheck"|hd
hn-->|"Recheck"|hd
ho-->|"Recheck"|hd
hp-->hq
hq-->hr
hr-->|"Admission unavailable or claim unresolved after bounded recovery"|hs
hr-->|"Job already READY or permanently FAILED"|ht
hr-->|"Another worker owns a valid lease"|hu
hr-->|"Confirmed expired PROCESSING attempt recoverable by L1"|hv
hr-->|"Job not due yet"|hw
hr-->|"Attempt limit exhausted before claim"|hx
hx-->hy
hy-->|"Failure commit confirmed after bounded resolution"|hz
hy-->|"Failed or unresolved database outcome"|ia
hr-->|"Job claim acquired"|ib
ib-->ic
ic-->|"Independent lease-renewal routine"|ie
ie-->if
if-->|"Finished"|ig
if-->|"Run / continue"|ih
ih-->ii
ii-->|"Renewal accepted"|ij
ii-->|"Transient failure within operation, attempt and safe lease budgets"|ik
ii-->|"Ownership lost or stop cutoff reached"|il
ij-->|"Recheck"|if
ik-->|"Recheck"|if
il-->|"Recheck"|if
ig-->im
im-->id
ic-->|"Fenced processing attempt"|in
in-->io
io-->ip
ip-->|"Invalid source or read/inspection/required-write failure"|iq
ip-->|"Source inspection accepted"|ir
ir-->is
is-->|"Source-metadata commit failed or unresolved"|it
is-->|"Source-metadata commit confirmed"|iu
iu-->iv
iv-->iw
iw-->ix
ix-->|"Generation, containment or output validation fails, or attempt cancelled"|iy
ix-->|"Generation succeeds; sandbox stopped and outputs accepted"|iz
iz-->ja
ja-->|"Finished"|jb
ja-->|"Run / continue"|jc
jc-->jd
jd-->|"Artifact stored"|je
jd-->|"Storage failure"|jf
je-->|"Recheck"|ja
jf-->|"Recheck"|ja
jb-->jg
jg-->jh
jh-->|"Inventory FOUND and all required outputs verify"|ji
ji-->jj
jj-->|"READY commit confirmed"|jk
jj-->|"Confirmed rollback and same attempt remains authorized"|jl
jj-->|"Confirmed ownership rejection"|jm
jj-->|"Commit response lost or database error"|jn
jh-->|"Output absent, invalid, or lookup UNKNOWN"|jo
iq-->jp
it-->jp
iy-->jp
jk-->jp
jl-->jp
jm-->jp
jn-->jp
jo-->jp
jp-->|"No"|jq
jp-->|"Yes"|jr
jr-->js
js-->|"READY confirmed by resolution"|jt
js-->|"Permanent invalid-media failure committed"|ju
js-->|"Current retryable failure and retry transaction committed"|jv
js-->|"Permanent operational failure, budget breach or exhausted limit committed"|jw
js-->|"Confirmed terminal duplicate or recoverable stale ownership"|jx
js-->|"Database/ownership outcome remains unresolved after bounded recovery"|jy
jt-->jz
ju-->jz
jv-->jz
jw-->jz
jx-->jz
jy-->jz
jq-->jz
jz-->id
jz-. "Attempt context ends: stop renewal" .->ig
id-->ka
ka-->kb
kb-->|"READY, media failure, retry or durable duplicate/continuation confirmed"|kc
kb-->|"Operational FAILED and operator-review commit confirmed"|kd
kb-->|"No confirmed durable disposition"|ke
kf-->kg
kg-->|"Finished"|kh
kg-->|"Run / continue"|ki
ki-->kj
kj-->|"Recheck"|kg
kh-->kk
kk-->|"Processing completed"|kl
kk-->|"Processing failed"|km
kn-->ko
ko-->|"No"|kp
ko-->|"Yes"|kq
kq-->kr
kr-->|"Creator lacks publishing permission"|ks
kr-->|"Media is not READY"|kt
kr-->|"Content metadata or access rules invalid"|ku
kr-->|"Publication valid"|kv
kv-->kw
kx-->ky
ky-->kz
kz-->|"Finished"|la
kz-->|"Run / continue"|lb
lb-->lc
lc-->|"Claim rejected or outcome unknown"|ld
lc-->|"Recovery claim confirmed"|le
le-->|"Database stores an exact UploadId"|lf
lf-->lg
lg-->|"VERIFIED_EXISTS"|lh
lg-->|"CONFIRMED_NOT_FOUND"|li
lg-->|"UNKNOWN"|lj
lj-->lk
le-->|"Database has no UploadId"|ll
ll-->lm
lm-->|"CONFIRMED_NOT_FOUND"|ln
lm-->|"UNKNOWN"|lo
lo-->lp
lm-->|"VERIFIED_EXISTS with orphan UploadIds"|lq
lq-->lr
lr-->ls
ls-->|"Abandonment and cleanup intents confirmed"|lt
lt-->|"Finished"|lu
lt-->|"Run / continue"|lv
lv-->lw
lw-->|"Recheck"|lt
lu-->lx
ls-->|"Guard rejected or database outcome unknown"|ly
ld-->|"Recheck"|kz
lh-->|"Recheck"|kz
li-->|"Recheck"|kz
lk-->|"Recheck"|kz
ln-->|"Recheck"|kz
lp-->|"Recheck"|kz
lx-->|"Recheck"|kz
ly-->|"Recheck"|kz
la-->lz
lz-->ma
ma-->mb
mb-->|"Finished"|mc
mb-->|"Run / continue"|md
md-->me
me-->|"Another completion owner has a valid lease or claim lost"|mf
me-->|"Stored completion manifest is missing"|mg
me-->|"Recovery claim acquired"|mh
mh-->mi
mi-->|"FOUND"|mj
mj-->mk
mk-->|"Verification is VALID"|ml
mk-->|"Verification is INVALID"|mm
mk-->|"Verification is UNKNOWN"|mn
mi-->|"CONFIRMED_NOT_FOUND and operator-review flag set"|mo
mi-->|"CONFIRMED_NOT_FOUND and automatic recovery permitted"|mp
mp-->mq
mq-->|"VERIFIED_EXISTS"|mr
mr-->ms
ms-->|"Parts missing/invalid or repair already pending"|mt
mt-->mu
mu-->|"Reopening committed; proof valid, object absent and multipart live"|mv
mu-->|"Reopen gate not satisfied or database outcome unresolved"|mw
ms-->|"Stored manifest is valid"|mx
mx-->my
my-->|"Completion-call guard rejected or database outcome unknown"|mz
my-->|"Completion-call intent confirmed"|na
na-->nb
nb-->nc
nc-->|"FOUND and verification is VALID"|nd
nd-->ne
nc-->|"FOUND and verification is INVALID"|nf
nc-->|"Absent or lookup or verification UNKNOWN"|ng
mq-->|"Multipart upload is CONFIRMED_NOT_FOUND"|nh
nh-->ni
ni-->|"Recheck FOUND and verification is VALID"|nj
nj-->nk
ni-->|"Recheck FOUND and verification is INVALID"|nl
ni-->|"Absent or lookup or verification UNKNOWN"|nm
mq-->|"Multipart lookup is UNKNOWN"|nn
mi-->|"Object lookup is UNKNOWN"|no
ml-->np
mm-->np
mn-->np
mo-->np
mv-->np
mw-->np
mz-->np
ne-->np
nf-->np
ng-->np
nk-->np
nl-->np
nm-->np
nn-->np
no-->np
mf-->|"Recheck"|mb
mg-->|"Recheck"|mb
np-->|"Recheck"|mb
nq-->nr
nr-->ns
ns-->|"Finished"|nt
ns-->|"Run / continue"|nu
nu-->nv
nv-->|"Retries remain under the shared limit"|nw
nv-->|"Attempt limit exhausted"|nx
nv-->|"State/lease changed or recovery outcome unresolved"|ny
nw-->|"Recheck"|ns
nx-->|"Recheck"|ns
ny-->|"Recheck"|ns
nt-->nz
nz-->oa
oa-->ob
ob-->|"Finished"|oc
ob-->|"Run / continue"|od
od-->oe
oe-->|"Prefix cleanup lease and abandoned eligibility confirmed"|of
of-->og
og-->|"Prefix absent in full post-settlement scan; closure proof confirmed"|oh
og-->|"Objects remain, storage UNKNOWN or writer settlement unproven"|oi
oe-->|"Prefix lease lost or eligibility unknown"|oj
oh-->|"Recheck"|ob
oi-->|"Recheck"|ob
oj-->|"Recheck"|ob
oc-->ok
ok-->ol
ol-->|"Finished"|om
ol-->|"Run / continue"|on
on-->oo
oo-->|"Target is active, ownership changed, or eligibility unknown"|op
oo-->|"Cleanup target eligible"|oq
oq-->|"Operation is ABORT_MULTIPART"|or
oq-->|"Operation is DELETE_OBJECT"|os
oq-->|"Operation is DELETE_ATTEMPT_PREFIX"|ot
or-->ou
os-->ou
ot-->ou
ou-->ov
ov-->|"CONFIRMED_NOT_FOUND and prefix post-settlement scan proven when applicable"|ow
ov-->|"Storage unresolved or prefix settlement proof missing"|ox
op-->|"Recheck"|ol
ow-->|"Recheck"|ol
ox-->|"Recheck"|ol
om-->oy
oy-->oz
pa-. "New upload" .->ai
pa-. "Interrupted upload selected" .->cq
pa-. "Creator requests cancellation" .->dj
pa-. "Creator submits completion" .->eo
pa-. "Creator views media progress" .->kf
pa-. "Creator requests publication" .->kn
pb-. "Scheduled expiration" .->dj
pb-. "Due work" .->hc
pb-. "Due work" .->kx
pb-. "Due work" .->nq
bh-. "New UPLOADING session" .->bx
bn-. "New UPLOADING session" .->bx
bb-. "Creator retries same key" .->ai
bu-. "Creator retries same key" .->ai
ff-. "Outbox event becomes due" .->hc
fw-. "Outbox event becomes due" .->hc
gt-. "Outbox event becomes due" .->hc
gg-. "Creator supplies missing parts" .->bx
fh-. "Client retries completion" .->eo
fx-. "Client retries completion" .->eo
gv-. "Client retries completion" .->eo
hh-. "Accepted message delivered asynchronously" .->hp
jv-. "Retry outbox event becomes due" .->hc
jk-. "Creator reviews and chooses publication" .->kn
jt-. "Creator reviews and chooses publication" .->kn
lh-. "Creator continues upload" .->bx
mv-. "Confirmed reopening permits creator repair" .->bx
ml-. "Recovered outbox event becomes due" .->hc
ne-. "Recovered outbox event becomes due" .->hc
nk-. "Recovered outbox event becomes due" .->hc
nw-. "Retry outbox event becomes due" .->hc
dt-. "Scheduled pending-abort cleanup" .->nq
dv-. "Scheduled pending-abort cleanup" .->nq
bz-. "All required parts uploaded and creator completes" .->eo
dh-. "All required parts uploaded and creator completes" .->eo
```

## Rebuild or verify

Run `node video-upload-lifecycle/scripts/build-master-flowchart.mjs` from the repository root to regenerate this chart and its coverage report. Add `--check` to verify both files without changing them. The generator rejects unrecognized syntax, undefined participants, unmatched control blocks, missing process letters, missing handoff targets, or uncovered source statements.
