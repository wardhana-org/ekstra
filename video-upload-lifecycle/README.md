# Video upload lifecycle

Start with the overview below. For every source action, response, note, decision, loop, and parallel routine in one Mermaid flowchart, open the [complete master flowchart](MASTER_FLOWCHART.md). Its [coverage report](MASTER_FLOWCHART_COVERAGE.md) checks the conversion against the [original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md).

The overview groups A–L into the main upload path and independent background processes. Solid arrows show the main path; dotted arrows show optional paths, retries, observation, and recovery. The original sequence diagram and focused process pages remain available. The four earlier review resolutions and later initialization-fencing and worker-recovery updates are incorporated into the proposed architecture and described below. The upload pipeline remains unimplemented.

## Lifecycle overview

```mermaid
flowchart TB
    Start(["Creator selects a video"])

    subgraph Upload["Upload the original video"]
        A["A. Initialize upload"]
        B["B. Upload parts"]
        C["C. Resume interrupted upload"]
        D["D. Cancel or expire upload"]
        E["E. Complete and verify"]
        EndUpload(["ABORTED or EXPIRED"])

        A -->|Session UPLOADING| B
        B -->|All parts transferred| E
        B -. Interrupted .-> C
        C -->|Matching file and active session| B
        B -. Cancellation or expiration .-> D
        D -->|Abort confirmed| EndUpload
        E -. Missing or invalid parts .-> B
    end

    subgraph Processing["Process and publish"]
        F["F. Dispatch processing job"]
        G["G. Claim and inspect"]
        H["H. Generate outputs"]
        Ready["Media READY<br/>Creator reviews video"]
        J["J. Validate and publish content"]
        Published(["Content PUBLISHED"])

        F -->|Message delivered| G
        G -->|Source accepted| H
        H -->|READY commit succeeds| Ready
        Ready -->|Creator requests publication| J
        J -->|Publication valid| Published
        H -. Retry event due .-> F
    end

    subgraph Background["Independent observation and scheduled work"]
        I["I. Poll status"]
        K["K. Reconcile uploads"]
        L["L. Recover processing<br/>and clean up"]
    end

    Start --> A
    E -->|QUEUED with job and outbox| F
    I -. Reads status .-> Processing
    K -. Initialization recovered .-> B
    K -. Completed object recovered .-> F
    L -. Worker recovery retry due .-> F
    D -. Pending abort cleanup .-> L
```

## How to read the background processes

- **I** reads status independently while F, G, and H run. Polling does not dispatch jobs, advance workers, or publish content. It stops at `READY` or `FAILED`.
- **K** selects current initialization attempts from A with expired or released leases, then conditionally claims each before storage inspection. It also scans stale `COMPLETING` sessions from E, reclaims expired completion leases, resumes saved manifests, rechecks storage races, and flags persistent uncertainty for operator review.
- **L** scans expired worker leases from G/H, abandoned output prefixes from H, and typed cleanup work from initialization, cancellation, expiration, and failed originals. It discovers orphaned multipart uploads for abandoned initialization attempts under separate ownership, without resetting a newer session attempt. Worker recovery checks the same attempt limit as workers. L also covers storage lifecycle housekeeping, outbox archiving, and operator-review reporting.
- **G's lease renewal continues during H.** H is part of the same worker attempt, not a separately claimed job.

The chart shows successful handoffs and selected alternate routes. Authentication failures, rejected claims, duplicate deliveries, permanent processing failures, uncertain storage results, and database failures are expanded in the process pages. For example, C can reject a mismatched file, D rejects cancellation once completion has started, and J can reject publication without publishing anything.

## Open a process

| Process | Detailed diagrams |
| --- | --- |
| A | [Initialize upload: A1–A5](a-initialize-upload.md) |
| B | [Request URLs and upload parts: B1–B2](b-upload-parts.md) |
| C | [Resume an interrupted upload: C1–C3](c-resume-upload.md) |
| D | [Cancel or expire: D1–D3](d-cancel-or-expire.md) |
| E | [Complete and verify: E1–E5](e-complete-upload.md) |
| F | [Dispatch through the outbox: F1–F2](f-dispatch-job.md) |
| G | [Claim, renew the lease, and inspect: G1–G3](g-claim-and-inspect.md) |
| H | [Generate and finalize outputs: H1–H4](h-generate-outputs.md) |
| I | [Poll status: I1](i-poll-status.md) |
| J | [Publish content: J1](j-publish-content.md) |
| K | [Reconcile uploads: K1–K3](k-upload-reconciliation.md) |
| L | [Recover processing and clean up: L1–L4](l-processing-recovery-and-cleanup.md) |

## Shared rules and terms

- **Upload ID** in API paths identifies the application upload session. **S3 UploadId** identifies one exact multipart upload in storage.
- **FOUND / VERIFIED_EXISTS** means the storage target was positively observed. **CONFIRMED_NOT_FOUND** means definitive absence. **UNKNOWN** means an inconclusive result and never authorizes deletion by itself.
- **Lease** means temporary ownership of work. A **fenced write** checks current identity, version, owner, unexpired lease using database time, and eligible state, so an old owner cannot overwrite newer state. Candidate selection alone grants no ownership.
- **Consumer ACK** settles a RabbitMQ delivery. **Consumer NACK** (`basic.nack`) can request requeueing. **Publisher ACK/NACK** confirms or rejects publication and does not report processing completion. The outbox makes database changes and the intent to publish a message durable together.
- Multipart ETags are opaque identifiers. The worker computes the canonical full-object SHA-256; ffprobe separately checks media structure. A resume fingerprint only catches accidental file mismatches.
- Completion recovery uses an immutable manifest per version and fenced ownership. Lease expiry does not cancel a storage request already issued. Internal operator review preserves COMPLETING and objects; it adds no public route or status field.
- Cleanup intents carry their operation and exact target, are saved before destructive storage work, and remain pending after an unknown result.
- Private storage, access checks, idempotency, and guarded state transitions still apply when a diagram calls another subprocess. Each subprocess has only the participants it needs.
- Poster and thumbnail generation in H describes processing artifacts; it does not require multiple post-level thumbnails. The post-level thumbnail limit is a separate content rule.

## Initialization ownership and history

This is the logical persistence contract for A, K1/K2 and initialization cleanup in L3. It describes proposed records and invariants; it does not add a migration or require these exact SQL names. Use the existing upload session as the parent and preserve separate initialization-attempt history.

| Record | Required information and invariant |
| --- | --- |
| Parent upload session | Current initialization attempt ID, monotonic initialization version, owner, lease expiry and lifecycle state. The idempotency key and request hash identify one reservation. |
| Initialization attempt | Immutable attempt ID, parent ID, provider, bucket and attempt-specific object key; canonical UploadId when durably saved; exact late observations; irreversible abandonment marker and unresolved-create/discovery status. Retain history when a retry starts. |
| Historical discovery | Attempt identity, discovery version, owner, expiry, next check and outcome. Its lease is independent of the parent's initialization lease. |
| Cleanup intent | Operation, exact storage target, historical attempt identity, cleanup version, owner, expiry and retry outcome. Deduplicate exact targets; claiming an intent does not grant authority over the parent. |

An **initialization fence** requires the expected current attempt ID, initialization version, owner, an unexpired lease checked using database time, and parent state `INITIALIZING` or `INITIALIZING_RETRYABLE`. Check these conditions in the same transaction as each initialization state change, identity save, retry marker, lease renewal/release, or promotion to `UPLOADING`. Saving the canonical UploadId and promotion are atomic. A zero-row update is a lost claim, never permission to retry an unguarded update. A terminal transition invalidates further initialization writes.

A creator retry atomically checks eligibility, abandons old attempt A, inserts new attempt B with a new key, switches the parent pointer, increments the version and assigns B's lease. New reservations perform the same operation without a prior attempt. K instead claims the expected current attempt by checking eligible state and an expired/released lease, then increments the version and assigns a recovery owner. Retry and recovery claims serialize on the same parent: only the winning transaction owns the resulting version. No database transaction stays open during storage calls.

An initializer that loses ownership can still append its exact late UploadId to A's history. That observation cannot overwrite the canonical identity, promote the parent or reset B. Conflicting canonical observations require reconciliation. No abort is permitted merely because the initializer lost its lease: another owner may be recovering that same attempt. Abort requires confirmed irreversible abandonment, a durable exact-target intent and a valid cleanup claim. Once A is abandoned it cannot be revived, making its exact cleanup independent of B's state.

An ambiguous database response requires a serialized reread on the primary that resolves the earlier transaction before concluding a save is absent. If exact identity was committed for the current usable attempt, return that session. If absence is confirmed and the initialization fence still holds, abandonment, the retryable parent transition and intent creation happen together. An unavailable database or unresolved ownership means preserve storage and return pending. Only a confirmed intent commit permits cleanup; later cleanup updates its own records and never resets the parent.

Historical discovery lists all multipart pages for A's exact key and incorporates exact late UploadIds. A momentary absence does not settle an older in-flight create call. Preserve discovery until terminal evidence or a documented provider/lifecycle guarantee resolves it; retain bounded-backoff retries and the storage lifecycle safety net. Implementation must select that guarantee and timing before it can mark uncertain discovery complete.

### Required race scenarios

These are implementation acceptance scenarios, not claims that runtime tests already exist.

| Interleaving | Required result |
| --- | --- |
| A's CreateMultipartUpload returns after retry B commits | A's parent save fails its fence. Preserve A's exact UploadId; cleanup A only after confirmed abandonment. B is unchanged. |
| K selects A, then the creator starts B before K claims | K's expected-attempt claim fails. It performs no storage work based on that selection. |
| Two K workers select the same expired attempt | Only one obtains the next ownership version. The loser skips; old-version writes fail. |
| K's lease expires while it inspects storage; another owner claims | K cannot promote, mark retryable, release the newer lease or authorize abandonment. Renew conditionally before expiry or stop and reread. |
| Identity-save acknowledgment is lost, including a still-running save | Resolve the transaction on the primary. A committed current UPLOADING identity is returned; unconfirmed absence never authorizes abort. |
| A cleanup/discovery job runs while B initializes or uploads | Only A's irreversibly abandoned exact targets and historical records change. Completing cleanup never marks B retryable or clears B's work. |

## Worker failure and delivery policy

This shared contract applies to G1–G3, H1–H4 and the worker-to-L1 handoff in the [original sequence](VIDEO_UPLOAD_LIFECYCLE.md). It reuses the existing job identity, ownership fence, attempt prefixes, outbox and recovery scheduler. These are proposed implementation requirements, not working endpoints or passing runtime tests.

### Classify failures before choosing an outcome

| Classification | Evidence and required handling |
| --- | --- |
| Retryable operational failure | Temporary source/storage/network failure, interrupted download, recoverable tool execution fault, or retryable database failure. Make safe bounded local retries; if necessary, atomically schedule a new processing attempt while authorized and below the shared limit. |
| Confirmed invalid media | Inspection of the complete source proves corruption, an unsupported format, or a configured media-limit violation. Commit permanent FAILED with a creator-safe media reason; retrying the same bytes will not help. |
| Permanent operational failure | A confirmed configuration, permission or executable problem that cannot succeed by repeating the same operation. Commit FAILED with an operational reason and operator review while authorized. Do not label it invalid media. |
| Confirmed lost ownership | Authoritative state establishes a different owner/version, an expired lease, or a terminal state. Stop this attempt; never change the newer attempt or schedule a competing retry. Confirm the durable continuation before ACK. |
| Unknown database outcome | Timeout, lost response or connection loss leaves a claim, renewal or transaction unresolved. Resolve on the primary within the bounded recovery window. Uncertainty alone permits neither ACK nor a new retry event or destructive cleanup. |

A nonzero ffprobe/FFmpeg exit is not enough to classify media as invalid. Verify whether the complete input was available and whether the failure came from the media, temporary disk, execution environment, or cancellation. Unclassified errors use bounded operational recovery and operator visibility, never a guessed invalid-media result.

| Boundary | Requirement |
| --- | --- |
| Claim | No downloads or processing without a confirmed claim. Resolve an uncertain claim using its job/attempt identity; resume that claim only if valid, rather than incrementing the count again. |
| Download, hash and inspection | Do not accept a partial-stream digest or inspect a failed download as proof of bad media. Restart interrupted downloads from the original source for local retry. Required checksum and source-metadata commits must be confirmed before dependent processing. |
| Transcode, artifacts and output verification | A failed prerequisite skips its dependent stages and enters H4. Retry tool execution from clean local outputs; repeated storage PUTs use the same intended bytes and exact attempt target, then verify. Unknown inventory is not successful verification or proof of invalid source media. |
| Progress | Milestone/progress reporting is optional and coalescible. A reporting failure may be skipped while ownership remains valid; this never bypasses required writes or lease deadlines. |
| Finalization | Atomically save the active attempt prefix, output metadata and READY under the worker fence. Preserve candidate outputs until the transaction and ownership are resolved. |

### Ownership, deadlines and database resolution

Required writes check the expected job, attempt ID, version and owner, an unexpired lease using database time, and eligible state in the same transaction. Zero affected rows require a state check when the rejection reason is unclear; they are not a database-unavailable result or proof that another owner exists. All required G/H operations stop their stage on failure and enter H4 before any dependent step runs.

Local connection, operation and transaction retries use capped exponential backoff with jitter. Each retry must fit within the remaining operation budget, overall attempt deadline and conservative safe lease window. Set the local safe lease deadline from confirmed grants using monotonic time and a safety margin; an unknown renewal response grants no assumed extension. Renewal can extend the safe lease window but cannot extend the overall attempt deadline. No database transaction stays open during backoff, storage requests or media processing.

An unknown transaction is resolved by a serialized primary read that waits for the earlier transaction to finish before concluding it did not commit. Bound that wait too. Examine the job state, attempt/version, active prefix/metadata and any due retry event as applicable. If READY committed, return the durable completion disposition. If a required write rolled back and the same attempt remains authorized, retry it idempotently; finalization can reuse its verified outputs. If ownership changed or expired, stop. If resolution remains unavailable, stop and hand back the delivery. Do not retry the whole pipeline or create a second claim merely because a commit acknowledgment was lost.

Required writes include claim, checksum, source metadata, retry scheduling and terminal transitions. Same-attempt operation retries do not increment the total processing-attempt count. New successful claims do. H4 and L1 enforce the existing shared maximum; retry exhaustion records an operational reason and operator review rather than falsely blaming the source video.

### Settle each delivery once

One delivery coordinator owns ACK/NACK/reject for its channel and delivery tag. Renewal signals cancellation to that coordinator and the processing context; it never settles independently. Stop tools, local work and new storage operations before settling a claimed attempt. A committed outcome wins over a concurrent renewal error once confirmed; otherwise unresolved ownership takes the safe handoff path. Database fencing does not cancel requests already issued to storage. Active or uncertain output prefixes must not be deleted based only on a local error.

| Confirmed durable condition | Delivery disposition |
| --- | --- |
| READY, including a resolved lost response | ACK. |
| Permanent invalid-media FAILED | ACK after the failure commit is confirmed. |
| RETRYING, next-attempt time and one retry outbox event committed together | ACK original delivery; F publishes the retry when due. |
| Terminal duplicate, another valid owner, a durable due retry event, or a confirmed expired PROCESSING attempt recoverable by L1 | ACK obsolete/duplicate delivery without changing that state. A not-due delivery is ACKed only after confirming an independent pending due outbox continuation; the delivery being ACKed cannot be its only continuation. |
| Owned attempt permanently fails operationally or exhausts the limit | Confirm FAILED with operational reason and operator review, then reject without requeue to the configured dead-letter route. |
| G1 detects exhaustion before a new claim | Retain its existing policy: confirm FAILED plus operator review, then ACK; no attempt or retry event is created. |
| Required outcome or ownership cannot be resolved within the bounded recovery window | Stop the attempt, preserve outputs, then individually `basic.nack(requeue=true, multiple=false)`. Never ACK based on an unknown outcome. |

NACK is a recovery handoff, not a new processing attempt or a delayed-job scheduler. While PostgreSQL is available, processing retries use the durable outbox and due time. Requeue only after the bounded local recovery/backoff window, avoiding immediate retry loops. If the channel is unavailable or settlement is lost, close/discard that channel and recover its consumer; unacknowledged deliveries are requeued by RabbitMQ. Never reuse an old delivery tag on a new channel. Duplicate delivery after an uncertain ACK/reject is safe through G1's authoritative state checks. Closing a shared channel affects all of its unacknowledged deliveries, so cancel its associated local attempts as part of that channel failure.

### Shared outages and parallel recovery

For sustained PostgreSQL unavailability, affected workers pause intake by cancelling their consumers. Previously delivered or in-flight messages still require bounded handling and explicit settlement; cancellation alone does not requeue them. Deliveries arriving while paused are handed back individually without claiming new work. Use individual NACKs for handoff on a healthy channel. Resume subscriptions only after primary health probes succeed, with backoff/jitter between failed probes. A database outage alone never establishes job ownership. Workers that can still reach PostgreSQL may continue independently under their own leases.

Prefetch remains equal to worker concurrency. The consumer acknowledgment timeout must exceed the maximum attempt duration plus bounded resolution, stop/handoff time and a margin. Broker redelivery limits are separate from the processing-attempt count; configure dead-letter handling and operator reporting so unresolved deliveries are observable instead of silently discarded.

A redelivery can arrive before the abandoned worker's lease expires. G1 keeps its existing duplicate ACK policy after confirming the active owner; L1 remains responsible if that owner stops. L1 waits for database-time expiry, rechecks current state, fences the old attempt, and commits one due retry event or durable exhaustion outcome. If PostgreSQL is down, neither a new worker nor L1 may claim work; both wait for recovery. A former owner cannot resume authorized writes after a newer version is established. L1 owns no broker delivery and never ACKs or rejects one.

Record operation, stage, job/attempt/version, failure classification, retry count, last confirmed lease, disposition and unresolved outcomes in internal diagnostics. Report sustained dependency outages, dead-letter jobs, exhaustion and prolonged unresolved recovery through the existing operator-review mechanism. Creator responses retain safe failure reasons.

Broker semantics: [RabbitMQ acknowledgments, requeueing and channel failure](https://www.rabbitmq.com/docs/confirms), and [consumer cancellation and dependency unavailability](https://www.rabbitmq.com/docs/consumers). The application policy above chooses when to use those mechanisms.

### Required worker failure scenarios

This table defines future runtime acceptance scenarios. Actor names and timings are illustrative; it does not claim runtime tests already exist.

| Scenario | Required durable state, delivery and ownership behavior |
| --- | --- |
| Claim fails before any write | No processing and no count increment. Bounded connection recovery, then explicit NACK if unresolved; pause intake for sustained outage. |
| Claim commits but response is lost | Resolve the same claim. Resume only with confirmed valid ownership; do not create a second attempt or count increment. Otherwise confirm continuation or NACK unresolved delivery. |
| Download times out or ends early | No partial checksum/invalid-media conclusion. Bounded full-download retry within the same attempt; then fenced RETRYING plus one event before ACK, or operational exhaustion before reject. |
| Complete source is demonstrably corrupt/unsupported | Confirm media FAILED before ACK. A failed failure-state write uses database resolution, not a speculative ACK. |
| Tool cannot start, disk fills, or a tool is cancelled | Classify the operational cause or lost ownership. Permanent faults get FAILED plus review before reject; transient faults use bounded retry/outbox. Never continue dependent stages. |
| Checksum or source-metadata persistence fails | Block dependent processing; retry/resolve while authorized. Unknown outcome at deadline preserves state and explicitly NACKs. Optional progress may be skipped independently. |
| Output PUT or inventory lookup is unknown | Reconcile/retry the exact attempt target and intended bytes; no READY without verification. Failure schedules one durable retry or hands back unresolved delivery. Preserve uncertain outputs. |
| Finalization rolls back, same lease remains valid | Retry finalization with verified outputs in the same attempt; count unchanged. Confirm READY before ACK. |
| Finalization commits but response is lost, or transaction is still running | Serialized primary resolution establishes READY before ACK. Until resolved, preserve outputs; no duplicate retry event or cleanup. NACK if the bounded window expires. |
| Lease expires during database recovery; another worker takes over | Old attempt stops; all old-version writes fail. Confirm durable continuation before stale ACK, otherwise NACK. Only the later successful claim increments count. |
| Renewal cancellation races with successful finalization | Coordinator resolves durable state and settles once; READY ACK wins if committed. Renewal never independently NACKs the delivery. |
| Worker crashes after claim or before settlement; ACK is lost | RabbitMQ redelivery passes through G1. Terminal state ACKs; active owner prevents competing processing; L1 recovers confirmed expiry once. |
| Multiple workers select the same expired attempt | Conditional fencing permits one recovery transition and one due outbox event. Other workers reread/skip; no competing state change or count increment in L1. |
| Shared PostgreSQL outage | Pause affected intake; no claims or assumed renewals. Outstanding work stops by its safe deadline and is explicitly handed back. Probe with backoff/jitter; L1/outbox resume from durable state after recovery. |
| Attempt limit reached through repeated operational interruptions | G/H/L apply the same total count; persist operational FAILED and review without another retry. Worker-owned exhaustion rejects after commit; G1/L1 retain their documented dispositions. |

## Later audit: initialization and worker recovery

Finding 1 is addressed in this proposed documentation by the contract above, [A2–A5](a-initialize-upload.md#a2-reserve-or-reuse-an-initialization), [K's initialization claims](k-upload-reconciliation.md#claim-before-initialization-recovery), and [L3 historical discovery](l-processing-recovery-and-cleanup.md#discover-abandoned-initialization-uploads). The original sequence and generated master include the same rules.

Findings **2 and 3** are addressed together at the specification level by the [worker failure and delivery policy](#worker-failure-and-delivery-policy), G/H failure paths, and L1 handoff. Original findings **4–8 remain open**: abandoned-output cleanup versus in-flight writes, reopening completion with an unresolved earlier call, media-tool sandbox and resource limits, cancellation cleanup completion rules, and draft-content creation/asset association before publication. Preserve these original finding numbers. The four resolutions below refer to an earlier review; they do not close those later findings.

## Review concerns and resolutions

| Concern | Resolution and detailed diagrams |
| --- | --- |
| 1. Completion stuck after a crash | Persist the manifest and completion-call intent; reclaim expired ownership and resume validated completion. [E1](e-complete-upload.md#e1-claim-completion), [K3](k-upload-reconciliation.md#k3-reconcile-stale-completion) |
| 2. Completion races with storage lookups | Recheck the final object after multipart disappearance; preserve ambiguous outcomes. After the reconciliation window, flag operator review and continue read-only checks without resubmitting completion. [E3](e-complete-upload.md#e3-discover-and-validate-parts), [K3](k-upload-reconciliation.md#k3-reconcile-stale-completion) |
| 3. Worker crashes bypass the retry limit | Enforce one maximum total attempt count in claiming, normal failure, and expired-lease recovery. Exhaustion creates durable FAILED and operator-review state without another retry. [G1](g-claim-and-inspect.md#g1-receive-and-claim), [H4](h-generate-outputs.md#h4-resolve-processing-failures), [L1](l-processing-recovery-and-cleanup.md#l1-recover-expired-processing-leases) |
| 4. Failed original deletion has no retry | Persist typed cleanup intents before storage mutation; retry exact multipart aborts, invalid-object deletions, and abandoned-prefix cleanup until absence is confirmed. [L3](l-processing-recovery-and-cleanup.md#l3-retry-pending-storage-cleanup) |

## Configuration still deferred

As in the original document, implementation must select the storage provider's multipart checksum algorithm and capabilities, browser fingerprint sample ranges and size, measured lease and renewal timings, reconciliation windows, the shared maximum total attempt count, retry and cleanup backoff, internal operator-review reporting, and RabbitMQ exchange, queue, and routing-key names. Worker operation/attempt/recovery budgets, safe lease margins, health-probe timing, acknowledgment timeout and broker redelivery/dead-letter policy must satisfy the relationships above. Member entitlement checks and HLS playback belong to the separate video-delivery lifecycle.
