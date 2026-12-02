# Master flowchart source coverage

[Full flowchart](MASTER_FLOWCHART.md) · [Original source](VIDEO_UPLOAD_LIFECYCLE.md)

This report is generated from the original sequence diagram. It verifies that every nonblank message, note, section marker, and control statement has a corresponding node, edge label, or matched control structure in the full flowchart. Participant declarations become actor names; closing `end` statements close their original control structures. Additional dotted handoffs connect the independently entered processes without making their execution sequential.

Original source SHA-256 (LF normalized): `a0c2a183e6b6c0b875fc22da9d03f4d920c3919d97d0267b62d18b4a1550979c`.

| Process | Messages | Notes and section markers | Control statements, including branches and ends |
| --- | ---: | ---: | ---: |
| A | 46 | 7 | 25 |
| B | 15 | 5 | 13 |
| C | 20 | 6 | 9 |
| D | 34 | 5 | 21 |
| E | 66 | 9 | 44 |
| F | 12 | 3 | 10 |
| G | 30 | 12 | 21 |
| H | 31 | 7 | 19 |
| I | 7 | 1 | 5 |
| J | 10 | 1 | 7 |
| K | 60 | 9 | 48 |
| L | 33 | 8 | 26 |

Total: **690 source statements represented**, **690 checked**, **0 omitted**. Flowchart: **367 nodes**, **456 edges**. **83 ordered nodes** group consecutive actions without crossing control or handoff boundaries. Shared rules, scope, status, checksum responsibilities, and all deferred configuration choices also appear inside the flowchart.

This is a content and structure check, not proof that the proposed architecture is correct or implemented. The source now includes the four [review resolutions](README.md#review-concerns-and-resolutions).

Verify with `node video-upload-lifecycle/scripts/build-master-flowchart.mjs --check`.
