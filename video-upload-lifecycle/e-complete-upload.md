# E. Complete, recover, and verify an upload

[Index](README.md) · Previous: [B](b-upload-parts.md) · Next: [F](f-dispatch-job.md) · Recovery: [K3](k-upload-reconciliation.md#k3-reconcile-stale-completion)

**Trigger:** POST /uploads/{uploadId}/complete with ordered part numbers, opaque ETags, and checksums. E and K use the same [completion-repair contract](README.md#completion-repair-and-manifest-generations) and fenced transitions. An admitted sender can still dispatch later, and storage requests already issued can continue after the database lease expires. This is proposed behavior.

## E1. Claim completion

```mermaid
flowchart TD
    Request["Authenticate and authorize creator<br/>Validate submitted manifest syntax"] --> Claim["New claim requires UPLOADING and DB now before fixed reservation expires_at<br/>Bind submitted manifest/hash only to a new generation<br/>On COMPLETING reclaim retain generation, manifest, admission and repair state<br/>Advance owner version; record owner, lease expiry and reconciliation deadline"]
    Claim --> Result{"Claim result?"}
    Result -->|Already uploaded or processing| Existing["Return existing media ID and status"]
    Result -->|Overdue UPLOADING or cancellation/expiration pending, aborted, expired or failed| Reject["Cannot start completion; due eligible sessions go to D2"]
    Result -->|Conflicting active manifest| Conflict["409 completion manifest conflict"]
    Result -->|Another active owner| Pending["202 completion pending"]
    Result -->|Review flag or deadline reached| Review["Keep COMPLETING and flag operator review<br/>Stop automatic completion calls; preserve objects<br/>Return 202"]
    Result -->|Acquired| Context["Load retained generation, exact storage identity and all call history<br/>Continue E2; closed admission never authorizes another call"]
```

The immutable manifest generation contains ordered part numbers, ETags, checksums, admitted size/metadata and exact provider/bucket/key/S3 UploadId. Retain the reservation's server-owned S/P plan; expected total/part sizes cannot be enlarged by a client manifest or repair generation. Reclamation advances the ownership/fencing version only; it cannot replace that manifest or reopen closed call admission. Different submitted manifests remain 409 conflicts while COMPLETING. The same submitted manifest does not bypass pending repair. A replacement binds only to the next generation after the E3/K3 reopening gate commits UPLOADING.

Required state writes check current owner/version/generation, an unexpired database-time lease and eligible state. Preserve call history across every owner/version and generation for the exact multipart upload. Missing history or an unknown claim commit requires authoritative resolution; it is not evidence that no completion could have been sent.

The [reservation expiry contract](README.md#initialization-reservation-expiry-contract) gates the initial UPLOADING → COMPLETING transition under the same parent lock as D2. D2 never retires an already valid COMPLETING session; its separate completion deadline/review policy governs recovery. Reopening UPLOADING for repair does not extend `expires_at`; if already overdue, B/C/new completion admission remains closed and D2 can expire it. Existing call/issuer-settlement proof remains mandatory before reopening.

## E2. Check for an already completed object

```mermaid
flowchart TD
    Read["Read final object attributes"] --> Result{"Lookup and manifest verification?"}
    Result -->|Found and valid| Commit["Recover through E5"]
    Result -->|Found and invalid| Failed["Atomically mark FAILED and persist exact DELETE_OBJECT intent<br/>Attempt deletion only after durable intent is confirmed<br/>Finish intent only after confirmed absence; otherwise L3 retries"]
    Result -->|Definitively absent| Parts["Continue E3"]
    Result -->|Lookup or verification unknown| Wait["Keep COMPLETING; schedule reconciliation<br/>Do not delete or inspect multipart state after unknown object lookup<br/>Return 202"]
```

## E3. Discover and validate parts

```mermaid
flowchart TD
    List["Read ListParts pages until finished, absent, or inconclusive"] --> Result{"Multipart result?"}
    Result -->|Unknown| Wait["Keep COMPLETING; schedule reconciliation; return 202"]
    Result -->|Absent| Recheck["Recheck final object after multipart disappearance"]
    Recheck --> Verify{"Object lookup and verification?"}
    Verify -->|Found and valid| Commit["Recover through E5"]
    Verify -->|Found and invalid| Cleanup["Mark FAILED with durable DELETE_OBJECT intent<br/>Attempt exact deletion; L3 retries unresolved cleanup"]
    Verify -->|Absent or unknown| Preserve["Preserve COMPLETING and unresolved call intents<br/>Earlier completion may still be in flight<br/>Return 202; K handles deadline and operator review"]
    Result -->|Exists| Sizes["Validate all observed part sizes and summed bytes against immutable S/P<br/>Also check count/order, ETags and checksums against retained manifest"]
    Sizes --> Known{"Size observations conclusive?"}
    Known -->|No| Wait
    Known -->|Yes| Repair{"Any mismatch or repair already pending?"}
    Repair -->|Yes| Gate["Use the shared reopening gate below<br/>Do not reopen on mismatch alone"]
    Repair -->|No| Complete["Continue E4 only under open generation admission"]
```

Two absence observations at different times are not proof of failed completion. The final-object recheck also applies when a storage API reports NoSuchUpload. No automatic failure or destructive cleanup follows an unresolved completion outcome.

Apply the [enforced part-size contract](b-upload-parts.md#enforced-part-size-contract) before every new completion call: each required part must have its exact server-derived length and all part bytes must sum to admitted S. The immutable S/P reservation, not a replacement client manifest, is authoritative for lengths. Known mismatches use the existing repair gate; unknown sizes keep COMPLETING with non-destructive reconciliation and never authorize CompleteMultipartUpload. Final-object recovery/verification still checks total size against S. These late checks are additional safeguards, not proof that the initial upload path enforced its limits.

### Shared E3/K3 reopening gate

```mermaid
flowchart TD
    Close["Under current fence, atomically close generation admission<br/>Record repair pending; read consistent issuer/call history"] --> Proof{"Every admitted issuer closed and every possible send never issued or conclusively non-successful?"}
    Proof -->|No, success observed or evidence unknown| Pending["Preserve state and saved manifest; pending stays COMPLETING<br/>No new call, repair response or replacement manifest; 202 unless later state confirmed"]
    Proof -->|Yes| Object["Fresh read of final object after proof"]
    Object --> Found{"Object result?"}
    Found -->|Found| Existing["Keep COMPLETING; schedule existing E2/K3 verification<br/>Use retained manifest on next normal pass; return 202"]
    Found -->|Unknown| Pending
    Found -->|Confirmed absent| Multipart["Fresh inspection of exact multipart upload"]
    Multipart --> Live{"Multipart still exists?"}
    Live -->|No or unknown| Pending
    Live -->|Yes| Reopen["Fenced transaction: recheck generation, proof revision, lease/state and review/deadline<br/>Set UPLOADING; advance manifest generation and ownership fence<br/>Release owner/lease; retain old closed generation and history"]
    Reopen --> Commit{"Reopening commit confirmed?"}
    Commit -->|Yes| Repair["Return existing missing/invalid-parts response<br/>B/C repair is now permitted; E1 can bind next manifest"]
    Commit -->|No or unknown| Resolve["Serialized primary resolution before reporting repair availability"]
    Resolve --> State{"Authoritative result?"}
    State -->|New UPLOADING generation confirmed| Repair
    State -->|Later state confirmed| Current["Return existing authoritative state; never reset it"]
    State -->|Unresolved or still COMPLETING| Pending
```

Closing admission and admitting a call serialize on the same completion record. A call that committed first remains potentially executable even if its sender paused before dispatch. It blocks reopening until the actual issuer permanently stops dispatch/retries and all SDK transport attempts have conclusive non-success outcomes, or it is conclusively proven never sent. A final failed retry does not settle an earlier timed-out call. A consistently empty history after serialized closure can prove the pre-call case; missing/unavailable history cannot.

Closed admission and repair pending survive reclamation. If a later part scan matches the old manifest, revisit this gate instead of resubmitting completion. A successful historical call routes to retained-manifest object recovery, not reopening. Unknown or contradictory outcomes retain existing reconciliation/review; deadlines do not supply settlement proof or authorize deletion.

Fresh object/multipart observations must follow the complete issuer/call proof. Unknown object lookup prevents multipart inspection. The final transaction checks unchanged proof/history revision and all current fencing/review/deadline conditions together. A newer owner or state wins over an older observation. A lost reopening acknowledgment must not increment generation twice or advertise repair speculatively.

## E4. Complete the multipart upload in storage

```mermaid
flowchart TD
    Intent["Persist call intent for saved generation and exact storage identity<br/>Guard current owner/version, valid lease, COMPLETING state<br/>Matching generation, open admission, deadline not reached and no review flag"] --> Guard{"Intent and ownership confirmed?"}
    Guard -->|No or database result unknown| Stop["Do not issue storage completion<br/>Reread guarded state; return 202"]
    Guard -->|Yes| Complete["CompleteMultipartUpload using saved manifest and exact UploadId"]
    Complete --> Parse["Parse body and record definitive or ambiguous call outcome<br/>HTTP success alone is insufficient"]
    Parse --> Inspect["Read final object attributes"]
    Inspect --> Result{"Lookup and manifest verification?"}
    Result -->|Found and valid| Commit["Continue E5"]
    Result -->|Found and invalid| Cleanup["Atomically mark FAILED with exact DELETE_OBJECT intent<br/>Attempt deletion; retry unknown or failed cleanup through L3"]
    Result -->|Absent or unknown| Wait["Preserve COMPLETING and schedule reconciliation<br/>Do not infer failure from timeout or disappearance<br/>Return 202"]
```

No completion call follows an unknown admission commit. Track every possible SDK dispatch/retry under the admitted identity. Parsing one definitive error does not resolve another unknown send, and only provider-documented no-effect semantics establish conclusive non-success. Generic server/transport errors without that proof stay UNKNOWN. Late outcome/issuer reports update only validated historical evidence; they cannot restore an old owner, reopen admission or replace the manifest. Pending repair closes this generation to new calls until a safe next generation is activated by E1.

## E5. Commit upload, job, and outbox together

```mermaid
flowchart TD
    Transaction["Quota-first fenced transaction: capture admitted original S from R into U<br/>Upload UPLOADED, media QUEUED; unique job/outbox; clear review<br/>Commit original ledger/counters and workflow together; retain output O"] --> Result{"Commit confirmed?"}
    Result -->|Yes| Queued["202 media QUEUED; F dispatches when due"]
    Result -->|Failed or response lost| Recover["Preserve object and reread database outcome<br/>503 retry completion; K retries idempotently"]
```

Resolved concerns 1 and 2: the saved manifest enables recovery after a crash before completion; rechecks and the pending/review path handle ambiguous completion without falsely declaring failure. Numeric timing remains deferred configuration.

All verified-object recovery paths use this same [platform quota transition](a-initialize-upload.md#platform-quota-contract). Lock quota before the completion parent/ledger, then recheck current owner/version/generation, lease and eligible state. The original charge is captured once by its stable reservation identity; matching completion retries cannot capture S again. An unknown commit resolves the workflow and ledger together on the primary, not as an isolated counter retry. Output O remains reserved even after original completion. Invalid originals remain charged/held until their exact deletion and possible writers are conclusively settled; FAILED or a cleanup-intent flag alone grants no credit.
