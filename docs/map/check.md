pass

# Initial system-map verification

Recorded 2026-12-15 for the initial map. This is a historical check record; rerun
the checker for current status. It does not certify application behavior.

## Checks performed

- Node syntax check of the dependency-free helper.
- Local Markdown links and source line bounds checked.
- Six cards checked against 32 unique declared source files at their recorded
  revision; generated indexes and bounded reading routes checked.
- In an isolated temporary clone, confirmed failures for a missing link, an
  out-of-range citation, changed source, a stale index and an oversized route.
- Initial tracked diff checked for whitespace errors. Application tests were not
  run because no application code or database schema changed.

## Navigation walks

1. From [repository entry](../../AGENTS.md), open the map router and choose
   [visibility](processes/change-platform-visibility.md). Its numbered steps
   lead to the owner action, Go handler/service, SQL predicate and existing tests.
2. From the [impact index](effects/CONTEXT.md), choose expired-session behavior.
   [Login/renewal](processes/login-and-session-renewal.md) leads to the frontend
   recovery branches and transactional refresh implementation, including 409
   handling and the related tests.
3. Open [implementation boundaries](CONTEXT.md) before video work. The proposed
   upload design is labeled unimplemented; existing schema is not represented as
   a running publishing or payment workflow.

## Repeat

From the repository root, run `node docs/map/_tools/map.mjs check`.
Regenerate indexes with `node docs/map/_tools/map.mjs index` after card metadata
changes. Follow the [maintenance rules](_meta/schema.md) when source drift is found.
