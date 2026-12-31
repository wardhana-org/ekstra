# Map context — scope and reading contract

## Inputs

- Working: [task router](AGENTS.md) and the selected card's source citations.
- Reference: [project orientation](../../README.md), [test commands](../../TESTING.md)
  and [map schema](_meta/schema.md).
- Do not load every card or the entire repository to answer a local question.

## Process

1. Choose a card from the router or [impact index](effects/CONTEXT.md).
2. Check its status and source revision; open its citations in the current code.
3. Make the requested change, choose checks from the linked testing guide, and
   update only affected entries. Follow [maintenance rules](_meta/schema.md).

## Outputs and check

An implementation with relevant map entries updated. Run
`node docs/map/_tools/map.mjs check` from the repository root. A structural pass
does not establish application correctness; run the applicable application tests.
The [initial verification record](check.md) persists the initial walk verdict.
Subsequent automated checks report to stdout/CI to keep inspection read-only;
they do not overwrite that historical record.

## Boundaries

Initial coverage: authentication, creator platforms and frontend/backend transport.
Source reviewed at `655a33315fa077d777b9366baea2c3384e28011f` on 2026-12-15.
The map records source inspection, not a passing application test run.

| Classification | Meaning here |
| --- | --- |
| `live` | Implemented code connected through the [API entry point](../../backend/cmd/api/main.go#L42) and frontend callers |
| `leftover` | Retained code outside the current path; no initial cards assigned |
| `ghost` | Named/planned behavior without an implemented path; never treat it as an available feature |

The [draft-management prerequisite](processes/manage-video-drafts.md) implements
A0 creation/reopening and versioned title/summary edits without storage. The rest
of the [video upload lifecycle](../../video-upload-lifecycle/VIDEO_UPLOAD_LIFECYCLE.md#L1)
remains proposed and unimplemented. Content/membership tables do exist in
[migration 000005](../../backend/migrations/000005_create_content_and_membership_tables.up.sql#L1),
but table existence alone does not establish working publishing, subscriptions
or payments. The [password-help page](../../frontend/app/forgot-password/page.tsx#L1)
also explicitly says password reset is unavailable. Expand coverage when a real
coding task needs it; do not create empty feature shelves.

The [video implementation roadmap](video-pipeline-roadmap.md) records planned
build order, milestone checks and progress. It is planning documentation outside
the live object/process card shelves; the lifecycle remains the behavioral
specification. Add source-backed cards as implementation becomes available.

External incoming references: owner reported **none known** on 2026-12-15.
This is owner knowledge, not proof that outside consumers do not exist. Recheck
before renaming public APIs or moving files. No application files were moved.
