# Complete master video upload flowchart

[Overview and process index](README.md) · [Original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md) · [Source coverage](MASTER_FLOWCHART_COVERAGE.md)

MinIO is the intended storage provider, using its S3-compatible API. Distribution, versions and deployment remain deferred; this provider choice does not resolve the [four open follow-up findings](README.md#open-follow-up-audit) or establish verified MinIO behavior.

Follow-up finding 1 has an [exact part-size control](b-upload-parts.md#enforced-part-size-contract) specified; real MinIO/SDK qualification remains pending. New admission/initialization and part permissions fail closed until qualified. Finding 2 has an [atomic quota contract](a-initialize-upload.md#platform-quota-contract) specified; implementation and database acceptance tests are pending. Findings 3–4 remain open.

G's quota deferral commits an independent future outbox event; F's existing due-event schedule dispatches it later. It does not claim a processing attempt or increment the count while waiting for quota.

One Mermaid flowchart contains every message, note, branch, loop, optional path, and parallel routine from the original sequence diagram. Actions use sender→receiver prefixes; a single actor prefix denotes a self-message. Notes use bracketed actor codes, including inside ordered nodes. The actor legend gives their full names and separates trusted coordinator W from isolated tools P. A–L are visual groups; H remains within G's concurrent processing attempt through the control-flow edges.

Solid arrows follow the original local control flow. Dotted arrows identify independent triggers, state-dependent handoffs, or cancellation signals. A response ends its request, not the entire lifecycle. Generated control labels use ?, Run, Done, Skip and Joined; the question-mark outcome nodes retain every source condition on their branch edges. Loop nodes display their source condition directly; a Done edge applies only when that condition is satisfied, never as a shortcut around outstanding work. D's cancellation and scheduled expiration have separate entry paths. Status polling, dispatch, reconciliation, and cleanup run independently. Notes supply context rather than additional executable operations.

The four earlier review resolutions cover saved-manifest completion recovery, storage rechecks and operator review, a shared attempt limit, and durable typed cleanup. See the [resolutions](README.md#review-concerns-and-resolutions). The later audit adds [initialization fencing](README.md#initialization-ownership-and-history), combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy), finding 4's [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract), finding 5's [completion-repair gate](README.md#completion-repair-and-manifest-generations), finding 6's [isolated media execution contract](README.md#isolated-media-execution-contract), finding 7's [session cleanup completion contract](README.md#session-cleanup-completion-contract), and finding 8's [draft/media association contract](README.md#draft-and-media-association-contract). All eight original findings are addressed at the specification level; implementation and runtime validation remain. The upload pipeline is not implemented yet.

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
aa["[A/S]Storage lookups return FOUND or VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN<br>UNKNOWN never proves absence or authorizes deletion"]:::n
ab["[A/D]Completion writes require owner/version, DB-time unexpired lease and eligible state<br>Reclaim only expired leases; fencing cannot cancel issued storage requests"]:::n
ac["[A/D]Immutable manifest generation: ordered parts/ETags/checksums, admitted S/P and metadata,<br>provider/bucket/key/UploadId; reclaim advances ownership version only<br>Call history covers every issuer/version and SDK send; repair closes admission<br>Reopen needs closed issuers, non-successful settled calls and fresh absent object/live multipart<br>Unknown stays COMPLETING; retain old generations and proof"]:::n
ad["[A/S]Cleanup intents are durable and deduplicated by operation and exact target<br>ABORT_MULTIPART uses provider, bucket, key and UploadId<br>DELETE_OBJECT uses provider, bucket, key and object version when applicable<br>DELETE_ATTEMPT_PREFIX uses provider, bucket, prefix and attempt identity"]:::n
ae["[A/D]Persist cleanup intent atomically with the associated state change before deletion or abort<br>If commit outcome is unknown, reread the intent before storage mutation<br>Lease cleanup work and retain unresolved targets with backoff until confirmed absent<br>Quota: platform-first ledger/state; capture S/outputs; proof-only release"]:::n
af["[A/D]Parent: current init ID/version/owner/expiry<br>History: immutable ID/provider/bucket/key; observed UploadIds"]:::n
ag["[A/D]Init fence: current ID/version/owner, DB-time valid lease, eligible state<br>Retry atomically abandons old ID, creates new ID/key, switches parent and advances ownership<br>Abandonment is irreversible"]:::n
ah["[A/S]Selection is not ownership; no transaction spans storage calls<br>History cannot promote/reset parent<br>Init abort needs durable abandonment and exact-target intent"]:::n
pd(["Creator actions<br>Start/resume/cancel/complete/poll/publish"]):::e
pe(["Schedules<br>Dispatch/upload reconciliation/processing recovery"]):::e
pf["Creator Studio uploads video.<br>Browser sends parts directly to private MinIO (S3 API).<br>API: authorization/upload state/jobs/recovery.<br>Separate entitlement/HLS playback lifecycle."]:::n
pg["C = Creator Browser<br>A = Backend API<br>D = PostgreSQL<br>S = MinIO (S3 API)<br>O = Outbox Dispatcher<br>Q = RabbitMQ<br>W = Trusted Worker Coordinator<br>P = Isolated Media Tools"]:::n
ph["Opaque multipart ETags.<br>Worker SHA-256: canonical full-object integrity.<br>ffprobe: media structure.<br>Lifecycle reaches publication; recovery intended for incomplete states."]:::n
pi["Status: Proposed architecture. This describes the intended end-to-end lifecycle and is not implemented yet."]:::n
pj["the MinIO-supported multipart checksum algorithm and capabilities;"]:::n
pk["the byte ranges and sample size used by the browser resume fingerprint;"]:::n
pl["lease durations, renewal intervals and reconciliation windows based on measured processing times;"]:::n
pm["one maximum total processing-attempt count and retry backoff policy;"]:::n
pn["cleanup retry schedules and the internal operator-review reporting destination; and"]:::n
po["RabbitMQ exchange, queue, and routing-key names."]:::n
end

subgraph process_A["A. Initialize upload"]
ai(["A. Initialize upload"]):::e
aj["C→A:POST /platforms/{platformId}/content; idempotency key<br>A→D:Authorized idempotent VIDEO DRAFT creation/replay<br>D→A:Content ID/state/version or error"]
ak["A→C:Draft identity; stop if not editable<br>[A/D]Draft edits require current version; detachment/deletion retain media<br>Workers never restore links or publish"]
al["C→A:POST /platforms/{platformId}/uploads<br>[C]Filename, size, type, resume fingerprint inputs,<br>contentId, expectedContentVersion, upload idempotency key<br>A:Authenticate creator session<br>A→D:Load platform ownership and permissions<br>D→A:Owner or permitted operator"]
am{"?"}:::d
an["A→C:401 or 403"]
ao["A:Validate file/size; qualify new admission/init and new-only quota"]
ap{"?"}:::d
aq["A→C:413/422 invalid input; 503 unqualified, no new upload"]
ar["A:Hash initialization request<br>A→D:Quota-first reserve/load; new: VIDEO DRAFT/version;<br>replay never restores links<br>[D]Unique platform ID<br>+ idempotency key<br>+ request hash"]
as{"?"}:::d
at["D→A:Request/hash, permission, draft or version conflict"]
au["A→C:409 conflict, 404 missing draft or 403 denied"]
av["D→A:Existing upload and current state"]
aw["A→C:Existing session or terminal result"]
ax["D→A:Initialization already in progress"]
ay["A→C:202 Initialization pending"]
az["D→A:Reserved media ID and upload ID,<br>initialization transaction still open<br>A:Generate unique initialization attempt ID<br>A:Build attempt-specific private object key<br>[A]originals/{platformId}/{mediaId}/<br>{initializationAttemptId}/source<br>A→D:Commit: abandon old ID, create/switch ID/key,<br>advance init version, assign lease;<br>new: hold S+O with media/upload, S/P, required PRIMARY, next content version"]
ba["D→A:Committed attempt ID/key, init version, owner and expiry<br>[A/D]A retry uses the same idempotency key<br>but creates a new attempt ID and object key<br>[A/D]Close transactions before replies/storage<br>Unknown commit: reread; no storage without confirmed claim<br>A→S:CreateMultipartUpload<br>[A]Attempt-specific object key<br>and configured checksum algorithm"]
bb{"?"}:::d
bc["S→A:Retryable or ambiguous result<br>A→D:Preserve attempt; init-fenced INITIALIZING_RETRYABLE and lease release"]
bd["A→C:Retry with the same idempotency key"]
be["S→A:Non-retryable initialization error<br>A→D:Init-fenced initialization FAILED"]
bf["A→C:Terminal initialization failure"]
bg["S→A:Exact S3 UploadId<br>A→D:Atomically save exact attempt/UploadId and init-fenced UPLOADING"]
bh{"?"}:::d
bi["D→A:Session UPLOADING"]
bj["A→C:Upload/media IDs, reserved content version, part size/expiry"]
bk["A→D:Save late UploadId in history<br>If abandoned, save exact ABORT_MULTIPART intent<br>[A/S]No abort of active attempts; no parent reset<br>Unknown save: reconcile"]
bl["A→C:202 Initialization pending"]
bm["D→A:Commit outcome unknown<br>A→D:Serialized primary reread: resolve prior save before abandonment"]
bn{"?"}:::d
bo["D→A:Session UPLOADING"]
bp["A→C:Upload/media IDs, reserved content version, part size/expiry"]
bq["A→D:Save history; cleanup only if abandoned<br>No parent overwrite/active-attempt abort"]
br["A→C:202 Initialization pending"]
bs["D→A:Attempt has no UploadId<br>A→D:Atomically abandon under init fence, set parent retryable,<br>persist exact ABORT_MULTIPART intent<br>A→S:Abort this exact UploadId"]
bt{"?"}:::d
bu["S→A:Multipart upload absent<br>A→D:Finish confirmed cleanup intent; never reset parent"]
bv["S→A:Cleanup unresolved<br>A→D:Retain historical cleanup pending; never reset parent"]
bw["A→C:Retry with the same idempotency key"]
bx["D→A:Reservation state unknown<br>[A/S]Preserve the S3 upload<br>Do not abort or guess<br>A→D:Best-effort flag for reconciliation"]
by["A→C:202 Initialization pending"]
end

subgraph process_B["B. Request signed URLs and upload parts"]
bz(["B. Request signed URLs and upload parts"]):::e
ca{"Each batch of required parts"}:::d
cb(["Done"]):::c
cc["C→A:POST /uploads/{uploadId}/parts/urls<br>[C]Requested part numbers<br>A:Authenticate creator<br>A→D:Load and authorize upload session<br>D→A:Session state and ownership"]
cd{"?"}:::d
ce["A→C:403 Forbidden"]
cf["A→C:Upload session unavailable"]
cg["A→C:Current state or 503; no part URL"]
ch["A:Validate part range; derive exact bytes"]
ci["A→C:Size-bound URLs/expectedBytes/headers; invalid range: 400"]
cj{"Each part, possibly in parallel"}:::d
ck(["Done"]):::c
cl["C→S:PUT exact bytes/checksum"]
cm{"?"}:::d
cn["S→C:ETag and checksum result<br>[C]Store part number, opaque ETag,<br>and checksum locally"]
co["S→C:Permission expired<br>C→A:Request replacement URL"]
cp["A→C:Same-size B1 URL"]
cq["S→C:Upload error<br>[C]Transient: retry with backoff<br>Size/validation: stop unchanged retries"]
cr["[C]Calculate and display<br>browser-side upload progress"]:::n
end

subgraph process_C["C. Resume interrupted upload — independent optional path"]
cs(["C. Resume interrupted upload — independent optional path"]):::e
ct{"Browser closed or connection interrupted"}:::d
cu(["Skip"]):::c
cv["[D]Session remains UPLOADING"]:::n
cw["C→A:GET /uploads/incomplete<br>A:Authenticate creator<br>A→D:Find creator's resumable sessions<br>D→A:Incomplete upload sessions"]
cx["A→C:Resume options<br>[C]Creator selects original file again"]
cy["C→A:POST /uploads/{uploadId}/resume<br>[C]Size, lastModified and sampled SHA-256<br>from beginning, middle and end<br>Filename is informational<br>A→D:Load stored fingerprint and session<br>D→A:Fingerprint, key, UploadId, part size<br>A:Compare resume fingerprint<br>with the stored fingerprint<br>[A]Fingerprint prevents accidental mismatch<br>It is not an integrity guarantee"]
cz{"?"}:::d
da["A→C:409 File does not match upload"]
db{"Until every ListParts page is read"}:::d
dc(["Done"]):::c
dd["A→S:ListParts with continuation marker<br>S→A:Part page and next marker"]
de["A:Verify stored sizes; build completed/missing parts"]
df["A→C:Part size, completed parts, missing parts<br>[C]Browser skips completed parts"]
dg["C→A:Request URLs for missing parts<br>A→D:Check B1 state/qualification/bytes<br>D→A:Session active"]
dh["A→C:Same-size B1 URLs"]
di{"Each missing part"}:::d
dj(["Done"]):::c
dk["C→S:PUT exact bytes/checksum<br>S→C:Opaque ETag and checksum result"]
end

subgraph process_D["D. Cancel or expire upload — independent terminal paths"]
dl(["D. Cancel or expire upload — independent terminal paths"]):::e
dm["[A/D]Session gate: all intents done, discovery settled, no late targets<br>Serialize on parent; only then terminal and cleanup_pending=false<br>Else pending, cleanup_pending=true; resolve unknown commits on primary"]:::n
dn{"Creator requests cancellation"}:::d
do(["Skip"]):::c
dp["C→A:DELETE /uploads/{uploadId}<br>A:Authenticate creator<br>A→D:Guarded transition to CANCEL_PENDING<br>[D]Set cleanup_pending = true<br>Persist ABORT_MULTIPART intent in the same transaction"]
dq{"?"}:::d
dr["D→A:Session reserved for cancellation<br>A→S:Abort exact UploadId under confirmed cleanup claim<br>S→A:Abort response<br>A→S:Inspect exact multipart UploadId"]
ds{"?"}:::d
dt["S→A:Multipart upload definitively absent<br>A→D:Quota-first intent/session gate for ABORTED; proof-only credit"]
du["A→C:Upload cancelled only if ABORTED confirmed;<br>otherwise cancellation accepted"]
dv["S→A:Multipart upload still exists<br>A→D:Keep CANCEL_PENDING<br>and cleanup_pending = true"]
dw["A→C:Cancellation accepted"]
dx["S→A:Storage result is inconclusive<br>[A/S]Do not infer absence or delete<br>from an unknown result<br>A→D:Keep CANCEL_PENDING<br>and cleanup_pending = true"]
dy["A→C:Cancellation accepted"]
dz["D→A:Cancellation rejected"]
ea["A→C:409 Upload can no longer be cancelled"]
eb["D→A:Existing accepted state; preserve terminal target"]
ec["A→C:Return existing result"]
ed["[C]Cancelled flow ends here"]:::n
ee{"Scheduled upload expiration"}:::d
ef(["Skip"]):::c
eg["A→D:Find expired UPLOADING sessions<br>D→A:Expiration candidates"]
eh{"Each expiration candidate"}:::d
ei(["Done"]):::c
ej["A→D:Guarded transition to EXPIRE_PENDING<br>[D]Set cleanup_pending = true<br>Persist ABORT_MULTIPART intent in the same transaction"]
ek{"?"}:::d
el["D→A:Session reserved for expiration<br>A→S:Abort exact UploadId under confirmed cleanup claim<br>S→A:Abort result<br>A→S:Inspect exact multipart UploadId"]
em{"?"}:::d
en["S→A:Multipart upload definitively absent<br>A→D:Quota-first intent/session gate for EXPIRED; proof-only credit"]
eo["S→A:Multipart upload still exists<br>A→D:Keep EXPIRE_PENDING<br>and cleanup_pending = true"]
ep["S→A:Storage result is inconclusive<br>A→D:Keep EXPIRE_PENDING<br>and cleanup_pending = true"]
eq["D→A:Skip candidate"]
end

subgraph process_E["E. Complete, recover, and verify upload"]
er(["E. Complete, recover, and verify upload"]):::e
es["C→A:POST /uploads/{uploadId}/complete<br>[C]Ordered part numbers,<br>opaque ETags and part checksums<br>A:Authenticate creator and validate manifest syntax<br>A→D:Authorize and claim completion; save manifest/hash for a new generation<br>[D]Guard UPLOADING to COMPLETING, or reclaim expired COMPLETING lease<br>Advance owner version; retain saved generation and admission/repair state<br>Record owner, expiry and reconciliation deadline<br>D→A:State, saved manifest/storage identity,<br>generation, owner version and admission/repair/review state"]
et{"?"}:::d
eu["A→C:Existing media ID and status"]
ev["A→C:Upload cannot be completed"]
ew["A→C:409 Completion manifest conflict"]
ex["A→C:202 Completion pending"]
ey["A→D:Keep COMPLETING and durably flag operator review<br>Stop automatic completion submissions, retain objects"]
ez["A→C:202 Completion pending"]
fa["A→S:Read final object attributes<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
fb{"?"}:::d
fc["A:Verify size, media metadata,<br>and provider checksum against saved manifest"]
fd{"?"}:::d
fe["[A/S]Previous S3 completion succeeded<br>but database update did not"]:::n
ff["A→D:Capture S; recover upload/job/outbox<br>[D]Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
fg{"?"}:::d
fh["D→A:Recovery committed"]
fi["A→C:202 Media QUEUED"]
fj["D→A:Commit failed or response lost<br>[A/D]Preserve object and reread database outcome<br>Reconciliation retries the idempotent transaction"]
fk["A→C:503 Retry completion request"]
fl["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
fm["A→C:Upload verification failed"]
fn["A→D:Keep COMPLETING and schedule reconciliation"]
fo["A→C:202 Completion pending"]
fp{"Until every ListParts page is read or lookup becomes inconclusive or absent"}:::d
fq(["Done"]):::c
fr["A→S:ListParts with continuation marker<br>S→A:VERIFIED_EXISTS page,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
fs{"?"}:::d
ft["A→D:Keep COMPLETING and schedule reconciliation"]
fu["A→C:202 Completion pending"]
fv["A→S:Recheck final object after multipart disappearance<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
fw{"?"}:::d
fx["A:Verify size, metadata and checksum against saved manifest<br>A→D:Capture S; recover upload/job/outbox<br>[D]Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
fy{"?"}:::d
fz["A→C:202 Media QUEUED"]
ga["A→C:503 Retry completion request"]
gb["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
gc["A→C:Upload verification failed"]
gd["A→D:Keep COMPLETING and record unresolved completion outcome<br>An older storage request may still be in flight"]
ge["A→C:202 Completion pending"]
gf["A:Validate part count/order, exact sizes/total S,<br>ETags/checksums against plan/manifest"]
gg{"?"}:::d
gh["A→D:Close generation admission; record repair pending; read issuer/call history<br>A→S:After proven quiescence: recheck object, then multipart only if object absent<br>A→D:Set UPLOADING only with safe proof; atomically advance generation/fence and release owner"]
gi{"?"}:::d
gj["A→C:Missing or invalid parts"]
gk["A→D:Keep COMPLETING and old manifest; reconcile without new calls"]
gl["A→C:202 Completion pending"]
gm["A→D:Persist call intent for saved generation and exact storage identity<br>Guard owner/version/valid lease, open admission, deadline and no review flag"]
gn{"?"}:::d
go["A:Stop without issuing storage completion<br>Reread ownership and call-intent state"]
gp["A→C:202 Completion pending"]
gq["A→S:CompleteMultipartUpload using saved manifest and exact UploadId<br>S→A:Completion response or ambiguous transport outcome<br>A:Parse response body, do not trust HTTP status alone<br>Record definitive or ambiguous call outcome<br>A→S:Read final object attributes"]
gr["S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
gs{"?"}:::d
gt["A:Verify size, metadata and provider checksum<br>A→D:Capture S; commit upload/job/outbox<br>[D]Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
gu{"?"}:::d
gv["D→A:Transaction committed"]
gw["A→C:202 Media QUEUED"]
gx["D→A:Commit failed or response lost<br>A:Preserve object and reread database outcome"]
gy["A→C:503 Retry completion request"]
gz["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
ha["A→C:Upload verification failed"]
hb["A→D:Keep COMPLETING and schedule reconciliation<br>Do not infer failure from disappearance or timeout"]
hc["A→C:202 Completion pending"]
hd["A→D:Keep COMPLETING and schedule reconciliation<br>[A/S]Do not inspect multipart state<br>or delete after an unknown object lookup"]
he["A→C:202 Completion pending"]
end

subgraph process_F["F. Dispatch processing job through transactional outbox"]
hf(["F. Dispatch processing job through transactional outbox"]):::e
hg{"Each due publishable outbox event"}:::d
hh(["Done"]):::c
hi["O→D:Claim event with dispatcher lease<br>where available_at is at or before database time<br>D→O:Event ID, job ID and payload<br>O→Q:Publish persistent message with mandatory routing<br>[O/Q]Durable exchange and queue<br>Explicit routing key and binding<br>Stable event ID and job ID"]
hj{"?"}:::d
hk["Q→O:ACK and routing outcome accepted"]
hl["O→D:Mark event PUBLISHED"]
hm{"?"}:::d
hn["[O/D]Event may be published again<br>consumer must be idempotent"]:::n
ho["D→O:Event PUBLISHED"]
hp["Q→O:Returned message<br>O→D:Release lease and schedule retry"]
hq["Q→O:Publication rejected<br>O→D:Release lease and schedule retry"]
hr["Q→O:Publication outcome unknown<br>O→D:Release lease and schedule retry"]
end

subgraph process_G["G. Deliver and claim processing job"]
hs(["G. Deliver and claim processing job"]):::e
ht["Q→W:Deliver processing message<br>[W/Q]One delivery coordinator settles once; renewal only signals cancellation<br>Manual ACK; prefetch equals concurrency; timeout covers admission/attempt/handoff budgets<br>[W/D]Worker fence: job/attempt/version/owner, DB-time valid lease, eligible state<br>Local retries use bounded backoff/jitter and operation/attempt/lease deadlines<br>Only a successful new claim increments the shared G/H/L attempt count<br>[W/D]Required operations stop their stage on error and use H4; never run dependent steps<br>Progress/closure reporting optional; checksum/source metadata and terminal writes required<br>Unknown commits: bounded serialized primary resolution before repeating writes<br>[W/Q]Unresolved recovery: stop work, preserve outputs, individual basic.nack requeue=true multiple=false<br>Sustained DB outage: pause intake; resume after health probes with backoff/jitter<br>Channel loss requeues unacked deliveries; cancellation alone does not<br>W:Reserve enforced sandbox capacity; unavailable admission uses unclaimed handoff<br>W→D:Quota-first claim with output hold;<br>or defer via one due event, no new attempt<br>D→W:Confirmed claim/state after bounded resolution, or unresolved"]
hu{"?"}:::d
hv["W:Do not process; pause intake if DB, capacity or sandbox unavailable<br>W→Q:basic.nack requeue=true multiple=false"]
hw["W→Q:ACK duplicate delivery"]
hx["W→Q:ACK duplicate delivery<br>[W/D]Current owner continues; L1 recovers abandonment after expiry"]
hy["W→Q:ACK obsolete delivery; L1 fences expiry and schedules continuation"]
hz["W→Q:ACK only with independent due outbox event"]
ia["W→D:Commit FAILED and operator review; no new attempt or retry event"]
ib{"?"}:::d
ic["W→Q:ACK delivery after durable failure"]
id["W→Q:basic.nack requeue=true multiple=false"]
ie["[D]Job/attempt/version/owner/expiry/count<br>Resolve uncertain claims without creating another attempt"]:::n
if(["Run both routines concurrently"]):::p
ig(["Joined"]):::p
ih["W:Start renewal immediately after claim"]
ii{"Until the processing attempt ends"}:::d
ij(["Done"]):::c
ik["W→D:Renew current job/attempt/version/owner before safe lease deadline"]
il{"?"}:::d
im["D→W:Lease extended"]
in["W:Bounded renewal backoff with jitter; unknown response grants no extension"]
io["W:Cancel attempt; reap P and stop new storage work; signal coordinator<br>[W/D]No unauthorized state writes or competing retries; H4 resolves disposition"]
ip["W:Stop renewal when attempt context ends"]
iq["W→D:Optional progress INSPECTING<br>W→S:Read original into capped private staging; verify complete expected bytes<br>S→W:Complete stream or operational failure<br>W:Calculate full-source SHA-256 while reading"]
ir["W→D:Persist canonical checksum under worker fence<br>[W/P]P: no network/secrets; non-root, read-only source and quota-backed scratch<br>Enforce CPU/RAM/swap/PIDs/FD/disk/inode/log/wall-time profiles before parsing<br>W stages bytes; P results untrusted; prove P stopped before collection<br>Confirmed budget breach: permanent operational FAILED, safe limit reason, no retry<br>Unknown stop: quarantine slot/workspace; pause intake<br>W→P:Run ffprobe in restricted local-file sandbox<br>P→W:Bounded untrusted JSON; obtain runtime evidence independently<br>W:Confirm runtime stop; validate bounded probe schema and media policy<br>[W]Hashing is separate from media inspection<br>Check container, codecs, duration, dimensions, frame rate and audio"]
is{"?"}:::d
it["W:Classify failure for H4; skip dependent processing<br>[W/D]Invalid media requires evidence; tool exit alone is insufficient<br>Downloads, temp disk and execution faults are operational"]
iu["W→D:Persist source metadata under worker fence; H starts only after confirmation"]
iv{"?"}:::d
iw["W:Resolve required write in H4; skip H until confirmed"]
end

subgraph process_H["H. Transcode and generate attempt-specific outputs"]
ix(["H. Transcode and generate attempt-specific outputs"]):::e
iy["W→D:Optional progress TRANSCODING<br>W:Select output renditions<br>W→P:Transcode video and audio under the enforced profile<br>W→P:Generate HLS master and rendition playlists"]
iz["W→P:Generate poster and thumbnails<br>P→W:Untrusted artifacts/result; runtime must confirm sandbox stopped<br>W:Collect only after trusted stop proof; seal safe files; reject paths/links"]
ja{"?"}:::d
jb["W:Classify failure for H4; skip upload and finalization"]
jc["W→D:Optional progress UPLOADING_OUTPUTS<br>W→D:Cover target/version/retry footprint before writes; quota failure uses H4"]
jd{"Each required rendition or artifact"}:::d
je(["Done"]):::c
jf["W→S:PUT media/{mediaId}/attempts/{attemptId}/..."]
jg{"?"}:::d
jh["S→W:Upload successful"]
ji["S→W:Upload error; required output incomplete"]
jj["W→D:Optional progress VERIFYING_OUTPUTS<br>W→S:Verify attempt output inventory<br>S→W:FOUND inventory, CONFIRMED_NOT_FOUND, or UNKNOWN<br>W:Validate HLS manifests and references"]
jk{"?"}:::d
jl["W→D:Optional progress FINALIZING<br>W→D:Quota-first capture output bytes with READY/active prefix/metadata under worker fence"]
jm{"?"}:::d
jn["D→W:READY committed"]
jo["W:Bounded finalization retry using verified outputs; unresolved result uses H4"]
jp["W:Stop; preserve outputs; H4 verifies durable continuation"]
jq["W:Preserve outputs; H4 resolves transaction on primary before any retry"]
jr["W:Classify operational/output failure for H4"]
js{"Any G/H failure, cancellation or unresolved outcome"}:::d
jt(["Skip"]):::c
ju["W→D:H4 resolve transaction/state; apply worker fence and shared attempt limit<br>[W/D]Same-attempt retries do not increment count<br>Unknown outcomes cannot authorize retry events, output deletion or ACK"]
jv{"?"}:::d
jw["D→W:READY committed"]
jx["D→W:FAILED with creator-safe media reason"]
jy["D→W:Commit RETRYING, next-attempt time<br>and retry outbox event atomically"]
jz["D→W:FAILED with operational reason and operator review"]
ka["D→W:Durable terminal, owner, due event or L1-recoverable expired attempt"]
kb["W:Stop; preserve outputs; pause intake if DB unavailable"]
kc["W:End processing context; stop local work and signal renewal to stop<br>W→D:Best-effort attempt-only closure/settlement evidence; missing proof stays UNKNOWN"]
kd["W:Coordinator settles once after local work and renewal stop"]
ke{"?"}:::d
kf["W→Q:ACK original or obsolete delivery"]
kg["W→Q:Reject without requeue; configured dead-letter route"]
kh["W→Q:basic.nack requeue=true multiple=false"]
end

subgraph process_I["I. Creator status polling runs independently during dispatch and processing"]
ki(["I. Creator status polling runs independently during dispatch and processing"]):::e
kj{"While media is not READY or FAILED"}:::d
kk(["Done"]):::c
kl["C→A:GET /media/{mediaId}/status<br>A:Authenticate creator<br>A→D:Read media and processing state<br>D→A:State, milestone and safe progress"]
km["A→C:QUEUED, PROCESSING,<br>RETRYING, READY or FAILED"]
kn{"?"}:::d
ko["A→C:READY with poster and video metadata"]
kp["A→C:FAILED with creator-safe error code"]
end

subgraph process_J["J. Creator reviews and publishes content"]
kq(["J. Creator reviews and publishes content"]):::e
kr{"Creator requests publication"}:::d
ks(["Skip"]):::c
kt["C→A:POST /content/{contentId}/publish; expectedContentVersion<br>A:Authenticate creator<br>A→D:In short transaction: authorize, lock content/version<br>and current referenced media in stable ID order<br>D→A:Current PRIMARY VIDEO, required asset states and access rules"]
ku{"?"}:::d
kv["A→C:403 Forbidden"]
kw["A→C:409 Publication state conflict; 404 if draft missing"]
kx["A→C:422 Publication requirements not met"]
ky["A→D:Commit PUBLISHED, published_at and next content version;<br>replay keeps result; resolve commit before success<br>D→A:Content PUBLISHED"]
kz["A→C:Content published"]
end

subgraph process_K["K. Scheduled upload reconciliation — independent workflow"]
la(["K. Scheduled upload reconciliation — independent workflow"]):::e
lb["A→D:Select current INITIALIZING/INITIALIZING_RETRYABLE IDs<br>with expired/released leases; not ownership<br>D→A:Candidate upload IDs and expected attempt identities<br>[A/D]Exclude active leases and UPLOADING/later states<br>Abandoned history uses L discovery, never parent recovery"]
lc{"Each expired initialization attempt"}:::d
ld(["Done"]):::c
le["A→D:Claim expected current eligible ID: DB-time expired/released lease<br>Increment version; assign owner/expiry<br>D→A:Confirmed claim and exact attempt, or rejected/unknown"]
lf{"?"}:::d
lg["A:Skip; reread unknown claims before work"]
lh{"?"}:::d
li["A→S:Inspect exact UploadId<br>S→A:VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
lj{"?"}:::d
lk["A→D:Recover session and mark UPLOADING<br>[A/D]Init-fenced; rejected/unknown writes require reread"]
ll["A→D:Mark INITIALIZING_RETRYABLE"]
lm["[A/S]Preserve the recoverable state<br>and do not abort"]:::n
ln["A→D:Retain for reconciliation retry"]
lo["A→S:List all multipart pages for the<br>exact attempt-specific object key<br>S→A:VERIFIED_EXISTS list,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
lp{"?"}:::d
lq["A→D:Mark INITIALIZING_RETRYABLE"]
lr["[A/S]Do not infer absence<br>or delete anything"]:::n
ls["A→D:Retain for reconciliation retry"]
lt["[A/S]Never choose one and associate it<br>using the object key alone"]:::n
lu["A→D:Under init fence recheck UploadId absent; atomically abandon,<br>set parent retryable and save exact orphan abort intents"]
lv{"?"}:::d
lw{"Each unassociated UploadId"}:::d
lx(["Done"]):::c
ly["A→D:Claim exact orphan cleanup intent and reconfirm abandoned eligibility<br>A→S:Abort exact orphaned UploadId<br>S→A:Abort response<br>A→S:Inspect that exact UploadId"]
lz["S→A:CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
ma["A→D:Finish/retain intents under cleanup lease; never reset parent"]
mb["A:No abort; reread claim, identity and intent"]
mc["[A/D]K1/K2 parent writes and lease release require init fence<br>Storage observations alone authorize neither state changes nor aborts"]:::n
md["A→D:Find stale COMPLETING sessions and review-flagged sessions due for read-only checks<br>D→A:Completion candidates"]
me{"Each stale completion"}:::d
mf(["Done"]):::c
mg["A→D:Claim expired completion lease with DB time; advance owner version<br>Load saved generation, admission/repair state, call history and deadline"]
mh{"?"}:::d
mi["A:Skip candidate, do not mutate storage"]
mj["A→D:Preserve COMPLETING and flag internal inconsistency for operator review<br>[A/S]Do not submit completion or delete without verification inputs"]
mk["D→A:Owner/version, retained generation/storage identity and admission/repair state<br>A→D:If deadline reached, persist operator-review flag<br>and stop automatic completion submissions<br>A→S:Read final object attributes<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ml{"?"}:::d
mm["A:Verify size, media metadata and provider checksum against saved manifest"]
mn{"?"}:::d
mo["A→D:Recover UPLOADED, quota S, job/outbox<br>[D]Fenced transaction, unique job and event<br>Clear review flag only after verified recovery"]
mp["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
mq["A→D:Keep COMPLETING and schedule non-destructive recheck"]
mr["A→D:Preserve COMPLETING and objects, retain operator review<br>Schedule only non-destructive storage checks"]
ms["A→S:Inspect exact multipart UploadId and read all part pages<br>S→A:VERIFIED_EXISTS, CONFIRMED_NOT_FOUND, or UNKNOWN"]
mt{"?"}:::d
mu["A:Validate exact sizes/total S and stored manifest"]
mv{"?"}:::d
mw["A→D:Close generation admission; record repair pending; read issuer/call history<br>A→S:After proven quiescence: recheck object, then multipart only if object absent<br>A→D:Set UPLOADING only with safe proof; atomically advance generation/fence and release owner"]
mx{"?"}:::d
my["D→A:UPLOADING reopened for repair"]
mz["A→D:Keep COMPLETING and old manifest; reconcile without new calls"]
na["A→D:Persist call intent for saved generation and exact storage identity<br>Guard owner/version/valid lease, open admission, deadline and no review flag"]
nb{"?"}:::d
nc["A:Stop without issuing completion, reread guarded intent"]
nd["A→S:CompleteMultipartUpload using saved manifest and exact UploadId<br>S→A:Completion response or ambiguous transport outcome<br>A:Parse body and record call outcome, HTTP status alone is insufficient<br>A→S:Read final object attributes"]
ne["S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
nf{"?"}:::d
ng["A:Verify size, metadata and checksum against saved manifest"]
nh["A→D:Recover UPLOADED, quota S, job/outbox"]
ni["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
nj["A→D:Keep COMPLETING and schedule non-destructive recheck"]
nk["A→S:Recheck final object after multipart disappearance<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
nl{"?"}:::d
nm["A:Verify size, metadata and checksum against saved manifest"]
nn["A→D:Recover UPLOADED, quota S, job/outbox"]
no["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
np["A→D:Preserve COMPLETING and unresolved call intents<br>Do not fail while an earlier request may be in flight"]
nq["A→D:Keep COMPLETING and schedule non-destructive recheck"]
nr["A→D:Preserve COMPLETING and retry non-destructive object lookup<br>[A/S]Do not inspect multipart state or delete any object"]
ns["[A/D]Recovery commits, reopening and review updates are fenced<br>Failed or uncertain database commits are reread and retried idempotently<br>Missing manifest is an internal inconsistency: flag review and preserve objects"]:::n
end

subgraph process_L["L. Scheduled processing recovery and cleanup — independent workflow"]
nt(["L. Scheduled processing recovery and cleanup — independent workflow"]):::e
nu["A→D:Find expired PROCESSING candidates<br>D→A:Stale processing attempts"]
nv{"Each stale processing attempt"}:::d
nw(["Done"]):::c
nx["A→D:Recheck PROCESSING, expected expired version and shared limit atomically<br>[D]DB-time expiry; no count increment<br>Resolve unknown commits on primary before repeating transitions"]
ny{"?"}:::d
nz["A→D:Fence expired attempt and create retry transaction<br>[D]Atomically mark RETRYING and create one due retry outbox event"]
oa["A→D:Atomically mark FAILED and persist operator-review outcome<br>Create no retry event or attempt<br>[A/Q]Recovery owns no broker delivery and cannot reject one<br>Later duplicate deliveries observe FAILED and are acknowledged"]
ob["A:Reread unknown commit; bounded backoff during outage; no uncommitted publication"]
oc["[A/S]Prefix sweeps may run while writes are unresolved; completion needs proof<br>Require abandoned/non-active target, closed writer, settled writes and a later full empty scan<br>Expiry/cancellation/timeout/quiet time cannot establish closure"]:::n
od["A→D:Find abandoned attempt prefixes<br>D→A:Non-active attempt IDs<br>A→D:Persist deduplicated DELETE_ATTEMPT_PREFIX intents<br>only for fenced, abandoned, non-active outputs"]
oe{"Each abandoned attempt"}:::d
of(["Done"]):::c
og["A→D:Claim prefix cleanup intent and reconfirm fenced abandoned eligibility"]
oh{"?"}:::d
oi["A→S:Delete exact prefix objects/versions; inspect each result<br>S→A:Deletion response<br>A→S:Inspect all prefix pages/versions; final scan must follow settlement proof<br>S→A:CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
oj{"?"}:::d
ok["A→D:Fenced quota-first finish; recheck abandonment/active refs/scan proof; credit proven holds"]
ol["A→D:Retain intent; repeat sweeps with backoff; flag prolonged uncertainty"]
om["A→D:Retain intent for reconciliation without deleting"]
on["A→D:Claim due typed cleanup intents with a cleanup lease<br>[D]Includes cancellation, expiration, initialization orphans,<br>FAILED original deletions and abandoned output prefixes<br>D→A:Operation, exact target, cleanup identity and lease"]
oo{"Each leased cleanup intent"}:::d
op(["Done"]):::c
oq["A→D:Reconfirm cleanup lease and target eligibility"]
or{"?"}:::d
os["A→D:Preserve intent for reconciliation, do not delete or abort"]
ot{"?"}:::d
ou["A→S:Abort exact provider, bucket, key and UploadId<br>A→S:Inspect that exact multipart UploadId"]
ov["A→S:Delete exact positively identified invalid object and version<br>A→S:Inspect that exact object or version"]
ow["A→S:Delete only abandoned/non-active prefix objects/versions<br>A→S:Full prefix scan; require prior writer-settlement proof to finish"]
ox["S→A:CONFIRMED_NOT_FOUND, VERIFIED_EXISTS, or UNKNOWN"]
oy{"?"}:::d
oz["A→D:Quota-first fenced intent/session gate; credit proven holds<br>[D]Only complete session gate permits ABORTED or EXPIRED<br>Other states stay unchanged; cleanup never republishes media"]
pa["A→D:Retain intent with bounded backoff and last outcome<br>Do not treat timeout or unknown result as deletion"]
pb["A→D:Confirm separate abandoned-ID discovery lease before storage work<br>A→S:List all multipart pages for exact abandoned keys; include late UploadIds<br>S→A:Exact orphan UploadIds, confirmed absence, or UNKNOWN<br>A→D:Discovery-fenced: confirm abandonment, save exact abort intents<br>No parent reset; retain while old creates may finish"]
pc["A→D:Scheduled session/quota-release recheck, even for terminal parents/no due intents;<br>session gate; proof-only quota credit under ledger/proof guards<br>S:Lifecycle rule aborts old incomplete multipart uploads<br>[S]Final safety net for orphaned<br>multipart uploads<br>A→D:Archive old published outbox events<br>A→D:Report dead-letter jobs and durable operator-review outcomes<br>[A/S]Database state, S3 objects, processing attempts,<br>outbox events and RabbitMQ messages are reconciled idempotently"]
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
ak-->al
al-->am
am-->|"Authentication or authorization fails"|an
am-->|"Creator authorized"|ao
ao-->ap
ap-->|"Invalid file/quota, or unqualified new admission/init"|aq
ap-->|"Request valid"|ar
ar-->as
as-->|"Idempotency or new-draft preconditions rejected"|at
at-->au
as-->|"Existing usable or completed session"|av
av-->aw
as-->|"Existing initialization lease is active"|ax
ax-->ay
as-->|"New or retryable initialization claimed"|az
az-->ba
ba-->bb
bb-->|"S3 initialization fails or outcome is unknown"|bc
bc-->bd
bb-->|"S3 initialization fails permanently"|be
be-->bf
bb-->|"S3 upload created"|bg
bg-->bh
bh-->|"Database acknowledges update"|bi
bi-->bj
bh-->|"Initialization save rejected by fencing"|bk
bk-->bl
bh-->|"Database response is absent or ambiguous"|bm
bm-->bn
bn-->|"Exact UploadId saved for current UPLOADING attempt"|bo
bo-->bp
bn-->|"Obsolete attempt or another active owner"|bq
bq-->br
bn-->|"UploadId absent; init fence permits abandonment"|bs
bs-->bt
bt-->|"Abort is definitively confirmed"|bu
bt-->|"Abort outcome is unknown"|bv
bu-->bw
bv-->bw
bn-->|"PostgreSQL reread is unavailable"|bx
bx-->by
bz-->ca
ca-->|"Done"|cb
ca-->|"Run"|cc
cc-->cd
cd-->|"Session unauthorized"|ce
cd-->|"Session expired, aborted, or failed"|cf
cd-->|"State/byte-enforcement/quota-hold preconditions unmet"|cg
cd-->|"Session active"|ch
ch-->ci
ci-->cj
cj-->|"Done"|ck
cj-->|"Run"|cl
cl-->cm
cm-->|"Part accepted"|cn
cm-->|"Confirmed permission expiry"|co
co-->cp
cm-->|"Other upload error"|cq
cn-->|"Recheck"|cj
cp-->|"Recheck"|cj
cq-->|"Recheck"|cj
ck-->cr
ce-->|"Recheck"|ca
cf-->|"Recheck"|ca
cg-->|"Recheck"|ca
cr-->|"Recheck"|ca
cs-->ct
ct-->|"No"|cu
ct-->|"Yes"|cv
cv-->cw
cw-->cx
cx-->cy
cy-->cz
cz-->|"Selected file does not match"|da
cz-->|"Selected file matches"|db
db-->|"Done"|dc
db-->|"Run"|dd
dd-->|"Recheck"|db
dc-->de
de-->df
df-->dg
dg-->dh
dh-->di
di-->|"Done"|dj
di-->|"Run"|dk
dk-->|"Recheck"|di
dl-->dm
dl-->dn
dn-->|"No"|do
dn-->|"Yes"|dp
dp-->dq
dq-->|"Transition accepted"|dr
dr-->ds
ds-->|"CONFIRMED_NOT_FOUND"|dt
dt-->du
ds-->|"VERIFIED_EXISTS"|dv
dv-->dw
ds-->|"UNKNOWN"|dx
dx-->dy
dq-->|"Session is COMPLETING or UPLOADED"|dz
dz-->ea
dq-->|"Session already pending or terminal"|eb
eb-->ec
du-->ed
dw-->ed
dy-->ed
ea-->ed
ec-->ed
dl-->ee
ee-->|"No"|ef
ee-->|"Yes"|eg
eg-->eh
eh-->|"Done"|ei
eh-->|"Run"|ej
ej-->ek
ek-->|"Transition accepted"|el
el-->em
em-->|"CONFIRMED_NOT_FOUND"|en
em-->|"VERIFIED_EXISTS"|eo
em-->|"UNKNOWN"|ep
ek-->|"State changed concurrently"|eq
en-->|"Recheck"|eh
eo-->|"Recheck"|eh
ep-->|"Recheck"|eh
eq-->|"Recheck"|eh
er-->es
es-->et
et-->|"Upload already UPLOADED or processing"|eu
et-->|"Upload ABORTED, EXPIRED, or FAILED"|ev
et-->|"Submitted manifest conflicts with active saved manifest"|ew
et-->|"Another completion attempt is active"|ex
et-->|"Review flag set or reconciliation deadline reached"|ey
ey-->ez
et-->|"Completion claim acquired"|fa
fa-->fb
fb-->|"FOUND"|fc
fc-->fd
fd-->|"Verification is VALID"|fe
fe-->ff
ff-->fg
fg-->|"Recovery transaction succeeds"|fh
fh-->fi
fg-->|"Recovery transaction fails"|fj
fj-->fk
fd-->|"Verification is INVALID"|fl
fl-->fm
fd-->|"Verification is UNKNOWN"|fn
fn-->fo
fb-->|"CONFIRMED_NOT_FOUND"|fp
fp-->|"Done"|fq
fp-->|"Run"|fr
fr-->|"Recheck"|fp
fq-->fs
fs-->|"Multipart lookup or sizes UNKNOWN"|ft
ft-->fu
fs-->|"Multipart upload is CONFIRMED_NOT_FOUND"|fv
fv-->fw
fw-->|"Recheck FOUND and verification is VALID"|fx
fx-->fy
fy-->|"Recovery transaction succeeds"|fz
fy-->|"Recovery transaction failed or outcome unknown"|ga
fw-->|"Recheck FOUND and verification is INVALID"|gb
gb-->gc
fw-->|"Recheck absent or lookup or verification UNKNOWN"|gd
gd-->ge
fs-->|"Multipart upload is VERIFIED_EXISTS"|gf
gf-->gg
gg-->|"Parts missing/invalid or repair already pending"|gh
gh-->gi
gi-->|"Reopening committed; proof valid, object absent and multipart live"|gj
gi-->|"Reopen gate not satisfied or database outcome unresolved"|gk
gk-->gl
gg-->|"Parts valid"|gm
gm-->gn
gn-->|"Completion-call guard rejected or database outcome unknown"|go
go-->gp
gn-->|"Completion-call intent confirmed"|gq
gq-->gr
gr-->gs
gs-->|"FOUND and verification is VALID"|gt
gt-->gu
gu-->|"Transaction succeeds"|gv
gv-->gw
gu-->|"Transaction fails after S3 success"|gx
gx-->gy
gs-->|"FOUND and verification is INVALID"|gz
gz-->ha
gs-->|"Object absent or lookup or verification UNKNOWN"|hb
hb-->hc
fb-->|"UNKNOWN"|hd
hd-->he
hf-->hg
hg-->|"Done"|hh
hg-->|"Run"|hi
hi-->hj
hj-->|"Positive publisher confirm and no mandatory return"|hk
hk-->hl
hl-->hm
hm-->|"Dispatcher crashes before marking published"|hn
hm-->|"Published state saved"|ho
hj-->|"Mandatory return reports unroutable message"|hp
hj-->|"Publisher sends NACK"|hq
hj-->|"Confirm timeout or connection loss"|hr
hn-->|"Recheck"|hg
ho-->|"Recheck"|hg
hp-->|"Recheck"|hg
hq-->|"Recheck"|hg
hr-->|"Recheck"|hg
hs-->ht
ht-->hu
hu-->|"Admission unavailable or claim unresolved after bounded recovery"|hv
hu-->|"Job already READY or permanently FAILED"|hw
hu-->|"Another worker owns a valid lease"|hx
hu-->|"Confirmed expired PROCESSING attempt recoverable by L1"|hy
hu-->|"Job not due or durably quota-deferred"|hz
hu-->|"Attempt limit exhausted before claim"|ia
ia-->ib
ib-->|"Failure commit confirmed after bounded resolution"|ic
ib-->|"Failed or unresolved database outcome"|id
hu-->|"Job claim acquired"|ie
ie-->if
if-->|"Independent lease-renewal routine"|ih
ih-->ii
ii-->|"Done"|ij
ii-->|"Run"|ik
ik-->il
il-->|"Renewal accepted"|im
il-->|"Transient failure within operation, attempt and safe lease budgets"|in
il-->|"Ownership lost or stop cutoff reached"|io
im-->|"Recheck"|ii
in-->|"Recheck"|ii
io-->|"Recheck"|ii
ij-->ip
ip-->ig
if-->|"Fenced processing attempt"|iq
iq-->ir
ir-->is
is-->|"Invalid source or read/inspection/required-write failure"|it
is-->|"Source inspection accepted"|iu
iu-->iv
iv-->|"Source-metadata commit failed or unresolved"|iw
iv-->|"Source-metadata commit confirmed"|ix
ix-->iy
iy-->iz
iz-->ja
ja-->|"Generation, containment or output validation fails, or attempt cancelled"|jb
ja-->|"Generation succeeds; sandbox stopped and outputs accepted"|jc
jc-->jd
jd-->|"Done"|je
jd-->|"Run"|jf
jf-->jg
jg-->|"Artifact stored"|jh
jg-->|"Storage failure"|ji
jh-->|"Recheck"|jd
ji-->|"Recheck"|jd
je-->jj
jj-->jk
jk-->|"Inventory FOUND and all required outputs verify"|jl
jl-->jm
jm-->|"READY commit confirmed"|jn
jm-->|"Confirmed rollback and same attempt remains authorized"|jo
jm-->|"Confirmed ownership rejection"|jp
jm-->|"Commit response lost or database error"|jq
jk-->|"Output absent, invalid, or lookup UNKNOWN"|jr
it-->js
iw-->js
jb-->js
jn-->js
jo-->js
jp-->js
jq-->js
jr-->js
js-->|"No"|jt
js-->|"Yes"|ju
ju-->jv
jv-->|"READY confirmed by resolution"|jw
jv-->|"Permanent invalid-media failure committed"|jx
jv-->|"Current retryable failure and retry transaction committed"|jy
jv-->|"Permanent operational failure, budget breach or exhausted limit committed"|jz
jv-->|"Confirmed terminal duplicate or recoverable stale ownership"|ka
jv-->|"Database/ownership outcome remains unresolved after bounded recovery"|kb
jw-->kc
jx-->kc
jy-->kc
jz-->kc
ka-->kc
kb-->kc
jt-->kc
kc-->ig
kc-. "Attempt context ends: stop renewal" .->ij
ig-->kd
kd-->ke
ke-->|"READY, media failure, retry or durable duplicate/continuation confirmed"|kf
ke-->|"Operational FAILED and operator-review commit confirmed"|kg
ke-->|"No confirmed durable disposition"|kh
ki-->kj
kj-->|"Done"|kk
kj-->|"Run"|kl
kl-->km
km-->|"Recheck"|kj
kk-->kn
kn-->|"Processing completed"|ko
kn-->|"Processing failed"|kp
kq-->kr
kr-->|"No"|ks
kr-->|"Yes"|kt
kt-->ku
ku-->|"Creator lacks publishing permission"|kv
ku-->|"Non-replay: stale/non-DRAFT, invalid PRIMARY or required media unusable/not READY"|kw
ku-->|"Non-replay: content metadata or access rules invalid"|kx
ku-->|"Publication valid, or matching already-PUBLISHED replay"|ky
ky-->kz
la-->lb
lb-->lc
lc-->|"Done"|ld
lc-->|"Run"|le
le-->lf
lf-->|"Claim rejected or outcome unknown"|lg
lf-->|"Recovery claim confirmed"|lh
lh-->|"Database stores an exact UploadId"|li
li-->lj
lj-->|"VERIFIED_EXISTS"|lk
lj-->|"CONFIRMED_NOT_FOUND"|ll
lj-->|"UNKNOWN"|lm
lm-->ln
lh-->|"Database has no UploadId"|lo
lo-->lp
lp-->|"CONFIRMED_NOT_FOUND"|lq
lp-->|"UNKNOWN"|lr
lr-->ls
lp-->|"VERIFIED_EXISTS with orphan UploadIds"|lt
lt-->lu
lu-->lv
lv-->|"Abandonment and cleanup intents confirmed"|lw
lw-->|"Done"|lx
lw-->|"Run"|ly
ly-->lz
lz-->|"Recheck"|lw
lx-->ma
lv-->|"Guard rejected or database outcome unknown"|mb
lg-->|"Recheck"|lc
lk-->|"Recheck"|lc
ll-->|"Recheck"|lc
ln-->|"Recheck"|lc
lq-->|"Recheck"|lc
ls-->|"Recheck"|lc
ma-->|"Recheck"|lc
mb-->|"Recheck"|lc
ld-->mc
mc-->md
md-->me
me-->|"Done"|mf
me-->|"Run"|mg
mg-->mh
mh-->|"Another completion owner has a valid lease or claim lost"|mi
mh-->|"Stored completion manifest is missing"|mj
mh-->|"Recovery claim acquired"|mk
mk-->ml
ml-->|"FOUND"|mm
mm-->mn
mn-->|"Verification is VALID"|mo
mn-->|"Verification is INVALID"|mp
mn-->|"Verification is UNKNOWN"|mq
ml-->|"CONFIRMED_NOT_FOUND and operator-review flag set"|mr
ml-->|"CONFIRMED_NOT_FOUND and automatic recovery permitted"|ms
ms-->mt
mt-->|"VERIFIED_EXISTS with known part sizes"|mu
mu-->mv
mv-->|"Parts missing/invalid or repair already pending"|mw
mw-->mx
mx-->|"Reopening committed; proof valid, object absent and multipart live"|my
mx-->|"Reopen gate not satisfied or database outcome unresolved"|mz
mv-->|"Stored manifest is valid"|na
na-->nb
nb-->|"Completion-call guard rejected or database outcome unknown"|nc
nb-->|"Completion-call intent confirmed"|nd
nd-->ne
ne-->nf
nf-->|"FOUND and verification is VALID"|ng
ng-->nh
nf-->|"FOUND and verification is INVALID"|ni
nf-->|"Absent or lookup or verification UNKNOWN"|nj
mt-->|"Multipart upload is CONFIRMED_NOT_FOUND"|nk
nk-->nl
nl-->|"Recheck FOUND and verification is VALID"|nm
nm-->nn
nl-->|"Recheck FOUND and verification is INVALID"|no
nl-->|"Absent or lookup or verification UNKNOWN"|np
mt-->|"Multipart lookup or sizes UNKNOWN"|nq
ml-->|"Object lookup is UNKNOWN"|nr
mo-->ns
mp-->ns
mq-->ns
mr-->ns
my-->ns
mz-->ns
nc-->ns
nh-->ns
ni-->ns
nj-->ns
nn-->ns
no-->ns
np-->ns
nq-->ns
nr-->ns
mi-->|"Recheck"|me
mj-->|"Recheck"|me
ns-->|"Recheck"|me
nt-->nu
nu-->nv
nv-->|"Done"|nw
nv-->|"Run"|nx
nx-->ny
ny-->|"Retries remain under the shared limit"|nz
ny-->|"Attempt limit exhausted"|oa
ny-->|"State/lease changed or recovery outcome unresolved"|ob
nz-->|"Recheck"|nv
oa-->|"Recheck"|nv
ob-->|"Recheck"|nv
nw-->oc
oc-->od
od-->oe
oe-->|"Done"|of
oe-->|"Run"|og
og-->oh
oh-->|"Prefix cleanup lease and abandoned eligibility confirmed"|oi
oi-->oj
oj-->|"Prefix absent in full post-settlement scan; closure proof confirmed"|ok
oj-->|"Objects remain, storage UNKNOWN or writer settlement unproven"|ol
oh-->|"Prefix lease lost or eligibility unknown"|om
ok-->|"Recheck"|oe
ol-->|"Recheck"|oe
om-->|"Recheck"|oe
of-->on
on-->oo
oo-->|"Done"|op
oo-->|"Run"|oq
oq-->or
or-->|"Target is active, ownership changed, or eligibility unknown"|os
or-->|"Cleanup target eligible"|ot
ot-->|"Operation is ABORT_MULTIPART"|ou
ot-->|"Operation is DELETE_OBJECT"|ov
ot-->|"Operation is DELETE_ATTEMPT_PREFIX"|ow
ou-->ox
ov-->ox
ow-->ox
ox-->oy
oy-->|"CONFIRMED_NOT_FOUND and prefix post-settlement scan proven when applicable"|oz
oy-->|"Storage unresolved or prefix settlement proof missing"|pa
os-->|"Recheck"|oo
oz-->|"Recheck"|oo
pa-->|"Recheck"|oo
op-->pb
pb-->pc
pd-. "New upload" .->ai
pd-. "Interrupted upload selected" .->cs
pd-. "Creator requests cancellation" .->dl
pd-. "Creator submits completion" .->er
pd-. "Creator views media progress" .->ki
pd-. "Creator requests publication" .->kq
pe-. "Scheduled expiration" .->dl
pe-. "Due work" .->hf
pe-. "Due work" .->la
pe-. "Due work" .->nt
bj-. "New UPLOADING session" .->bz
bp-. "New UPLOADING session" .->bz
bd-. "Retry upload; skip draft creation" .->al
bw-. "Retry upload; skip draft creation" .->al
fi-. "Outbox event due" .->hf
fz-. "Outbox event due" .->hf
gw-. "Outbox event due" .->hf
gj-. "Creator supplies missing parts" .->bz
fk-. "Client retries completion" .->er
ga-. "Client retries completion" .->er
gy-. "Client retries completion" .->er
hk-. "Broker delivers accepted message" .->hs
jy-. "Retry outbox due" .->hf
jn-. "If attached, review current draft" .->kq
jw-. "If attached, review current draft" .->kq
lk-. "Creator continues upload" .->bz
my-. "Confirmed reopening permits creator repair" .->bz
mo-. "Recovered outbox due" .->hf
nh-. "Recovered outbox due" .->hf
nn-. "Recovered outbox due" .->hf
nz-. "Retry outbox due" .->hf
dw-. "Scheduled abort cleanup" .->nt
dy-. "Scheduled abort cleanup" .->nt
du-. "If session cleanup remains pending" .->nt
cb-. "Parts uploaded; creator completes" .->er
dj-. "Parts uploaded; creator completes" .->er
```

## Rebuild or verify

Run `node video-upload-lifecycle/scripts/build-master-flowchart.mjs` from the repository root to regenerate this chart and its coverage report. Add `--check` to verify both files without changing them. The generator rejects unrecognized syntax, undefined participants, unmatched control blocks, missing process letters, missing handoff targets, or uncovered source statements.
