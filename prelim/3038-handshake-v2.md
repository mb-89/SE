---
template: work-item
template_version: 2
kind: change
element: Checks
serves: [Q11.c]
blocked_by: []
where: [ch6/i2/, se/internal/checks/, se/internal/msg/]
refs: ["#2862 (MSG2): the contracts exist once, next to their owner", "#3037: the reach of a change is counted"]
corrects:
inherited:
guidance: [work agent, Go code]
design_api: false
design_trivial: false
implementation_api: false
implementation_trivial: false
noticed: a repository names what it guarantees, and learns before its push which user a change would break
design_model:
implementation_model:
estimate_min: 240
---
# Each repository states what it guarantees and what it needs, qualities included

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-27 | Card |  | The person asked for a handshake of guaranteed and required qualities between repositories. |
| v2 | 2026-12-27 | Card |  | How a speed is proven is decided already (DEC-U38), so it is no question here. |

## Overview

Goal: what one repository guarantees, another takes as given and does not test again.

Inside SE a component states what it expects of another, and that becomes a contract test of the other (Q11.c). Between repositories nothing does so.
And the contracts say what form an answer has. They say nothing on how fast, how fresh or how safe it is.

What you will see:

- Each repository has one list of its guarantees: the form of what it gives, and its qualities, each with a value, such as "at most 60 seconds old".
- Each guarantee names the test that proves it, and the release that it was last proven for. A guarantee without a proof is an error.
- Each repository has one list of what it needs from others. It relies on nothing else.
- A speed is written as a time on the reference machine and proven as DEC-U38 says: the test counts instructions against that time, and only the benchmark reads a clock.
- SE compares the two. A need that nobody guarantees is a finding, and so is a guarantee that got weaker than a need.
- The user of a guarantee tests against a stand-in that keeps to it, and not against the real other side.

What is for you to decide in the design: which qualities may be guaranteed, how the tools in Node and Python prove a speed, for SE counts instructions of Go programs on Linux only, and whether this holds for repositories only or for the modules of SE too.

Outcome: a repository learns before its push which need of which user its change would break.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | "Guarantees and needs between repositories are stated and compared." |
| O2 | Which checks show it is done? | yes |  | With two sample repositories: a weaker guarantee, a dropped one and one without a proof each give a finding with both names, and a stronger one gives none (Q11.c). |
| O3 | Do the run flags follow the criteria? | yes |  | It is a new rule between repositories, so the design is for the person. It is not trivial. |

Bottom line: guarantees and needs meet in one check, so each repository knows what others rely on.
