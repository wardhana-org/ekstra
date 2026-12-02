# I. Poll creator-visible status

[Index](README.md) · Observes: [F](f-dispatch-job.md), [G](g-claim-and-inspect.md), [H](h-generate-outputs.md)

**Trigger:** The browser wants progress while dispatch and processing run. Polling observes state independently; it does not advance the worker or publish content.

## I1. Poll until READY or FAILED

```mermaid
flowchart TD
    Poll["GET /media/{mediaId}/status"] --> Read["Authenticate creator<br/>Read media and processing state"]
    Read --> Return["Return state, milestone, and safe progress"]
    Return --> State{"Current media state?"}
    State -->|QUEUED, PROCESSING, or RETRYING| Again["Continue polling"]
    Again --> Poll
    State -->|READY| Ready["Show poster and video metadata<br/>Creator may review and publish through J"]
    State -->|FAILED| Failed["Show creator-safe error code<br/>Stop polling"]
```

Upload-transfer progress is browser-side in B. These milestones describe server-side processing. The original leaves polling interval and backoff unspecified.
