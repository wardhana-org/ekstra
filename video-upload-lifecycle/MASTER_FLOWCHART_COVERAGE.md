# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant declarations become actor names; closing `end` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): `729f1907b263a387672d1939c1f04493092ee53a842041a1e29d0195007b7e6d`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
| A | 45 | 7 | 25 |
| B | 15 | 5 | 13 |
| C | 20 | 6 | 9 |
| D | 34 | 5 | 21 |
| E | 50 | 13 | 33 |
| F | 12 | 3 | 10 |
| G | 26 | 12 | 16 |
| H | 31 | 7 | 19 |
| I | 7 | 1 | 5 |
| J | 10 | 1 | 7 |
| K | 32 | 6 | 29 |
| L | 23 | 6 | 13 |

Total: **578 source statements represented**, **578 checked**, **0 omitted**. Flowchart: **426 nodes**, **499 edges**. The shared storage-lookup note is included in the shared-rules group. The original surrounding scope, status, checksum responsibilities, and four deferred configuration choices also appear inside the flowchart.

This is a content and structure check, not proof that the proposed architecture is correct or implemented. The four previously identified concerns remain unchanged.

Verify with `node video-upload-lifecycle/scripts/build-master-flowchart.mjs --check`.
