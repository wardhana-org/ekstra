import fs from 'node:fs';
import path from 'node:path';
import os from 'node:os';
import http from 'node:http';
import crypto from 'node:crypto';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { checkDiagramText, markdownFiles, mermaidBlocks, MAX_DIAGRAM_TEXT } from './diagram-limits.mjs';

const options = new Map();
for (let i = 2; i < process.argv.length; i += 2) {
  if (!['--modules', '--browser', '--output'].includes(process.argv[i]) || !process.argv[i + 1]) {
    throw new Error('Usage: node render-diagrams.mjs --modules <node_modules> --browser <Chromium executable> [--output <directory>]');
  }
  options.set(process.argv[i], path.resolve(process.argv[i + 1]));
}
if (!options.has('--modules') || !options.has('--browser')) throw new Error('--modules and --browser are required.');
const modules = options.get('--modules');
const mermaidDirectory = path.join(modules, 'mermaid');
const mermaidVersion = JSON.parse(fs.readFileSync(path.join(mermaidDirectory, 'package.json'), 'utf8')).version;
const playwrightVersion = JSON.parse(fs.readFileSync(path.join(modules, 'playwright/package.json'), 'utf8')).version;
if (mermaidVersion !== '11.12.0') throw new Error('The documented smoke-render baseline requires mermaid@11.12.0.');
console.log(`Loading Mermaid ${mermaidVersion} / Playwright ${playwrightVersion}`);
const { chromium } = await import(pathToFileURL(path.join(modules, 'playwright/index.mjs')).href);
const directory = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const output = options.get('--output') ?? fs.mkdtempSync(path.join(os.tmpdir(), 'ekstra-mermaid-'));
// Keep artifacts away from tracked documentation, sources and installed modules.
const within = (parent, child) => {
  const relative = path.relative(parent, child);
  return relative === '' || (relative !== '..' && !relative.startsWith('..' + path.sep) && !path.isAbsolute(relative));
};
if (within(path.resolve(directory, '..'), output) || within(modules, output)) {
  throw new Error('Render output must be outside the repository and installed modules.');
}
fs.mkdirSync(output, { recursive: true });
const blocks = markdownFiles(directory).flatMap(filename => {
  const markdown = fs.readFileSync(filename, 'utf8');
  const relative = path.relative(directory, filename);
  checkDiagramText(markdown, relative);
  return mermaidBlocks(markdown, relative);
});
const assets = path.join(mermaidDirectory, 'dist');
const html = '<!doctype html><html><body><div id="root"></div><script type="module">import mermaid from "/mermaid.esm.min.mjs"; window.mermaid = mermaid;</script></body></html>';
const server = http.createServer(async (request, response) => {
  try {
    const pathname = decodeURIComponent(new URL(request.url, 'http://localhost').pathname);
    if (pathname === '/') { response.setHeader('Content-Type', 'text/html'); response.end(html); return; }
    const filename = path.resolve(assets, '.' + pathname);
    if (!within(assets, filename)) { response.writeHead(403).end(); return; }
    const body = await fs.promises.readFile(filename);
    response.setHeader('Content-Type', /\.m?js$/.test(filename) ? 'text/javascript' : 'application/octet-stream');
    response.end(body);
  } catch { response.writeHead(404).end(); }
});
await new Promise((resolve, reject) => { server.once('error', reject); server.listen(0, '127.0.0.1', resolve); });
let browser;
const results = [];
try {
  console.log(`Launching headless Chromium for ${blocks.length} diagrams`);
  browser = await chromium.launch({ executablePath: options.get('--browser'), headless: true, chromiumSandbox: true, timeout: 30000 });
  console.log(`Browser: ${browser.version()}`);
  const page = await browser.newPage();
  await page.goto(`http://127.0.0.1:${server.address().port}/`, { timeout: 30000 });
  await page.waitForFunction(() => Boolean(window.mermaid), undefined, { timeout: 30000 });
  await page.evaluate(() => window.mermaid.initialize({
    startOnLoad: false, securityLevel: 'strict', maxTextSize: 50000, maxEdges: 500,
  }));
  for (const [index, block] of blocks.entries()) {
    console.log(`Rendering ${block.filename} block ${block.block}`);
    const rendered = await Promise.race([
      page.evaluate(async ({ text, index }) => {
        await window.mermaid.parse(text);
        const root = document.getElementById('root'); root.replaceChildren();
        const { svg } = await window.mermaid.render('diagram' + index, text, root);
        // Mermaid's HTML labels can contain HTML-style <br> tags. Export the
        // rendered DOM with XMLSerializer so the standalone SVG is well-formed.
        const host = document.createElement('div'); host.innerHTML = svg;
        root.replaceChildren(host);
        const renderedElement = host.querySelector('svg');
        if (!renderedElement) throw new Error('No rendered SVG element.');
        if (renderedElement.textContent.includes('#59;')) throw new Error('Sequence semicolon encoding leaked into displayed text.');
        const exported = new XMLSerializer().serializeToString(renderedElement);
        const xml = new DOMParser().parseFromString(exported, 'image/svg+xml');
        const element = xml.documentElement;
        const viewBox = (element.getAttribute('viewBox') ?? '').trim().split(/\s+/).map(Number);
        if (element.localName !== 'svg' || xml.querySelector('parsererror') ||
            viewBox.length !== 4 || !viewBox.every(Number.isFinite) || viewBox[2] <= 0 || viewBox[3] <= 0) {
          throw new Error(`Invalid SVG: root=${element.localName}, viewBox=${element.getAttribute('viewBox')}, XML=${xml.querySelector('parsererror')?.textContent.slice(0, 350) ?? 'valid'}`);
        }
        return { svg: exported, viewBox };
      }, { text: block.text, index }),
      new Promise((_, reject) => {
        const timer = setTimeout(() => reject(new Error('Render exceeded 60 seconds.')), 60000);
        timer.unref();
      }),
    ]).catch(error => { throw new Error(`${block.filename} block ${block.block}: ${error.message}`); });
    const artifact = `${index + 1}-${path.basename(block.filename, '.md')}-${block.block}.svg`;
    fs.writeFileSync(path.join(output, artifact), rendered.svg);
    const result = { file: block.filename, block: block.block, characters: block.text.length,
      sha256: crypto.createHash('sha256').update(block.text).digest('hex'),
      viewBox: rendered.viewBox, svgBytes: Buffer.byteLength(rendered.svg), artifact };
    results.push(result);
    console.log(`Rendered ${block.filename} block ${block.block}: ${result.characters} characters, ${result.svgBytes} SVG bytes`);
  }
  const report = { mermaidVersion, playwrightVersion, browserVersion: browser.version(),
    maxTextSize: MAX_DIAGRAM_TEXT, maxEdges: 500, results };
  fs.writeFileSync(path.join(output, 'report.json'), JSON.stringify(report, null, 2) + '\n');
  console.log(`Rendered ${results.length} diagrams. Report and SVGs: ${output}`);
} finally {
  if (browser) await browser.close();
  server.closeAllConnections();
  await new Promise(resolve => server.close(resolve));
}
