import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import { fileURLToPath } from 'node:url';
import { compactControls, shareTerminalResponses } from './compact-controls.mjs';
import { checkDiagramText, decodeSequenceText, markdownFiles, MAX_DIAGRAM_TEXT } from './diagram-limits.mjs';

// Parse the original control structure rather than reconstructing it from summaries.
const directory = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const source = fs.readFileSync(path.join(directory, 'VIDEO_UPLOAD_LIFECYCLE.md'), 'utf8');
const lines = source.split(/\r?\n/);
const actors = new Map();
const root = { type: 'root', children: [] };
const stack = [{ node: root, children: root.children }];
const records = [];
const titles = new Map();
let section = 'RULES';
let inDiagram = false;
const add = node => stack.at(-1).children.push(node);
for (let index = 0; index < lines.length; index++) {
  const text = decodeSequenceText(lines[index].trim());
  if (text === '```mermaid') { inDiagram = true; continue; }
  if (text === '```' && inDiagram) { inDiagram = false; continue; }
  if (!inDiagram || !text || text === 'sequenceDiagram') continue;
  let match;
  if ((match = text.match(/^participant (\w+) as (.+)$/))) {
    actors.set(match[1], match[2]);
    continue;
  }
  if ((match = text.match(/^Note (?:over|right of|left of) ([\w,]+): (.+)$/))) {
    const marker = match[2].match(/^([A-L])\. (.+)$/);
    if (marker) { section = marker[1]; titles.set(section, match[2]); }
    const node = { type: marker ? 'section' : 'note', text: match[2], actors: match[1], section, line: index + 1 };
    records.push(node); add(node); continue;
  }
  if ((match = text.match(/^(\w+)(-->>|->>)(\w+): (.+)$/))) {
    const node = { type: 'message', from: match[1], to: match[3], text: match[4], section, line: index + 1 };
    records.push(node); add(node); continue;
  }
  if ((match = text.match(/^(alt|opt|loop|par) (.+)$/))) {
    const node = { type: match[1], text: match[2], section, line: index + 1, branches: [{ label: match[2], line: index + 1, children: [] }] };
    records.push(node); add(node);
    stack.push({ node, children: node.branches[0].children }); continue;
  }
  if ((match = text.match(/^(else|and) (.+)$/))) {
    const frame = stack.at(-1);
    if ((match[1] === 'else' && frame.node.type !== 'alt') || (match[1] === 'and' && frame.node.type !== 'par')) throw new Error(`Unexpected branch at L${index + 1}`);
    const branch = { label: match[2], line: index + 1, children: [] };
    frame.node.branches.push(branch); frame.children = branch.children;
    records.push({ type: match[1], text: match[2], section, line: index + 1 }); continue;
  }
  if (text === 'end') {
    if (stack.length === 1) throw new Error(`Unmatched end at L${index + 1}`);
    const frame = stack.pop(); frame.node.endLine = index + 1;
    records.push({ type: 'end', text, section, line: index + 1 }); continue;
  }
  throw new Error(`Unrecognized source statement at L${index + 1}: ${text}`);
}
if (stack.length !== 1 || titles.size !== 12) throw new Error('Unbalanced controls or missing A–L sections.');
for (const record of records) {
  const references = record.type === 'message' ? [record.from, record.to] : record.actors?.split(',') || [];
  for (const participant of references) {
    if (!actors.has(participant)) throw new Error(`Undefined participant ${participant} at L${record.line}`);
  }
}

const groups = new Map(['RULES', ...titles.keys()].map(key => [key, []]));
const edges = [];
const edgeTargets = [];
const covered = new Set();
const sourceNodes = new Map();
const emittedControls = new Map();
const metadata = new Map();
const inlineNotes = new Map();
// Reuse the original participant codes; the actor legend retains their full names.
const shortActors = new Map([...actors.keys()].map(key => [key, key]));
// These messages are observable request exits or cross-process handoff sources.
// Never merge later actions into their node: that would move the handoff.
const handoffTexts = new Set([
  'Upload/media IDs, reserved content version, part size/expiry', 'Retry with the same idempotency key',
  '202 Media QUEUED', 'Missing or invalid parts', '503 Retry completion request',
  'ACK and routing outcome accepted', 'READY committed',
  'Commit RETRYING, next-attempt time<br/>and retry outbox event atomically',
  'Recover session and mark UPLOADING', 'Recover UPLOADED, quota S, job/outbox',
  'UPLOADING reopened for repair',
  'Fence expired attempt and create retry transaction', 'Cancellation accepted',
  'Upload cancelled only if ABORTED confirmed;<br/>otherwise cancellation accepted',
]);
const groupedSteps = new Map();
let previousMessage = null;
const escape = value => value.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/&lt;br\s*\/?&gt;/g, '<br>');
const port = (id, label) => ({ id, label });
function node(group, id, label, style = 'action', shape = 'box') {
  const safe = escape(label);
  // The generated question-mark diamond needs no quoted text; source labels stay quoted.
  const diamondText = label === '?' ? '?' : `"${safe}"`;
  const definition = shape === 'diamond' ? `${id}{${diamondText}}` : shape === 'pill' ? `${id}(["${safe}"])` : `${id}["${safe}"]`;
  groups.get(group).push(definition);
  metadata.set(id, { style, group });
  return id;
}
function renderEdge({ from, to, label = '', dotted = false }) {
  // Plain alphanumeric solid-edge labels need no quotes in Mermaid. Keep every
  // label verbatim while saving rendering space; complex/dotted labels stay quoted.
  const solidLabel = /^[A-Za-z0-9 ]+$/.test(label) ? escape(label) : `"${escape(label)}"`;
  return `${from}${dotted ? '-.' : '-->'}${label ? (dotted ? ` "${escape(label)}" .->` : `|${solidLabel}|`) : (dotted ? '->' : '')}${to}`;
}
function edge(from, to, label = '', dotted = false) {
  const value = { from, to, label, dotted };
  edgeTargets.push(value);
  edges.push(renderEdge(value));
}
function connect(ports, id) { for (const value of ports) edge(value.id, id, value.label || ''); }
function mark(record, id) {
  covered.add(record.line); sourceNodes.set(record.line, id);
}
function synthetic(record, suffix, label, style = 'control', shape = 'pill') {
  return node(record.section, `s${record.line}_${suffix}`, label, style, shape);
}
function emitList(children, incoming) {
  let tails = incoming;
  for (const child of children) tails = emit(child, tails);
  return tails;
}
function emit(record, incoming) {
  const id = record.type === 'section' ? `section_${record.section}` : `s${record.line}`;
  mark(record, id);
  if (record.type === 'message' || record.type === 'note' || record.type === 'section') {
    let label = record.text;
    // Compact routing preserves both actors; a single actor denotes a self-message.
    // Keep decoded source message text, including in ordered action nodes.
    if (record.type === 'message') {
      const route = record.from === record.to ? shortActors.get(record.from) : `${shortActors.get(record.from)}→${shortActors.get(record.to)}`;
      label = `${route}:${label}`;
    }
    if (record.type === 'message') {
      const target = incoming.length === 1 && !incoming[0].label ? incoming[0].id : null;
      const canMerge = target && previousMessage?.id === target &&
        previousMessage.section === record.section && previousMessage.count < 4 &&
        !previousMessage.boundary && !handoffTexts.has(record.text) &&
        !(record.from === 'A' && record.to === 'C');
      if (canMerge) {
        inlineNotes.set(target, [...(inlineNotes.get(target) || []), label]);
        sourceNodes.set(record.line, target);
        previousMessage.count++;
        groupedSteps.set(target, previousMessage.count);
        return incoming;
      }
    }
    if (record.type === 'note') {
      // Bracketed actor codes identify notes, including notes within ordered nodes.
      label = `[${record.actors.split(',').map(actor => shortActors.get(actor)).join('/')}]${label}`;
      if (incoming.length === 1 && !incoming[0].label && metadata.get(incoming[0].id)?.style === 'action') {
        const target = incoming[0].id;
        inlineNotes.set(target, [...(inlineNotes.get(target) || []), label]);
        sourceNodes.set(record.line, target);
        return incoming;
      }
    }
    node(record.section, id, label, record.type === 'note' ? 'note' : record.type === 'section' ? 'entry' : 'action', record.type === 'section' ? 'pill' : 'box');
    connect(incoming, id);
    previousMessage = record.type === 'message' ? {
      id, section: record.section, count: 1,
      boundary: handoffTexts.has(record.text) || (record.from === 'A' && record.to === 'C'),
    } : null;
    return [port(id)];
  }
  previousMessage = null;
  if (record.type === 'alt') {
    node(record.section, id, '?', 'decision', 'diamond');
    connect(incoming, id);
    const tails = [];
    for (const branch of record.branches) {
      covered.add(branch.line); sourceNodes.set(branch.line, id);
      tails.push(...emitList(branch.children, [port(id, branch.label)]));
    }
    covered.add(record.endLine); sourceNodes.set(record.endLine, id);
    return tails;
  }
  if (record.type === 'opt') {
    node(record.section, id, record.text, 'decision', 'diamond'); connect(incoming, id);
    const skip = synthetic(record, 'skip', 'Skip');
    edge(id, skip, 'No');
    const tails = emitList(record.branches[0].children, [port(id, 'Yes')]);
    covered.add(record.endLine); sourceNodes.set(record.endLine, id);
    return [...tails, port(skip)];
  }
  if (record.type === 'loop') {
    node(record.section, id, record.text, 'decision', 'diamond'); connect(incoming, id);
    const done = synthetic(record, 'done', 'Done');
    edge(id, done, 'Done');
    const tails = emitList(record.branches[0].children, [port(id, 'Run')]);
    for (const tail of tails) edge(tail.id, id, 'Recheck');
    covered.add(record.endLine); sourceNodes.set(record.endLine, id);
    emittedControls.set(record.line, { id, done, record });
    return [port(done)];
  }
  if (record.type === 'par') {
    node(record.section, id, 'Run both routines concurrently', 'parallel', 'pill'); connect(incoming, id);
    const join = synthetic(record, 'join', 'Joined', 'parallel');
    for (const branch of record.branches) {
      covered.add(branch.line); sourceNodes.set(branch.line, id);
      const tails = emitList(branch.children, [port(id, branch.label)]);
      for (const tail of tails) edge(tail.id, join);
      if (branch.label === 'Fenced processing attempt') {
        const renewal = [...emittedControls.values()].find(control => control.record.text === 'Until the processing attempt ends');
        if (!renewal) throw new Error('Missing renewal loop.');
        for (const tail of tails) edge(tail.id, renewal.done, 'Attempt context ends: stop renewal', true);
      }
    }
    covered.add(record.endLine); sourceNodes.set(record.endLine, id);
    return [port(join)];
  }
  throw new Error(`No emitter for ${record.type}`);
}

// Root-level lettered processes have independent entry points. H remains nested
// in G's fenced work in the AST, while its nodes have their own visual group.
let chunk = [];
function emitChunk() {
  if (!chunk.length) return;
  if (chunk[0].type === 'section' && chunk[0].section === 'D') {
    const entry = emit(chunk[0], []);
    for (const independentPath of chunk.slice(1)) emit(independentPath, entry);
  } else emitList(chunk, []);
  chunk = [];
}
for (const record of root.children) {
  if (record.type === 'section') emitChunk();
  chunk.push(record);
}
emitChunk();

const browser = node('RULES', 'browser', 'Creator<br/>Start/resume/cancel/complete/poll/publish', 'entry', 'pill');
const scheduler = node('RULES', 'scheduler', 'Schedules<br/>Dispatch/upload/processing recovery', 'entry', 'pill');
for (const [letter, condition] of [['A', 'New upload'], ['C', 'Resume selected'], ['D', 'Cancel requested'], ['E', 'Complete requested'], ['I', 'View progress'], ['J', 'Publish requested']]) edge(browser, `section_${letter}`, condition, true);
// Expiration also has its own scheduled entry; neither D path follows the other.
edge(scheduler, 'section_D', 'Scheduled expiration', true);
for (const letter of ['F', 'K', 'L']) edge(scheduler, `section_${letter}`, 'Due work', true);

function handoff(sectionName, text, destination, label) {
  const matches = records.filter(record => record.section === sectionName && record.type === 'message' && record.text === text);
  if (!matches.length) throw new Error(`Handoff source missing: ${sectionName}: ${text}`);
  for (const record of matches) edge(sourceNodes.get(record.line), destination, label, true);
}
handoff('A', 'Upload/media IDs, reserved content version, part size/expiry', 'section_B', 'UPLOADING');
// Initialization retries reuse the reservation even if its draft was deleted.
// Target the upload request, bypassing the new-compose draft-creation steps.
const uploadRequest = records.find(record => record.section === 'A' && record.type === 'message' && record.text === 'POST /platforms/{platformId}/uploads');
if (!uploadRequest) throw new Error('Upload initialization request missing.');
handoff('A', 'Retry with the same idempotency key', sourceNodes.get(uploadRequest.line), 'Retry upload; skip draft creation');
handoff('E', '202 Media QUEUED', 'section_F', 'Outbox event due');
handoff('E', 'Missing or invalid parts', 'section_B', 'Creator supplies missing parts');
handoff('E', '503 Retry completion request', 'section_E', 'Client retries completion');
handoff('F', 'ACK and routing outcome accepted', 'section_G', 'Broker delivers accepted message');
handoff('H', 'Commit RETRYING, next-attempt time<br/>and retry outbox event atomically', 'section_F', 'Retry outbox due');
handoff('H', 'READY committed', 'section_J', 'If attached, review current draft');
handoff('K', 'Recover session and mark UPLOADING', 'section_B', 'Continue upload');
handoff('K', 'UPLOADING reopened for repair', 'section_B', 'Reopened: repair allowed');
handoff('K', 'Recover UPLOADED, quota S, job/outbox', 'section_F', 'Recovered outbox due');
handoff('L', 'Fence expired attempt and create retry transaction', 'section_F', 'Retry outbox due');
handoff('D', 'Cancellation accepted', 'section_L', 'Scheduled abort cleanup');
handoff('D', 'Upload cancelled only if ABORTED confirmed;<br/>otherwise cancellation accepted', 'section_L', 'Cleanup pending');
const batches = [...emittedControls.values()].find(control => control.record.section === 'B' && control.record.text === 'Each batch of required parts');
edge(batches.done, 'section_E', 'Parts ready; complete', true);
const missingParts = [...emittedControls.values()].find(control => control.record.section === 'C' && control.record.text === 'Each missing part');
edge(missingParts.done, 'section_E', 'Parts ready; complete', true);

// Prose surrounding the original diagram remains visible inside the flowchart.
const prose = lines.flatMap((line, index) => {
  if (line.startsWith('> **Status:**')) return [{ line: index + 1, text: line.slice(2).replace(/\*\*/g, '') + ' ' + lines[index + 1].replace(/^>\s*/, '') }];
  if (line.startsWith('- ')) return [{ line: index + 1, text: line.slice(2) }];
  return [];
});
node('RULES', 'scope', 'Creator Studio video upload.<br/>Browser → private IDCloudHost S3.<br/>API: authorization/upload state/jobs/recovery.<br/>Entitlement/HLS playback: separate lifecycle.', 'note');
node('RULES', 'actors', [...actors].map(([key, name]) => `${shortActors.get(key)} = ${name}`).join('<br/>'), 'note');
node('RULES', 'integrity', 'Opaque ETags.<br/>Worker SHA-256: canonical full-object integrity.<br/>ffprobe: media structure.<br/>Through publication; recovery for incomplete states.', 'note');
for (const record of prose) {
  const id = `prose${record.line}`;
  node('RULES', id, record.text, 'note');
}

// Remove only source-free Skip/Done presentation nodes with transparent exits.
// Do this after creating handoffs, so every incoming signal is retained.
const mappedNodes = new Set(sourceNodes.values());
const candidates = [...metadata.keys()].filter(id =>
  /^s\d+_(skip|done)$/.test(id) && !mappedNodes.has(id));
const compacted = compactControls(edgeTargets, candidates);
edgeTargets.splice(0, edgeTargets.length, ...compacted.edges);
edges.splice(0, edges.length, ...compacted.edges.map(renderEdge));
for (const id of compacted.removed) {
  const { group } = metadata.get(id);
  groups.set(group, groups.get(group).filter(definition =>
    definition.match(/^(\w+)[\[{(]/)?.[1] !== id));
  metadata.delete(id);
}

const responseCandidates = records.filter(record => record.type === 'message' &&
  record.from === 'A' && record.to === 'C').flatMap(record => {
  const id = sourceNodes.get(record.line);
  // Attached notes and ordered actions are context-specific and cannot be shared.
  return inlineNotes.has(id) || groupedSteps.has(id) ? [] :
    [{ id, key: JSON.stringify([record.section, record.from, record.to, record.text]) }];
});
const responses = shareTerminalResponses(edgeTargets, responseCandidates);
edgeTargets.splice(0, edgeTargets.length, ...responses.edges);
edges.splice(0, edges.length, ...responses.edges.map(renderEdge));
for (const [id, canonical] of responses.aliases) {
  const { group } = metadata.get(id);
  groups.set(group, groups.get(group).filter(definition =>
    definition.match(/^(\w+)[\[{(]/)?.[1] !== id));
  for (const [line, target] of sourceNodes) if (target === id) sourceNodes.set(line, canonical);
  metadata.delete(id);
}

const missing = records.filter(record => !covered.has(record.line));
if (missing.length) throw new Error(`Unrepresented source lines: ${missing.map(record => record.line).join(', ')}`);
const blocks = [];
const renderedDefinitions = new Map();
for (const [key, definitions] of groups) {
  const enriched = definitions.map(definition => {
    const id = definition.match(/^(\w+)[\[{(]/)?.[1];
    const result = inlineNotes.has(id)
      ? definition.replace(/"\]$/, `<br>${inlineNotes.get(id).map(escape).join('<br>')}"\]`)
      : definition;
    renderedDefinitions.set(id, result);
    return result;
  });
  // Subgraph IDs are presentation-only; source coverage retains every statement.
  blocks.push(`subgraph g${key}["${escape(key === 'RULES' ? 'Entry points, rules and deferred configuration' : titles.get(key))}"]`, ...enriched, 'end', '');
}
const hash = crypto.createHash('sha256').update(source.replace(/\r\n/g, '\n')).digest('hex');
const report = [...titles.keys()].map(letter => {
  const subset = records.filter(record => record.section === letter);
  return `| ${letter} | ${subset.filter(record => record.type === 'message').length} | ${subset.filter(record => record.type === 'note' || record.type === 'section').length} | ${subset.filter(record => !['message', 'note', 'section'].includes(record.type)).length} |`;
}).join('\n');
const header = `# Complete master video upload flowchart

[Overview and process index](README.md) · [Original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md) · [Source coverage](MASTER_FLOWCHART_COVERAGE.md)

IDCloudHost managed Object Storage is the selected S3-compatible service under the [infrastructure decision](README.md#intended-storage-provider). Account, endpoint, SDK and bucket configuration remain deferred; this provider choice does not resolve the [four open follow-up findings](README.md#open-follow-up-audit) or establish verified service behavior.

Follow-up finding 1 has an [exact part-size control](b-upload-parts.md#enforced-part-size-contract) specified; real S3/SDK qualification remains pending. New admission/initialization and part permissions fail closed until qualified. Finding 2 has an [atomic quota contract](a-initialize-upload.md#platform-quota-contract) specified; implementation and database acceptance tests are pending. Finding 3 has an [initialization-expiry contract](README.md#initialization-reservation-expiry-contract) specified; implementation and database/storage race tests are pending. Finding 4 has a [multipart cleanup completion contract](README.md#multipart-cleanup-completion-contract) specified; S3 qualification and runtime tests are pending. Multipart absence alone cannot finish cleanup or release quota.

G's quota deferral commits an independent future outbox event; F's existing due-event schedule dispatches it later. It does not claim a processing attempt or increment the count while waiting for quota.

One Mermaid flowchart contains every message, note, branch, loop, optional path, and parallel routine from the original sequence diagram. Actions use sender→receiver prefixes; a single actor prefix denotes a self-message. Notes use bracketed actor codes, including inside ordered nodes. The actor legend gives their full names and separates trusted coordinator W from isolated tools P. A–L are visual groups; H remains within G's concurrent processing attempt through the control-flow edges.

Solid arrows follow the original local control flow. Dotted arrows identify independent triggers, state-dependent handoffs, or cancellation signals. A response ends its request, not the entire lifecycle. Generated control labels use ?, Run, Done, Skip and Joined; the question-mark outcome nodes retain every source condition on their branch edges. Loop nodes display their source condition directly; a Done edge applies only when that condition is satisfied, never as a shortcut around outstanding work. D's cancellation and scheduled expiration have separate entry paths. Status polling, dispatch, reconciliation, and cleanup run independently. Notes supply context rather than additional executable operations.

The four earlier review resolutions cover saved-manifest completion recovery, storage rechecks and operator review, a shared attempt limit, and durable typed cleanup. See the [resolutions](README.md#review-concerns-and-resolutions). The later audit adds [initialization fencing](README.md#initialization-ownership-and-history), combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy), finding 4's [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract), finding 5's [completion-repair gate](README.md#completion-repair-and-manifest-generations), finding 6's [isolated media execution contract](README.md#isolated-media-execution-contract), finding 7's [session cleanup completion contract](README.md#session-cleanup-completion-contract), and finding 8's [draft/media association contract](README.md#draft-and-media-association-contract). All eight original findings are addressed at the specification level; implementation and runtime validation remain. The upload pipeline is not implemented yet.

This is intentionally a large reference chart. Use the README for the overview and the A–L pages for focused reading. Up to four consecutive actions share an ordered node, with actor and message text retained for each step. Decisions, loops and parallel joins remain explicit. Source-free Skip/Done nodes may be collapsed into successors while preserving conditions and dotted handoffs. Alternative terminal API responses with identical actor/text/context and continuation may share a node; each source occurrence and incoming branch remains mapped. Context-specific notes and local executable steps are never shared as response exits. Compact node IDs map to source lines in the coverage report; the coverage check verifies the conversion against the sequence diagram rather than against summaries.

\`\`\`mermaid
---
config:
  flowchart:
    nodeSpacing: 30
    rankSpacing: 40
---
flowchart TB
    classDef default fill:#eef6ff,stroke:#335d85,color:#152a40;
    classDef n fill:#fff9df,stroke:#b5a363,color:#3a3318;
    classDef d fill:#fff0df,stroke:#a76a2d,color:#442b15;
    classDef e fill:#e8f5ec,stroke:#477e55,color:#183b22;
    classDef c fill:#f0edf8,stroke:#7a6b9a,color:#32294b;
    classDef p fill:#e5f7f7,stroke:#367f7f,color:#174040;
`;
// Compact identifiers keep the complete chart under the default text-size limit.
// Replace tokens outside quoted labels only: source message text stays exact.
if (metadata.size > 26 * 26) throw new Error('Compact node ID capacity exceeded.');
// Frequently referenced nodes use one letter, then two; IDs carry no semantics.
const degrees = new Map([...metadata.keys()].map(id => [id, 0]));
for (const { from, to } of edgeTargets) {
  degrees.set(from, degrees.get(from) + 1); degrees.set(to, degrees.get(to) + 1);
}
const rankedIDs = [...metadata.keys()].sort((a, b) => degrees.get(b) - degrees.get(a));
const compactIDs = new Map(rankedIDs.map((id, index) => [id, index < 26
  ? String.fromCharCode(97 + index)
  : String.fromCharCode(97 + Math.floor((index - 26) / 26)) + String.fromCharCode(97 + (index - 26) % 26)]));
const styleNames = { note: 'n', decision: 'd', entry: 'e', control: 'c', parallel: 'p' };
const classStatements = Object.entries(styleNames).flatMap(([style, name]) => {
  const ids = [...metadata].filter(([, value]) => value.style === style).map(([id]) => id);
  return ids.length ? [`class ${ids.join(',')} ${name};`] : [];
});
const diagram = `${blocks.join('\n')}\n${edges.join('\n')}\n${classStatements.join('\n')}`.replace(/"[^"]*"|\b[A-Za-z_]\w*\b/g,
  token => token.startsWith('"') ? token : compactIDs.get(token) ?? token);
const markdown = `${header}\n${diagram}\n\`\`\`\n\n## Rebuild or verify\n\nRun \`node video-upload-lifecycle/scripts/build-master-flowchart.mjs\` from the repository root to regenerate this chart and its coverage report. Add \`--check\` to verify both files without changing them. The generator rejects unrecognized syntax, undefined participants, unmatched control blocks, missing process letters, missing handoff targets, or uncovered source statements. It also checks every lifecycle Mermaid block's text limit and sequence semicolon encoding before writing artifacts. See the [render verification and reproduction commands](DIAGRAM_RENDER_CHECK.md) for the separate pinned-browser SVG smoke test.\n`;
for (const record of records.filter(value => value.type !== 'end')) {
  if (!markdown.includes(escape(record.text))) throw new Error(`Source content not present in flowchart: L${record.line}`);
  if (['message', 'note', 'section'].includes(record.type) &&
      !renderedDefinitions.get(sourceNodes.get(record.line))?.includes(escape(record.text))) {
    throw new Error(`Source statement missing from its mapped node: L${record.line}`);
  }
}
for (const { from, to } of edgeTargets) {
  if (!metadata.has(from) || !metadata.has(to)) throw new Error(`Undefined edge endpoint: ${from} -> ${to}`);
}
const mermaidText = markdown.match(/```mermaid\n([\s\S]*?)```/)[1];
if (edges.length >= 500 || mermaidText.length >= MAX_DIAGRAM_TEXT) throw new Error(`Full diagram exceeds standard Mermaid size limits: ${edges.length} edges, ${mermaidText.length} characters.`);
// Validate every lifecycle block, not just the generated master. Validate the
// new master in memory before writing either generated artifact.
const diagramChecks = checkDiagramText(markdown, 'MASTER_FLOWCHART.md');
for (const filename of markdownFiles(directory).filter(name => name !== path.join(directory, 'MASTER_FLOWCHART.md'))) {
  diagramChecks.push(...checkDiagramText(fs.readFileSync(filename, 'utf8'), path.relative(directory, filename)));
}
const nodeSourceMap = [...compactIDs].map(([original, compact]) => {
  const sourceLines = [...sourceNodes].filter(([, id]) => id === original).map(([line]) => `L${line}`);
  return `| ${compact} | ${sourceLines.join(', ') || 'Synthetic control, trigger, or scope node'} |`;
}).join('\n');
const coverage = `# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

IDCloudHost managed Object Storage is the selected service; endpoint/SDK/bucket configuration and guarantees remain unverified. See the [provider decision](README.md#intended-storage-provider). The [four follow-up findings](README.md#open-follow-up-audit) remain open.

The [enforced part-size contract](b-upload-parts.md#enforced-part-size-contract) specifies follow-up finding 1's control, not a verified S3 mechanism. Qualification is pending. Finding 2 has an [atomic quota contract](a-initialize-upload.md#platform-quota-contract) specified; implementation/database tests are pending. Finding 3 has an [initialization-expiry contract](README.md#initialization-reservation-expiry-contract) specified; implementation/database/storage race tests are pending. Finding 4 has a [multipart cleanup completion contract](README.md#multipart-cleanup-completion-contract) specified; S3 qualification/runtime tests are pending. Absence alone never proves multipart cleanup complete.

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant codes identify actors and map to full names in the legend; closing \`end\` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): \`${hash}\`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
${report}

Total: **${records.length} source statements represented**, **${covered.size} checked**, **0 omitted**. Flowchart: **${[...groups.values()].reduce((sum, values) => sum + values.filter(value => !value.trimStart().startsWith('%%')).length, 0)} nodes**, **${edges.length} edges**. **${groupedSteps.size} ordered nodes** group consecutive actions without crossing control or handoff boundaries. Shared rules, scope, status, checksum responsibilities, and all deferred configuration choices also appear inside the flowchart.

This is a content and structure check, not proof that the proposed architecture is correct or implemented. The source includes the four earlier [review resolutions](README.md#review-concerns-and-resolutions), the later [initialization-fencing contract](README.md#initialization-ownership-and-history), combined findings 2/3's [worker recovery and delivery policy](README.md#worker-failure-and-delivery-policy), finding 4's [abandoned output cleanup contract](README.md#abandoned-output-cleanup-contract), finding 5's [completion-repair gate](README.md#completion-repair-and-manifest-generations), finding 6's [isolated media execution contract](README.md#isolated-media-execution-contract), finding 7's [session cleanup completion contract](README.md#session-cleanup-completion-contract), and finding 8's [draft/media association contract](README.md#draft-and-media-association-contract). All eight original findings are addressed at the specification level; implementation and runtime validation remain.

Verify with \`node video-upload-lifecycle/scripts/build-master-flowchart.mjs --check\`.

## Compact node source map

These identifiers are rendering details and may change after regeneration. Line numbers refer to VIDEO_UPLOAD_LIFECYCLE.md; several source actions can share one ordered node.

| Chart node | Source lines or purpose |
| --- | --- |
${nodeSourceMap}
`;
for (const [name, content] of [['MASTER_FLOWCHART.md', markdown], ['MASTER_FLOWCHART_COVERAGE.md', coverage]]) {
  const filename = path.join(directory, name);
  if (process.argv.includes('--check')) {
    if (!fs.existsSync(filename) || fs.readFileSync(filename, 'utf8').replace(/\r\n/g, '\n') !== content) throw new Error(`${name} differs from the source-derived output.`);
  } else fs.writeFileSync(filename, content);
}
console.log(`${process.argv.includes('--check') ? 'Verified' : 'Generated'}: ${records.length} source statements, ${edges.length} edges, all A–L processes, no omissions.`);
