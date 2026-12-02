# Creator Video Upload Lifecycle

> **Status:** Proposed architecture. This describes the intended end-to-end
> lifecycle and is not implemented yet.

The creator uploads the original video through the web-based Creator Studio.
The browser sends video parts directly to private S3-compatible storage while
the backend owns authorization, upload state, processing jobs, and recovery.

```mermaid
sequenceDiagram
    participant C as Creator Browser
    participant A as Backend API
    participant D as PostgreSQL
    participant S as S3 Storage
    participant O as Outbox Dispatcher
    participant Q as RabbitMQ
    participant W as FFmpeg Worker

    Note over A,S: Storage lookups return FOUND or VERIFIED_EXISTS,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN<br/>UNKNOWN never proves absence or authorizes deletion

    Note over C,S: A. Initialize upload

    C->>A: POST /platforms/{platformId}/uploads
    Note right of C: Filename, size, type,<br/>resume fingerprint inputs,<br/>idempotency key

    A->>A: Authenticate creator session
    A->>D: Load platform ownership and permissions
    D-->>A: Owner or permitted operator

    alt Authentication or authorization fails
        A-->>C: 401 or 403
    else Creator authorized
        A->>A: Validate file type, size, and quota

        alt Invalid file or quota exceeded
            A-->>C: 413 or 422
        else Request valid
            A->>A: Hash initialization request
            A->>D: Reserve or load initialization
            Note right of D: Unique platform ID<br/>+ idempotency key<br/>+ request hash

            alt Same key used for different request
                D-->>A: Conflicting request hash
                A-->>C: 409 Idempotency conflict
            else Existing usable or completed session
                D-->>A: Existing upload and current state
                A-->>C: Existing session or terminal result
            else Existing initialization lease is active
                D-->>A: Initialization already in progress
                A-->>C: 202 Initialization pending
            else New or retryable initialization claimed
                D-->>A: Media ID, upload ID,<br/>and initialization lease
                A->>A: Generate unique initialization attempt ID
                A->>A: Build attempt-specific private object key
                Note right of A: originals/{platformId}/{mediaId}/<br/>{initializationAttemptId}/source
                A->>D: Record attempt ID and object key under lease
                D-->>A: Initialization attempt reserved
                Note over A,D: A retry uses the same idempotency key<br/>but creates a new attempt ID and object key

                A->>S: CreateMultipartUpload
                Note right of A: Attempt-specific object key<br/>and configured checksum algorithm

                alt S3 initialization fails or outcome is unknown
                    S-->>A: Retryable or ambiguous result
                    A->>D: Preserve attempt for reconciliation<br/>mark INITIALIZING_RETRYABLE<br/>and release initialization lease
                    A-->>C: Retry with the same idempotency key
                else S3 initialization fails permanently
                    S-->>A: Non-retryable initialization error
                    A->>D: Mark initialization FAILED
                    A-->>C: Terminal initialization failure
                else S3 upload created
                    S-->>A: Exact S3 UploadId

                    A->>D: Save exact attempt ID, object key,<br/>UploadId and mark UPLOADING

                    alt Database acknowledges update
                        D-->>A: Session UPLOADING
                        A-->>C: Upload ID, part size, expiry
                    else Database response is absent or ambiguous
                        D-->>A: Commit outcome unknown
                        A->>D: Reread reservation by upload ID<br/>and initialization attempt ID

                        alt PostgreSQL stores the exact UploadId
                            D-->>A: Session UPLOADING
                            A-->>C: Upload ID, part size, expiry
                        else PostgreSQL confirms UploadId was not recorded
                            D-->>A: Attempt has no UploadId
                            A->>S: Abort this exact UploadId

                            alt Abort is definitively confirmed
                                S-->>A: Multipart upload absent
                                A->>D: Mark INITIALIZING_RETRYABLE<br/>and release lease
                            else Abort outcome is unknown
                                S-->>A: Cleanup unresolved
                                A->>D: Mark INITIALIZING_RETRYABLE<br/>with cleanup pending
                            end

                            A-->>C: Retry with the same idempotency key
                        else PostgreSQL reread is unavailable
                            D-->>A: Reservation state unknown
                            Note over A,S: Preserve the S3 upload<br/>Do not abort or guess
                            A->>D: Best-effort flag for reconciliation
                            A-->>C: 202 Initialization pending
                        end
                    end
                end
            end
        end
    end

    Note over C,S: B. Request signed URLs and upload parts

    loop Each batch of required parts
        C->>A: POST /uploads/{uploadId}/parts/urls
        Note right of C: Requested part numbers

        A->>A: Authenticate creator
        A->>D: Load and authorize upload session
        D-->>A: Session state and ownership

        alt Session unauthorized
            A-->>C: 403 Forbidden
        else Session expired, aborted, or failed
            A-->>C: Upload session unavailable
        else Session not UPLOADING
            A-->>C: Current upload state
        else Session active
            A->>A: Validate requested part range
            A-->>C: Short-lived signed PUT URLs

            loop Each part, possibly in parallel
                C->>S: PUT part with provider-supported checksum

                alt Part accepted
                    S-->>C: ETag and checksum result
                    Note over C: Store part number, opaque ETag,<br/>and checksum locally
                else Signed URL expired
                    S-->>C: 403 Expired signature
                    C->>A: Request replacement URL
                    A-->>C: New signed URL
                else Transient upload failure
                    S-->>C: Upload error
                    Note over C: Retry part with backoff
                end
            end

            Note over C: Calculate and display<br/>browser-side upload progress
        end
    end

    Note over C,S: C. Resume interrupted upload — independent optional path

    opt Browser closed or connection interrupted
        Note over D: Session remains UPLOADING

        C->>A: GET /uploads/incomplete
        A->>A: Authenticate creator
        A->>D: Find creator's resumable sessions
        D-->>A: Incomplete upload sessions
        A-->>C: Resume options

        Note over C: Creator selects original file again

        C->>A: POST /uploads/{uploadId}/resume
        Note right of C: Size, lastModified and sampled SHA-256<br/>from beginning, middle and end<br/>Filename is informational

        A->>D: Load stored fingerprint and session
        D-->>A: Fingerprint, key, UploadId, part size
        A->>A: Compare resume fingerprint<br/>with the stored fingerprint
        Note over A: Fingerprint prevents accidental mismatch<br/>It is not an integrity guarantee

        alt Selected file does not match
            A-->>C: 409 File does not match upload
        else Selected file matches
            loop Until every ListParts page is read
                A->>S: ListParts with continuation marker
                S-->>A: Part page and next marker
            end

            A->>A: Build completed and missing part lists
            A-->>C: Part size, completed parts, missing parts

            Note over C: Browser skips completed parts

            C->>A: Request URLs for missing parts
            A->>D: Confirm session still UPLOADING
            D-->>A: Session active
            A-->>C: New signed URLs

            loop Each missing part
                C->>S: PUT missing part with<br/>provider-supported checksum
                S-->>C: Opaque ETag and checksum result
            end
        end
    end

    Note over C,S: D. Cancel or expire upload — independent terminal paths

    opt Creator requests cancellation
        C->>A: DELETE /uploads/{uploadId}
        A->>A: Authenticate creator
        A->>D: Guarded transition to CANCEL_PENDING
        Note right of D: Set cleanup_pending = true

        alt Transition accepted
            D-->>A: Session reserved for cancellation
            A->>S: Abort exact UploadId
            S-->>A: Abort response
            A->>S: Inspect exact multipart UploadId

            alt CONFIRMED_NOT_FOUND
                S-->>A: Multipart upload definitively absent
                A->>D: Mark ABORTED<br/>and cleanup_pending = false
                A-->>C: Upload cancelled
            else VERIFIED_EXISTS
                S-->>A: Multipart upload still exists
                A->>D: Keep CANCEL_PENDING<br/>and cleanup_pending = true
                A-->>C: Cancellation accepted
            else UNKNOWN
                S-->>A: Storage result is inconclusive
                Note over A,S: Do not infer absence or delete<br/>from an unknown result
                A->>D: Keep CANCEL_PENDING<br/>and cleanup_pending = true
                A-->>C: Cancellation accepted
            end
        else Session is COMPLETING or UPLOADED
            D-->>A: Cancellation rejected
            A-->>C: 409 Upload can no longer be cancelled
        else Session already terminal
            D-->>A: Existing terminal state
            A-->>C: Return existing result
        end

        Note over C: Cancelled flow ends here
    end

    opt Scheduled upload expiration
        A->>D: Find expired UPLOADING sessions
        D-->>A: Expiration candidates

        loop Each expiration candidate
            A->>D: Guarded transition to EXPIRE_PENDING
            Note right of D: Set cleanup_pending = true

            alt Transition accepted
                D-->>A: Session reserved for expiration
                A->>S: Abort exact UploadId
                S-->>A: Abort result
                A->>S: Inspect exact multipart UploadId

                alt CONFIRMED_NOT_FOUND
                    S-->>A: Multipart upload definitively absent
                    A->>D: Mark EXPIRED<br/>and cleanup_pending = false
                else VERIFIED_EXISTS
                    S-->>A: Multipart upload still exists
                    A->>D: Keep EXPIRE_PENDING<br/>and cleanup_pending = true
                else UNKNOWN
                    S-->>A: Storage result is inconclusive
                    A->>D: Keep EXPIRE_PENDING<br/>and cleanup_pending = true
                end
            else State changed concurrently
                D-->>A: Skip candidate
            end
        end
    end

    Note over C,S: E. Complete, recover, and verify upload

    C->>A: POST /uploads/{uploadId}/complete
    Note right of C: Ordered part numbers,<br/>opaque ETags and part checksums

    A->>A: Authenticate creator
    A->>D: Authorize and claim completion attempt
    Note right of D: Guarded UPLOADING<br/>to COMPLETING transition

    D-->>A: State, object key, UploadId,<br/>completion version

    alt Upload already UPLOADED or processing
        A-->>C: Existing media ID and status
    else Upload ABORTED, EXPIRED, or FAILED
        A-->>C: Upload cannot be completed
    else Another completion attempt is active
        A-->>C: 202 Completion pending
    else Completion claim acquired
        A->>S: Read final object attributes
        S-->>A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN

        alt FOUND
            A->>A: Verify size, media metadata,<br/>and provider checksum

            alt Verification is VALID
                Note over A,S: Previous S3 completion succeeded<br/>but database update did not
                A->>D: Recover upload, job, and outbox transaction
                Note right of D: Upload = UPLOADED<br/>Media = QUEUED<br/>Job created once<br/>Outbox event created once

                alt Recovery transaction succeeds
                    D-->>A: Recovery committed
                    A-->>C: 202 Media QUEUED
                else Recovery transaction fails
                    D-->>A: Commit failed
                    Note over A,D: Object remains safe in S3<br/>reconciliation will retry
                    A-->>C: 503 Retry completion request
                end
            else Verification is INVALID
                A->>S: Delete positively identified invalid object
                A->>D: Mark upload and media FAILED
                A-->>C: Upload verification failed
            else Verification is UNKNOWN
                A->>D: Keep COMPLETING and schedule reconciliation
                Note over A,S: Do not delete when verification<br/>is inconclusive
                A-->>C: 202 Completion pending
            end
        else CONFIRMED_NOT_FOUND
            Note over A,S: Only a definitive absence permits<br/>inspection of the multipart upload

            loop Until every ListParts page is read
                A->>S: ListParts with continuation marker
                S-->>A: VERIFIED_EXISTS page,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN
            end

            alt Multipart lookup is UNKNOWN
                A->>D: Keep COMPLETING and schedule reconciliation
                A-->>C: 202 Completion pending
            else Multipart upload is CONFIRMED_NOT_FOUND
                A->>D: Mark FAILED with storage-state error
                A-->>C: Upload state could not be recovered
            else Multipart upload is VERIFIED_EXISTS
                A->>A: Validate part count, order,<br/>opaque ETags and checksums

                alt Parts missing or invalid
                    A->>D: Guarded return to UPLOADING
                    A-->>C: Missing or invalid parts
                else Parts valid
                    A->>S: CompleteMultipartUpload
                    S-->>A: Completion response

                    Note over A: Parse response body<br/>do not trust HTTP status alone

                    A->>S: Read final object attributes
                    S-->>A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN

                    alt FOUND and verification is VALID
                        A->>A: Verify size, media metadata,<br/>and provider checksum
                        A->>D: Commit upload, job, and outbox
                        Note right of D: Upload = UPLOADED<br/>Media = QUEUED<br/>Unique job ID<br/>Unique outbox event

                        alt Transaction succeeds
                            D-->>A: Transaction committed
                            A-->>C: 202 Media QUEUED
                        else Transaction fails after S3 success
                            D-->>A: Commit failed
                            Note over A,D: Session remains COMPLETING<br/>object recovered on retry
                            A-->>C: 503 Retry completion request
                        end
                    else FOUND and verification is INVALID
                        A->>S: Delete positively identified invalid object
                        A->>D: Mark upload and media FAILED
                        A-->>C: Upload verification failed
                    else CONFIRMED_NOT_FOUND
                        A->>S: Inspect exact multipart UploadId
                        S-->>A: VERIFIED_EXISTS,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN
                        A->>D: Keep COMPLETING and schedule reconciliation
                        A-->>C: 202 Completion pending
                    else Lookup or verification is UNKNOWN
                        A->>D: Keep COMPLETING and schedule reconciliation
                        Note over A,S: Do not inspect or delete<br/>after an unknown result
                        A-->>C: 202 Completion pending
                    end
                end
            end
        else UNKNOWN
            A->>D: Keep COMPLETING and schedule reconciliation
            Note over A,S: Do not inspect multipart state<br/>or delete any object
            A-->>C: 202 Completion pending
        end
    end

    Note over D,Q: F. Dispatch processing job through transactional outbox

    loop Each due publishable outbox event
        O->>D: Claim event with dispatcher lease<br/>where available_at is at or before database time
        D-->>O: Event ID, job ID and payload

        O->>Q: Publish persistent message with mandatory routing
        Note over O,Q: Durable exchange and queue<br/>Explicit routing key and binding<br/>Stable event ID and job ID

        alt Positive publisher confirm and no mandatory return
            Q-->>O: ACK and routing outcome accepted

            O->>D: Mark event PUBLISHED

            alt Dispatcher crashes before marking published
                Note over O,D: Event may be published again<br/>consumer must be idempotent
            else Published state saved
                D-->>O: Event PUBLISHED
            end
        else Mandatory return reports unroutable message
            Q-->>O: Returned message
            O->>D: Release lease and schedule retry
        else Publisher sends NACK
            Q-->>O: Publication rejected
            O->>D: Release lease and schedule retry
        else Confirm timeout or connection loss
            Q-->>O: Publication outcome unknown
            O->>D: Release lease and schedule retry
        end
    end

    Note over Q,W: G. Deliver and claim processing job

    Q->>W: Deliver processing message
    Note right of Q: Delivery remains unacknowledged<br/>until a durable outcome

    Note over Q,W: Manual acknowledgement policy<br/>Prefetch equals worker concurrency<br/>Consumer timeout exceeds measured maximum duration<br/>Unexpected redelivery is controlled by fencing

    W->>D: Atomically claim job and create attempt
    Note right of D: Increment attempt count once<br/>only when claim succeeds
    D-->>W: Job state, attempt ID,<br/>lease version and lease result

    alt Job already READY or permanently FAILED
        W->>Q: ACK duplicate delivery
    else Another worker owns a valid lease
        W->>Q: ACK duplicate delivery
        Note over W,D: Active worker continues<br/>stale-lease recovery handles abandonment
    else Job claim acquired
        Note right of D: Attempt ID<br/>Lease version<br/>Lease owner<br/>Lease expiry<br/>Attempt count
        Note over W,Q: Processing durations are measured<br/>before final timeout values are chosen

        par Independent lease-renewal routine
            W->>W: Start renewal immediately after claim
            Note right of W: Renew at a configured fraction<br/>of the lease duration

            loop Until the processing attempt ends
                W->>D: Renew using job ID, attempt ID,<br/>and lease version

                alt Renewal accepted
                    D-->>W: Lease extended
                else Transient failure and retry budget remains
                    D-->>W: Renewal outcome inconclusive
                    W->>W: Retry renewal with bounded backoff
                else Ownership cannot be reconfirmed after retries
                    D-->>W: Renewal rejected or unavailable
                    W->>W: Cancel processing context
                    Note over W: Stop FFmpeg and S3 output operations<br/>Do not commit terminal state or schedule retry
                end
            end
            W->>W: Stop renewal when attempt context ends
        and Fenced processing attempt
            Note over W,D: Every progress and terminal write<br/>requires the current attempt ID and lease version
            W->>D: Progress = INSPECTING
            W->>S: Read private original video
            S-->>W: Source video stream
            W->>W: Calculate canonical SHA-256 while reading
            W->>D: Save canonical checksum using lease version

            W->>W: Inspect source with ffprobe
            Note right of W: Integrity hashing is separate from ffprobe<br/>Container, codecs, duration,<br/>dimensions, frame rate and audio

            alt Source corrupt, unsupported, or over limits
                W->>D: Conditionally mark FAILED
                Note right of D: Require current attempt ID<br/>and lease version

                alt Worker still owns lease
                    D-->>W: Permanent failure committed
                    W->>Q: ACK permanent failure
                else Worker lease is stale
                    D-->>W: Update rejected
                    W->>Q: ACK stale attempt
                end
            else Source accepted
                W->>D: Save source metadata using lease version
                D-->>W: Source metadata stored

                Note over W,S: H. Transcode and generate attempt-specific outputs

                W->>D: Progress = TRANSCODING
                W->>W: Select output renditions
                W->>W: Transcode video and audio
                W->>W: Generate HLS master playlist
                W->>W: Generate rendition playlists
                W->>W: Generate poster and thumbnails

                W->>D: Progress = UPLOADING_OUTPUTS

                loop Each required rendition or artifact
                    W->>S: PUT media/{mediaId}/attempts/{attemptId}/...

                    alt Artifact stored
                        S-->>W: Upload successful
                    else Storage failure
                        S-->>W: Upload error
                        Note over W: Required output incomplete
                    end
                end

                W->>D: Progress = VERIFYING_OUTPUTS
                W->>S: Verify attempt output inventory
                S-->>W: FOUND inventory,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN

                W->>W: Validate HLS manifests and references

                alt Inventory FOUND and all required outputs verify
                    W->>D: Progress = FINALIZING

                    W->>D: Commit active version and READY
                    Note right of D: Require current attempt ID<br/>and lease version<br/>Save attempt prefix<br/>and output metadata

                    alt Current attempt owns lease
                        D-->>W: READY committed
                        W->>Q: ACK completed job
                    else Attempt lost lease
                        D-->>W: READY rejected by fencing
                        W->>S: Leave stale attempt for cleanup
                        W->>Q: ACK stale delivery
                    end
                else Output absent, invalid, or lookup UNKNOWN
                    W->>D: Resolve failure using attempt ID<br/>and lease version
                    Note right of D: Attempt counter is not<br/>incremented while scheduling retry

                    alt Worker no longer owns lease
                        D-->>W: Failure update rejected by fencing
                        Note over W: Stop without changing job state<br/>or scheduling a retry
                        W->>S: Leave stale attempt for cleanup
                        W->>Q: ACK stale delivery
                    else Current attempt and retries remain
                        D-->>W: Commit RETRYING, next-attempt time<br/>and retry outbox event atomically
                        W->>Q: ACK original delivery
                        Note over O,Q: Dispatcher publishes retry later<br/>Next claim increments attempt count
                    else Current attempt and retry limit exhausted
                        D-->>W: Commit FAILED using current fencing values
                        W->>Q: Reject without requeue
                        Note over Q: RabbitMQ routes message<br/>to dead-letter queue
                    else Database transaction fails
                        D-->>W: Failure outcome is not durable
                        W->>Q: Do not ACK and allow redelivery
                    end
                end
            end
        end
    end

    Note over C,W: I. Creator status polling runs independently during dispatch and processing

    loop While media is not READY or FAILED
        C->>A: GET /media/{mediaId}/status
        A->>A: Authenticate creator
        A->>D: Read media and processing state
        D-->>A: State, milestone and safe progress
        A-->>C: QUEUED, PROCESSING,<br/>RETRYING, READY or FAILED
    end

    alt Processing completed
        A-->>C: READY with poster and video metadata
    else Processing failed
        A-->>C: FAILED with creator-safe error code
    end

    Note over C,D: J. Creator reviews and publishes content

    opt Creator requests publication
        C->>A: POST /content/{contentId}/publish
        A->>A: Authenticate creator
        A->>D: Load platform permission and content state
        D-->>A: Ownership, role, media and access rules

        alt Creator lacks publishing permission
            A-->>C: 403 Forbidden
        else Media is not READY
            A-->>C: 409 Media is not ready
        else Content metadata or access rules invalid
            A-->>C: 422 Publication requirements not met
        else Publication valid
            A->>D: Guarded transition DRAFT to PUBLISHED
            D-->>A: Content PUBLISHED
            A-->>C: Content published
        end
    end

    Note over A,S: K. Scheduled upload reconciliation — independent workflow

    A->>D: Find initialization reservations<br/>whose leases have expired
    D-->>A: Expired initialization attempts only
    Note over A,D: Active initialization leases<br/>are never cleanup candidates

    loop Each expired initialization attempt
        alt Database stores an exact UploadId
            A->>S: Inspect exact UploadId
            S-->>A: VERIFIED_EXISTS,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN

            alt VERIFIED_EXISTS
                A->>D: Recover session and mark UPLOADING
            else CONFIRMED_NOT_FOUND
                A->>D: Mark INITIALIZING_RETRYABLE
            else UNKNOWN
                Note over A,S: Preserve the recoverable state<br/>and do not abort
                A->>D: Retain for reconciliation retry
            end
        else Database has no UploadId
            A->>S: List multipart sessions for the<br/>attempt-specific object key
            S-->>A: VERIFIED_EXISTS list,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN

            alt CONFIRMED_NOT_FOUND
                A->>D: Mark INITIALIZING_RETRYABLE
            else UNKNOWN
                Note over A,S: Do not infer absence<br/>or delete anything
                A->>D: Retain for reconciliation retry
            else VERIFIED_EXISTS with orphan UploadIds
                Note over A,S: Never choose one and associate it<br/>using the object key alone

                loop Each unassociated UploadId
                    A->>S: Abort exact orphaned UploadId
                    S-->>A: Abort response
                    A->>S: Inspect that exact UploadId
                    S-->>A: CONFIRMED_NOT_FOUND,<br/>VERIFIED_EXISTS, or UNKNOWN
                end

                A->>D: Mark INITIALIZING_RETRYABLE<br/>and retain cleanup pending as needed
            end
        end
    end

    A->>D: Find stale COMPLETING sessions
    D-->>A: Completion candidates

    loop Each stale completion
        A->>S: Read final object attributes
        S-->>A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN

        alt FOUND
            A->>A: Verify size, media metadata,<br/>and provider checksum

            alt Verification is VALID
                A->>D: Recover UPLOADED, job and outbox
            else Verification is INVALID
                A->>S: Delete positively identified invalid object
                S-->>A: Deletion response
                A->>D: Mark FAILED<br/>and retain cleanup pending as needed
            else Verification is UNKNOWN
                A->>D: Keep COMPLETING and retry reconciliation
            end
        else CONFIRMED_NOT_FOUND
            A->>S: Inspect exact multipart UploadId
            S-->>A: VERIFIED_EXISTS,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN

            alt VERIFIED_EXISTS
                A->>D: Keep recoverable completion state
            else CONFIRMED_NOT_FOUND
                A->>D: Mark FAILED for investigation
            else UNKNOWN
                A->>D: Keep COMPLETING and retry reconciliation
            end
        else UNKNOWN
            Note over A,S: Do not inspect multipart state<br/>or delete any object
            A->>D: Keep COMPLETING and retry reconciliation
        end
    end

    Note over A,S: L. Scheduled processing recovery and cleanup — independent workflow

    A->>D: Find expired processing leases
    D-->>A: Stale processing attempts

    loop Each stale processing attempt
        A->>D: Fence expired attempt and create retry transaction
        Note right of D: Require expired lease version<br/>Mark RETRYING<br/>Do not increment attempt count<br/>Create retry outbox event
    end

    A->>D: Find abandoned attempt prefixes
    D-->>A: Non-active attempt IDs

    loop Each abandoned attempt
        A->>S: Delete attempt-specific objects
        S-->>A: Deletion response
        A->>S: Inspect exact attempt prefix
        S-->>A: CONFIRMED_NOT_FOUND,<br/>VERIFIED_EXISTS, or UNKNOWN

        alt CONFIRMED_NOT_FOUND
            A->>D: Record cleanup complete
        else VERIFIED_EXISTS or UNKNOWN
            A->>D: Keep cleanup pending
        end
    end

    A->>D: Find sessions with cleanup_pending
    Note right of D: CANCEL_PENDING or<br/>EXPIRE_PENDING
    D-->>A: Unfinished S3 cleanup operations

    loop Each cleanup-pending session
        A->>S: Abort exact UploadId
        S-->>A: Abort result
        A->>S: Inspect exact multipart UploadId
        S-->>A: CONFIRMED_NOT_FOUND,<br/>VERIFIED_EXISTS, or UNKNOWN

        alt CONFIRMED_NOT_FOUND
            A->>D: Clear cleanup_pending and<br/>mark ABORTED or EXPIRED
        else VERIFIED_EXISTS
            A->>D: Keep cleanup_pending = true
        else UNKNOWN
            Note over A,S: Never treat an unknown result<br/>as proof of deletion
            A->>D: Keep cleanup_pending = true
        end
    end

    S->>S: Lifecycle rule aborts old incomplete multipart uploads
    Note over S: Final safety net for orphaned<br/>multipart uploads

    A->>D: Archive old published outbox events
    A->>D: Report dead-letter jobs for operator review

    Note over A,S: Database state, S3 objects, processing attempts,<br/>outbox events and RabbitMQ messages are reconciled idempotently
```

The lifecycle ends when the creator publishes the processed video and scheduled
recovery has a path for every incomplete state. Member entitlement checks and
HLS playback belong to the separate video-delivery lifecycle.

## Deferred configuration choices

The architecture fixes the checksum responsibilities without prematurely tying
them to one S3-compatible provider. Before implementation, select and document:

- the provider-supported multipart checksum algorithm and capabilities;
- the byte ranges and sample size used by the browser resume fingerprint;
- lease durations and renewal intervals based on measured processing times; and
- RabbitMQ exchange, queue, and routing-key names.

Multipart ETags remain opaque identifiers. The worker-calculated SHA-256 is the
canonical full-object integrity value, while `ffprobe` validates media structure.
