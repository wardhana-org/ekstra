import fs from 'node:fs';
import path from 'node:path';

export const MAX_DIAGRAM_TEXT = 50000;

// Sequence syntax uses #59; for a displayed semicolon, which would otherwise
// terminate a statement. The flowchart generator retains its decoded meaning.
export const decodeSequenceText = text => text.replaceAll('#59;', ';');

export function markdownFiles(directory) {
  return fs.readdirSync(directory, { withFileTypes: true }).flatMap(entry => {
    const filename = path.join(directory, entry.name);
    return entry.isDirectory() ? markdownFiles(filename) :
      entry.isFile() && entry.name.endsWith('.md') ? [filename] : [];
  }).sort();
}

export function mermaidBlocks(markdown, filename) {
  const blocks = [];
  let body = null;
  for (const line of markdown.split(/\r?\n/)) {
    if (body === null) {
      if (line.trim() === '```mermaid') body = [];
    } else if (line.trim() === '```') {
      blocks.push({ filename, block: blocks.length + 1, text: body.join('\n') + '\n' });
      body = null;
    } else body.push(line);
  }
  if (body !== null) throw new Error(`${filename}: unclosed Mermaid fence.`);
  return blocks;
}

export function checkDiagramText(markdown, filename) {
  return mermaidBlocks(markdown, filename).map(({ text, ...block }) => {
    if (text.length >= MAX_DIAGRAM_TEXT) {
      throw new Error(`${filename}: Mermaid block ${block.block} has ${text.length} characters; must be below ${MAX_DIAGRAM_TEXT}.`);
    }
    if (/^\s*sequenceDiagram\b/.test(text) && text.replace(/#(?:\d+|[A-Za-z][\w]*);/g, '').includes(';')) {
      throw new Error(`${filename}: sequence block ${block.block} must encode literal semicolons as #59;.`);
    }
    return { ...block, characters: text.length };
  });
}
