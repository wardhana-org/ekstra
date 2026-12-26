# Complete master video upload flowchart

[Overview and process index](README.md) · [Original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md) · [Source coverage](MASTER_FLOWCHART_COVERAGE.md)

One Mermaid flowchart contains every message, note, branch, loop, optional path, and parallel routine from the original sequence diagram. Actions use sender→receiver prefixes; notes use bracketed actor codes, including inside ordered nodes. The actor legend gives their full names and separates trusted coordinator W from isolated tools P. A–L are visual groups; H remains within G's concurrent processing attempt through the control-flow edges.

Solid arrows follow the original local control flow. Dotted arrows identify independent triggers, state-dependent handoffs, or cancellation signals. A response ends its request, not the entire lifecycle. Generated control labels use Result, Run, Done, Skip and Joined; source conditions and branch labels remain intact. A loop's Done edge applies only when its stated condition is satisfied; it is not a shortcut around outstanding work. D's cancellation and scheduled expiration have separate entry paths. Status polling, dispatch, reconciliation, and cleanup run independently. Notes supply context rather than additional executable operations.

The four earlier review resolutions cover saved-manifest completion recovery, storage rechecks and operator review, a shared attempt limit, and durable typed cleanup. See the [resolutions](README.md#review-concerns-and-resolutions). The later audit adds [initialization fencing](README.md#initialization-ownership-and-history), combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy), finding 4's [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract), finding 5's [completion-repair gate](README.md#completion-repair-and-manifest-generations), finding 6's [isolated media execution contract](README.md#isolated-media-execution-contract), and finding 7's [session cleanup completion contract](README.md#session-cleanup-completion-contract). Original finding 8 remains open. This documents intended behavior; the upload pipeline is not implemented yet.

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
pb(["Independent creator actions<br>Start, resume, cancel, complete, poll, or publish"]):::e
pc(["Independent schedules<br>Outbox dispatch, upload reconciliation, processing recovery"]):::e
pd["Creator uploads the original from web Creator Studio.<br>Browser transfers parts directly to private S3-compatible storage.<br>API owns authorization, upload state, jobs, and recovery.<br>Member entitlement checks and HLS playback are a separate lifecycle."]:::n
pe["C = Creator Browser<br>A = Backend API<br>D = PostgreSQL<br>S = S3 Storage<br>O = Outbox Dispatcher<br>Q = RabbitMQ<br>W = Trusted Worker Coordinator<br>P = Isolated Media Tools"]:::n
pf["Multipart ETags are opaque identifiers.<br>Worker-calculated SHA-256 is canonical full-object integrity.<br>ffprobe validates media structure.<br>Lifecycle reaches publication; scheduled recovery is intended to cover incomplete states."]:::n
pg["Status: Proposed architecture. This describes the intended end-to-end lifecycle and is not implemented yet."]:::n
ph["the provider-supported multipart checksum algorithm and capabilities;"]:::n
pi["the byte ranges and sample size used by the browser resume fingerprint;"]:::n
pj["lease durations, renewal intervals and reconciliation windows based on measured processing times;"]:::n
pk["one maximum total processing-attempt count and retry backoff policy;"]:::n
pl["cleanup retry schedules and the internal operator-review reporting destination; and"]:::n
pm["RabbitMQ exchange, queue, and routing-key names."]:::n
end

subgraph process_A["A. Initialize upload"]
ai(["A. Initialize upload"]):::e
aj["C→A: POST /platforms/{platformId}/uploads<br>[C] Filename, size, type,<br>resume fingerprint inputs,<br>idempotency key<br>A→A: Authenticate creator session<br>A→D: Load platform ownership and permissions<br>D→A: Owner or permitted operator"]
ak{"Result?"}:::d
al["A→C: 401 or 403"]
am["A→A: Validate file type, size, and quota"]
an{"Result?"}:::d
ao["A→C: 413 or 422"]
ap["A→A: Hash initialization request<br>A→D: Reserve/load initialization in guarded transaction<br>[D] Unique platform ID<br>+ idempotency key<br>+ request hash"]
aq{"Result?"}:::d
ar["D→A: Conflicting request hash"]
as["A→C: 409 Idempotency conflict"]
at["D→A: Existing upload and current state"]
au["A→C: Existing session or terminal result"]
av["D→A: Initialization already in progress"]
aw["A→C: 202 Initialization pending"]
ax["D→A: Reserved media ID and upload ID,<br>initialization transaction still open<br>A→A: Generate unique initialization attempt ID<br>A→A: Build attempt-specific private object key<br>[A] originals/{platformId}/{mediaId}/<br>{initializationAttemptId}/source<br>A→D: Commit: abandon old ID, create ID/key,<br>switch parent, increment version, assign lease"]
ay["D→A: Committed attempt ID/key, init version, owner and expiry<br>[A/D] A retry uses the same idempotency key<br>but creates a new attempt ID and object key<br>[A/D] Close transactions before replies/storage<br>Unknown commit: reread; no storage without confirmed claim<br>A→S: CreateMultipartUpload<br>[A] Attempt-specific object key<br>and configured checksum algorithm"]
az{"Result?"}:::d
ba["S→A: Retryable or ambiguous result<br>A→D: Preserve attempt; init-fenced INITIALIZING_RETRYABLE and lease release"]
bb["A→C: Retry with the same idempotency key"]
bc["S→A: Non-retryable initialization error<br>A→D: Init-fenced initialization FAILED"]
bd["A→C: Terminal initialization failure"]
be["S→A: Exact S3 UploadId<br>A→D: Atomically save exact attempt/UploadId and init-fenced UPLOADING"]
bf{"Result?"}:::d
bg["D→A: Session UPLOADING"]
bh["A→C: Upload ID, part size, expiry"]
bi["A→D: Save late UploadId in history<br>If abandoned, save exact ABORT_MULTIPART intent<br>[A/S] No abort of active attempts; no parent reset<br>Unknown save: reconcile"]
bj["A→C: 202 Initialization pending"]
bk["D→A: Commit outcome unknown<br>A→D: Serialized primary reread: resolve prior save before abandonment"]
bl{"Result?"}:::d
bm["D→A: Session UPLOADING"]
bn["A→C: Upload ID, part size, expiry"]
bo["A→D: Save history; cleanup only if abandoned<br>No parent overwrite/active-attempt abort"]
bp["A→C: 202 Initialization pending"]
bq["D→A: Attempt has no UploadId<br>A→D: Atomically abandon under init fence, set parent retryable,<br>persist exact ABORT_MULTIPART intent<br>A→S: Abort this exact UploadId"]
br{"Result?"}:::d
bs["S→A: Multipart upload absent<br>A→D: Finish confirmed cleanup intent; never reset parent"]
bt["S→A: Cleanup unresolved<br>A→D: Retain historical cleanup pending; never reset parent"]
bu["A→C: Retry with the same idempotency key"]
bv["D→A: Reservation state unknown<br>[A/S] Preserve the S3 upload<br>Do not abort or guess<br>A→D: Best-effort flag for reconciliation"]
bw["A→C: 202 Initialization pending"]
end

subgraph process_B["B. Request signed URLs and upload parts"]
bx(["B. Request signed URLs and upload parts"]):::e
by{"Loop: Each batch of required parts"}:::d
bz(["Done"]):::c
ca["C→A: POST /uploads/{uploadId}/parts/urls<br>[C] Requested part numbers<br>A→A: Authenticate creator<br>A→D: Load and authorize upload session<br>D→A: Session state and ownership"]
cb{"Result?"}:::d
cc["A→C: 403 Forbidden"]
cd["A→C: Upload session unavailable"]
ce["A→C: Current upload state"]
cf["A→A: Validate requested part range"]
cg["A→C: Short-lived signed PUT URLs"]
ch{"Loop: Each part, possibly in parallel"}:::d
ci(["Done"]):::c
cj["C→S: PUT part with provider-supported checksum"]
ck{"Result?"}:::d
cl["S→C: ETag and checksum result<br>[C] Store part number, opaque ETag,<br>and checksum locally"]
cm["S→C: 403 Expired signature<br>C→A: Request replacement URL"]
cn["A→C: New signed URL"]
co["S→C: Upload error<br>[C] Retry part with backoff"]
cp["[C] Calculate and display<br>browser-side upload progress"]:::n
end

subgraph process_C["C. Resume interrupted upload — independent optional path"]
cq(["C. Resume interrupted upload — independent optional path"]):::e
cr{"Browser closed or connection interrupted"}:::d
cs(["Skip"]):::c
ct["[D] Session remains UPLOADING"]:::n
cu["C→A: GET /uploads/incomplete<br>A→A: Authenticate creator<br>A→D: Find creator's resumable sessions<br>D→A: Incomplete upload sessions"]
cv["A→C: Resume options<br>[C] Creator selects original file again"]
cw["C→A: POST /uploads/{uploadId}/resume<br>[C] Size, lastModified and sampled SHA-256<br>from beginning, middle and end<br>Filename is informational<br>A→D: Load stored fingerprint and session<br>D→A: Fingerprint, key, UploadId, part size<br>A→A: Compare resume fingerprint<br>with the stored fingerprint<br>[A] Fingerprint prevents accidental mismatch<br>It is not an integrity guarantee"]
cx{"Result?"}:::d
cy["A→C: 409 File does not match upload"]
cz{"Loop: Until every ListParts page is read"}:::d
da(["Done"]):::c
db["A→S: ListParts with continuation marker<br>S→A: Part page and next marker"]
dc["A→A: Build completed and missing part lists"]
dd["A→C: Part size, completed parts, missing parts<br>[C] Browser skips completed parts"]
de["C→A: Request URLs for missing parts<br>A→D: Confirm session still UPLOADING<br>D→A: Session active"]
df["A→C: New signed URLs"]
dg{"Loop: Each missing part"}:::d
dh(["Done"]):::c
di["C→S: PUT missing part with<br>provider-supported checksum<br>S→C: Opaque ETag and checksum result"]
end

subgraph process_D["D. Cancel or expire upload — independent terminal paths"]
dj(["D. Cancel or expire upload — independent terminal paths"]):::e
dk["[A/D] Session gate: all intents done, discovery settled, no late targets<br>Serialize on parent; only then terminal and cleanup_pending=false<br>Else pending, cleanup_pending=true; resolve unknown commits on primary"]:::n
dl{"Creator requests cancellation"}:::d
dm(["Skip"]):::c
dn["C→A: DELETE /uploads/{uploadId}<br>A→A: Authenticate creator<br>A→D: Guarded transition to CANCEL_PENDING<br>[D] Set cleanup_pending = true<br>Persist ABORT_MULTIPART intent in the same transaction"]
do{"Result?"}:::d
dp["D→A: Session reserved for cancellation<br>A→S: Abort exact UploadId under confirmed cleanup claim<br>S→A: Abort response<br>A→S: Inspect exact multipart UploadId"]
dq{"Result?"}:::d
dr["S→A: Multipart upload definitively absent<br>A→D: Finish exact intent under cleanup fence;<br>apply session completion gate for ABORTED"]
ds["A→C: Upload cancelled only if ABORTED confirmed;<br>otherwise cancellation accepted"]
dt["S→A: Multipart upload still exists<br>A→D: Keep CANCEL_PENDING<br>and cleanup_pending = true"]
du["A→C: Cancellation accepted"]
dv["S→A: Storage result is inconclusive<br>[A/S] Do not infer absence or delete<br>from an unknown result<br>A→D: Keep CANCEL_PENDING<br>and cleanup_pending = true"]
dw["A→C: Cancellation accepted"]
dx["D→A: Cancellation rejected"]
dy["A→C: 409 Upload can no longer be cancelled"]
dz["D→A: Existing accepted state; preserve terminal target"]
ea["A→C: Return existing result"]
eb["[C] Cancelled flow ends here"]:::n
ec{"Scheduled upload expiration"}:::d
ed(["Skip"]):::c
ee["A→D: Find expired UPLOADING sessions<br>D→A: Expiration candidates"]
ef{"Loop: Each expiration candidate"}:::d
eg(["Done"]):::c
eh["A→D: Guarded transition to EXPIRE_PENDING<br>[D] Set cleanup_pending = true<br>Persist ABORT_MULTIPART intent in the same transaction"]
ei{"Result?"}:::d
ej["D→A: Session reserved for expiration<br>A→S: Abort exact UploadId under confirmed cleanup claim<br>S→A: Abort result<br>A→S: Inspect exact multipart UploadId"]
ek{"Result?"}:::d
el["S→A: Multipart upload definitively absent<br>A→D: Finish exact intent under cleanup fence;<br>apply session completion gate for EXPIRED"]
em["S→A: Multipart upload still exists<br>A→D: Keep EXPIRE_PENDING<br>and cleanup_pending = true"]
en["S→A: Storage result is inconclusive<br>A→D: Keep EXPIRE_PENDING<br>and cleanup_pending = true"]
eo["D→A: Skip candidate"]
end

subgraph process_E["E. Complete, recover, and verify upload"]
ep(["E. Complete, recover, and verify upload"]):::e
eq["C→A: POST /uploads/{uploadId}/complete<br>[C] Ordered part numbers,<br>opaque ETags and part checksums<br>A→A: Authenticate creator and validate manifest syntax<br>A→D: Authorize and claim completion; save manifest/hash for a new generation<br>[D] Guard UPLOADING to COMPLETING, or reclaim expired COMPLETING lease<br>Advance owner version; retain saved generation and admission/repair state<br>Record owner, expiry and reconciliation deadline<br>D→A: State, saved manifest/storage identity,<br>generation, owner version and admission/repair/review state"]
er{"Result?"}:::d
es["A→C: Existing media ID and status"]
et["A→C: Upload cannot be completed"]
eu["A→C: 409 Completion manifest conflict"]
ev["A→C: 202 Completion pending"]
ew["A→D: Keep COMPLETING and durably flag operator review<br>Stop automatic completion submissions, retain objects"]
ex["A→C: 202 Completion pending"]
ey["A→S: Read final object attributes<br>S→A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ez{"Result?"}:::d
fa["A→A: Verify size, media metadata,<br>and provider checksum against saved manifest"]
fb{"Result?"}:::d
fc["[A/S] Previous S3 completion succeeded<br>but database update did not"]:::n
fd["A→D: Recover upload, job, and outbox transaction<br>[D] Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
fe{"Result?"}:::d
ff["D→A: Recovery committed"]
fg["A→C: 202 Media QUEUED"]
fh["D→A: Commit failed or response lost<br>[A/D] Preserve object and reread database outcome<br>Reconciliation retries the idempotent transaction"]
fi["A→C: 503 Retry completion request"]
fj["A→D: Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S: Attempt deletion of positively identified invalid object<br>A→D: Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
fk["A→C: Upload verification failed"]
fl["A→D: Keep COMPLETING and schedule reconciliation"]
fm["A→C: 202 Completion pending"]
fn{"Loop: Until every ListParts page is read or lookup becomes inconclusive or absent"}:::d
fo(["Done"]):::c
fp["A→S: ListParts with continuation marker<br>S→A: VERIFIED_EXISTS page,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
fq{"Result?"}:::d
fr["A→D: Keep COMPLETING and schedule reconciliation"]
fs["A→C: 202 Completion pending"]
ft["A→S: Recheck final object after multipart disappearance<br>S→A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
fu{"Result?"}:::d
fv["A→A: Verify size, metadata and checksum against saved manifest<br>A→D: Recover upload, job, and outbox transaction<br>[D] Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
fw{"Result?"}:::d
fx["A→C: 202 Media QUEUED"]
fy["A→C: 503 Retry completion request"]
fz["A→D: Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S: Attempt deletion of positively identified invalid object<br>A→D: Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
ga["A→C: Upload verification failed"]
gb["A→D: Keep COMPLETING and record unresolved completion outcome<br>An older storage request may still be in flight"]
gc["A→C: 202 Completion pending"]
gd["A→A: Validate part count, order, opaque ETags<br>and checksums against saved manifest"]
ge{"Result?"}:::d
gf["A→D: Close generation admission; record repair pending; read issuer/call history<br>A→S: After proven quiescence: recheck object, then multipart only if object absent<br>A→D: Set UPLOADING only with safe proof; atomically advance generation/fence and release owner"]
gg{"Result?"}:::d
gh["A→C: Missing or invalid parts"]
gi["A→D: Keep COMPLETING and old manifest; reconcile without new calls"]
gj["A→C: 202 Completion pending"]
gk["A→D: Persist call intent for saved generation and exact storage identity<br>Guard owner/version/valid lease, open admission, deadline and no review flag"]
gl{"Result?"}:::d
gm["A→A: Stop without issuing storage completion<br>Reread ownership and call-intent state"]
gn["A→C: 202 Completion pending"]
go["A→S: CompleteMultipartUpload using saved manifest and exact UploadId<br>S→A: Completion response or ambiguous transport outcome<br>A→A: Parse response body, do not trust HTTP status alone<br>Record definitive or ambiguous call outcome<br>A→S: Read final object attributes"]
gp["S→A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
gq{"Result?"}:::d
gr["A→A: Verify size, metadata and provider checksum<br>A→D: Commit upload, job, and outbox<br>[D] Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
gs{"Result?"}:::d
gt["D→A: Transaction committed"]
gu["A→C: 202 Media QUEUED"]
gv["D→A: Commit failed or response lost<br>A→A: Preserve object and reread database outcome"]
gw["A→C: 503 Retry completion request"]
gx["A→D: Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S: Attempt deletion of positively identified invalid object<br>A→D: Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
gy["A→C: Upload verification failed"]
gz["A→D: Keep COMPLETING and schedule reconciliation<br>Do not infer failure from disappearance or timeout"]
ha["A→C: 202 Completion pending"]
hb["A→D: Keep COMPLETING and schedule reconciliation<br>[A/S] Do not inspect multipart state<br>or delete after an unknown object lookup"]
hc["A→C: 202 Completion pending"]
end

subgraph process_F["F. Dispatch processing job through transactional outbox"]
hd(["F. Dispatch processing job through transactional outbox"]):::e
he{"Loop: Each due publishable outbox event"}:::d
hf(["Done"]):::c
hg["O→D: Claim event with dispatcher lease<br>where available_at is at or before database time<br>D→O: Event ID, job ID and payload<br>O→Q: Publish persistent message with mandatory routing<br>[O/Q] Durable exchange and queue<br>Explicit routing key and binding<br>Stable event ID and job ID"]
hh{"Result?"}:::d
hi["Q→O: ACK and routing outcome accepted"]
hj["O→D: Mark event PUBLISHED"]
hk{"Result?"}:::d
hl["[O/D] Event may be published again<br>consumer must be idempotent"]:::n
hm["D→O: Event PUBLISHED"]
hn["Q→O: Returned message<br>O→D: Release lease and schedule retry"]
ho["Q→O: Publication rejected<br>O→D: Release lease and schedule retry"]
hp["Q→O: Publication outcome unknown<br>O→D: Release lease and schedule retry"]
end

subgraph process_G["G. Deliver and claim processing job"]
hq(["G. Deliver and claim processing job"]):::e
hr["Q→W: Deliver processing message<br>[W/Q] One delivery coordinator settles once; renewal only signals cancellation<br>Manual ACK; prefetch equals concurrency; timeout covers admission/attempt/handoff budgets<br>[W/D] Worker fence: job/attempt/version/owner, DB-time valid lease, eligible state<br>Local retries use bounded backoff/jitter and operation/attempt/lease deadlines<br>Only a successful new claim increments the shared G/H/L attempt count<br>[W/D] Required operations stop their stage on error and use H4; never run dependent steps<br>Progress/closure reporting optional; checksum/source metadata and terminal writes required<br>Unknown commits: bounded serialized primary resolution before repeating writes<br>[W/Q] Unresolved recovery: stop work, preserve outputs, individual basic.nack requeue=true multiple=false<br>Sustained DB outage: pause intake; resume after health probes with backoff/jitter<br>Channel loss requeues unacked deliveries; cancellation alone does not<br>W→W: Reserve enforced sandbox capacity; unavailable admission uses unclaimed handoff<br>W→D: If admitted, claim due job below shared attempt limit; create attempt atomically<br>D→W: Confirmed claim/state after bounded resolution, or unresolved"]
hs{"Result?"}:::d
ht["W→W: Do not process; pause intake if DB, capacity or sandbox unavailable<br>W→Q: basic.nack requeue=true multiple=false"]
hu["W→Q: ACK duplicate delivery"]
hv["W→Q: ACK duplicate delivery<br>[W/D] Current owner continues; L1 recovers abandonment after expiry"]
hw["W→Q: ACK obsolete delivery; L1 fences expiry and schedules continuation"]
hx["W→Q: ACK early duplicate, durable due outbox event remains"]
hy["W→D: Commit FAILED and operator review; no new attempt or retry event"]
hz{"Result?"}:::d
ia["W→Q: ACK delivery after durable failure"]
ib["W→Q: basic.nack requeue=true multiple=false"]
ic["[D] Job/attempt/version/owner/expiry/count<br>Resolve uncertain claims without creating another attempt"]:::n
id(["Run both routines concurrently"]):::p
ie(["Joined"]):::p
if["W→W: Start renewal immediately after claim"]
ig{"Loop: Until the processing attempt ends"}:::d
ih(["Done"]):::c
ii["W→D: Renew current job/attempt/version/owner before safe lease deadline"]
ij{"Result?"}:::d
ik["D→W: Lease extended"]
il["W→W: Bounded renewal backoff with jitter; unknown response grants no extension"]
im["W→W: Cancel attempt; reap P and stop new storage work; signal coordinator<br>[W/D] No unauthorized state writes or competing retries; H4 resolves disposition"]
in["W→W: Stop renewal when attempt context ends"]
io["W→D: Optional progress INSPECTING<br>W→S: Read original into capped private staging; verify complete expected bytes<br>S→W: Complete stream or operational failure<br>W→W: Calculate full-source SHA-256 while reading"]
ip["W→D: Persist canonical checksum under worker fence<br>[W/P] P: no network/secrets; non-root, read-only source and quota-backed scratch<br>Enforce CPU/RAM/swap/PIDs/FD/disk/inode/log/wall-time profiles before parsing<br>W stages bytes; P results untrusted; prove P stopped before collection<br>Confirmed budget breach: permanent operational FAILED, safe limit reason, no retry<br>Unknown stop: quarantine slot/workspace; pause intake<br>W→P: Run ffprobe in restricted local-file sandbox<br>P→W: Bounded untrusted JSON; obtain runtime evidence independently<br>W→W: Confirm runtime stop; validate bounded probe schema and media policy<br>[W] Hashing is separate from media inspection<br>Check container, codecs, duration, dimensions, frame rate and audio"]
iq{"Result?"}:::d
ir["W→W: Classify failure for H4; skip dependent processing<br>[W/D] Invalid media requires evidence; tool exit alone is insufficient<br>Downloads, temp disk and execution faults are operational"]
is["W→D: Persist source metadata under worker fence; H starts only after confirmation"]
it{"Result?"}:::d
iu["W→W: Resolve required write in H4; skip H until confirmed"]
end

subgraph process_H["H. Transcode and generate attempt-specific outputs"]
iv(["H. Transcode and generate attempt-specific outputs"]):::e
iw["W→D: Optional progress TRANSCODING<br>W→W: Select output renditions<br>W→P: Transcode video and audio under the enforced profile<br>W→P: Generate HLS master and rendition playlists"]
ix["W→P: Generate poster and thumbnails<br>P→W: Untrusted artifacts/result; runtime must confirm sandbox stopped<br>W→W: Collect only after trusted stop proof; seal safe files; reject paths/links"]
iy{"Result?"}:::d
iz["W→W: Classify failure for H4; skip upload and finalization"]
ja["W→D: Optional progress UPLOADING_OUTPUTS"]
jb{"Loop: Each required rendition or artifact"}:::d
jc(["Done"]):::c
jd["W→S: PUT media/{mediaId}/attempts/{attemptId}/..."]
je{"Result?"}:::d
jf["S→W: Upload successful"]
jg["S→W: Upload error; required output incomplete"]
jh["W→D: Optional progress VERIFYING_OUTPUTS<br>W→S: Verify attempt output inventory<br>S→W: FOUND inventory, CONFIRMED_NOT_FOUND, or UNKNOWN<br>W→W: Validate HLS manifests and references"]
ji{"Result?"}:::d
jj["W→D: Optional progress FINALIZING<br>W→D: Atomically commit active prefix, output metadata and READY under worker fence"]
jk{"Result?"}:::d
jl["D→W: READY committed"]
jm["W→W: Bounded finalization retry using verified outputs; unresolved result uses H4"]
jn["W→W: Stop; preserve outputs; H4 verifies durable continuation"]
jo["W→W: Preserve outputs; H4 resolves transaction on primary before any retry"]
jp["W→W: Classify operational/output failure for H4"]
jq{"Any G/H failure, cancellation or unresolved outcome"}:::d
jr(["Skip"]):::c
js["W→D: H4 resolve transaction/state; apply worker fence and shared attempt limit<br>[W/D] Same-attempt retries do not increment count<br>Unknown outcomes cannot authorize retry events, output deletion or ACK"]
jt{"Result?"}:::d
ju["D→W: READY committed"]
jv["D→W: FAILED with creator-safe media reason"]
jw["D→W: Commit RETRYING, next-attempt time<br>and retry outbox event atomically"]
jx["D→W: FAILED with operational reason and operator review"]
jy["D→W: Durable terminal, owner, due event or L1-recoverable expired attempt"]
jz["W→W: Stop; preserve outputs; pause intake if DB unavailable"]
ka["W→W: End processing context; stop local work and signal renewal to stop<br>W→D: Best-effort attempt-only closure/settlement evidence; missing proof stays UNKNOWN"]
kb["W→W: Coordinator settles once after local work and renewal stop"]
kc{"Result?"}:::d
kd["W→Q: ACK original or obsolete delivery"]
ke["W→Q: Reject without requeue; configured dead-letter route"]
kf["W→Q: basic.nack requeue=true multiple=false"]
end

subgraph process_I["I. Creator status polling runs independently during dispatch and processing"]
kg(["I. Creator status polling runs independently during dispatch and processing"]):::e
kh{"Loop: While media is not READY or FAILED"}:::d
ki(["Done"]):::c
kj["C→A: GET /media/{mediaId}/status<br>A→A: Authenticate creator<br>A→D: Read media and processing state<br>D→A: State, milestone and safe progress"]
kk["A→C: QUEUED, PROCESSING,<br>RETRYING, READY or FAILED"]
kl{"Result?"}:::d
km["A→C: READY with poster and video metadata"]
kn["A→C: FAILED with creator-safe error code"]
end

subgraph process_J["J. Creator reviews and publishes content"]
ko(["J. Creator reviews and publishes content"]):::e
kp{"Creator requests publication"}:::d
kq(["Skip"]):::c
kr["C→A: POST /content/{contentId}/publish<br>A→A: Authenticate creator<br>A→D: Load platform permission and content state<br>D→A: Ownership, role, media and access rules"]
ks{"Result?"}:::d
kt["A→C: 403 Forbidden"]
ku["A→C: 409 Media is not ready"]
kv["A→C: 422 Publication requirements not met"]
kw["A→D: Guarded transition DRAFT to PUBLISHED<br>D→A: Content PUBLISHED"]
kx["A→C: Content published"]
end

subgraph process_K["K. Scheduled upload reconciliation — independent workflow"]
ky(["K. Scheduled upload reconciliation — independent workflow"]):::e
kz["A→D: Select current INITIALIZING/INITIALIZING_RETRYABLE IDs<br>with expired/released leases; not ownership<br>D→A: Candidate upload IDs and expected attempt identities<br>[A/D] Exclude active leases and UPLOADING/later states<br>Abandoned history uses L discovery, never parent recovery"]
la{"Loop: Each expired initialization attempt"}:::d
lb(["Done"]):::c
lc["A→D: Claim expected current eligible ID: DB-time expired/released lease<br>Increment version; assign owner/expiry<br>D→A: Confirmed claim and exact attempt, or rejected/unknown"]
ld{"Result?"}:::d
le["A→A: Skip; reread unknown claims before work"]
lf{"Result?"}:::d
lg["A→S: Inspect exact UploadId<br>S→A: VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
lh{"Result?"}:::d
li["A→D: Recover session and mark UPLOADING<br>[A/D] Init-fenced; rejected/unknown writes require reread"]
lj["A→D: Mark INITIALIZING_RETRYABLE"]
lk["[A/S] Preserve the recoverable state<br>and do not abort"]:::n
ll["A→D: Retain for reconciliation retry"]
lm["A→S: List all multipart pages for the<br>exact attempt-specific object key<br>S→A: VERIFIED_EXISTS list,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
ln{"Result?"}:::d
lo["A→D: Mark INITIALIZING_RETRYABLE"]
lp["[A/S] Do not infer absence<br>or delete anything"]:::n
lq["A→D: Retain for reconciliation retry"]
lr["[A/S] Never choose one and associate it<br>using the object key alone"]:::n
ls["A→D: Under init fence recheck UploadId absent; atomically abandon,<br>set parent retryable and save exact orphan abort intents"]
lt{"Result?"}:::d
lu{"Loop: Each unassociated UploadId"}:::d
lv(["Done"]):::c
lw["A→D: Claim exact orphan cleanup intent and reconfirm abandoned eligibility<br>A→S: Abort exact orphaned UploadId<br>S→A: Abort response<br>A→S: Inspect that exact UploadId"]
lx["S→A: CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
ly["A→D: Finish/retain intents under cleanup lease; never reset parent"]
lz["A→A: No abort; reread claim, identity and intent"]
ma["[A/D] K1/K2 parent writes and lease release require init fence<br>Storage observations alone authorize neither state changes nor aborts"]:::n
mb["A→D: Find stale COMPLETING sessions and review-flagged sessions due for read-only checks<br>D→A: Completion candidates"]
mc{"Loop: Each stale completion"}:::d
md(["Done"]):::c
me["A→D: Claim expired completion lease with DB time; advance owner version<br>Load saved generation, admission/repair state, call history and deadline"]
mf{"Result?"}:::d
mg["A→A: Skip candidate, do not mutate storage"]
mh["A→D: Preserve COMPLETING and flag internal inconsistency for operator review<br>[A/S] Do not submit completion or delete without verification inputs"]
mi["D→A: Owner/version, retained generation/storage identity and admission/repair state<br>A→D: If deadline reached, persist operator-review flag<br>and stop automatic completion submissions<br>A→S: Read final object attributes<br>S→A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
mj{"Result?"}:::d
mk["A→A: Verify size, media metadata and provider checksum against saved manifest"]
ml{"Result?"}:::d
mm["A→D: Recover UPLOADED, job and outbox<br>[D] Fenced transaction, unique job and event<br>Clear review flag only after verified recovery"]
mn["A→D: Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S: Attempt deletion of positively identified invalid object<br>A→D: Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
mo["A→D: Keep COMPLETING and schedule non-destructive recheck"]
mp["A→D: Preserve COMPLETING and objects, retain operator review<br>Schedule only non-destructive storage checks"]
mq["A→S: Inspect exact multipart UploadId and read all part pages<br>S→A: VERIFIED_EXISTS, CONFIRMED_NOT_FOUND, or UNKNOWN"]
mr{"Result?"}:::d
ms["A→A: Validate stored manifest against uploaded parts"]
mt{"Result?"}:::d
mu["A→D: Close generation admission; record repair pending; read issuer/call history<br>A→S: After proven quiescence: recheck object, then multipart only if object absent<br>A→D: Set UPLOADING only with safe proof; atomically advance generation/fence and release owner"]
mv{"Result?"}:::d
mw["D→A: UPLOADING reopened for repair"]
mx["A→D: Keep COMPLETING and old manifest; reconcile without new calls"]
my["A→D: Persist call intent for saved generation and exact storage identity<br>Guard owner/version/valid lease, open admission, deadline and no review flag"]
mz{"Result?"}:::d
na["A→A: Stop without issuing completion, reread guarded intent"]
nb["A→S: CompleteMultipartUpload using saved manifest and exact UploadId<br>S→A: Completion response or ambiguous transport outcome<br>A→A: Parse body and record call outcome, HTTP status alone is insufficient<br>A→S: Read final object attributes"]
nc["S→A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
nd{"Result?"}:::d
ne["A→A: Verify size, metadata and checksum against saved manifest"]
nf["A→D: Recover UPLOADED, job and outbox"]
ng["A→D: Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S: Attempt deletion of positively identified invalid object<br>A→D: Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
nh["A→D: Keep COMPLETING and schedule non-destructive recheck"]
ni["A→S: Recheck final object after multipart disappearance<br>S→A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
nj{"Result?"}:::d
nk["A→A: Verify size, metadata and checksum against saved manifest"]
nl["A→D: Recover UPLOADED, job and outbox"]
nm["A→D: Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S: Attempt deletion of positively identified invalid object<br>A→D: Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
nn["A→D: Preserve COMPLETING and unresolved call intents<br>Do not fail while an earlier request may be in flight"]
no["A→D: Keep COMPLETING and schedule non-destructive recheck"]
np["A→D: Preserve COMPLETING and retry non-destructive object lookup<br>[A/S] Do not inspect multipart state or delete any object"]
nq["[A/D] Recovery commits, reopening and review updates are fenced<br>Failed or uncertain database commits are reread and retried idempotently<br>Missing manifest is an internal inconsistency: flag review and preserve objects"]:::n
end

subgraph process_L["L. Scheduled processing recovery and cleanup — independent workflow"]
nr(["L. Scheduled processing recovery and cleanup — independent workflow"]):::e
ns["A→D: Find expired PROCESSING candidates<br>D→A: Stale processing attempts"]
nt{"Loop: Each stale processing attempt"}:::d
nu(["Done"]):::c
nv["A→D: Recheck PROCESSING, expected expired version and shared limit atomically<br>[D] DB-time expiry; no count increment<br>Resolve unknown commits on primary before repeating transitions"]
nw{"Result?"}:::d
nx["A→D: Fence expired attempt and create retry transaction<br>[D] Atomically mark RETRYING and create one due retry outbox event"]
ny["A→D: Atomically mark FAILED and persist operator-review outcome<br>Create no retry event or attempt<br>[A/Q] Recovery owns no broker delivery and cannot reject one<br>Later duplicate deliveries observe FAILED and are acknowledged"]
nz["A→A: Reread unknown commit; bounded backoff during outage; no uncommitted publication"]
oa["[A/S] Prefix sweeps may run while writes are unresolved; completion needs proof<br>Require abandoned/non-active target, closed writer, settled writes and a later full empty scan<br>Expiry/cancellation/timeout/quiet time cannot establish closure"]:::n
ob["A→D: Find abandoned attempt prefixes<br>D→A: Non-active attempt IDs<br>A→D: Persist deduplicated DELETE_ATTEMPT_PREFIX intents<br>only for fenced, abandoned, non-active outputs"]
oc{"Loop: Each abandoned attempt"}:::d
od(["Done"]):::c
oe["A→D: Claim prefix cleanup intent and reconfirm fenced abandoned eligibility"]
of{"Result?"}:::d
og["A→S: Delete exact prefix objects/versions; inspect each result<br>S→A: Deletion response<br>A→S: Inspect all prefix pages/versions; final scan must follow settlement proof<br>S→A: CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
oh{"Result?"}:::d
oi["A→D: Fenced finish; recheck abandonment, active refs and scan proof"]
oj["A→D: Retain intent; repeat sweeps with backoff; flag prolonged uncertainty"]
ok["A→D: Retain intent for reconciliation without deleting"]
ol["A→D: Claim due typed cleanup intents with a cleanup lease<br>[D] Includes cancellation, expiration, initialization orphans,<br>FAILED original deletions and abandoned output prefixes<br>D→A: Operation, exact target, cleanup identity and lease"]
om{"Loop: Each leased cleanup intent"}:::d
on(["Done"]):::c
oo["A→D: Reconfirm cleanup lease and target eligibility"]
op{"Result?"}:::d
oq["A→D: Preserve intent for reconciliation, do not delete or abort"]
or{"Result?"}:::d
os["A→S: Abort exact provider, bucket, key and UploadId<br>A→S: Inspect that exact multipart UploadId"]
ot["A→S: Delete exact positively identified invalid object and version<br>A→S: Inspect that exact object or version"]
ou["A→S: Delete only abandoned/non-active prefix objects/versions<br>A→S: Full prefix scan; require prior writer-settlement proof to finish"]
ov["S→A: CONFIRMED_NOT_FOUND, VERIFIED_EXISTS, or UNKNOWN"]
ow{"Result?"}:::d
ox["A→D: Finish exact intent under cleanup fence;<br>apply session completion gate<br>[D] Only complete session gate permits ABORTED or EXPIRED<br>Other states stay unchanged; cleanup never republishes media"]
oy["A→D: Retain intent with bounded backoff and last outcome<br>Do not treat timeout or unknown result as deletion"]
oz["A→D: Confirm separate abandoned-ID discovery lease before storage work<br>A→S: List all multipart pages for exact abandoned keys; include late UploadIds<br>S→A: Exact orphan UploadIds, confirmed absence, or UNKNOWN<br>A→D: Discovery-fenced: confirm abandonment, save exact abort intents<br>No parent reset; retain while old creates may finish"]
pa["A→D: Scheduled pending-session recheck, even with no due intents;<br>apply session gate after discovery progress<br>S→S: Lifecycle rule aborts old incomplete multipart uploads<br>[S] Final safety net for orphaned<br>multipart uploads<br>A→D: Archive old published outbox events<br>A→D: Report dead-letter jobs and durable operator-review outcomes<br>[A/S] Database state, S3 objects, processing attempts,<br>outbox events and RabbitMQ messages are reconciled idempotently"]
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
by-->|"Done"|bz
by-->|"Run"|ca
ca-->cb
cb-->|"Session unauthorized"|cc
cb-->|"Session expired, aborted, or failed"|cd
cb-->|"Session not UPLOADING"|ce
cb-->|"Session active"|cf
cf-->cg
cg-->ch
ch-->|"Done"|ci
ch-->|"Run"|cj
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
cz-->|"Done"|da
cz-->|"Run"|db
db-->|"Recheck"|cz
da-->dc
dc-->dd
dd-->de
de-->df
df-->dg
dg-->|"Done"|dh
dg-->|"Run"|di
di-->|"Recheck"|dg
dj-->dk
dj-->dl
dl-->|"No"|dm
dl-->|"Yes"|dn
dn-->do
do-->|"Transition accepted"|dp
dp-->dq
dq-->|"CONFIRMED_NOT_FOUND"|dr
dr-->ds
dq-->|"VERIFIED_EXISTS"|dt
dt-->du
dq-->|"UNKNOWN"|dv
dv-->dw
do-->|"Session is COMPLETING or UPLOADED"|dx
dx-->dy
do-->|"Session already pending or terminal"|dz
dz-->ea
ds-->eb
du-->eb
dw-->eb
dy-->eb
ea-->eb
dj-->ec
ec-->|"No"|ed
ec-->|"Yes"|ee
ee-->ef
ef-->|"Done"|eg
ef-->|"Run"|eh
eh-->ei
ei-->|"Transition accepted"|ej
ej-->ek
ek-->|"CONFIRMED_NOT_FOUND"|el
ek-->|"VERIFIED_EXISTS"|em
ek-->|"UNKNOWN"|en
ei-->|"State changed concurrently"|eo
el-->|"Recheck"|ef
em-->|"Recheck"|ef
en-->|"Recheck"|ef
eo-->|"Recheck"|ef
ep-->eq
eq-->er
er-->|"Upload already UPLOADED or processing"|es
er-->|"Upload ABORTED, EXPIRED, or FAILED"|et
er-->|"Submitted manifest conflicts with active saved manifest"|eu
er-->|"Another completion attempt is active"|ev
er-->|"Review flag set or reconciliation deadline reached"|ew
ew-->ex
er-->|"Completion claim acquired"|ey
ey-->ez
ez-->|"FOUND"|fa
fa-->fb
fb-->|"Verification is VALID"|fc
fc-->fd
fd-->fe
fe-->|"Recovery transaction succeeds"|ff
ff-->fg
fe-->|"Recovery transaction fails"|fh
fh-->fi
fb-->|"Verification is INVALID"|fj
fj-->fk
fb-->|"Verification is UNKNOWN"|fl
fl-->fm
ez-->|"CONFIRMED_NOT_FOUND"|fn
fn-->|"Done"|fo
fn-->|"Run"|fp
fp-->|"Recheck"|fn
fo-->fq
fq-->|"Multipart lookup is UNKNOWN"|fr
fr-->fs
fq-->|"Multipart upload is CONFIRMED_NOT_FOUND"|ft
ft-->fu
fu-->|"Recheck FOUND and verification is VALID"|fv
fv-->fw
fw-->|"Recovery transaction succeeds"|fx
fw-->|"Recovery transaction failed or outcome unknown"|fy
fu-->|"Recheck FOUND and verification is INVALID"|fz
fz-->ga
fu-->|"Recheck absent or lookup or verification UNKNOWN"|gb
gb-->gc
fq-->|"Multipart upload is VERIFIED_EXISTS"|gd
gd-->ge
ge-->|"Parts missing/invalid or repair already pending"|gf
gf-->gg
gg-->|"Reopening committed; proof valid, object absent and multipart live"|gh
gg-->|"Reopen gate not satisfied or database outcome unresolved"|gi
gi-->gj
ge-->|"Parts valid"|gk
gk-->gl
gl-->|"Completion-call guard rejected or database outcome unknown"|gm
gm-->gn
gl-->|"Completion-call intent confirmed"|go
go-->gp
gp-->gq
gq-->|"FOUND and verification is VALID"|gr
gr-->gs
gs-->|"Transaction succeeds"|gt
gt-->gu
gs-->|"Transaction fails after S3 success"|gv
gv-->gw
gq-->|"FOUND and verification is INVALID"|gx
gx-->gy
gq-->|"Object absent or lookup or verification UNKNOWN"|gz
gz-->ha
ez-->|"UNKNOWN"|hb
hb-->hc
hd-->he
he-->|"Done"|hf
he-->|"Run"|hg
hg-->hh
hh-->|"Positive publisher confirm and no mandatory return"|hi
hi-->hj
hj-->hk
hk-->|"Dispatcher crashes before marking published"|hl
hk-->|"Published state saved"|hm
hh-->|"Mandatory return reports unroutable message"|hn
hh-->|"Publisher sends NACK"|ho
hh-->|"Confirm timeout or connection loss"|hp
hl-->|"Recheck"|he
hm-->|"Recheck"|he
hn-->|"Recheck"|he
ho-->|"Recheck"|he
hp-->|"Recheck"|he
hq-->hr
hr-->hs
hs-->|"Admission unavailable or claim unresolved after bounded recovery"|ht
hs-->|"Job already READY or permanently FAILED"|hu
hs-->|"Another worker owns a valid lease"|hv
hs-->|"Confirmed expired PROCESSING attempt recoverable by L1"|hw
hs-->|"Job not due yet"|hx
hs-->|"Attempt limit exhausted before claim"|hy
hy-->hz
hz-->|"Failure commit confirmed after bounded resolution"|ia
hz-->|"Failed or unresolved database outcome"|ib
hs-->|"Job claim acquired"|ic
ic-->id
id-->|"Independent lease-renewal routine"|if
if-->ig
ig-->|"Done"|ih
ig-->|"Run"|ii
ii-->ij
ij-->|"Renewal accepted"|ik
ij-->|"Transient failure within operation, attempt and safe lease budgets"|il
ij-->|"Ownership lost or stop cutoff reached"|im
ik-->|"Recheck"|ig
il-->|"Recheck"|ig
im-->|"Recheck"|ig
ih-->in
in-->ie
id-->|"Fenced processing attempt"|io
io-->ip
ip-->iq
iq-->|"Invalid source or read/inspection/required-write failure"|ir
iq-->|"Source inspection accepted"|is
is-->it
it-->|"Source-metadata commit failed or unresolved"|iu
it-->|"Source-metadata commit confirmed"|iv
iv-->iw
iw-->ix
ix-->iy
iy-->|"Generation, containment or output validation fails, or attempt cancelled"|iz
iy-->|"Generation succeeds; sandbox stopped and outputs accepted"|ja
ja-->jb
jb-->|"Done"|jc
jb-->|"Run"|jd
jd-->je
je-->|"Artifact stored"|jf
je-->|"Storage failure"|jg
jf-->|"Recheck"|jb
jg-->|"Recheck"|jb
jc-->jh
jh-->ji
ji-->|"Inventory FOUND and all required outputs verify"|jj
jj-->jk
jk-->|"READY commit confirmed"|jl
jk-->|"Confirmed rollback and same attempt remains authorized"|jm
jk-->|"Confirmed ownership rejection"|jn
jk-->|"Commit response lost or database error"|jo
ji-->|"Output absent, invalid, or lookup UNKNOWN"|jp
ir-->jq
iu-->jq
iz-->jq
jl-->jq
jm-->jq
jn-->jq
jo-->jq
jp-->jq
jq-->|"No"|jr
jq-->|"Yes"|js
js-->jt
jt-->|"READY confirmed by resolution"|ju
jt-->|"Permanent invalid-media failure committed"|jv
jt-->|"Current retryable failure and retry transaction committed"|jw
jt-->|"Permanent operational failure, budget breach or exhausted limit committed"|jx
jt-->|"Confirmed terminal duplicate or recoverable stale ownership"|jy
jt-->|"Database/ownership outcome remains unresolved after bounded recovery"|jz
ju-->ka
jv-->ka
jw-->ka
jx-->ka
jy-->ka
jz-->ka
jr-->ka
ka-->ie
ka-. "Attempt context ends: stop renewal" .->ih
ie-->kb
kb-->kc
kc-->|"READY, media failure, retry or durable duplicate/continuation confirmed"|kd
kc-->|"Operational FAILED and operator-review commit confirmed"|ke
kc-->|"No confirmed durable disposition"|kf
kg-->kh
kh-->|"Done"|ki
kh-->|"Run"|kj
kj-->kk
kk-->|"Recheck"|kh
ki-->kl
kl-->|"Processing completed"|km
kl-->|"Processing failed"|kn
ko-->kp
kp-->|"No"|kq
kp-->|"Yes"|kr
kr-->ks
ks-->|"Creator lacks publishing permission"|kt
ks-->|"Media is not READY"|ku
ks-->|"Content metadata or access rules invalid"|kv
ks-->|"Publication valid"|kw
kw-->kx
ky-->kz
kz-->la
la-->|"Done"|lb
la-->|"Run"|lc
lc-->ld
ld-->|"Claim rejected or outcome unknown"|le
ld-->|"Recovery claim confirmed"|lf
lf-->|"Database stores an exact UploadId"|lg
lg-->lh
lh-->|"VERIFIED_EXISTS"|li
lh-->|"CONFIRMED_NOT_FOUND"|lj
lh-->|"UNKNOWN"|lk
lk-->ll
lf-->|"Database has no UploadId"|lm
lm-->ln
ln-->|"CONFIRMED_NOT_FOUND"|lo
ln-->|"UNKNOWN"|lp
lp-->lq
ln-->|"VERIFIED_EXISTS with orphan UploadIds"|lr
lr-->ls
ls-->lt
lt-->|"Abandonment and cleanup intents confirmed"|lu
lu-->|"Done"|lv
lu-->|"Run"|lw
lw-->lx
lx-->|"Recheck"|lu
lv-->ly
lt-->|"Guard rejected or database outcome unknown"|lz
le-->|"Recheck"|la
li-->|"Recheck"|la
lj-->|"Recheck"|la
ll-->|"Recheck"|la
lo-->|"Recheck"|la
lq-->|"Recheck"|la
ly-->|"Recheck"|la
lz-->|"Recheck"|la
lb-->ma
ma-->mb
mb-->mc
mc-->|"Done"|md
mc-->|"Run"|me
me-->mf
mf-->|"Another completion owner has a valid lease or claim lost"|mg
mf-->|"Stored completion manifest is missing"|mh
mf-->|"Recovery claim acquired"|mi
mi-->mj
mj-->|"FOUND"|mk
mk-->ml
ml-->|"Verification is VALID"|mm
ml-->|"Verification is INVALID"|mn
ml-->|"Verification is UNKNOWN"|mo
mj-->|"CONFIRMED_NOT_FOUND and operator-review flag set"|mp
mj-->|"CONFIRMED_NOT_FOUND and automatic recovery permitted"|mq
mq-->mr
mr-->|"VERIFIED_EXISTS"|ms
ms-->mt
mt-->|"Parts missing/invalid or repair already pending"|mu
mu-->mv
mv-->|"Reopening committed; proof valid, object absent and multipart live"|mw
mv-->|"Reopen gate not satisfied or database outcome unresolved"|mx
mt-->|"Stored manifest is valid"|my
my-->mz
mz-->|"Completion-call guard rejected or database outcome unknown"|na
mz-->|"Completion-call intent confirmed"|nb
nb-->nc
nc-->nd
nd-->|"FOUND and verification is VALID"|ne
ne-->nf
nd-->|"FOUND and verification is INVALID"|ng
nd-->|"Absent or lookup or verification UNKNOWN"|nh
mr-->|"Multipart upload is CONFIRMED_NOT_FOUND"|ni
ni-->nj
nj-->|"Recheck FOUND and verification is VALID"|nk
nk-->nl
nj-->|"Recheck FOUND and verification is INVALID"|nm
nj-->|"Absent or lookup or verification UNKNOWN"|nn
mr-->|"Multipart lookup is UNKNOWN"|no
mj-->|"Object lookup is UNKNOWN"|np
mm-->nq
mn-->nq
mo-->nq
mp-->nq
mw-->nq
mx-->nq
na-->nq
nf-->nq
ng-->nq
nh-->nq
nl-->nq
nm-->nq
nn-->nq
no-->nq
np-->nq
mg-->|"Recheck"|mc
mh-->|"Recheck"|mc
nq-->|"Recheck"|mc
nr-->ns
ns-->nt
nt-->|"Done"|nu
nt-->|"Run"|nv
nv-->nw
nw-->|"Retries remain under the shared limit"|nx
nw-->|"Attempt limit exhausted"|ny
nw-->|"State/lease changed or recovery outcome unresolved"|nz
nx-->|"Recheck"|nt
ny-->|"Recheck"|nt
nz-->|"Recheck"|nt
nu-->oa
oa-->ob
ob-->oc
oc-->|"Done"|od
oc-->|"Run"|oe
oe-->of
of-->|"Prefix cleanup lease and abandoned eligibility confirmed"|og
og-->oh
oh-->|"Prefix absent in full post-settlement scan; closure proof confirmed"|oi
oh-->|"Objects remain, storage UNKNOWN or writer settlement unproven"|oj
of-->|"Prefix lease lost or eligibility unknown"|ok
oi-->|"Recheck"|oc
oj-->|"Recheck"|oc
ok-->|"Recheck"|oc
od-->ol
ol-->om
om-->|"Done"|on
om-->|"Run"|oo
oo-->op
op-->|"Target is active, ownership changed, or eligibility unknown"|oq
op-->|"Cleanup target eligible"|or
or-->|"Operation is ABORT_MULTIPART"|os
or-->|"Operation is DELETE_OBJECT"|ot
or-->|"Operation is DELETE_ATTEMPT_PREFIX"|ou
os-->ov
ot-->ov
ou-->ov
ov-->ow
ow-->|"CONFIRMED_NOT_FOUND and prefix post-settlement scan proven when applicable"|ox
ow-->|"Storage unresolved or prefix settlement proof missing"|oy
oq-->|"Recheck"|om
ox-->|"Recheck"|om
oy-->|"Recheck"|om
on-->oz
oz-->pa
pb-. "New upload" .->ai
pb-. "Interrupted upload selected" .->cq
pb-. "Creator requests cancellation" .->dj
pb-. "Creator submits completion" .->ep
pb-. "Creator views media progress" .->kg
pb-. "Creator requests publication" .->ko
pc-. "Scheduled expiration" .->dj
pc-. "Due work" .->hd
pc-. "Due work" .->ky
pc-. "Due work" .->nr
bh-. "New UPLOADING session" .->bx
bn-. "New UPLOADING session" .->bx
bb-. "Creator retries same key" .->ai
bu-. "Creator retries same key" .->ai
fg-. "Outbox event becomes due" .->hd
fx-. "Outbox event becomes due" .->hd
gu-. "Outbox event becomes due" .->hd
gh-. "Creator supplies missing parts" .->bx
fi-. "Client retries completion" .->ep
fy-. "Client retries completion" .->ep
gw-. "Client retries completion" .->ep
hi-. "Accepted message delivered asynchronously" .->hq
jw-. "Retry outbox event becomes due" .->hd
jl-. "Creator reviews and chooses publication" .->ko
ju-. "Creator reviews and chooses publication" .->ko
li-. "Creator continues upload" .->bx
mw-. "Confirmed reopening permits creator repair" .->bx
mm-. "Recovered outbox event becomes due" .->hd
nf-. "Recovered outbox event becomes due" .->hd
nl-. "Recovered outbox event becomes due" .->hd
nx-. "Retry outbox event becomes due" .->hd
du-. "Scheduled pending-abort cleanup" .->nr
dw-. "Scheduled pending-abort cleanup" .->nr
ds-. "If session cleanup remains pending" .->nr
bz-. "All required parts uploaded and creator completes" .->ep
dh-. "All required parts uploaded and creator completes" .->ep
```

## Rebuild or verify

Run `node video-upload-lifecycle/scripts/build-master-flowchart.mjs` from the repository root to regenerate this chart and its coverage report. Add `--check` to verify both files without changing them. The generator rejects unrecognized syntax, undefined participants, unmatched control blocks, missing process letters, missing handoff targets, or uncovered source statements.
