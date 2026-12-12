# 5.1 line-level scoring brief

You are the fresh scoring agent of step 5.1 (Pugh matrix) for SE, iteration 2. You did not take part in choosing the
candidates or the criteria, and you get no reasoning from whoever did: judge only from the material below and the
files it names. Read the repository `mb-89/SE`, branch `claude/project-thread-8sz7a6`.

## Your task

Mark each candidate line B, C, D, E and O against the datum, line A, on each of the 11 criteria, judging each line as a whole.

Line O has no card: it is the column O in `box-lines-O.md`. Judge it from its cells like the others. Where options of a line help or hinder each other (an interaction: they share a mechanism, one makes another free, one undoes another), say so in the reason, and list each such interaction under `interactions` with the line, the cells and its effect on which criterion.

- A mark is -2, -1, 0, +1 or +2: much worse, worse, the same, better, much better than A on that criterion.
- Every mark has a reason (`because`) of one to three sentences. The reason names the facet cells that earn the
  mark (for example "7c C1 typed command") and, where one exists, the source: a probe result or a link from the row
  search files. Mark the reason `sourced` when it rests on a probe or a cited source, `guessed` when it rests on
  judgement alone.
- Judge each criterion only by its definition and its "how judged" column. Do not let one criterion's effect leak
  into another (for example, speed belongs to Efficiency, not to Tools).
- Where a probe in the row files measured a value both lines depend on, use the ratio: within 20% is 0, up to twice
  as good or bad is +1 or -1, beyond that +2 or -2. Say so in the reason.
- Feasibility is not a criterion. If you find that a line cannot be built or breaks a hard requirement by design, and no option of
  another line in the same facet would remove the cause, say so under `vetoes` with the reason and the requirement it breaks; do not lower its marks for it. If you only
  doubt that a line can be built, list the doubt under `doubts`, with what would settle it.
- A's marks are all 0 and need no reason.
- Effort to build is not a criterion and must not enter any mark.

## Output

Write `ch5/i2/scoring/marks-lines.json` on your own branch and push it, then report its commit to the thread that started
you. Shape:

```json
{
  "B": {"efficiency": {"mark": 1, "because": "...", "basis": "sourced"}, "guidance": {...}, ...},
  "C": {...}, "D": {...}, "E": {...}, "O": {...},
  "vetoes": [{"line": "D", "requirement": "F64", "because": "..."}],
  "doubts": [{"line": "D", "doubt": "...", "settled_by": "..."}],
  "interactions": [{"line": "O", "cells": ["3c R3.13", "7c C4"], "effect": "..."}],
  "no_difference": ["criteria keys on which no line differs from A"]
}
```

Criteria keys: efficiency, guidance, two-fronts, guardrails, tools, lean-output, state-and-recovery,
stays-in-bounds, modularity, version-moves, without-an-agent.

## The criteria (fixed in 4.2, weights set before any candidate)

| # | Criterion | Weight | Definition | How judged in 5.1 | Source | Requirements |
|---|---|---|---|---|---|---|
| 1 | Efficiency | 3 | Same or better quality than a plain agent at a lower total effort: tokens, and the person's answers, blessings and correction rounds | Proxy: per typical step, the model calls the line needs and the times the person is asked, counted from its cells; plus the per-call overhead the probes measured | VP Efficiency | Q1, Q2, F55 |
| 2 | Guidance | 3 | The agent gets only the guidance and tools a step needs, and SE can say which it followed and why | How the line loads guidance (on demand or always) and whether it can explain a step's guidance, from rows 3 and 6 | VP Guidance | F7, F8 (not b) |
| 3 | Two fronts | 3 | The person designs ahead while blessed work is built; each item reaches the person twice through one queue | Whether building and designing run at once without the person waiting, and what a crash mid-stream loses, from rows 4 and 9 | Group: UC14, UC15 | F56, F57, F58, Q18, Q19.a |
| 4 | Guardrails | 3 | Improper work does not land or reach a release; walls are few, overrides are logged | Which acts the line can stop (action, push, landing, release, reserved act), and how each can be got around, from row 7 and its probes | VP Guardrails | F10, F26, F51, F15.c |
| 5 | Tools | 2 | Frequent work runs as fast, deterministic tools for the agent and the person | The share of a step's parts the line serves by tool, and the tool overhead the probes measured | VP Tools | F8.b, F22.d, F22.e, F33, C5, F62 |
| 6 | Lean output | 2 | Output carries only what a requirement needs; what none needs is found | Whether the line traces each output to a requirement and finds orphans and padding, from row 8 | VP Lean output | F31, F32, F37.d |
| 7 | Project state and recovery | 2 | Anyone sees where each item stands, and work resumes after a crash or restart | How state is derived, how long a read takes (probes), and what a crash loses, from row 4 | Group: UC9, R18 | F4, Q19 (b on), C13 |
| 8 | Stays in bounds | 2 | SE changes nothing outside its installation and the project, and only reads a foreign project | Where the guard stands and what it can see (shell commands, other tools), from rows 3 and 7 | Group: UC12, R5, R8 | Q3, F13 |
| 9 | Modularity | 1 | Components are chosen and ordered per machine and project; private parts stay private | How many components a typical change spans, and what loads unused, from row 3 and the hub contracts | VP Modularity | Q17, F11.h |
| 10 | Version moves | 1 | SE updates on the person's yes without breaking a project | What an update must migrate in the line: stored formats, outside tools and their versions | Group: UC1, R6 | F1.e, Q6 |
| 11 | Without an agent | 1 | Every step can be done by a person with the CLI and HTML pages | The steps the line leaves that need an agent, from rows 2 and 6 | VP Without an agent | Q20, IF4.b, IF5, F59 |

The requirement texts (F, Q, C, IF ids) are in `board-export/work.md` (chapter 3 section).

## The candidates (from 4.4)

All lines share one fixed block, the hub: one embedded NATS server per machine inside SE; each project is a
workspace; every module talks only through the hub. It is the same in every line, so it earns no mark by itself. A format that a chosen outside tool forces comes with the tool (C10).

**A Baseline: old SE on the hub.** Old SE's parts wired to the hub: local review server, harness plugin, shell hook
scripts, checkpoint trailers, tag-based guidance, a terminal command for reserved acts, the integrator's verdict, the
rewind benchmark. Old SE as shipped wherever it had a part; where it had none, the nearest own prior art stands in:
the hub, Quackitect v5's nested steps (6a), Quackitect's suspect fields (8e), the htmx page (2a). Also ideas, not
shipped: 2c own widgets, 4d forward commit, 4e installation lockfile, 6f fixed queries, 7a scoped YAML, 7f lowered
level, 9e one stream, 10e micro-retro. Answers come back as a file (2b O34; old SE pasted them back). Seams: shell hooks
per operating system; colleagues need the server. Leans on: what exists.
Feasibility: shipped in parts; the move onto the hub is new.

**B Files first.** Everything a person or colleague touches is a file: one self-contained page per item with a
feedback server it names, a warm index with state derived on read, nested steps with typed parameters, scoped YAML
settings, a typed command caught before the model for reserved acts, a tracked pre-push hook, serial landing on the
merged result, branch claims, notes as local files with a scrub the person reads. Seams: a hand push with
`--no-verify` passes the hook, so the push guard marks each commit it passed (a trailer or note) for the check
afterwards (A20); branch claims need a shared remote. Leans on: A17, A18, A20. Feasibility: the page round trip,
the state derivation and the claims were probed.

**C Hub-centred, live.** The hub holds the live picture: state published on change, settings in the hub's key-value
store as a projection of the files, claims in the hub, a merge train with the person as the drum, a watcher daemon,
SE's own language server, telemetry, hub notes with a digest at each checkpoint. Seams: a taker off the hub (a
colleague by hand) still needs a branch claim; the hub must run while anyone works. Leans on: A21. Feasibility: hub claims and hub
settings were probed; the merge train was not.

**D SE drives the agent.** SE starts and drives the harness (ACP or SDK), cages it to SE's tools, keeps a shadow
repository for undo, shows pages inside the harness, and takes the harness's own "ask" as the person's yes. Seams:
ACP is a preview and harness-specific (Q13 at risk); Claude Code speaks it only through a third-party adapter. Leans on: A22. Feasibility: in doubt.

**E Borrowed tools.** Outside tools wherever one exists: CUE, Doorstop, beads, an event log in refs, jj's operation
log, git-cliff, the Harbor benchmark, ccusage, gitleaks, a generator for the harness files. Seams: many outside
formats; several need Python or Node; a hand push with `--no-verify` passes the tracked hook, so the push guard
marks each commit it passed for the check afterwards (A20). Leans on: A20, A23, A24. Feasibility: shipped parts; the one-language rule is bent.

## The cells

`box-lines-O.md` beside this file lists every facet and the option each line picks, with the box's excluded pair and
conditions. Each option is described, with its sources and probe results, in `ch4/i2/rows/row-N.md` (N is the
facet's number: 2, 3, 4, 6, 7, 8, 9, 10). Probe code and outputs: `ch4/i2/rows/row-6-probe`, `row-10-probe`.

## Do not read

Do not read `ch4/i2/box-walk.md`, `ch5/i2/scoring/marks.json`, `ch5/i2/facets/`, `ch5/i2/optimal.*`, `gate-reviews/`, `HANDOVER.md` or the chapter 5 decision note: they hold the
composer's and the person's preferences, which this step must not see.
