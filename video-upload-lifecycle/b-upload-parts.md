# B. Request signed URLs and upload parts

[Index](README.md) · Previous: [A](a-initialize-upload.md) · Next: [E](e-complete-upload.md) · Optional: [C. Resume](c-resume-upload.md), [D. Cancel](d-cancel-or-expire.md)

**Trigger:** An upload session is `UPLOADING`. Repeat B1 and B2 for each batch of required parts.

## B1. Obtain signed part URLs

```mermaid
flowchart TD
    Request["POST /uploads/{uploadId}/parts/urls<br/>Requested part numbers"] --> Auth["Authenticate creator<br/>Load and authorize session"]
    Auth --> State{"Session result?"}
    State -->|Unauthorized| Deny["Return 403"]
    State -->|Expired, aborted, or failed| Unavailable["Return session unavailable"]
    State -->|Not UPLOADING| Current["Return current state"]
    State -->|Active and UPLOADING| Validate["Validate requested part range"]
    Validate --> URLs["Return short-lived signed PUT URLs<br/>Continue to B2"]
```

## B2. Upload each part and handle retries

```mermaid
flowchart TD
    Put["Browser PUTs part directly to private S3<br/>Include provider-supported checksum"] --> Result{"Part result?"}
    Result -->|Accepted| Store["Store part number, opaque ETag,<br/>and checksum locally"]
    Store --> Progress["Update browser-side progress<br/>Continue remaining parts or E"]
    Result -->|403 expired signature| URL["Request replacement URL through B1"]
    URL --> Put
    Result -->|Transient failure| Backoff["Back off before retrying the part"]
    Backoff --> Put
```

Parts may upload in parallel. Browser progress measures transfer, not transcoding. If the browser closes, use [C](c-resume-upload.md) to discover which parts storage already has.

Repair after a completion mismatch is available only once the [E3/K3 reopening gate](e-complete-upload.md#shared-e3k3-reopening-gate) confirms UPLOADING. A pending repair request or expired completion lease does not authorize new part URLs. Return current COMPLETING state while unresolved. Already issued signed URLs are not revoked by this gate; database fencing does not cancel storage requests already in progress.
