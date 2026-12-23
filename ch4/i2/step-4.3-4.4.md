# Steps 4.3 and 4.4, iteration 2

## 4.3 Option search: coverage

Each subject group (the first grouping of 4.1) was searched in its own session. Each of the seven finders ran or was
skipped with a reason (brief: `rows/BRIEF.md`; results: `rows/row-N.md`, probe sources beside them). Web sources checked 2026-12-12. Counts are options found per finder; a finder that only
confirmed existing options counts 0.

| Row | Prior art | TRIZ | Analogy | Trimming | Heuristics | SCAMPER | Probes run | Options | Pruned |
|---|---|---|---|---|---|---|---|---|---|
| 2 Person and pages | 23 | 3 | 3 | 2 | 0 | 3 | 2 | 34 | 13 |
| 3 Agent binding | 18 | 4 | 5 | 5 | 6 | 7 | 3 | 25 | 9 |
| 4 Record and state | 23 | 3 | 4 | 3 | 3 | 4 | 3 | 40 | 10 |
| 6 Process engine | 18 | 3 | 3 | 3 | 4 | 5 | 1 | 36 | 9 |
| 7 Settings and guards | 20 | 3 | 7 | 2 | 3 | 8 | 3 (1 skipped: needs a person at a terminal) | 34 | 10 |
| 8 Checks, trace, tests | 26 | 4 | 6 | 4 | 5 | 6 | 4 | 40 | 8 |
| 9 Landing and flow | 22 | 3 | 5 | 4 | 3 | 6 | 6 | 40 | 8 |
| 10 Learning | 26 | 4 | 5 | 3 | 5 | 6 | 3 | 48 | 8 |

Per module, this lists the subject groups its facets come from, and the products found that cover the whole module:

- agent runtime from agent binding, process engine, settings and guards, learning (Spec Kit, Superpowers and the
  harness plugins);
- cockpit from person and pages, record and state, process engine (old SE's review server, Quackitect's board);
- quality gate from checks and landing (Doorstop, OpenFastTrace, Vale);
- merge queue from record and state, landing (GitHub merge queue, Mergify, bors, Zuul).

Rows 1 (hub) and 5 (installation) and the call listener are fixed blocks: one option each, decided by the person
(skip rule of 4.3). Counts overlap where two finders found the same option.

## 4.4 Morphological box

The box: `box/box.png` (source `box/box.py`, `box/box.yaml`). Its rows are the modules of 4.1 (agent runtime, cockpit,
quality gate, merge queue, small tools on the bus; `v2/clustering-study.md`). The 47 sub-problems are their facets,
numbered by the subject group that searched them. 170 alternatives, 5 candidate lines. One pair of cells is excluded. Six cells carry a
condition that a line picking them must meet (box.png, below the box). `box.py` runs the fit check: no line holds
the excluded pair, and each condition is met. The conditions are: 8.40 only with 8.45; R3.10 needs a local listener,
which the hub has; E1 only with A20. The flow-type part of the fit check is not run. Every cell of a facet implements the same function
with the same message types on the hub, so two cells cannot clash on a type. Alternatives no line uses: `box/unused.txt` (41); 5.3 looks at them again. Four cells carry no row ID. They are
what each row's search took as given from old SE (`main`):

- 3c the agent calls SE (MCP, hooks);
- 3d SE's MCP tools beside the native tools;
- 8g the whole suite on change (contracts trimmed);
- 9d a separate dispatcher session.

**A Baseline: old SE on the hub.** Old SE's parts wired to the hub:

- local review server, harness plugin, shell hook scripts, checkpoint trailers, tag-based guidance;
- a terminal command for reserved acts, the integrator's verdict, the rewind benchmark.

Old SE as shipped wherever it had a part. Where it had none, the nearest own prior art stands in. These are the hub,
Quackitect v5's nested steps (6a), Quackitect's suspect fields (8e) and the htmx page (2a). Also ideas, not shipped:

- 2c own widgets, 4d forward commit, 4e installation lockfile;
- 6f fixed queries, 7a scoped YAML, 7f lowered level;
- 9e one stream, 10e micro-retro.

Answers come back as a file (2b O34; old SE pasted them back). Seams: shell hooks
per operating system; colleagues need the server. Leans on: what exists.
Feasibility: shipped in parts; the move onto the hub is new.

**B Files first.** Everything a person or colleague touches is a file. The parts are:

- one self-contained page per item with a feedback server it names;
- a warm index with state derived on read, nested steps with typed parameters, scoped YAML settings;
- a typed command caught before the model for reserved acts, a tracked pre-push hook;
- serial landing on the merged result, branch claims;
- notes as local files with a scrub the person reads.

Seams: a hand push with `--no-verify` passes the hook. So the push guard marks each commit it passed (a trailer or
note) for the check afterwards (A20); branch claims need a shared remote. Leans on: A17, A18, A20. Feasibility: the
page round trip, the state derivation and the claims were probed.

**C Hub-centred, live.** The hub holds the live picture:

- state published on change, settings in the hub's key-value store as a projection of the files;
- claims in the hub, a merge train with the person as the drum, a watcher daemon;
- SE's own language server, telemetry, hub notes with a digest at each checkpoint.

Seams: a taker off the hub (a colleague by hand) still needs a branch claim; the hub must run while anyone works.
Leans on: A21. Feasibility: hub claims and hub settings were probed; the merge train was not.

**D SE drives the agent.** SE starts and drives the harness (ACP or SDK) and cages it to SE's tools. It keeps a
shadow repository for undo and shows pages inside the harness. It takes the harness's own "ask" as the person's yes.
Seams: ACP is a preview and harness-specific (Q13 at risk); Claude Code speaks it only through a third-party adapter. Leans on: A22. Feasibility: in doubt.

**E Borrowed tools.** Outside tools wherever one exists:

- CUE, Doorstop, beads, an event log in refs, jj's operation log;
- git-cliff, the Harbor benchmark, ccusage, gitleaks, a generator for the harness files.

Seams: many outside formats; several need Python or Node; a hand push with `--no-verify` passes the tracked hook.
So the push guard marks each commit it passed for the check afterwards (A20). Leans on: A20, A23, A24. Feasibility:
shipped parts; the one-language rule is bent.

New RAID entries: A20 to A24 (what the candidates lean on that is new) and DEC17 (the hub).
The derived DSM between the rows: `v2/dsm-rows.md`.

No scores here: 5.1 judges. The person's choices from the first row walk are kept for 5.1 (`box-walk.md`).
