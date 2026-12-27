# Complete master video upload flowchart

[Overview and process index](README.md) · [Original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md) · [Source coverage](MASTER_FLOWCHART_COVERAGE.md)

MinIO is the intended storage provider, using its S3-compatible API. Distribution, versions and deployment remain deferred; this provider choice does not resolve the [four open follow-up findings](README.md#open-follow-up-audit) or establish verified MinIO behavior.

Follow-up finding 1 has an [exact part-size control](b-upload-parts.md#enforced-part-size-contract) specified; real MinIO/SDK qualification remains pending. New admission/initialization and part permissions fail closed until qualified. Finding 2 has an [atomic quota contract](a-initialize-upload.md#platform-quota-contract) specified; implementation and database acceptance tests are pending. Finding 3 has an [initialization-expiry contract](README.md#initialization-reservation-expiry-contract) specified; implementation and database/storage race tests are pending. Finding 4 has a [multipart cleanup completion contract](README.md#multipart-cleanup-completion-contract) specified; MinIO qualification and runtime tests are pending. Multipart absence alone cannot finish cleanup or release quota.

G's quota deferral commits an independent future outbox event; F's existing due-event schedule dispatches it later. It does not claim a processing attempt or increment the count while waiting for quota.

One Mermaid flowchart contains every message, note, branch, loop, optional path, and parallel routine from the original sequence diagram. Actions use sender→receiver prefixes; a single actor prefix denotes a self-message. Notes use bracketed actor codes, including inside ordered nodes. The actor legend gives their full names and separates trusted coordinator W from isolated tools P. A–L are visual groups; H remains within G's concurrent processing attempt through the control-flow edges.

Solid arrows follow the original local control flow. Dotted arrows identify independent triggers, state-dependent handoffs, or cancellation signals. A response ends its request, not the entire lifecycle. Generated control labels use ?, Run, Done, Skip and Joined; the question-mark outcome nodes retain every source condition on their branch edges. Loop nodes display their source condition directly; a Done edge applies only when that condition is satisfied, never as a shortcut around outstanding work. D's cancellation and scheduled expiration have separate entry paths. Status polling, dispatch, reconciliation, and cleanup run independently. Notes supply context rather than additional executable operations.

The four earlier review resolutions cover saved-manifest completion recovery, storage rechecks and operator review, a shared attempt limit, and durable typed cleanup. See the [resolutions](README.md#review-concerns-and-resolutions). The later audit adds [initialization fencing](README.md#initialization-ownership-and-history), combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy), finding 4's [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract), finding 5's [completion-repair gate](README.md#completion-repair-and-manifest-generations), finding 6's [isolated media execution contract](README.md#isolated-media-execution-contract), finding 7's [session cleanup completion contract](README.md#session-cleanup-completion-contract), and finding 8's [draft/media association contract](README.md#draft-and-media-association-contract). All eight original findings are addressed at the specification level; implementation and runtime validation remain. The upload pipeline is not implemented yet.

This is intentionally a large reference chart. Use the README for the overview and the A–L pages for focused reading. Up to four consecutive actions share an ordered node, with actor and message text retained for each step. Decisions, loops and parallel joins remain explicit. Source-free Skip/Done nodes may be collapsed into successors while preserving conditions and dotted handoffs. Alternative terminal API responses with identical actor/text/context and continuation may share a node; each source occurrence and incoming branch remains mapped. Context-specific notes and local executable steps are never shared as response exits. Compact node IDs map to source lines in the coverage report; the coverage check verifies the conversion against the sequence diagram rather than against summaries.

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
lu["[A/S]Storage lookups return FOUND or VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN<br>UNKNOWN never proves absence or authorizes deletion"]
dp["[A/D]Completion writes require owner/version, DB-time unexpired lease and eligible state<br>Reclaim only expired leases; fencing cannot cancel issued storage requests"]
dq["[A/D]Immutable manifest generation: ordered parts/ETags/checksums, admitted S/P and metadata,<br>provider/bucket/key/UploadId; reclaim advances ownership version only<br>Call history covers every issuer/version and SDK send; repair closes admission<br>Reopen needs closed issuers, non-successful settled calls and fresh absent object/live multipart<br>Unknown stays COMPLETING; retain old generations and proof"]
dr["[A/S]Cleanup intents are durable and deduplicated by operation and exact target<br>ABORT_MULTIPART uses provider, bucket, key and UploadId<br>DELETE_OBJECT uses provider, bucket, key and object version when applicable<br>DELETE_ATTEMPT_PREFIX uses provider, bucket, prefix and attempt identity"]
ds["[A/D]Persist intent with state before deletion/abort; unknown commit: primary resolve first<br>Multipart finish needs closed permissions, qualified settled writes and post-settlement reclamation<br>Keep missing proof pending even on NoSuchUpload; no timeout/empty-scan shortcut<br>Quota: platform-first ledger/state; capture S/outputs; proof-only release"]
dt["[A/D]Parent: init ID/version/owner/lease; fixed expires_at<br>History: immutable ID/provider/bucket/key; observed UploadIds"]
du["[A/D]Init fence: current ID/version/owner/state; DB-time lease and expires_at valid<br>Retry atomically abandons old ID, switches new ID/key and advances ownership<br>Irreversible abandonment; never extend expires_at"]
lv["[A/S]Selection is not ownership; no transaction spans storage calls<br>History cannot promote/reset parent<br>Init abort needs durable abandonment and exact-target intent"]
t(["Creator<br>Start/resume/cancel/complete/poll/publish"])
bl(["Schedules<br>Dispatch/upload/processing recovery"])
nf["Creator Studio video upload.<br>Browser → private MinIO (S3 API).<br>API: authorization/upload state/jobs/recovery.<br>Entitlement/HLS playback: separate lifecycle."]
ng["C = Creator Browser<br>A = Backend API<br>D = PostgreSQL<br>S = MinIO (S3 API)<br>O = Outbox Dispatcher<br>Q = RabbitMQ<br>W = Trusted Worker Coordinator<br>P = Isolated Media Tools"]
nh["Opaque ETags.<br>Worker SHA-256: canonical full-object integrity.<br>ffprobe: media structure.<br>Through publication; recovery for incomplete states."]
ni["Status: Proposed architecture. This describes the intended end-to-end lifecycle and is not implemented yet."]
nj["the MinIO-supported multipart checksum algorithm and capabilities;"]
nk["the byte ranges and sample size used by the browser resume fingerprint;"]
nl["lease durations, renewal intervals and reconciliation windows based on measured processing times;"]
nm["a finite fixed reservation lifetime from first admission, never extended by retry/recovery/resume;"]
nn["one maximum total processing-attempt count and retry backoff policy;"]
no["cleanup retry schedules and the internal operator-review reporting destination; and"]
np["RabbitMQ exchange, queue, and routing-key names."]
end

subgraph gA["A. Initialize upload"]
dv(["A. Initialize upload"])
dw["C→A:POST /platforms/{platformId}/content; idempotency key<br>A→D:Authorized idempotent VIDEO DRAFT creation/replay<br>D→A:Content ID/state/version or error"]
dx["A→C:Draft identity; stop if not editable<br>[A/D]Draft edits require current version; detachment/deletion retain media<br>Workers never restore links or publish"]
bm["C→A:POST /platforms/{platformId}/uploads<br>[C]Filename, size, type, resume fingerprint inputs,<br>contentId, expectedContentVersion, upload idempotency key<br>A:Authenticate creator session<br>A→D:Load platform ownership and permissions<br>D→A:Owner or permitted operator"]
bn{?}
lw["A→C:401 or 403"]
dy["A:Validate file/size; qualify new admission/init and new-only quota"]
bo{?}
lx["A→C:413/422 invalid input; 503 unqualified, no new upload"]
dz["A:Hash initialization request<br>A→D:Quota-first reserve/load; new: VIDEO DRAFT/version;<br>replay never restores links<br>[D]Unique platform ID<br>+ idempotency key<br>+ request hash"]
u{?}
ea["D→A:Request/hash, permission, draft or version conflict"]
ly["A→C:409 conflict, 404 missing draft or 403 denied"]
eb["D→A:Existing upload and current state"]
lz["A→C:Existing session or terminal result"]
ec["D→A:Initialization already in progress"]
ed["A→C:202 Initialization pending"]
ee["D→A:Reserved media ID and upload ID,<br>initialization transaction still open<br>A:Generate unique initialization attempt ID<br>A:Build attempt-specific private object key<br>[A]originals/{platformId}/{mediaId}/<br>{initializationAttemptId}/source<br>A→D:Commit: init-fenced abandon/switch ID/key/version/lease;<br>new: fixed DB-time expires_at, S+O hold, media/upload, S/P, required PRIMARY, next content version"]
ef["D→A:Committed attempt ID/key, init version, owner and expiry<br>[A/D]A retry uses the same idempotency key<br>but creates a new attempt ID and object key<br>[A/D]Close transactions before replies/storage; confirm qualification/fence before dispatch<br>Unknown commit: primary resolve, no storage<br>Overdue: D2; preserve late IDs, no init/save<br>A→S:CreateMultipartUpload<br>[A]Attempt-specific object key<br>and configured checksum algorithm"]
ah{?}
eg["S→A:Retryable or ambiguous result<br>A→D:Preserve attempt; init-fenced INITIALIZING_RETRYABLE and lease release"]
ai["A→C:Retry with the same idempotency key"]
eh["S→A:Non-retryable initialization error<br>A→D:Init-fenced initialization FAILED"]
ma["A→C:Terminal initialization failure"]
ei["S→A:Exact S3 UploadId<br>A→D:Atomically save exact attempt/UploadId and init-fenced UPLOADING"]
aj{?}
ej["D→A:Session UPLOADING"]
bp["A→C:Upload/media IDs, reserved content version, part size/expiry"]
ek["A→D:Save late UploadId in history<br>If abandoned, save exact ABORT_MULTIPART intent<br>[A/S]No abort of active attempts; no parent reset<br>Unknown save: reconcile"]
el["A→C:Current pending/unavailable state"]
em["D→A:Commit outcome unknown<br>A→D:Serialized primary reread: resolve prior save before abandonment"]
v{?}
en["D→A:Session UPLOADING"]
eo["A→D:Save history; cleanup only if abandoned<br>No parent overwrite/active-attempt abort"]
ep["D→A:Attempt has no UploadId<br>A→D:Atomically abandon under init fence, set parent retryable,<br>persist exact ABORT_MULTIPART intent<br>A→S:Exact abort and qualified multipart cleanup gate"]
bq{?}
eq["S→A:Post-settlement exact storage reclaimed<br>A→D:Finish confirmed cleanup intent; never reset parent"]
er["S→A:Cleanup unresolved<br>A→D:Retain historical cleanup pending; never reset parent"]
es["D→A:Reservation state unknown<br>[A/S]Preserve the S3 upload<br>Do not abort or guess<br>A→D:Best-effort flag for reconciliation"]
end

subgraph gB["B. Request signed URLs and upload parts"]
w(["B. Request signed URLs and upload parts"])
i{"Each batch of required parts"}
et["C→A:POST /uploads/{uploadId}/parts/urls<br>[C]Requested part numbers<br>A:Authenticate creator<br>A→D:Load and authorize upload session<br>D→A:Session state and ownership"]
x{?}
eu["A→C:403 Forbidden"]
ev["A→C:Upload session unavailable"]
ew["A→C:Current state or 503; no part URL"]
ex["A:Validate part range; derive exact bytes<br>A→D:Before URL reply: commit exact permission scope/absolute expiry and proof revision<br>Guard open admission; unknown commit: no URL"]
ey["A→C:Size-bound URLs/expectedBytes/headers; expiry capped at reservation deadline; invalid range: 400"]
m{"Each part, possibly in parallel"}
ez["C→S:PUT exact bytes/checksum"]
ak{?}
fa["S→C:ETag and checksum result<br>[C]Store part number, opaque ETag,<br>and checksum locally"]
fb["S→C:Permission expired<br>C→A:Request replacement URL"]
fc["A→C:Same-size B1 URL"]
fd["S→C:Upload error<br>[C]Transient: retry with backoff<br>Size/validation: stop unchanged retries"]
fe["[C]Calculate and display<br>browser-side upload progress"]
end

subgraph gC["C. Resume interrupted upload — independent optional path"]
ff(["C. Resume interrupted upload — independent optional path"])
br{"Browser closed or connection interrupted"}
mb(["Skip"])
fg["[D]Session remains UPLOADING"]
fh["C→A:GET /uploads/incomplete<br>A:Authenticate creator<br>A→D:Find creator's unexpired UPLOADING sessions<br>D→A:Incomplete upload sessions"]
fi["A→C:Resume options<br>[C]Creator selects original file again"]
fj["C→A:POST /uploads/{uploadId}/resume<br>[C]Size, lastModified and sampled SHA-256<br>from beginning, middle and end<br>Filename is informational<br>A→D:Authorize unexpired UPLOADING; load fingerprint/session<br>D→A:Fingerprint, key, UploadId, part size<br>A:Compare resume fingerprint<br>with the stored fingerprint<br>[A]Fingerprint prevents accidental mismatch<br>It is not an integrity guarantee"]
bs{?}
mc["A→C:409 File does not match upload"]
al{"Until complete listing, missing storage or request budget exhausted"}
fk["A→S:ListParts with continuation marker<br>S→A:Valid page/marker, missing or UNKNOWN"]
fl["A→D:Within budget: reauthorize/reread state, target and DB-time expiry"]
bt{?}
fm["A:Verify stored sizes; build completed/missing parts"]
fn["A→C:Part size, completed parts, missing parts<br>[C]Browser skips completed parts"]
fo["C→A:Request URLs for missing parts<br>A→D:Check B1 state/qualification/bytes<br>D→A:Session active"]
fp["A→C:Same-size B1 URLs"]
am{"Each missing part"}
fq["C→S:PUT exact bytes/checksum<br>S→C:Opaque ETag and checksum result"]
fr["A:C4 bounded fresh-target retry; no read/retry budget: 503"]
md["A→C:Current/denied/pending result; 409 missing/unavailable, 503 unresolved<br>No partial plan/URL; no state, identity or quota mutation"]
end

subgraph gD["D. Cancel or expire upload — independent terminal paths"]
y(["D. Cancel or expire upload — independent terminal paths"])
me["[A/D]Session gate: all intents done, discovery settled, no late targets<br>Serialize on parent; only then terminal and cleanup_pending=false<br>Else pending, cleanup_pending=true; resolve unknown commits on primary"]
bu{"Creator requests cancellation"}
mf(["Skip"])
fs["C→A:DELETE /uploads/{uploadId}<br>A:Authorize creator/platform<br>A→D:Claim INITIALIZING/INITIALIZING_RETRYABLE/UPLOADING cancellation on current ID/version;<br>CANCEL_PENDING; fence init; close part admission/proof revision<br>[D]If initializing, atomically abandon; retain history/creates<br>cleanup_pending=true; known-ID intents, unknown-ID discovery"]
z{?}
ft["D→A:Session reserved for cancellation"]
bv{?}
fu["A→S:Abort exact UploadId under confirmed cleanup claim<br>S→A:Abort response<br>A→S:If settled: qualified exact re-abort/reclamation verification"]
an{?}
fv["S→A:Post-settlement exact storage reclaimed<br>A→D:Quota-first intent/session gate for ABORTED; proof-only credit"]
bw["A→C:Upload cancelled only if ABORTED confirmed;<br>otherwise cancellation accepted"]
fw["S→A:Multipart upload still exists<br>A→D:Keep CANCEL_PENDING<br>and cleanup_pending = true"]
bx["A→C:Cancellation accepted"]
fx["S→A:Storage result is inconclusive<br>[A/S]Do not infer absence or delete<br>from an unknown result<br>A→D:Keep CANCEL_PENDING<br>and cleanup_pending = true"]
by["A→C:Cancellation accepted"]
fy["A:L3 discovery/pending-session check; no fictional abort or quota credit"]
bz["A→C:Cancellation accepted"]
fz["D→A:Cancellation rejected"]
ga["A→C:409 Upload can no longer be cancelled"]
gb["D→A:Existing accepted state; preserve terminal target"]
gc["A→C:Return existing result"]
gd["A:Primary resolve/reselect; no abort or success without confirmed claim"]
ge["A→C:Current state or 503 unresolved cancellation"]
j["[C]Cancelled flow ends here"]
ca{"Scheduled upload expiration"}
mg(["Skip"])
gf["A→D:Find INITIALIZING/INITIALIZING_RETRYABLE/UPLOADING past fixed expires_at<br>D→A:Expiration candidates"]
aa{"Each expiration candidate"}
mh(["Done"])
gg["A→D:Recheck ID/version/state/deadline; EXPIRE_PENDING, invalidate init owner,<br>close part admission, advance proof revision, cleanup_pending=true<br>[D]Abandon current init only; retain history/unresolved creates<br>Known IDs: exact abort intents; unknown: discovery<br>Active lease never extends deadline; exclude COMPLETING; no automatic quota release"]
cb{?}
gh["D→A:Session reserved for expiration<br>A:L3: D3 for known IDs; discovery otherwise<br>Full session gate for EXPIRED; unknown stays pending"]
gi["D→A:Reread/reselect on primary; honor newer state<br>No cleanup without confirmed intent/claim"]
end

subgraph gE["E. Complete, recover, and verify upload"]
ab(["E. Complete, recover, and verify upload"])
gj["C→A:POST /uploads/{uploadId}/complete<br>[C]Ordered part numbers,<br>opaque ETags and part checksums<br>A:Authenticate creator and validate manifest syntax<br>A→D:Authorize and claim completion; save manifest/hash for a new generation<br>[D]Guard unexpired UPLOADING to COMPLETING, or reclaim expired COMPLETING lease<br>Advance owner version; retain saved generation and admission/repair state<br>Record owner, lease expiry and separate reconciliation deadline; D2 excludes COMPLETING<br>D→A:State, saved manifest/storage identity,<br>generation, owner version and admission/repair/review state"]
k{?}
mi["A→C:Existing media ID and status"]
mj["A→C:Upload cannot be completed"]
mk["A→C:409 Completion manifest conflict"]
d["A→C:202 Completion pending"]
gk["A→D:Keep COMPLETING and durably flag operator review<br>Stop automatic completion submissions, retain objects"]
gl["A→S:Read final object attributes<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ao{?}
gm["A:Verify size, media metadata,<br>and provider checksum against saved manifest"]
ap{?}
gn["[A/S]Previous S3 completion succeeded<br>but database update did not"]
go["A→D:Capture S; recover upload/job/outbox<br>[D]Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
cc{?}
gp["D→A:Recovery committed"]
aq["A→C:202 Media QUEUED"]
gq["D→A:Commit failed or response lost<br>[A/D]Preserve object and reread database outcome<br>Reconciliation retries the idempotent transaction"]
ar["A→C:503 Retry completion request"]
gr["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
cd["A→C:Upload verification failed"]
gs["A→D:Keep COMPLETING and schedule reconciliation"]
as{"Until every ListParts page is read or lookup becomes inconclusive or absent"}
gt["A→S:ListParts with continuation marker<br>S→A:VERIFIED_EXISTS page,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
at{?}
gu["A→D:Keep COMPLETING and schedule reconciliation"]
gv["A→S:Recheck final object after multipart disappearance<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
au{?}
gw["A:Verify size, metadata and checksum against saved manifest<br>A→D:Capture S; recover upload/job/outbox<br>[D]Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
ce{?}
gx["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
gy["A→D:Keep COMPLETING and record unresolved completion outcome<br>An older storage request may still be in flight"]
gz["A:Validate part count/order, exact sizes/total S,<br>ETags/checksums against plan/manifest"]
cf{?}
ha["A→D:Close generation admission; record repair pending; read issuer/call history<br>A→S:After proven quiescence: recheck object, then multipart only if object absent<br>A→D:Set UPLOADING only with safe proof; atomically advance generation/fence and release owner"]
cg{?}
hb["A→C:Missing or invalid parts"]
hc["A→D:Keep COMPLETING and old manifest; reconcile without new calls"]
hd["A→D:Persist call intent for saved generation and exact storage identity<br>Guard owner/version/valid lease, open admission, deadline and no review flag"]
ch{?}
he["A:Stop without issuing storage completion<br>Reread ownership and call-intent state"]
hf["A→S:CompleteMultipartUpload using saved manifest and exact UploadId<br>S→A:Completion response or ambiguous transport outcome<br>A:Parse response body, do not trust HTTP status alone<br>Record definitive or ambiguous call outcome<br>A→S:Read final object attributes"]
hg["S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
av{?}
hh["A:Verify size, metadata and provider checksum<br>A→D:Capture S; commit upload/job/outbox<br>[D]Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
ci{?}
hi["D→A:Transaction committed"]
hj["D→A:Commit failed or response lost<br>A:Preserve object and reread database outcome"]
hk["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
hl["A→D:Keep COMPLETING and schedule reconciliation<br>Do not infer failure from disappearance or timeout"]
hm["A→D:Keep COMPLETING and schedule reconciliation<br>[A/S]Do not inspect multipart state<br>or delete after an unknown object lookup"]
end

subgraph gF["F. Dispatch processing job through transactional outbox"]
f(["F. Dispatch processing job through transactional outbox"])
g{"Each due publishable outbox event"}
ml(["Done"])
hn["O→D:Claim event with dispatcher lease<br>where available_at is at or before database time<br>D→O:Event ID, job ID and payload<br>O→Q:Publish persistent message with mandatory routing<br>[O/Q]Durable exchange and queue<br>Explicit routing key and binding<br>Stable event ID and job ID"]
ac{?}
cj["Q→O:ACK and routing outcome accepted"]
ho["O→D:Mark event PUBLISHED"]
ck{?}
hp["[O/D]Event may be published again<br>consumer must be idempotent"]
hq["D→O:Event PUBLISHED"]
hr["Q→O:Returned message<br>O→D:Release lease and schedule retry"]
hs["Q→O:Publication rejected<br>O→D:Release lease and schedule retry"]
ht["Q→O:Publication outcome unknown<br>O→D:Release lease and schedule retry"]
end

subgraph gG["G. Deliver and claim processing job"]
hu(["G. Deliver and claim processing job"])
hv["Q→W:Deliver processing message<br>[W/Q]One delivery coordinator settles once; renewal only signals cancellation<br>Manual ACK; prefetch equals concurrency; timeout covers admission/attempt/handoff budgets<br>[W/D]Worker fence: job/attempt/version/owner, DB-time valid lease, eligible state<br>Local retries use bounded backoff/jitter and operation/attempt/lease deadlines<br>Only a successful new claim increments the shared G/H/L attempt count<br>[W/D]Required operations stop their stage on error and use H4; never run dependent steps<br>Progress/closure reporting optional; checksum/source metadata and terminal writes required<br>Unknown commits: bounded serialized primary resolution before repeating writes<br>[W/Q]Unresolved recovery: stop work, preserve outputs, individual basic.nack requeue=true multiple=false<br>Sustained DB outage: pause intake; resume after health probes with backoff/jitter<br>Channel loss requeues unacked deliveries; cancellation alone does not<br>W:Reserve enforced sandbox capacity; unavailable admission uses unclaimed handoff<br>W→D:Quota-first claim with output hold;<br>or defer via one due event, no new attempt<br>D→W:Confirmed claim/state after bounded resolution, or unresolved"]
h{?}
mm["W:Do not process; pause intake if DB, capacity or sandbox unavailable<br>W→Q:basic.nack requeue=true multiple=false"]
mn["W→Q:ACK duplicate delivery"]
mo["W→Q:ACK duplicate delivery<br>[W/D]Current owner continues; L1 recovers abandonment after expiry"]
mp["W→Q:ACK obsolete delivery; L1 fences expiry and schedules continuation"]
mq["W→Q:ACK only with independent due outbox event"]
hw["W→D:Commit FAILED and operator review; no new attempt or retry event"]
cl{?}
mr["W→Q:ACK delivery after durable failure"]
ms["W→Q:basic.nack requeue=true multiple=false"]
hx["[D]Job/attempt/version/owner/expiry/count<br>Resolve uncertain claims without creating another attempt"]
cm(["Run both routines concurrently"])
cn(["Joined"])
hy["W:Start renewal immediately after claim"]
n{"Until the processing attempt ends"}
hz["W→D:Renew current job/attempt/version/owner before safe lease deadline"]
aw{?}
ia["D→W:Lease extended"]
ib["W:Bounded renewal backoff with jitter; unknown response grants no extension"]
ic["W:Cancel attempt; reap P and stop new storage work; signal coordinator<br>[W/D]No unauthorized state writes or competing retries; H4 resolves disposition"]
co["W:Stop renewal when attempt context ends"]
id["W→D:Optional progress INSPECTING<br>W→S:Read original into capped private staging; verify complete expected bytes<br>S→W:Complete stream or operational failure<br>W:Calculate full-source SHA-256 while reading"]
ie["W→D:Persist canonical checksum under worker fence<br>[W/P]P: no network/secrets; non-root, read-only source and quota-backed scratch<br>Enforce CPU/RAM/swap/PIDs/FD/disk/inode/log/wall-time profiles before parsing<br>W stages bytes; P results untrusted; prove P stopped before collection<br>Confirmed budget breach: permanent operational FAILED, safe limit reason, no retry<br>Unknown stop: quarantine slot/workspace; pause intake<br>W→P:Run ffprobe in restricted local-file sandbox<br>P→W:Bounded untrusted JSON; obtain runtime evidence independently<br>W:Confirm runtime stop; validate bounded probe schema and media policy<br>[W]Hashing is separate from media inspection<br>Check container, codecs, duration, dimensions, frame rate and audio"]
cp{?}
if["W:Classify failure for H4; skip dependent processing<br>[W/D]Invalid media requires evidence; tool exit alone is insufficient<br>Downloads, temp disk and execution faults are operational"]
ig["W→D:Persist source metadata under worker fence; H starts only after confirmation"]
cq{?}
ih["W:Resolve required write in H4; skip H until confirmed"]
end

subgraph gH["H. Transcode and generate attempt-specific outputs"]
ii(["H. Transcode and generate attempt-specific outputs"])
ij["W→D:Optional progress TRANSCODING<br>W:Select output renditions<br>W→P:Transcode video and audio under the enforced profile<br>W→P:Generate HLS master and rendition playlists"]
ik["W→P:Generate poster and thumbnails<br>P→W:Untrusted artifacts/result; runtime must confirm sandbox stopped<br>W:Collect only after trusted stop proof; seal safe files; reject paths/links"]
cr{?}
il["W:Classify failure for H4; skip upload and finalization"]
im["W→D:Optional progress UPLOADING_OUTPUTS<br>W→D:Cover target/version/retry footprint before writes; quota failure uses H4"]
ad{"Each required rendition or artifact"}
in["W→S:PUT media/{mediaId}/attempts/{attemptId}/..."]
cs{?}
io["S→W:Upload successful"]
ip["S→W:Upload error; required output incomplete"]
iq["W→D:Optional progress VERIFYING_OUTPUTS<br>W→S:Verify attempt output inventory<br>S→W:FOUND inventory, CONFIRMED_NOT_FOUND, or UNKNOWN<br>W:Validate HLS manifests and references"]
ct{?}
ir["W→D:Optional progress FINALIZING<br>W→D:Quota-first capture output bytes with READY/active prefix/metadata under worker fence"]
ae{?}
cu["D→W:READY committed"]
is["W:Bounded finalization retry using verified outputs; unresolved result uses H4"]
it["W:Stop; preserve outputs; H4 verifies durable continuation"]
iu["W:Preserve outputs; H4 resolves transaction on primary before any retry"]
iv["W:Classify operational/output failure for H4"]
c{"Any G/H failure, cancellation or unresolved outcome"}
iw["W→D:H4 resolve transaction/state; apply worker fence and shared attempt limit<br>[W/D]Same-attempt retries do not increment count<br>Unknown outcomes cannot authorize retry events, output deletion or ACK"]
l{?}
cv["D→W:READY committed"]
ix["D→W:FAILED with creator-safe media reason"]
cw["D→W:Commit RETRYING, next-attempt time<br>and retry outbox event atomically"]
iy["D→W:FAILED with operational reason and operator review"]
iz["D→W:Durable terminal, owner, due event or L1-recoverable expired attempt"]
ja["W:Stop; preserve outputs; pause intake if DB unavailable"]
e["W:End processing context; stop local work and signal renewal to stop<br>W→D:Best-effort attempt-only closure/settlement evidence; missing proof stays UNKNOWN"]
jb["W:Coordinator settles once after local work and renewal stop"]
ax{?}
mt["W→Q:ACK original or obsolete delivery"]
mu["W→Q:Reject without requeue; configured dead-letter route"]
mv["W→Q:basic.nack requeue=true multiple=false"]
end

subgraph gI["I. Creator status polling runs independently during dispatch and processing"]
jc(["I. Creator status polling runs independently during dispatch and processing"])
ay{"While media is not READY or FAILED"}
jd["C→A:GET /media/{mediaId}/status<br>A:Authenticate creator<br>A→D:Read media and processing state<br>D→A:State, milestone and safe progress"]
je["A→C:QUEUED, PROCESSING,<br>RETRYING, READY or FAILED"]
cx{?}
mw["A→C:READY with poster and video metadata"]
mx["A→C:FAILED with creator-safe error code"]
end

subgraph gJ["J. Creator reviews and publishes content"]
az(["J. Creator reviews and publishes content"])
cy{"Creator requests publication"}
my(["Skip"])
jf["C→A:POST /content/{contentId}/publish; expectedContentVersion<br>A:Authenticate creator<br>A→D:In short transaction: authorize, lock content/version<br>and current referenced media in stable ID order<br>D→A:Current PRIMARY VIDEO, required asset states and access rules"]
af{?}
mz["A→C:403 Forbidden"]
na["A→C:409 Publication state conflict; 404 if draft missing"]
nb["A→C:422 Publication requirements not met"]
jg["A→D:Commit PUBLISHED, published_at and next content version;<br>replay keeps result; resolve commit before success<br>D→A:Content PUBLISHED"]
nc["A→C:Content published"]
end

subgraph gK["K. Scheduled upload reconciliation — independent workflow"]
jh(["K. Scheduled upload reconciliation — independent workflow"])
ji["A→D:Select unexpired INITIALIZING/INITIALIZING_RETRYABLE IDs<br>with expired/released leases; overdue reservations go to D2<br>D→A:Candidate upload IDs and expected attempt identities<br>[A/D]Exclude active leases and UPLOADING/later states<br>Abandoned history uses L discovery, never parent recovery"]
b{"Each lease-expired initialization candidate"}
jj["A→D:Claim current eligible ID: DB-time reservation valid, lease expired/released<br>Advance version/owner/lease; retain expires_at<br>D→A:Confirmed claim and exact attempt, or rejected/unknown"]
cz{?}
jk["A:Skip; reread unknown claims before work"]
da{?}
jl["A→S:Inspect exact UploadId<br>S→A:VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
ba{?}
db["A→D:Recover session and mark UPLOADING<br>[A/D]Init-fenced; rejected/unknown writes require reread"]
jm["A→D:Mark INITIALIZING_RETRYABLE"]
jn["[A/S]Preserve the recoverable state<br>and do not abort"]
jo["A→D:Retain for reconciliation retry"]
jp["A→S:List all multipart pages for the<br>exact attempt-specific object key<br>S→A:VERIFIED_EXISTS list,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
bb{?}
jq["A→D:Mark INITIALIZING_RETRYABLE"]
jr["[A/S]Do not infer absence<br>or delete anything"]
js["A→D:Retain for reconciliation retry"]
jt["[A/S]Never choose one and associate it<br>using the object key alone"]
ju["A→D:Under init fence recheck UploadId absent; atomically abandon,<br>set parent retryable and save exact orphan abort intents"]
dc{?}
bc{"Each unassociated UploadId"}
jv["A→D:Claim exact orphan cleanup intent and reconfirm abandoned eligibility<br>A→S:Abort exact orphaned UploadId<br>S→A:Abort response<br>A→S:If settled: qualified exact re-abort/reclamation verification"]
jw["S→A:CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
jx["A→D:Finish only multipart proof; else retain under cleanup lease; never reset parent"]
jy["A:No abort; reread claim, identity and intent"]
jz["[A/D]K1/K2 writes require init fence; deadline crossed: retain observations, route D2<br>Storage results alone grant no state change/abort"]
ka["A→D:Find stale COMPLETING sessions and review-flagged sessions due for read-only checks<br>D→A:Completion candidates"]
o{"Each stale completion"}
nd(["Done"])
kb["A→D:Claim expired completion lease with DB time; advance owner version<br>Load saved generation, admission/repair state, call history and deadline"]
bd{?}
kc["A:Skip candidate, do not mutate storage"]
kd["A→D:Preserve COMPLETING and flag internal inconsistency for operator review<br>[A/S]Do not submit completion or delete without verification inputs"]
ke["D→A:Owner/version, retained generation/storage identity and admission/repair state<br>A→D:If deadline reached, persist operator-review flag<br>and stop automatic completion submissions<br>A→S:Read final object attributes<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ag{?}
kf["A:Verify size, media metadata and provider checksum against saved manifest"]
be{?}
dd["A→D:Recover UPLOADED, quota S, job/outbox<br>[D]Fenced transaction, unique job and event<br>Clear review flag only after verified recovery"]
kg["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
kh["A→D:Keep COMPLETING and schedule non-destructive recheck"]
ki["A→D:Preserve COMPLETING and objects, retain operator review<br>Schedule only non-destructive storage checks"]
kj["A→S:Inspect exact multipart UploadId and read all part pages<br>S→A:VERIFIED_EXISTS, CONFIRMED_NOT_FOUND, or UNKNOWN"]
bf{?}
kk["A:Validate exact sizes/total S and stored manifest"]
de{?}
kl["A→D:Close generation admission; record repair pending; read issuer/call history<br>A→S:After proven quiescence: recheck object, then multipart only if object absent<br>A→D:Set UPLOADING only with safe proof; atomically advance generation/fence and release owner"]
df{?}
dg["D→A:UPLOADING reopened for repair"]
km["A→D:Keep COMPLETING and old manifest; reconcile without new calls"]
kn["A→D:Persist call intent for saved generation and exact storage identity<br>Guard owner/version/valid lease, open admission, deadline and no review flag"]
dh{?}
ko["A:Stop without issuing completion, reread guarded intent"]
kp["A→S:CompleteMultipartUpload using saved manifest and exact UploadId<br>S→A:Completion response or ambiguous transport outcome<br>A:Parse body and record call outcome, HTTP status alone is insufficient<br>A→S:Read final object attributes"]
kq["S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
bg{?}
kr["A:Verify size, metadata and checksum against saved manifest"]
di["A→D:Recover UPLOADED, quota S, job/outbox"]
ks["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
kt["A→D:Keep COMPLETING and schedule non-destructive recheck"]
ku["A→S:Recheck final object after multipart disappearance<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
bh{?}
kv["A:Verify size, metadata and checksum against saved manifest"]
dj["A→D:Recover UPLOADED, quota S, job/outbox"]
kw["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
kx["A→D:Preserve COMPLETING and unresolved call intents<br>Do not fail while an earlier request may be in flight"]
ky["A→D:Keep COMPLETING and schedule non-destructive recheck"]
kz["A→D:Preserve COMPLETING and retry non-destructive object lookup<br>[A/S]Do not inspect multipart state or delete any object"]
a["[A/D]Recovery commits, reopening and review updates are fenced<br>Failed or uncertain database commits are reread and retried idempotently<br>Missing manifest is an internal inconsistency: flag review and preserve objects"]
end

subgraph gL["L. Scheduled processing recovery and cleanup — independent workflow"]
p(["L. Scheduled processing recovery and cleanup — independent workflow"])
la["A→D:Find expired PROCESSING candidates<br>D→A:Stale processing attempts"]
q{"Each stale processing attempt"}
lb["A→D:Recheck PROCESSING, expected expired version and shared limit atomically<br>[D]DB-time expiry; no count increment<br>Resolve unknown commits on primary before repeating transitions"]
bi{?}
dk["A→D:Fence expired attempt and create retry transaction<br>[D]Atomically mark RETRYING and create one due retry outbox event"]
lc["A→D:Atomically mark FAILED and persist operator-review outcome<br>Create no retry event or attempt<br>[A/Q]Recovery owns no broker delivery and cannot reject one<br>Later duplicate deliveries observe FAILED and are acknowledged"]
ld["A:Reread unknown commit; bounded backoff during outage; no uncommitted publication"]
le["[A/S]Prefix sweeps may run while writes are unresolved; completion needs proof<br>Require abandoned/non-active target, closed writer, settled writes and a later full empty scan<br>Expiry/cancellation/timeout/quiet time cannot establish closure"]
lf["A→D:Find abandoned attempt prefixes<br>D→A:Non-active attempt IDs<br>A→D:Persist deduplicated DELETE_ATTEMPT_PREFIX intents<br>only for fenced, abandoned, non-active outputs"]
r{"Each abandoned attempt"}
lg["A→D:Claim prefix cleanup intent and reconfirm fenced abandoned eligibility"]
dl{?}
lh["A→S:Delete exact prefix objects/versions; inspect each result<br>S→A:Deletion response<br>A→S:Inspect all prefix pages/versions; final scan must follow settlement proof<br>S→A:CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
dm{?}
li["A→D:Fenced quota-first finish; recheck abandonment/active refs/scan proof; credit proven holds"]
lj["A→D:Retain intent; repeat sweeps with backoff; flag prolonged uncertainty"]
lk["A→D:Retain intent for reconciliation without deleting"]
ll["A→D:Claim due typed cleanup intents with a cleanup lease<br>[D]Includes cancellation, expiration, initialization orphans,<br>FAILED original deletions and abandoned output prefixes<br>D→A:Operation, exact target, cleanup identity and lease"]
s{"Each leased cleanup intent"}
lm["A→D:Reconfirm cleanup lease and target eligibility"]
dn{?}
ln["A→D:Preserve intent for reconciliation, do not delete or abort"]
bj{?}
lo["A→S:Abort exact provider, bucket, key and UploadId<br>A→S:If settled: qualified exact re-abort/reclamation verification"]
lp["A→S:Delete exact positively identified invalid object and version<br>A→S:Inspect that exact object or version"]
lq["A→S:Delete only abandoned/non-active prefix objects/versions<br>A→S:Full prefix scan; require prior writer-settlement proof to finish"]
bk["S→A:CONFIRMED_NOT_FOUND, VERIFIED_EXISTS, or UNKNOWN"]
do{?}
lr["A→D:Quota-first fenced intent/session gate; credit proven holds<br>[D]Only complete session gate permits ABORTED or EXPIRED<br>Other states stay unchanged; cleanup never republishes media"]
ls["A→D:Retain intent with bounded backoff and last outcome<br>Do not treat timeout or unknown result as deletion"]
lt["A→D:Claim separate abandoned-ID discovery lease, including D2-retired no-ID attempts<br>A→S:List all multipart pages for exact abandoned keys; include late UploadIds<br>S→A:Exact orphan UploadIds, confirmed absence, or UNKNOWN<br>A→D:Discovery-fenced: confirm abandonment, save exact abort intents<br>No parent reset; retain until all prior senders/creates conclusively closed"]
ne["A→D:Scheduled session/quota-release recheck, even for terminal parents/no due intents;<br>session gate; proof-only quota credit under ledger/proof guards<br>S:Lifecycle rule aborts old incomplete multipart uploads<br>[S]Final safety net for orphaned<br>multipart uploads<br>A→D:Archive old published outbox events<br>A→D:Report dead-letter jobs and durable operator-review outcomes<br>[A/S]Database state, S3 objects, processing attempts,<br>outbox events and RabbitMQ messages are reconciled idempotently"]
end

lu-->dp
dp-->dq
dq-->dr
dr-->ds
ds-->dt
dt-->du
du-->lv
dv-->dw
dw-->dx
dx-->bm
bm-->bn
bn-->|Authentication or authorization fails|lw
bn-->|Creator authorized|dy
dy-->bo
bo-->|"Invalid file/quota, or unqualified new admission/init"|lx
bo-->|Request valid|dz
dz-->u
u-->|"Idempotency or new-draft preconditions rejected"|ea
ea-->ly
u-->|"Existing usable/completed or overdue/pending/terminal reservation"|eb
eb-->lz
u-->|Unexpired reservation and initialization lease active|ec
ec-->ed
u-->|New or retryable initialization claimed|ee
ee-->ef
ef-->ah
ah-->|S3 initialization fails or outcome is unknown|eg
eg-->ai
ah-->|S3 initialization fails permanently|eh
eh-->ma
ah-->|S3 upload created|ei
ei-->aj
aj-->|Database acknowledges update|ej
ej-->bp
aj-->|Initialization save rejected by fencing|ek
ek-->el
aj-->|Database response is absent or ambiguous|em
em-->v
v-->|Exact UploadId saved for current unexpired UPLOADING attempt|en
en-->bp
v-->|"Obsolete/overdue/pending or another active owner"|eo
eo-->el
v-->|"UploadId absent; init fence permits abandonment"|ep
ep-->bq
bq-->|"Qualified multipart settlement/reclamation confirmed"|eq
bq-->|Abort or multipart proof unresolved|er
eq-->ai
er-->ai
v-->|PostgreSQL reread is unavailable|es
es-->ed
w-->i
i-. "Done; Parts ready; complete" .->ab
i-->|Run|et
et-->x
x-->|Session unauthorized|eu
x-->|"Session expired, aborted, or failed"|ev
x-->|"State/byte-enforcement/quota-hold preconditions unmet"|ew
x-->|Session active|ex
ex-->ey
ey-->m
m-->|Done|fe
m-->|Run|ez
ez-->ak
ak-->|Part accepted|fa
ak-->|Confirmed permission expiry|fb
fb-->fc
ak-->|Other upload error|fd
fa-->|Recheck|m
fc-->|Recheck|m
fd-->|Recheck|m
eu-->|Recheck|i
ev-->|Recheck|i
ew-->|Recheck|i
fe-->|Recheck|i
ff-->br
br-->|No|mb
br-->|Yes|fg
fg-->fh
fh-->fi
fi-->fj
fj-->bs
bs-->|Selected file does not match|mc
bs-->|Selected file matches|al
al-->|Done|fl
al-->|Run|fk
fk-->|Recheck|al
fl-->bt
bt-->|Complete listing and same eligible UPLOADING target|fm
fm-->fn
fn-->fo
fo-->fp
fp-->am
am-. "Done; Parts ready; complete" .->ab
am-->|Run|fq
fq-->|Recheck|am
bt-->|"Missing/inconclusive storage or concurrent state/target change"|fr
fr-->md
y-->me
y-->bu
bu-->|No|mf
bu-->|Yes|fs
fs-->z
z-->|Cancellation commit confirmed|ft
ft-->bv
bv-->|Known eligible exact UploadId|fu
fu-->an
an-->|"Qualified multipart settlement/reclamation confirmed"|fv
fv-->bw
an-->|"VERIFIED_EXISTS"|fw
fw-->bx
an-->|UNKNOWN or multipart proof incomplete|fx
fx-->by
bv-->|No known UploadId|fy
fy-->bz
z-->|Session is COMPLETING or UPLOADED|fz
fz-->ga
z-->|Session already pending or terminal|gb
gb-->gc
z-->|Claim changed or commit unknown|gd
gd-->ge
bw-->j
bx-->j
by-->j
bz-->j
ga-->j
gc-->j
ge-->j
y-->ca
ca-->|No|mg
ca-->|Yes|gf
gf-->aa
aa-->|Done|mh
aa-->|Run|gg
gg-->cb
cb-->|Transition accepted|gh
cb-->|"State/attempt changed or commit unknown"|gi
gh-->|Recheck|aa
gi-->|Recheck|aa
ab-->gj
gj-->k
k-->|Upload already UPLOADED or processing|mi
k-->|"Overdue UPLOADING or CANCEL_PENDING/EXPIRE_PENDING/ABORTED/EXPIRED/FAILED"|mj
k-->|Submitted manifest conflicts with active saved manifest|mk
k-->|Another completion attempt is active|d
k-->|Review flag set or reconciliation deadline reached|gk
gk-->d
k-->|Completion claim acquired|gl
gl-->ao
ao-->|FOUND|gm
gm-->ap
ap-->|Verification is VALID|gn
gn-->go
go-->cc
cc-->|Recovery transaction succeeds|gp
gp-->aq
cc-->|Recovery transaction fails|gq
gq-->ar
ap-->|Verification is INVALID|gr
gr-->cd
ap-->|Verification is UNKNOWN|gs
gs-->d
ao-->|"CONFIRMED_NOT_FOUND"|as
as-->|Done|at
as-->|Run|gt
gt-->|Recheck|as
at-->|Multipart lookup or sizes UNKNOWN|gu
gu-->d
at-->|"Multipart upload is CONFIRMED_NOT_FOUND"|gv
gv-->au
au-->|Recheck FOUND and verification is VALID|gw
gw-->ce
ce-->|Recovery transaction succeeds|aq
ce-->|Recovery transaction failed or outcome unknown|ar
au-->|Recheck FOUND and verification is INVALID|gx
gx-->cd
au-->|Recheck absent or lookup or verification UNKNOWN|gy
gy-->d
at-->|"Multipart upload is VERIFIED_EXISTS"|gz
gz-->cf
cf-->|"Parts missing/invalid or repair already pending"|ha
ha-->cg
cg-->|"Reopening committed; proof valid, object absent and multipart live"|hb
cg-->|Reopen gate not satisfied or database outcome unresolved|hc
hc-->d
cf-->|Parts valid|hd
hd-->ch
ch-->|"Completion-call guard rejected or database outcome unknown"|he
he-->d
ch-->|"Completion-call intent confirmed"|hf
hf-->hg
hg-->av
av-->|FOUND and verification is VALID|hh
hh-->ci
ci-->|Transaction succeeds|hi
hi-->aq
ci-->|Transaction fails after S3 success|hj
hj-->ar
av-->|FOUND and verification is INVALID|hk
hk-->cd
av-->|Object absent or lookup or verification UNKNOWN|hl
hl-->d
ao-->|UNKNOWN|hm
hm-->d
f-->g
g-->|Done|ml
g-->|Run|hn
hn-->ac
ac-->|Positive publisher confirm and no mandatory return|cj
cj-->ho
ho-->ck
ck-->|Dispatcher crashes before marking published|hp
ck-->|Published state saved|hq
ac-->|Mandatory return reports unroutable message|hr
ac-->|Publisher sends NACK|hs
ac-->|Confirm timeout or connection loss|ht
hp-->|Recheck|g
hq-->|Recheck|g
hr-->|Recheck|g
hs-->|Recheck|g
ht-->|Recheck|g
hu-->hv
hv-->h
h-->|Admission unavailable or claim unresolved after bounded recovery|mm
h-->|Job already READY or permanently FAILED|mn
h-->|Another worker owns a valid lease|mo
h-->|Confirmed expired PROCESSING attempt recoverable by L1|mp
h-->|"Job not due or durably quota-deferred"|mq
h-->|Attempt limit exhausted before claim|hw
hw-->cl
cl-->|Failure commit confirmed after bounded resolution|mr
cl-->|Failed or unresolved database outcome|ms
h-->|Job claim acquired|hx
hx-->cm
cm-->|"Independent lease-renewal routine"|hy
hy-->n
n-->|Done|co
n-->|Run|hz
hz-->aw
aw-->|Renewal accepted|ia
aw-->|"Transient failure within operation, attempt and safe lease budgets"|ib
aw-->|Ownership lost or stop cutoff reached|ic
ia-->|Recheck|n
ib-->|Recheck|n
ic-->|Recheck|n
co-->cn
cm-->|Fenced processing attempt|id
id-->ie
ie-->cp
cp-->|"Invalid source or read/inspection/required-write failure"|if
cp-->|Source inspection accepted|ig
ig-->cq
cq-->|"Source-metadata commit failed or unresolved"|ih
cq-->|"Source-metadata commit confirmed"|ii
ii-->ij
ij-->ik
ik-->cr
cr-->|"Generation, containment or output validation fails, or attempt cancelled"|il
cr-->|"Generation succeeds; sandbox stopped and outputs accepted"|im
im-->ad
ad-->|Done|iq
ad-->|Run|in
in-->cs
cs-->|Artifact stored|io
cs-->|Storage failure|ip
io-->|Recheck|ad
ip-->|Recheck|ad
iq-->ct
ct-->|Inventory FOUND and all required outputs verify|ir
ir-->ae
ae-->|READY commit confirmed|cu
ae-->|Confirmed rollback and same attempt remains authorized|is
ae-->|Confirmed ownership rejection|it
ae-->|Commit response lost or database error|iu
ct-->|"Output absent, invalid, or lookup UNKNOWN"|iv
if-->c
ih-->c
il-->c
cu-->c
is-->c
it-->c
iu-->c
iv-->c
c-->|No|e
c-->|Yes|iw
iw-->l
l-->|READY confirmed by resolution|cv
l-->|"Permanent invalid-media failure committed"|ix
l-->|Current retryable failure and retry transaction committed|cw
l-->|"Permanent operational failure, budget breach or exhausted limit committed"|iy
l-->|Confirmed terminal duplicate or recoverable stale ownership|iz
l-->|"Database/ownership outcome remains unresolved after bounded recovery"|ja
cv-->e
ix-->e
cw-->e
iy-->e
iz-->e
ja-->e
e-->cn
e-. "Attempt context ends: stop renewal" .->co
cn-->jb
jb-->ax
ax-->|"READY, media failure, retry or durable duplicate/continuation confirmed"|mt
ax-->|"Operational FAILED and operator-review commit confirmed"|mu
ax-->|No confirmed durable disposition|mv
jc-->ay
ay-->|Done|cx
ay-->|Run|jd
jd-->je
je-->|Recheck|ay
cx-->|Processing completed|mw
cx-->|Processing failed|mx
az-->cy
cy-->|No|my
cy-->|Yes|jf
jf-->af
af-->|Creator lacks publishing permission|mz
af-->|"Non-replay: stale/non-DRAFT, invalid PRIMARY or required media unusable/not READY"|na
af-->|"Non-replay: content metadata or access rules invalid"|nb
af-->|"Publication valid, or matching already-PUBLISHED replay"|jg
jg-->nc
jh-->ji
ji-->b
b-->|Done|jz
b-->|Run|jj
jj-->cz
cz-->|Claim rejected or outcome unknown|jk
cz-->|Recovery claim confirmed|da
da-->|Database stores an exact UploadId|jl
jl-->ba
ba-->|"VERIFIED_EXISTS"|db
ba-->|"CONFIRMED_NOT_FOUND"|jm
ba-->|UNKNOWN|jn
jn-->jo
da-->|Database has no UploadId|jp
jp-->bb
bb-->|"CONFIRMED_NOT_FOUND"|jq
bb-->|UNKNOWN|jr
jr-->js
bb-->|"VERIFIED_EXISTS with orphan UploadIds"|jt
jt-->ju
ju-->dc
dc-->|Abandonment and cleanup intents confirmed|bc
bc-->|Done|jx
bc-->|Run|jv
jv-->jw
jw-->|Recheck|bc
dc-->|Guard rejected or database outcome unknown|jy
jk-->|Recheck|b
db-->|Recheck|b
jm-->|Recheck|b
jo-->|Recheck|b
jq-->|Recheck|b
js-->|Recheck|b
jx-->|Recheck|b
jy-->|Recheck|b
jz-->ka
ka-->o
o-->|Done|nd
o-->|Run|kb
kb-->bd
bd-->|Another completion owner has a valid lease or claim lost|kc
bd-->|Stored completion manifest is missing|kd
bd-->|Recovery claim acquired|ke
ke-->ag
ag-->|FOUND|kf
kf-->be
be-->|Verification is VALID|dd
be-->|Verification is INVALID|kg
be-->|Verification is UNKNOWN|kh
ag-->|"CONFIRMED_NOT_FOUND and operator-review flag set"|ki
ag-->|"CONFIRMED_NOT_FOUND and automatic recovery permitted"|kj
kj-->bf
bf-->|"VERIFIED_EXISTS with known part sizes"|kk
kk-->de
de-->|"Parts missing/invalid or repair already pending"|kl
kl-->df
df-->|"Reopening committed; proof valid, object absent and multipart live"|dg
df-->|Reopen gate not satisfied or database outcome unresolved|km
de-->|Stored manifest is valid|kn
kn-->dh
dh-->|"Completion-call guard rejected or database outcome unknown"|ko
dh-->|"Completion-call intent confirmed"|kp
kp-->kq
kq-->bg
bg-->|FOUND and verification is VALID|kr
kr-->di
bg-->|FOUND and verification is INVALID|ks
bg-->|Absent or lookup or verification UNKNOWN|kt
bf-->|"Multipart upload is CONFIRMED_NOT_FOUND"|ku
ku-->bh
bh-->|Recheck FOUND and verification is VALID|kv
kv-->dj
bh-->|Recheck FOUND and verification is INVALID|kw
bh-->|Absent or lookup or verification UNKNOWN|kx
bf-->|Multipart lookup or sizes UNKNOWN|ky
ag-->|Object lookup is UNKNOWN|kz
dd-->a
kg-->a
kh-->a
ki-->a
dg-->a
km-->a
ko-->a
di-->a
ks-->a
kt-->a
dj-->a
kw-->a
kx-->a
ky-->a
kz-->a
kc-->|Recheck|o
kd-->|Recheck|o
a-->|Recheck|o
p-->la
la-->q
q-->|Done|le
q-->|Run|lb
lb-->bi
bi-->|Retries remain under the shared limit|dk
bi-->|Attempt limit exhausted|lc
bi-->|"State/lease changed or recovery outcome unresolved"|ld
dk-->|Recheck|q
lc-->|Recheck|q
ld-->|Recheck|q
le-->lf
lf-->r
r-->|Done|ll
r-->|Run|lg
lg-->dl
dl-->|Prefix cleanup lease and abandoned eligibility confirmed|lh
lh-->dm
dm-->|"Prefix absent in full post-settlement scan; closure proof confirmed"|li
dm-->|"Objects remain, storage UNKNOWN or writer settlement unproven"|lj
dl-->|Prefix lease lost or eligibility unknown|lk
li-->|Recheck|r
lj-->|Recheck|r
lk-->|Recheck|r
ll-->s
s-->|Done|lt
s-->|Run|lm
lm-->dn
dn-->|"Target is active, ownership changed, or eligibility unknown"|ln
dn-->|Cleanup target eligible|bj
bj-->|"Operation is ABORT_MULTIPART"|lo
bj-->|"Operation is DELETE_OBJECT"|lp
bj-->|"Operation is DELETE_ATTEMPT_PREFIX"|lq
lo-->bk
lp-->bk
lq-->bk
bk-->do
do-->|"Absence and applicable multipart/prefix settlement proof confirmed"|lr
do-->|Storage unresolved or prefix settlement proof missing|ls
ln-->|Recheck|s
lr-->|Recheck|s
ls-->|Recheck|s
lt-->ne
t-. "New upload" .->dv
t-. "Resume selected" .->ff
t-. "Cancel requested" .->y
t-. "Complete requested" .->ab
t-. "View progress" .->jc
t-. "Publish requested" .->az
bl-. "Scheduled expiration" .->y
bl-. "Due work" .->f
bl-. "Due work" .->jh
bl-. "Due work" .->p
bp-. "UPLOADING" .->w
ai-. "Retry upload; skip draft creation" .->bm
aq-. "Outbox event due" .->f
hb-. "Creator supplies missing parts" .->w
ar-. "Client retries completion" .->ab
cj-. "Broker delivers accepted message" .->hu
cw-. "Retry outbox due" .->f
cu-. "If attached, review current draft" .->az
cv-. "If attached, review current draft" .->az
db-. "Continue upload" .->w
dg-. "Reopened: repair allowed" .->w
dd-. "Recovered outbox due" .->f
di-. "Recovered outbox due" .->f
dj-. "Recovered outbox due" .->f
dk-. "Retry outbox due" .->f
bx-. "Scheduled abort cleanup" .->p
by-. "Scheduled abort cleanup" .->p
bz-. "Scheduled abort cleanup" .->p
bw-. "Cleanup pending" .->p
class lu,dp,dq,dr,ds,dt,du,lv,fe,fg,me,j,gn,hp,hx,jn,jr,jt,jz,a,le,nf,ng,nh,ni,nj,nk,nl,nm,nn,no,np n;
class bn,bo,u,ah,aj,v,bq,i,x,m,ak,br,bs,al,bt,am,bu,z,bv,an,ca,aa,cb,k,ao,ap,cc,as,at,au,ce,cf,cg,ch,av,ci,g,ac,ck,h,cl,n,aw,cp,cq,cr,ad,cs,ct,ae,c,l,ax,ay,cx,cy,af,b,cz,da,ba,bb,dc,bc,o,bd,ag,be,bf,de,df,dh,bg,bh,q,bi,r,dl,dm,s,dn,bj,do d;
class dv,w,ff,y,ab,f,hu,ii,jc,az,jh,p,t,bl e;
class mb,mf,mg,mh,ml,my,nd c;
class cm,cn p;
```

## Rebuild or verify

Run `node video-upload-lifecycle/scripts/build-master-flowchart.mjs` from the repository root to regenerate this chart and its coverage report. Add `--check` to verify both files without changing them. The generator rejects unrecognized syntax, undefined participants, unmatched control blocks, missing process letters, missing handoff targets, or uncovered source statements.
