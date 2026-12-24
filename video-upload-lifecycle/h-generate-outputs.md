# H. Transcode and generate attempt-specific outputs

[Index](README.md) · Previous: [G](g-claim-and-inspect.md) · Next: [J](j-publish-content.md) · Retry dispatch: [F](f-dispatch-job.md)

**Trigger:** G3 confirms the source and its required persistence. This remains the same fenced worker attempt; G2 renews throughout H. This is proposed behavior.

All required operations follow the [shared failure and delivery policy](README.md#worker-failure-and-delivery-policy). H4 handles failures from both G and H. Skip dependent steps when a prerequisite fails. One coordinator settles the delivery after local work and renewal stop; individual stages only record or resolve the intended disposition.

## H1. Transcode and generate artifacts

```mermaid
flowchart TD
    Progress["Optional progress TRANSCODING"] --> Generate["Select renditions; transcode video/audio<br/>Generate HLS playlists, poster and thumbnails"]
    Generate --> Result{"All required generation succeeded?"}
    Result -->|Yes| Next["Continue H2"]
    Result -->|No or cancelled| Failure["Stop dependent stages; enter H4<br/>Classify media evidence, operational cause or ownership loss"]
```

Execution failures such as missing tools, temporary-disk exhaustion or cancellation do not themselves establish invalid media. Safe local tool retries start from clean temporary outputs and fit within all budgets. A confirmed permanent operational fault requires FAILED plus operator review; a retryable fault can schedule a new attempt within the shared limit.

The number of thumbnail artifacts remains unspecified. They are processing outputs, separate from the optional single thumbnail assigned to a post. Media-tool sandboxing and resource limits remain original audit finding 6.

## H2. Upload and verify outputs

```mermaid
flowchart TD
    Start["Optional progress UPLOADING_OUTPUTS"] --> Put["PUT required artifacts to exact attempt targets<br/>Local retries preserve intended bytes"]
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

Attempt prefixes prevent overwriting another attempt's outputs. Cancellation stops new operations but cannot cancel every in-flight storage request. The [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract) requires separate evidence that the writer is closed and issued writes have settled. A verified inventory can establish valid outputs for finalization without proving that every earlier concurrent PUT has finished; it does not establish cleanup settlement. No local failure or unknown finalization authorizes deleting an active or uncertain prefix.

## H3. Finalize the active media version

```mermaid
flowchart TD
    Finalizing["Optional progress FINALIZING"] --> Commit["Atomically save active prefix, output metadata and READY<br/>Require current job/attempt/version/owner<br/>Eligible state and DB-time unexpired lease"]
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

## H4. Resolve processing failures

```mermaid
flowchart TD
    Resolve["Any G/H required-operation failure, cancellation or uncertainty<br/>Resolve transaction/state on primary within bounded window"] --> State{"Confirmed fenced outcome?"}
    State -->|READY recovered| Ready["Record READY disposition"]
    State -->|Terminal duplicate or durable continuation| Stale["No competing write or retry<br/>Record duplicate/stale disposition"]
    State -->|Current invalid media; failure commit confirmed| Media["FAILED with safe media reason<br/>Record media-failure disposition"]
    State -->|Current retryable failure; budget exhausted locally; attempts remain| Retry["Atomically commit RETRYING, due time and one retry event<br/>Record retry disposition only after confirmation"]
    State -->|Permanent operational fault or total limit exhausted| Fail["Commit FAILED with operational reason and operator review<br/>Record operational-failure disposition only after confirmation"]
    State -->|Required database outcome unresolved| Handoff["Stop; preserve outputs; no speculative retry event<br/>Pause intake if DB unavailable; record unresolved disposition"]
    Retry --> Durable{"Commit confirmed after bounded resolution?"}
    Fail --> Durable
    Durable -->|Yes| Recorded["Retain confirmed disposition"]
    Durable -->|No or unknown at deadline| Handoff
```

An authoritative reread can recover a required write and resume its dependent stage while the same attempt remains valid. Otherwise, H4 selects one durable outcome or the unresolved handoff. Every invalid-media failure write uses the same commit-resolution rules; an uncertain FAILED response is not permission to ACK.

Retry state, next-attempt time and outbox event commit together. No retry is scheduled after losing ownership. G1, H4 and L1 use the same total attempt limit; only successful claims increment it. Operational exhaustion is visible through operator review. Durable continuations include another valid owner, a due outbox event, or an expired PROCESSING attempt eligible for L1; an unclassified zero-row update or an unavailable database is insufficient.

Output retirement must be confirmed and irreversible before L2/L3 delete a prefix, and it must serialize with READY finalization. Retain exact attempt history and the existing durable cleanup work; an ambiguous terminal transaction does not itself retire outputs. Later closure evidence changes only the historical attempt's proof, never job ownership or the newer attempt.

### Delivery coordinator

```mermaid
flowchart TD
    Stop["End attempt context; stop tools, write/retry admission and queued work"] --> Drain["Join write tasks and SDK retries within existing stop/handoff budget"]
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

Individual NACKs hand off unresolved work on a healthy channel after bounded backoff/recovery. During sustained DB unavailability, pause subscriptions and resume after successful primary probes with backoff/jitter. Cancellation alone does not requeue in-flight deliveries. If the broker channel is lost or settlement is uncertain, discard/recover that channel, cancel its local attempts and rely on redelivery plus G1's durable checks. Do not ACK an unresolved job or reuse its delivery tag on a new channel.
