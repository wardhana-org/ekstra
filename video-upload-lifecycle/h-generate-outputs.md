# H. Transcode and generate attempt-specific outputs

[Index](README.md) · Previous: [G](g-claim-and-inspect.md) · Next: [J](j-publish-content.md) · Retry dispatch: [F](f-dispatch-job.md)

**Trigger:** G3 confirms the source and its required persistence. This remains the same fenced worker attempt; G2 renews throughout H. This is proposed behavior.

All required operations follow the [shared failure/delivery policy](README.md#worker-failure-and-delivery-policy) and [isolated media execution contract](README.md#isolated-media-execution-contract). W retains credentials, leases, storage and settlement; P runs native tools on local files only. H4 handles G/H failures. Skip dependent steps when a prerequisite fails. One coordinator settles after bounded shutdown; individual stages only record/resolve dispositions.

## H1. Transcode and generate artifacts

```mermaid
flowchart TD
    Progress["Optional progress TRANSCODING"] --> Generate["W selects fixed renditions/options<br/>P transcodes and generates playlists, poster and thumbnails<br/>Clean restricted invocations; one native invocation per attempt at a time"]
    Generate --> Result{"Generation succeeded and trusted runtime confirms all native processes stopped?"}
    Result -->|Yes| Collect["W validates bounded output tree without following links<br/>Reject unsafe paths/types/references; copy accepted regular files to sealed staging"]
    Collect --> Accepted{"Expected inventory and policy checks pass?"}
    Accepted -->|Yes| Next["Continue H2 with sealed accepted files only"]
    Accepted -->|No| Failure["Stop dependent stages; H4<br/>Classify media evidence, operational/budget cause or ownership loss"]
    Result -->|No or cancelled| Failure
```

Execution failures such as missing tools, host disk pressure or cancellation do not themselves establish invalid media. Safe operational retries start from clean invocations/outputs within all existing budgets and the same approved profile. A trusted runtime-confirmed per-job processing/output limit is permanent operational failure: safe “processing limit exceeded” FAILED plus operator visibility, no retry event, and rejection without requeue only after confirmed persistence. An uncertain exit code/kill cannot establish that cause. Other operational faults retain H4 classification and the shared attempt limit.

The number of thumbnail artifacts remains unspecified but must fit a finite approved artifact/file budget. They are processing outputs, separate from the optional single thumbnail assigned to a post. The shared execution contract addresses original finding 6 at the specification level and covers future audio/image handlers without implementing their separate workflows.

P has no networking or application credentials. Use server-controlled argv/templates, explicit format/stream/file-only protocol allowlists, enforced CPU/RAM/swap/process/FD/filesystem/log/time profiles and private attempt/stage workspaces. All native parsing/verification, including image generation or later native output inspection, uses approved restricted invocations. No missing-enforcement case falls back to a host process. Stage/overall deadlines are fixed; confirmed lease renewals extend only the safe lease cutoff.

Unknown native termination quarantines its charged execution slot/workspace and pauses affected intake. Do not collect or publish its artifacts. Trusted runtime proof must establish that the whole invocation stopped before collection; child success alone is insufficient. W then rejects traversal/absolute paths, links/special files, unexpected names/counts/bytes and external or out-of-inventory HLS references without fetching them. Seal the validated copy outside P's write scope before upload.

## H2. Upload and verify outputs

```mermaid
flowchart TD
    Start["Optional progress UPLOADING_OUTPUTS"] --> Budget["W verifies exact attempt's allocated output/write budget<br/>Reserve additional capacity before any extra target/version/retry footprint"]
    Budget --> Available{"Required footprint fully covered?"}
    Available -->|Yes| Put["W PUTs sealed accepted regular files to exact attempt targets<br/>P has no storage access; retries preserve bytes and remain quota-bounded"]
    Available -->|No or unknown| Failure
    Put --> Result{"Required uploads confirmed?"}
    Result -->|Incomplete or unknown after bounded PUT retries| Reconcile["Inspect exact inventory to resolve stored outputs"]
    Reconcile --> Verify
    Result -->|Cancelled or permanent operational fault| Failure["H4; preserve uncertain outputs"]
    Result -->|Yes| Verify["Optional progress VERIFYING_OUTPUTS<br/>Verify inventory and HLS manifests/references"]
    Verify --> Complete{"Inventory FOUND and all required outputs verify?"}
    Complete -->|Yes| Finalize["Continue H3"]
    Complete -->|Absent, invalid or unknown| Failure
```

Output prefix: `media/{mediaId}/attempts/{attemptId}/...`. Reconcile uncertain PUTs through the exact target and verification. A full verified inventory can establish success after an ambiguous upload response; an incomplete inventory enters H4. An invalid generated manifest is an output failure, not automatic evidence of invalid source media. Each local retry must retain the same intended content for its target.

Native-stop, safe-collection and sealed-staging checks precede this stage. W uploads no arbitrary parser-selected path and never follows output links or external HLS references. Later inventory/reference verification remains required; if native media inspection is needed, run another bounded sandbox invocation rather than decoding inside the credential-bearing coordinator.

Attempt prefixes prevent overwriting another attempt's outputs. Cancellation stops new operations but cannot cancel every in-flight storage request. The [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract) requires separate evidence that the writer is closed and issued writes have settled. A verified inventory can establish valid outputs for finalization without proving that every earlier concurrent PUT has finished; it does not establish cleanup settlement. No local failure or unknown finalization authorizes deleting an active or uncertain prefix.

The [platform quota contract](a-initialize-upload.md#platform-quota-contract) reserves bounded O upfront and assigns capacity to an exact attempt in G1. Writes and SDK retries may not exceed that allocation; reserve extra possible object/version footprint before dispatch. An opaque SDK retry path with unbounded/unbudgeted copies is not enabled. A budget error after claiming stops dependent stages and follows H4's existing operational recovery; it does not mislabel the source or spend another attempt's hold. Unavailability known before claiming uses G1's quota deferral without a count increment.

## H3. Finalize the active media version

```mermaid
flowchart TD
    Finalizing["Optional progress FINALIZING"] --> Commit["Quota-first: atomically capture verified output bytes from R into U with ledger<br/>Save active prefix, output metadata and READY; preserve unresolved holds<br/>Require current job/attempt/version/owner, eligible state and DB-time valid lease"]
    Commit --> Result{"Database result?"}
    Result -->|Commit confirmed| Ready["Record durable READY disposition"]
    Result -->|Confirmed rollback; same attempt authorized| Budget{"Retry fits all budgets?"}
    Budget -->|Yes| Retry["Retry finalization using verified outputs<br/>Same attempt and count"]
    Retry --> Commit
    Budget -->|No| Failure["H4: resolve/schedule retry only while authorized<br/>Otherwise confirm continuation or hand off"]
    Result -->|Confirmed ownership rejection| Stale["Stop; preserve outputs<br/>H4 confirms durable continuation before stale ACK"]
    Result -->|Timeout, lost response or unclear rejection| Resolve["H4: bounded serialized primary resolution<br/>Wait for earlier transaction; preserve outputs"]
    Resolve --> State{"Authoritative result?"}
    State -->|READY committed| Ready
    State -->|Write rolled back; same attempt authorized| Budget
    State -->|Terminal duplicate or recoverable stale attempt| Stale
    State -->|Still unresolved at deadline| Handoff["Record unresolved handoff disposition<br/>No new retry event or cleanup"]
```

The serialized reread must resolve the earlier transaction before interpreting an absent READY state as rollback. Match the durable active prefix and metadata to determine what committed; a later terminal version is an obsolete-delivery result, not authority to publish an old prefix. Retry the finalization write idempotently while still authorized, without rerunning transcoding. An expired or replaced lease cannot be revived by reconnecting. Unknown outcomes never permit deleting candidate outputs.

Capture known output payload/version bytes from the exact attempt's reservation in the same transaction as READY. Release an unused remainder only when it is proven unconsumable; keep necessary holds for unresolved issued writes or retained versions. A verified current inventory is not proof that every earlier SDK write settled. Quota-first ordering does not replace worker fences, and an unknown finalization resolves ledger/counters and READY together before repeating any delta. Failure/retry likewise retains stored charges and unresolved holds until independently eligible cleanup.

READY finalization changes media/processing records only. Under the [draft and media association contract](README.md#draft-and-media-association-contract), detaching/replacing a video or deleting its draft does not automatically stop an already reserved upload/attempt. It may finish into private platform inventory and still counts toward applicable storage quotas. No worker/recovery callback acquires content ownership, creates a draft, restores PRIMARY or publishes content. J reloads the current draft/version/association before any publication; a READY notification alone grants no such authority.

## H4. Resolve processing failures

```mermaid
flowchart TD
    Resolve["Any G/H required-operation failure, cancellation or uncertainty<br/>Resolve transaction/state on primary within bounded window"] --> State{"Confirmed fenced outcome?"}
    State -->|READY recovered| Ready["Record READY disposition"]
    State -->|Terminal duplicate or durable continuation| Stale["No competing write or retry<br/>Record duplicate/stale disposition"]
    State -->|Current invalid media; failure commit confirmed| Media["FAILED with safe media reason<br/>Record media-failure disposition"]
    State -->|Current retryable failure; budget exhausted locally; attempts remain| Retry["Atomically commit RETRYING, due time and one retry event<br/>Record retry disposition only after confirmation"]
    State -->|Permanent operational fault, attested per-job budget breach or total limit exhausted| Fail["Commit FAILED with safe operational/limit reason and operator review<br/>No processing retry; record disposition only after confirmation"]
    State -->|Required database outcome unresolved| Handoff["Stop; preserve outputs; no speculative retry event<br/>Pause intake if DB unavailable; record unresolved disposition"]
    Retry --> Durable{"Commit confirmed after bounded resolution?"}
    Fail --> Durable
    Durable -->|Yes| Recorded["Retain confirmed disposition"]
    Durable -->|No or unknown at deadline| Handoff
```

An authoritative reread can recover a required write and resume its dependent stage while the same attempt remains valid. Otherwise, H4 selects one durable outcome or the unresolved handoff. Every invalid-media failure write uses the same commit-resolution rules; an uncertain FAILED response is not permission to ACK.

Confirmed per-job processing/output limit failures use the existing permanent operational disposition; they do not label media corrupt or create a new public status. G1/L1 honor the durable terminal state. Unknown database persistence or lost ownership retains existing resolution/handoff, not a stale FAILED write or speculative settlement. The policy does not promise exactly-once execution if an outcome was never durably recorded. Native cancellation at a lease cutoff and uncertain host/runtime faults are classified separately from an attested processing-budget breach.

Retry state, next-attempt time and outbox event commit together. No retry is scheduled after losing ownership. G1, H4 and L1 use the same total attempt limit; only successful claims increment it. Operational exhaustion is visible through operator review. Durable continuations include another valid owner, a due outbox event, or an expired PROCESSING attempt eligible for L1; an unclassified zero-row update or an unavailable database is insufficient.

Output retirement must be confirmed and irreversible before L2/L3 delete a prefix, and it must serialize with READY finalization. Retain exact attempt history and the existing durable cleanup work; an ambiguous terminal transaction does not itself retire outputs. Later closure evidence changes only the historical attempt's proof, never job ownership or the newer attempt.

### Delivery coordinator

```mermaid
flowchart TD
    Stop["End attempt context; stop native/write/retry admission and queued work"] --> Native["Bounded terminate, force-kill and reap the entire native invocation"]
    Native --> Stopped{"Trusted native-stop confirmation?"}
    Stopped -->|Yes or already stopped| Drain["Join trusted write tasks and SDK retries within existing stop/handoff budget"]
    Stopped -->|No or unknown| Quarantine["Quarantine charged slot/workspace; pause affected worker and escalate<br/>No collection, READY or capacity reuse"]
    Quarantine --> Drain
    Drain --> Proof{"Writer closed and every issued write conclusively settled?"}
    Proof -->|Yes| Record["Best-effort append exact historical closure/settlement evidence<br/>No parent or ownership change"]
    Proof -->|No or unknown| Unknown["Report only proven partial history; keep missing proof UNKNOWN<br/>Retain cleanup reconciliation responsibility"]
    Record -->|Report succeeds, fails or remains unknown| Join["Wait for renewal to stop; coordinator settles once on original channel/tag"]
    Unknown --> Join
    Join --> Outcome{"Confirmed disposition?"}
    Outcome -->|READY, media FAILED, committed retry or durable duplicate/continuation| Ack["ACK original or obsolete delivery"]
    Outcome -->|Owned operational FAILED plus review committed| Reject["Reject without requeue<br/>Configured dead-letter route"]
    Outcome -->|Unresolved| Nack["basic.nack requeue=true multiple=false"]
```

Renewal only signals cancellation. A concurrent cancellation does not overwrite a confirmed terminal outcome; the coordinator resolves state and chooses exactly one disposition. G1 retains its separate pre-claim exhaustion ACK after durable operator-review failure. L1 owns no delivery.

The actual writer can report closure only after it permanently prevents further writes/retries, cancels queued work and joins all write tasks. Separately establish conclusive storage outcomes for every issued write, including SDK retries. A stopped goroutine, transport cancellation, timeout, lost response, empty inventory or presumed process death is not settlement evidence. A partial report can establish writer closure while leaving issued-write settlement unknown.

Reports carry immutable provider/bucket/prefix/attempt identity, original writer identity/version and evidence provenance/revision. They are historical append-only observations; a late report may help cleanup of old attempt A while B runs, but cannot restore A or touch B. Another worker cannot claim that A's writer drained. Conflicting or unconfirmed evidence remains unresolved.

This shutdown hook never waits beyond the existing bounded stop/handoff budget. If draining is incomplete or evidence persistence fails, retain UNKNOWN and let L2/L3 continue periodic sweeps. Reporting is optional for delivery settlement: it cannot block an ACK for already confirmed READY or change another confirmed disposition. Prefix cleanup still cannot finish without confirmed evidence and a fresh post-settlement empty scan. These rules address original finding 4 at the specification level.

Native runtime quarantine does not itself settle storage writes or revoke a confirmed durable job outcome. The coordinator still performs bounded trusted recovery and exactly one disposition while holding quarantined capacity/workspace for supervised reconciliation. A published READY inventory already required native-stop and sealed-collection proof. Release local workspaces only when native processes and trusted readers/storage users released them; local cleanup never substitutes for L2/L3's S3 settlement proof.

Individual NACKs hand off unresolved work on a healthy channel after bounded backoff/recovery. During sustained DB unavailability, pause subscriptions and resume after successful primary probes with backoff/jitter. Cancellation alone does not requeue in-flight deliveries. If the broker channel is lost or settlement is uncertain, discard/recover that channel, cancel its local attempts and rely on redelivery plus G1's durable checks. Do not ACK an unresolved job or reuse its delivery tag on a new channel.
