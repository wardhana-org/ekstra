# C. Resume an interrupted upload

[Index](README.md) · Return to: [B. Upload parts](b-upload-parts.md)

**Trigger:** The browser closes or the connection is interrupted while the session remains `UPLOADING`. This is an optional path, not a required step after B.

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
    More -->|No| Build["Build completed and missing part lists"]
    Build --> Return["Return part size and lists to browser<br/>Skip completed parts"]
    Return --> URLs["Request URLs for missing parts<br/>Confirm session still UPLOADING"]
    URLs --> Put["Upload missing parts with checksums<br/>Retain returned ETags and checksum results"]
    Put --> B["Continue B, then complete through E"]
```

URL authorization and transfer retries are detailed in [B](b-upload-parts.md). The source diagram does not specify additional resume-error branches for inconclusive or missing `ListParts` results.

When completion is pending, do not advertise repair or issue replacement part URLs until the [E3/K3 reopening gate](e-complete-upload.md#shared-e3k3-reopening-gate) confirms UPLOADING. Repair-pending and closed admission survive completion ownership changes; they are not a resumable session by themselves. After confirmed reopening, discover current parts through the existing resume flow and submit the next manifest through E. Existing request/response fields stay unchanged, and previously issued storage requests may still finish.
