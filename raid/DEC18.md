---
id: DEC18
template: se-std/item/raid
type: decision
probability: 2
impact: 4
state: open
from: "5.4 record 9d"
tripwire: "GitHub's API limits or outages stop dispatch for a working day, or the issue bodies cannot hold the design input and output."
fallback: The plan in the repository with issues as a projection (runner-up of 9d).
---

Separate dispatcher (Work queue).

Why: The flow tool is the dispatcher and hands out the work; it is no component of SE. GitHub issues hold the plan and its progress: one issue per package, blocked-by links, the assignee for whose turn it is; each package's design input and output, with their blesses, are written into its issue body (agent-readable, rendered as HTML by the cockpit). The repository holds results and lasting documentation and stands on its own: issues may refer to it, it refers to issues only with good reason, and a decision taken in an issue is written down as a decision. The dispatcher reads its queue with conditional requests (ETag) and starts an agent per ready package up to the cap. Git and GitHub are required; no offline work, no other host (IF6, F4, F44.c, DEC14 reworded). The dispatcher replaces the integrator's dispatch act; with 9a there is no standing integrator (C1 reworded in 5.4).

Binds: A deterministic dispatcher reads the plan from GitHub issues and sends "start a session for package X" up to the cap to a start port, whose adapters are tried best first (ACP, the harness's headless command line, a ticket for a person), so the dispatcher stays deterministic and runs without an agent; Git and GitHub are required, no offline work; Each issue carries the label of its iteration, so the plan filters by iteration; the blocked-by links are the dependencies, and no plan file exists beside the issues. Issue traffic stays low: a worker reads its issue once when it starts and works locally (template edits never go to GitHub as they happen). After each larger piece of work it checks the issue with a conditional request (ETag); if the issue changed, it merges the change and goes on. It writes no progress updates: before it writes back it checks again and writes once; a changed issue is merged first. The dispatcher polls with conditional requests, which GitHub does not count against the limit when nothing changed. The repository wins for results and "done"; the plan comes only from the issues. An issue left open after its code is merged is accepted; nothing repairs it automatically.

Rejected: T10 Integrator dispatches (scored 0 against 1 for the choice); T8 Issues as a projection (Project state and recovery -1: The cockpit reads the issues back. Row 4 prunes open host issues as a source of the state because issues are a view never read back (IF6.b) and the state must work without a remote (IF6.c).).

## Decided since 21 December

24 December, an answer of the person in `ch5/i2/decisions-2026-12-24.md`: the flow tool hands out the work (q39). The words before:

- the entry: "Why: A deterministic SE component, no agent."

## Proposed, not decided

Agents changed the entry in later commits. No person decided on what follows, so it is no part of the entry above.

- `7903d5091` (21 December) splits sentences in the entry. Only punctuation, the order and small words differ.
- `7903d5091` (21 December) splits sentences and changes words in the entry, in part: "Binds: A deterministic dispatcher reads the plan from GitHub issues. It sends "start a session for package X" up to the cap to a start port. The port's adapters are tried best first (ACP, the harness's headless command line, a ticket for a person). So the dispatcher stays deterministic and runs without an agent. Git and GitHub are required, no offline work. Each issue carries the label of its iteration, so the plan filters by iteration. The blocked-by links are the dependencies, and no plan file exists beside the issues. Issue traffic stays low: a worker reads its issue once when it starts and works locally (template edits never go to GitHub as they happen). After each larger piece of work it checks the issue with a conditional request (ETag). If the issue changed, the worker merges the change and goes on."

What SE does today and the text does not say. No person decided it, so it is no part of the entry above. Found on 29 December:

- the agent that the flow calls the integrator starts the workers, so the dispatch does not run without an agent.
