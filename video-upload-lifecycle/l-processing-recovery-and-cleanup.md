# L. Scheduled processing recovery and cleanup

[Index](README.md) · Watches: [A](a-initialize-upload.md), [D](d-cancel-or-expire.md), [E](e-complete-upload.md), [G](g-claim-and-inspect.md), [H](h-generate-outputs.md), [K](k-upload-reconciliation.md)

**Trigger:** Scheduled recovery and maintenance. L1–L4 are independent jobs. Cleanup intent, operation and exact target are durable; a boolean cleanup_pending flag alone is not the work queue.

The [draft and media association contract](README.md#draft-and-media-association-contract) retains detached/replaced media and assets from deleted drafts as private platform inventory. A missing content association alone does not authorize deleting media or its active output prefix, cancel an upload, or change any ownership fence. Existing invalid-source, explicit-cancellation and abandoned-attempt cleanup still apply to their exact eligible targets and require their existing proof. This update adds no orphan-media collector or retention expiry; media referenced by another draft remains protected.

## L1. Recover expired processing leases

```mermaid
flowchart TD
    Find["Find expired processing candidates; selection is not ownership"] --> Fence["Recheck eligible PROCESSING state and expired version using DB time<br/>Atomically fence old attempt and check shared total attempt count"]
    Fence --> Result{"Recovery outcome?"}
    Result -->|Retries remain| Retry["Atomically mark RETRYING and create one due retry outbox event<br/>Do not increment attempt count"]
    Retry --> Dispatch["F dispatches; G increments count only on successful claim below limit"]
    Result -->|Limit exhausted| Failed["Atomically mark FAILED and persist operator-review outcome<br/>Create no attempt or retry event"]
    Result -->|State or lease changed| Skip["Skip; preserve READY/new owner/committed continuation"]
    Result -->|Database error or unknown commit| Resolve["Bounded serialized primary resolution<br/>Confirm earlier outcome before repeating transition"]
    Resolve --> Recovery{"Outcome resolved?"}
    Recovery -->|Committed retry or failure| Done["Retain durable outcome; do not create another event"]
    Recovery -->|READY, new owner or existing continuation| Skip
    Recovery -->|Confirmed rollback; still eligible| Fence
    Recovery -->|Unavailable or unresolved at deadline| Wait["Back off; pause DB-dependent recovery during outage<br/>No uncommitted publication or broker settlement"]
```

G, H, and L share one configured maximum total attempt count. Recovery owns no RabbitMQ delivery and cannot reject one into a dead-letter queue. A later duplicate delivery sees FAILED and is acknowledged. The durable operator-review outcome makes scheduler-detected exhaustion visible. This resolves concern 3.

The [worker failure and delivery policy](README.md#worker-failure-and-delivery-policy) defines the handoff from a stopped worker. A worker unable to confirm finalization or save a retry preserves outputs and explicitly returns its delivery. Redelivery can arrive while its old lease is still valid: G1 may ACK the confirmed duplicate, leaving L1 responsible if the former owner has stopped. L1 waits for expiry and serializes with terminal commits and new ownership; it does not act on the earlier candidate selection alone.

If the finalization transaction committed READY, recovery observes that state and leaves its active outputs intact. Otherwise, a confirmed expired PROCESSING attempt is fenced and gets one atomic RETRYING/due-event transition or durable operational exhaustion outcome. Two schedulers cannot create competing retry events. Recovery does not increment count; only the later successful G1 claim does. Reconnecting never restores an older worker's authority.

An unknown recovery commit is reread before another retry event is created. If its resolution window expires, retain the candidate for a later scheduled check with backoff; no message is owned to ACK/NACK. During PostgreSQL outages L1 waits and probes with bounded backoff/jitter, then rechecks authoritative state. This closes combined later-audit findings 2/3 at the specification level; the earlier numbered concern 3 above is the separate attempt-limit review.

## L2. Clean abandoned attempt outputs

```mermaid
flowchart TD
    Find["Find exact irreversibly abandoned, non-active prefixes"] --> Intent["Persist deduplicated DELETE_ATTEMPT_PREFIX intent<br/>Resolve eligibility on primary, serialized with finalization"]
    Intent --> Claim["Claim cleanup lease/version; read any established closure/settlement proof"]
    Claim --> Guard{"Lease, abandonment and absence of active references confirmed?"}
    Guard -->|Yes| Delete["Sweep exact prefix across all pages and relevant versions/markers<br/>Inspect per-object results; verify full inventory"]
    Guard -->|No or unknown| Preserve["Retain intent; do not delete"]
    Delete --> Result{"Full prefix absence confirmed?"}
    Result -->|No or unknown| Pending["Retain intent and history; periodic sweeps with backoff<br/>Flag prolonged uncertainty; never close on a retry cap"]
    Result -->|Yes| Proof{"Writer closed, writes settled and scan started after confirmed proof?"}
    Proof -->|No or unknown| Pending
    Proof -->|Yes| Finish["Quota-first fenced completion transaction<br/>Recheck target, abandonment, active refs, ledger and scan proof revisions<br/>Finish intent/aggregate and credit only proven target capacity together"]
    Finish --> Commit{"Completion commit confirmed?"}
    Commit -->|Yes| Done["Finish prefix intent; apply existing aggregate cleanup rules"]
    Commit -->|No or unknown| Resolve["Resolve on primary; no speculative completion<br/>Preserve committed outcome or retain pending work"]
    Resolve --> Resolved{"Authoritative completion confirmed?"}
    Resolved -->|Yes| Done
    Resolved -->|No or unresolved| Pending
```

The [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract) distinguishes an empty prefix from completed cleanup. Safe sweeps can remove visible objects while old writes remain unresolved, provided abandonment and non-active eligibility are confirmed. They cannot finish the intent until the actual writer's closure and all issued-write outcomes are proven, followed by a new complete empty-prefix inventory.

Read durable evidence before beginning the final inventory and retain its revision with that scan. Proof arriving during or after an earlier scan requires a fresh scan. Worker lease expiry, cancellation, presumed crash, elapsed time, quiet periods and repeated empty listings never supply missing settlement evidence. An uncertain READY commit or active prefix reference prevents deletion entirely.

Visit every page of the exact prefix, including versions and delete markers when bucket versioning is enabled or suspended; inspect per-object delete results. Access/retention failures, mixed deletion results, invalid responses and uncertain inventory remain pending until reconciled. Do not delete newer prefixes or unrelated retained media. Unknown cleanup commits are resolved before reporting completion; a stale cleanup owner cannot finish from its earlier scan.

Retain the deduplicated intent, necessary history, last observation/error, next check and review state. Sweeps have bounded work and backoff, but unresolved cleanup has no automatic terminal retry cap or archival expiry. Operator review flags prolonged uncertainty while reconciliation continues. Missing proof may leave the intent pending indefinitely under the selected existing upload design.

The [platform quota contract](a-initialize-upload.md#platform-quota-contract) retains used charges and necessary holds for this exact abandoned attempt, including retained versions and unknown SDK writes. Current inventory emptiness, READY or presumed worker death does not release them. Credit independently proven absent/unconsumable entries exactly once with quota-first ledger/counter updates under the final target/owner/proof guards. Other attempts and retained active media keep their own charges.

## L3. Retry pending storage cleanup

```mermaid
flowchart TD
    Claim["Claim due typed cleanup intents with a cleanup lease"] --> Guard{"Lease and target eligibility confirmed?"}
    Guard -->|No, active target, or unknown| Preserve["Preserve for reconciliation; do not mutate storage"]
    Guard -->|Yes| Operation{"Operation?"}
    Operation -->|ABORT_MULTIPART| Abort["Early abort exact provider/bucket/key/UploadId; retain outcome<br/>Apply shared multipart settlement/reclamation contract"]
    Operation -->|DELETE_OBJECT| Object["Delete exact positively identified invalid object and version<br/>Inspect exact object or version"]
    Operation -->|DELETE_ATTEMPT_PREFIX| Prefix["Use L2 exact-prefix sweep and full inventory<br/>Include relevant versions and delete markers"]
    Abort --> Settled{"Qualified proof: target permission admission closed and all possible writes settled?"}
    Settled -->|No or unknown| Retry
    Settled -->|Yes| Reclaim["Qualified post-settlement abort/re-abort and full reclamation verification"]
    Reclaim --> Reclaimed{"Exact part storage conclusively reclaimed after settlement?"}
    Reclaimed -->|Yes| Finish
    Reclaimed -->|No or unknown| Retry
    Object --> Result{"Storage result?"}
    Prefix --> Result
    Result -->|Confirmed absent| Kind{"Is this a prefix intent?"}
    Kind -->|No| Finish["Quota-first if credit may apply; recheck exact cleanup/ledger and applicable permission/proof guards<br/>Finish intent and only proven quota credits; resolve unknown commit together"]
    Kind -->|Yes| Proof{"Confirmed writer closure, settled writes and post-proof full empty scan?"}
    Proof -->|Yes| Check["Quota first; recheck abandoned/non-active target, ledger and scan evidence<br/>Commit eligible intent/accounting under current cleanup lease/version"]
    Check --> Commit{"Completion commit confirmed?"}
    Commit -->|Yes| Aggregate
    Commit -->|No or unknown| Resolve["Resolve on primary before reporting completion"]
    Resolve --> Resolved{"Authoritative completion confirmed?"}
    Resolved -->|Yes| Aggregate
    Resolved -->|No or unresolved| Retry
    Proof -->|No or unknown| Retry
    Result -->|Still present or unknown| Retry["Retain intent, last outcome and bounded backoff"]
    Finish --> Finished{"Exact intent completion confirmed?"}
    Finished -->|Yes| Aggregate["Run guarded session completion check<br/>Serialize with intent creation and discovery updates"]
    Finished -->|No or unresolved| Retry
    Aggregate --> Complete{"All required session intents finished, discovery settled<br/>and no unresolved operation can add targets?"}
    Complete -->|Yes; current state is CANCEL_PENDING or EXPIRE_PENDING| Done["Atomically commit ABORTED or EXPIRED and clear cleanup_pending<br/>Resolve unknown finalization before reporting completion"]
    Complete -->|No or unknown| Pending["Keep accepted pending state and cleanup_pending=true<br/>Retain durable reconciliation"]
    Complete -->|Other lifecycle state| PreserveState["Update only the owner's cleanup summary from the full aggregate<br/>Preserve active/newer state and FAILED; never republish or reset"]
    Sessions["Independent L3 pass over CANCEL_PENDING/EXPIRE_PENDING sessions<br/>Runs even when no unfinished intent is due"] --> Aggregate
```

Intents include initialization orphans, cancellation, expiration, failed originals, and abandoned processing outputs. Persist intent atomically with the associated state change **before** destructive storage operations. If the database commit response is lost, reread and confirm the intent before acting. Deduplicate by operation and exact target; persist provider, bucket and key/prefix plus UploadId, object version when applicable, or attempt identity.

Every prefix retry uses L2's completion contract; this generic path cannot close a prefix intent merely because it currently appears empty. Missing or conflicting closure/settlement proof retains its durable schedule and history even after all currently visible objects are deleted. Every ABORT_MULTIPART retry uses the [shared multipart contract](README.md#multipart-cleanup-completion-contract), including initialization orphans: absence alone cannot finish it. DELETE_OBJECT retains its existing exact invalid-object eligibility/absence rules. Resolve the final database outcome before marking any intent finished or clearing aggregates.

Retain unfinished multipart work even after an abort success, empty scan or NoSuchUpload. Close and retain complete permission/writer coverage, obtain qualified settlement proof and then the profile's post-settlement reclamation evidence. Repeated exact aborts may reduce data while proof remains unresolved; they never supply proof by repetition alone. L3 uses bounded work/backoff and operator visibility, not an arbitrary success timeout. It never holds a transaction or lease lock while waiting for URL expiry or a verified drain bound; reclaim ownership and reevaluate when due. Final completion checks the current cleanup lease/version/owner, target, admission/evidence revisions and applicable qualification under the existing lock order. Unknown final commits require primary resolution.

The [session cleanup completion contract](README.md#session-cleanup-completion-contract) governs every aggregate update. Cancellation becomes ABORTED and expiration becomes EXPIRED only after every required session intent is durably finished, retained historical discovery is settled and no unresolved operation can add another cleanup target. Until then keep the accepted pending state and `cleanup_pending=true`, even after the canonical multipart upload is gone. Other lifecycle states are preserved while their own cleanup summary reflects the full aggregate: invalid media remains FAILED and active/newer attempts are never reset. Unknown results/timeouts do not prove deletion. This addresses earlier review concern 4 and original finding 7; original finding 4 additionally requires the writer-settlement gate above.

Use short serialized transactions alongside each child's independent fence. If ledger/balances might change, acquire quota before parent/child locks; otherwise retain the existing parent-first order. Never upgrade to quota while holding those locks. Intent completion, session aggregate completion and eligible quota credit are distinct guarded decisions: one may finish while another remains pending. A historical cleanup lease grants no authority to reset an active/newer attempt. The finalizer rechecks current pending state and accepted target before changing terminal state/flag. Resolve an unknown commit's workflow/ledger deltas together on the primary; never credit from a stale scan or report unconfirmed completion.

Each scheduled L3 pass also scans pending cancellation/expiration sessions independently of due intents. Reevaluate the full required intent/discovery set after progress, including when the last unresolved discovery settles without producing another intent. This adds no scheduler or work queue. Missing proof can keep a session pending indefinitely; existing bounded retries and operator review retain responsibility.

### Reconcile pending quota releases

```mermaid
flowchart TD
    Find["Existing L3 schedule selects unresolved ledger-release candidates<br/>Include terminal parents and finished intents"] --> Observe["Bounded read-only reconciliation of exact target and retained evidence<br/>No transaction/lock spans storage; selection grants no credit"]
    Observe --> Guard["Quota-first transaction: reread ledger version, immutable identity and current proof<br/>Check cleanup ownership where applicable; preserve active/other targets"]
    Guard --> Proven{"Target absent or capacity never written/unallocated<br/>and no authority/late write can consume it?"}
    Proven -->|Yes| Credit["Atomically transition eligible ledger entry and matching U/R delta once"]
    Proven -->|No, stale or unknown| Hold["Keep necessary charge/hold and durable backoff<br/>Report prolonged holds, quota drift and unavailable evidence"]
    Credit --> Result{"Commit confirmed?"}
    Result -->|Yes| Done["Keep confirmed credit; repeated observations add no delta"]
    Result -->|No or unknown| Resolve["Serialized primary resolution of original transition<br/>No repeated credit or speculative free capacity"]
    Resolve -->|Credit committed or entry already released| Done
    Resolve -->|Rollback; expected entry/proof still current| Guard
    Resolve -->|Newer conflicting state or unresolved| Hold
```

Partial credit requires independently proven entries. A finished intent or ABORTED/EXPIRED/FAILED/READY alone cannot release a writer hold or retained version. Follow-up finding 4's multipart proof gate is now specified, with MinIO qualification pending: do not turn an abort/NoSuchUpload observation into quota credit without its settlement/reclamation evidence and ledger guards. D2's initialization expiry closes admission but leaves unresolved holds charged under the [expiry contract](README.md#initialization-reservation-expiry-contract). Preserve the ledger, target history and proof provenance until safely accounted; no retry cap or operator-review flag creates free capacity. This pass adds no new service, queue or public status.

Keep original/generated objects and retained versions charged until their appropriate evidence is conclusive. A storage copy reused by two drafts has one charge; draft removal is not physical deletion. Record account balances, denials, deferred processing, hold ages, drift and unresolved transitions through existing diagnostics/L4 operator reporting. PostgreSQL acceptance and MinIO evidence tests remain future implementation requirements.

### Discover abandoned initialization uploads

```mermaid
flowchart TD
    Find["Find durably abandoned initialization attempts, including D1-cancelled/D2-expired no-ID reservations<br/>Claim separate discovery lease and version"] --> Guard{"Discovery claim confirmed?"}
    Guard -->|No or unknown| Stop["Skip storage work; reread unknown claim"]
    Guard -->|Yes| List["List all multipart pages and filter exact historical key<br/>Include exact UploadIds from late initializer responses"]
    List --> Persist["Under discovery fence, recheck irreversible abandonment<br/>Persist deduplicated exact ABORT_MULTIPART intents"]
    Persist --> Commit{"Intent commit confirmed?"}
    Commit -->|No or unknown| Preserve["Preserve target; reread; no abort"]
    Commit -->|Yes| Cleanup["L3 claims each cleanup intent separately<br/>Abort exact historical UploadId; retain unknown outcomes"]
    Cleanup --> Retain["Keep discovery pending while an older create call may finish<br/>Update only discovery and cleanup records; never reset parent"]
```

This job handles old initialization attempt A even while current attempt B has an active lease or is UPLOADING. An active **parent** does not protect an irreversibly abandoned **historical target** from cleanup; another owner of the same non-abandoned attempt does. Discovery and cleanup have their own ownership fences and never claim the parent's initialization lease.

D1 and D2 feed this pass when cancelling/expiring INITIALIZING or INITIALIZING_RETRYABLE: retain the former current attempt and every older unresolved attempt, even with zero known UploadIds or zero due intents. Pending/terminal parent state never suppresses discovery or discards late create/issuer reports. Exact late IDs are durably recorded/deduplicated into cleanup work under the existing parent/discovery serialization, with no parent revival. L3's independent pending-session scan can finish CANCEL_PENDING or EXPIRE_PENDING after conclusive discovery closure without needing an abort that never had a target; preserve its accepted ABORTED/EXPIRED target.

A single empty listing or completion of all currently known intents does not settle an unresolved CreateMultipartUpload request: its UploadId might appear later. Keep the historical record and repeat discovery until terminal evidence or a documented provider/lifecycle guarantee settles that uncertainty. A retry must not erase A's discovery work. Storage lifecycle housekeeping remains the final safety net. Do not report all initialization cleanup complete while such discovery remains unresolved.

Closure includes all senders admitted before expiry: prove they can no longer dispatch/retry and settle every issued create, or retain a verified provider guarantee covering those possibilities. Elapsed reservation/lease deadlines, presumed crashes, retry caps or lifecycle configuration alone are insufficient. Keep bounded discovery/backoff and operator visibility while uncertain; quota release has its own evidence guards even after session finalization.

Discovery updates participate in parent-first serialization while retaining their own fence and writing only historical records. L3's separate session finalizer observes that progress; it may finalize only an expected CANCEL_PENDING/EXPIRE_PENDING parent after the complete aggregate check. Settling discovery alone never resets an active parent or clears the session flag.

## L4. Run storage and record maintenance

```mermaid
flowchart TD
    Schedule["Independent schedules"] --> Storage["Storage lifecycle aborts old incomplete multipart uploads"]
    Schedule --> Outbox["Archive old PUBLISHED outbox events"]
    Schedule --> Review["Report dead-letter jobs and durable operator-review outcomes"]
```

Storage lifecycle rules are a final safety net for incomplete multipart uploads. They do not delete completed original objects or completed processing outputs; prefix intents retain responsibility for abandoned outputs. Add no broad expiration rule that could remove active media. Timing, sweep budgets/backoff, prolonged-uncertainty thresholds and reporting destinations remain deferred configuration; none substitutes for missing writer-settlement proof.
