# Lifecycle diagram verification

[Overview](README.md) · [Original sequence](VIDEO_UPLOAD_LIFECYCLE.md) · [Master chart](MASTER_FLOWCHART.md)

Verified on **2026-12-30** after the IDCloudHost managed-storage documentation update, with Mermaid **11.12.0**, Playwright **1.62.1** and headless Microsoft Edge **159.0.4402.78**. All **47 Mermaid blocks** parsed and rendered to nonempty, well-formed standalone SVGs. Render settings retained `securityLevel: strict`, `maxTextSize: 50000` and `maxEdges: 500`; no limit was raised.

| Full diagram | Input characters, LF normalized | Input SHA-256 |
| --- | ---: | --- |
| Original sequence | 49,626 | `1608c7a995a5b071aca78656bb0febf2321eecbeedd157da7e23e262a0e45e49` |
| Master flowchart | 49,974 | `48e2ad42bf392c3e698a8ffa5c00c85add05afdf75f5aea9c86c53ac6be89563` |

The master has 498 edges and remains close to its guards. Later edits must pass these checks again; this record does not reserve additional rendering capacity or establish compatibility with every viewer/version.

R4 reduced the sequence's four-space nesting to two spaces and encoded literal semicolons as `#59;`, as required by [Mermaid sequence syntax](https://mermaid.js.org/syntax/sequenceDiagram.html#entity-codes-to-escape-characters). The converter decodes that notation when building the flowchart. Parsed participants, messages, notes, branch conditions and control structure were compared against the R3 source and remained identical; 771 statements remain represented. The content hash changes because formatting/encoding changes, not because workflow rules changed.

The 2026-12-30 refresh changes the storage actor to `IDCloudHost S3` and aligns the scope/deferred-configuration labels with the managed service. The canonical sequence body otherwise matches its pre-change source; workflow messages, guards and control structure are unchanged. The regenerated master still represents all 771 source statements with 498 edges. The provider choice does not establish storage qualification.

## Repeat the checks

From the repository root, run the generator and its regression tests:

```text
node --test video-upload-lifecycle/scripts/compact-controls.test.mjs video-upload-lifecycle/scripts/diagram-limits.test.mjs
node video-upload-lifecycle/scripts/build-master-flowchart.mjs --check
```

The generator validates every Mermaid block in lifecycle Markdown, including the original sequence and the newly generated master before writing either artifact. Text must stay strictly below 50,000 characters; the master must stay below 500 edges. It rejects unclosed Mermaid fences and unencoded sequence semicolons. These checks alone do not execute Mermaid's renderer.

For actual SVG rendering, install the pinned tools outside the repository and supply an existing Chromium-compatible executable. For example, in PowerShell with Node/pnpm available:

```powershell
$diagramTools = Join-Path ([System.IO.Path]::GetTempPath()) 'ekstra-mermaid-tools'
pnpm --dir $diagramTools add --ignore-scripts --save-exact mermaid@11.12.0 playwright@1.62.1
node video-upload-lifecycle/scripts/render-diagrams.mjs --modules (Join-Path $diagramTools 'node_modules') --browser 'C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe'
```

The script renders all blocks with a fresh headless browser profile, serving only installed Mermaid assets over a temporary loopback server. Its default output is a new temporary directory; optional `--output` must stay outside the repository and installed modules. It writes SVGs and `report.json` containing tool versions, input hashes, sizes and nonempty SVG geometry. Browser DOM is XML-serialized so HTML-style line breaks in labels become valid standalone SVG markup. Startup and each render have bounded timeouts; the browser/server close afterward. No application dependencies or pipeline runtime are installed by these commands.

This verifies diagram syntax/export under the recorded toolchain. PostgreSQL/IDCloudHost Object Storage workflow acceptance, native-media isolation enforcement and production configuration remain separate, unexecuted requirements.
