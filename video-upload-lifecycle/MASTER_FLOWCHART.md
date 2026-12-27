# Complete master video upload flowchart

[Overview and process index](README.md) · [Original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md) · [Source coverage](MASTER_FLOWCHART_COVERAGE.md)

MinIO is the intended storage provider, using its S3-compatible API. Distribution, versions and deployment remain deferred; this provider choice does not resolve the [four open follow-up findings](README.md#open-follow-up-audit) or establish verified MinIO behavior.

Follow-up finding 1 has an [exact part-size control](b-upload-parts.md#enforced-part-size-contract) specified; real MinIO/SDK qualification remains pending. New admission/initialization and part permissions fail closed until qualified. Finding 2 has an [atomic quota contract](a-initialize-upload.md#platform-quota-contract) specified; implementation and database acceptance tests are pending. Finding 3 has an [initialization-expiry contract](README.md#initialization-reservation-expiry-contract) specified; implementation and database/storage race tests are pending. Finding 4 has a [multipart cleanup completion contract](README.md#multipart-cleanup-completion-contract) specified; MinIO qualification and runtime tests are pending. Multipart absence alone cannot finish cleanup or release quota.

G's quota deferral commits an independent future outbox event; F's existing due-event schedule dispatches it later. It does not claim a processing attempt or increment the count while waiting for quota.

One Mermaid flowchart contains every message, note, branch, loop, optional path, and parallel routine from the original sequence diagram. Actions use sender→receiver prefixes; a single actor prefix denotes a self-message. Notes use bracketed actor codes, including inside ordered nodes. The actor legend gives their full names and separates trusted coordinator W from isolated tools P. A–L are visual groups; H remains within G's concurrent processing attempt through the control-flow edges.

Solid arrows follow the original local control flow. Dotted arrows identify independent triggers, state-dependent handoffs, or cancellation signals. A response ends its request, not the entire lifecycle. Generated control labels use ?, Run, Done, Skip and Joined; the question-mark outcome nodes retain every source condition on their branch edges. Loop nodes display their source condition directly; a Done edge applies only when that condition is satisfied, never as a shortcut around outstanding work. D's cancellation and scheduled expiration have separate entry paths. Status polling, dispatch, reconciliation, and cleanup run independently. Notes supply context rather than additional executable operations.

The four earlier review resolutions cover saved-manifest completion recovery, storage rechecks and operator review, a shared attempt limit, and durable typed cleanup. See the [resolutions](README.md#review-concerns-and-resolutions). The later audit adds [initialization fencing](README.md#initialization-ownership-and-history), combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy), finding 4's [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract), finding 5's [completion-repair gate](README.md#completion-repair-and-manifest-generations), finding 6's [isolated media execution contract](README.md#isolated-media-execution-contract), finding 7's [session cleanup completion contract](README.md#session-cleanup-completion-contract), and finding 8's [draft/media association contract](README.md#draft-and-media-association-contract). All eight original findings are addressed at the specification level; implementation and runtime validation remain. The upload pipeline is not implemented yet.

This is intentionally a large reference chart. Use the README for the overview and the A–L pages for focused reading. Up to four consecutive actions share an ordered node, with actor and message text retained for each step. Decisions, loops, parallel boundaries and request exits remain separate. Source-free Skip/Done nodes may be collapsed into their successors; the resulting edges preserve ordered conditions and dotted handoffs. Source nodes and parallel joins are never collapsed. Compact node IDs map to source lines in the coverage report; the coverage check verifies the conversion against the sequence diagram rather than against summaries.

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

subgraph gRULES["Entry points, rules and deferred configuration"]
lt["[A/S]Storage lookups return FOUND or VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN<br>UNKNOWN never proves absence or authorizes deletion"]
dj["[A/D]Completion writes require owner/version, DB-time unexpired lease and eligible state<br>Reclaim only expired leases; fencing cannot cancel issued storage requests"]
dk["[A/D]Immutable manifest generation: ordered parts/ETags/checksums, admitted S/P and metadata,<br>provider/bucket/key/UploadId; reclaim advances ownership version only<br>Call history covers every issuer/version and SDK send; repair closes admission<br>Reopen needs closed issuers, non-successful settled calls and fresh absent object/live multipart<br>Unknown stays COMPLETING; retain old generations and proof"]
dl["[A/S]Cleanup intents are durable and deduplicated by operation and exact target<br>ABORT_MULTIPART uses provider, bucket, key and UploadId<br>DELETE_OBJECT uses provider, bucket, key and object version when applicable<br>DELETE_ATTEMPT_PREFIX uses provider, bucket, prefix and attempt identity"]
dm["[A/D]Persist intent with state before deletion/abort; unknown commit: primary resolve first<br>Multipart finish needs closed permissions, qualified settled writes and post-settlement reclamation<br>Keep missing proof pending even on NoSuchUpload; no timeout/empty-scan shortcut<br>Quota: platform-first ledger/state; capture S/outputs; proof-only release"]
dn["[A/D]Parent: init ID/version/owner/lease; fixed expires_at<br>History: immutable ID/provider/bucket/key; observed UploadIds"]
do["[A/D]Init fence: current ID/version/owner/state; DB-time lease and expires_at valid<br>Retry atomically abandons old ID, switches new ID/key and advances ownership<br>Irreversible abandonment; never extend expires_at"]
lu["[A/S]Selection is not ownership; no transaction spans storage calls<br>History cannot promote/reset parent<br>Init abort needs durable abandonment and exact-target intent"]
u(["Creator<br>Start/resume/cancel/complete/poll/publish"])
bi(["Schedules<br>Dispatch/upload/processing recovery"])
nt["Creator Studio video upload.<br>Browser → private MinIO (S3 API).<br>API: authorization/upload state/jobs/recovery.<br>Entitlement/HLS playback: separate lifecycle."]
nu["C = Creator Browser<br>A = Backend API<br>D = PostgreSQL<br>S = MinIO (S3 API)<br>O = Outbox Dispatcher<br>Q = RabbitMQ<br>W = Trusted Worker Coordinator<br>P = Isolated Media Tools"]
nv["Opaque ETags.<br>Worker SHA-256: canonical full-object integrity.<br>ffprobe: media structure.<br>Through publication; recovery for incomplete states."]
nw["Status: Proposed architecture. This describes the intended end-to-end lifecycle and is not implemented yet."]
nx["the MinIO-supported multipart checksum algorithm and capabilities;"]
ny["the byte ranges and sample size used by the browser resume fingerprint;"]
nz["lease durations, renewal intervals and reconciliation windows based on measured processing times;"]
oa["a finite fixed reservation lifetime from first admission, never extended by retry/recovery/resume;"]
ob["one maximum total processing-attempt count and retry backoff policy;"]
oc["cleanup retry schedules and the internal operator-review reporting destination; and"]
od["RabbitMQ exchange, queue, and routing-key names."]
end

subgraph gA["A. Initialize upload"]
dp(["A. Initialize upload"])
dq["C→A:POST /platforms/{platformId}/content; idempotency key<br>A→D:Authorized idempotent VIDEO DRAFT creation/replay<br>D→A:Content ID/state/version or error"]
dr["A→C:Draft identity; stop if not editable<br>[A/D]Draft edits require current version; detachment/deletion retain media<br>Workers never restore links or publish"]
ag["C→A:POST /platforms/{platformId}/uploads<br>[C]Filename, size, type, resume fingerprint inputs,<br>contentId, expectedContentVersion, upload idempotency key<br>A:Authenticate creator session<br>A→D:Load platform ownership and permissions<br>D→A:Owner or permitted operator"]
bj{?}
lv["A→C:401 or 403"]
ds["A:Validate file/size; qualify new admission/init and new-only quota"]
bk{?}
lw["A→C:413/422 invalid input; 503 unqualified, no new upload"]
dt["A:Hash initialization request<br>A→D:Quota-first reserve/load; new: VIDEO DRAFT/version;<br>replay never restores links<br>[D]Unique platform ID<br>+ idempotency key<br>+ request hash"]
v{?}
du["D→A:Request/hash, permission, draft or version conflict"]
lx["A→C:409 conflict, 404 missing draft or 403 denied"]
dv["D→A:Existing upload and current state"]
ly["A→C:Existing session or terminal result"]
dw["D→A:Initialization already in progress"]
lz["A→C:202 Initialization pending"]
dx["D→A:Reserved media ID and upload ID,<br>initialization transaction still open<br>A:Generate unique initialization attempt ID<br>A:Build attempt-specific private object key<br>[A]originals/{platformId}/{mediaId}/<br>{initializationAttemptId}/source<br>A→D:Commit: init-fenced abandon/switch ID/key/version/lease;<br>new: fixed DB-time expires_at, S+O hold, media/upload, S/P, required PRIMARY, next content version"]
dy["D→A:Committed attempt ID/key, init version, owner and expiry<br>[A/D]A retry uses the same idempotency key<br>but creates a new attempt ID and object key<br>[A/D]Close transactions before replies/storage; confirm qualification/fence before dispatch<br>Unknown commit: primary resolve, no storage<br>Overdue: D2; preserve late IDs, no init/save<br>A→S:CreateMultipartUpload<br>[A]Attempt-specific object key<br>and configured checksum algorithm"]
ah{?}
dz["S→A:Retryable or ambiguous result<br>A→D:Preserve attempt; init-fenced INITIALIZING_RETRYABLE and lease release"]
ea["A→C:Retry with the same idempotency key"]
eb["S→A:Non-retryable initialization error<br>A→D:Init-fenced initialization FAILED"]
ma["A→C:Terminal initialization failure"]
ec["S→A:Exact S3 UploadId<br>A→D:Atomically save exact attempt/UploadId and init-fenced UPLOADING"]
ai{?}
ed["D→A:Session UPLOADING"]
ee["A→C:Upload/media IDs, reserved content version, part size/expiry"]
ef["A→D:Save late UploadId in history<br>If abandoned, save exact ABORT_MULTIPART intent<br>[A/S]No abort of active attempts; no parent reset<br>Unknown save: reconcile"]
mb["A→C:Current pending/unavailable state"]
eg["D→A:Commit outcome unknown<br>A→D:Serialized primary reread: resolve prior save before abandonment"]
w{?}
eh["D→A:Session UPLOADING"]
ei["A→C:Upload/media IDs, reserved content version, part size/expiry"]
ej["A→D:Save history; cleanup only if abandoned<br>No parent overwrite/active-attempt abort"]
mc["A→C:Current pending/unavailable state"]
ek["D→A:Attempt has no UploadId<br>A→D:Atomically abandon under init fence, set parent retryable,<br>persist exact ABORT_MULTIPART intent<br>A→S:Exact abort and qualified multipart cleanup gate"]
bl{?}
el["S→A:Post-settlement exact storage reclaimed<br>A→D:Finish confirmed cleanup intent; never reset parent"]
em["S→A:Cleanup unresolved<br>A→D:Retain historical cleanup pending; never reset parent"]
bm["A→C:Retry with the same idempotency key"]
en["D→A:Reservation state unknown<br>[A/S]Preserve the S3 upload<br>Do not abort or guess<br>A→D:Best-effort flag for reconciliation"]
md["A→C:202 Initialization pending"]
end

subgraph gB["B. Request signed URLs and upload parts"]
m(["B. Request signed URLs and upload parts"])
h{"Each batch of required parts"}
eo["C→A:POST /uploads/{uploadId}/parts/urls<br>[C]Requested part numbers<br>A:Authenticate creator<br>A→D:Load and authorize upload session<br>D→A:Session state and ownership"]
x{?}
ep["A→C:403 Forbidden"]
eq["A→C:Upload session unavailable"]
er["A→C:Current state or 503; no part URL"]
es["A:Validate part range; derive exact bytes<br>A→D:Before URL reply: commit exact permission scope/absolute expiry and proof revision<br>Guard open admission; unknown commit: no URL"]
et["A→C:Size-bound URLs/expectedBytes/headers; expiry capped at reservation deadline; invalid range: 400"]
n{"Each part, possibly in parallel"}
eu["C→S:PUT exact bytes/checksum"]
aj{?}
ev["S→C:ETag and checksum result<br>[C]Store part number, opaque ETag,<br>and checksum locally"]
ew["S→C:Permission expired<br>C→A:Request replacement URL"]
ex["A→C:Same-size B1 URL"]
ey["S→C:Upload error<br>[C]Transient: retry with backoff<br>Size/validation: stop unchanged retries"]
ez["[C]Calculate and display<br>browser-side upload progress"]
end

subgraph gC["C. Resume interrupted upload — independent optional path"]
fa(["C. Resume interrupted upload — independent optional path"])
bn{"Browser closed or connection interrupted"}
me(["Skip"])
fb["[D]Session remains UPLOADING"]
fc["C→A:GET /uploads/incomplete<br>A:Authenticate creator<br>A→D:Find creator's unexpired UPLOADING sessions<br>D→A:Incomplete upload sessions"]
fd["A→C:Resume options<br>[C]Creator selects original file again"]
fe["C→A:POST /uploads/{uploadId}/resume<br>[C]Size, lastModified and sampled SHA-256<br>from beginning, middle and end<br>Filename is informational<br>A→D:Authorize unexpired UPLOADING; load fingerprint/session<br>D→A:Fingerprint, key, UploadId, part size<br>A:Compare resume fingerprint<br>with the stored fingerprint<br>[A]Fingerprint prevents accidental mismatch<br>It is not an integrity guarantee"]
bo{?}
mf["A→C:409 File does not match upload"]
ak{"Until every ListParts page is read"}
ff["A→S:ListParts with continuation marker<br>S→A:Part page and next marker"]
fg["A:Verify stored sizes; build completed/missing parts"]
fh["A→C:Part size, completed parts, missing parts<br>[C]Browser skips completed parts"]
fi["C→A:Request URLs for missing parts<br>A→D:Check B1 state/qualification/bytes<br>D→A:Session active"]
fj["A→C:Same-size B1 URLs"]
al{"Each missing part"}
fk["C→S:PUT exact bytes/checksum<br>S→C:Opaque ETag and checksum result"]
end

subgraph gD["D. Cancel or expire upload — independent terminal paths"]
y(["D. Cancel or expire upload — independent terminal paths"])
mg["[A/D]Session gate: all intents done, discovery settled, no late targets<br>Serialize on parent; only then terminal and cleanup_pending=false<br>Else pending, cleanup_pending=true; resolve unknown commits on primary"]
bp{"Creator requests cancellation"}
mh(["Skip"])
fl["C→A:DELETE /uploads/{uploadId}<br>A:Authorize creator/platform<br>A→D:Claim INITIALIZING/INITIALIZING_RETRYABLE/UPLOADING cancellation on current ID/version;<br>CANCEL_PENDING; fence init; close part admission/proof revision<br>[D]If initializing, atomically abandon; retain history/creates<br>cleanup_pending=true; known-ID intents, unknown-ID discovery"]
z{?}
fm["D→A:Session reserved for cancellation"]
bq{?}
fn["A→S:Abort exact UploadId under confirmed cleanup claim<br>S→A:Abort response<br>A→S:If settled: qualified exact re-abort/reclamation verification"]
am{?}
fo["S→A:Post-settlement exact storage reclaimed<br>A→D:Quota-first intent/session gate for ABORTED; proof-only credit"]
br["A→C:Upload cancelled only if ABORTED confirmed;<br>otherwise cancellation accepted"]
fp["S→A:Multipart upload still exists<br>A→D:Keep CANCEL_PENDING<br>and cleanup_pending = true"]
bs["A→C:Cancellation accepted"]
fq["S→A:Storage result is inconclusive<br>[A/S]Do not infer absence or delete<br>from an unknown result<br>A→D:Keep CANCEL_PENDING<br>and cleanup_pending = true"]
bt["A→C:Cancellation accepted"]
fr["A:L3 discovery/pending-session check; no fictional abort or quota credit"]
bu["A→C:Cancellation accepted"]
fs["D→A:Cancellation rejected"]
ft["A→C:409 Upload can no longer be cancelled"]
fu["D→A:Existing accepted state; preserve terminal target"]
fv["A→C:Return existing result"]
fw["A:Primary resolve/reselect; no abort or success without confirmed claim"]
fx["A→C:Current state or 503 unresolved cancellation"]
i["[C]Cancelled flow ends here"]
bv{"Scheduled upload expiration"}
mi(["Skip"])
fy["A→D:Find INITIALIZING/INITIALIZING_RETRYABLE/UPLOADING past fixed expires_at<br>D→A:Expiration candidates"]
aa{"Each expiration candidate"}
mj(["Done"])
fz["A→D:Recheck ID/version/state/deadline; EXPIRE_PENDING, invalidate init owner,<br>close part admission, advance proof revision, cleanup_pending=true<br>[D]Abandon current init only; retain history/unresolved creates<br>Known IDs: exact abort intents; unknown: discovery<br>Active lease never extends deadline; exclude COMPLETING; no automatic quota release"]
bw{?}
ga["D→A:Session reserved for expiration<br>A:L3: D3 for known IDs; discovery otherwise<br>Full session gate for EXPIRED; unknown stays pending"]
gb["D→A:Reread/reselect on primary; honor newer state<br>No cleanup without confirmed intent/claim"]
end

subgraph gE["E. Complete, recover, and verify upload"]
j(["E. Complete, recover, and verify upload"])
gc["C→A:POST /uploads/{uploadId}/complete<br>[C]Ordered part numbers,<br>opaque ETags and part checksums<br>A:Authenticate creator and validate manifest syntax<br>A→D:Authorize and claim completion; save manifest/hash for a new generation<br>[D]Guard unexpired UPLOADING to COMPLETING, or reclaim expired COMPLETING lease<br>Advance owner version; retain saved generation and admission/repair state<br>Record owner, lease expiry and separate reconciliation deadline; D2 excludes COMPLETING<br>D→A:State, saved manifest/storage identity,<br>generation, owner version and admission/repair/review state"]
k{?}
mk["A→C:Existing media ID and status"]
ml["A→C:Upload cannot be completed"]
mm["A→C:409 Completion manifest conflict"]
mn["A→C:202 Completion pending"]
gd["A→D:Keep COMPLETING and durably flag operator review<br>Stop automatic completion submissions, retain objects"]
mo["A→C:202 Completion pending"]
ge["A→S:Read final object attributes<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
an{?}
gf["A:Verify size, media metadata,<br>and provider checksum against saved manifest"]
ao{?}
gg["[A/S]Previous S3 completion succeeded<br>but database update did not"]
gh["A→D:Capture S; recover upload/job/outbox<br>[D]Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
bx{?}
gi["D→A:Recovery committed"]
gj["A→C:202 Media QUEUED"]
gk["D→A:Commit failed or response lost<br>[A/D]Preserve object and reread database outcome<br>Reconciliation retries the idempotent transaction"]
gl["A→C:503 Retry completion request"]
gm["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
mp["A→C:Upload verification failed"]
gn["A→D:Keep COMPLETING and schedule reconciliation"]
mq["A→C:202 Completion pending"]
ap{"Until every ListParts page is read or lookup becomes inconclusive or absent"}
go["A→S:ListParts with continuation marker<br>S→A:VERIFIED_EXISTS page,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
aq{?}
gp["A→D:Keep COMPLETING and schedule reconciliation"]
mr["A→C:202 Completion pending"]
gq["A→S:Recheck final object after multipart disappearance<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ar{?}
gr["A:Verify size, metadata and checksum against saved manifest<br>A→D:Capture S; recover upload/job/outbox<br>[D]Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
by{?}
gs["A→C:202 Media QUEUED"]
gt["A→C:503 Retry completion request"]
gu["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
ms["A→C:Upload verification failed"]
gv["A→D:Keep COMPLETING and record unresolved completion outcome<br>An older storage request may still be in flight"]
mt["A→C:202 Completion pending"]
gw["A:Validate part count/order, exact sizes/total S,<br>ETags/checksums against plan/manifest"]
bz{?}
gx["A→D:Close generation admission; record repair pending; read issuer/call history<br>A→S:After proven quiescence: recheck object, then multipart only if object absent<br>A→D:Set UPLOADING only with safe proof; atomically advance generation/fence and release owner"]
ca{?}
gy["A→C:Missing or invalid parts"]
gz["A→D:Keep COMPLETING and old manifest; reconcile without new calls"]
mu["A→C:202 Completion pending"]
ha["A→D:Persist call intent for saved generation and exact storage identity<br>Guard owner/version/valid lease, open admission, deadline and no review flag"]
cb{?}
hb["A:Stop without issuing storage completion<br>Reread ownership and call-intent state"]
mv["A→C:202 Completion pending"]
hc["A→S:CompleteMultipartUpload using saved manifest and exact UploadId<br>S→A:Completion response or ambiguous transport outcome<br>A:Parse response body, do not trust HTTP status alone<br>Record definitive or ambiguous call outcome<br>A→S:Read final object attributes"]
hd["S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
as{?}
he["A:Verify size, metadata and provider checksum<br>A→D:Capture S; commit upload/job/outbox<br>[D]Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
cc{?}
hf["D→A:Transaction committed"]
hg["A→C:202 Media QUEUED"]
hh["D→A:Commit failed or response lost<br>A:Preserve object and reread database outcome"]
hi["A→C:503 Retry completion request"]
hj["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
mw["A→C:Upload verification failed"]
hk["A→D:Keep COMPLETING and schedule reconciliation<br>Do not infer failure from disappearance or timeout"]
mx["A→C:202 Completion pending"]
hl["A→D:Keep COMPLETING and schedule reconciliation<br>[A/S]Do not inspect multipart state<br>or delete after an unknown object lookup"]
my["A→C:202 Completion pending"]
end

subgraph gF["F. Dispatch processing job through transactional outbox"]
c(["F. Dispatch processing job through transactional outbox"])
f{"Each due publishable outbox event"}
mz(["Done"])
hm["O→D:Claim event with dispatcher lease<br>where available_at is at or before database time<br>D→O:Event ID, job ID and payload<br>O→Q:Publish persistent message with mandatory routing<br>[O/Q]Durable exchange and queue<br>Explicit routing key and binding<br>Stable event ID and job ID"]
ab{?}
cd["Q→O:ACK and routing outcome accepted"]
hn["O→D:Mark event PUBLISHED"]
ce{?}
ho["[O/D]Event may be published again<br>consumer must be idempotent"]
hp["D→O:Event PUBLISHED"]
hq["Q→O:Returned message<br>O→D:Release lease and schedule retry"]
hr["Q→O:Publication rejected<br>O→D:Release lease and schedule retry"]
hs["Q→O:Publication outcome unknown<br>O→D:Release lease and schedule retry"]
end

subgraph gG["G. Deliver and claim processing job"]
ht(["G. Deliver and claim processing job"])
hu["Q→W:Deliver processing message<br>[W/Q]One delivery coordinator settles once; renewal only signals cancellation<br>Manual ACK; prefetch equals concurrency; timeout covers admission/attempt/handoff budgets<br>[W/D]Worker fence: job/attempt/version/owner, DB-time valid lease, eligible state<br>Local retries use bounded backoff/jitter and operation/attempt/lease deadlines<br>Only a successful new claim increments the shared G/H/L attempt count<br>[W/D]Required operations stop their stage on error and use H4; never run dependent steps<br>Progress/closure reporting optional; checksum/source metadata and terminal writes required<br>Unknown commits: bounded serialized primary resolution before repeating writes<br>[W/Q]Unresolved recovery: stop work, preserve outputs, individual basic.nack requeue=true multiple=false<br>Sustained DB outage: pause intake; resume after health probes with backoff/jitter<br>Channel loss requeues unacked deliveries; cancellation alone does not<br>W:Reserve enforced sandbox capacity; unavailable admission uses unclaimed handoff<br>W→D:Quota-first claim with output hold;<br>or defer via one due event, no new attempt<br>D→W:Confirmed claim/state after bounded resolution, or unresolved"]
g{?}
na["W:Do not process; pause intake if DB, capacity or sandbox unavailable<br>W→Q:basic.nack requeue=true multiple=false"]
nb["W→Q:ACK duplicate delivery"]
nc["W→Q:ACK duplicate delivery<br>[W/D]Current owner continues; L1 recovers abandonment after expiry"]
nd["W→Q:ACK obsolete delivery; L1 fences expiry and schedules continuation"]
ne["W→Q:ACK only with independent due outbox event"]
hv["W→D:Commit FAILED and operator review; no new attempt or retry event"]
cf{?}
nf["W→Q:ACK delivery after durable failure"]
ng["W→Q:basic.nack requeue=true multiple=false"]
hw["[D]Job/attempt/version/owner/expiry/count<br>Resolve uncertain claims without creating another attempt"]
cg(["Run both routines concurrently"])
ch(["Joined"])
hx["W:Start renewal immediately after claim"]
o{"Until the processing attempt ends"}
hy["W→D:Renew current job/attempt/version/owner before safe lease deadline"]
at{?}
hz["D→W:Lease extended"]
ia["W:Bounded renewal backoff with jitter; unknown response grants no extension"]
ib["W:Cancel attempt; reap P and stop new storage work; signal coordinator<br>[W/D]No unauthorized state writes or competing retries; H4 resolves disposition"]
ci["W:Stop renewal when attempt context ends"]
ic["W→D:Optional progress INSPECTING<br>W→S:Read original into capped private staging; verify complete expected bytes<br>S→W:Complete stream or operational failure<br>W:Calculate full-source SHA-256 while reading"]
id["W→D:Persist canonical checksum under worker fence<br>[W/P]P: no network/secrets; non-root, read-only source and quota-backed scratch<br>Enforce CPU/RAM/swap/PIDs/FD/disk/inode/log/wall-time profiles before parsing<br>W stages bytes; P results untrusted; prove P stopped before collection<br>Confirmed budget breach: permanent operational FAILED, safe limit reason, no retry<br>Unknown stop: quarantine slot/workspace; pause intake<br>W→P:Run ffprobe in restricted local-file sandbox<br>P→W:Bounded untrusted JSON; obtain runtime evidence independently<br>W:Confirm runtime stop; validate bounded probe schema and media policy<br>[W]Hashing is separate from media inspection<br>Check container, codecs, duration, dimensions, frame rate and audio"]
cj{?}
ie["W:Classify failure for H4; skip dependent processing<br>[W/D]Invalid media requires evidence; tool exit alone is insufficient<br>Downloads, temp disk and execution faults are operational"]
if["W→D:Persist source metadata under worker fence; H starts only after confirmation"]
ck{?}
ig["W:Resolve required write in H4; skip H until confirmed"]
end

subgraph gH["H. Transcode and generate attempt-specific outputs"]
ih(["H. Transcode and generate attempt-specific outputs"])
ii["W→D:Optional progress TRANSCODING<br>W:Select output renditions<br>W→P:Transcode video and audio under the enforced profile<br>W→P:Generate HLS master and rendition playlists"]
ij["W→P:Generate poster and thumbnails<br>P→W:Untrusted artifacts/result; runtime must confirm sandbox stopped<br>W:Collect only after trusted stop proof; seal safe files; reject paths/links"]
cl{?}
ik["W:Classify failure for H4; skip upload and finalization"]
il["W→D:Optional progress UPLOADING_OUTPUTS<br>W→D:Cover target/version/retry footprint before writes; quota failure uses H4"]
ac{"Each required rendition or artifact"}
im["W→S:PUT media/{mediaId}/attempts/{attemptId}/..."]
cm{?}
in["S→W:Upload successful"]
io["S→W:Upload error; required output incomplete"]
ip["W→D:Optional progress VERIFYING_OUTPUTS<br>W→S:Verify attempt output inventory<br>S→W:FOUND inventory, CONFIRMED_NOT_FOUND, or UNKNOWN<br>W:Validate HLS manifests and references"]
cn{?}
iq["W→D:Optional progress FINALIZING<br>W→D:Quota-first capture output bytes with READY/active prefix/metadata under worker fence"]
ad{?}
co["D→W:READY committed"]
ir["W:Bounded finalization retry using verified outputs; unresolved result uses H4"]
is["W:Stop; preserve outputs; H4 verifies durable continuation"]
it["W:Preserve outputs; H4 resolves transaction on primary before any retry"]
iu["W:Classify operational/output failure for H4"]
d{"Any G/H failure, cancellation or unresolved outcome"}
iv["W→D:H4 resolve transaction/state; apply worker fence and shared attempt limit<br>[W/D]Same-attempt retries do not increment count<br>Unknown outcomes cannot authorize retry events, output deletion or ACK"]
l{?}
cp["D→W:READY committed"]
iw["D→W:FAILED with creator-safe media reason"]
cq["D→W:Commit RETRYING, next-attempt time<br>and retry outbox event atomically"]
ix["D→W:FAILED with operational reason and operator review"]
iy["D→W:Durable terminal, owner, due event or L1-recoverable expired attempt"]
iz["W:Stop; preserve outputs; pause intake if DB unavailable"]
e["W:End processing context; stop local work and signal renewal to stop<br>W→D:Best-effort attempt-only closure/settlement evidence; missing proof stays UNKNOWN"]
ja["W:Coordinator settles once after local work and renewal stop"]
au{?}
nh["W→Q:ACK original or obsolete delivery"]
ni["W→Q:Reject without requeue; configured dead-letter route"]
nj["W→Q:basic.nack requeue=true multiple=false"]
end

subgraph gI["I. Creator status polling runs independently during dispatch and processing"]
jb(["I. Creator status polling runs independently during dispatch and processing"])
av{"While media is not READY or FAILED"}
jc["C→A:GET /media/{mediaId}/status<br>A:Authenticate creator<br>A→D:Read media and processing state<br>D→A:State, milestone and safe progress"]
jd["A→C:QUEUED, PROCESSING,<br>RETRYING, READY or FAILED"]
cr{?}
nk["A→C:READY with poster and video metadata"]
nl["A→C:FAILED with creator-safe error code"]
end

subgraph gJ["J. Creator reviews and publishes content"]
aw(["J. Creator reviews and publishes content"])
cs{"Creator requests publication"}
nm(["Skip"])
je["C→A:POST /content/{contentId}/publish; expectedContentVersion<br>A:Authenticate creator<br>A→D:In short transaction: authorize, lock content/version<br>and current referenced media in stable ID order<br>D→A:Current PRIMARY VIDEO, required asset states and access rules"]
ae{?}
nn["A→C:403 Forbidden"]
no["A→C:409 Publication state conflict; 404 if draft missing"]
np["A→C:422 Publication requirements not met"]
jf["A→D:Commit PUBLISHED, published_at and next content version;<br>replay keeps result; resolve commit before success<br>D→A:Content PUBLISHED"]
nq["A→C:Content published"]
end

subgraph gK["K. Scheduled upload reconciliation — independent workflow"]
jg(["K. Scheduled upload reconciliation — independent workflow"])
jh["A→D:Select unexpired INITIALIZING/INITIALIZING_RETRYABLE IDs<br>with expired/released leases; overdue reservations go to D2<br>D→A:Candidate upload IDs and expected attempt identities<br>[A/D]Exclude active leases and UPLOADING/later states<br>Abandoned history uses L discovery, never parent recovery"]
b{"Each lease-expired initialization candidate"}
ji["A→D:Claim current eligible ID: DB-time reservation valid, lease expired/released<br>Advance version/owner/lease; retain expires_at<br>D→A:Confirmed claim and exact attempt, or rejected/unknown"]
ct{?}
jj["A:Skip; reread unknown claims before work"]
cu{?}
jk["A→S:Inspect exact UploadId<br>S→A:VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
ax{?}
cv["A→D:Recover session and mark UPLOADING<br>[A/D]Init-fenced; rejected/unknown writes require reread"]
jl["A→D:Mark INITIALIZING_RETRYABLE"]
jm["[A/S]Preserve the recoverable state<br>and do not abort"]
jn["A→D:Retain for reconciliation retry"]
jo["A→S:List all multipart pages for the<br>exact attempt-specific object key<br>S→A:VERIFIED_EXISTS list,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
ay{?}
jp["A→D:Mark INITIALIZING_RETRYABLE"]
jq["[A/S]Do not infer absence<br>or delete anything"]
jr["A→D:Retain for reconciliation retry"]
js["[A/S]Never choose one and associate it<br>using the object key alone"]
jt["A→D:Under init fence recheck UploadId absent; atomically abandon,<br>set parent retryable and save exact orphan abort intents"]
cw{?}
az{"Each unassociated UploadId"}
ju["A→D:Claim exact orphan cleanup intent and reconfirm abandoned eligibility<br>A→S:Abort exact orphaned UploadId<br>S→A:Abort response<br>A→S:If settled: qualified exact re-abort/reclamation verification"]
jv["S→A:CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
jw["A→D:Finish only multipart proof; else retain under cleanup lease; never reset parent"]
jx["A:No abort; reread claim, identity and intent"]
jy["[A/D]K1/K2 writes require init fence; deadline crossed: retain observations, route D2<br>Storage results alone grant no state change/abort"]
jz["A→D:Find stale COMPLETING sessions and review-flagged sessions due for read-only checks<br>D→A:Completion candidates"]
p{"Each stale completion"}
nr(["Done"])
ka["A→D:Claim expired completion lease with DB time; advance owner version<br>Load saved generation, admission/repair state, call history and deadline"]
ba{?}
kb["A:Skip candidate, do not mutate storage"]
kc["A→D:Preserve COMPLETING and flag internal inconsistency for operator review<br>[A/S]Do not submit completion or delete without verification inputs"]
kd["D→A:Owner/version, retained generation/storage identity and admission/repair state<br>A→D:If deadline reached, persist operator-review flag<br>and stop automatic completion submissions<br>A→S:Read final object attributes<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
af{?}
ke["A:Verify size, media metadata and provider checksum against saved manifest"]
bb{?}
cx["A→D:Recover UPLOADED, quota S, job/outbox<br>[D]Fenced transaction, unique job and event<br>Clear review flag only after verified recovery"]
kf["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
kg["A→D:Keep COMPLETING and schedule non-destructive recheck"]
kh["A→D:Preserve COMPLETING and objects, retain operator review<br>Schedule only non-destructive storage checks"]
ki["A→S:Inspect exact multipart UploadId and read all part pages<br>S→A:VERIFIED_EXISTS, CONFIRMED_NOT_FOUND, or UNKNOWN"]
bc{?}
kj["A:Validate exact sizes/total S and stored manifest"]
cy{?}
kk["A→D:Close generation admission; record repair pending; read issuer/call history<br>A→S:After proven quiescence: recheck object, then multipart only if object absent<br>A→D:Set UPLOADING only with safe proof; atomically advance generation/fence and release owner"]
cz{?}
da["D→A:UPLOADING reopened for repair"]
kl["A→D:Keep COMPLETING and old manifest; reconcile without new calls"]
km["A→D:Persist call intent for saved generation and exact storage identity<br>Guard owner/version/valid lease, open admission, deadline and no review flag"]
db{?}
kn["A:Stop without issuing completion, reread guarded intent"]
ko["A→S:CompleteMultipartUpload using saved manifest and exact UploadId<br>S→A:Completion response or ambiguous transport outcome<br>A:Parse body and record call outcome, HTTP status alone is insufficient<br>A→S:Read final object attributes"]
kp["S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
bd{?}
kq["A:Verify size, metadata and checksum against saved manifest"]
dc["A→D:Recover UPLOADED, quota S, job/outbox"]
kr["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
ks["A→D:Keep COMPLETING and schedule non-destructive recheck"]
kt["A→S:Recheck final object after multipart disappearance<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
be{?}
ku["A:Verify size, metadata and checksum against saved manifest"]
dd["A→D:Recover UPLOADED, quota S, job/outbox"]
kv["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
kw["A→D:Preserve COMPLETING and unresolved call intents<br>Do not fail while an earlier request may be in flight"]
kx["A→D:Keep COMPLETING and schedule non-destructive recheck"]
ky["A→D:Preserve COMPLETING and retry non-destructive object lookup<br>[A/S]Do not inspect multipart state or delete any object"]
a["[A/D]Recovery commits, reopening and review updates are fenced<br>Failed or uncertain database commits are reread and retried idempotently<br>Missing manifest is an internal inconsistency: flag review and preserve objects"]
end

subgraph gL["L. Scheduled processing recovery and cleanup — independent workflow"]
q(["L. Scheduled processing recovery and cleanup — independent workflow"])
kz["A→D:Find expired PROCESSING candidates<br>D→A:Stale processing attempts"]
r{"Each stale processing attempt"}
la["A→D:Recheck PROCESSING, expected expired version and shared limit atomically<br>[D]DB-time expiry; no count increment<br>Resolve unknown commits on primary before repeating transitions"]
bf{?}
de["A→D:Fence expired attempt and create retry transaction<br>[D]Atomically mark RETRYING and create one due retry outbox event"]
lb["A→D:Atomically mark FAILED and persist operator-review outcome<br>Create no retry event or attempt<br>[A/Q]Recovery owns no broker delivery and cannot reject one<br>Later duplicate deliveries observe FAILED and are acknowledged"]
lc["A:Reread unknown commit; bounded backoff during outage; no uncommitted publication"]
ld["[A/S]Prefix sweeps may run while writes are unresolved; completion needs proof<br>Require abandoned/non-active target, closed writer, settled writes and a later full empty scan<br>Expiry/cancellation/timeout/quiet time cannot establish closure"]
le["A→D:Find abandoned attempt prefixes<br>D→A:Non-active attempt IDs<br>A→D:Persist deduplicated DELETE_ATTEMPT_PREFIX intents<br>only for fenced, abandoned, non-active outputs"]
s{"Each abandoned attempt"}
lf["A→D:Claim prefix cleanup intent and reconfirm fenced abandoned eligibility"]
df{?}
lg["A→S:Delete exact prefix objects/versions; inspect each result<br>S→A:Deletion response<br>A→S:Inspect all prefix pages/versions; final scan must follow settlement proof<br>S→A:CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
dg{?}
lh["A→D:Fenced quota-first finish; recheck abandonment/active refs/scan proof; credit proven holds"]
li["A→D:Retain intent; repeat sweeps with backoff; flag prolonged uncertainty"]
lj["A→D:Retain intent for reconciliation without deleting"]
lk["A→D:Claim due typed cleanup intents with a cleanup lease<br>[D]Includes cancellation, expiration, initialization orphans,<br>FAILED original deletions and abandoned output prefixes<br>D→A:Operation, exact target, cleanup identity and lease"]
t{"Each leased cleanup intent"}
ll["A→D:Reconfirm cleanup lease and target eligibility"]
dh{?}
lm["A→D:Preserve intent for reconciliation, do not delete or abort"]
bg{?}
ln["A→S:Abort exact provider, bucket, key and UploadId<br>A→S:If settled: qualified exact re-abort/reclamation verification"]
lo["A→S:Delete exact positively identified invalid object and version<br>A→S:Inspect that exact object or version"]
lp["A→S:Delete only abandoned/non-active prefix objects/versions<br>A→S:Full prefix scan; require prior writer-settlement proof to finish"]
bh["S→A:CONFIRMED_NOT_FOUND, VERIFIED_EXISTS, or UNKNOWN"]
di{?}
lq["A→D:Quota-first fenced intent/session gate; credit proven holds<br>[D]Only complete session gate permits ABORTED or EXPIRED<br>Other states stay unchanged; cleanup never republishes media"]
lr["A→D:Retain intent with bounded backoff and last outcome<br>Do not treat timeout or unknown result as deletion"]
ls["A→D:Claim separate abandoned-ID discovery lease, including D2-retired no-ID attempts<br>A→S:List all multipart pages for exact abandoned keys; include late UploadIds<br>S→A:Exact orphan UploadIds, confirmed absence, or UNKNOWN<br>A→D:Discovery-fenced: confirm abandonment, save exact abort intents<br>No parent reset; retain until all prior senders/creates conclusively closed"]
ns["A→D:Scheduled session/quota-release recheck, even for terminal parents/no due intents;<br>session gate; proof-only quota credit under ledger/proof guards<br>S:Lifecycle rule aborts old incomplete multipart uploads<br>[S]Final safety net for orphaned<br>multipart uploads<br>A→D:Archive old published outbox events<br>A→D:Report dead-letter jobs and durable operator-review outcomes<br>[A/S]Database state, S3 objects, processing attempts,<br>outbox events and RabbitMQ messages are reconciled idempotently"]
end

lt-->dj
dj-->dk
dk-->dl
dl-->dm
dm-->dn
dn-->do
do-->lu
dp-->dq
dq-->dr
dr-->ag
ag-->bj
bj-->|Authentication or authorization fails|lv
bj-->|Creator authorized|ds
ds-->bk
bk-->|"Invalid file/quota, or unqualified new admission/init"|lw
bk-->|Request valid|dt
dt-->v
v-->|"Idempotency or new-draft preconditions rejected"|du
du-->lx
v-->|"Existing usable/completed or overdue/pending/terminal reservation"|dv
dv-->ly
v-->|Unexpired reservation and initialization lease active|dw
dw-->lz
v-->|New or retryable initialization claimed|dx
dx-->dy
dy-->ah
ah-->|S3 initialization fails or outcome is unknown|dz
dz-->ea
ah-->|S3 initialization fails permanently|eb
eb-->ma
ah-->|S3 upload created|ec
ec-->ai
ai-->|Database acknowledges update|ed
ed-->ee
ai-->|Initialization save rejected by fencing|ef
ef-->mb
ai-->|Database response is absent or ambiguous|eg
eg-->w
w-->|Exact UploadId saved for current unexpired UPLOADING attempt|eh
eh-->ei
w-->|"Obsolete/overdue/pending or another active owner"|ej
ej-->mc
w-->|"UploadId absent; init fence permits abandonment"|ek
ek-->bl
bl-->|"Qualified multipart settlement/reclamation confirmed"|el
bl-->|Abort or multipart proof unresolved|em
el-->bm
em-->bm
w-->|PostgreSQL reread is unavailable|en
en-->md
m-->h
h-. "Done; Parts ready; complete" .->j
h-->|Run|eo
eo-->x
x-->|Session unauthorized|ep
x-->|"Session expired, aborted, or failed"|eq
x-->|"State/byte-enforcement/quota-hold preconditions unmet"|er
x-->|Session active|es
es-->et
et-->n
n-->|Done|ez
n-->|Run|eu
eu-->aj
aj-->|Part accepted|ev
aj-->|Confirmed permission expiry|ew
ew-->ex
aj-->|Other upload error|ey
ev-->|Recheck|n
ex-->|Recheck|n
ey-->|Recheck|n
ep-->|Recheck|h
eq-->|Recheck|h
er-->|Recheck|h
ez-->|Recheck|h
fa-->bn
bn-->|No|me
bn-->|Yes|fb
fb-->fc
fc-->fd
fd-->fe
fe-->bo
bo-->|Selected file does not match|mf
bo-->|Selected file matches|ak
ak-->|Done|fg
ak-->|Run|ff
ff-->|Recheck|ak
fg-->fh
fh-->fi
fi-->fj
fj-->al
al-. "Done; Parts ready; complete" .->j
al-->|Run|fk
fk-->|Recheck|al
y-->mg
y-->bp
bp-->|No|mh
bp-->|Yes|fl
fl-->z
z-->|Cancellation commit confirmed|fm
fm-->bq
bq-->|Known eligible exact UploadId|fn
fn-->am
am-->|"Qualified multipart settlement/reclamation confirmed"|fo
fo-->br
am-->|"VERIFIED_EXISTS"|fp
fp-->bs
am-->|UNKNOWN or multipart proof incomplete|fq
fq-->bt
bq-->|No known UploadId|fr
fr-->bu
z-->|Session is COMPLETING or UPLOADED|fs
fs-->ft
z-->|Session already pending or terminal|fu
fu-->fv
z-->|Claim changed or commit unknown|fw
fw-->fx
br-->i
bs-->i
bt-->i
bu-->i
ft-->i
fv-->i
fx-->i
y-->bv
bv-->|No|mi
bv-->|Yes|fy
fy-->aa
aa-->|Done|mj
aa-->|Run|fz
fz-->bw
bw-->|Transition accepted|ga
bw-->|"State/attempt changed or commit unknown"|gb
ga-->|Recheck|aa
gb-->|Recheck|aa
j-->gc
gc-->k
k-->|Upload already UPLOADED or processing|mk
k-->|"Overdue UPLOADING or CANCEL_PENDING/EXPIRE_PENDING/ABORTED/EXPIRED/FAILED"|ml
k-->|Submitted manifest conflicts with active saved manifest|mm
k-->|Another completion attempt is active|mn
k-->|Review flag set or reconciliation deadline reached|gd
gd-->mo
k-->|Completion claim acquired|ge
ge-->an
an-->|FOUND|gf
gf-->ao
ao-->|Verification is VALID|gg
gg-->gh
gh-->bx
bx-->|Recovery transaction succeeds|gi
gi-->gj
bx-->|Recovery transaction fails|gk
gk-->gl
ao-->|Verification is INVALID|gm
gm-->mp
ao-->|Verification is UNKNOWN|gn
gn-->mq
an-->|"CONFIRMED_NOT_FOUND"|ap
ap-->|Done|aq
ap-->|Run|go
go-->|Recheck|ap
aq-->|Multipart lookup or sizes UNKNOWN|gp
gp-->mr
aq-->|"Multipart upload is CONFIRMED_NOT_FOUND"|gq
gq-->ar
ar-->|Recheck FOUND and verification is VALID|gr
gr-->by
by-->|Recovery transaction succeeds|gs
by-->|Recovery transaction failed or outcome unknown|gt
ar-->|Recheck FOUND and verification is INVALID|gu
gu-->ms
ar-->|Recheck absent or lookup or verification UNKNOWN|gv
gv-->mt
aq-->|"Multipart upload is VERIFIED_EXISTS"|gw
gw-->bz
bz-->|"Parts missing/invalid or repair already pending"|gx
gx-->ca
ca-->|"Reopening committed; proof valid, object absent and multipart live"|gy
ca-->|Reopen gate not satisfied or database outcome unresolved|gz
gz-->mu
bz-->|Parts valid|ha
ha-->cb
cb-->|"Completion-call guard rejected or database outcome unknown"|hb
hb-->mv
cb-->|"Completion-call intent confirmed"|hc
hc-->hd
hd-->as
as-->|FOUND and verification is VALID|he
he-->cc
cc-->|Transaction succeeds|hf
hf-->hg
cc-->|Transaction fails after S3 success|hh
hh-->hi
as-->|FOUND and verification is INVALID|hj
hj-->mw
as-->|Object absent or lookup or verification UNKNOWN|hk
hk-->mx
an-->|UNKNOWN|hl
hl-->my
c-->f
f-->|Done|mz
f-->|Run|hm
hm-->ab
ab-->|Positive publisher confirm and no mandatory return|cd
cd-->hn
hn-->ce
ce-->|Dispatcher crashes before marking published|ho
ce-->|Published state saved|hp
ab-->|Mandatory return reports unroutable message|hq
ab-->|Publisher sends NACK|hr
ab-->|Confirm timeout or connection loss|hs
ho-->|Recheck|f
hp-->|Recheck|f
hq-->|Recheck|f
hr-->|Recheck|f
hs-->|Recheck|f
ht-->hu
hu-->g
g-->|Admission unavailable or claim unresolved after bounded recovery|na
g-->|Job already READY or permanently FAILED|nb
g-->|Another worker owns a valid lease|nc
g-->|Confirmed expired PROCESSING attempt recoverable by L1|nd
g-->|"Job not due or durably quota-deferred"|ne
g-->|Attempt limit exhausted before claim|hv
hv-->cf
cf-->|Failure commit confirmed after bounded resolution|nf
cf-->|Failed or unresolved database outcome|ng
g-->|Job claim acquired|hw
hw-->cg
cg-->|"Independent lease-renewal routine"|hx
hx-->o
o-->|Done|ci
o-->|Run|hy
hy-->at
at-->|Renewal accepted|hz
at-->|"Transient failure within operation, attempt and safe lease budgets"|ia
at-->|Ownership lost or stop cutoff reached|ib
hz-->|Recheck|o
ia-->|Recheck|o
ib-->|Recheck|o
ci-->ch
cg-->|Fenced processing attempt|ic
ic-->id
id-->cj
cj-->|"Invalid source or read/inspection/required-write failure"|ie
cj-->|Source inspection accepted|if
if-->ck
ck-->|"Source-metadata commit failed or unresolved"|ig
ck-->|"Source-metadata commit confirmed"|ih
ih-->ii
ii-->ij
ij-->cl
cl-->|"Generation, containment or output validation fails, or attempt cancelled"|ik
cl-->|"Generation succeeds; sandbox stopped and outputs accepted"|il
il-->ac
ac-->|Done|ip
ac-->|Run|im
im-->cm
cm-->|Artifact stored|in
cm-->|Storage failure|io
in-->|Recheck|ac
io-->|Recheck|ac
ip-->cn
cn-->|Inventory FOUND and all required outputs verify|iq
iq-->ad
ad-->|READY commit confirmed|co
ad-->|Confirmed rollback and same attempt remains authorized|ir
ad-->|Confirmed ownership rejection|is
ad-->|Commit response lost or database error|it
cn-->|"Output absent, invalid, or lookup UNKNOWN"|iu
ie-->d
ig-->d
ik-->d
co-->d
ir-->d
is-->d
it-->d
iu-->d
d-->|No|e
d-->|Yes|iv
iv-->l
l-->|READY confirmed by resolution|cp
l-->|"Permanent invalid-media failure committed"|iw
l-->|Current retryable failure and retry transaction committed|cq
l-->|"Permanent operational failure, budget breach or exhausted limit committed"|ix
l-->|Confirmed terminal duplicate or recoverable stale ownership|iy
l-->|"Database/ownership outcome remains unresolved after bounded recovery"|iz
cp-->e
iw-->e
cq-->e
ix-->e
iy-->e
iz-->e
e-->ch
e-. "Attempt context ends: stop renewal" .->ci
ch-->ja
ja-->au
au-->|"READY, media failure, retry or durable duplicate/continuation confirmed"|nh
au-->|"Operational FAILED and operator-review commit confirmed"|ni
au-->|No confirmed durable disposition|nj
jb-->av
av-->|Done|cr
av-->|Run|jc
jc-->jd
jd-->|Recheck|av
cr-->|Processing completed|nk
cr-->|Processing failed|nl
aw-->cs
cs-->|No|nm
cs-->|Yes|je
je-->ae
ae-->|Creator lacks publishing permission|nn
ae-->|"Non-replay: stale/non-DRAFT, invalid PRIMARY or required media unusable/not READY"|no
ae-->|"Non-replay: content metadata or access rules invalid"|np
ae-->|"Publication valid, or matching already-PUBLISHED replay"|jf
jf-->nq
jg-->jh
jh-->b
b-->|Done|jy
b-->|Run|ji
ji-->ct
ct-->|Claim rejected or outcome unknown|jj
ct-->|Recovery claim confirmed|cu
cu-->|Database stores an exact UploadId|jk
jk-->ax
ax-->|"VERIFIED_EXISTS"|cv
ax-->|"CONFIRMED_NOT_FOUND"|jl
ax-->|UNKNOWN|jm
jm-->jn
cu-->|Database has no UploadId|jo
jo-->ay
ay-->|"CONFIRMED_NOT_FOUND"|jp
ay-->|UNKNOWN|jq
jq-->jr
ay-->|"VERIFIED_EXISTS with orphan UploadIds"|js
js-->jt
jt-->cw
cw-->|Abandonment and cleanup intents confirmed|az
az-->|Done|jw
az-->|Run|ju
ju-->jv
jv-->|Recheck|az
cw-->|Guard rejected or database outcome unknown|jx
jj-->|Recheck|b
cv-->|Recheck|b
jl-->|Recheck|b
jn-->|Recheck|b
jp-->|Recheck|b
jr-->|Recheck|b
jw-->|Recheck|b
jx-->|Recheck|b
jy-->jz
jz-->p
p-->|Done|nr
p-->|Run|ka
ka-->ba
ba-->|Another completion owner has a valid lease or claim lost|kb
ba-->|Stored completion manifest is missing|kc
ba-->|Recovery claim acquired|kd
kd-->af
af-->|FOUND|ke
ke-->bb
bb-->|Verification is VALID|cx
bb-->|Verification is INVALID|kf
bb-->|Verification is UNKNOWN|kg
af-->|"CONFIRMED_NOT_FOUND and operator-review flag set"|kh
af-->|"CONFIRMED_NOT_FOUND and automatic recovery permitted"|ki
ki-->bc
bc-->|"VERIFIED_EXISTS with known part sizes"|kj
kj-->cy
cy-->|"Parts missing/invalid or repair already pending"|kk
kk-->cz
cz-->|"Reopening committed; proof valid, object absent and multipart live"|da
cz-->|Reopen gate not satisfied or database outcome unresolved|kl
cy-->|Stored manifest is valid|km
km-->db
db-->|"Completion-call guard rejected or database outcome unknown"|kn
db-->|"Completion-call intent confirmed"|ko
ko-->kp
kp-->bd
bd-->|FOUND and verification is VALID|kq
kq-->dc
bd-->|FOUND and verification is INVALID|kr
bd-->|Absent or lookup or verification UNKNOWN|ks
bc-->|"Multipart upload is CONFIRMED_NOT_FOUND"|kt
kt-->be
be-->|Recheck FOUND and verification is VALID|ku
ku-->dd
be-->|Recheck FOUND and verification is INVALID|kv
be-->|Absent or lookup or verification UNKNOWN|kw
bc-->|Multipart lookup or sizes UNKNOWN|kx
af-->|Object lookup is UNKNOWN|ky
cx-->a
kf-->a
kg-->a
kh-->a
da-->a
kl-->a
kn-->a
dc-->a
kr-->a
ks-->a
dd-->a
kv-->a
kw-->a
kx-->a
ky-->a
kb-->|Recheck|p
kc-->|Recheck|p
a-->|Recheck|p
q-->kz
kz-->r
r-->|Done|ld
r-->|Run|la
la-->bf
bf-->|Retries remain under the shared limit|de
bf-->|Attempt limit exhausted|lb
bf-->|"State/lease changed or recovery outcome unresolved"|lc
de-->|Recheck|r
lb-->|Recheck|r
lc-->|Recheck|r
ld-->le
le-->s
s-->|Done|lk
s-->|Run|lf
lf-->df
df-->|Prefix cleanup lease and abandoned eligibility confirmed|lg
lg-->dg
dg-->|"Prefix absent in full post-settlement scan; closure proof confirmed"|lh
dg-->|"Objects remain, storage UNKNOWN or writer settlement unproven"|li
df-->|Prefix lease lost or eligibility unknown|lj
lh-->|Recheck|s
li-->|Recheck|s
lj-->|Recheck|s
lk-->t
t-->|Done|ls
t-->|Run|ll
ll-->dh
dh-->|"Target is active, ownership changed, or eligibility unknown"|lm
dh-->|Cleanup target eligible|bg
bg-->|"Operation is ABORT_MULTIPART"|ln
bg-->|"Operation is DELETE_OBJECT"|lo
bg-->|"Operation is DELETE_ATTEMPT_PREFIX"|lp
ln-->bh
lo-->bh
lp-->bh
bh-->di
di-->|"Absence and applicable multipart/prefix settlement proof confirmed"|lq
di-->|Storage unresolved or prefix settlement proof missing|lr
lm-->|Recheck|t
lq-->|Recheck|t
lr-->|Recheck|t
ls-->ns
u-. "New upload" .->dp
u-. "Resume selected" .->fa
u-. "Cancel requested" .->y
u-. "Complete requested" .->j
u-. "View progress" .->jb
u-. "Publish requested" .->aw
bi-. "Scheduled expiration" .->y
bi-. "Due work" .->c
bi-. "Due work" .->jg
bi-. "Due work" .->q
ee-. "UPLOADING" .->m
ei-. "UPLOADING" .->m
ea-. "Retry upload; skip draft creation" .->ag
bm-. "Retry upload; skip draft creation" .->ag
gj-. "Outbox event due" .->c
gs-. "Outbox event due" .->c
hg-. "Outbox event due" .->c
gy-. "Creator supplies missing parts" .->m
gl-. "Client retries completion" .->j
gt-. "Client retries completion" .->j
hi-. "Client retries completion" .->j
cd-. "Broker delivers accepted message" .->ht
cq-. "Retry outbox due" .->c
co-. "If attached, review current draft" .->aw
cp-. "If attached, review current draft" .->aw
cv-. "Continue upload" .->m
da-. "Reopened: repair allowed" .->m
cx-. "Recovered outbox due" .->c
dc-. "Recovered outbox due" .->c
dd-. "Recovered outbox due" .->c
de-. "Retry outbox due" .->c
bs-. "Scheduled abort cleanup" .->q
bt-. "Scheduled abort cleanup" .->q
bu-. "Scheduled abort cleanup" .->q
br-. "Cleanup pending" .->q
class lt,dj,dk,dl,dm,dn,do,lu,ez,fb,mg,i,gg,ho,hw,jm,jq,js,jy,a,ld,nt,nu,nv,nw,nx,ny,nz,oa,ob,oc,od n;
class bj,bk,v,ah,ai,w,bl,h,x,n,aj,bn,bo,ak,al,bp,z,bq,am,bv,aa,bw,k,an,ao,bx,ap,aq,ar,by,bz,ca,cb,as,cc,f,ab,ce,g,cf,o,at,cj,ck,cl,ac,cm,cn,ad,d,l,au,av,cr,cs,ae,b,ct,cu,ax,ay,cw,az,p,ba,af,bb,bc,cy,cz,db,bd,be,r,bf,s,df,dg,t,dh,bg,di d;
class dp,m,fa,y,j,c,ht,ih,jb,aw,jg,q,u,bi e;
class me,mh,mi,mj,mz,nm,nr c;
class cg,ch p;
```

## Rebuild or verify

Run `node video-upload-lifecycle/scripts/build-master-flowchart.mjs` from the repository root to regenerate this chart and its coverage report. Add `--check` to verify both files without changing them. The generator rejects unrecognized syntax, undefined participants, unmatched control blocks, missing process letters, missing handoff targets, or uncovered source statements.
