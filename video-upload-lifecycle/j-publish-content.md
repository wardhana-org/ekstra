# J. Review and publish content

[Index](README.md) · Prerequisite: [H. READY media](h-generate-outputs.md)

**Trigger:** The creator edits/reviews a VIDEO draft, then requests publication of its current version. Follow the [draft and media association contract](README.md#draft-and-media-association-contract). `READY` describes a media asset and does not automatically publish content, select an asset or restore a removed association. These are proposed operations.

## Assign or remove the primary video

```mermaid
flowchart TD
    Request["PUT /content/{contentId}/assets/primary<br/>mediaId or null; expectedContentVersion"] --> Lock["Authenticate editing permission<br/>Lock content; require same platform, VIDEO DRAFT and current version"]
    Lock --> Valid{"Draft and version valid?"}
    Valid -->|No| Reject["404 or 401/403/409; no association change"]
    Valid -->|Yes| Choice{"Requested PRIMARY?"}
    Choice -->|mediaId=null| Remove["Remove current PRIMARY if present"]
    Choice -->|Retained media ID| Media["Lock media in stable ID order<br/>Check same platform, VIDEO, READY and usable; enforce role/uniqueness"]
    Media --> Eligible{"Eligible retained media?"}
    Eligible -->|No| Reject
    Eligible -->|Yes| Assign["Replace PRIMARY with required association"]
    Remove --> Commit["Commit actual association change and next content version together<br/>Unchanged request at current version returns existing result"]
    Assign --> Commit
    Commit --> Confirm{"Commit confirmed?"}
    Confirm -->|Yes| Done["Return confirmed content version<br/>Retain detached media privately; create no upload/job"]
    Confirm -->|No or unknown| Resolve["Resolve on primary; do not overwrite a newer edit<br/>Report success only for a confirmed outcome"]
```

New uploads use A's atomic reservation/association instead of this retained-media command. They may attach before processing; explicit retained-media reuse requires READY. Both paths replace PRIMARY immediately and advance the content version only for a new association change. A replacement still processing blocks publication even when the former video is READY. Metadata/access edits share the same version guard. Generated posters/thumbnails do not automatically create post-level asset links.

## J1. Validate publication and publish

```mermaid
flowchart TD
    Request["POST /content/{contentId}/publish<br/>expectedContentVersion"] --> Load["Authenticate creator; begin short transaction<br/>Lock content; load current permission, state/version and associations"]
    Load --> Permission{"Creator can publish?"}
    Permission -->|No| Forbidden["Close transaction; return 401/403"]
    Permission -->|Yes| State{"Current content state/version?"}
    State -->|Missing or deleted| Missing["Close transaction; return 404"]
    State -->|Already PUBLISHED and matching publication replay| Existing["Close transaction; return existing published result<br/>Keep original published_at and version"]
    State -->|Stale version or another non-DRAFT state| Conflict["Close transaction; return 409"]
    State -->|DRAFT at expected version| Primary{"Exactly one required PRIMARY VIDEO<br/>with same-platform associations?"}
    Primary -->|No| Conflict
    Primary -->|Yes| Ready{"Referenced media locked in stable ID order<br/>Every required asset READY and usable?"}
    Ready -->|No| Conflict
    Ready -->|Yes| Valid{"Current content metadata and explicit access policy valid?"}
    Valid -->|No| Invalid["Close transaction; return 422 requirements not met"]
    Valid -->|Yes| Publish["Atomically commit DRAFT to PUBLISHED<br/>Set published_at and next content version"]
    Publish --> Result{"Commit outcome?"}
    Result -->|Confirmed| Done["Return content published"]
    Result -->|Unknown| Resolve["Serialized primary resolution of original version/transition<br/>No speculative publication success or overwrite of newer state"]
    Result -->|Confirmed rollback| Retry["Retry only while expected DRAFT/version is still valid"]
    Resolve -->|Matching publication committed| Done
    Resolve -->|Rollback and same draft/version| Retry
    Resolve -->|Newer/conflicting state| Conflict
    Resolve -->|Still unresolved| Pending["Return retryable unresolved outcome; no success claim"]
    Retry --> Load
```

Re-read the current association under the content lock; never publish from a cached media ID or an earlier READY notification. The content version covers metadata/access and association edits as well as publication. Required-media validation includes the PRIMARY's existence, kind and `is_required=true`; an empty required set cannot pass. Hold referenced media locks through the state validation and publication commit. Close transactions before HTTP responses; no storage/tool calls occur inside them.

For already-PUBLISHED replay, reauthorize and accept only the completed transition's predecessor/current version; preserve the original publication result instead of writing another timestamp/version. A missing/deleted draft never becomes a publication candidate. Only the DRAFT-to-PUBLISHED transition is specified here. Member entitlement checks and HLS playback remain outside the upload lifecycle.

## Draft deletion and detached media

The [metadata-only draft slice](../docs/map/processes/manage-video-drafts.md)
implements version-checked VIDEO-draft DELETE with retained retry proof and a
confirmation UI. It frees a draft-count slot while retaining media/storage.
This does not implement J's attachment/publication paths or qualify storage.

Draft deletion is a version-checked content operation using the same content-row serialization. It deletes only a current DRAFT and its associations. The broader deletion API and published-content deletion are outside this update. If publication wins first, DRAFT deletion is rejected; if deletion wins first, new reservation/publication finds no editable content. Competing edits with a stale expected version are conflicts.

Removing/replacing PRIMARY or deleting a draft retains its media privately within the platform, including assets reused by another draft. Retained media counts toward applicable storage quotas. An already reserved upload/worker may finish into platform inventory; no completion callback may recreate content, restore a link or publish anything. Initialization retries likewise preserve the original media/upload identity without reattaching it. Editors reload the current draft before new mutations or publication.

The [existing cleanup contracts](README.md#session-cleanup-completion-contract) continue to govern explicit cancellation, invalid originals and abandoned attempt prefixes. Detachment alone does not authorize media deletion, and retained READY assets are not abandoned outputs. No library UI/service, automatic orphan collector, expiry timer or general media-deletion command is added by this documentation.
