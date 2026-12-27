# Complete master video upload flowchart

[Overview and process index](README.md) · [Original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md) · [Source coverage](MASTER_FLOWCHART_COVERAGE.md)

MinIO is the intended storage provider, using its S3-compatible API. Distribution, versions and deployment remain deferred; this provider choice does not resolve the [four open follow-up findings](README.md#open-follow-up-audit) or establish verified MinIO behavior.

Follow-up finding 1 has an [exact part-size control](b-upload-parts.md#enforced-part-size-contract) specified; real MinIO/SDK qualification remains pending. New admission/initialization and part permissions fail closed until qualified. Finding 2 has an [atomic quota contract](a-initialize-upload.md#platform-quota-contract) specified; implementation and database acceptance tests are pending. Finding 3 has an [initialization-expiry contract](README.md#initialization-reservation-expiry-contract) specified; implementation and database/storage race tests are pending. Finding 4 has a [multipart cleanup completion contract](README.md#multipart-cleanup-completion-contract) specified; MinIO qualification and runtime tests are pending. Multipart absence alone cannot finish cleanup or release quota.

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

subgraph gRULES["Entry points, rules and deferred configuration"]
aa["[A/S]Storage lookups return FOUND or VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN<br>UNKNOWN never proves absence or authorizes deletion"]:::n
ab["[A/D]Completion writes require owner/version, DB-time unexpired lease and eligible state<br>Reclaim only expired leases; fencing cannot cancel issued storage requests"]:::n
ac["[A/D]Immutable manifest generation: ordered parts/ETags/checksums, admitted S/P and metadata,<br>provider/bucket/key/UploadId; reclaim advances ownership version only<br>Call history covers every issuer/version and SDK send; repair closes admission<br>Reopen needs closed issuers, non-successful settled calls and fresh absent object/live multipart<br>Unknown stays COMPLETING; retain old generations and proof"]:::n
ad["[A/S]Cleanup intents are durable and deduplicated by operation and exact target<br>ABORT_MULTIPART uses provider, bucket, key and UploadId<br>DELETE_OBJECT uses provider, bucket, key and object version when applicable<br>DELETE_ATTEMPT_PREFIX uses provider, bucket, prefix and attempt identity"]:::n
ae["[A/D]Persist intent with state before deletion/abort; unknown commit: primary resolve first<br>Multipart finish needs closed permissions, qualified settled writes and post-settlement reclamation<br>Keep missing proof pending even on NoSuchUpload; no timeout/empty-scan shortcut<br>Quota: platform-first ledger/state; capture S/outputs; proof-only release"]:::n
af["[A/D]Parent: init ID/version/owner/lease; fixed expires_at<br>History: immutable ID/provider/bucket/key; observed UploadIds"]:::n
ag["[A/D]Init fence: current ID/version/owner/state; DB-time lease and expires_at valid<br>Retry atomically abandons old ID, switches new ID/key and advances ownership<br>Irreversible abandonment; never extend expires_at"]:::n
ah["[A/S]Selection is not ownership; no transaction spans storage calls<br>History cannot promote/reset parent<br>Init abort needs durable abandonment and exact-target intent"]:::n
oz(["Creator<br>Start/resume/cancel/complete/poll/publish"]):::e
pa(["Schedules<br>Dispatch/upload/processing recovery"]):::e
pb["Creator Studio video upload.<br>Browser → private MinIO (S3 API).<br>API: authorization/upload state/jobs/recovery.<br>Entitlement/HLS playback: separate lifecycle."]:::n
pc["C = Creator Browser<br>A = Backend API<br>D = PostgreSQL<br>S = MinIO (S3 API)<br>O = Outbox Dispatcher<br>Q = RabbitMQ<br>W = Trusted Worker Coordinator<br>P = Isolated Media Tools"]:::n
pd["Opaque ETags.<br>Worker SHA-256: canonical full-object integrity.<br>ffprobe: media structure.<br>Through publication; recovery for incomplete states."]:::n
pe["Status: Proposed architecture. This describes the intended end-to-end lifecycle and is not implemented yet."]:::n
pf["the MinIO-supported multipart checksum algorithm and capabilities;"]:::n
pg["the byte ranges and sample size used by the browser resume fingerprint;"]:::n
ph["lease durations, renewal intervals and reconciliation windows based on measured processing times;"]:::n
pi["a finite fixed reservation lifetime from first admission, never extended by retry/recovery/resume;"]:::n
pj["one maximum total processing-attempt count and retry backoff policy;"]:::n
pk["cleanup retry schedules and the internal operator-review reporting destination; and"]:::n
pl["RabbitMQ exchange, queue, and routing-key names."]:::n
end

subgraph gA["A. Initialize upload"]
ai(["A. Initialize upload"]):::e
aj["C→A:POST /platforms/{platformId}/content; idempotency key<br>A→D:Authorized idempotent VIDEO DRAFT creation/replay<br>D→A:Content ID/state/version or error"]
ak["A→C:Draft identity; stop if not editable<br>[A/D]Draft edits require current version; detachment/deletion retain media<br>Workers never restore links or publish"]
al["C→A:POST /platforms/{platformId}/uploads<br>[C]Filename, size, type, resume fingerprint inputs,<br>contentId, expectedContentVersion, upload idempotency key<br>A:Authenticate creator session<br>A→D:Load platform ownership and permissions<br>D→A:Owner or permitted operator"]
am{?}:::d
an["A→C:401 or 403"]
ao["A:Validate file/size; qualify new admission/init and new-only quota"]
ap{?}:::d
aq["A→C:413/422 invalid input; 503 unqualified, no new upload"]
ar["A:Hash initialization request<br>A→D:Quota-first reserve/load; new: VIDEO DRAFT/version;<br>replay never restores links<br>[D]Unique platform ID<br>+ idempotency key<br>+ request hash"]
as{?}:::d
at["D→A:Request/hash, permission, draft or version conflict"]
au["A→C:409 conflict, 404 missing draft or 403 denied"]
av["D→A:Existing upload and current state"]
aw["A→C:Existing session or terminal result"]
ax["D→A:Initialization already in progress"]
ay["A→C:202 Initialization pending"]
az["D→A:Reserved media ID and upload ID,<br>initialization transaction still open<br>A:Generate unique initialization attempt ID<br>A:Build attempt-specific private object key<br>[A]originals/{platformId}/{mediaId}/<br>{initializationAttemptId}/source<br>A→D:Commit: init-fenced abandon/switch ID/key/version/lease;<br>new: fixed DB-time expires_at, S+O hold, media/upload, S/P, required PRIMARY, next content version"]
ba["D→A:Committed attempt ID/key, init version, owner and expiry<br>[A/D]A retry uses the same idempotency key<br>but creates a new attempt ID and object key<br>[A/D]Close transactions before replies/storage; confirm qualification/fence before dispatch<br>Unknown commit: primary resolve, no storage<br>Overdue: D2; preserve late IDs, no init/save<br>A→S:CreateMultipartUpload<br>[A]Attempt-specific object key<br>and configured checksum algorithm"]
bb{?}:::d
bc["S→A:Retryable or ambiguous result<br>A→D:Preserve attempt; init-fenced INITIALIZING_RETRYABLE and lease release"]
bd["A→C:Retry with the same idempotency key"]
be["S→A:Non-retryable initialization error<br>A→D:Init-fenced initialization FAILED"]
bf["A→C:Terminal initialization failure"]
bg["S→A:Exact S3 UploadId<br>A→D:Atomically save exact attempt/UploadId and init-fenced UPLOADING"]
bh{?}:::d
bi["D→A:Session UPLOADING"]
bj["A→C:Upload/media IDs, reserved content version, part size/expiry"]
bk["A→D:Save late UploadId in history<br>If abandoned, save exact ABORT_MULTIPART intent<br>[A/S]No abort of active attempts; no parent reset<br>Unknown save: reconcile"]
bl["A→C:Current pending/unavailable state"]
bm["D→A:Commit outcome unknown<br>A→D:Serialized primary reread: resolve prior save before abandonment"]
bn{?}:::d
bo["D→A:Session UPLOADING"]
bp["A→C:Upload/media IDs, reserved content version, part size/expiry"]
bq["A→D:Save history; cleanup only if abandoned<br>No parent overwrite/active-attempt abort"]
br["A→C:Current pending/unavailable state"]
bs["D→A:Attempt has no UploadId<br>A→D:Atomically abandon under init fence, set parent retryable,<br>persist exact ABORT_MULTIPART intent<br>A→S:Exact abort and qualified multipart cleanup gate"]
bt{?}:::d
bu["S→A:Post-settlement exact storage reclaimed<br>A→D:Finish confirmed cleanup intent; never reset parent"]
bv["S→A:Cleanup unresolved<br>A→D:Retain historical cleanup pending; never reset parent"]
bw["A→C:Retry with the same idempotency key"]
bx["D→A:Reservation state unknown<br>[A/S]Preserve the S3 upload<br>Do not abort or guess<br>A→D:Best-effort flag for reconciliation"]
by["A→C:202 Initialization pending"]
end

subgraph gB["B. Request signed URLs and upload parts"]
bz(["B. Request signed URLs and upload parts"]):::e
ca{"Each batch of required parts"}:::d
cb(["Done"]):::c
cc["C→A:POST /uploads/{uploadId}/parts/urls<br>[C]Requested part numbers<br>A:Authenticate creator<br>A→D:Load and authorize upload session<br>D→A:Session state and ownership"]
cd{?}:::d
ce["A→C:403 Forbidden"]
cf["A→C:Upload session unavailable"]
cg["A→C:Current state or 503; no part URL"]
ch["A:Validate part range; derive exact bytes<br>A→D:Before URL reply: commit exact permission scope/absolute expiry and proof revision<br>Guard open admission; unknown commit: no URL"]
ci["A→C:Size-bound URLs/expectedBytes/headers; expiry capped at reservation deadline; invalid range: 400"]
cj{"Each part, possibly in parallel"}:::d
ck(["Done"]):::c
cl["C→S:PUT exact bytes/checksum"]
cm{?}:::d
cn["S→C:ETag and checksum result<br>[C]Store part number, opaque ETag,<br>and checksum locally"]
co["S→C:Permission expired<br>C→A:Request replacement URL"]
cp["A→C:Same-size B1 URL"]
cq["S→C:Upload error<br>[C]Transient: retry with backoff<br>Size/validation: stop unchanged retries"]
cr["[C]Calculate and display<br>browser-side upload progress"]:::n
end

subgraph gC["C. Resume interrupted upload — independent optional path"]
cs(["C. Resume interrupted upload — independent optional path"]):::e
ct{"Browser closed or connection interrupted"}:::d
cu(["Skip"]):::c
cv["[D]Session remains UPLOADING"]:::n
cw["C→A:GET /uploads/incomplete<br>A:Authenticate creator<br>A→D:Find creator's unexpired UPLOADING sessions<br>D→A:Incomplete upload sessions"]
cx["A→C:Resume options<br>[C]Creator selects original file again"]
cy["C→A:POST /uploads/{uploadId}/resume<br>[C]Size, lastModified and sampled SHA-256<br>from beginning, middle and end<br>Filename is informational<br>A→D:Authorize unexpired UPLOADING; load fingerprint/session<br>D→A:Fingerprint, key, UploadId, part size<br>A:Compare resume fingerprint<br>with the stored fingerprint<br>[A]Fingerprint prevents accidental mismatch<br>It is not an integrity guarantee"]
cz{?}:::d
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

subgraph gD["D. Cancel or expire upload — independent terminal paths"]
dl(["D. Cancel or expire upload — independent terminal paths"]):::e
dm["[A/D]Session gate: all intents done, discovery settled, no late targets<br>Serialize on parent; only then terminal and cleanup_pending=false<br>Else pending, cleanup_pending=true; resolve unknown commits on primary"]:::n
dn{"Creator requests cancellation"}:::d
do(["Skip"]):::c
dp["C→A:DELETE /uploads/{uploadId}<br>A:Authenticate creator<br>A→D:CANCEL_PENDING; close part admission and advance proof revision<br>[D]Set cleanup_pending = true<br>Persist ABORT_MULTIPART intent in the same transaction"]
dq{?}:::d
dr["D→A:Session reserved for cancellation<br>A→S:Abort exact UploadId under confirmed cleanup claim<br>S→A:Abort response<br>A→S:If settled: qualified exact re-abort/reclamation verification"]
ds{?}:::d
dt["S→A:Post-settlement exact storage reclaimed<br>A→D:Quota-first intent/session gate for ABORTED; proof-only credit"]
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
eg["A→D:Find INITIALIZING/INITIALIZING_RETRYABLE/UPLOADING past fixed expires_at<br>D→A:Expiration candidates"]
eh{"Each expiration candidate"}:::d
ei(["Done"]):::c
ej["A→D:Recheck ID/version/state/deadline; EXPIRE_PENDING, invalidate init owner,<br>close part admission, advance proof revision, cleanup_pending=true<br>[D]Abandon current init only; retain history/unresolved creates<br>Known IDs: exact abort intents; unknown: discovery<br>Active lease never extends deadline; exclude COMPLETING; no automatic quota release"]
ek{?}:::d
el["D→A:Session reserved for expiration<br>A:L3: D3 for known IDs; discovery otherwise<br>Full session gate for EXPIRED; unknown stays pending"]
em["D→A:Reread/reselect on primary; honor newer state<br>No cleanup without confirmed intent/claim"]
end

subgraph gE["E. Complete, recover, and verify upload"]
en(["E. Complete, recover, and verify upload"]):::e
eo["C→A:POST /uploads/{uploadId}/complete<br>[C]Ordered part numbers,<br>opaque ETags and part checksums<br>A:Authenticate creator and validate manifest syntax<br>A→D:Authorize and claim completion; save manifest/hash for a new generation<br>[D]Guard unexpired UPLOADING to COMPLETING, or reclaim expired COMPLETING lease<br>Advance owner version; retain saved generation and admission/repair state<br>Record owner, lease expiry and separate reconciliation deadline; D2 excludes COMPLETING<br>D→A:State, saved manifest/storage identity,<br>generation, owner version and admission/repair/review state"]
ep{?}:::d
eq["A→C:Existing media ID and status"]
er["A→C:Upload cannot be completed"]
es["A→C:409 Completion manifest conflict"]
et["A→C:202 Completion pending"]
eu["A→D:Keep COMPLETING and durably flag operator review<br>Stop automatic completion submissions, retain objects"]
ev["A→C:202 Completion pending"]
ew["A→S:Read final object attributes<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ex{?}:::d
ey["A:Verify size, media metadata,<br>and provider checksum against saved manifest"]
ez{?}:::d
fa["[A/S]Previous S3 completion succeeded<br>but database update did not"]:::n
fb["A→D:Capture S; recover upload/job/outbox<br>[D]Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
fc{?}:::d
fd["D→A:Recovery committed"]
fe["A→C:202 Media QUEUED"]
ff["D→A:Commit failed or response lost<br>[A/D]Preserve object and reread database outcome<br>Reconciliation retries the idempotent transaction"]
fg["A→C:503 Retry completion request"]
fh["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
fi["A→C:Upload verification failed"]
fj["A→D:Keep COMPLETING and schedule reconciliation"]
fk["A→C:202 Completion pending"]
fl{"Until every ListParts page is read or lookup becomes inconclusive or absent"}:::d
fm(["Done"]):::c
fn["A→S:ListParts with continuation marker<br>S→A:VERIFIED_EXISTS page,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
fo{?}:::d
fp["A→D:Keep COMPLETING and schedule reconciliation"]
fq["A→C:202 Completion pending"]
fr["A→S:Recheck final object after multipart disappearance<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
fs{?}:::d
ft["A:Verify size, metadata and checksum against saved manifest<br>A→D:Capture S; recover upload/job/outbox<br>[D]Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
fu{?}:::d
fv["A→C:202 Media QUEUED"]
fw["A→C:503 Retry completion request"]
fx["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
fy["A→C:Upload verification failed"]
fz["A→D:Keep COMPLETING and record unresolved completion outcome<br>An older storage request may still be in flight"]
ga["A→C:202 Completion pending"]
gb["A:Validate part count/order, exact sizes/total S,<br>ETags/checksums against plan/manifest"]
gc{?}:::d
gd["A→D:Close generation admission; record repair pending; read issuer/call history<br>A→S:After proven quiescence: recheck object, then multipart only if object absent<br>A→D:Set UPLOADING only with safe proof; atomically advance generation/fence and release owner"]
ge{?}:::d
gf["A→C:Missing or invalid parts"]
gg["A→D:Keep COMPLETING and old manifest; reconcile without new calls"]
gh["A→C:202 Completion pending"]
gi["A→D:Persist call intent for saved generation and exact storage identity<br>Guard owner/version/valid lease, open admission, deadline and no review flag"]
gj{?}:::d
gk["A:Stop without issuing storage completion<br>Reread ownership and call-intent state"]
gl["A→C:202 Completion pending"]
gm["A→S:CompleteMultipartUpload using saved manifest and exact UploadId<br>S→A:Completion response or ambiguous transport outcome<br>A:Parse response body, do not trust HTTP status alone<br>Record definitive or ambiguous call outcome<br>A→S:Read final object attributes"]
gn["S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
go{?}:::d
gp["A:Verify size, metadata and provider checksum<br>A→D:Capture S; commit upload/job/outbox<br>[D]Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
gq{?}:::d
gr["D→A:Transaction committed"]
gs["A→C:202 Media QUEUED"]
gt["D→A:Commit failed or response lost<br>A:Preserve object and reread database outcome"]
gu["A→C:503 Retry completion request"]
gv["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
gw["A→C:Upload verification failed"]
gx["A→D:Keep COMPLETING and schedule reconciliation<br>Do not infer failure from disappearance or timeout"]
gy["A→C:202 Completion pending"]
gz["A→D:Keep COMPLETING and schedule reconciliation<br>[A/S]Do not inspect multipart state<br>or delete after an unknown object lookup"]
ha["A→C:202 Completion pending"]
end

subgraph gF["F. Dispatch processing job through transactional outbox"]
hb(["F. Dispatch processing job through transactional outbox"]):::e
hc{"Each due publishable outbox event"}:::d
hd(["Done"]):::c
he["O→D:Claim event with dispatcher lease<br>where available_at is at or before database time<br>D→O:Event ID, job ID and payload<br>O→Q:Publish persistent message with mandatory routing<br>[O/Q]Durable exchange and queue<br>Explicit routing key and binding<br>Stable event ID and job ID"]
hf{?}:::d
hg["Q→O:ACK and routing outcome accepted"]
hh["O→D:Mark event PUBLISHED"]
hi{?}:::d
hj["[O/D]Event may be published again<br>consumer must be idempotent"]:::n
hk["D→O:Event PUBLISHED"]
hl["Q→O:Returned message<br>O→D:Release lease and schedule retry"]
hm["Q→O:Publication rejected<br>O→D:Release lease and schedule retry"]
hn["Q→O:Publication outcome unknown<br>O→D:Release lease and schedule retry"]
end

subgraph gG["G. Deliver and claim processing job"]
ho(["G. Deliver and claim processing job"]):::e
hp["Q→W:Deliver processing message<br>[W/Q]One delivery coordinator settles once; renewal only signals cancellation<br>Manual ACK; prefetch equals concurrency; timeout covers admission/attempt/handoff budgets<br>[W/D]Worker fence: job/attempt/version/owner, DB-time valid lease, eligible state<br>Local retries use bounded backoff/jitter and operation/attempt/lease deadlines<br>Only a successful new claim increments the shared G/H/L attempt count<br>[W/D]Required operations stop their stage on error and use H4; never run dependent steps<br>Progress/closure reporting optional; checksum/source metadata and terminal writes required<br>Unknown commits: bounded serialized primary resolution before repeating writes<br>[W/Q]Unresolved recovery: stop work, preserve outputs, individual basic.nack requeue=true multiple=false<br>Sustained DB outage: pause intake; resume after health probes with backoff/jitter<br>Channel loss requeues unacked deliveries; cancellation alone does not<br>W:Reserve enforced sandbox capacity; unavailable admission uses unclaimed handoff<br>W→D:Quota-first claim with output hold;<br>or defer via one due event, no new attempt<br>D→W:Confirmed claim/state after bounded resolution, or unresolved"]
hq{?}:::d
hr["W:Do not process; pause intake if DB, capacity or sandbox unavailable<br>W→Q:basic.nack requeue=true multiple=false"]
hs["W→Q:ACK duplicate delivery"]
ht["W→Q:ACK duplicate delivery<br>[W/D]Current owner continues; L1 recovers abandonment after expiry"]
hu["W→Q:ACK obsolete delivery; L1 fences expiry and schedules continuation"]
hv["W→Q:ACK only with independent due outbox event"]
hw["W→D:Commit FAILED and operator review; no new attempt or retry event"]
hx{?}:::d
hy["W→Q:ACK delivery after durable failure"]
hz["W→Q:basic.nack requeue=true multiple=false"]
ia["[D]Job/attempt/version/owner/expiry/count<br>Resolve uncertain claims without creating another attempt"]:::n
ib(["Run both routines concurrently"]):::p
ic(["Joined"]):::p
id["W:Start renewal immediately after claim"]
ie{"Until the processing attempt ends"}:::d
if(["Done"]):::c
ig["W→D:Renew current job/attempt/version/owner before safe lease deadline"]
ih{?}:::d
ii["D→W:Lease extended"]
ij["W:Bounded renewal backoff with jitter; unknown response grants no extension"]
ik["W:Cancel attempt; reap P and stop new storage work; signal coordinator<br>[W/D]No unauthorized state writes or competing retries; H4 resolves disposition"]
il["W:Stop renewal when attempt context ends"]
im["W→D:Optional progress INSPECTING<br>W→S:Read original into capped private staging; verify complete expected bytes<br>S→W:Complete stream or operational failure<br>W:Calculate full-source SHA-256 while reading"]
in["W→D:Persist canonical checksum under worker fence<br>[W/P]P: no network/secrets; non-root, read-only source and quota-backed scratch<br>Enforce CPU/RAM/swap/PIDs/FD/disk/inode/log/wall-time profiles before parsing<br>W stages bytes; P results untrusted; prove P stopped before collection<br>Confirmed budget breach: permanent operational FAILED, safe limit reason, no retry<br>Unknown stop: quarantine slot/workspace; pause intake<br>W→P:Run ffprobe in restricted local-file sandbox<br>P→W:Bounded untrusted JSON; obtain runtime evidence independently<br>W:Confirm runtime stop; validate bounded probe schema and media policy<br>[W]Hashing is separate from media inspection<br>Check container, codecs, duration, dimensions, frame rate and audio"]
io{?}:::d
ip["W:Classify failure for H4; skip dependent processing<br>[W/D]Invalid media requires evidence; tool exit alone is insufficient<br>Downloads, temp disk and execution faults are operational"]
iq["W→D:Persist source metadata under worker fence; H starts only after confirmation"]
ir{?}:::d
is["W:Resolve required write in H4; skip H until confirmed"]
end

subgraph gH["H. Transcode and generate attempt-specific outputs"]
it(["H. Transcode and generate attempt-specific outputs"]):::e
iu["W→D:Optional progress TRANSCODING<br>W:Select output renditions<br>W→P:Transcode video and audio under the enforced profile<br>W→P:Generate HLS master and rendition playlists"]
iv["W→P:Generate poster and thumbnails<br>P→W:Untrusted artifacts/result; runtime must confirm sandbox stopped<br>W:Collect only after trusted stop proof; seal safe files; reject paths/links"]
iw{?}:::d
ix["W:Classify failure for H4; skip upload and finalization"]
iy["W→D:Optional progress UPLOADING_OUTPUTS<br>W→D:Cover target/version/retry footprint before writes; quota failure uses H4"]
iz{"Each required rendition or artifact"}:::d
ja(["Done"]):::c
jb["W→S:PUT media/{mediaId}/attempts/{attemptId}/..."]
jc{?}:::d
jd["S→W:Upload successful"]
je["S→W:Upload error; required output incomplete"]
jf["W→D:Optional progress VERIFYING_OUTPUTS<br>W→S:Verify attempt output inventory<br>S→W:FOUND inventory, CONFIRMED_NOT_FOUND, or UNKNOWN<br>W:Validate HLS manifests and references"]
jg{?}:::d
jh["W→D:Optional progress FINALIZING<br>W→D:Quota-first capture output bytes with READY/active prefix/metadata under worker fence"]
ji{?}:::d
jj["D→W:READY committed"]
jk["W:Bounded finalization retry using verified outputs; unresolved result uses H4"]
jl["W:Stop; preserve outputs; H4 verifies durable continuation"]
jm["W:Preserve outputs; H4 resolves transaction on primary before any retry"]
jn["W:Classify operational/output failure for H4"]
jo{"Any G/H failure, cancellation or unresolved outcome"}:::d
jp(["Skip"]):::c
jq["W→D:H4 resolve transaction/state; apply worker fence and shared attempt limit<br>[W/D]Same-attempt retries do not increment count<br>Unknown outcomes cannot authorize retry events, output deletion or ACK"]
jr{?}:::d
js["D→W:READY committed"]
jt["D→W:FAILED with creator-safe media reason"]
ju["D→W:Commit RETRYING, next-attempt time<br>and retry outbox event atomically"]
jv["D→W:FAILED with operational reason and operator review"]
jw["D→W:Durable terminal, owner, due event or L1-recoverable expired attempt"]
jx["W:Stop; preserve outputs; pause intake if DB unavailable"]
jy["W:End processing context; stop local work and signal renewal to stop<br>W→D:Best-effort attempt-only closure/settlement evidence; missing proof stays UNKNOWN"]
jz["W:Coordinator settles once after local work and renewal stop"]
ka{?}:::d
kb["W→Q:ACK original or obsolete delivery"]
kc["W→Q:Reject without requeue; configured dead-letter route"]
kd["W→Q:basic.nack requeue=true multiple=false"]
end

subgraph gI["I. Creator status polling runs independently during dispatch and processing"]
ke(["I. Creator status polling runs independently during dispatch and processing"]):::e
kf{"While media is not READY or FAILED"}:::d
kg(["Done"]):::c
kh["C→A:GET /media/{mediaId}/status<br>A:Authenticate creator<br>A→D:Read media and processing state<br>D→A:State, milestone and safe progress"]
ki["A→C:QUEUED, PROCESSING,<br>RETRYING, READY or FAILED"]
kj{?}:::d
kk["A→C:READY with poster and video metadata"]
kl["A→C:FAILED with creator-safe error code"]
end

subgraph gJ["J. Creator reviews and publishes content"]
km(["J. Creator reviews and publishes content"]):::e
kn{"Creator requests publication"}:::d
ko(["Skip"]):::c
kp["C→A:POST /content/{contentId}/publish; expectedContentVersion<br>A:Authenticate creator<br>A→D:In short transaction: authorize, lock content/version<br>and current referenced media in stable ID order<br>D→A:Current PRIMARY VIDEO, required asset states and access rules"]
kq{?}:::d
kr["A→C:403 Forbidden"]
ks["A→C:409 Publication state conflict; 404 if draft missing"]
kt["A→C:422 Publication requirements not met"]
ku["A→D:Commit PUBLISHED, published_at and next content version;<br>replay keeps result; resolve commit before success<br>D→A:Content PUBLISHED"]
kv["A→C:Content published"]
end

subgraph gK["K. Scheduled upload reconciliation — independent workflow"]
kw(["K. Scheduled upload reconciliation — independent workflow"]):::e
kx["A→D:Select unexpired INITIALIZING/INITIALIZING_RETRYABLE IDs<br>with expired/released leases; overdue reservations go to D2<br>D→A:Candidate upload IDs and expected attempt identities<br>[A/D]Exclude active leases and UPLOADING/later states<br>Abandoned history uses L discovery, never parent recovery"]
ky{"Each lease-expired initialization candidate"}:::d
kz(["Done"]):::c
la["A→D:Claim current eligible ID: DB-time reservation valid, lease expired/released<br>Advance version/owner/lease; retain expires_at<br>D→A:Confirmed claim and exact attempt, or rejected/unknown"]
lb{?}:::d
lc["A:Skip; reread unknown claims before work"]
ld{?}:::d
le["A→S:Inspect exact UploadId<br>S→A:VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
lf{?}:::d
lg["A→D:Recover session and mark UPLOADING<br>[A/D]Init-fenced; rejected/unknown writes require reread"]
lh["A→D:Mark INITIALIZING_RETRYABLE"]
li["[A/S]Preserve the recoverable state<br>and do not abort"]:::n
lj["A→D:Retain for reconciliation retry"]
lk["A→S:List all multipart pages for the<br>exact attempt-specific object key<br>S→A:VERIFIED_EXISTS list,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
ll{?}:::d
lm["A→D:Mark INITIALIZING_RETRYABLE"]
ln["[A/S]Do not infer absence<br>or delete anything"]:::n
lo["A→D:Retain for reconciliation retry"]
lp["[A/S]Never choose one and associate it<br>using the object key alone"]:::n
lq["A→D:Under init fence recheck UploadId absent; atomically abandon,<br>set parent retryable and save exact orphan abort intents"]
lr{?}:::d
ls{"Each unassociated UploadId"}:::d
lt(["Done"]):::c
lu["A→D:Claim exact orphan cleanup intent and reconfirm abandoned eligibility<br>A→S:Abort exact orphaned UploadId<br>S→A:Abort response<br>A→S:If settled: qualified exact re-abort/reclamation verification"]
lv["S→A:CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
lw["A→D:Finish only multipart proof; else retain under cleanup lease; never reset parent"]
lx["A:No abort; reread claim, identity and intent"]
ly["[A/D]K1/K2 writes require init fence; deadline crossed: retain observations, route D2<br>Storage results alone grant no state change/abort"]:::n
lz["A→D:Find stale COMPLETING sessions and review-flagged sessions due for read-only checks<br>D→A:Completion candidates"]
ma{"Each stale completion"}:::d
mb(["Done"]):::c
mc["A→D:Claim expired completion lease with DB time; advance owner version<br>Load saved generation, admission/repair state, call history and deadline"]
md{?}:::d
me["A:Skip candidate, do not mutate storage"]
mf["A→D:Preserve COMPLETING and flag internal inconsistency for operator review<br>[A/S]Do not submit completion or delete without verification inputs"]
mg["D→A:Owner/version, retained generation/storage identity and admission/repair state<br>A→D:If deadline reached, persist operator-review flag<br>and stop automatic completion submissions<br>A→S:Read final object attributes<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
mh{?}:::d
mi["A:Verify size, media metadata and provider checksum against saved manifest"]
mj{?}:::d
mk["A→D:Recover UPLOADED, quota S, job/outbox<br>[D]Fenced transaction, unique job and event<br>Clear review flag only after verified recovery"]
ml["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
mm["A→D:Keep COMPLETING and schedule non-destructive recheck"]
mn["A→D:Preserve COMPLETING and objects, retain operator review<br>Schedule only non-destructive storage checks"]
mo["A→S:Inspect exact multipart UploadId and read all part pages<br>S→A:VERIFIED_EXISTS, CONFIRMED_NOT_FOUND, or UNKNOWN"]
mp{?}:::d
mq["A:Validate exact sizes/total S and stored manifest"]
mr{?}:::d
ms["A→D:Close generation admission; record repair pending; read issuer/call history<br>A→S:After proven quiescence: recheck object, then multipart only if object absent<br>A→D:Set UPLOADING only with safe proof; atomically advance generation/fence and release owner"]
mt{?}:::d
mu["D→A:UPLOADING reopened for repair"]
mv["A→D:Keep COMPLETING and old manifest; reconcile without new calls"]
mw["A→D:Persist call intent for saved generation and exact storage identity<br>Guard owner/version/valid lease, open admission, deadline and no review flag"]
mx{?}:::d
my["A:Stop without issuing completion, reread guarded intent"]
mz["A→S:CompleteMultipartUpload using saved manifest and exact UploadId<br>S→A:Completion response or ambiguous transport outcome<br>A:Parse body and record call outcome, HTTP status alone is insufficient<br>A→S:Read final object attributes"]
na["S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
nb{?}:::d
nc["A:Verify size, metadata and checksum against saved manifest"]
nd["A→D:Recover UPLOADED, quota S, job/outbox"]
ne["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
nf["A→D:Keep COMPLETING and schedule non-destructive recheck"]
ng["A→S:Recheck final object after multipart disappearance<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
nh{?}:::d
ni["A:Verify size, metadata and checksum against saved manifest"]
nj["A→D:Recover UPLOADED, quota S, job/outbox"]
nk["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
nl["A→D:Preserve COMPLETING and unresolved call intents<br>Do not fail while an earlier request may be in flight"]
nm["A→D:Keep COMPLETING and schedule non-destructive recheck"]
nn["A→D:Preserve COMPLETING and retry non-destructive object lookup<br>[A/S]Do not inspect multipart state or delete any object"]
no["[A/D]Recovery commits, reopening and review updates are fenced<br>Failed or uncertain database commits are reread and retried idempotently<br>Missing manifest is an internal inconsistency: flag review and preserve objects"]:::n
end

subgraph gL["L. Scheduled processing recovery and cleanup — independent workflow"]
np(["L. Scheduled processing recovery and cleanup — independent workflow"]):::e
nq["A→D:Find expired PROCESSING candidates<br>D→A:Stale processing attempts"]
nr{"Each stale processing attempt"}:::d
ns(["Done"]):::c
nt["A→D:Recheck PROCESSING, expected expired version and shared limit atomically<br>[D]DB-time expiry; no count increment<br>Resolve unknown commits on primary before repeating transitions"]
nu{?}:::d
nv["A→D:Fence expired attempt and create retry transaction<br>[D]Atomically mark RETRYING and create one due retry outbox event"]
nw["A→D:Atomically mark FAILED and persist operator-review outcome<br>Create no retry event or attempt<br>[A/Q]Recovery owns no broker delivery and cannot reject one<br>Later duplicate deliveries observe FAILED and are acknowledged"]
nx["A:Reread unknown commit; bounded backoff during outage; no uncommitted publication"]
ny["[A/S]Prefix sweeps may run while writes are unresolved; completion needs proof<br>Require abandoned/non-active target, closed writer, settled writes and a later full empty scan<br>Expiry/cancellation/timeout/quiet time cannot establish closure"]:::n
nz["A→D:Find abandoned attempt prefixes<br>D→A:Non-active attempt IDs<br>A→D:Persist deduplicated DELETE_ATTEMPT_PREFIX intents<br>only for fenced, abandoned, non-active outputs"]
oa{"Each abandoned attempt"}:::d
ob(["Done"]):::c
oc["A→D:Claim prefix cleanup intent and reconfirm fenced abandoned eligibility"]
od{?}:::d
oe["A→S:Delete exact prefix objects/versions; inspect each result<br>S→A:Deletion response<br>A→S:Inspect all prefix pages/versions; final scan must follow settlement proof<br>S→A:CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
of{?}:::d
og["A→D:Fenced quota-first finish; recheck abandonment/active refs/scan proof; credit proven holds"]
oh["A→D:Retain intent; repeat sweeps with backoff; flag prolonged uncertainty"]
oi["A→D:Retain intent for reconciliation without deleting"]
oj["A→D:Claim due typed cleanup intents with a cleanup lease<br>[D]Includes cancellation, expiration, initialization orphans,<br>FAILED original deletions and abandoned output prefixes<br>D→A:Operation, exact target, cleanup identity and lease"]
ok{"Each leased cleanup intent"}:::d
ol(["Done"]):::c
om["A→D:Reconfirm cleanup lease and target eligibility"]
on{?}:::d
oo["A→D:Preserve intent for reconciliation, do not delete or abort"]
op{?}:::d
oq["A→S:Abort exact provider, bucket, key and UploadId<br>A→S:If settled: qualified exact re-abort/reclamation verification"]
or["A→S:Delete exact positively identified invalid object and version<br>A→S:Inspect that exact object or version"]
os["A→S:Delete only abandoned/non-active prefix objects/versions<br>A→S:Full prefix scan; require prior writer-settlement proof to finish"]
ot["S→A:CONFIRMED_NOT_FOUND, VERIFIED_EXISTS, or UNKNOWN"]
ou{?}:::d
ov["A→D:Quota-first fenced intent/session gate; credit proven holds<br>[D]Only complete session gate permits ABORTED or EXPIRED<br>Other states stay unchanged; cleanup never republishes media"]
ow["A→D:Retain intent with bounded backoff and last outcome<br>Do not treat timeout or unknown result as deletion"]
ox["A→D:Claim separate abandoned-ID discovery lease, including D2-retired no-ID attempts<br>A→S:List all multipart pages for exact abandoned keys; include late UploadIds<br>S→A:Exact orphan UploadIds, confirmed absence, or UNKNOWN<br>A→D:Discovery-fenced: confirm abandonment, save exact abort intents<br>No parent reset; retain until all prior senders/creates conclusively closed"]
oy["A→D:Scheduled session/quota-release recheck, even for terminal parents/no due intents;<br>session gate; proof-only quota credit under ledger/proof guards<br>S:Lifecycle rule aborts old incomplete multipart uploads<br>[S]Final safety net for orphaned<br>multipart uploads<br>A→D:Archive old published outbox events<br>A→D:Report dead-letter jobs and durable operator-review outcomes<br>[A/S]Database state, S3 objects, processing attempts,<br>outbox events and RabbitMQ messages are reconciled idempotently"]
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
am-->|Authentication or authorization fails|an
am-->|Creator authorized|ao
ao-->ap
ap-->|"Invalid file/quota, or unqualified new admission/init"|aq
ap-->|Request valid|ar
ar-->as
as-->|"Idempotency or new-draft preconditions rejected"|at
at-->au
as-->|"Existing usable/completed or overdue/pending/terminal reservation"|av
av-->aw
as-->|Unexpired reservation and initialization lease active|ax
ax-->ay
as-->|New or retryable initialization claimed|az
az-->ba
ba-->bb
bb-->|S3 initialization fails or outcome is unknown|bc
bc-->bd
bb-->|S3 initialization fails permanently|be
be-->bf
bb-->|S3 upload created|bg
bg-->bh
bh-->|Database acknowledges update|bi
bi-->bj
bh-->|Initialization save rejected by fencing|bk
bk-->bl
bh-->|Database response is absent or ambiguous|bm
bm-->bn
bn-->|Exact UploadId saved for current unexpired UPLOADING attempt|bo
bo-->bp
bn-->|"Obsolete/overdue/pending or another active owner"|bq
bq-->br
bn-->|"UploadId absent; init fence permits abandonment"|bs
bs-->bt
bt-->|"Qualified multipart settlement/reclamation confirmed"|bu
bt-->|Abort or multipart proof unresolved|bv
bu-->bw
bv-->bw
bn-->|PostgreSQL reread is unavailable|bx
bx-->by
bz-->ca
ca-->|Done|cb
ca-->|Run|cc
cc-->cd
cd-->|Session unauthorized|ce
cd-->|"Session expired, aborted, or failed"|cf
cd-->|"State/byte-enforcement/quota-hold preconditions unmet"|cg
cd-->|Session active|ch
ch-->ci
ci-->cj
cj-->|Done|ck
cj-->|Run|cl
cl-->cm
cm-->|Part accepted|cn
cm-->|Confirmed permission expiry|co
co-->cp
cm-->|Other upload error|cq
cn-->|Recheck|cj
cp-->|Recheck|cj
cq-->|Recheck|cj
ck-->cr
ce-->|Recheck|ca
cf-->|Recheck|ca
cg-->|Recheck|ca
cr-->|Recheck|ca
cs-->ct
ct-->|No|cu
ct-->|Yes|cv
cv-->cw
cw-->cx
cx-->cy
cy-->cz
cz-->|Selected file does not match|da
cz-->|Selected file matches|db
db-->|Done|dc
db-->|Run|dd
dd-->|Recheck|db
dc-->de
de-->df
df-->dg
dg-->dh
dh-->di
di-->|Done|dj
di-->|Run|dk
dk-->|Recheck|di
dl-->dm
dl-->dn
dn-->|No|do
dn-->|Yes|dp
dp-->dq
dq-->|Transition accepted|dr
dr-->ds
ds-->|"Qualified multipart settlement/reclamation confirmed"|dt
dt-->du
ds-->|"VERIFIED_EXISTS"|dv
dv-->dw
ds-->|UNKNOWN or multipart proof incomplete|dx
dx-->dy
dq-->|Session is COMPLETING or UPLOADED|dz
dz-->ea
dq-->|Session already pending or terminal|eb
eb-->ec
du-->ed
dw-->ed
dy-->ed
ea-->ed
ec-->ed
dl-->ee
ee-->|No|ef
ee-->|Yes|eg
eg-->eh
eh-->|Done|ei
eh-->|Run|ej
ej-->ek
ek-->|Transition accepted|el
ek-->|"State/attempt changed or commit unknown"|em
el-->|Recheck|eh
em-->|Recheck|eh
en-->eo
eo-->ep
ep-->|Upload already UPLOADED or processing|eq
ep-->|"Overdue UPLOADING or CANCEL_PENDING/EXPIRE_PENDING/ABORTED/EXPIRED/FAILED"|er
ep-->|Submitted manifest conflicts with active saved manifest|es
ep-->|Another completion attempt is active|et
ep-->|Review flag set or reconciliation deadline reached|eu
eu-->ev
ep-->|Completion claim acquired|ew
ew-->ex
ex-->|FOUND|ey
ey-->ez
ez-->|Verification is VALID|fa
fa-->fb
fb-->fc
fc-->|Recovery transaction succeeds|fd
fd-->fe
fc-->|Recovery transaction fails|ff
ff-->fg
ez-->|Verification is INVALID|fh
fh-->fi
ez-->|Verification is UNKNOWN|fj
fj-->fk
ex-->|"CONFIRMED_NOT_FOUND"|fl
fl-->|Done|fm
fl-->|Run|fn
fn-->|Recheck|fl
fm-->fo
fo-->|Multipart lookup or sizes UNKNOWN|fp
fp-->fq
fo-->|"Multipart upload is CONFIRMED_NOT_FOUND"|fr
fr-->fs
fs-->|Recheck FOUND and verification is VALID|ft
ft-->fu
fu-->|Recovery transaction succeeds|fv
fu-->|Recovery transaction failed or outcome unknown|fw
fs-->|Recheck FOUND and verification is INVALID|fx
fx-->fy
fs-->|Recheck absent or lookup or verification UNKNOWN|fz
fz-->ga
fo-->|"Multipart upload is VERIFIED_EXISTS"|gb
gb-->gc
gc-->|"Parts missing/invalid or repair already pending"|gd
gd-->ge
ge-->|"Reopening committed; proof valid, object absent and multipart live"|gf
ge-->|Reopen gate not satisfied or database outcome unresolved|gg
gg-->gh
gc-->|Parts valid|gi
gi-->gj
gj-->|"Completion-call guard rejected or database outcome unknown"|gk
gk-->gl
gj-->|"Completion-call intent confirmed"|gm
gm-->gn
gn-->go
go-->|FOUND and verification is VALID|gp
gp-->gq
gq-->|Transaction succeeds|gr
gr-->gs
gq-->|Transaction fails after S3 success|gt
gt-->gu
go-->|FOUND and verification is INVALID|gv
gv-->gw
go-->|Object absent or lookup or verification UNKNOWN|gx
gx-->gy
ex-->|UNKNOWN|gz
gz-->ha
hb-->hc
hc-->|Done|hd
hc-->|Run|he
he-->hf
hf-->|Positive publisher confirm and no mandatory return|hg
hg-->hh
hh-->hi
hi-->|Dispatcher crashes before marking published|hj
hi-->|Published state saved|hk
hf-->|Mandatory return reports unroutable message|hl
hf-->|Publisher sends NACK|hm
hf-->|Confirm timeout or connection loss|hn
hj-->|Recheck|hc
hk-->|Recheck|hc
hl-->|Recheck|hc
hm-->|Recheck|hc
hn-->|Recheck|hc
ho-->hp
hp-->hq
hq-->|Admission unavailable or claim unresolved after bounded recovery|hr
hq-->|Job already READY or permanently FAILED|hs
hq-->|Another worker owns a valid lease|ht
hq-->|Confirmed expired PROCESSING attempt recoverable by L1|hu
hq-->|"Job not due or durably quota-deferred"|hv
hq-->|Attempt limit exhausted before claim|hw
hw-->hx
hx-->|Failure commit confirmed after bounded resolution|hy
hx-->|Failed or unresolved database outcome|hz
hq-->|Job claim acquired|ia
ia-->ib
ib-->|"Independent lease-renewal routine"|id
id-->ie
ie-->|Done|if
ie-->|Run|ig
ig-->ih
ih-->|Renewal accepted|ii
ih-->|"Transient failure within operation, attempt and safe lease budgets"|ij
ih-->|Ownership lost or stop cutoff reached|ik
ii-->|Recheck|ie
ij-->|Recheck|ie
ik-->|Recheck|ie
if-->il
il-->ic
ib-->|Fenced processing attempt|im
im-->in
in-->io
io-->|"Invalid source or read/inspection/required-write failure"|ip
io-->|Source inspection accepted|iq
iq-->ir
ir-->|"Source-metadata commit failed or unresolved"|is
ir-->|"Source-metadata commit confirmed"|it
it-->iu
iu-->iv
iv-->iw
iw-->|"Generation, containment or output validation fails, or attempt cancelled"|ix
iw-->|"Generation succeeds; sandbox stopped and outputs accepted"|iy
iy-->iz
iz-->|Done|ja
iz-->|Run|jb
jb-->jc
jc-->|Artifact stored|jd
jc-->|Storage failure|je
jd-->|Recheck|iz
je-->|Recheck|iz
ja-->jf
jf-->jg
jg-->|Inventory FOUND and all required outputs verify|jh
jh-->ji
ji-->|READY commit confirmed|jj
ji-->|Confirmed rollback and same attempt remains authorized|jk
ji-->|Confirmed ownership rejection|jl
ji-->|Commit response lost or database error|jm
jg-->|"Output absent, invalid, or lookup UNKNOWN"|jn
ip-->jo
is-->jo
ix-->jo
jj-->jo
jk-->jo
jl-->jo
jm-->jo
jn-->jo
jo-->|No|jp
jo-->|Yes|jq
jq-->jr
jr-->|READY confirmed by resolution|js
jr-->|"Permanent invalid-media failure committed"|jt
jr-->|Current retryable failure and retry transaction committed|ju
jr-->|"Permanent operational failure, budget breach or exhausted limit committed"|jv
jr-->|Confirmed terminal duplicate or recoverable stale ownership|jw
jr-->|"Database/ownership outcome remains unresolved after bounded recovery"|jx
js-->jy
jt-->jy
ju-->jy
jv-->jy
jw-->jy
jx-->jy
jp-->jy
jy-->ic
jy-. "Attempt context ends: stop renewal" .->if
ic-->jz
jz-->ka
ka-->|"READY, media failure, retry or durable duplicate/continuation confirmed"|kb
ka-->|"Operational FAILED and operator-review commit confirmed"|kc
ka-->|No confirmed durable disposition|kd
ke-->kf
kf-->|Done|kg
kf-->|Run|kh
kh-->ki
ki-->|Recheck|kf
kg-->kj
kj-->|Processing completed|kk
kj-->|Processing failed|kl
km-->kn
kn-->|No|ko
kn-->|Yes|kp
kp-->kq
kq-->|Creator lacks publishing permission|kr
kq-->|"Non-replay: stale/non-DRAFT, invalid PRIMARY or required media unusable/not READY"|ks
kq-->|"Non-replay: content metadata or access rules invalid"|kt
kq-->|"Publication valid, or matching already-PUBLISHED replay"|ku
ku-->kv
kw-->kx
kx-->ky
ky-->|Done|kz
ky-->|Run|la
la-->lb
lb-->|Claim rejected or outcome unknown|lc
lb-->|Recovery claim confirmed|ld
ld-->|Database stores an exact UploadId|le
le-->lf
lf-->|"VERIFIED_EXISTS"|lg
lf-->|"CONFIRMED_NOT_FOUND"|lh
lf-->|UNKNOWN|li
li-->lj
ld-->|Database has no UploadId|lk
lk-->ll
ll-->|"CONFIRMED_NOT_FOUND"|lm
ll-->|UNKNOWN|ln
ln-->lo
ll-->|"VERIFIED_EXISTS with orphan UploadIds"|lp
lp-->lq
lq-->lr
lr-->|Abandonment and cleanup intents confirmed|ls
ls-->|Done|lt
ls-->|Run|lu
lu-->lv
lv-->|Recheck|ls
lt-->lw
lr-->|Guard rejected or database outcome unknown|lx
lc-->|Recheck|ky
lg-->|Recheck|ky
lh-->|Recheck|ky
lj-->|Recheck|ky
lm-->|Recheck|ky
lo-->|Recheck|ky
lw-->|Recheck|ky
lx-->|Recheck|ky
kz-->ly
ly-->lz
lz-->ma
ma-->|Done|mb
ma-->|Run|mc
mc-->md
md-->|Another completion owner has a valid lease or claim lost|me
md-->|Stored completion manifest is missing|mf
md-->|Recovery claim acquired|mg
mg-->mh
mh-->|FOUND|mi
mi-->mj
mj-->|Verification is VALID|mk
mj-->|Verification is INVALID|ml
mj-->|Verification is UNKNOWN|mm
mh-->|"CONFIRMED_NOT_FOUND and operator-review flag set"|mn
mh-->|"CONFIRMED_NOT_FOUND and automatic recovery permitted"|mo
mo-->mp
mp-->|"VERIFIED_EXISTS with known part sizes"|mq
mq-->mr
mr-->|"Parts missing/invalid or repair already pending"|ms
ms-->mt
mt-->|"Reopening committed; proof valid, object absent and multipart live"|mu
mt-->|Reopen gate not satisfied or database outcome unresolved|mv
mr-->|Stored manifest is valid|mw
mw-->mx
mx-->|"Completion-call guard rejected or database outcome unknown"|my
mx-->|"Completion-call intent confirmed"|mz
mz-->na
na-->nb
nb-->|FOUND and verification is VALID|nc
nc-->nd
nb-->|FOUND and verification is INVALID|ne
nb-->|Absent or lookup or verification UNKNOWN|nf
mp-->|"Multipart upload is CONFIRMED_NOT_FOUND"|ng
ng-->nh
nh-->|Recheck FOUND and verification is VALID|ni
ni-->nj
nh-->|Recheck FOUND and verification is INVALID|nk
nh-->|Absent or lookup or verification UNKNOWN|nl
mp-->|Multipart lookup or sizes UNKNOWN|nm
mh-->|Object lookup is UNKNOWN|nn
mk-->no
ml-->no
mm-->no
mn-->no
mu-->no
mv-->no
my-->no
nd-->no
ne-->no
nf-->no
nj-->no
nk-->no
nl-->no
nm-->no
nn-->no
me-->|Recheck|ma
mf-->|Recheck|ma
no-->|Recheck|ma
np-->nq
nq-->nr
nr-->|Done|ns
nr-->|Run|nt
nt-->nu
nu-->|Retries remain under the shared limit|nv
nu-->|Attempt limit exhausted|nw
nu-->|"State/lease changed or recovery outcome unresolved"|nx
nv-->|Recheck|nr
nw-->|Recheck|nr
nx-->|Recheck|nr
ns-->ny
ny-->nz
nz-->oa
oa-->|Done|ob
oa-->|Run|oc
oc-->od
od-->|Prefix cleanup lease and abandoned eligibility confirmed|oe
oe-->of
of-->|"Prefix absent in full post-settlement scan; closure proof confirmed"|og
of-->|"Objects remain, storage UNKNOWN or writer settlement unproven"|oh
od-->|Prefix lease lost or eligibility unknown|oi
og-->|Recheck|oa
oh-->|Recheck|oa
oi-->|Recheck|oa
ob-->oj
oj-->ok
ok-->|Done|ol
ok-->|Run|om
om-->on
on-->|"Target is active, ownership changed, or eligibility unknown"|oo
on-->|Cleanup target eligible|op
op-->|"Operation is ABORT_MULTIPART"|oq
op-->|"Operation is DELETE_OBJECT"|or
op-->|"Operation is DELETE_ATTEMPT_PREFIX"|os
oq-->ot
or-->ot
os-->ot
ot-->ou
ou-->|"Absence and applicable multipart/prefix settlement proof confirmed"|ov
ou-->|Storage unresolved or prefix settlement proof missing|ow
oo-->|Recheck|ok
ov-->|Recheck|ok
ow-->|Recheck|ok
ol-->ox
ox-->oy
oz-. "New upload" .->ai
oz-. "Resume selected" .->cs
oz-. "Cancel requested" .->dl
oz-. "Complete requested" .->en
oz-. "View progress" .->ke
oz-. "Publish requested" .->km
pa-. "Scheduled expiration" .->dl
pa-. "Due work" .->hb
pa-. "Due work" .->kw
pa-. "Due work" .->np
bj-. "UPLOADING" .->bz
bp-. "UPLOADING" .->bz
bd-. "Retry upload; skip draft creation" .->al
bw-. "Retry upload; skip draft creation" .->al
fe-. "Outbox event due" .->hb
fv-. "Outbox event due" .->hb
gs-. "Outbox event due" .->hb
gf-. "Creator supplies missing parts" .->bz
fg-. "Client retries completion" .->en
fw-. "Client retries completion" .->en
gu-. "Client retries completion" .->en
hg-. "Broker delivers accepted message" .->ho
ju-. "Retry outbox due" .->hb
jj-. "If attached, review current draft" .->km
js-. "If attached, review current draft" .->km
lg-. "Continue upload" .->bz
mu-. "Reopened: repair allowed" .->bz
mk-. "Recovered outbox due" .->hb
nd-. "Recovered outbox due" .->hb
nj-. "Recovered outbox due" .->hb
nv-. "Retry outbox due" .->hb
dw-. "Scheduled abort cleanup" .->np
dy-. "Scheduled abort cleanup" .->np
du-. "Cleanup pending" .->np
cb-. "Parts ready; complete" .->en
dj-. "Parts ready; complete" .->en
```

## Rebuild or verify

Run `node video-upload-lifecycle/scripts/build-master-flowchart.mjs` from the repository root to regenerate this chart and its coverage report. Add `--check` to verify both files without changing them. The generator rejects unrecognized syntax, undefined participants, unmatched control blocks, missing process letters, missing handoff targets, or uncovered source statements.
