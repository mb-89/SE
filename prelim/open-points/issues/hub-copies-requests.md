---
template: work-item
template_version: 2
kind: defect
element: Hub
serves: [Q8]
blocked_by: 
where: ["se/internal/hub/", "se/internal/msg/"]
refs: ["ch5/i2/hub-faults.md"]
corrects:
inherited:
guidance: [work agent, Go code, boundary rules]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: nothing
design_model:
implementation_model:
estimate_min: 90
---
# No program on the hub can keep a copy of another project's requests

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Written from the open points of 28 and 29 December. |

## Overview

**What was found.** The hub is the part of SE that carries the messages between its parts. A program that has the token of a project can ask the hub to keep a copy of messages in a stream of its own, also of requests that are not meant for it. It could read there what another part of SE was asked.

**What this is not.** The token guards against a mistake and not against malice: whoever can read your files can read more than this. Nobody has seen it happen.

**What to find out first.** Which programs have the token today, which of them SE did not write, and whether the hub can forbid new streams to all but SE itself. When it can with one setting, that is the change. When it cannot, the help says so in one sentence, and the issue closes.

Outcome: a program with the token of a project cannot make a stream that SE did not declare, or the help says why it can.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | The hub refuses streams that SE did not declare. |
| O2 | Which checks show it is done? | yes |  | Q8: a test program with a valid token asks for a stream on the requests, and is refused; SE's own streams work as before. |
| O3 | Do the run flags follow the criteria? | yes |  | The design needs nothing from the person while it runs. Nor does the implementation. Not trivial: how far the hub can limit this is not known. |

Bottom line: what one part of SE asks another stays between them.
