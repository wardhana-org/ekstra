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
    List["ListParts with continuation marker"] --> More{"More pages?"}
    More -->|Yes| List
    More -->|No| Build["Match observed part numbers/sizes to immutable S/P<br/>Build verified completed and missing/invalid part lists"]
    Build --> Return["Return part size and lists to browser<br/>Skip completed parts"]
    Return --> URLs["Request missing/replacement permissions through B1<br/>Recheck state, qualification and original exact byte allowances"]
    URLs --> Put["Send exact-sized Blobs with qualified constraints/checksums<br/>Retain returned ETags and checksum results"]
    Put --> B["Continue B, then complete through E"]
```

URL authorization and transfer retries are detailed in [B](b-upload-parts.md). The source diagram does not specify additional resume-error branches for inconclusive or missing `ListParts` results.

Resume uses the same [enforced part-size contract](b-upload-parts.md#enforced-part-size-contract) as the first transfer. Only observed parts with matching numbers/exact sizes can be skipped as verified completed; a mismatch or unknown size cannot count as verified. The original S/P plan never changes to fit storage or a newly selected file. Every returned part permission uses B1's `partNumber`, `expectedBytes`, `url` and `requiredHeaders` descriptor; no resume-only route may issue unrestricted URLs. Missing qualification preserves the session and returns safe 503 for URL issuance.

Replacement/resumed permissions also use B1's durable issuance coverage and absolute expiry under the [multipart cleanup contract](README.md#multipart-cleanup-completion-contract). Resume cannot emit an unrecorded permission, bypass closed admission or extend a previously committed expiry after cleanup begins.

When completion is pending, do not advertise repair or issue replacement part URLs until the [E3/K3 reopening gate](e-complete-upload.md#shared-e3k3-reopening-gate) confirms UPLOADING. Repair-pending and closed admission survive completion ownership changes; they are not a resumable session by themselves. After confirmed reopening, discover current parts through the existing resume flow and submit the next manifest through E. Existing resume request inputs remain; part-permission responses follow B1's extended descriptor, and previously issued storage requests may still finish.
