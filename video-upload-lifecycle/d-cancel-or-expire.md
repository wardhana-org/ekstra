# D. Cancel or expire an upload

[Index](README.md) · Pending cleanup: [L3](l-processing-recovery-and-cleanup.md#l3-retry-pending-storage-cleanup)

**Trigger:** Creator cancellation or scheduled expiration. D1 and D2 are independent paths. Confirmed exact abort targets use D3; unresolved initialization targets use L3 discovery instead.

Both paths use the [session cleanup completion contract](README.md#session-cleanup-completion-contract). An exact abort intent finishes only through the [multipart settlement/reclamation gate](README.md#multipart-cleanup-completion-contract). The session stays pending until all required cleanup and historical discovery are conclusively complete.

## D1. Claim a creator cancellation

Use the [cancellation claim contract](README.md#claim-cancellation-before-cleanup), including initialization with no known MinIO UploadId. Cancellation does not wait for the initialization lease to expire.

```mermaid
flowchart TD
    Request["DELETE /uploads/{uploadId}"] --> Auth["Authenticate and authorize platform access"]
    Auth --> Claim["Under parent lock recheck current attempt/version and INITIALIZING, INITIALIZING_RETRYABLE or UPLOADING<br/>Enter CANCEL_PENDING; invalidate init ownership; close part admission; advance proof revision<br/>If initializing, abandon current attempt; retain all history/unresolved creates<br/>Set cleanup_pending=true; atomically persist known-ID abort intents and unresolved discovery work"]
    Claim --> Result{"Transition result?"}
    Result -->|Commit confirmed| Targets{"Known eligible exact UploadIds?"}
    Targets -->|Yes| Abort["D3 for exact intents; retain all unresolved discovery<br/>Terminal target is ABORTED"]
    Targets -->|No| Discovery["No fictional abort target; L3 discovers late IDs<br/>Return cancellation accepted; retain CANCEL_PENDING"]
    Result -->|COMPLETING or UPLOADED| Conflict["Return 409<br/>Upload can no longer be cancelled"]
    Result -->|Already terminal| Existing["Return existing result"]
    Result -->|Already CANCEL_PENDING or EXPIRE_PENDING| Pending["Return current pending result; preserve accepted terminal target<br/>Retain existing cleanup work"]
    Result -->|Attempt/state changed| Reread["Reread current session and retry only while eligible<br/>Never act on an unchecked successor"]
    Result -->|Commit unknown| Resolve["Serialized primary resolution; preserve storage<br/>No abort or cancellation-success claim before confirmed persistence"]
```

The guarded claim serializes with creator retries, K recovery, identity saves and E's completion claim. Recheck the current attempt after any selection race. If completion wins, cancellation is rejected; if cancellation wins, initialization/promotion/completion guards fail. An already accepted EXPIRE_PENDING target remains expiration. Cancellation can win before or after the reservation deadline if no pending/terminal transition has already won.

For initialization states, mark the current attempt irreversibly abandoned, invalidate its version/owner/lease and retain all older unresolved attempts. For UPLOADING, retain the canonical exact identity and persist its normal abort intent. Late initializer results append exact observations and deduplicated cleanup work under the historical guards; they never restore the parent or its association. Discovery and the independent pending-session pass continue even with no known/due abort intent. Apply D3's full settlement/aggregate gate and independent quota proof before reporting ABORTED or crediting capacity.

## D2. Claim scheduled expiration

Follow the [initialization reservation expiry contract](README.md#initialization-reservation-expiry-contract). The fixed `expires_at` is persisted at first admission, independently of ownership leases; retry and recovery never extend it. A deadline can retire initialization even while its lease is active.

```mermaid
flowchart TD
    Find["Find INITIALIZING, INITIALIZING_RETRYABLE or UPLOADING<br/>with DB now at or after fixed expires_at"] --> Candidate["Recheck expected current attempt/version, eligible state and deadline under parent lock<br/>Quota first if accounting may change; no storage inside transaction"]
    Candidate --> Retire["Atomically enter EXPIRE_PENDING; set cleanup_pending=true; invalidate init ownership<br/>Close target part-permission admission and advance proof revision<br/>For initialization: abandon current attempt and retain all history/unresolved creates<br/>Persist exact known-ID abort intents and unresolved-attempt discovery work"]
    Retire --> Result{"Transition result?"}
    Result -->|Confirmed| Targets{"Known eligible exact UploadIds?"}
    Targets -->|Yes| Abort["L3 claims each confirmed exact intent and runs D3<br/>Terminal target is EXPIRED"]
    Targets -->|No| Discovery["No fictional abort target; L3 discovers late IDs<br/>Recheck session aggregate even when no intent is due"]
    Result -->|State or attempt changed| Skip["Reread/reselect; honor accepted pending/terminal target<br/>Never retire an unchecked successor"]
    Result -->|Commit unknown| Resolve["Resolve serialized primary state before cleanup<br/>No speculative expiration or storage mutation"]
```

Selection is not a claim. Creator retries, K recovery, identity saves and initial completion serialize with expiry. Before the fixed deadline, their normal guards may win; after it, no new initialization/promotion or UPLOADING completion claim is eligible. A retry that wins first retains the same deadline and must be reselected under its own identity/version. D2 excludes COMPLETING, UPLOADED, processing and terminal states; an accepted CANCEL_PENDING target is never changed. The completion/repair protocol remains separate.

Late initializer results append exact IDs to history and durably feed cleanup/discovery without promoting or resetting EXPIRE_PENDING. Retain unresolved senders/creates even if no UploadId is known. Empty listings and elapsed leases do not prove closure. Quota holds remain unless independently proven releasable; deadline expiry itself is not a release. Missing proof retains EXPIRE_PENDING with bounded L3 retries and operator visibility.

## D3. Abort and verify the multipart upload

```mermaid
flowchart TD
    Claim["Confirm durable intent commit; acquire cleanup lease/version<br/>Recheck exact target eligibility"] --> Authorized{"Current cleanup claim and eligible target confirmed?"}
    Authorized -->|Yes| Abort["Abort exact S3 UploadId; retain outcome<br/>Early abort does not finish intent"]
    Authorized -->|No or unknown| Later
    Abort --> Settlement{"Qualified proof: admission closed and all possible part writes settled?"}
    Settlement -->|No or unknown| Keep
    Settlement -->|Yes| Reclaim["Run qualified post-settlement abort/re-abort and reclamation verification<br/>All required ListParts pages/provider evidence for exact target"]
    Reclaim --> Result{"Conclusive post-settlement reclamation proof?"}
    Result -->|Yes| Finish["Quota-first if accounting may change; recheck cleanup fence, target, admission/proof revisions and qualification<br/>Finish exact intent/session check; credit only independently proven ledger entries"]
    Finish -->|Intent commit confirmed| Aggregate{"All session intents finished, discovery settled<br/>and no unresolved operation can add targets?"}
    Aggregate -->|Yes; terminal commit confirmed| Done["CANCEL_PENDING becomes ABORTED or EXPIRE_PENDING becomes EXPIRED<br/>Clear cleanup_pending in the same guarded transaction"]
    Aggregate -->|No or unknown| Keep
    Result -->|Still present, incomplete or unknown| Keep["Keep CANCEL_PENDING or EXPIRE_PENDING<br/>Keep intent unfinished and cleanup_pending = true"]
    Finish -->|Intent or final commit unknown| Resolve["Resolve on primary before reporting completion<br/>Preserve pending work while unresolved"]
    Resolve -->|Confirmed result| Aggregate
    Resolve -->|Unresolved within bounded recovery| Keep
    Keep --> Later["Scheduled cleanup retries through L3"]
```

For cancellation, return “upload cancelled” only after the session's ABORTED commit is confirmed. Once cancellation acceptance is confirmed, remaining cleanup or an unresolved finalization returns “cancellation accepted.” A missing canonical multipart upload alone is insufficient: unsettled part writes, unfinished historical intents or discovery keep the session pending. Expiration follows the same rule with EXPIRE_PENDING and EXPIRED. The cancelled browser flow ends here.

Resolve unknown reservation/intent commits on the primary before destructive storage work; acquire the same cleanup ownership used by L3 and recheck it and eligibility before storage operations. A stale owner cannot finish an intent or finalize the session from an earlier observation. An abort response, empty listing or NoSuchUpload alone never completes the multipart intent. Confirm closed permission coverage and qualified write settlement, then qualified post-settlement reclamation for that exact target. The final session check serializes with cleanup-intent creation, permission/proof and discovery updates. No database transaction spans storage calls or waits for URL expiry/drain.

D3 can record an early abort and return accepted/pending while L3 continues. Keep a due unfinished intent even if the UploadId disappears; reevaluate retained permissions, qualification and evidence with bounded work/backoff. A general quiet period, browser cancellation or ordinary network timeout cannot finish cleanup. The selected MinIO configuration must supply the contract's tested settlement/reclamation mechanism; this documentation does not assert that it already does.

L3 rechecks pending sessions after intent or discovery progress, including sessions with no remaining due intent. Repeated cancellation returns the accepted pending/terminal result without changing an expiration target, duplicating work or resetting an active/newer attempt. Operator review never substitutes for cleanup proof.

Apply the [platform quota contract](a-initialize-upload.md#platform-quota-contract) when considering release: acquire quota before parent/cleanup/ledger locks, then check the immutable target, expected ledger/proof revisions and current cleanup fence. A failed/cancelled upload retains the original charge and any output allowance that remains consumable or uncertain. Proven never-allocated future allowance can be released only after its admission is fenced closed; assigned writer holds need their own settlement evidence. No storage call or drain runs inside the accounting transaction.

Quota credit is separate from the session result. ABORTED/EXPIRED, an absent UploadId or a completed intent alone does not authorize releasing other unresolved footprints. Follow-up finding 4's shared proof gate is specified; MinIO qualification and runtime tests remain pending. Retain each corresponding hold until its eligible proof is confirmed, using L3 quota reconciliation even for already terminal parents. D2's initialization expiry and D3's settlement gate both require database/storage race tests before implementation acceptance.
