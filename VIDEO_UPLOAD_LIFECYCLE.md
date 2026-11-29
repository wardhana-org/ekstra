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

    Note over C,S: A. Initialize upload

    C->>A: POST /platforms/{platformId}/uploads
    Note right of C: Filename, size, type,<br/>fingerprint, checksum,<br/>idempotency key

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
            A->>A: Generate deterministic private object key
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
                D-->>A: Internal upload ID and initialization lease
                Note over A,D: The same idempotency key may retry<br/>INITIALIZING_RETRYABLE sessions

                A->>S: CreateMultipartUpload
                Note right of A: Object key and<br/>checksum algorithm

                alt S3 initialization fails transiently
                    S-->>A: Initialization error
                    A->>D: Mark INITIALIZING_RETRYABLE<br/>and release initialization lease
                    A-->>C: Retry with the same idempotency key
                else S3 initialization fails permanently
                    S-->>A: Non-retryable initialization error
                    A->>D: Mark initialization FAILED
                    A-->>C: Terminal initialization failure
                else S3 upload created
                    S-->>A: Exact S3 UploadId

                    A->>D: Save exact UploadId and mark UPLOADING

                    alt Database update succeeds
                        D-->>A: Session UPLOADING
                        A-->>C: Upload ID, part size, expiry
                    else Database update fails
                        D-->>A: Save failed
                        A->>S: Best-effort abort exact UploadId

                        alt Exact multipart upload aborted
                            S-->>A: Abort confirmed
                            A->>D: Best-effort mark INITIALIZING_RETRYABLE
                        else Abort fails or response is unknown
                            S-->>A: Cleanup unresolved
                            Note over A,S: Never associate an UploadId<br/>using object key alone
                            A->>D: Best-effort mark cleanup pending
                        end

                        A-->>C: Retry with the same idempotency key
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
                C->>S: PUT part with part checksum

                alt Part accepted
                    S-->>C: ETag and checksum
                    Note over C: Store part number,<br/>ETag and checksum locally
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
        Note right of C: Filename, size,<br/>modified time, fingerprint

        A->>D: Load stored fingerprint and session
        D-->>A: Fingerprint, key, UploadId, part size
        A->>A: Compare selected file with original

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
                C->>S: PUT missing part with checksum
                S-->>C: ETag and checksum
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

            alt Abort request succeeds
                S-->>A: Abort accepted
                A->>S: Verify multipart session is absent

                alt Multipart session is absent
                    S-->>A: Cleanup verified
                    A->>D: Mark ABORTED<br/>and cleanup_pending = false
                    A-->>C: Upload cancelled
                else In-flight parts or session remain
                    S-->>A: Cleanup still required
                    A->>D: Keep CANCEL_PENDING<br/>and cleanup_pending = true
                    A-->>C: Cancellation accepted
                end
            else Abort fails or response is unknown
                S-->>A: Cleanup unresolved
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
                A->>S: Verify multipart session is absent

                alt Cleanup verified
                    S-->>A: Multipart session absent
                    A->>D: Mark EXPIRED<br/>and cleanup_pending = false
                else Cleanup incomplete
                    S-->>A: Multipart session may remain
                    A->>D: Keep EXPIRE_PENDING<br/>and cleanup_pending = true
                end
            else State changed concurrently
                D-->>A: Skip candidate
            end
        end
    end

    Note over C,S: E. Complete, recover, and verify upload

    C->>A: POST /uploads/{uploadId}/complete
    Note right of C: Ordered part numbers,<br/>ETags and full checksum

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

        alt Verified final object already exists
            S-->>A: Size, type and checksum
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
        else Final object does not exist
            S-->>A: Object not found

            loop Until every ListParts page is read
                A->>S: ListParts with continuation marker
                S-->>A: Part page and next marker
            end

            A->>A: Validate part count, order,<br/>ETags and checksums

            alt Parts missing or invalid
                A->>D: Guarded return to UPLOADING
                A-->>C: Missing or invalid parts
            else Parts valid
                A->>S: CompleteMultipartUpload
                S-->>A: Completion response

                Note over A: Parse response body<br/>do not trust HTTP status alone

                A->>S: Read final object attributes
                S-->>A: Existence, size, type and checksum

                alt Final object exists and verifies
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
                else Final object exists but fails verification
                    A->>S: Delete invalid final object
                    A->>D: Mark upload and media FAILED
                    A-->>C: Upload verification failed
                else Completion result is ambiguous
                    A->>D: Keep COMPLETING and flag reconciliation
                    A-->>C: 202 Completion pending
                end
            end
        end
    end

    Note over D,Q: F. Dispatch processing job through transactional outbox

    loop Each publishable outbox event
        O->>D: Claim event with dispatcher lease
        D-->>O: Event ID, job ID and payload

        O->>Q: Publish persistent processing message
        Note right of O: Durable queue,<br/>stable event and job IDs

        alt RabbitMQ confirms publication
            Q-->>O: Publisher confirm

            O->>D: Mark event PUBLISHED

            alt Dispatcher crashes before marking published
                Note over O,D: Event may be published again<br/>consumer must be idempotent
            else Published state saved
                D-->>O: Event PUBLISHED
            end
        else NACK, timeout, or unroutable message
            Q-->>O: Publication not confirmed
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

        W->>D: Progress = INSPECTING
        W->>S: Read private original video
        S-->>W: Source video stream

        W->>W: Inspect source with ffprobe
        Note right of W: Container, codecs, duration,<br/>dimensions, frame rate and audio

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

            loop Periodically during long processing
                W->>D: Renew lease and write coarse progress

                alt Lease renewal accepted
                    D-->>W: Lease extended
                else Attempt is stale
                    D-->>W: Renewal rejected
                    Note over W: Stop processing<br/>do not commit output
                end
            end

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
            S-->>W: Playlists, segments, poster,<br/>thumbnails and metadata

            W->>W: Validate HLS manifests and references

            alt All required outputs verify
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
            else Processing or storage failure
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

    A->>D: Find stale INITIALIZING<br/>and INITIALIZING_RETRYABLE sessions
    D-->>A: Initialization candidates

    loop Each stale initialization
        alt Database stores an exact UploadId
            A->>S: Inspect exact UploadId

            alt Exact multipart upload exists
                S-->>A: Exact UploadId is active
                A->>D: Recover session and mark UPLOADING
            else Exact multipart upload is absent
                S-->>A: UploadId not found
                A->>D: Mark INITIALIZING_RETRYABLE
            end
        else Database has no UploadId
            A->>S: List multipart sessions for object key
            S-->>A: Zero, one, or multiple UploadIds

            alt No multipart sessions exist
                A->>D: Mark INITIALIZING_RETRYABLE
            else Unassociated multipart sessions exist
                Note over A,S: Never choose one and associate it<br/>using the object key alone

                loop Each unassociated UploadId
                    A->>S: Abort exact orphaned UploadId
                    S-->>A: Abort result
                end

                A->>D: Mark INITIALIZING_RETRYABLE<br/>and record orphan cleanup result
            end
        end
    end

    A->>D: Find stale COMPLETING sessions
    D-->>A: Completion candidates

    loop Each stale completion
        A->>S: Read final object attributes

        alt Valid final object exists
            S-->>A: Verified object
            A->>D: Recover UPLOADED, job and outbox
        else Final object absent and multipart exists
            S-->>A: Multipart session available
            A->>D: Return to recoverable completion state
        else Final object absent and multipart unavailable
            S-->>A: No recoverable S3 state
            A->>D: Mark FAILED for investigation
        else Final object invalid
            S-->>A: Verification mismatch
            A->>S: Delete invalid object
            A->>D: Mark FAILED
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
        S-->>A: Cleanup result
        A->>D: Record cleanup result
    end

    A->>D: Find sessions with cleanup_pending
    Note right of D: CANCEL_PENDING or<br/>EXPIRE_PENDING
    D-->>A: Unfinished S3 cleanup operations

    loop Each cleanup-pending session
        A->>S: Abort exact UploadId
        S-->>A: Abort result
        A->>S: Verify multipart session is absent

        alt Multipart session is absent
            S-->>A: Cleanup verified
            A->>D: Clear cleanup_pending and<br/>mark ABORTED or EXPIRED
        else In-flight parts or session remain
            S-->>A: Additional cleanup required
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
