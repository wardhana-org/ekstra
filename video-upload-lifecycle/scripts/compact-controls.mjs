// Only callers can identify presentation-only controls. Never nominate a source
// node or a parallel join: this operation is not a general graph simplifier.
export function compactControls(edges, candidates) {
  let result = edges.map(edge => ({ ...edge }));
  const removed = new Set();
  for (const id of candidates) {
    const incoming = result.filter(edge => edge.to === id);
    const outgoing = result.filter(edge => edge.from === id);
    if (!incoming.length || outgoing.length !== 1) continue;
    const next = outgoing[0];
    if (next.to === id || ((next.label || next.dotted) && incoming.length !== 1)) continue;
    // Forward each existing condition/signal unchanged through the unlabelled
    // solid exit. A single incoming/outgoing handoff may be composed, preserving
    // both conditions in path order and keeping any dotted signal dotted.
    result = result.filter(edge => edge.from !== id).map(edge =>
      edge.to === id ? { ...edge, to: next.to,
        label: [edge.label, next.label].filter(Boolean).join('; '),
        dotted: edge.dotted || next.dotted } : edge);
    removed.add(id);
  }
  return { edges: result, removed };
}
