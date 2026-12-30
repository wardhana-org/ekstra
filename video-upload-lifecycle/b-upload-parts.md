# B. Request signed URLs and upload parts

[Index](README.md) · Previous: [A](a-initialize-upload.md) · Next: [E](e-complete-upload.md) · Optional: [C. Resume](c-resume-upload.md), [D. Cancel](d-cancel-or-expire.md)

**Trigger:** An upload session is `UPLOADING`. Repeat B1 and B2 for each batch of required parts.

All initial, replacement and resumed part permissions follow the shared [enforced part-size contract](#enforced-part-size-contract). The control is specified below; its implementation and S3 qualification remain pending. This page does not establish that the selected IDCloudHost service or SDK already enforces it.

## B1. Obtain signed part URLs

```mermaid
flowchart TD
    Request["POST /uploads/{uploadId}/parts/urls<br/>Requested part numbers"] --> Auth["Authenticate creator<br/>Load and authorize session"]
    Auth --> State{"Session result?"}
    State -->|Unauthorized| Deny["Return 403"]
    State -->|Expired, aborted, or failed| Unavailable["Return session unavailable"]
    State -->|Not UPLOADING| Current["Return current state"]
    State -->|Unexpired and UPLOADING| Validate["Validate requested part numbers<br/>Derive exact bytes from the immutable server plan"]
    Validate --> Parts{"Valid part request?"}
    Parts -->|No| Invalid["400 invalid part request; no URL"]
    Parts -->|Yes| Qualified{"Current S3/SDK/endpoint qualified for exact-size enforcement and multipart cleanup?"}
    Qualified -->|No or unknown| Disabled["503 upload temporarily unavailable; no URL<br/>Preserve the existing session"]
    Qualified -->|Yes| Hold{"Original quota hold remains valid for this reservation?"}
    Hold -->|No or unknown| Disabled
    Hold -->|Yes| Admit["Under parent/target lock, recheck unexpired UPLOADING and open part admission<br/>Bind exact scope/absolute expiry; durably record potential issuance and advance permission/proof revision"]
    Admit --> Commit{"Admission commit confirmed?"}
    Commit -->|Yes| URLs["Return only recorded short-lived exact-size permissions<br/>Expiry no later than fixed reservation deadline<br/>partNumber, expectedBytes, url and requiredHeaders"]
    Commit -->|No or unknown| Resolve["Primary resolution; no URL before confirmed exact admission<br/>Preserve potentially committed permissions in cleanup coverage"]
```

Serialize permission admission with cancellation, D2 and historical abandonment on the parent/target and use current database time. Follow the [multipart cleanup completion contract](README.md#multipart-cleanup-completion-contract): record complete issuance coverage, effective maximum expiry and revision before any URL escapes; lost responses remain potentially issued. Renewal/resume/repair use the same operation. A paused issuer cannot sign a fresh later TTL after closure; every response must retain its committed absolute scope/expiry. Preserve the fixed reservation deadline; if the qualified signing path cannot issue a usable permission expiring no later than it, issue no URL. Previously admitted permissions/in-flight requests can still outlive a later state change and retain their settlement/quota obligations.

## B2. Upload each part and handle retries

```mermaid
flowchart TD
    Put["Slice the exact expectedBytes as a Blob<br/>PUT directly to S3 with the qualified request constraints/checksum"] --> Result{"Part result?"}
    Result -->|Accepted| Store["Store part number, opaque ETag,<br/>and checksum locally"]
    Store --> Progress["Update browser-side progress<br/>Continue remaining parts or E"]
    Result -->|Confirmed expired permission| URL["Request replacement through B1<br/>Keep identical expected bytes and target"]
    URL --> Put
    Result -->|Transient failure| Backoff["Back off before retrying the part"]
    Backoff --> Put
    Result -->|Size or other validation rejection| Correct["Stop unchanged automatic retries; report safe validation error<br/>A corrected part retry keeps the same byte allowance"]
```

Parts may upload in parallel. Browser progress measures transfer, not transcoding. If the browser closes, use [C](c-resume-upload.md) to discover which parts storage already has.

Repair after a completion mismatch is available only once the [E3/K3 reopening gate](e-complete-upload.md#shared-e3k3-reopening-gate) confirms UPLOADING. A pending repair request or expired completion lease does not authorize new part URLs. Return current COMPLETING state while unresolved. Already issued signed URLs are not revoked by this gate; database fencing does not cancel storage requests already in progress.

## Enforced part-size contract

This is the shared requirement for A admission, B permissions, C resume and E/K completion. It addresses follow-up finding 1 at the control-specification level. Actual enforcement on the selected S3 configuration must still be demonstrated before direct uploads are enabled. Platform accounting follows the separate [quota contract](a-initialize-upload.md#platform-quota-contract); initialization expiry follows the [fixed-deadline contract](README.md#initialization-reservation-expiry-contract). Follow-up finding 4's [multipart cleanup contract](README.md#multipart-cleanup-completion-contract) is also specified, with S3 qualification/runtime tests pending. These specifications add no runtime service/migration.

### Persist an immutable server-owned size plan

Store the admitted positive file size `S` and server-selected positive part size `P` in the application upload reservation before any storage initialization. Use integer bytes and validate provider-supported size/part-count limits; a client cannot choose a larger part allowance. After validating the integer domains, derive with overflow-safe arithmetic:

```text
N = 1 + floor((S - 1) / P)
expectedBytes(i) = min(P, S - (i - 1) * P), for 1 <= i <= N
```

Validate `i` before calculating offsets. Non-final parts have exactly `P` bytes; the final part contains the remainder, or exactly `P` for an exact multiple. A file smaller than `P` has one part of size `S`, with no extra empty part. Invalid/unsupported plans are rejected before new media/upload/PRIMARY reservation or storage calls. The plan is immutable across initialization attempts, URL renewal, resume and manifest repair. A different file size/plan requires a new admitted reservation under existing idempotency rules.

For a **25 MiB** file and **10 MiB** part size (`1 MiB = 1,048,576 bytes`):

| Part | Exact admitted bytes | Size |
| --- | ---: | ---: |
| 1 | 10,485,760 | 10 MiB |
| 2 | 10,485,760 | 10 MiB |
| 3 | 5,242,880 | 5 MiB |

The API derives these values from the reservation; a part request supplies numbers, not authoritative sizes. Keep the admitted total/part plan with the saved completion context so E/K can validate storage observations without trusting a replacement client manifest to enlarge it.

### Require proven enforcement before enabling uploads

Qualify the selected IDCloudHost managed service, SDK version and browser-facing endpoint/bucket configuration. Record the service/region/endpoint identity and dated provider documentation/support evidence; no operator-controlled storage server version is assumed. Retain the actual enforcement mechanism, required request constraints, supported body encodings, relevant proxy/CORS behavior and test evidence, plus the multipart contract's settlement/reclamation qualification. Check that the running configuration matches this evidence at startup/reconfiguration and before new admission, storage initialization and URL issuance; reconfiguration cannot silently retain a qualified status for a different upload path. These checks use retained qualification evidence, not a full test run for every URL.

Expose only a qualified configuration for direct uploads; a rollout must preserve enforcement for still-valid issued permissions. Stopping new URL issuance does not revoke old URLs or settle already-issued requests. Existing recovery/cleanup rules continue to govern that uncertainty; qualification loss alone authorizes no deletion or quota release.

Do not assume that an ordinary presigned PUT, an arbitrary signed header or a POST-form policy enforces multipart `UploadPart` length. This update selects no unverified header mechanism, service profile or SDK version. Qualification must prove that the direct storage path rejects both longer and shorter part bodies and accepts the expected size with otherwise valid authorized metadata/checksums. Expired permissions or unrelated checksum failures alone are not evidence of byte enforcement. No out-of-plan body may become an accepted successful stored part; transport interruption/uncertain partial storage keeps existing reconciliation responsibility.

If evidence is absent, unsupported, unknown or no longer matches the running configuration, fail closed with a safe `503` before a new upload reservation or S3 initialization. A0 may already have created a draft; it remains a draft. For an existing session, preserve its identities/state and issue no new part URL or initialization call until qualification is restored. No unrestricted direct-upload fallback, upload gateway or alternative architecture is introduced here.

This gate does not prevent read-only idempotency results, storage inspection, existing cleanup/reconciliation or completion of already uploaded parts once E/K conclusively verify the required sizes. It prevents new transfer permissions and initialization, not recovery of an already durable outcome.

### Bind every permission to the admitted part

The qualified mechanism must enforce the exact provider/bucket/key, current S3 UploadId, part number, expected length and expiry. Authenticate and authorize the current upload; require active UPLOADING state and a valid part number before issuance. Keep the existing POST request based on requested part numbers. Each proposed response descriptor adds:

| Field | Meaning |
| --- | --- |
| `partNumber` | The requested number validated against `1..N`. |
| `expectedBytes` | Exact byte count derived by the API from the immutable plan. |
| `url` | Temporary permission for that exact upload/part under verified enforcement. |
| `requiredHeaders` | Qualified headers the browser may set, including required checksum headers; empty when none are needed. |

`expectedBytes` helps the frontend slice the right body; it is not the enforcement boundary. Send an exact-size Blob and let the browser generate its transport length. Do not instruct frontend code to manually set browser-forbidden headers. Qualification must cover actual browser-generated framing/length through the intended endpoint, not just a command-line upload. If that path cannot enforce the bound, direct uploads remain disabled.

Replacement and resume paths call the same B1 rules and retain identical byte allowances. An expired URL is replaced only after rechecking current upload state, authorization, part number and qualification. A size/validation rejection is not automatically an expired permission; classify it using the qualified provider behavior. Do not remint a larger permission or blindly repeat the same invalid body. A corrected part can be retried with the original expected length; a client-reported failure alone does not mark media FAILED or authorize cleanup.

Part permissions spend the original's existing quota hold; URL issuance, renewal and resume never reserve S again. Confirm that the hold remains valid before granting another permission. Missing/uncertain accounting returns safe 503 with no URL; never silently re-create capacity from a replay or release it because a client stopped sending data. Byte enforcement and platform admission are independent requirements.

### Verify actual storage sizes before completion

C skips only stored parts whose observed number/size matches the plan; mismatched or unknown sizes are not reported as verified completed parts. E and K inspect all required part pages and compare actual sizes, expected count/order, ETags and checksums against the retained plan/manifest. Require every exact part length and the summed bytes to equal `S` before issuing a completion call. Client-reported byte counts and UI progress are insufficient.

Known size mismatches use the existing missing/invalid-parts repair gate. Unknown size observations keep COMPLETING and schedule non-destructive reconciliation; they do not establish corrupt media or authorize a completion call. Retain existing admission closure, historical-call proof and fenced reopening rules. A successful completed-object lookup still checks its total size against `S`; this additional safeguard does not replace enforcement during part upload.

### Required byte-enforcement qualification scenarios

These are future tests against the actual IDCloudHost development bucket through the intended browser-facing endpoint. Documentation checks and mocked storage cannot establish qualification.

| Scenario | Required result |
| --- | --- |
| Exact full and final part bodies | Accepted with the expected stored lengths and usable ETags/checksums. |
| Oversized or undersized full/final part body | Rejected under the size restriction with otherwise valid authorization/metadata; no out-of-plan part accepted as successful storage. |
| Single-part file or file size exactly divisible by P | Correct exact sizes; no zero-byte final part or extra part. |
| Non-positive/out-of-range part number or unsupported/overflowing plan | Reject before URL issuance/new reservation; client cannot enlarge the admitted plan. |
| Expired URL renewed, upload resumed or manifest repaired | Same exact byte plan and target checks; no increased allowance. |
| Actual browser Blob upload and supported body encodings | Exact-sized body succeeds; absent/unknown length or alternative framing cannot admit an out-of-plan body. Unsupported encodings are rejected. |
| Qualification missing, failed or configuration changed | New admission/initialization and URL issuance return safe 503 without new upload side effects; existing sessions are preserved. |
| Size rejection versus confirmed permission expiry | Correct error classification; no blind invalid-body retry or larger replacement permission. |
| Stored part size is mismatched or unknown during resume/completion | Never skip it as verified or complete the upload; use guarded repair for known mismatch and pending reconciliation for uncertainty. |
| Completed object size does not match S | Existing final verification rejects it; this check is not counted as proof of earlier part-size enforcement. |
