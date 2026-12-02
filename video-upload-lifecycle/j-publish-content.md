# J. Review and publish content

[Index](README.md) · Prerequisite: [H. READY media](h-generate-outputs.md)

**Trigger:** The creator chooses to publish after reviewing the processed video. `READY` media does not automatically publish its content.

## J1. Validate publication and publish

```mermaid
flowchart TD
    Request["POST /content/{contentId}/publish"] --> Load["Authenticate creator<br/>Load platform permission and content state<br/>Read ownership, role, media, and access rules"]
    Load --> Permission{"Creator can publish?"}
    Permission -->|No| Forbidden["Return 403"]
    Permission -->|Yes| Ready{"Media READY?"}
    Ready -->|No| Conflict["Return 409 media not ready"]
    Ready -->|Yes| Valid{"Content metadata and access rules valid?"}
    Valid -->|No| Invalid["Return 422 requirements not met"]
    Valid -->|Yes| Publish["Guarded DRAFT to PUBLISHED transition<br/>Return content published"]
```

Member entitlement checks and HLS playback are outside the upload lifecycle. The source shows publication from `DRAFT`; other publication transitions are not expanded here.
