import assert from 'node:assert/strict';
import test from 'node:test';
import { checkDiagramText, decodeSequenceText, MAX_DIAGRAM_TEXT, mermaidBlocks } from './diagram-limits.mjs';

const fence = text => '```mermaid\n' + text + '\n```\n';

test('every Mermaid block is checked, including a later oversized block', () => {
  const first = fence('flowchart TD\n A-->B');
  assert.equal(checkDiagramText(first + fence('sequenceDiagram'), 'sample.md').length, 2);
  assert.throws(() => checkDiagramText(first + fence('x'.repeat(MAX_DIAGRAM_TEXT)), 'source.md'),
    /source.md: Mermaid block 2/);
});

test('the existing strict boundary is enforced without a configurable override', () => {
  assert.equal(checkDiagramText(fence('x'.repeat(MAX_DIAGRAM_TEXT - 2)), 'small.md')[0].characters, MAX_DIAGRAM_TEXT - 1);
  assert.throws(() => checkDiagramText(fence('x'.repeat(MAX_DIAGRAM_TEXT - 1)), 'limit.md'), /below 50000/);
});

test('line endings normalize while source text and non-Mermaid fences are preserved', () => {
  const body = 'flowchart TD\n A["quoted input"]-->B';
  assert.equal(mermaidBlocks(fence(body).replaceAll('\n', '\r\n'), 'windows.md')[0].text, body + '\n');
  assert.equal(checkDiagramText('```text\nplain\n```\n', 'plain.md').length, 0);
});

test('an unclosed Mermaid block cannot silently escape validation', () => {
  assert.throws(() => mermaidBlocks('```mermaid\nflowchart TD', 'broken.md'), /unclosed Mermaid fence/);
});

test('sequence semicolon entities preserve displayed message and branch text', () => {
  assert.equal(decodeSequenceText('A->>D: Persist#59; resolve unknown'), 'A->>D: Persist; resolve unknown');
  assert.equal(decodeSequenceText('else No#59; preserve state'), 'else No; preserve state');
});

test('sequence statement separators cannot masquerade as literal message text', () => {
  assert.throws(() => checkDiagramText(fence('sequenceDiagram\n A->>B: First; second'), 'sequence.md'), /encode literal semicolons/);
  assert.equal(checkDiagramText(fence('sequenceDiagram\n A->>B: First#59; second #9829;'), 'escaped.md').length, 1);
  assert.equal(checkDiagramText(fence('flowchart TD\n A["First; second"]'), 'flow.md').length, 1);
});
