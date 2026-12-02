import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import { fileURLToPath } from 'node:url';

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
  const text = lines[index].trim();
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

const groups = new Map(['RULES', ...titles.keys()].map(key => [key, []]));
const edges = [];
const covered = new Set();
const sourceNodes = new Map();
const emittedControls = new Map();
const metadata = new Map();
const inlineNotes = new Map();
const shortActors = new Map([['C', 'Browser'], ['A', 'API'], ['D', 'DB'], ['S', 'S3'], ['O', 'Dispatcher'], ['Q', 'RabbitMQ'], ['W', 'Worker']]);
const escape = value => value.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/&lt;br\s*\/?&gt;/g, '<br/>');
const port = (id, label) => ({ id, label });
function node(group, id, label, style = 'action', shape = 'box') {
  const safe = escape(label);
  const definition = shape === 'diamond' ? `${id}{"${safe}"}` : shape === 'pill' ? `${id}(["${safe}"])` : `${id}["${safe}"]`;
  groups.get(group).push(`${definition}${style === 'action' ? '' : `:::${style}`}`);
  metadata.set(id, { style, group });
  return id;
}
function edge(from, to, label = '', dotted = false) {
  edges.push(`${from} ${dotted ? '-.' : '-->'}${label ? (dotted ? ` "${escape(label)}" .->` : `|"${escape(label)}"|`) : (dotted ? '->' : '')} ${to}`);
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
    if (record.type === 'message') label = `${shortActors.get(record.from)} → ${shortActors.get(record.to)}<br/>${label}`;
    if (record.type === 'note') {
      label = `Note (${record.actors.split(',').map(actor => shortActors.get(actor)).join('/')}): ${label}`;
      if (incoming.length === 1 && !incoming[0].label && metadata.get(incoming[0].id)?.style === 'action') {
        const target = incoming[0].id;
        inlineNotes.set(target, [...(inlineNotes.get(target) || []), label]);
        sourceNodes.set(record.line, target);
        return incoming;
      }
    }
    node(record.section, id, label, record.type === 'note' ? 'note' : record.type === 'section' ? 'entry' : 'action', record.type === 'section' ? 'pill' : 'box');
    connect(incoming, id);
    return [port(id)];
  }
  if (record.type === 'alt') {
    node(record.section, id, 'Outcome?', 'decision', 'diamond');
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
    const skip = synthetic(record, 'skip', 'Optional path not taken');
    edge(id, skip, 'No');
    const tails = emitList(record.branches[0].children, [port(id, 'Yes')]);
    covered.add(record.endLine); sourceNodes.set(record.endLine, id);
    return [...tails, port(skip)];
  }
  if (record.type === 'loop') {
    node(record.section, id, `Loop: ${record.text}`, 'decision', 'diamond'); connect(incoming, id);
    const done = synthetic(record, 'done', 'Loop finished');
    edge(id, done, 'Finished');
    const tails = emitList(record.branches[0].children, [port(id, 'Run / continue')]);
    for (const tail of tails) edge(tail.id, id, 'Recheck');
    covered.add(record.endLine); sourceNodes.set(record.endLine, id);
    emittedControls.set(record.line, { id, done, record });
    return [port(done)];
  }
  if (record.type === 'par') {
    node(record.section, id, 'Run both routines concurrently', 'parallel', 'pill'); connect(incoming, id);
    const join = synthetic(record, 'join', 'Both routines ended', 'parallel');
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

const browser = node('RULES', 'browser', 'Independent creator actions<br/>Start, resume, cancel, complete, poll, or publish', 'entry', 'pill');
const scheduler = node('RULES', 'scheduler', 'Independent schedules<br/>Outbox dispatch, upload reconciliation, processing recovery', 'entry', 'pill');
for (const [letter, condition] of [['A', 'New upload'], ['C', 'Interrupted upload selected'], ['D', 'Creator requests cancellation'], ['E', 'Creator submits completion'], ['I', 'Creator views media progress'], ['J', 'Creator requests publication']]) edge(browser, `section_${letter}`, condition, true);
// Expiration also has its own scheduled entry; neither D path follows the other.
edge(scheduler, 'section_D', 'Scheduled expiration', true);
for (const letter of ['F', 'K', 'L']) edge(scheduler, `section_${letter}`, 'Due work', true);

function handoff(sectionName, text, destination, label) {
  const matches = records.filter(record => record.section === sectionName && record.type === 'message' && record.text === text);
  if (!matches.length) throw new Error(`Handoff source missing: ${sectionName}: ${text}`);
  for (const record of matches) edge(sourceNodes.get(record.line), destination, label, true);
}
handoff('A', 'Upload ID, part size, expiry', 'section_B', 'New UPLOADING session');
handoff('A', 'Retry with the same idempotency key', 'section_A', 'Creator retries same key');
handoff('E', '202 Media QUEUED', 'section_F', 'Outbox event becomes due');
handoff('E', 'Missing or invalid parts', 'section_B', 'Creator supplies missing parts');
handoff('E', '503 Retry completion request', 'section_E', 'Client retries completion');
handoff('F', 'ACK and routing outcome accepted', 'section_G', 'Accepted message delivered asynchronously');
handoff('H', 'Commit RETRYING, next-attempt time<br/>and retry outbox event atomically', 'section_F', 'Retry outbox event becomes due');
handoff('H', 'READY committed', 'section_J', 'Creator reviews and chooses publication');
handoff('K', 'Recover session and mark UPLOADING', 'section_B', 'Creator continues upload');
handoff('K', 'Recover UPLOADED, job and outbox', 'section_F', 'Recovered outbox event becomes due');
handoff('L', 'Fence expired attempt and create retry transaction', 'section_F', 'Retry outbox event becomes due');
handoff('D', 'Cancellation accepted', 'section_L', 'Scheduled pending-abort cleanup');
const batches = [...emittedControls.values()].find(control => control.record.section === 'B' && control.record.text === 'Each batch of required parts');
edge(batches.done, 'section_E', 'All required parts uploaded and creator completes', true);
const missingParts = [...emittedControls.values()].find(control => control.record.section === 'C' && control.record.text === 'Each missing part');
edge(missingParts.done, 'section_E', 'All required parts uploaded and creator completes', true);

// Prose surrounding the original diagram remains visible inside the flowchart.
const prose = lines.flatMap((line, index) => {
  if (line.startsWith('> **Status:**')) return [{ line: index + 1, text: line.slice(2).replace(/\*\*/g, '') + ' ' + lines[index + 1].replace(/^>\s*/, '') }];
  if (line.startsWith('- ')) return [{ line: index + 1, text: line.slice(2) }];
  return [];
});
node('RULES', 'scope', 'Creator uploads the original from web Creator Studio.<br/>Browser transfers parts directly to private S3-compatible storage.<br/>API owns authorization, upload state, jobs, and recovery.<br/>Member entitlement checks and HLS playback are a separate lifecycle.', 'note');
node('RULES', 'actors', [...actors].map(([key, name]) => `${shortActors.get(key)} = ${name}`).join('<br/>'), 'note');
node('RULES', 'integrity', 'Multipart ETags are opaque identifiers.<br/>Worker-calculated SHA-256 is canonical full-object integrity.<br/>ffprobe validates media structure.<br/>Lifecycle reaches publication; scheduled recovery is intended to cover incomplete states.', 'note');
for (const record of prose) {
  const id = `prose${record.line}`;
  node('RULES', id, record.text, 'note');
}

const missing = records.filter(record => !covered.has(record.line));
if (missing.length) throw new Error(`Unrepresented source lines: ${missing.map(record => record.line).join(', ')}`);
const blocks = [];
for (const [key, definitions] of groups) {
  const enriched = definitions.map(definition => {
    const id = definition.match(/^(\w+)[\[{(]/)?.[1];
    if (!inlineNotes.has(id)) return definition;
    return definition.replace(/"\]$/, `<br/><br/>${inlineNotes.get(id).map(escape).join('<br/>')}"\]`);
  });
  blocks.push(`subgraph process_${key}["${escape(key === 'RULES' ? 'Entry points, shared rules, and deferred configuration' : titles.get(key))}"]`, ...enriched, 'end', '');
}
const hash = crypto.createHash('sha256').update(source.replace(/\r\n/g, '\n')).digest('hex');
const report = [...titles.keys()].map(letter => {
  const subset = records.filter(record => record.section === letter);
  return `| ${letter} | ${subset.filter(record => record.type === 'message').length} | ${subset.filter(record => record.type === 'note' || record.type === 'section').length} | ${subset.filter(record => !['message', 'note', 'section'].includes(record.type)).length} |`;
}).join('\n');
const header = `# Complete master video upload flowchart

[Overview and process index](README.md) · [Original sequence diagram](VIDEO_UPLOAD_LIFECYCLE.md) · [Source coverage](MASTER_FLOWCHART_COVERAGE.md)

One Mermaid flowchart contains every message, note, branch, loop, optional path, and parallel routine from the original sequence diagram. Actor names on action nodes retain who sends each request or response. A–L are visual groups; H remains within G's concurrent processing attempt through the control-flow edges.

Solid arrows follow the original local control flow. Dotted arrows identify independent triggers, state-dependent handoffs, or cancellation signals. A response ends its request, not the entire lifecycle. A loop's finished edge applies only when its stated condition is satisfied; it is not a shortcut around outstanding work. D's cancellation and scheduled expiration have separate entry paths. Status polling, dispatch, reconciliation, and cleanup run independently. Notes supply context rather than additional executable operations.

The existing four review concerns are deliberately retained. In particular, K still preserves an existing multipart upload without explicitly resuming completion, and L still lacks the proposed retry-limit and failed-original deletion branches. See the [review-concern index](README.md#open-review-concerns). No proposed fix is silently inserted.

This is intentionally a large reference chart. Use the README for the overview and the A–L pages for focused reading. Source node IDs use the original line number (for example, \`s27\`), and the coverage check below verifies the conversion against the original rather than against the summaries.

\`\`\`mermaid
---
config:
  flowchart:
    nodeSpacing: 30
    rankSpacing: 40
---
flowchart TB
    classDef default fill:#eef6ff,stroke:#335d85,color:#152a40;
    classDef note fill:#fff9df,stroke:#b5a363,color:#3a3318;
    classDef decision fill:#fff0df,stroke:#a76a2d,color:#442b15;
    classDef entry fill:#e8f5ec,stroke:#477e55,color:#183b22;
    classDef control fill:#f0edf8,stroke:#7a6b9a,color:#32294b;
    classDef parallel fill:#e5f7f7,stroke:#367f7f,color:#174040;
`;
const markdown = `${header}\n${blocks.join('\n')}\n${edges.join('\n')}\n\`\`\`\n\n## Rebuild or verify\n\nRun \`node video-upload-lifecycle/scripts/build-master-flowchart.mjs\` from the repository root to regenerate this chart and its coverage report. Add \`--check\` to verify both files without changing them. The generator rejects unrecognized syntax, unmatched control blocks, missing process letters, missing handoff targets, or uncovered source statements.\n`;
for (const record of records.filter(value => value.type !== 'end')) {
  if (!markdown.includes(escape(record.text))) throw new Error(`Source content not present in flowchart: L${record.line}`);
}
const mermaidText = markdown.match(/```mermaid\n([\s\S]*?)```/)[1];
if (edges.length >= 500 || mermaidText.length >= 50000) throw new Error('Full diagram exceeds standard Mermaid size limits.');
const coverage = `# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant declarations become actor names; closing \`end\` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): \`${hash}\`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
${report}

Total: **${records.length} source statements represented**, **${covered.size} checked**, **0 omitted**. Flowchart: **${[...groups.values()].reduce((sum, values) => sum + values.filter(value => !value.trimStart().startsWith('%%')).length, 0)} nodes**, **${edges.length} edges**. The shared storage-lookup note is included in the shared-rules group. The original surrounding scope, status, checksum responsibilities, and four deferred configuration choices also appear inside the flowchart.

This is a content and structure check, not proof that the proposed architecture is correct or implemented. The four previously identified concerns remain unchanged.

Verify with \`node video-upload-lifecycle/scripts/build-master-flowchart.mjs --check\`.
`;
for (const [name, content] of [['MASTER_FLOWCHART.md', markdown], ['MASTER_FLOWCHART_COVERAGE.md', coverage]]) {
  const filename = path.join(directory, name);
  if (process.argv.includes('--check')) {
    if (!fs.existsSync(filename) || fs.readFileSync(filename, 'utf8').replace(/\r\n/g, '\n') !== content) throw new Error(`${name} differs from the source-derived output.`);
  } else fs.writeFileSync(filename, content);
}
console.log(`${process.argv.includes('--check') ? 'Verified' : 'Generated'}: ${records.length} source statements, ${edges.length} edges, all A–L processes, no omissions.`);
