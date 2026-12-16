# Ekstra — coding entry point

Ekstra is a creator membership application. Start with the smallest route below.

| Task | Read |
| --- | --- |
| Understand a feature or trace a request | [System map](docs/map/AGENTS.md) |
| Assess the effects of a change | [Change-impact index](docs/map/effects/CONTEXT.md) |
| Run or configure the application | [Project README](README.md) |
| Select and run application tests | [Testing guide](TESTING.md) |
| Edit frontend code | [Frontend instructions](frontend/AGENTS.md), then the relevant map card |

Before editing, check relevant map claims against the source. After editing,
update affected cards and their source citations in the same PR. Mark an entry
`stale` when its claims have not been rechecked. After committing source changes,
record the reviewed source commit and verification date on affected cards.
Run `node docs/map/_tools/map.mjs index`, then
`node docs/map/_tools/map.mjs check` from this repository root.

Read only the cards needed for the task. New feature documentation should follow
the map's [schema and maintenance rules](docs/map/_meta/schema.md).
