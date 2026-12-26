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
    Proof -->|Yes| Finish["Fenced completion transaction<br/>Recheck target, abandonment, active refs and scan proof revision"]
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

## L3. Retry pending storage cleanup

```mermaid
flowchart TD
    Claim["Claim due typed cleanup intents with a cleanup lease"] --> Guard{"Lease and target eligibility confirmed?"}
    Guard -->|No, active target, or unknown| Preserve["Preserve for reconciliation; do not mutate storage"]
    Guard -->|Yes| Operation{"Operation?"}
    Operation -->|ABORT_MULTIPART| Abort["Abort exact provider, bucket, key and UploadId<br/>Inspect exact multipart upload"]
    Operation -->|DELETE_OBJECT| Object["Delete exact positively identified invalid object and version<br/>Inspect exact object or version"]
    Operation -->|DELETE_ATTEMPT_PREFIX| Prefix["Use L2 exact-prefix sweep and full inventory<br/>Include relevant versions and delete markers"]
    Abort --> Result{"Storage result?"}
    Object --> Result
    Prefix --> Result
    Result -->|Confirmed absent| Kind{"Is this a prefix intent?"}
    Kind -->|No| Finish["Finish exact intent under current cleanup fence<br/>Resolve unknown completion on primary"]
    Kind -->|Yes| Proof{"Confirmed writer closure, settled writes and post-proof full empty scan?"}
    Proof -->|Yes| Check["Recheck abandoned/non-active target and scan evidence revision<br/>Commit under current cleanup lease/version"]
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

Every prefix retry uses L2's completion contract; this generic path cannot close a prefix intent merely because it currently appears empty. Missing or conflicting closure/settlement proof retains its durable schedule and history even after all currently visible objects are deleted. Resolve the final database outcome before marking it finished or clearing aggregates. The ABORT_MULTIPART and DELETE_OBJECT eligibility/absence rules remain unchanged.

The [session cleanup completion contract](README.md#session-cleanup-completion-contract) governs every aggregate update. Cancellation becomes ABORTED and expiration becomes EXPIRED only after every required session intent is durably finished, retained historical discovery is settled and no unresolved operation can add another cleanup target. Until then keep the accepted pending state and `cleanup_pending=true`, even after the canonical multipart upload is gone. Other lifecycle states are preserved while their own cleanup summary reflects the full aggregate: invalid media remains FAILED and active/newer attempts are never reset. Unknown results/timeouts do not prove deletion. This addresses earlier review concern 4 and original finding 7; original finding 4 additionally requires the writer-settlement gate above.

Use short parent-first serialized transactions for intent/discovery updates and final session checks, alongside each child's independent ownership fence. Intent completion and aggregate completion are distinct: an exact intent can finish without the session finishing. A historical record's cleanup lease grants no authority to reset an active/newer initialization attempt. The finalizer rechecks current pending state and accepted target, then commits the terminal state and cleared flag together. Resolve an unknown finalization on the primary; never report completion from a stale scan or unconfirmed commit.

Each scheduled L3 pass also scans pending cancellation/expiration sessions independently of due intents. Reevaluate the full required intent/discovery set after progress, including when the last unresolved discovery settles without producing another intent. This adds no scheduler or work queue. Missing proof can keep a session pending indefinitely; existing bounded retries and operator review retain responsibility.

### Discover abandoned initialization uploads

```mermaid
flowchart TD
    Find["Find durably abandoned initialization attempts<br/>Claim separate discovery lease and version"] --> Guard{"Discovery claim confirmed?"}
    Guard -->|No or unknown| Stop["Skip storage work; reread unknown claim"]
    Guard -->|Yes| List["List all multipart pages and filter exact historical key<br/>Include exact UploadIds from late initializer responses"]
    List --> Persist["Under discovery fence, recheck irreversible abandonment<br/>Persist deduplicated exact ABORT_MULTIPART intents"]
    Persist --> Commit{"Intent commit confirmed?"}
    Commit -->|No or unknown| Preserve["Preserve target; reread; no abort"]
    Commit -->|Yes| Cleanup["L3 claims each cleanup intent separately<br/>Abort exact historical UploadId; retain unknown outcomes"]
    Cleanup --> Retain["Keep discovery pending while an older create call may finish<br/>Update only discovery and cleanup records; never reset parent"]
```

This job handles old initialization attempt A even while current attempt B has an active lease or is UPLOADING. An active **parent** does not protect an irreversibly abandoned **historical target** from cleanup; another owner of the same non-abandoned attempt does. Discovery and cleanup have their own ownership fences and never claim the parent's initialization lease.

A single empty listing or completion of all currently known intents does not settle an unresolved CreateMultipartUpload request: its UploadId might appear later. Keep the historical record and repeat discovery until terminal evidence or a documented provider/lifecycle guarantee settles that uncertainty. A retry must not erase A's discovery work. Storage lifecycle housekeeping remains the final safety net. Do not report all initialization cleanup complete while such discovery remains unresolved.

Discovery updates participate in parent-first serialization while retaining their own fence and writing only historical records. L3's separate session finalizer observes that progress; it may finalize only an expected CANCEL_PENDING/EXPIRE_PENDING parent after the complete aggregate check. Settling discovery alone never resets an active parent or clears the session flag.

## L4. Run storage and record maintenance

```mermaid
flowchart TD
    Schedule["Independent schedules"] --> Storage["Storage lifecycle aborts old incomplete multipart uploads"]
    Schedule --> Outbox["Archive old PUBLISHED outbox events"]
    Schedule --> Review["Report dead-letter jobs and durable operator-review outcomes"]
```

Storage lifecycle rules are a final safety net for incomplete multipart uploads. They do not delete completed original objects or completed processing outputs; prefix intents retain responsibility for abandoned outputs. Add no broad expiration rule that could remove active media. Timing, sweep budgets/backoff, prolonged-uncertainty thresholds and reporting destinations remain deferred configuration; none substitutes for missing writer-settlement proof.
