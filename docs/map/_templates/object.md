---
type: object
title: {Name}
description: {One-line navigation summary}
cluster: {cluster}
universe: live
status: stub
entity: {path to the owning file}
sources: []
---

# {Name}

{One sentence. If the product word and the file/type name differ, say both.}

Before marking verified, fill sources with a JSON array of repository-relative
paths, then add verified_on (YYYY-MM-DD) and verified_commit (full reviewed SHA).
Use relative Markdown links with #L<number> for source citations. Follow
[the local schema](../_meta/schema.md) when creating the card in objects/.

## Why this shape

{The load-bearing why, not a field tour.}

## Shape

- {keys, constraints, or owning files}

Citations: `{path}:{line}`

## Connected to

- **owns:**
- **owned-by:**
- **joins:**
- **looks-like-but-is-not:**

## If you change this

- **Hits:**
- **Does not hit:**

## Surfaces

| Surface | Role |
|---|---|
| {who} | {reads / writes / none} |

## See

- Source: `{path}`
