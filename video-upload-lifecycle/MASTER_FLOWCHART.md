# Complete master video upload flowchart

[Overview and process index](README.md) · [Original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md) · [Source coverage](MASTER_FLOWCHART_COVERAGE.md)

IDCloudHost managed Object Storage is the selected S3-compatible service under the [infrastructure decision](README.md#intended-storage-provider). Account, endpoint, SDK and bucket configuration remain deferred; this provider choice does not resolve the [four open follow-up findings](README.md#open-follow-up-audit) or establish verified service behavior.

Follow-up finding 1 has an [exact part-size control](b-upload-parts.md#enforced-part-size-contract) specified; real S3/SDK qualification remains pending. New admission/initialization and part permissions fail closed until qualified. Finding 2 has an [atomic quota contract](a-initialize-upload.md#platform-quota-contract) specified; implementation and database acceptance tests are pending. Finding 3 has an [initialization-expiry contract](README.md#initialization-reservation-expiry-contract) specified; implementation and database/storage race tests are pending. Finding 4 has a [multipart cleanup completion contract](README.md#multipart-cleanup-completion-contract) specified; S3 qualification and runtime tests are pending. Multipart absence alone cannot finish cleanup or release quota.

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
md["[A/S]Storage lookups return FOUND or VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN<br>UNKNOWN never proves absence or authorizes deletion"]
ds["[A/D]Completion writes require owner/version, DB-time unexpired lease and eligible state<br>Reclaim only expired leases; fencing cannot cancel issued storage requests"]
dt["[A/D]Immutable manifest generation: ordered parts/ETags/checksums, admitted S/P and metadata,<br>provider/bucket/key/UploadId; reclaim advances ownership version only<br>Call history covers every issuer/version and SDK send; repair closes admission<br>Reopen needs closed issuers, non-successful settled calls and fresh absent object/live multipart<br>Unknown stays COMPLETING; retain old generations and proof"]
du["[A/S]Cleanup intents are durable and deduplicated by operation and exact target<br>ABORT_MULTIPART uses provider, bucket, key and UploadId<br>DELETE_OBJECT uses provider, bucket, key and object version when applicable<br>DELETE_ATTEMPT_PREFIX uses provider, bucket, prefix and attempt identity"]
dv["[A/D]Persist intent with state before deletion/abort; unknown commit: primary resolve first<br>Multipart finish needs closed permissions, qualified settled writes and post-settlement reclamation<br>Keep missing proof pending even on NoSuchUpload; no timeout/empty-scan shortcut<br>Quota: platform-first ledger/state; capture S/outputs; proof-only release"]
dw["[A/D]Parent: init ID/version/owner/lease; fixed expires_at<br>History: immutable ID/provider/bucket/key; observed UploadIds"]
dx["[A/D]Init fence: current ID/version/owner/state; DB-time lease and expires_at valid<br>Retry atomically abandons old ID, switches new ID/key and advances ownership<br>Irreversible abandonment; never extend expires_at"]
me["[A/S]Selection is not ownership; no transaction spans storage calls<br>History cannot promote/reset parent<br>Init abort needs durable abandonment and exact-target intent"]
t(["Creator<br>Start/resume/cancel/complete/poll/publish"])
bl(["Schedules<br>Dispatch/upload/processing recovery"])
no["Creator Studio video upload.<br>Browser → private IDCloudHost S3.<br>API: authorization/upload state/jobs/recovery.<br>Entitlement/HLS playback: separate lifecycle."]
np["C = Creator Browser<br>A = Backend API<br>D = PostgreSQL<br>S = IDCloudHost S3<br>O = Outbox Dispatcher<br>Q = RabbitMQ<br>W = Trusted Worker Coordinator<br>P = Isolated Media Tools"]
nq["Opaque ETags.<br>Worker SHA-256: canonical full-object integrity.<br>ffprobe: media structure.<br>Through publication; recovery for incomplete states."]
nr["Status: Proposed architecture. This describes the intended end-to-end lifecycle and is not implemented yet."]
ns["the S3-supported multipart checksum algorithm and capabilities;"]
nt["the byte ranges and sample size used by the browser resume fingerprint;"]
nu["lease durations, renewal intervals and reconciliation windows based on measured processing times;"]
nv["a finite fixed reservation lifetime from first admission, never extended by retry/recovery/resume;"]
nw["one maximum total processing-attempt count and retry backoff policy;"]
nx["cleanup retry schedules and the internal operator-review reporting destination; and"]
ny["RabbitMQ exchange, queue, and routing-key names."]
end

subgraph gA["A. Initialize upload"]
dy(["A. Initialize upload"])
dz["C→A:POST /platforms/{platformId}/content; idempotency key<br>A→D:Authorized idempotent VIDEO DRAFT creation/replay<br>D→A:Content ID/state/version or error"]
ea["A→C:Draft identity; stop if not editable<br>[A/D]Draft edits require current version; detachment/deletion retain media<br>Workers never restore links or publish"]
bm["C→A:POST /platforms/{platformId}/uploads<br>[C]Filename, size, type, resume fingerprint inputs,<br>contentId, expectedContentVersion, upload idempotency key<br>A:Authenticate creator session<br>A→D:Load platform ownership and permissions<br>D→A:Owner or permitted operator"]
bn{?}
mf["A→C:401 or 403"]
eb["A:Validate file/size; qualify new admission/init and new-only quota"]
bo{?}
mg["A→C:413/422 invalid input; 503 unqualified, no new upload"]
ec["A:Hash initialization request<br>A→D:Quota-first reserve/load; new: VIDEO DRAFT/version;<br>replay never restores links<br>[D]Unique platform ID<br>+ idempotency key<br>+ request hash"]
u{?}
ed["D→A:Request/hash, permission, draft or version conflict"]
mh["A→C:409 conflict, 404 missing draft or 403 denied"]
ee["D→A:Existing upload and current state"]
mi["A→C:Existing session or terminal result"]
ef["D→A:Initialization already in progress"]
eg["A→C:202 Initialization pending"]
eh["D→A:Reserved media ID and upload ID,<br>initialization transaction still open<br>A:Generate unique initialization attempt ID<br>A:Build attempt-specific private object key<br>[A]originals/{platformId}/{mediaId}/<br>{initializationAttemptId}/source<br>A→D:Commit: init-fenced abandon/switch ID/key/version/lease;<br>new: fixed DB-time expires_at, S+O hold, media/upload, S/P, required PRIMARY, next content version"]
ei["D→A:Committed attempt ID/key, init version, owner and expiry<br>[A/D]A retry uses the same idempotency key<br>but creates a new attempt ID and object key<br>[A/D]Close transactions before replies/storage; confirm qualification/fence before dispatch<br>Unknown commit: primary resolve, no storage<br>Overdue: D2; preserve late IDs, no init/save<br>A→S:CreateMultipartUpload<br>[A]Attempt-specific object key<br>and configured checksum algorithm"]
ah{?}
ej["S→A:Retryable or ambiguous result<br>A→D:Preserve attempt; init-fenced INITIALIZING_RETRYABLE and lease release"]
ai["A→C:Retry with the same idempotency key"]
ek["S→A:Non-retryable initialization error<br>A→D:Init-fenced initialization FAILED"]
mj["A→C:Terminal initialization failure"]
el["S→A:Exact S3 UploadId<br>A→D:Atomically save exact attempt/UploadId and init-fenced UPLOADING"]
aj{?}
em["D→A:Session UPLOADING"]
bp["A→C:Upload/media IDs, reserved content version, part size/expiry"]
en["A→D:Save late UploadId in history<br>If abandoned, save exact ABORT_MULTIPART intent<br>[A/S]No abort of active attempts; no parent reset<br>Unknown save: reconcile"]
eo["A→C:Current pending/unavailable state"]
ep["D→A:Commit outcome unknown<br>A→D:Serialized primary reread: resolve prior save before abandonment"]
v{?}
eq["D→A:Session UPLOADING"]
er["A→D:Save history; cleanup only if abandoned<br>No parent overwrite/active-attempt abort"]
es["D→A:Attempt has no UploadId<br>A→D:Atomically abandon under init fence, set parent retryable,<br>persist exact ABORT_MULTIPART intent<br>A→S:Exact abort and qualified multipart cleanup gate"]
bq{?}
et["S→A:Post-settlement exact storage reclaimed<br>A→D:Finish confirmed cleanup intent; never reset parent"]
eu["S→A:Cleanup unresolved<br>A→D:Retain historical cleanup pending; never reset parent"]
ev["D→A:Reservation state unknown<br>[A/S]Preserve the S3 upload<br>Do not abort or guess<br>A→D:Best-effort flag for reconciliation"]
end

subgraph gB["B. Request signed URLs and upload parts"]
w(["B. Request signed URLs and upload parts"])
i{"Each batch of required parts"}
ew["C→A:POST /uploads/{uploadId}/parts/urls<br>[C]Requested part numbers<br>A:Authenticate creator<br>A→D:Load and authorize upload session<br>D→A:Session state and ownership"]
x{?}
ex["A→C:403 Forbidden"]
ey["A→C:Upload session unavailable"]
ez["A→C:Current state or 503; no part URL"]
fa["A:Validate part range; derive exact bytes<br>A→D:Before URL reply: commit exact permission scope/absolute expiry and proof revision<br>Guard open admission; unknown commit: no URL"]
fb["A→C:Size-bound URLs/expectedBytes/headers; expiry capped at reservation deadline; invalid range: 400"]
m{"Each part, possibly in parallel"}
fc["C→S:PUT exact bytes/checksum"]
ak{?}
fd["S→C:ETag and checksum result<br>[C]Store part number, opaque ETag,<br>and checksum locally"]
fe["S→C:Permission expired<br>C→A:Request replacement URL"]
ff["A→C:Same-size B1 URL"]
fg["S→C:Upload error<br>[C]Transient: retry with backoff<br>Size/validation: stop unchanged retries"]
fh["[C]Calculate and display<br>browser-side upload progress"]
end

subgraph gC["C. Resume interrupted upload — independent optional path"]
fi(["C. Resume interrupted upload — independent optional path"])
br{"Browser closed or connection interrupted"}
mk(["Skip"])
fj["[D]Session remains UPLOADING"]
fk["C→A:GET /uploads/incomplete<br>A:Authenticate creator<br>A→D:Find creator's unexpired UPLOADING sessions<br>D→A:Incomplete upload sessions"]
fl["A→C:Resume options<br>[C]Creator selects original file again"]
fm["C→A:POST /uploads/{uploadId}/resume<br>[C]Size, lastModified and sampled SHA-256<br>from beginning, middle and end<br>Filename is informational<br>A→D:Authorize unexpired UPLOADING; load fingerprint/session<br>D→A:Fingerprint, key, UploadId, part size<br>A:Compare resume fingerprint<br>with the stored fingerprint<br>[A]Fingerprint prevents accidental mismatch<br>It is not an integrity guarantee"]
bs{?}
ml["A→C:409 File does not match upload"]
al{"Until complete listing, missing storage or request budget exhausted"}
fn["A→S:ListParts with continuation marker<br>S→A:Valid page/marker, missing or UNKNOWN"]
fo["A→D:Within budget: reauthorize/reread state, target and DB-time expiry"]
bt{?}
fp["A:Verify stored sizes; build completed/missing parts"]
fq["A→C:Part size, completed parts, missing parts<br>[C]Browser skips completed parts"]
fr["C→A:Request URLs for missing parts<br>A→D:Check B1 state/qualification/bytes<br>D→A:Session active"]
fs["A→C:Same-size B1 URLs"]
am{"Each missing part"}
ft["C→S:PUT exact bytes/checksum<br>S→C:Opaque ETag and checksum result"]
fu["A:C4 bounded fresh-target retry; no read/retry budget: 503"]
mm["A→C:Current/denied/pending result; 409 missing/unavailable, 503 unresolved<br>No partial plan/URL; no state, identity or quota mutation"]
end

subgraph gD["D. Cancel or expire upload — independent terminal paths"]
y(["D. Cancel or expire upload — independent terminal paths"])
mn["[A/D]Session gate: all intents done, discovery settled, no late targets<br>Serialize on parent; only then terminal and cleanup_pending=false<br>Else pending, cleanup_pending=true; resolve unknown commits on primary"]
bu{"Creator requests cancellation"}
mo(["Skip"])
fv["C→A:DELETE /uploads/{uploadId}<br>A:Authorize creator/platform<br>A→D:Claim INITIALIZING/INITIALIZING_RETRYABLE/UPLOADING cancellation on current ID/version;<br>CANCEL_PENDING; fence init; close part admission/proof revision<br>[D]If initializing, atomically abandon; retain history/creates<br>cleanup_pending=true; known-ID intents, unknown-ID discovery"]
z{?}
fw["D→A:Session reserved for cancellation"]
bv{?}
fx["A→S:Abort exact UploadId under confirmed cleanup claim<br>S→A:Abort response<br>A→S:If settled: qualified exact re-abort/reclamation verification"]
an{?}
fy["S→A:Post-settlement exact storage reclaimed<br>A→D:Quota-first intent/session gate for ABORTED; proof-only credit"]
bw["A→C:Upload cancelled only if ABORTED confirmed;<br>otherwise cancellation accepted"]
fz["S→A:Multipart upload still exists<br>A→D:Keep CANCEL_PENDING<br>and cleanup_pending = true"]
bx["A→C:Cancellation accepted"]
ga["S→A:Storage result is inconclusive<br>[A/S]Do not infer absence or delete<br>from an unknown result<br>A→D:Keep CANCEL_PENDING<br>and cleanup_pending = true"]
by["A→C:Cancellation accepted"]
gb["A:L3 discovery/pending-session check; no fictional abort or quota credit"]
bz["A→C:Cancellation accepted"]
gc["D→A:Cancellation rejected"]
gd["A→C:409 Upload can no longer be cancelled"]
ge["D→A:Existing accepted state; preserve terminal target"]
gf["A→C:Return existing result"]
gg["A:Primary resolve/reselect; no abort or success without confirmed claim"]
gh["A→C:Current state or 503 unresolved cancellation"]
j["[C]Cancelled flow ends here"]
ca{"Scheduled upload expiration"}
mp(["Skip"])
gi["A→D:Find INITIALIZING/INITIALIZING_RETRYABLE/UPLOADING past fixed expires_at<br>D→A:Expiration candidates"]
aa{"Each expiration candidate"}
mq(["Done"])
gj["A→D:Recheck ID/version/state/deadline; EXPIRE_PENDING, invalidate init owner,<br>close part admission, advance proof revision, cleanup_pending=true<br>[D]Abandon current init only; retain history/unresolved creates<br>Known IDs: exact abort intents; unknown: discovery<br>Active lease never extends deadline; exclude COMPLETING; no automatic quota release"]
cb{?}
gk["D→A:Session reserved for expiration<br>A:L3: D3 for known IDs; discovery otherwise<br>Full session gate for EXPIRED; unknown stays pending"]
gl["D→A:Reread/reselect on primary; honor newer state<br>No cleanup without confirmed intent/claim"]
end

subgraph gE["E. Complete, recover, and verify upload"]
ab(["E. Complete, recover, and verify upload"])
gm["C→A:POST /uploads/{uploadId}/complete<br>[C]Ordered part numbers,<br>opaque ETags and part checksums<br>A:Authenticate creator and validate manifest syntax<br>A→D:Authorize and claim completion; save manifest/hash for a new generation<br>[D]Guard unexpired UPLOADING to COMPLETING, or reclaim expired COMPLETING lease<br>Advance owner version; retain saved generation and admission/repair state<br>Record owner, lease expiry and separate reconciliation deadline; D2 excludes COMPLETING<br>D→A:State, saved manifest/storage identity,<br>generation, owner version and admission/repair/review state"]
k{?}
mr["A→C:Existing media ID and status"]
ms["A→C:Upload cannot be completed"]
mt["A→C:409 Completion manifest conflict"]
d["A→C:202 Completion pending"]
gn["A→D:Keep COMPLETING and durably flag operator review<br>Stop automatic completion submissions, retain objects"]
go["A→S:Read final object attributes<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ao{?}
gp["A:Verify size, media metadata,<br>and provider checksum against saved manifest"]
ap{?}
gq["[A/S]Previous S3 completion succeeded<br>but database update did not"]
gr["A→D:Capture S; recover upload/job/outbox<br>[D]Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
cc{?}
gs["D→A:Recovery committed"]
aq["A→C:202 Media QUEUED"]
gt["D→A:Commit failed or response lost<br>[A/D]Preserve object and reread database outcome<br>Reconciliation retries the idempotent transaction"]
ar["A→C:503 Retry completion request"]
gu["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
cd["A→C:Upload verification failed"]
gv["A→D:Keep COMPLETING and schedule reconciliation"]
as{"Until every ListParts page is read or lookup becomes inconclusive or absent"}
gw["A→S:ListParts with continuation marker<br>S→A:VERIFIED_EXISTS page,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
at{?}
gx["A→D:Keep COMPLETING and schedule reconciliation"]
gy["A→S:Recheck final object after multipart disappearance<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
au{?}
gz["A:Verify size, metadata and checksum against saved manifest<br>A→D:Capture S; recover upload/job/outbox<br>[D]Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
ce{?}
ha["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
hb["A→D:Keep COMPLETING and record unresolved completion outcome<br>An older storage request may still be in flight"]
hc["A:Validate part count/order, exact sizes/total S,<br>ETags/checksums against plan/manifest"]
cf{?}
hd["A→D:Close generation admission; record repair pending; read issuer/call history<br>A→S:After proven quiescence: recheck object, then multipart only if object absent<br>A→D:Set UPLOADING only with safe proof; atomically advance generation/fence and release owner"]
cg{?}
he["A→C:Missing or invalid parts"]
hf["A→D:Keep COMPLETING and old manifest; reconcile without new calls"]
hg["A→D:Persist call intent for saved generation and exact storage identity<br>Guard owner/version/valid lease, open admission, deadline and no review flag"]
ch{?}
hh["A:Stop without issuing storage completion<br>Reread ownership and call-intent state"]
hi["A→S:CompleteMultipartUpload using saved manifest and exact UploadId<br>S→A:Completion response or ambiguous transport outcome<br>A:Parse response body, do not trust HTTP status alone<br>Record definitive or ambiguous call outcome<br>A→S:Read final object attributes"]
hj["S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
av{?}
hk["A:Verify size, metadata and provider checksum<br>A→D:Capture S; commit upload/job/outbox<br>[D]Require current completion version and owner<br>Upload = UPLOADED, media = QUEUED<br>Unique job and outbox event, clear operator-review flag"]
ci{?}
hl["D→A:Transaction committed"]
hm["D→A:Commit failed or response lost<br>A:Preserve object and reread database outcome"]
hn["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
ho["A→D:Keep COMPLETING and schedule reconciliation<br>Do not infer failure from disappearance or timeout"]
hp["A→D:Keep COMPLETING and schedule reconciliation<br>[A/S]Do not inspect multipart state<br>or delete after an unknown object lookup"]
end

subgraph gF["F. Dispatch processing job through transactional outbox"]
f(["F. Dispatch processing job through transactional outbox"])
g{"Each due publishable outbox event"}
mu(["Done"])
hq["O→D:Claim event with dispatcher lease<br>where available_at is at or before database time<br>D→O:Event ID, job ID and payload<br>O→Q:Publish persistent message with mandatory routing<br>[O/Q]Durable exchange and queue<br>Explicit routing key and binding<br>Stable event ID and job ID"]
ac{?}
cj["Q→O:ACK and routing outcome accepted"]
hr["O→D:Mark event PUBLISHED"]
ck{?}
hs["[O/D]Event may be published again<br>consumer must be idempotent"]
ht["D→O:Event PUBLISHED"]
hu["Q→O:Returned message<br>O→D:Release lease and schedule retry"]
hv["Q→O:Publication rejected<br>O→D:Release lease and schedule retry"]
hw["Q→O:Publication outcome unknown<br>O→D:Release lease and schedule retry"]
end

subgraph gG["G. Deliver and claim processing job"]
hx(["G. Deliver and claim processing job"])
hy["Q→W:Deliver processing message<br>[W/Q]One delivery coordinator settles once; renewal only signals cancellation<br>Manual ACK; prefetch equals concurrency; timeout covers admission/attempt/handoff budgets<br>[W/D]Worker fence: job/attempt/version/owner, DB-time valid lease, eligible state<br>Local retries use bounded backoff/jitter and operation/attempt/lease deadlines<br>Only a successful new claim increments the shared G/H/L attempt count<br>[W/D]Required operations stop their stage on error and use H4; never run dependent steps<br>Progress/closure reporting optional; checksum/source metadata and terminal writes required<br>Unknown commits: bounded serialized primary resolution before repeating writes<br>[W/Q]Unresolved recovery: stop work, preserve outputs, individual basic.nack requeue=true multiple=false<br>Sustained DB outage: pause intake; resume after health probes with backoff/jitter<br>Channel loss requeues unacked deliveries; cancellation alone does not<br>W:Reserve enforced sandbox capacity; unavailable admission uses unclaimed handoff<br>W→D:Quota-first claim with output hold;<br>or defer via one due event, no new attempt<br>D→W:Confirmed claim/state after bounded resolution, or unresolved"]
h{?}
mv["W:Do not process; pause intake if DB, capacity or sandbox unavailable<br>W→Q:basic.nack requeue=true multiple=false"]
mw["W→Q:ACK duplicate delivery"]
mx["W→Q:ACK duplicate delivery<br>[W/D]Current owner continues; L1 recovers abandonment after expiry"]
my["W→Q:ACK obsolete delivery; L1 fences expiry and schedules continuation"]
mz["W→Q:ACK only with independent due outbox event"]
hz["W→D:Commit FAILED and operator review; no new attempt or retry event"]
cl{?}
na["W→Q:ACK delivery after durable failure"]
nb["W→Q:basic.nack requeue=true multiple=false"]
ia["[D]Job/attempt/version/owner/expiry/count<br>Resolve uncertain claims without creating another attempt"]
cm(["Run both routines concurrently"])
cn(["Joined"])
ib["W:Start renewal immediately after claim"]
n{"Until the processing attempt ends"}
ic["W→D:Renew current job/attempt/version/owner before safe lease deadline"]
aw{?}
id["D→W:Lease extended"]
ie["W:Bounded renewal backoff with jitter; unknown response grants no extension"]
if["W:Cancel attempt; reap P and stop new storage work; signal coordinator<br>[W/D]No unauthorized state writes or competing retries; H4 resolves disposition"]
co["W:Stop renewal when attempt context ends"]
ig["W→D:Optional progress INSPECTING<br>W→S:Read/hash original into capped staging; check expected bytes<br>S→W:Complete stream or operational failure"]
cp{?}
ih["W:Discard partial digest; H4; no checksum save or parsing"]
ii["W:Finalize full-source SHA-256<br>W→D:Persist canonical checksum under worker fence"]
cq{?}
ij["W:H4 resolves required write; no probe until confirmed"]
ik["[W/P]P: no network/secrets; non-root, read-only source and quota-backed scratch<br>Enforce CPU/RAM/swap/PIDs/FD/disk/inode/log/wall-time profiles before parsing<br>W stages bytes; P results untrusted; prove P stopped before collection<br>Confirmed budget breach: permanent operational FAILED, safe limit reason, no retry<br>Unknown stop: quarantine slot/workspace; pause intake"]
il["W→P:Run ffprobe in restricted local-file sandbox<br>P→W:Bounded untrusted JSON; runtime evidence obtained independently<br>W:Check trusted whole-invocation stop evidence"]
cr{?}
im["W:Quarantine charged slot/workspace; pause intake; H4; no metadata collection"]
in["W:Validate bounded probe schema and media policy<br>[W]Hashing differs from inspection; validate container/codecs/duration/dimensions/frame rate/audio"]
cs{?}
io["W:Classify failure for H4; skip dependent processing<br>[W/D]Invalid media requires evidence; tool exit alone is insufficient<br>Downloads, temp disk and execution faults are operational"]
ip["W→D:Persist source metadata under worker fence; H starts only after confirmation"]
ct{?}
iq["W:Resolve required write in H4; skip H until confirmed"]
end

subgraph gH["H. Transcode and generate attempt-specific outputs"]
ir(["H. Transcode and generate attempt-specific outputs"])
is["W→D:Optional progress TRANSCODING<br>W:Select output renditions<br>W→P:Transcode video and audio under the enforced profile<br>W→P:Generate HLS master and rendition playlists"]
it["W→P:Generate poster and thumbnails<br>P→W:Untrusted artifacts/result; runtime must confirm sandbox stopped<br>W:Collect only after trusted stop proof; seal safe files; reject paths/links"]
cu{?}
iu["W:Classify failure for H4; skip upload and finalization"]
iv["W→D:Optional progress UPLOADING_OUTPUTS<br>W→D:Cover target/version/retry footprint before writes; quota failure uses H4"]
ad{"Each required rendition or artifact"}
iw["W→S:PUT media/{mediaId}/attempts/{attemptId}/..."]
cv{?}
ix["S→W:Upload successful"]
iy["S→W:Upload error; required output incomplete"]
iz["W→D:Optional progress VERIFYING_OUTPUTS<br>W→S:Verify attempt output inventory<br>S→W:FOUND inventory, CONFIRMED_NOT_FOUND, or UNKNOWN<br>W:Validate HLS manifests and references"]
cw{?}
ja["W→D:Optional progress FINALIZING<br>W→D:Quota-first capture output bytes with READY/active prefix/metadata under worker fence"]
ae{?}
cx["D→W:READY committed"]
jb["W:Bounded finalization retry using verified outputs; unresolved result uses H4"]
jc["W:Stop; preserve outputs; H4 verifies durable continuation"]
jd["W:Preserve outputs; H4 resolves transaction on primary before any retry"]
je["W:Classify operational/output failure for H4"]
b{"Any G/H failure, cancellation or unresolved outcome"}
jf["W→D:H4 resolve transaction/state; apply worker fence and shared attempt limit<br>[W/D]Same-attempt retries do not increment count<br>Unknown outcomes cannot authorize retry events, output deletion or ACK"]
l{?}
cy["D→W:READY committed"]
jg["D→W:FAILED with creator-safe media reason"]
cz["D→W:Commit RETRYING, next-attempt time<br>and retry outbox event atomically"]
jh["D→W:FAILED with operational reason and operator review"]
ji["D→W:Durable terminal, owner, due event or L1-recoverable expired attempt"]
jj["W:Stop; preserve outputs; pause intake if DB unavailable"]
e["W:End processing context; stop local work and signal renewal to stop<br>W→D:Best-effort attempt-only closure/settlement evidence; missing proof stays UNKNOWN"]
jk["W:Coordinator settles once after local work and renewal stop"]
ax{?}
nc["W→Q:ACK original or obsolete delivery"]
nd["W→Q:Reject without requeue; configured dead-letter route"]
ne["W→Q:basic.nack requeue=true multiple=false"]
end

subgraph gI["I. Creator status polling runs independently during dispatch and processing"]
jl(["I. Creator status polling runs independently during dispatch and processing"])
ay{"While media is not READY or FAILED"}
jm["C→A:GET /media/{mediaId}/status<br>A:Authenticate creator<br>A→D:Read media and processing state<br>D→A:State, milestone and safe progress"]
jn["A→C:QUEUED, PROCESSING,<br>RETRYING, READY or FAILED"]
da{?}
nf["A→C:READY with poster and video metadata"]
ng["A→C:FAILED with creator-safe error code"]
end

subgraph gJ["J. Creator reviews and publishes content"]
az(["J. Creator reviews and publishes content"])
db{"Creator requests publication"}
nh(["Skip"])
jo["C→A:POST /content/{contentId}/publish; expectedContentVersion<br>A:Authenticate creator<br>A→D:In short transaction: authorize, lock content/version<br>and current referenced media in stable ID order<br>D→A:Current PRIMARY VIDEO, required asset states and access rules"]
af{?}
ni["A→C:403 Forbidden"]
nj["A→C:409 Publication state conflict; 404 if draft missing"]
nk["A→C:422 Publication requirements not met"]
jp["A→D:Commit PUBLISHED, published_at and next content version;<br>replay keeps result; resolve commit before success<br>D→A:Content PUBLISHED"]
nl["A→C:Content published"]
end

subgraph gK["K. Scheduled upload reconciliation — independent workflow"]
jq(["K. Scheduled upload reconciliation — independent workflow"])
jr["A→D:Select unexpired INITIALIZING/INITIALIZING_RETRYABLE IDs<br>with expired/released leases; overdue reservations go to D2<br>D→A:Candidate upload IDs and expected attempt identities<br>[A/D]Exclude active leases and UPLOADING/later states<br>Abandoned history uses L discovery, never parent recovery"]
c{"Each lease-expired initialization candidate"}
js["A→D:Claim current eligible ID: DB-time reservation valid, lease expired/released<br>Advance version/owner/lease; retain expires_at<br>D→A:Confirmed claim and exact attempt, or rejected/unknown"]
dc{?}
jt["A:Skip; reread unknown claims before work"]
dd{?}
ju["A→S:Inspect exact UploadId<br>S→A:VERIFIED_EXISTS,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
ba{?}
de["A→D:Recover session and mark UPLOADING<br>[A/D]Init-fenced; rejected/unknown writes require reread"]
jv["A→D:Mark INITIALIZING_RETRYABLE"]
jw["[A/S]Preserve the recoverable state<br>and do not abort"]
jx["A→D:Retain for reconciliation retry"]
jy["A→S:List all multipart pages for the<br>exact attempt-specific object key<br>S→A:VERIFIED_EXISTS list,<br>CONFIRMED_NOT_FOUND, or UNKNOWN"]
bb{?}
jz["A→D:Mark INITIALIZING_RETRYABLE"]
ka["[A/S]Do not infer absence<br>or delete anything"]
kb["A→D:Retain for reconciliation retry"]
kc["[A/S]Never choose one and associate it<br>using the object key alone"]
kd["A→D:Under init fence recheck UploadId absent; atomically abandon,<br>set parent retryable and save exact orphan abort intents"]
df{?}
bc{"Each unassociated UploadId"}
ke["A→D:Claim exact orphan cleanup intent and reconfirm abandoned eligibility<br>A→S:Abort exact orphaned UploadId<br>S→A:Abort response<br>A→S:If settled: qualified exact re-abort/reclamation verification"]
kf["S→A:CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
kg["A→D:Finish only multipart proof; else retain under cleanup lease; never reset parent"]
kh["A:No abort; reread claim, identity and intent"]
ki["[A/D]K1/K2 writes require init fence; deadline crossed: retain observations, route D2<br>Storage results alone grant no state change/abort"]
kj["A→D:Find stale COMPLETING sessions and review-flagged sessions due for read-only checks<br>D→A:Completion candidates"]
o{"Each stale completion"}
nm(["Done"])
kk["A→D:Claim expired completion lease with DB time; advance owner version<br>Load saved generation, admission/repair state, call history and deadline"]
bd{?}
kl["A:Skip candidate, do not mutate storage"]
km["A→D:Preserve COMPLETING and flag internal inconsistency for operator review<br>[A/S]Do not submit completion or delete without verification inputs"]
kn["D→A:Owner/version, retained generation/storage identity and admission/repair state<br>A→D:If deadline reached, persist operator-review flag<br>and stop automatic completion submissions<br>A→S:Read final object attributes<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
ag{?}
ko["A:Verify size, media metadata and provider checksum against saved manifest"]
be{?}
dg["A→D:Recover UPLOADED, quota S, job/outbox<br>[D]Fenced transaction, unique job and event<br>Clear review flag only after verified recovery"]
kp["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
kq["A→D:Keep COMPLETING and schedule non-destructive recheck"]
kr["A→D:Preserve COMPLETING and objects, retain operator review<br>Schedule only non-destructive storage checks"]
ks["A→S:Inspect exact multipart UploadId and read all part pages<br>S→A:VERIFIED_EXISTS, CONFIRMED_NOT_FOUND, or UNKNOWN"]
bf{?}
kt["A:Validate exact sizes/total S and stored manifest"]
dh{?}
ku["A→D:Close generation admission; record repair pending; read issuer/call history<br>A→S:After proven quiescence: recheck object, then multipart only if object absent<br>A→D:Set UPLOADING only with safe proof; atomically advance generation/fence and release owner"]
di{?}
dj["D→A:UPLOADING reopened for repair"]
kv["A→D:Keep COMPLETING and old manifest; reconcile without new calls"]
kw["A→D:Persist call intent for saved generation and exact storage identity<br>Guard owner/version/valid lease, open admission, deadline and no review flag"]
dk{?}
kx["A:Stop without issuing completion, reread guarded intent"]
ky["A→S:CompleteMultipartUpload using saved manifest and exact UploadId<br>S→A:Completion response or ambiguous transport outcome<br>A:Parse body and record call outcome, HTTP status alone is insufficient<br>A→S:Read final object attributes"]
kz["S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
bg{?}
la["A:Verify size, metadata and checksum against saved manifest"]
dl["A→D:Recover UPLOADED, quota S, job/outbox"]
lb["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
lc["A→D:Keep COMPLETING and schedule non-destructive recheck"]
ld["A→S:Recheck final object after multipart disappearance<br>S→A:FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN"]
bh{?}
le["A:Verify size, metadata and checksum against saved manifest"]
dm["A→D:Recover UPLOADED, quota S, job/outbox"]
lf["A→D:Atomically mark upload and media FAILED<br>and persist exact DELETE_OBJECT cleanup intent<br>A→S:Attempt deletion of positively identified invalid object<br>A→D:Finish intent only if absence confirmed<br>otherwise retain cleanup pending with backoff"]
lg["A→D:Preserve COMPLETING and unresolved call intents<br>Do not fail while an earlier request may be in flight"]
lh["A→D:Keep COMPLETING and schedule non-destructive recheck"]
li["A→D:Preserve COMPLETING and retry non-destructive object lookup<br>[A/S]Do not inspect multipart state or delete any object"]
a["[A/D]Recovery commits, reopening and review updates are fenced<br>Failed or uncertain database commits are reread and retried idempotently<br>Missing manifest is an internal inconsistency: flag review and preserve objects"]
end

subgraph gL["L. Scheduled processing recovery and cleanup — independent workflow"]
p(["L. Scheduled processing recovery and cleanup — independent workflow"])
lj["A→D:Find expired PROCESSING candidates<br>D→A:Stale processing attempts"]
q{"Each stale processing attempt"}
lk["A→D:Recheck PROCESSING, expected expired version and shared limit atomically<br>[D]DB-time expiry; no count increment<br>Resolve unknown commits on primary before repeating transitions"]
bi{?}
dn["A→D:Fence expired attempt and create retry transaction<br>[D]Atomically mark RETRYING and create one due retry outbox event"]
ll["A→D:Atomically mark FAILED and persist operator-review outcome<br>Create no retry event or attempt<br>[A/Q]Recovery owns no broker delivery and cannot reject one<br>Later duplicate deliveries observe FAILED and are acknowledged"]
lm["A:Reread unknown commit; bounded backoff during outage; no uncommitted publication"]
ln["[A/S]Prefix sweeps may run while writes are unresolved; completion needs proof<br>Require abandoned/non-active target, closed writer, settled writes and a later full empty scan<br>Expiry/cancellation/timeout/quiet time cannot establish closure"]
lo["A→D:Find abandoned attempt prefixes<br>D→A:Non-active attempt IDs<br>A→D:Persist deduplicated DELETE_ATTEMPT_PREFIX intents<br>only for fenced, abandoned, non-active outputs"]
r{"Each abandoned attempt"}
lp["A→D:Claim prefix cleanup intent and reconfirm fenced abandoned eligibility"]
do{?}
lq["A→S:Delete exact prefix objects/versions; inspect each result<br>S→A:Deletion response<br>A→S:Inspect all prefix pages/versions; final scan must follow settlement proof<br>S→A:CONFIRMED_NOT_FOUND,<br>VERIFIED_EXISTS, or UNKNOWN"]
dp{?}
lr["A→D:Fenced quota-first finish; recheck abandonment/active refs/scan proof; credit proven holds"]
ls["A→D:Retain intent; repeat sweeps with backoff; flag prolonged uncertainty"]
lt["A→D:Retain intent for reconciliation without deleting"]
lu["A→D:Claim due typed cleanup intents with a cleanup lease<br>[D]Includes cancellation, expiration, initialization orphans,<br>FAILED original deletions and abandoned output prefixes<br>D→A:Operation, exact target, cleanup identity and lease"]
s{"Each leased cleanup intent"}
lv["A→D:Reconfirm cleanup lease and target eligibility"]
dq{?}
lw["A→D:Preserve intent for reconciliation, do not delete or abort"]
bj{?}
lx["A→S:Abort exact provider, bucket, key and UploadId<br>A→S:If settled: qualified exact re-abort/reclamation verification"]
ly["A→S:Delete exact positively identified invalid object and version<br>A→S:Inspect that exact object or version"]
lz["A→S:Delete only abandoned/non-active prefix objects/versions<br>A→S:Full prefix scan; require prior writer-settlement proof to finish"]
bk["S→A:CONFIRMED_NOT_FOUND, VERIFIED_EXISTS, or UNKNOWN"]
dr{?}
ma["A→D:Quota-first fenced intent/session gate; credit proven holds<br>[D]Only complete session gate permits ABORTED or EXPIRED<br>Other states stay unchanged; cleanup never republishes media"]
mb["A→D:Retain intent with bounded backoff and last outcome<br>Do not treat timeout or unknown result as deletion"]
mc["A→D:Claim separate abandoned-ID discovery lease, including D2-retired no-ID attempts<br>A→S:List all multipart pages for exact abandoned keys; include late UploadIds<br>S→A:Exact orphan UploadIds, confirmed absence, or UNKNOWN<br>A→D:Discovery-fenced: confirm abandonment, save exact abort intents<br>No parent reset; retain until all prior senders/creates conclusively closed"]
nn["A→D:Scheduled session/quota-release recheck, even for terminal parents/no due intents;<br>session gate; proof-only quota credit under ledger/proof guards<br>S:Lifecycle rule aborts old incomplete multipart uploads<br>[S]Final safety net for orphaned<br>multipart uploads<br>A→D:Archive old published outbox events<br>A→D:Report dead-letter jobs and durable operator-review outcomes<br>[A/S]Database state, S3 objects, processing attempts,<br>outbox events and RabbitMQ messages are reconciled idempotently"]
end

md-->ds
ds-->dt
dt-->du
du-->dv
dv-->dw
dw-->dx
dx-->me
dy-->dz
dz-->ea
ea-->bm
bm-->bn
bn-->|Authentication or authorization fails|mf
bn-->|Creator authorized|eb
eb-->bo
bo-->|"Invalid file/quota, or unqualified new admission/init"|mg
bo-->|Request valid|ec
ec-->u
u-->|"Idempotency or new-draft preconditions rejected"|ed
ed-->mh
u-->|"Existing usable/completed or overdue/pending/terminal reservation"|ee
ee-->mi
u-->|Unexpired reservation and initialization lease active|ef
ef-->eg
u-->|New or retryable initialization claimed|eh
eh-->ei
ei-->ah
ah-->|S3 initialization fails or outcome is unknown|ej
ej-->ai
ah-->|S3 initialization fails permanently|ek
ek-->mj
ah-->|S3 upload created|el
el-->aj
aj-->|Database acknowledges update|em
em-->bp
aj-->|Initialization save rejected by fencing|en
en-->eo
aj-->|Database response is absent or ambiguous|ep
ep-->v
v-->|Exact UploadId saved for current unexpired UPLOADING attempt|eq
eq-->bp
v-->|"Obsolete/overdue/pending or another active owner"|er
er-->eo
v-->|"UploadId absent; init fence permits abandonment"|es
es-->bq
bq-->|"Qualified multipart settlement/reclamation confirmed"|et
bq-->|Abort or multipart proof unresolved|eu
et-->ai
eu-->ai
v-->|PostgreSQL reread is unavailable|ev
ev-->eg
w-->i
i-. "Done; Parts ready; complete" .->ab
i-->|Run|ew
ew-->x
x-->|Session unauthorized|ex
x-->|"Session expired, aborted, or failed"|ey
x-->|"State/byte-enforcement/quota-hold preconditions unmet"|ez
x-->|Session active|fa
fa-->fb
fb-->m
m-->|Done|fh
m-->|Run|fc
fc-->ak
ak-->|Part accepted|fd
ak-->|Confirmed permission expiry|fe
fe-->ff
ak-->|Other upload error|fg
fd-->|Recheck|m
ff-->|Recheck|m
fg-->|Recheck|m
ex-->|Recheck|i
ey-->|Recheck|i
ez-->|Recheck|i
fh-->|Recheck|i
fi-->br
br-->|No|mk
br-->|Yes|fj
fj-->fk
fk-->fl
fl-->fm
fm-->bs
bs-->|Selected file does not match|ml
bs-->|Selected file matches|al
al-->|Done|fo
al-->|Run|fn
fn-->|Recheck|al
fo-->bt
bt-->|Complete listing and same eligible UPLOADING target|fp
fp-->fq
fq-->fr
fr-->fs
fs-->am
am-. "Done; Parts ready; complete" .->ab
am-->|Run|ft
ft-->|Recheck|am
bt-->|"Missing/inconclusive storage or concurrent state/target change"|fu
fu-->mm
y-->mn
y-->bu
bu-->|No|mo
bu-->|Yes|fv
fv-->z
z-->|Cancellation commit confirmed|fw
fw-->bv
bv-->|Known eligible exact UploadId|fx
fx-->an
an-->|"Qualified multipart settlement/reclamation confirmed"|fy
fy-->bw
an-->|"VERIFIED_EXISTS"|fz
fz-->bx
an-->|UNKNOWN or multipart proof incomplete|ga
ga-->by
bv-->|No known UploadId|gb
gb-->bz
z-->|Session is COMPLETING or UPLOADED|gc
gc-->gd
z-->|Session already pending or terminal|ge
ge-->gf
z-->|Claim changed or commit unknown|gg
gg-->gh
bw-->j
bx-->j
by-->j
bz-->j
gd-->j
gf-->j
gh-->j
y-->ca
ca-->|No|mp
ca-->|Yes|gi
gi-->aa
aa-->|Done|mq
aa-->|Run|gj
gj-->cb
cb-->|Transition accepted|gk
cb-->|"State/attempt changed or commit unknown"|gl
gk-->|Recheck|aa
gl-->|Recheck|aa
ab-->gm
gm-->k
k-->|Upload already UPLOADED or processing|mr
k-->|"Overdue UPLOADING or CANCEL_PENDING/EXPIRE_PENDING/ABORTED/EXPIRED/FAILED"|ms
k-->|Submitted manifest conflicts with active saved manifest|mt
k-->|Another completion attempt is active|d
k-->|Review flag set or reconciliation deadline reached|gn
gn-->d
k-->|Completion claim acquired|go
go-->ao
ao-->|FOUND|gp
gp-->ap
ap-->|Verification is VALID|gq
gq-->gr
gr-->cc
cc-->|Recovery transaction succeeds|gs
gs-->aq
cc-->|Recovery transaction fails|gt
gt-->ar
ap-->|Verification is INVALID|gu
gu-->cd
ap-->|Verification is UNKNOWN|gv
gv-->d
ao-->|"CONFIRMED_NOT_FOUND"|as
as-->|Done|at
as-->|Run|gw
gw-->|Recheck|as
at-->|Multipart lookup or sizes UNKNOWN|gx
gx-->d
at-->|"Multipart upload is CONFIRMED_NOT_FOUND"|gy
gy-->au
au-->|Recheck FOUND and verification is VALID|gz
gz-->ce
ce-->|Recovery transaction succeeds|aq
ce-->|Recovery transaction failed or outcome unknown|ar
au-->|Recheck FOUND and verification is INVALID|ha
ha-->cd
au-->|Recheck absent or lookup or verification UNKNOWN|hb
hb-->d
at-->|"Multipart upload is VERIFIED_EXISTS"|hc
hc-->cf
cf-->|"Parts missing/invalid or repair already pending"|hd
hd-->cg
cg-->|"Reopening committed; proof valid, object absent and multipart live"|he
cg-->|Reopen gate not satisfied or database outcome unresolved|hf
hf-->d
cf-->|Parts valid|hg
hg-->ch
ch-->|"Completion-call guard rejected or database outcome unknown"|hh
hh-->d
ch-->|"Completion-call intent confirmed"|hi
hi-->hj
hj-->av
av-->|FOUND and verification is VALID|hk
hk-->ci
ci-->|Transaction succeeds|hl
hl-->aq
ci-->|Transaction fails after S3 success|hm
hm-->ar
av-->|FOUND and verification is INVALID|hn
hn-->cd
av-->|Object absent or lookup or verification UNKNOWN|ho
ho-->d
ao-->|UNKNOWN|hp
hp-->d
f-->g
g-->|Done|mu
g-->|Run|hq
hq-->ac
ac-->|Positive publisher confirm and no mandatory return|cj
cj-->hr
hr-->ck
ck-->|Dispatcher crashes before marking published|hs
ck-->|Published state saved|ht
ac-->|Mandatory return reports unroutable message|hu
ac-->|Publisher sends NACK|hv
ac-->|Confirm timeout or connection loss|hw
hs-->|Recheck|g
ht-->|Recheck|g
hu-->|Recheck|g
hv-->|Recheck|g
hw-->|Recheck|g
hx-->hy
hy-->h
h-->|Admission unavailable or claim unresolved after bounded recovery|mv
h-->|Job already READY or permanently FAILED|mw
h-->|Another worker owns a valid lease|mx
h-->|Confirmed expired PROCESSING attempt recoverable by L1|my
h-->|"Job not due or durably quota-deferred"|mz
h-->|Attempt limit exhausted before claim|hz
hz-->cl
cl-->|Failure commit confirmed after bounded resolution|na
cl-->|Failed or unresolved database outcome|nb
h-->|Job claim acquired|ia
ia-->cm
cm-->|"Independent lease-renewal routine"|ib
ib-->n
n-->|Done|co
n-->|Run|ic
ic-->aw
aw-->|Renewal accepted|id
aw-->|"Transient failure within operation, attempt and safe lease budgets"|ie
aw-->|Ownership lost or stop cutoff reached|if
id-->|Recheck|n
ie-->|Recheck|n
if-->|Recheck|n
co-->cn
cm-->|Fenced processing attempt|ig
ig-->cp
cp-->|"Source incomplete, unknown or wrong byte count"|ih
cp-->|Complete source confirmed|ii
ii-->cq
cq-->|Checksum commit failed or unresolved|ij
cq-->|Checksum commit confirmed|ik
ik-->il
il-->cr
cr-->|Native stop unconfirmed|im
cr-->|Native stop confirmed|in
in-->cs
cs-->|"Probe/media validation failed"|io
cs-->|Source inspection accepted|ip
ip-->ct
ct-->|"Source-metadata commit failed or unresolved"|iq
ct-->|"Source-metadata commit confirmed"|ir
ir-->is
is-->it
it-->cu
cu-->|"Generation, containment or output validation fails, or attempt cancelled"|iu
cu-->|"Generation succeeds; sandbox stopped and outputs accepted"|iv
iv-->ad
ad-->|Done|iz
ad-->|Run|iw
iw-->cv
cv-->|Artifact stored|ix
cv-->|Storage failure|iy
ix-->|Recheck|ad
iy-->|Recheck|ad
iz-->cw
cw-->|Inventory FOUND and all required outputs verify|ja
ja-->ae
ae-->|READY commit confirmed|cx
ae-->|Confirmed rollback and same attempt remains authorized|jb
ae-->|Confirmed ownership rejection|jc
ae-->|Commit response lost or database error|jd
cw-->|"Output absent, invalid, or lookup UNKNOWN"|je
ih-->b
ij-->b
im-->b
io-->b
iq-->b
iu-->b
cx-->b
jb-->b
jc-->b
jd-->b
je-->b
b-->|No|e
b-->|Yes|jf
jf-->l
l-->|READY confirmed by resolution|cy
l-->|"Permanent invalid-media failure committed"|jg
l-->|Current retryable failure and retry transaction committed|cz
l-->|"Permanent operational failure, budget breach or exhausted limit committed"|jh
l-->|Confirmed terminal duplicate or recoverable stale ownership|ji
l-->|"Database/ownership outcome remains unresolved after bounded recovery"|jj
cy-->e
jg-->e
cz-->e
jh-->e
ji-->e
jj-->e
e-->cn
e-. "Attempt context ends: stop renewal" .->co
cn-->jk
jk-->ax
ax-->|"READY, media failure, retry or durable duplicate/continuation confirmed"|nc
ax-->|"Operational FAILED and operator-review commit confirmed"|nd
ax-->|No confirmed durable disposition|ne
jl-->ay
ay-->|Done|da
ay-->|Run|jm
jm-->jn
jn-->|Recheck|ay
da-->|Processing completed|nf
da-->|Processing failed|ng
az-->db
db-->|No|nh
db-->|Yes|jo
jo-->af
af-->|Creator lacks publishing permission|ni
af-->|"Non-replay: stale/non-DRAFT, invalid PRIMARY or required media unusable/not READY"|nj
af-->|"Non-replay: content metadata or access rules invalid"|nk
af-->|"Publication valid, or matching already-PUBLISHED replay"|jp
jp-->nl
jq-->jr
jr-->c
c-->|Done|ki
c-->|Run|js
js-->dc
dc-->|Claim rejected or outcome unknown|jt
dc-->|Recovery claim confirmed|dd
dd-->|Database stores an exact UploadId|ju
ju-->ba
ba-->|"VERIFIED_EXISTS"|de
ba-->|"CONFIRMED_NOT_FOUND"|jv
ba-->|UNKNOWN|jw
jw-->jx
dd-->|Database has no UploadId|jy
jy-->bb
bb-->|"CONFIRMED_NOT_FOUND"|jz
bb-->|UNKNOWN|ka
ka-->kb
bb-->|"VERIFIED_EXISTS with orphan UploadIds"|kc
kc-->kd
kd-->df
df-->|Abandonment and cleanup intents confirmed|bc
bc-->|Done|kg
bc-->|Run|ke
ke-->kf
kf-->|Recheck|bc
df-->|Guard rejected or database outcome unknown|kh
jt-->|Recheck|c
de-->|Recheck|c
jv-->|Recheck|c
jx-->|Recheck|c
jz-->|Recheck|c
kb-->|Recheck|c
kg-->|Recheck|c
kh-->|Recheck|c
ki-->kj
kj-->o
o-->|Done|nm
o-->|Run|kk
kk-->bd
bd-->|Another completion owner has a valid lease or claim lost|kl
bd-->|Stored completion manifest is missing|km
bd-->|Recovery claim acquired|kn
kn-->ag
ag-->|FOUND|ko
ko-->be
be-->|Verification is VALID|dg
be-->|Verification is INVALID|kp
be-->|Verification is UNKNOWN|kq
ag-->|"CONFIRMED_NOT_FOUND and operator-review flag set"|kr
ag-->|"CONFIRMED_NOT_FOUND and automatic recovery permitted"|ks
ks-->bf
bf-->|"VERIFIED_EXISTS with known part sizes"|kt
kt-->dh
dh-->|"Parts missing/invalid or repair already pending"|ku
ku-->di
di-->|"Reopening committed; proof valid, object absent and multipart live"|dj
di-->|Reopen gate not satisfied or database outcome unresolved|kv
dh-->|Stored manifest is valid|kw
kw-->dk
dk-->|"Completion-call guard rejected or database outcome unknown"|kx
dk-->|"Completion-call intent confirmed"|ky
ky-->kz
kz-->bg
bg-->|FOUND and verification is VALID|la
la-->dl
bg-->|FOUND and verification is INVALID|lb
bg-->|Absent or lookup or verification UNKNOWN|lc
bf-->|"Multipart upload is CONFIRMED_NOT_FOUND"|ld
ld-->bh
bh-->|Recheck FOUND and verification is VALID|le
le-->dm
bh-->|Recheck FOUND and verification is INVALID|lf
bh-->|Absent or lookup or verification UNKNOWN|lg
bf-->|Multipart lookup or sizes UNKNOWN|lh
ag-->|Object lookup is UNKNOWN|li
dg-->a
kp-->a
kq-->a
kr-->a
dj-->a
kv-->a
kx-->a
dl-->a
lb-->a
lc-->a
dm-->a
lf-->a
lg-->a
lh-->a
li-->a
kl-->|Recheck|o
km-->|Recheck|o
a-->|Recheck|o
p-->lj
lj-->q
q-->|Done|ln
q-->|Run|lk
lk-->bi
bi-->|Retries remain under the shared limit|dn
bi-->|Attempt limit exhausted|ll
bi-->|"State/lease changed or recovery outcome unresolved"|lm
dn-->|Recheck|q
ll-->|Recheck|q
lm-->|Recheck|q
ln-->lo
lo-->r
r-->|Done|lu
r-->|Run|lp
lp-->do
do-->|Prefix cleanup lease and abandoned eligibility confirmed|lq
lq-->dp
dp-->|"Prefix absent in full post-settlement scan; closure proof confirmed"|lr
dp-->|"Objects remain, storage UNKNOWN or writer settlement unproven"|ls
do-->|Prefix lease lost or eligibility unknown|lt
lr-->|Recheck|r
ls-->|Recheck|r
lt-->|Recheck|r
lu-->s
s-->|Done|mc
s-->|Run|lv
lv-->dq
dq-->|"Target is active, ownership changed, or eligibility unknown"|lw
dq-->|Cleanup target eligible|bj
bj-->|"Operation is ABORT_MULTIPART"|lx
bj-->|"Operation is DELETE_OBJECT"|ly
bj-->|"Operation is DELETE_ATTEMPT_PREFIX"|lz
lx-->bk
ly-->bk
lz-->bk
bk-->dr
dr-->|"Absence and applicable multipart/prefix settlement proof confirmed"|ma
dr-->|Storage unresolved or prefix settlement proof missing|mb
lw-->|Recheck|s
ma-->|Recheck|s
mb-->|Recheck|s
mc-->nn
t-. "New upload" .->dy
t-. "Resume selected" .->fi
t-. "Cancel requested" .->y
t-. "Complete requested" .->ab
t-. "View progress" .->jl
t-. "Publish requested" .->az
bl-. "Scheduled expiration" .->y
bl-. "Due work" .->f
bl-. "Due work" .->jq
bl-. "Due work" .->p
bp-. "UPLOADING" .->w
ai-. "Retry upload; skip draft creation" .->bm
aq-. "Outbox event due" .->f
he-. "Creator supplies missing parts" .->w
ar-. "Client retries completion" .->ab
cj-. "Broker delivers accepted message" .->hx
cz-. "Retry outbox due" .->f
cx-. "If attached, review current draft" .->az
cy-. "If attached, review current draft" .->az
de-. "Continue upload" .->w
dj-. "Reopened: repair allowed" .->w
dg-. "Recovered outbox due" .->f
dl-. "Recovered outbox due" .->f
dm-. "Recovered outbox due" .->f
dn-. "Retry outbox due" .->f
bx-. "Scheduled abort cleanup" .->p
by-. "Scheduled abort cleanup" .->p
bz-. "Scheduled abort cleanup" .->p
bw-. "Cleanup pending" .->p
class md,ds,dt,du,dv,dw,dx,me,fh,fj,mn,j,gq,hs,ia,ik,jw,ka,kc,ki,a,ln,no,np,nq,nr,ns,nt,nu,nv,nw,nx,ny n;
class bn,bo,u,ah,aj,v,bq,i,x,m,ak,br,bs,al,bt,am,bu,z,bv,an,ca,aa,cb,k,ao,ap,cc,as,at,au,ce,cf,cg,ch,av,ci,g,ac,ck,h,cl,n,aw,cp,cq,cr,cs,ct,cu,ad,cv,cw,ae,b,l,ax,ay,da,db,af,c,dc,dd,ba,bb,df,bc,o,bd,ag,be,bf,dh,di,dk,bg,bh,q,bi,r,do,dp,s,dq,bj,dr d;
class dy,w,fi,y,ab,f,hx,ir,jl,az,jq,p,t,bl e;
class mk,mo,mp,mq,mu,nh,nm c;
class cm,cn p;
```

## Rebuild or verify

Run `node video-upload-lifecycle/scripts/build-master-flowchart.mjs` from the repository root to regenerate this chart and its coverage report. Add `--check` to verify both files without changing them. The generator rejects unrecognized syntax, undefined participants, unmatched control blocks, missing process letters, missing handoff targets, or uncovered source statements. It also checks every lifecycle Mermaid block's text limit and sequence semicolon encoding before writing artifacts. See the [render verification and reproduction commands](DIAGRAM_RENDER_CHECK.md) for the separate pinned-browser SVG smoke test.
