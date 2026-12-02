# E. Complete, recover, and verify an upload

[Index](README.md) · Previous: [B](b-upload-parts.md) · Next: [F. Dispatch](f-dispatch-job.md) · Recovery: [K3](k-upload-reconciliation.md#k3-reconcile-stale-completion)

**Trigger:** `POST /uploads/{uploadId}/complete` with ordered part numbers, opaque ETags, and part checksums. E1 claims work; E2 chooses recovery or completion; E3 and E4 finish storage work; E5 commits database state.

## E1. Claim completion

```mermaid
flowchart TD
    Request["Completion request"] --> Claim["Authenticate and authorize creator<br/>Guarded UPLOADING to COMPLETING transition"]
    Claim --> Result{"Claim result?"}
    Result -->|Already UPLOADED or processing| Existing["Return existing media ID and status"]
    Result -->|ABORTED, EXPIRED, or FAILED| Reject["Return cannot complete"]
    Result -->|Another attempt active| Pending["Return 202 completion pending"]
    Result -->|Claim acquired| Context["Read key, S3 UploadId,<br/>and completion version<br/>Continue to E2"]
```

**Review concern 1:** The source does not explicitly persist a completion manifest or define how an expired completion claim is reacquired. See the stuck recovery branch in K3.

## E2. Check for an already completed object

```mermaid
flowchart TD
    Read["Read final object attributes"] --> Result{"Storage result?"}
    Result -->|FOUND| Verify{"Size, media metadata,<br/>and provider checksum valid?"}
    Result -->|CONFIRMED_NOT_FOUND| Parts["Continue to E3"]
    Result -->|UNKNOWN| Wait["Keep COMPLETING; schedule reconciliation<br/>Return 202; do not inspect multipart state or delete"]
    Verify -->|VALID| Commit["Continue to E5<br/>Recover prior storage success"]
    Verify -->|INVALID| Delete["Delete positively identified invalid object<br/>Mark upload and media FAILED<br/>Return verification failure"]
    Verify -->|UNKNOWN| WaitVerification["Keep COMPLETING; schedule reconciliation<br/>Return 202; do not delete"]
```

## E3. Discover and validate parts

```mermaid
flowchart TD
    List["Read every ListParts page<br/>using continuation markers"] --> Result{"Multipart lookup result?"}
    Result -->|UNKNOWN| Wait["Keep COMPLETING; reconcile later<br/>Return 202"]
    Result -->|CONFIRMED_NOT_FOUND| Failed["Mark FAILED with storage-state error<br/>Return cannot recover"]
    Result -->|VERIFIED_EXISTS| Validate{"Part count, order,<br/>ETags, and checksums valid?"}
    Validate -->|No| Return["Guarded return to UPLOADING<br/>Report missing or invalid parts"]
    Validate -->|Yes| Complete["Continue to E4"]
```

**Review concern 2:** The `FAILED` branch above reflects the source. A completion finishing between E2's object lookup and E3's multipart lookup can make both lookups report absence at different times. A final-object recheck and treatment of in-flight completion are not yet shown.

## E4. Complete the multipart upload in storage

```mermaid
flowchart TD
    Complete["Call CompleteMultipartUpload"] --> Parse["Parse response body<br/>Do not trust HTTP status alone"]
    Parse --> Read["Read final object attributes"]
    Read --> Result{"Lookup and verification?"}
    Result -->|FOUND and VALID| Commit["Verify size, metadata, and checksum<br/>Continue to E5"]
    Result -->|FOUND and INVALID| Delete["Delete positively identified invalid object<br/>Mark upload and media FAILED<br/>Return verification failure"]
    Result -->|CONFIRMED_NOT_FOUND| Inspect["Inspect exact multipart UploadId<br/>Preserve for reconciliation for any result"]
    Inspect --> Wait["Keep COMPLETING; schedule reconciliation<br/>Return 202"]
    Result -->|Lookup or verification UNKNOWN| Unknown["Keep COMPLETING; schedule reconciliation<br/>Return 202; do not inspect or delete"]
```

## E5. Commit upload, job, and outbox together

```mermaid
flowchart TD
    Transaction["One transaction: upload UPLOADED,<br/>media QUEUED, job once, outbox event once"] --> Result{"Database commit succeeds?"}
    Result -->|Yes| Queued["Return 202 media QUEUED<br/>F dispatches the outbox event"]
    Result -->|No or uncertain outcome| Recover["Keep object safe in storage<br/>Return 503 retry completion<br/>Reconciliation recovers committed state idempotently"]
```

The source describes the session remaining `COMPLETING` when the transaction fails after storage success. When a response is lost, recovery must account for the possibility that the commit succeeded.
