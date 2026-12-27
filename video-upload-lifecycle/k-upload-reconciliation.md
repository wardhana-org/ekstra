# K. Scheduled upload reconciliation

[Index](README.md) · Watches: [A](a-initialize-upload.md), [E](e-complete-upload.md)

**Trigger:** Scheduled recovery. K1 and K2 recover the current initialization attempt; K3 inspects stale COMPLETING sessions and review-flagged sessions due for read-only checks. This is proposed behavior. Abandoned historical attempts use [L3 discovery](l-processing-recovery-and-cleanup.md#discover-abandoned-initialization-uploads), not current-session recovery.

### Claim before initialization recovery

```mermaid
flowchart TD
    Find["Select unexpired INITIALIZING or INITIALIZING_RETRYABLE reservations<br/>whose current attempt lease is expired or released"] --> Claim["Atomically claim expected current attempt in eligible parent state<br/>Require DB-time unexpired reservation and expired/released lease<br/>Increment init version; assign owner and lease expiry without extending reservation"]
    Claim --> Result{"Claim commit confirmed?"}
    Result -->|No or unknown| Skip["Skip storage work; reread unknown claims"]
    Result -->|Yes| Known{"Exact S3 UploadId stored?"}
    Known -->|Yes| K1["Continue K1 with claim and exact identity"]
    Known -->|No| K2["Continue K2 with claim and exact key"]
```

Selection is only a hint. A creator retry can replace the selected attempt before the claim, or another reconciler can claim it first. Only one conditional transaction can acquire the current ownership version. Exclude active leases and UPLOADING or later states from ordinary initialization recovery. Due reservation deadlines go to [D2](d-cancel-or-expire.md#d2-claim-scheduled-expiration), which may retire initialization even if its ownership lease is active. If a lease expires during inspection, renew under the same fence or stop; a storage result does not extend ownership or the fixed reservation deadline.

Every K1/K2 parent update, retry marker and lease release requires the [initialization fence](README.md#initialization-ownership-and-history). Zero affected rows means ownership was lost; an unknown commit requires a serialized primary reread before acting. Never fall back to an update by upload ID alone.

Check the [fixed reservation deadline](README.md#initialization-reservation-expiry-contract) at claim and again at each mutation. If it passes while K inspects/lists MinIO, preserve exact observations but do not promote, mark retryable, renew or extend the reservation. Route the current candidate to D2 for its separate guarded retirement. A stale K selection or storage result cannot expire an unchecked successor. K1/K2 never replace D2's retirement/abandonment transaction or revive EXPIRE_PENDING/EXPIRED.

## K1. Recover initialization with a known S3 UploadId

```mermaid
flowchart TD
    Claim["Confirmed initialization claim with exact stored identity"] --> Inspect["Inspect exact UploadId"]
    Inspect --> Result{"Storage result?"}
    Result -->|Exists| Recover["Init-fenced recovery to UPLOADING only before fixed reservation deadline<br/>Confirm commit before treating session as usable"]
    Result -->|Definitively absent| Retry["Init-fenced INITIALIZING_RETRYABLE and lease release"]
    Result -->|Unknown| Preserve["Preserve state; do not abort<br/>Init-fenced retry scheduling and lease release"]
```

## K2. Reconcile initialization without a known UploadId

```mermaid
flowchart TD
    Claim["Confirmed initialization claim; no stored UploadId"] --> List["List all multipart pages; filter exact attempt-specific key"]
    List --> Result{"Storage result?"}
    Result -->|Absent| Retry["Init-fenced INITIALIZING_RETRYABLE and lease release<br/>Preserve history for late create results"]
    Result -->|Unknown| Preserve["Preserve state; do not delete<br/>Init-fenced retry scheduling and lease release"]
    Result -->|Orphan UploadIds found| Intent["Under init fence, recheck canonical UploadId still absent<br/>Atomically abandon attempt, set parent retryable<br/>and persist deduplicated exact ABORT_MULTIPART intents"]
    Intent --> Confirm{"Abandonment and intents commit confirmed?"}
    Confirm -->|No or unknown| Stop["No abort; reread claim, identity and intent"]
    Confirm -->|Yes| Abort["For each intent: claim cleanup lease, confirm abandonment<br/>Abort and inspect exact UploadId"]
    Abort --> Record["Finish only after qualified multipart settlement and post-settlement reclamation proof<br/>Retain unresolved intents for L3 under cleanup lease, even if UploadId absent<br/>Never reset parent after cleanup"]
```

Never choose an UploadId and associate it using the object key alone. A late initializer observation must not overwrite a canonical identity; the transaction must serialize with identity saves and recheck absence before abandonment. Durable cleanup intents survive a failed abort, an unknown storage response, or a process crash. Once abandonment is confirmed, exact cleanup follows the [multipart proof gate](README.md#multipart-cleanup-completion-contract) independently of retry B; it cannot update B's parent state. Close permission admission for the abandoned target only and retain coverage/proof revisions. A verified no-writer history can simplify settlement, but an empty or missing history is not proof. A momentarily empty listing does not prove an older CreateMultipartUpload call cannot finish later: retain abandoned-attempt discovery in L3.

## K3. Reconcile stale completion

### Acquire ownership and apply the review policy

```mermaid
flowchart TD
    Find["Find stale or review-flagged COMPLETING sessions"] --> Claim["Claim expired completion lease using DB time; advance owner version<br/>Retain manifest generation, admission/repair state, all call history and deadline"]
    Claim --> State{"Recovery result?"}
    State -->|Another active owner or claim lost| Skip["Skip without mutating storage"]
    State -->|Manifest missing| Missing["Preserve COMPLETING; flag internal inconsistency for review<br/>Do not complete or delete without verification inputs"]
    State -->|Claim acquired| Deadline["If window elapsed, durably flag operator review<br/>Stop automatic completion submissions"]
    Deadline --> Read["Read final object attributes"]
    Read --> Lookup{"Lookup and verification?"}
    Lookup -->|Found and valid| Recover["Fenced recovery: UPLOADED, unique job and outbox<br/>Clear review flag"]
    Lookup -->|Found and invalid| Cleanup["Atomically mark FAILED and persist exact DELETE_OBJECT intent<br/>Attempt deletion; L3 retries until absence confirmed"]
    Lookup -->|Lookup or verification unknown| Wait["Keep COMPLETING; schedule non-destructive recheck"]
    Lookup -->|Definitively absent| Policy{"Operator-review flag set?"}
    Policy -->|Yes| Review["Keep COMPLETING, objects and review flag<br/>Continue read-only checks; never resubmit completion"]
    Policy -->|No| Resume["Inspect exact multipart upload and all part pages<br/>Continue recovery below"]
```

### Resume the saved manifest or resolve disappearance

K3 uses the [shared E3/K3 reopening gate](e-complete-upload.md#shared-e3k3-reopening-gate) and [generation/admission contract](README.md#completion-repair-and-manifest-generations). Reclamation cannot replace a manifest, discard older calls or reopen a closed generation. Pending repair is resumed even if a later part observation no longer shows a mismatch.

```mermaid
flowchart TD
    Inspect["Inspect multipart upload"] --> Result{"Multipart result?"}
    Result -->|Unknown| Wait["Preserve COMPLETING; schedule read-only recheck"]
    Result -->|Absent| Recheck["Recheck final object after multipart disappearance"]
    Result -->|Exists| Sizes["Read all part sizes/count/order and retained ETags/checksums<br/>Require exact immutable S/P lengths and total S"]
    Sizes --> Known{"Size observations conclusive?"}
    Known -->|No| Wait
    Known -->|Yes| Repair{"Repair pending or any parts mismatch?"}
    Repair -->|Yes| Gate["Close admission and retain pending repair under current fence<br/>Resolve all issuer/call history across owners and SDK sends<br/>Use shared E3 gate with fresh object/multipart checks after proof"]
    Gate --> Safe{"Reopening proof and guarded transaction confirmed?"}
    Safe -->|Yes| Reopen["UPLOADING with next manifest generation and advanced fence<br/>Owner released; old generation/history retained; B/C can repair"]
    Safe -->|No or unknown| Pending["Preserve COMPLETING, saved manifest and admission closure<br/>No new completion under closed generation; reconcile/review"]
    Repair -->|No| Intent["Persist call intent for retained generation and exact storage identity<br/>Guard owner/version, valid lease/state, open admission<br/>Deadline not reached and no review flag"]
    Intent --> Guard{"Guarded intent confirmed?"}
    Guard -->|No or unknown| Stop["Do not issue completion; reread guarded state"]
    Guard -->|Yes| Complete["CompleteMultipartUpload with saved manifest and exact UploadId<br/>Parse body and record call outcome"]
    Complete --> Attributes["Read final object attributes"]
    Recheck --> Verify{"Object lookup and verification?"}
    Attributes --> Verify
    Verify -->|Found and valid| Recover["Fenced recovery of UPLOADED, unique job and outbox<br/>Clear review flag"]
    Verify -->|Found and invalid| Cleanup["Atomically mark FAILED and persist DELETE_OBJECT intent<br/>Attempt deletion; L3 retries unresolved cleanup"]
    Verify -->|Absent or unknown| Unresolved["Preserve COMPLETING and unresolved call intents<br/>Earlier completion may still be in flight<br/>Reconcile again; next deadline check can flag review"]
```

All recovery commits, reopening, review updates and cleanup-intent creation require current completion owner/version/generation, eligible state and an unexpired database-time lease. Reopening also checks unchanged proof/history revision, closed admission, pending repair, fresh absent-object/live-multipart observations, no review flag and deadline not reached. Failed or uncertain commits are resolved on the primary; if the authoritative state advanced, honor it rather than resetting it. The shared gate's commit-resolution paths apply here too.

Verified-object recovery uses E5's [quota-first accounting transaction](a-initialize-upload.md#platform-quota-contract): capture the original S once from its hold into U with UPLOADED/QUEUED, job and outbox, retaining output O. Acquire quota before completion/ledger locks and recheck the existing completion fence. Unknown commits resolve that one workflow/ledger transition before another delta. Initialization recovery and observation-only checks do not reserve original bytes again, release charges from absence alone or add a quota lock after owning other locks.

K3 uses the same [enforced part-size contract](b-upload-parts.md#enforced-part-size-contract) as E: actual stored sizes must match the immutable reservation's full/final part lengths and total S before any new completion call. Known mismatches enter the existing repair gate; unknown sizes remain COMPLETING and reconcile without completing or inferring invalid media. A new manifest cannot enlarge the reservation. Verified final-object recovery retains the total-size check against S. K1/K2 do not initialize new storage uploads; any creator initialization retry follows A's qualification gate, and resumed part permissions always follow B1.

An admitted sender may dispatch after losing its lease; closing admission prevents new intents but cannot cancel previously admitted or already-issued calls. Retain these possibilities until every issuer and SDK attempt is conclusively settled. Lease expiry, an absent dispatch marker, a final failed retry or repeated absence observations cannot substitute for proof. A historical success never authorizes reopening that multipart upload. Late reports update history only, without parent transitions or admission changes.

If the gate finds an object, preserve COMPLETING and let the next normal K3 object-verification pass recover against the retained manifest. Unknown object state, NoSuchUpload or missing/inconsistent history remains pending/reviewed without a replacement manifest or speculative deletion. Review retains existing read-only pending behavior; automatic reopening and new completion submissions are blocked after its deadline/flag. A later verified object can recover and clear the flag.

This resolves concerns 1, 2, and the original-deletion portion of concern 4. [E](e-complete-upload.md) documents the same protocol for creator requests.
