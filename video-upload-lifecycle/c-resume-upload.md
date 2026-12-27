# C. Resume an interrupted upload

[Index](README.md) · Return to: [B. Upload parts](b-upload-parts.md)

**Trigger:** The browser closes or the connection is interrupted while the session remains `UPLOADING`. This is an optional path, not a required step after B.

Offer/resume only currently authorized, unexpired UPLOADING reservations using database time and the original fixed `expires_at`. Resume never extends that deadline; overdue eligible sessions go to D2, and pending/terminal sessions return their current unavailable outcome. New part permissions always recheck B1; resume cannot bypass the [expiry contract](README.md#initialization-reservation-expiry-contract).

## C1. Find a resumable session

```mermaid
sequenceDiagram
    participant C as Browser
    participant A as API
    participant D as PostgreSQL
    C->>A: GET /uploads/incomplete
    A->>A: Authenticate creator
    A->>D: Find creator's resumable sessions
    D-->>A: Incomplete sessions
    A-->>C: Resume options
    Note over C: Choose session and select original file again
```

## C2. Check that the selected file matches

```mermaid
flowchart TD
    Request["POST /uploads/{uploadId}/resume<br/>File fingerprint"] --> Load["Load stored fingerprint, key,<br/>S3 UploadId, and part size"]
    Load --> Compare{"Selected fingerprint matches?"}
    Compare -->|No| Reject["Return 409 file mismatch"]
    Compare -->|Yes| Parts["Continue to C3"]
```

The fingerprint uses size, `lastModified`, and sampled SHA-256 from the beginning, middle, and end. Filename is informational. This prevents accidental mismatch; it is not a full-file integrity guarantee.

## C3. Discover and upload missing parts

```mermaid
flowchart TD
    List["ListParts for captured exact provider/bucket/key/UploadId<br/>Bound retries and all pages by the total request/operation budget"] --> Lookup{"Storage outcome?"}
    Lookup -->|Valid page with more parts| List
    Lookup -->|All pages conclusively read| Check["Reauthorize and reread current session/target using DB time<br/>No DB transaction spans listing"]
    Lookup -->|Missing, unknown, inconsistent pages or budget exhausted| Recover["Discard incomplete resume plan<br/>Reread authoritative state on primary; continue C4"]
    Check --> Eligible{"Same target, unexpired UPLOADING and still authorized?"}
    Eligible -->|No or unknown| Recover
    Eligible -->|Yes| Build["Match observed part numbers/sizes to immutable S/P<br/>Build verified completed and missing/invalid part lists"]
    Build --> Return["Return part size and lists to browser<br/>Skip completed parts"]
    Return --> URLs["Request missing/replacement permissions through B1<br/>Recheck state, qualification and original exact byte allowances"]
    URLs --> Put["Send exact-sized Blobs with qualified constraints/checksums<br/>Retain returned ETags and checksum results"]
    Put --> B["Continue B, then complete through E"]
```

URL authorization and transfer retries are detailed in [B](b-upload-parts.md). C3/C4 define the same bounded listing and state-resolution paths in the canonical sequence. A partial listing is never a complete resume plan, and missing storage alone never authorizes a lifecycle or quota mutation.

## C4. Resolve an unavailable resume

Capture exact storage/attempt identity, size plan and expiry when admitting the authorized resume request. Apply capped retries/backoff within one configured total request/operation budget, not a fresh budget for each page or retry. Reserve time for authoritative rereads; if no budget remains for them, return 503 directly. Invalid/repeated pagination markers, inconsistent results and exhausted budgets are inconclusive. Do not return a partial plan or issue permissions through an error path.

After missing/inconclusive storage or a changed successful-listing guard, reread the authoritative session and exact identity on the primary. Reauthorize before returning any result. The bounded reread cannot revive an expired lease or extend the reservation. Use the existing response shapes:

| Authoritative result | Resume response and action |
| --- | --- |
| Unauthorized or missing application session | Existing 401/403 or 404; no part data or permissions. |
| COMPLETING | Existing 202 completion-pending result; E/K retain completion recovery, with no repair plan or new URL. |
| Already UPLOADED | Existing media ID/current processing result; no resume plan or new URL. |
| Cancellation/expiration pending, terminal upload or reservation overdue | Existing current/unavailable result, using 409 when resume is unavailable; due eligible sessions remain D2's responsibility. |
| Same unexpired UPLOADING target, but its multipart upload conclusively missing | Safe 409 resume-unavailable result; preserve identity, state, history and quota. Creator may explicitly cancel/start a new admitted reservation; do not create a replacement UploadId. |
| Same eligible target but storage remains inconclusive, or primary resolution/budget is unavailable | Safe 503; preserve state and return no partial plan/permissions. |
| Different current target while the reservation is otherwise eligible | Discard observations and restart from a fresh snapshot only within the remaining original budget; otherwise 503. Never apply old-target parts to the new target. |

C4 makes no upload/media transition, processing job, cleanup intent or quota credit. Explicit cancellation, scheduled expiry and existing completion recovery retain their own fenced operations. A later successful retry can use C3 only after complete storage observations and a fresh eligible-state check. B1 rechecks again before any permission escapes; parts can change concurrently, so E/K still validate the final manifest and stored parts.

### Required resume acceptance scenarios

These are future API/database/MinIO tests; documentation checks do not execute them.

| Scenario | Required result |
| --- | --- |
| Page one succeeds, a later page times out or repeats its marker | Bounded recovery; 503 if still inconclusive; no complete/partial resume plan or new URL from that error path. |
| Multipart disappears as completion, cancellation or expiry commits | Primary reread returns the winning authoritative result without resetting it or minting a replacement identity. |
| Exact multipart is definitively absent while UPLOADING remains unexpired | 409 resume unavailable; preserve reservation/holds and leave explicit cancellation/expiry available. |
| State/target or permission changes after a complete scan | Discard stale observations; return current/denied state or restart within the same budget. B1 still guards later URL issuance. |
| Storage/primary recovery consumes the total budget | Stop retries and return 503 without lifecycle/accounting side effects or deadline extension. |

Resume uses the same [enforced part-size contract](b-upload-parts.md#enforced-part-size-contract) as the first transfer. Only observed parts with matching numbers/exact sizes can be skipped as verified completed; a mismatch or unknown size cannot count as verified. The original S/P plan never changes to fit storage or a newly selected file. Every returned part permission uses B1's `partNumber`, `expectedBytes`, `url` and `requiredHeaders` descriptor; no resume-only route may issue unrestricted URLs. Missing qualification preserves the session and returns safe 503 for URL issuance.

Replacement/resumed permissions also use B1's durable issuance coverage and absolute expiry under the [multipart cleanup contract](README.md#multipart-cleanup-completion-contract). Resume cannot emit an unrecorded permission, bypass closed admission or extend a previously committed expiry after cleanup begins.

When completion is pending, do not advertise repair or issue replacement part URLs until the [E3/K3 reopening gate](e-complete-upload.md#shared-e3k3-reopening-gate) confirms UPLOADING. Repair-pending and closed admission survive completion ownership changes; they are not a resumable session by themselves. After confirmed reopening, discover current parts through the existing resume flow and submit the next manifest through E. Existing resume request inputs remain; part-permission responses follow B1's extended descriptor, and previously issued storage requests may still finish.
