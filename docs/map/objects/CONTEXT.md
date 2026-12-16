# Objects — participating components

## Inputs

- Working: the current coding question and [generated index](_index.md).
- Reference: [schema](../_meta/schema.md) and the chosen card's cited code.
- Do not load unrelated cards by default.

## Process

Choose the owning component, verify its implementation, then follow its process
or direct dependency links only when needed. Keep one home per component fact.

## Outputs and check

One source-backed component card per mapped component. After a batch, regenerate
the index and run `node docs/map/_tools/map.mjs check` from the repo root.
