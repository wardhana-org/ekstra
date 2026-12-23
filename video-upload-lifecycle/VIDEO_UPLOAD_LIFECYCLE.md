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

    Note over A,D: Every completion state write requires current completion version and lease owner<br/>Reclaim only expired leases using database time<br/>Database fencing cannot cancel an already-issued storage request
    Note over A,D: Persist manifest per completion version: ordered part numbers, ETags, checksums,<br/>expected size and metadata, provider, bucket, key and exact S3 UploadId<br/>Retry uses saved manifest, missing parts may reopen UPLOADING with a new version
    Note over A,S: Cleanup intents are durable and deduplicated by operation and exact target<br/>ABORT_MULTIPART uses provider, bucket, key and UploadId<br/>DELETE_OBJECT uses provider, bucket, key and object version when applicable<br/>DELETE_ATTEMPT_PREFIX uses provider, bucket, prefix and attempt identity
    Note over A,D: Persist cleanup intent atomically with the associated state change before deletion or abort<br/>If commit outcome is unknown, reread the intent before storage mutation<br/>Lease cleanup work and retain unresolved targets with backoff until confirmed absent
    Note over A,D: Parent: current init ID/version/owner/expiry<br/>History: immutable ID/provider/bucket/key; observed UploadIds
    Note over A,D: Init fence: current ID/version/owner, DB-time valid lease, eligible state<br/>Retry atomically abandons old ID, creates new ID/key, switches parent and advances ownership<br/>Abandonment is irreversible
    Note over A,S: Selection is not ownership; no transaction spans storage calls<br/>History cannot promote/reset parent<br/>Init abort needs durable abandonment and exact-target intent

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
            A->>D: Reserve/load initialization in guarded transaction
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
                D-->>A: Reserved media ID and upload ID,<br/>initialization transaction still open
                A->>A: Generate unique initialization attempt ID
                A->>A: Build attempt-specific private object key
                Note right of A: originals/{platformId}/{mediaId}/<br/>{initializationAttemptId}/source
                A->>D: Commit: abandon old ID, create ID/key,<br/>switch parent, increment version, assign lease
                D-->>A: Committed attempt ID/key, init version, owner and expiry
                Note over A,D: A retry uses the same idempotency key<br/>but creates a new attempt ID and object key
                Note over A,D: Close transactions before replies/storage<br/>Unknown commit: reread; no storage without confirmed claim

                A->>S: CreateMultipartUpload
                Note right of A: Attempt-specific object key<br/>and configured checksum algorithm

                alt S3 initialization fails or outcome is unknown
                    S-->>A: Retryable or ambiguous result
                    A->>D: Preserve attempt; init-fenced INITIALIZING_RETRYABLE and lease release
                    A-->>C: Retry with the same idempotency key
                else S3 initialization fails permanently
                    S-->>A: Non-retryable initialization error
                    A->>D: Init-fenced initialization FAILED
                    A-->>C: Terminal initialization failure
                else S3 upload created
                    S-->>A: Exact S3 UploadId

                    A->>D: Atomically save exact attempt/UploadId and init-fenced UPLOADING

                    alt Database acknowledges update
                        D-->>A: Session UPLOADING
                        A-->>C: Upload ID, part size, expiry
                    else Initialization save rejected by fencing
                        A->>D: Save late UploadId in history<br/>If abandoned, save exact ABORT_MULTIPART intent
                        Note over A,S: No abort of active attempts; no parent reset<br/>Unknown save: reconcile
                        A-->>C: 202 Initialization pending
                    else Database response is absent or ambiguous
                        D-->>A: Commit outcome unknown
                        A->>D: Serialized primary reread: resolve prior save before abandonment

                        alt Exact UploadId saved for current UPLOADING attempt
                            D-->>A: Session UPLOADING
                            A-->>C: Upload ID, part size, expiry
                        else Obsolete attempt or another active owner
                            A->>D: Save history; cleanup only if abandoned<br/>No parent overwrite/active-attempt abort
                            A-->>C: 202 Initialization pending
                        else UploadId absent; init fence permits abandonment
                            D-->>A: Attempt has no UploadId
                            A->>D: Atomically abandon under init fence, set parent retryable,<br/>persist exact ABORT_MULTIPART intent
                            A->>S: Abort this exact UploadId

                            alt Abort is definitively confirmed
                                S-->>A: Multipart upload absent
                                A->>D: Finish confirmed cleanup intent; never reset parent
                            else Abort outcome is unknown
                                S-->>A: Cleanup unresolved
                                A->>D: Retain historical cleanup pending; never reset parent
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
        Note right of D: Set cleanup_pending = true<br/>Persist ABORT_MULTIPART intent in the same transaction

        alt Transition accepted
            D-->>A: Session reserved for cancellation
            A->>S: Abort exact UploadId
            S-->>A: Abort response
            A->>S: Inspect exact multipart UploadId

            alt CONFIRMED_NOT_FOUND
                S-->>A: Multipart upload definitively absent
                A->>D: Mark ABORTED, finish cleanup intent<br/>and cleanup_pending = false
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
            Note right of D: Set cleanup_pending = true<br/>Persist ABORT_MULTIPART intent in the same transaction

            alt Transition accepted
                D-->>A: Session reserved for expiration
                A->>S: Abort exact UploadId
                S-->>A: Abort result
                A->>S: Inspect exact multipart UploadId

                alt CONFIRMED_NOT_FOUND
                    S-->>A: Multipart upload definitively absent
                    A->>D: Mark EXPIRED, finish cleanup intent<br/>and cleanup_pending = false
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
    A->>A: Authenticate creator and validate manifest syntax
    A->>D: Authorize and acquire or reclaim completion lease<br/>Persist submitted manifest and hash before storage calls
    Note right of D: Guard UPLOADING to COMPLETING, or reclaim expired COMPLETING lease<br/>Increment completion version on reclaim, use saved manifest<br/>Record owner, lease expiry and reconciliation deadline
    D-->>A: State, saved manifest, exact storage identity,<br/>completion version, owner and review flag

    alt Upload already UPLOADED or processing
        A-->>C: Existing media ID and status
    else Upload ABORTED, EXPIRED, or FAILED
        A-->>C: Upload cannot be completed
    else Submitted manifest conflicts with active saved manifest
        A-->>C: 409 Completion manifest conflict
    else Another completion attempt is active
        A-->>C: 202 Completion pending
    else Review flag set or reconciliation deadline reached
        A->>D: Keep COMPLETING and durably flag operator review<br/>Stop automatic completion submissions, retain objects
        A-->>C: 202 Completion pending
    else Completion claim acquired
        A->>S: Read final object attributes
        S-->>A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN

        alt FOUND
            A->>A: Verify size, media metadata,<br/>and provider checksum against saved manifest
            alt Verification is VALID
                Note over A,S: Previous S3 completion succeeded<br/>but database update did not
                A->>D: Recover upload, job, and outbox transaction
                Note right of D: Require current completion version and owner<br/>Upload = UPLOADED, media = QUEUED<br/>Unique job and outbox event, clear operator-review flag
                alt Recovery transaction succeeds
                    D-->>A: Recovery committed
                    A-->>C: 202 Media QUEUED
                else Recovery transaction fails
                    D-->>A: Commit failed or response lost
                    Note over A,D: Preserve object and reread database outcome<br/>Reconciliation retries the idempotent transaction
                    A-->>C: 503 Retry completion request
                end
            else Verification is INVALID
                A->>D: Atomically mark upload and media FAILED<br/>and persist exact DELETE_OBJECT cleanup intent
                A->>S: Attempt deletion of positively identified invalid object
                A->>D: Finish intent only if absence confirmed<br/>otherwise retain cleanup pending with backoff
                A-->>C: Upload verification failed
            else Verification is UNKNOWN
                A->>D: Keep COMPLETING and schedule reconciliation
                A-->>C: 202 Completion pending
            end
        else CONFIRMED_NOT_FOUND
            loop Until every ListParts page is read or lookup becomes inconclusive or absent
                A->>S: ListParts with continuation marker
                S-->>A: VERIFIED_EXISTS page,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN
            end
            alt Multipart lookup is UNKNOWN
                A->>D: Keep COMPLETING and schedule reconciliation
                A-->>C: 202 Completion pending
            else Multipart upload is CONFIRMED_NOT_FOUND
                A->>S: Recheck final object after multipart disappearance
                S-->>A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN
                alt Recheck FOUND and verification is VALID
                    A->>A: Verify size, metadata and checksum against saved manifest
                    A->>D: Recover upload, job, and outbox transaction
                    Note right of D: Require current completion version and owner<br/>Upload = UPLOADED, media = QUEUED<br/>Unique job and outbox event, clear operator-review flag
                    alt Recovery transaction succeeds
                        A-->>C: 202 Media QUEUED
                    else Recovery transaction failed or outcome unknown
                        A-->>C: 503 Retry completion request
                    end
                else Recheck FOUND and verification is INVALID
                    A->>D: Atomically mark upload and media FAILED<br/>and persist exact DELETE_OBJECT cleanup intent
                    A->>S: Attempt deletion of positively identified invalid object
                    A->>D: Finish intent only if absence confirmed<br/>otherwise retain cleanup pending with backoff
                    A-->>C: Upload verification failed
                else Recheck absent or lookup or verification UNKNOWN
                    A->>D: Keep COMPLETING and record unresolved completion outcome<br/>An older storage request may still be in flight
                    A-->>C: 202 Completion pending
                end
            else Multipart upload is VERIFIED_EXISTS
                A->>A: Validate part count, order, opaque ETags<br/>and checksums against saved manifest
                alt Parts missing or invalid
                    A->>D: Guarded return to UPLOADING, release claim<br/>Permit replacement manifest only in a new completion version
                    A-->>C: Missing or invalid parts
                else Parts valid
                    A->>D: Persist validated manifest and completion-call intent<br/>Require current owner, version, unexpired lease, deadline not reached and no review flag
                    alt Completion-call guard rejected or database outcome unknown
                        A->>A: Stop without issuing storage completion<br/>Reread ownership and call-intent state
                        A-->>C: 202 Completion pending
                    else Completion-call intent confirmed
                        A->>S: CompleteMultipartUpload using saved manifest and exact UploadId
                        S-->>A: Completion response or ambiguous transport outcome
                        A->>A: Parse response body, do not trust HTTP status alone<br/>Record definitive or ambiguous call outcome
                        A->>S: Read final object attributes
                        S-->>A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN
                        alt FOUND and verification is VALID
                            A->>A: Verify size, metadata and provider checksum
                            A->>D: Commit upload, job, and outbox
                            Note right of D: Require current completion version and owner<br/>Upload = UPLOADED, media = QUEUED<br/>Unique job and outbox event, clear operator-review flag
                            alt Transaction succeeds
                                D-->>A: Transaction committed
                                A-->>C: 202 Media QUEUED
                            else Transaction fails after S3 success
                                D-->>A: Commit failed or response lost
                                A->>A: Preserve object and reread database outcome
                                A-->>C: 503 Retry completion request
                            end
                        else FOUND and verification is INVALID
                            A->>D: Atomically mark upload and media FAILED<br/>and persist exact DELETE_OBJECT cleanup intent
                            A->>S: Attempt deletion of positively identified invalid object
                            A->>D: Finish intent only if absence confirmed<br/>otherwise retain cleanup pending with backoff
                            A-->>C: Upload verification failed
                        else Object absent or lookup or verification UNKNOWN
                            A->>D: Keep COMPLETING and schedule reconciliation<br/>Do not infer failure from disappearance or timeout
                            A-->>C: 202 Completion pending
                        end
                    end
                end
            end
        else UNKNOWN
            A->>D: Keep COMPLETING and schedule reconciliation
            Note over A,S: Do not inspect multipart state<br/>or delete after an unknown object lookup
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

    W->>D: Atomically check due time and shared attempt limit<br/>then claim job and create attempt
    Note right of D: One configured maximum total attempt count across G, H and L<br/>Increment once only on successful claim below the limit
    D-->>W: Job state, attempt ID,<br/>lease version and lease result

    alt Job already READY or permanently FAILED
        W->>Q: ACK duplicate delivery
    else Another worker owns a valid lease
        W->>Q: ACK duplicate delivery
        Note over W,D: Active worker continues<br/>stale-lease recovery handles abandonment
    else Job not due yet
        W->>Q: ACK early duplicate, durable due outbox event remains
    else Attempt limit exhausted before claim
        W->>D: Atomically mark FAILED and persist operator-review outcome<br/>Do not create attempt or retry event
        alt Failure transaction committed
            W->>Q: ACK delivery after durable failure
        else Database transaction failed
            W->>Q: Do not ACK and allow redelivery
        end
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
                    Note right of D: Use the shared maximum total attempt count<br/>Attempt counter is not incremented while scheduling retry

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

    A->>D: Select current INITIALIZING/INITIALIZING_RETRYABLE IDs<br/>with expired/released leases; not ownership
    D-->>A: Candidate upload IDs and expected attempt identities
    Note over A,D: Exclude active leases and UPLOADING/later states<br/>Abandoned history uses L discovery, never parent recovery

    loop Each expired initialization attempt
        A->>D: Claim expected current eligible ID: DB-time expired/released lease<br/>Increment version; assign owner/expiry
        D-->>A: Confirmed claim and exact attempt, or rejected/unknown
        alt Claim rejected or outcome unknown
            A->>A: Skip; reread unknown claims before work
        else Recovery claim confirmed
        alt Database stores an exact UploadId
            A->>S: Inspect exact UploadId
            S-->>A: VERIFIED_EXISTS,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN

            alt VERIFIED_EXISTS
                A->>D: Recover session and mark UPLOADING
                Note over A,D: Init-fenced; rejected/unknown writes require reread
            else CONFIRMED_NOT_FOUND
                A->>D: Mark INITIALIZING_RETRYABLE
            else UNKNOWN
                Note over A,S: Preserve the recoverable state<br/>and do not abort
                A->>D: Retain for reconciliation retry
            end
        else Database has no UploadId
            A->>S: List all multipart pages for the<br/>exact attempt-specific object key
            S-->>A: VERIFIED_EXISTS list,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN

            alt CONFIRMED_NOT_FOUND
                A->>D: Mark INITIALIZING_RETRYABLE
            else UNKNOWN
                Note over A,S: Do not infer absence<br/>or delete anything
                A->>D: Retain for reconciliation retry
            else VERIFIED_EXISTS with orphan UploadIds
                Note over A,S: Never choose one and associate it<br/>using the object key alone
                A->>D: Under init fence recheck UploadId absent; atomically abandon,<br/>set parent retryable and save exact orphan abort intents
                alt Abandonment and cleanup intents confirmed
                loop Each unassociated UploadId
                    A->>D: Claim exact orphan cleanup intent and reconfirm abandoned eligibility
                    A->>S: Abort exact orphaned UploadId
                    S-->>A: Abort response
                    A->>S: Inspect that exact UploadId
                    S-->>A: CONFIRMED_NOT_FOUND,<br/>VERIFIED_EXISTS, or UNKNOWN
                end

                A->>D: Finish/retain intents under cleanup lease; never reset parent
                else Guard rejected or database outcome unknown
                    A->>A: No abort; reread claim, identity and intent
                end
            end
        end
        end
    end
    Note over A,D: K1/K2 parent writes and lease release require init fence<br/>Storage observations alone authorize neither state changes nor aborts

    A->>D: Find stale COMPLETING sessions and review-flagged sessions due for read-only checks
    D-->>A: Completion candidates

    loop Each stale completion
        A->>D: Acquire expired completion lease using database time<br/>Increment version and load saved manifest, call intents and deadline
        alt Another completion owner has a valid lease or claim lost
            A->>A: Skip candidate, do not mutate storage
        else Stored completion manifest is missing
            A->>D: Preserve COMPLETING and flag internal inconsistency for operator review
            Note over A,S: Do not submit completion or delete without verification inputs
        else Recovery claim acquired
            D-->>A: Current owner and version, manifest and exact storage identity
            A->>D: If deadline reached, persist operator-review flag<br/>and stop automatic completion submissions
            A->>S: Read final object attributes
            S-->>A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN
            alt FOUND
                A->>A: Verify size, media metadata and provider checksum against saved manifest
                alt Verification is VALID
                    A->>D: Recover UPLOADED, job and outbox
                    Note right of D: Fenced transaction, unique job and event<br/>Clear review flag only after verified recovery
                else Verification is INVALID
                    A->>D: Atomically mark upload and media FAILED<br/>and persist exact DELETE_OBJECT cleanup intent
                    A->>S: Attempt deletion of positively identified invalid object
                    A->>D: Finish intent only if absence confirmed<br/>otherwise retain cleanup pending with backoff
                else Verification is UNKNOWN
                    A->>D: Keep COMPLETING and schedule non-destructive recheck
                end
            else CONFIRMED_NOT_FOUND and operator-review flag set
                A->>D: Preserve COMPLETING and objects, retain operator review<br/>Schedule only non-destructive storage checks
            else CONFIRMED_NOT_FOUND and automatic recovery permitted
                A->>S: Inspect exact multipart UploadId and read all part pages
                S-->>A: VERIFIED_EXISTS, CONFIRMED_NOT_FOUND, or UNKNOWN
                alt VERIFIED_EXISTS
                    A->>A: Validate stored manifest against uploaded parts
                    alt Parts missing or invalid
                        A->>D: Fenced return to UPLOADING with creator-safe error<br/>Release claim, allow new manifest only in a new version
                    else Stored manifest is valid
                        A->>D: Persist validated manifest and completion-call intent<br/>Require current owner, version, unexpired lease, deadline not reached and no review flag
                        alt Completion-call guard rejected or database outcome unknown
                            A->>A: Stop without issuing completion, reread guarded intent
                        else Completion-call intent confirmed
                            A->>S: CompleteMultipartUpload using saved manifest and exact UploadId
                            S-->>A: Completion response or ambiguous transport outcome
                            A->>A: Parse body and record call outcome, HTTP status alone is insufficient
                            A->>S: Read final object attributes
                            S-->>A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN
                            alt FOUND and verification is VALID
                                A->>A: Verify size, metadata and checksum against saved manifest
                                A->>D: Recover UPLOADED, job and outbox
                            else FOUND and verification is INVALID
                                A->>D: Atomically mark upload and media FAILED<br/>and persist exact DELETE_OBJECT cleanup intent
                                A->>S: Attempt deletion of positively identified invalid object
                                A->>D: Finish intent only if absence confirmed<br/>otherwise retain cleanup pending with backoff
                            else Absent or lookup or verification UNKNOWN
                                A->>D: Keep COMPLETING and schedule non-destructive recheck
                            end
                        end
                    end
                else Multipart upload is CONFIRMED_NOT_FOUND
                    A->>S: Recheck final object after multipart disappearance
                    S-->>A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN
                    alt Recheck FOUND and verification is VALID
                        A->>A: Verify size, metadata and checksum against saved manifest
                        A->>D: Recover UPLOADED, job and outbox
                    else Recheck FOUND and verification is INVALID
                        A->>D: Atomically mark upload and media FAILED<br/>and persist exact DELETE_OBJECT cleanup intent
                        A->>S: Attempt deletion of positively identified invalid object
                        A->>D: Finish intent only if absence confirmed<br/>otherwise retain cleanup pending with backoff
                    else Absent or lookup or verification UNKNOWN
                        A->>D: Preserve COMPLETING and unresolved call intents<br/>Do not fail while an earlier request may be in flight
                    end
                else Multipart lookup is UNKNOWN
                    A->>D: Keep COMPLETING and schedule non-destructive recheck
                end
            else Object lookup is UNKNOWN
                A->>D: Preserve COMPLETING and retry non-destructive object lookup
                Note over A,S: Do not inspect multipart state or delete any object
            end
            Note over A,D: Recovery commits, reopening and review updates are fenced<br/>Failed or uncertain database commits are reread and retried idempotently<br/>Missing manifest is an internal inconsistency: flag review and preserve objects
        end
    end

    Note over A,S: L. Scheduled processing recovery and cleanup — independent workflow

    A->>D: Find expired processing leases
    D-->>A: Stale processing attempts

    loop Each stale processing attempt
        A->>D: Atomically fence expired attempt and check shared attempt limit
        Note right of D: Require expired lease version and database time<br/>Do not increment attempt count during recovery
        alt Retries remain under the shared limit
            A->>D: Fence expired attempt and create retry transaction
            Note right of D: Atomically mark RETRYING and create one due retry outbox event
        else Attempt limit exhausted
            A->>D: Atomically mark FAILED and persist operator-review outcome<br/>Create no retry event or attempt
            Note over A,Q: Recovery owns no broker delivery and cannot reject one<br/>Later duplicate deliveries observe FAILED and are acknowledged
        else Lease changed or recovery transaction failed
            A->>A: Skip or retry recovery, do not schedule uncommitted work
        end
    end

    A->>D: Find abandoned attempt prefixes
    D-->>A: Non-active attempt IDs
    A->>D: Persist deduplicated DELETE_ATTEMPT_PREFIX intents<br/>only for fenced, abandoned, non-active outputs

    loop Each abandoned attempt
        A->>D: Claim prefix cleanup intent and reconfirm fenced abandoned eligibility
        alt Prefix cleanup lease and abandoned eligibility confirmed
            A->>S: Delete attempt-specific objects
            S-->>A: Deletion response
            A->>S: Inspect exact attempt prefix
            S-->>A: CONFIRMED_NOT_FOUND,<br/>VERIFIED_EXISTS, or UNKNOWN

            alt CONFIRMED_NOT_FOUND
                A->>D: Record cleanup complete and finish prefix intent
            else VERIFIED_EXISTS or UNKNOWN
                A->>D: Keep cleanup pending
            end
        else Prefix lease lost or eligibility unknown
            A->>D: Retain intent for reconciliation without deleting
        end
    end

    A->>D: Claim due typed cleanup intents with a cleanup lease
    Note right of D: Includes cancellation, expiration, initialization orphans,<br/>FAILED original deletions and abandoned output prefixes
    D-->>A: Operation, exact target, cleanup identity and lease

    loop Each leased cleanup intent
        A->>D: Reconfirm cleanup lease and target eligibility
        alt Target is active, ownership changed, or eligibility unknown
            A->>D: Preserve intent for reconciliation, do not delete or abort
        else Cleanup target eligible
            alt Operation is ABORT_MULTIPART
                A->>S: Abort exact provider, bucket, key and UploadId
                A->>S: Inspect that exact multipart UploadId
            else Operation is DELETE_OBJECT
                A->>S: Delete exact positively identified invalid object and version
                A->>S: Inspect that exact object or version
            else Operation is DELETE_ATTEMPT_PREFIX
                A->>S: Delete only fenced abandoned attempt prefix
                A->>S: Inspect exact prefix
            end
            S-->>A: CONFIRMED_NOT_FOUND, VERIFIED_EXISTS, or UNKNOWN
            alt CONFIRMED_NOT_FOUND
                A->>D: Finish intent using cleanup lease<br/>Clear cleanup_pending only when all target intents finished
                Note right of D: Cancellation becomes ABORTED, expiration becomes EXPIRED<br/>Invalid media stays FAILED, cleanup does not republish or recover it
            else VERIFIED_EXISTS or UNKNOWN
                A->>D: Retain intent with bounded backoff and last outcome<br/>Do not treat timeout or unknown result as deletion
            end
        end
    end

    A->>D: Confirm separate abandoned-ID discovery lease before storage work
    A->>S: List all multipart pages for exact abandoned keys; include late UploadIds
    S-->>A: Exact orphan UploadIds, confirmed absence, or UNKNOWN
    A->>D: Discovery-fenced: confirm abandonment, save exact abort intents<br/>No parent reset; retain while old creates may finish

    S->>S: Lifecycle rule aborts old incomplete multipart uploads
    Note over S: Final safety net for orphaned<br/>multipart uploads

    A->>D: Archive old published outbox events
    A->>D: Report dead-letter jobs and durable operator-review outcomes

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
- lease durations, renewal intervals and reconciliation windows based on measured processing times;
- one maximum total processing-attempt count and retry backoff policy;
- cleanup retry schedules and the internal operator-review reporting destination; and
- RabbitMQ exchange, queue, and routing-key names.

Multipart ETags remain opaque identifiers. The worker-calculated SHA-256 is the
canonical full-object integrity value, while `ffprobe` validates media structure.
