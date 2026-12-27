# F. Dispatch a processing job through the outbox

[Index](README.md) · Previous: [E](e-complete-upload.md) · Next: [G](g-claim-and-inspect.md)

**Trigger:** A publishable outbox event is due. The dispatcher runs independently of the browser and processes each due event.

Due processing events include E's initial job, H/L's processing retries and G1's [quota-deferred continuation](a-initialize-upload.md#platform-quota-contract). They use the same dispatcher/queue, stable event/job identities and database due-time checks. Dispatching a quota continuation does not create a processing attempt or charge capacity; G1 performs the guarded allocation/claim when the delivery becomes eligible.

## F1. Claim and publish

```mermaid
sequenceDiagram
    participant O as Dispatcher
    participant D as PostgreSQL
    participant Q as RabbitMQ
    O->>D: Claim event using dispatcher lease
    Note over O,D: available_at is at or before database time
    D-->>O: Event ID, job ID, and payload
    O->>Q: Publish persistent message with mandatory routing
    Note over O,Q: Durable exchange and queue, explicit routing and binding
    Note over O,Q: Stable event ID and job ID
```

## F2. Record publication or retry

```mermaid
flowchart TD
    Publish["Await publisher confirm and routing outcome"] --> Result{"Publication result?"}
    Result -->|Positive confirm and no mandatory return| Save["Mark outbox event PUBLISHED"]
    Save --> Saved{"Published state saved?"}
    Saved -->|Yes| Done["Event publication complete"]
    Saved -->|Crash before save| Duplicate["Event may publish again<br/>Consumer must be idempotent"]
    Result -->|Mandatory return: unroutable| Retry["Release lease and schedule retry"]
    Result -->|Publisher NACK| Retry
    Result -->|Confirm timeout or connection loss| Retry
```

A confirmed publication does not mean processing has finished. A lost confirmation can produce duplicate deliveries; [G1](g-claim-and-inspect.md#g1-receive-and-claim) handles them.
