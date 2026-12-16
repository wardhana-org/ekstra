# Map schema and maintenance

## Cards

Use the [object](../_templates/object.md) or [process](../_templates/process.md)
starter. Kebab-case filenames; a folder is added only when it has real contents.
`objects/` is one initial cluster, `core`; split it only when navigation needs it.
Supported node types are `object` and `process`.

Frontmatter is deliberately flat. Required fields are `type`, `title`,
`description`, `universe` (`live`, `leftover`, `ghost`), `status` (`stub`, `verified`,
`stale`), and `sources` (a JSON array of repository-relative file paths).
Objects also declare `cluster` and `entity` (the repository-relative owning file).
Processes declare `consumes` and `produces` (JSON arrays of relative object-card
paths). These links describe participating objects, not ownership transfers.

A `verified` card needs `verified_on` (`YYYY-MM-DD`), `verified_commit` (full source
commit SHA) and at least one source link with a `#L<number>` citation. Its listed
source files must match that commit, ignoring CRLF/LF differences. Verification
means the documented claims were checked against source; it does not mean tests
passed. Mark uncertain entries `stale` or `stub` instead of guessing.

## Extend the map

1. Start from a repeated navigation question or an actual change, not every file.
2. Copy a template; fill its rationale, source citations, relationships and direct
   change impacts. Link to existing setup/test docs instead of copying them.
3. Keep speculative behavior `ghost`. Preserve existing frontend instructions.
4. Recheck load-bearing claims and record the reviewed commit/date. Update the
   router and impact index only when a new topic needs routing.
5. Run `node docs/map/_tools/map.mjs index`, then
   `node docs/map/_tools/map.mjs check` from the repo root.

Indexes are generated from card metadata; never hand-edit `_index.md`.
The Node helper uses only standard modules already needed by this repo; it
replaces the skill's optional Python helpers for this Windows installation.
Do not add a second catalog or a copied application specification.

## Source drift

`check` validates local links, line bounds, card metadata, object relationships,
indexes, small reading routes and the contents of declared sources at the recorded
commit. A source edit causes a failure until a person/agent rechecks the card.
Commit the code, recheck affected claims, update their commit/date and regenerate
indexes in the same PR. Do not advance revisions merely to silence a failure.

This cannot establish semantic correctness, find a new caller outside declared
sources, or discover outside consumers. Search current call sites before coding.
Treat a stale citation as a cue to inspect source, not an implementation contract.

## Walk check

From the root entry file, reach a relevant card in two link hops. From a card,
reach implementation and tests directly. The entry/router/card route must fit
under 24,000 characters (a conservative size proxy, not an exact token count).
If it grows past that, split the topic instead of loading the whole map.
