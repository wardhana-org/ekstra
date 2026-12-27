# Creator Video Upload Lifecycle

> **Status:** Proposed architecture. This describes the intended end-to-end
> lifecycle and is not implemented yet.

The creator uploads the original video through the web-based Creator Studio.
The browser sends video parts directly to private MinIO (S3 API) storage while
the backend owns authorization, upload state, processing jobs, and recovery.

```mermaid
sequenceDiagram
    participant C as Creator Browser
    participant A as Backend API
    participant D as PostgreSQL
    participant S as MinIO (S3 API)
    participant O as Outbox Dispatcher
    participant Q as RabbitMQ
    participant W as Trusted Worker Coordinator
    participant P as Isolated Media Tools

    Note over A,S: Storage lookups return FOUND or VERIFIED_EXISTS,<br/>CONFIRMED_NOT_FOUND, or UNKNOWN<br/>UNKNOWN never proves absence or authorizes deletion

    Note over A,D: Completion writes require owner/version, DB-time unexpired lease and eligible state<br/>Reclaim only expired leases; fencing cannot cancel issued storage requests
    Note over A,D: Immutable manifest generation: ordered parts/ETags/checksums, admitted S/P and metadata,<br/>provider/bucket/key/UploadId; reclaim advances ownership version only<br/>Call history covers every issuer/version and SDK send; repair closes admission<br/>Reopen needs closed issuers, non-successful settled calls and fresh absent object/live multipart<br/>Unknown stays COMPLETING; retain old generations and proof
    Note over A,S: Cleanup intents are durable and deduplicated by operation and exact target<br/>ABORT_MULTIPART uses provider, bucket, key and UploadId<br/>DELETE_OBJECT uses provider, bucket, key and object version when applicable<br/>DELETE_ATTEMPT_PREFIX uses provider, bucket, prefix and attempt identity
    Note over A,D: Persist intent with state before deletion/abort; unknown commit: primary resolve first<br/>Multipart finish needs closed permissions, qualified settled writes and post-settlement reclamation<br/>Keep missing proof pending even on NoSuchUpload; no timeout/empty-scan shortcut<br/>Quota: platform-first ledger/state; capture S/outputs; proof-only release
    Note over A,D: Parent: init ID/version/owner/lease; fixed expires_at<br/>History: immutable ID/provider/bucket/key; observed UploadIds
    Note over A,D: Init fence: current ID/version/owner/state; DB-time lease and expires_at valid<br/>Retry atomically abandons old ID, switches new ID/key and advances ownership<br/>Irreversible abandonment; never extend expires_at
    Note over A,S: Selection is not ownership; no transaction spans storage calls<br/>History cannot promote/reset parent<br/>Init abort needs durable abandonment and exact-target intent

    Note over C,S: A. Initialize upload

    C->>A: POST /platforms/{platformId}/content; idempotency key
    A->>D: Authorized idempotent VIDEO DRAFT creation/replay
    D-->>A: Content ID/state/version or error
    A-->>C: Draft identity; stop if not editable
    Note over A,D: Draft edits require current version; detachment/deletion retain media<br/>Workers never restore links or publish
    C->>A: POST /platforms/{platformId}/uploads
    Note right of C: Filename, size, type, resume fingerprint inputs,<br/>contentId, expectedContentVersion, upload idempotency key

    A->>A: Authenticate creator session
    A->>D: Load platform ownership and permissions
    D-->>A: Owner or permitted operator

    alt Authentication or authorization fails
        A-->>C: 401 or 403
    else Creator authorized
        A->>A: Validate file/size; qualify new admission/init and new-only quota

        alt Invalid file/quota, or unqualified new admission/init
            A-->>C: 413/422 invalid input; 503 unqualified, no new upload
        else Request valid
            A->>A: Hash initialization request
            A->>D: Quota-first reserve/load; new: VIDEO DRAFT/version;<br/>replay never restores links
            Note right of D: Unique platform ID<br/>+ idempotency key<br/>+ request hash

            alt Idempotency or new-draft preconditions rejected
                D-->>A: Request/hash, permission, draft or version conflict
                A-->>C: 409 conflict, 404 missing draft or 403 denied
            else Existing usable/completed or overdue/pending/terminal reservation
                D-->>A: Existing upload and current state
                A-->>C: Existing session or terminal result
            else Unexpired reservation and initialization lease active
                D-->>A: Initialization already in progress
                A-->>C: 202 Initialization pending
            else New or retryable initialization claimed
                D-->>A: Reserved media ID and upload ID,<br/>initialization transaction still open
                A->>A: Generate unique initialization attempt ID
                A->>A: Build attempt-specific private object key
                Note right of A: originals/{platformId}/{mediaId}/<br/>{initializationAttemptId}/source
                A->>D: Commit: init-fenced abandon/switch ID/key/version/lease;<br/>new: fixed DB-time expires_at, S+O hold, media/upload, S/P, required PRIMARY, next content version
                D-->>A: Committed attempt ID/key, init version, owner and expiry
                Note over A,D: A retry uses the same idempotency key<br/>but creates a new attempt ID and object key
                Note over A,D: Close transactions before replies/storage; confirm qualification/fence before dispatch<br/>Unknown commit: primary resolve, no storage<br/>Overdue: D2; preserve late IDs, no init/save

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
                        A-->>C: Upload/media IDs, reserved content version, part size/expiry
                    else Initialization save rejected by fencing
                        A->>D: Save late UploadId in history<br/>If abandoned, save exact ABORT_MULTIPART intent
                        Note over A,S: No abort of active attempts; no parent reset<br/>Unknown save: reconcile
                        A-->>C: Current pending/unavailable state
                    else Database response is absent or ambiguous
                        D-->>A: Commit outcome unknown
                        A->>D: Serialized primary reread: resolve prior save before abandonment

                        alt Exact UploadId saved for current unexpired UPLOADING attempt
                            D-->>A: Session UPLOADING
                            A-->>C: Upload/media IDs, reserved content version, part size/expiry
                        else Obsolete/overdue/pending or another active owner
                            A->>D: Save history; cleanup only if abandoned<br/>No parent overwrite/active-attempt abort
                            A-->>C: Current pending/unavailable state
                        else UploadId absent; init fence permits abandonment
                            D-->>A: Attempt has no UploadId
                            A->>D: Atomically abandon under init fence, set parent retryable,<br/>persist exact ABORT_MULTIPART intent
                            A->>S: Exact abort and qualified multipart cleanup gate

                            alt Qualified multipart settlement/reclamation confirmed
                                S-->>A: Post-settlement exact storage reclaimed
                                A->>D: Finish confirmed cleanup intent; never reset parent
                            else Abort or multipart proof unresolved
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
        else State/byte-enforcement/quota-hold preconditions unmet
            A-->>C: Current state or 503; no part URL
        else Session active
            A->>A: Validate part range; derive exact bytes
            A->>D: Before URL reply: commit exact permission scope/absolute expiry and proof revision<br/>Guard open admission; unknown commit: no URL
            A-->>C: Size-bound URLs/expectedBytes/headers; expiry capped at reservation deadline; invalid range: 400

            loop Each part, possibly in parallel
                C->>S: PUT exact bytes/checksum

                alt Part accepted
                    S-->>C: ETag and checksum result
                    Note over C: Store part number, opaque ETag,<br/>and checksum locally
                else Confirmed permission expiry
                    S-->>C: Permission expired
                    C->>A: Request replacement URL
                    A-->>C: Same-size B1 URL
                else Other upload error
                    S-->>C: Upload error
                    Note over C: Transient: retry with backoff<br/>Size/validation: stop unchanged retries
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
        A->>D: Find creator's unexpired UPLOADING sessions
        D-->>A: Incomplete upload sessions
        A-->>C: Resume options

        Note over C: Creator selects original file again

        C->>A: POST /uploads/{uploadId}/resume
        Note right of C: Size, lastModified and sampled SHA-256<br/>from beginning, middle and end<br/>Filename is informational

        A->>D: Authorize unexpired UPLOADING; load fingerprint/session
        D-->>A: Fingerprint, key, UploadId, part size
        A->>A: Compare resume fingerprint<br/>with the stored fingerprint
        Note over A: Fingerprint prevents accidental mismatch<br/>It is not an integrity guarantee

        alt Selected file does not match
            A-->>C: 409 File does not match upload
        else Selected file matches
            loop Until complete listing, missing storage or request budget exhausted
                A->>S: ListParts with continuation marker
                S-->>A: Valid page/marker, missing or UNKNOWN
            end
            A->>D: Within budget: reauthorize/reread state, target and DB-time expiry
            alt Complete listing and same eligible UPLOADING target
                A->>A: Verify stored sizes; build completed/missing parts
                A-->>C: Part size, completed parts, missing parts
                Note over C: Browser skips completed parts
                C->>A: Request URLs for missing parts
                A->>D: Check B1 state/qualification/bytes
                D-->>A: Session active
                A-->>C: Same-size B1 URLs
                loop Each missing part
                    C->>S: PUT exact bytes/checksum
                    S-->>C: Opaque ETag and checksum result
                end
            else Missing/inconclusive storage or concurrent state/target change
                A->>A: C4 bounded fresh-target retry; no read/retry budget: 503
                A-->>C: Current/denied/pending result; 409 missing/unavailable, 503 unresolved<br/>No partial plan/URL; no state, identity or quota mutation
            end
        end
    end

    Note over C,S: D. Cancel or expire upload — independent terminal paths
    Note over A,D: Session gate: all intents done, discovery settled, no late targets<br/>Serialize on parent; only then terminal and cleanup_pending=false<br/>Else pending, cleanup_pending=true; resolve unknown commits on primary

    opt Creator requests cancellation
        C->>A: DELETE /uploads/{uploadId}
        A->>A: Authorize creator/platform
        A->>D: Claim INITIALIZING/INITIALIZING_RETRYABLE/UPLOADING cancellation on current ID/version;<br/>CANCEL_PENDING; fence init; close part admission/proof revision
        Note right of D: If initializing, atomically abandon; retain history/creates<br/>cleanup_pending=true; known-ID intents, unknown-ID discovery

        alt Cancellation commit confirmed
            D-->>A: Session reserved for cancellation
            alt Known eligible exact UploadId
                A->>S: Abort exact UploadId under confirmed cleanup claim
                S-->>A: Abort response
                A->>S: If settled: qualified exact re-abort/reclamation verification

                alt Qualified multipart settlement/reclamation confirmed
                    S-->>A: Post-settlement exact storage reclaimed
                    A->>D: Quota-first intent/session gate for ABORTED; proof-only credit
                    A-->>C: Upload cancelled only if ABORTED confirmed;<br/>otherwise cancellation accepted
                else VERIFIED_EXISTS
                    S-->>A: Multipart upload still exists
                    A->>D: Keep CANCEL_PENDING<br/>and cleanup_pending = true
                    A-->>C: Cancellation accepted
                else UNKNOWN or multipart proof incomplete
                    S-->>A: Storage result is inconclusive
                    Note over A,S: Do not infer absence or delete<br/>from an unknown result
                    A->>D: Keep CANCEL_PENDING<br/>and cleanup_pending = true
                    A-->>C: Cancellation accepted
                end
            else No known UploadId
                A->>A: L3 discovery/pending-session check; no fictional abort or quota credit
                A-->>C: Cancellation accepted
            end
        else Session is COMPLETING or UPLOADED
            D-->>A: Cancellation rejected
            A-->>C: 409 Upload can no longer be cancelled
        else Session already pending or terminal
            D-->>A: Existing accepted state; preserve terminal target
            A-->>C: Return existing result
        else Claim changed or commit unknown
            A->>A: Primary resolve/reselect; no abort or success without confirmed claim
            A-->>C: Current state or 503 unresolved cancellation
        end

        Note over C: Cancelled flow ends here
    end

    opt Scheduled upload expiration
        A->>D: Find INITIALIZING/INITIALIZING_RETRYABLE/UPLOADING past fixed expires_at
        D-->>A: Expiration candidates

        loop Each expiration candidate
            A->>D: Recheck ID/version/state/deadline; EXPIRE_PENDING, invalidate init owner,<br/>close part admission, advance proof revision, cleanup_pending=true
            Note right of D: Abandon current init only; retain history/unresolved creates<br/>Known IDs: exact abort intents; unknown: discovery<br/>Active lease never extends deadline; exclude COMPLETING; no automatic quota release

            alt Transition accepted
                D-->>A: Session reserved for expiration
                A->>A: L3: D3 for known IDs; discovery otherwise<br/>Full session gate for EXPIRED; unknown stays pending
            else State/attempt changed or commit unknown
                D-->>A: Reread/reselect on primary; honor newer state<br/>No cleanup without confirmed intent/claim
            end
        end
    end

    Note over C,S: E. Complete, recover, and verify upload

    C->>A: POST /uploads/{uploadId}/complete
    Note right of C: Ordered part numbers,<br/>opaque ETags and part checksums
    A->>A: Authenticate creator and validate manifest syntax
    A->>D: Authorize and claim completion; save manifest/hash for a new generation
    Note right of D: Guard unexpired UPLOADING to COMPLETING, or reclaim expired COMPLETING lease<br/>Advance owner version; retain saved generation and admission/repair state<br/>Record owner, lease expiry and separate reconciliation deadline; D2 excludes COMPLETING
    D-->>A: State, saved manifest/storage identity,<br/>generation, owner version and admission/repair/review state

    alt Upload already UPLOADED or processing
        A-->>C: Existing media ID and status
    else Overdue UPLOADING or CANCEL_PENDING/EXPIRE_PENDING/ABORTED/EXPIRED/FAILED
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
                A->>D: Capture S; recover upload/job/outbox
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
            alt Multipart lookup or sizes UNKNOWN
                A->>D: Keep COMPLETING and schedule reconciliation
                A-->>C: 202 Completion pending
            else Multipart upload is CONFIRMED_NOT_FOUND
                A->>S: Recheck final object after multipart disappearance
                S-->>A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN
                alt Recheck FOUND and verification is VALID
                    A->>A: Verify size, metadata and checksum against saved manifest
                    A->>D: Capture S; recover upload/job/outbox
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
                A->>A: Validate part count/order, exact sizes/total S,<br/>ETags/checksums against plan/manifest
                alt Parts missing/invalid or repair already pending
                    A->>D: Close generation admission; record repair pending; read issuer/call history
                    A->>S: After proven quiescence: recheck object, then multipart only if object absent
                    A->>D: Set UPLOADING only with safe proof; atomically advance generation/fence and release owner
                    alt Reopening committed; proof valid, object absent and multipart live
                        A-->>C: Missing or invalid parts
                    else Reopen gate not satisfied or database outcome unresolved
                        A->>D: Keep COMPLETING and old manifest; reconcile without new calls
                        A-->>C: 202 Completion pending
                    end
                else Parts valid
                    A->>D: Persist call intent for saved generation and exact storage identity<br/>Guard owner/version/valid lease, open admission, deadline and no review flag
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
                            A->>D: Capture S; commit upload/job/outbox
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
    Note over W,Q: One delivery coordinator settles once; renewal only signals cancellation<br/>Manual ACK; prefetch equals concurrency; timeout covers admission/attempt/handoff budgets
    Note over W,D: Worker fence: job/attempt/version/owner, DB-time valid lease, eligible state<br/>Local retries use bounded backoff/jitter and operation/attempt/lease deadlines<br/>Only a successful new claim increments the shared G/H/L attempt count
    Note over W,D: Required operations stop their stage on error and use H4; never run dependent steps<br/>Progress/closure reporting optional; checksum/source metadata and terminal writes required<br/>Unknown commits: bounded serialized primary resolution before repeating writes
    Note over W,Q: Unresolved recovery: stop work, preserve outputs, individual basic.nack requeue=true multiple=false<br/>Sustained DB outage: pause intake; resume after health probes with backoff/jitter<br/>Channel loss requeues unacked deliveries; cancellation alone does not

    W->>W: Reserve enforced sandbox capacity; unavailable admission uses unclaimed handoff
    W->>D: Quota-first claim with output hold;<br/>or defer via one due event, no new attempt
    D-->>W: Confirmed claim/state after bounded resolution, or unresolved

    alt Admission unavailable or claim unresolved after bounded recovery
        W->>W: Do not process; pause intake if DB, capacity or sandbox unavailable
        W->>Q: basic.nack requeue=true multiple=false
    else Job already READY or permanently FAILED
        W->>Q: ACK duplicate delivery
    else Another worker owns a valid lease
        W->>Q: ACK duplicate delivery
        Note over W,D: Current owner continues; L1 recovers abandonment after expiry
    else Confirmed expired PROCESSING attempt recoverable by L1
        W->>Q: ACK obsolete delivery; L1 fences expiry and schedules continuation
    else Job not due or durably quota-deferred
        W->>Q: ACK only with independent due outbox event
    else Attempt limit exhausted before claim
        W->>D: Commit FAILED and operator review; no new attempt or retry event
        alt Failure commit confirmed after bounded resolution
            W->>Q: ACK delivery after durable failure
        else Failed or unresolved database outcome
            W->>Q: basic.nack requeue=true multiple=false
        end
    else Job claim acquired
        Note right of D: Job/attempt/version/owner/expiry/count<br/>Resolve uncertain claims without creating another attempt

        par Independent lease-renewal routine
            W->>W: Start renewal immediately after claim
            loop Until the processing attempt ends
                W->>D: Renew current job/attempt/version/owner before safe lease deadline
                alt Renewal accepted
                    D-->>W: Lease extended
                else Transient failure within operation, attempt and safe lease budgets
                    W->>W: Bounded renewal backoff with jitter; unknown response grants no extension
                else Ownership lost or stop cutoff reached
                    W->>W: Cancel attempt; reap P and stop new storage work; signal coordinator
                    Note over W,D: No unauthorized state writes or competing retries; H4 resolves disposition
                end
            end
            W->>W: Stop renewal when attempt context ends
        and Fenced processing attempt
            W->>D: Optional progress INSPECTING
            W->>S: Read/hash original into capped staging; check expected bytes
            S-->>W: Complete stream or operational failure
            alt Source incomplete, unknown or wrong byte count
                W->>W: Discard partial digest; H4; no checksum save or parsing
            else Complete source confirmed
                W->>W: Finalize full-source SHA-256
                W->>D: Persist canonical checksum under worker fence
                alt Checksum commit failed or unresolved
                    W->>W: H4 resolves required write; no probe until confirmed
                else Checksum commit confirmed
                    Note over W,P: P: no network/secrets; non-root, read-only source and quota-backed scratch<br/>Enforce CPU/RAM/swap/PIDs/FD/disk/inode/log/wall-time profiles before parsing<br/>W stages bytes; P results untrusted; prove P stopped before collection<br/>Confirmed budget breach: permanent operational FAILED, safe limit reason, no retry<br/>Unknown stop: quarantine slot/workspace; pause intake
                    W->>P: Run ffprobe in restricted local-file sandbox
                    P-->>W: Bounded untrusted JSON; runtime evidence obtained independently
                    W->>W: Check trusted whole-invocation stop evidence
                    alt Native stop unconfirmed
                        W->>W: Quarantine charged slot/workspace; pause intake; H4; no metadata collection
                    else Native stop confirmed
                        W->>W: Validate bounded probe schema and media policy
                        Note right of W: Hashing differs from inspection; validate container/codecs/duration/dimensions/frame rate/audio
                        alt Probe/media validation failed
                            W->>W: Classify failure for H4; skip dependent processing
                            Note over W,D: Invalid media requires evidence; tool exit alone is insufficient<br/>Downloads, temp disk and execution faults are operational
                        else Source inspection accepted
                            W->>D: Persist source metadata under worker fence; H starts only after confirmation

                            alt Source-metadata commit failed or unresolved
                                W->>W: Resolve required write in H4; skip H until confirmed
                            else Source-metadata commit confirmed
                                Note over W,S: H. Transcode and generate attempt-specific outputs

                                W->>D: Optional progress TRANSCODING
                                W->>W: Select output renditions
                                W->>P: Transcode video and audio under the enforced profile
                                W->>P: Generate HLS master and rendition playlists
                                W->>P: Generate poster and thumbnails
                                P-->>W: Untrusted artifacts/result; runtime must confirm sandbox stopped
                                W->>W: Collect only after trusted stop proof; seal safe files; reject paths/links

                                alt Generation, containment or output validation fails, or attempt cancelled
                                    W->>W: Classify failure for H4; skip upload and finalization
                                else Generation succeeds; sandbox stopped and outputs accepted
                                    W->>D: Optional progress UPLOADING_OUTPUTS
                                    W->>D: Cover target/version/retry footprint before writes; quota failure uses H4
                                    loop Each required rendition or artifact
                                        W->>S: PUT media/{mediaId}/attempts/{attemptId}/...
                                        alt Artifact stored
                                            S-->>W: Upload successful
                                        else Storage failure
                                            S-->>W: Upload error; required output incomplete
                                        end
                                    end
                                    W->>D: Optional progress VERIFYING_OUTPUTS
                                    W->>S: Verify attempt output inventory
                                    S-->>W: FOUND inventory, CONFIRMED_NOT_FOUND, or UNKNOWN
                                    W->>W: Validate HLS manifests and references

                                    alt Inventory FOUND and all required outputs verify
                                        W->>D: Optional progress FINALIZING
                                        W->>D: Quota-first capture output bytes with READY/active prefix/metadata under worker fence
                                        alt READY commit confirmed
                                            D-->>W: READY committed
                                        else Confirmed rollback and same attempt remains authorized
                                            W->>W: Bounded finalization retry using verified outputs; unresolved result uses H4
                                        else Confirmed ownership rejection
                                            W->>W: Stop; preserve outputs; H4 verifies durable continuation
                                        else Commit response lost or database error
                                            W->>W: Preserve outputs; H4 resolves transaction on primary before any retry
                                        end
                                    else Output absent, invalid, or lookup UNKNOWN
                                        W->>W: Classify operational/output failure for H4
                                    end
                                end
                            end
                        end
                    end
                end
            end

            opt Any G/H failure, cancellation or unresolved outcome
                W->>D: H4 resolve transaction/state; apply worker fence and shared attempt limit
                Note over W,D: Same-attempt retries do not increment count<br/>Unknown outcomes cannot authorize retry events, output deletion or ACK
                alt READY confirmed by resolution
                    D-->>W: READY committed
                else Permanent invalid-media failure committed
                    D-->>W: FAILED with creator-safe media reason
                else Current retryable failure and retry transaction committed
                    D-->>W: Commit RETRYING, next-attempt time<br/>and retry outbox event atomically
                else Permanent operational failure, budget breach or exhausted limit committed
                    D-->>W: FAILED with operational reason and operator review
                else Confirmed terminal duplicate or recoverable stale ownership
                    D-->>W: Durable terminal, owner, due event or L1-recoverable expired attempt
                else Database/ownership outcome remains unresolved after bounded recovery
                    W->>W: Stop; preserve outputs; pause intake if DB unavailable
                end
            end
            W->>W: End processing context; stop local work and signal renewal to stop
            W->>D: Best-effort attempt-only closure/settlement evidence; missing proof stays UNKNOWN
        end

        W->>W: Coordinator settles once after local work and renewal stop
        alt READY, media failure, retry or durable duplicate/continuation confirmed
            W->>Q: ACK original or obsolete delivery
        else Operational FAILED and operator-review commit confirmed
            W->>Q: Reject without requeue; configured dead-letter route
        else No confirmed durable disposition
            W->>Q: basic.nack requeue=true multiple=false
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
        C->>A: POST /content/{contentId}/publish; expectedContentVersion
        A->>A: Authenticate creator
        A->>D: In short transaction: authorize, lock content/version<br/>and current referenced media in stable ID order
        D-->>A: Current PRIMARY VIDEO, required asset states and access rules

        alt Creator lacks publishing permission
            A-->>C: 403 Forbidden
        else Non-replay: stale/non-DRAFT, invalid PRIMARY or required media unusable/not READY
            A-->>C: 409 Publication state conflict; 404 if draft missing
        else Non-replay: content metadata or access rules invalid
            A-->>C: 422 Publication requirements not met
        else Publication valid, or matching already-PUBLISHED replay
            A->>D: Commit PUBLISHED, published_at and next content version;<br/>replay keeps result; resolve commit before success
            D-->>A: Content PUBLISHED
            A-->>C: Content published
        end
    end

    Note over A,S: K. Scheduled upload reconciliation — independent workflow

    A->>D: Select unexpired INITIALIZING/INITIALIZING_RETRYABLE IDs<br/>with expired/released leases; overdue reservations go to D2
    D-->>A: Candidate upload IDs and expected attempt identities
    Note over A,D: Exclude active leases and UPLOADING/later states<br/>Abandoned history uses L discovery, never parent recovery

    loop Each lease-expired initialization candidate
        A->>D: Claim current eligible ID: DB-time reservation valid, lease expired/released<br/>Advance version/owner/lease; retain expires_at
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
                    A->>S: If settled: qualified exact re-abort/reclamation verification
                    S-->>A: CONFIRMED_NOT_FOUND,<br/>VERIFIED_EXISTS, or UNKNOWN
                end

                A->>D: Finish only multipart proof; else retain under cleanup lease; never reset parent
                else Guard rejected or database outcome unknown
                    A->>A: No abort; reread claim, identity and intent
                end
            end
        end
        end
    end
    Note over A,D: K1/K2 writes require init fence; deadline crossed: retain observations, route D2<br/>Storage results alone grant no state change/abort

    A->>D: Find stale COMPLETING sessions and review-flagged sessions due for read-only checks
    D-->>A: Completion candidates

    loop Each stale completion
        A->>D: Claim expired completion lease with DB time; advance owner version<br/>Load saved generation, admission/repair state, call history and deadline
        alt Another completion owner has a valid lease or claim lost
            A->>A: Skip candidate, do not mutate storage
        else Stored completion manifest is missing
            A->>D: Preserve COMPLETING and flag internal inconsistency for operator review
            Note over A,S: Do not submit completion or delete without verification inputs
        else Recovery claim acquired
            D-->>A: Owner/version, retained generation/storage identity and admission/repair state
            A->>D: If deadline reached, persist operator-review flag<br/>and stop automatic completion submissions
            A->>S: Read final object attributes
            S-->>A: FOUND, CONFIRMED_NOT_FOUND, or UNKNOWN
            alt FOUND
                A->>A: Verify size, media metadata and provider checksum against saved manifest
                alt Verification is VALID
                A->>D: Recover UPLOADED, quota S, job/outbox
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
                alt VERIFIED_EXISTS with known part sizes
                    A->>A: Validate exact sizes/total S and stored manifest
                    alt Parts missing/invalid or repair already pending
                        A->>D: Close generation admission; record repair pending; read issuer/call history
                        A->>S: After proven quiescence: recheck object, then multipart only if object absent
                        A->>D: Set UPLOADING only with safe proof; atomically advance generation/fence and release owner
                        alt Reopening committed; proof valid, object absent and multipart live
                            D-->>A: UPLOADING reopened for repair
                        else Reopen gate not satisfied or database outcome unresolved
                            A->>D: Keep COMPLETING and old manifest; reconcile without new calls
                        end
                    else Stored manifest is valid
                        A->>D: Persist call intent for saved generation and exact storage identity<br/>Guard owner/version/valid lease, open admission, deadline and no review flag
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
                                A->>D: Recover UPLOADED, quota S, job/outbox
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
                        A->>D: Recover UPLOADED, quota S, job/outbox
                    else Recheck FOUND and verification is INVALID
                        A->>D: Atomically mark upload and media FAILED<br/>and persist exact DELETE_OBJECT cleanup intent
                        A->>S: Attempt deletion of positively identified invalid object
                        A->>D: Finish intent only if absence confirmed<br/>otherwise retain cleanup pending with backoff
                    else Absent or lookup or verification UNKNOWN
                        A->>D: Preserve COMPLETING and unresolved call intents<br/>Do not fail while an earlier request may be in flight
                    end
                else Multipart lookup or sizes UNKNOWN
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

    A->>D: Find expired PROCESSING candidates
    D-->>A: Stale processing attempts

    loop Each stale processing attempt
        A->>D: Recheck PROCESSING, expected expired version and shared limit atomically
        Note right of D: DB-time expiry; no count increment<br/>Resolve unknown commits on primary before repeating transitions
        alt Retries remain under the shared limit
            A->>D: Fence expired attempt and create retry transaction
            Note right of D: Atomically mark RETRYING and create one due retry outbox event
        else Attempt limit exhausted
            A->>D: Atomically mark FAILED and persist operator-review outcome<br/>Create no retry event or attempt
            Note over A,Q: Recovery owns no broker delivery and cannot reject one<br/>Later duplicate deliveries observe FAILED and are acknowledged
        else State/lease changed or recovery outcome unresolved
            A->>A: Reread unknown commit; bounded backoff during outage; no uncommitted publication
        end
    end

    Note over A,S: Prefix sweeps may run while writes are unresolved; completion needs proof<br/>Require abandoned/non-active target, closed writer, settled writes and a later full empty scan<br/>Expiry/cancellation/timeout/quiet time cannot establish closure
    A->>D: Find abandoned attempt prefixes
    D-->>A: Non-active attempt IDs
    A->>D: Persist deduplicated DELETE_ATTEMPT_PREFIX intents<br/>only for fenced, abandoned, non-active outputs

    loop Each abandoned attempt
        A->>D: Claim prefix cleanup intent and reconfirm fenced abandoned eligibility
        alt Prefix cleanup lease and abandoned eligibility confirmed
            A->>S: Delete exact prefix objects/versions; inspect each result
            S-->>A: Deletion response
            A->>S: Inspect all prefix pages/versions; final scan must follow settlement proof
            S-->>A: CONFIRMED_NOT_FOUND,<br/>VERIFIED_EXISTS, or UNKNOWN

            alt Prefix absent in full post-settlement scan; closure proof confirmed
                A->>D: Fenced quota-first finish; recheck abandonment/active refs/scan proof; credit proven holds
            else Objects remain, storage UNKNOWN or writer settlement unproven
                A->>D: Retain intent; repeat sweeps with backoff; flag prolonged uncertainty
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
                A->>S: If settled: qualified exact re-abort/reclamation verification
            else Operation is DELETE_OBJECT
                A->>S: Delete exact positively identified invalid object and version
                A->>S: Inspect that exact object or version
            else Operation is DELETE_ATTEMPT_PREFIX
                A->>S: Delete only abandoned/non-active prefix objects/versions
                A->>S: Full prefix scan; require prior writer-settlement proof to finish
            end
            S-->>A: CONFIRMED_NOT_FOUND, VERIFIED_EXISTS, or UNKNOWN
            alt Absence and applicable multipart/prefix settlement proof confirmed
                A->>D: Quota-first fenced intent/session gate; credit proven holds
                Note right of D: Only complete session gate permits ABORTED or EXPIRED<br/>Other states stay unchanged; cleanup never republishes media
            else Storage unresolved or prefix settlement proof missing
                A->>D: Retain intent with bounded backoff and last outcome<br/>Do not treat timeout or unknown result as deletion
            end
        end
    end

    A->>D: Claim separate abandoned-ID discovery lease, including D2-retired no-ID attempts
    A->>S: List all multipart pages for exact abandoned keys; include late UploadIds
    S-->>A: Exact orphan UploadIds, confirmed absence, or UNKNOWN
    A->>D: Discovery-fenced: confirm abandonment, save exact abort intents<br/>No parent reset; retain until all prior senders/creates conclusively closed
    A->>D: Scheduled session/quota-release recheck, even for terminal parents/no due intents;<br/>session gate; proof-only quota credit under ledger/proof guards

    S->>S: Lifecycle rule aborts old incomplete multipart uploads
    Note over S: Final safety net for orphaned<br/>multipart uploads

    A->>D: Archive old published outbox events
    A->>D: Report dead-letter jobs and durable operator-review outcomes

    Note over A,S: Database state, S3 objects, processing attempts,<br/>outbox events and RabbitMQ messages are reconciled idempotently
```

The lifecycle ends when the creator publishes the processed video and scheduled
recovery has a path for every incomplete state. Member entitlement checks and
HLS playback belong to the separate video-delivery lifecycle.

MinIO is the intended provider; distribution, server/SDK versions, deployment
and endpoints remain undecided. S3 terminology denotes the API. Provider-specific
guarantees require verification; the [four follow-up findings](README.md#open-follow-up-audit)
remain open.

## Deferred configuration choices

MinIO is the intended provider. Its distribution, server/SDK versions and
deployment remain deferred. Before implementation, select and verify:

- the MinIO-supported multipart checksum algorithm and capabilities;
- the byte ranges and sample size used by the browser resume fingerprint;
- lease durations, renewal intervals and reconciliation windows based on measured processing times;
- a finite fixed reservation lifetime from first admission, never extended by retry/recovery/resume;
- one maximum total processing-attempt count and retry backoff policy;
- cleanup retry schedules and the internal operator-review reporting destination; and
- RabbitMQ exchange, queue, and routing-key names.

Multipart ETags remain opaque identifiers. The worker-calculated SHA-256 is the
canonical full-object integrity value, while `ffprobe` validates media structure.
