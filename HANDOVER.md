# Handover: SE, iteration 2, chapter 6 (Gate 5 passed)

Chapters 1 to 5 are walked, and Gates 1 to 5 passed. The next session walks chapter 6 with the person.
Start from this file alone. Each chapter gets a fresh integrator session, so that no session runs long.

## Current state (read this first)

The text below this section is older. Where it differs, this section is right.

- **main is the working branch.** It holds SE iteration 2: the plan (chapters 4 to 8) and the Go code in `se/`.
  Work merges into main. The night branch and the plan branch are gone; their history is in main.
- **v6 is iteration 1.** The branch `v6` holds the old main (SE 24.0.0, Python). Old branches are kept as tags
  `archive/<branch>`. To get one back: `git push origin archive/<branch>:refs/heads/<branch>`.
- **Branches clean themselves.** The workflow `branch-cleanup` deletes each branch whose commits are all in main, on
  each push to main and once a day. By hand, its input `archive` keeps named branches as tags and deletes them.
- **CI.** `check` (gofmt, vet on Linux and Windows, full go test, verify65) and `windows-install` run on each push to
  main. The ruleset of main is off, by the person's choice.
- **Start a session in the SE environment.** Its setup script fetches `tools/cloud-setup.sh` from main and installs SE
  from main. Cloud sessions cannot delete branches; the cleanup workflow does it.
- **Releases.** A release is only a push to the release branch through `se push release`, which tags its tip.
  No workflow or agent creates GitHub releases. The 139 releases of iteration 1 are to be deleted; their tags stay.
- **The card runner** is the API box: it takes every startable card without `se:with-person`, on API credits
  (RUN1, 20 Dec; `tools/card-runner.md`). A cloud session takes its card with `card_runner.py take`.
- **Half the code (RD1, mb-89/SE#2799) is parked until the end of the iteration.** Steps 1 to 19 are in main
  (52,778 to 50,473 production lines). The spikes RD1.1 to RD1.11 (#2800 to #2810) start from main. The person has
  not yet decided on the proposals in RD1. Integrator view: yes to the log filter, one settings resolver and the CUE
  schema for module.yaml; no to retiring the old guard, in-process modules and dropping the kept git process.
- **Open from the implementation front:** MOD1.12 (#2760) is partly designed; its work is the tag
  `archive/claude/happy-tesla-va0d5i-night-ps3-7`. MOD1.14 (#2762) waits on CK6.1 (#2542). WQ5.9 (#2798) gives the
  findings wire its own ID. The Pugh mock (`se/std/pugh/mock.html`) is the golden test of SET1.1 (#2742).
- **Story claims changed in the builds** (chapter 6 stories): F10.vd and F10.vg now name the installed file, not a
  block list; S3.r1, S7.r2, F2.v and F6.v name the band and `se next`, not the session start (AB5.7).

## Start here

1. Read this file.
2. Read the current work in Markdown: [board-export/](board-export/). It is a copy of the three boards, taken at this
   handover. The boards stay the source; export them again when they change (see "The boards").
   - [work.md](board-export/work.md): chapters 1 to 7 and the RAID register. Chapter 6 is CR-19's (6.1 to 6.9);
     chapter 7 is the implementation on two fronts, a draft walked when it starts. Gates 6 and 7 are not yet reviewed.
   - [stories/](stories/): the learning path (`README.md`) and one file per story. The source since CR-19.
   - [use-cases/](use-cases/): one file per use case, UC1 to UC19. The source since CR-19.
   - [method.md](board-export/method.md): the Methods page (templates, rules, gate method, timing budgets).
3. Read the last gate: [gate-reviews/i2-gate5/](gate-reviews/i2-gate5/), mostly `answers.md` (the verdicts, each
   fix and the open points it hands on).
4. Read chapter 4's work: [ch4/i2/](ch4/i2/), starting with `step-4.3-4.4.md` (the candidates), `box/box.png` and
   `criteria-pairwise.md` (the criteria). The step models are the board's per-step tables, exported at the end of
   `board-export/work.md` ("Step models"); the gate checks those (F61.i).
5. Start the chapter 5 walk with the person (next section).

**How we work.** Iteration 2 runs SE's own process by hand, against the boards. Every project that uses SE uses SE's
process, SE included. The integrator session is not an SE agent, so SE's hooks do not fire on it.

**Never walk or build a chapter alone.** The person walks each chapter with the integrator, step by step. Put each
agreed change where it belongs, at once. Then prepare the gate, and let a fresh session review it.

**Delegation.** Child sessions only, never sub-agents. Tell each child whom it reports to. A child needs a branch
that exists on GitHub: `concept-research`.

## Next: chapter 6

Chapter 6 is "Interfaces, integration tests and plan"; its shape is `changes/CR-19.md`, and the board shows it.
Steps: 6.1 usage in the stories, 6.2 consistency check, 6.3 contracts between elements (the 5.5 interfaces, brought
up to date, before the cut), 6.4 work packages, 6.5 package verification, 6.6 integration tests (only what no package
and no story acceptance test covers), 6.7 work plan (streams, schedule, green points), 6.8 red for the right reason,
6.9 gate preparation. Implementation is chapter 7; its first packages are the enabler packages and spikes, with the
same design input and output reviews as every package.

Where it stands:
- 6.1 is walked: every story in `stories/` has its usage, row by row, agreed with the person. Its design changes,
  each with its reason, are in `ch5/i2/records.md`, "Changes after 5.4" (DEC-U1 to DEC-U15). The rules of the walk are at the top of
  `stories/README.md`: commands earn their keep, each command declares its places (shell, session, agent tool),
  planning and running the build live in the cockpit, help only shows help, one filter language.
- Spikes added in the walk: SP6 (status bar), SP7 (typed commands caught before the model); SP1 also checks mixed
  SE builds on one hub. Their design inputs are in `prelim/design-input/`.
- Board changes made in the walk: F8.d and F8.e, F8.g (help), F55 (benchmark component), F64.a (release), the
  chapter 1 Guidance measure.
- Fed forward from the walk: F1, F10, F11 (cfg, guards, components, editable), F15, F22, F26.e, F54.c, IF4 (status
  bar, commands that declare their places, the cockpit's views, one filter language, no shell needed), Q20; RAID A13,
  DEC24, new A25 (SP6); the glossary; design inputs EX1 (now Help), ST1, PS3, AB1, CK1, MSG1; `prelim/plan.yaml`.
  Trace, cases, RAID, reuse and plan exit 0.
- Guards: `cfg set guard.* off --batch --why` switches every guard off and replaces old SE's god mode; switching one guard
  off is the override. There is no `se override`, no one-action override and no `se idea` (an idea is a note) (DEC-U6).
- Carried to 6.4: rename the element Explain to Help (6.3, ID kept); `se checkpoint` in RG1 and VC2 is
  not in any story; `prelim/acceptance.md` is replaced by 6.5 and 6.6 and removed; F61.f and F37.e (delta review at each gate)
  are parked.
- 6.2 is done: tools at exit 0, then a fresh reader (`ch6/i2/consistency.md`, 25 findings, 9 notes for 6.3). Its
  "Disposition" section says what was fixed and what is carried to 6.3, 6.4 or the person. Fixed: the cockpit's
  settings view (F11.a, IF4.c), green points in F57.f, the benchmark only where installed (F22.g, UC13), "Accept" for
  retro proposals, RAID A26 (pages from a cloud session), A27 (components), DEP6 (obs), RG1 places, PG4 release
  confirmation, WQ6 as the cockpit's queue view, stale lines in IN1, IT1, PS3, AB4, VC1, VC2.
- Notes (C62-1, decided): notes stay private, never in Git. Collectors give dispositions: a worker's field report
  when its work is done, a gate, a retro (the main session's notes). An overhaul runs first in the retro it is due in;
  there is no `/se:overhaul` (DEC-U9, F22.g, F54.c, R18). Where the harness offers artifacts, notes go into one
  private notes artifact per project, one document per note; else the local log. A retro deletes what it collected.
- 6.3 drafted: `ch6/i2/contracts/` (names, types, ports, wiring), checked by `ch6/i2/contracts63.py`, which writes
  `ch6/i2/contracts.md` (0 errors; 100 element pairs). Design changes DEC-U16 to DEC-U24 in `ch5/i2/records.md`;
  element cards updated (Help, Clock, Programs; Version control owns GitHub). Undo and Call listener are not wired
  until 6.4 decides. A fresh reader checked it (`ch6/i2/review63.md`, 30 findings, each disposed); DEC-U25 makes
  the command line an actor element; RAID A28 (notes artifact through the agent, spike in 6.4).
- Carried to 6.4 from 6.3: cut the Work queue (R63-4); the release as its own package or not (R63-12); the
  notes-artifact spike (R63-13); one or two Version control packages (R63-14); the manifest enabler before RG1, EX1,
  ST1 (R63-15); Clock and Programs as enablers (R63-30); the owner of the filter language.
- The board goes at the end of iteration 2 (the person). Its content moves into the repository, and SE's own pages
  (the cockpit and the other pages of IF4.c, defined in detail with their HTML) take over its job. Until then the
  board gets content updates only; no layout fixes.
- Words: a work package (WP-12) is a unit of work in the plan, cut in 6.4; an element is a part of the architecture
  (5.5); a component is a part the setup installs (the se binary, a side tool, the benchmark). One element can need
  several work packages.
- Work package size (DEC-U26, F57.h, F58.b): one thing per work package, cut by shape, not by a time limit. Each
  gets its own worker. Design input and output are measured, never estimated; times stay in the local log. Small
  work packages are fine. Each page is its own work package. The plan drops `days` in 6.4.
- Lessons from earlier builds (DEC-U27 to DEC-U29): the buffer counts inputs and outputs together; between 5* and
  10* the number of workers stays, at 5* SE starts more, above 10* workers finish and stop (F57.c); trivial changes
  from an input are aligned by the agent, only a broken design reaches the person (F57.i); a finding can go to a later work package as an open
  point (F57.e); a send back sends back what was built on it (F57.i). New enablers SH1 (shell-safe commands, research
  in `ch6/i2/shell-research.md`) and WE1 (worker environment). The plan holds no days; `plan.py` counts rounds. `plan.py` and `reuse.py` are ad hoc Python for now; PL1 (Go)
  replaces them.
- 6.4 prepares each work package's card (inputs with links, references and what to look for, inherited open
  points); it writes no design input. Workers write design inputs in the loop (DEC-U30).
- 6.4 cut drafted: `ch6/i2/packages.yaml` (229 work packages in 83 groups; each preliminary card is a group and keeps
  its ID), checked by `ch6/i2/cut64.py`, which writes `ch6/i2/packages.md` (0 errors; every trace unit, decision,
  standard name and page covered). Choices in DEC-U31.
- Undo, the call listener and `se tool` stay: Story 15 (day 8) shares the design for review, discusses unclear
  comments in a call with `se tool call-listener`, and goes one step back with `se tool undo` (DEC-U32).
- Trivial work packages (F56.g, DEC-U32): the planner marks boilerplate that meets the person nowhere and uses only
  fixed contracts; the plan bless covers both tabs, and SE merges it when its test run passes. No human review of
  its own (a trial). 27 marked; `cut64.py` refuses a wrong mark; WQ5.8 builds the rule. Function C10 is now "Bless
  and merge".
- 6.5 done (DEC-U33): `ch6/i2/verify65.py` writes `ch6/i2/verification.md`: 252 sentences, 176 to one package,
  35 to the last of a chain, 37 to 6.6, 1 checked in full by stories (F51.a, `verify65-stories.yaml`), 2
  cross-cutting, 1 backlogged; all 663 contract tests placed on 90 packages.
- 6.6 drafted: `ch6/i2/integration.yaml`, checked by `ch6/i2/it66.py` into `integration.md`: 37 tests (35 test, 1
  suite, 1 judged: Q4.b), each with its needs and green point. Inspections that a test can check became tests.
  Read by a session that did not write them (`integration-read.md`): 29 gaps fixed, 4 change requests, 3 applied
  (F57.b verification, plan/schedule without estimate, Story 11 buffer), 1 dropped. 6.6 done.
- 6.7 drafted (DEC-U35): `ch6/i2/plan67.py` writes `ch6/i2/plan.md`: six streams (`streams.yaml`), 94 sync
  points, 52 green points (37 integration, 15 stories); no milestones beyond the green points (M1 to M4 removed);
  77 rounds on 3 workers. The person blessed the plan, which covers the acceptance tests (F57.b).
- 6.8 done in concept form (DEC-U36): `ch6/i2/red68.py` writes `ch6/i2/red.md`: 52 tests, each red at the red run
  (AT1.3) for its reason, and every integration test can fail if SE does nothing. New runner group AT1 (5
  packages); IT23, IT28 and IT35 now need the built system. Now 236 packages (with spike SP11, push time on a managed machine), 79 rounds on 3 workers.
- 6.9 prepared: `gate-reviews/i2-gate6/preparation.md`. New check `ch6/i2/usage61.py` (each story row has its
  usage with an expected result). Next: the Gate 6 review in a fresh child session.
- Gate 6 reviewed (`gate-reviews/i2-gate6/report.md`): proposed verdict passed, once the fixes are made. All
  fixes are made (`answers.md`, DEC-U37): 237 packages (SP12 added), 22 trivial, 118 sync points, 79 rounds on 3
  workers. The person blessed the fixes. **Gate 6: passed.** Next: chapter 7 (the parallel work).
- Contracts are CUE assume-guarantee contracts (DEC-U34): `ch6/i2/contracts/contracts.cue` replaces names.yaml and
  types.yaml; `contracts63.py` runs `cue vet` and `cue export` (CUE v0.13.2: `go install
  cuelang.org/go/cmd/cue@v0.13.2`) and generates 558 contract tests into `contracts.md`. No open point. The gate
  verdict follows the method: passed, passed with fixes, or failed.

Inputs from chapter 5: `ch5/i2/` (5.1 `5.1-pugh.md`; 5.4 `records.md`; 5.5 `elements/blackboxes.md`,
`elements/interfaces.md`; 5.6 `fit/`, mostly `fit/budgets.md` and `fit/walk-round2.md`). The trace is mechanical:
`ch5/i2/fit/trace56.py` must exit 0 in every gate preparation. The preliminary build plan and design inputs are in
`prelim/`; `prelim/reuse.yaml` indexes what the old systems already have.

Handed on from Gate 5 (`gate-reviews/i2-gate5/answers.md`, "Round 2"):
- Version control: probe a Go implementation of Git in SE's process against one Git process kept running; choose.
- Measure Go's test cache and Vale on a managed machine (Q21.a), then split the Q2 budgets over the elements (R22).
- The pre-push hook reuses the merge step's verdict for the same tree (R22 fallback).
- Backlog cards: link model (e1148), tools before reviews (e1149); chapter 4 still uses the old "land" names.

## Decided in chapter 4

- **Function structure (4.1).** 21 functions around one hub (CR-15): 6 doors, 14 core functions, 15 message types;
  the call listener is a side tool off the hub (`ch4/i2/v2/`).
- **The hub** (fixed block, DEC17; its card on the board): one embedded NATS server per machine, inside SE, listening
  only on the machine until the person opens it. Each project is a workspace (a NATS account). A workspace has a
  plain random token: without it a program can start its own workspace but not join one; a program inside asks for
  the token and hands it to the processes it starts. It guards against misuse (a forgotten script changing settings),
  not malice, and no person handles a login. Leaf nodes open it to colleagues or cloud sessions.
- **The bus.** request, answer, item, settings, finding and log are design rules: each gets an owner, a version and
  contract tests.
- **Elements** (5.5, scored by change impact): actors (Agent binding, Pages), process (Process steps, Checks, Learn), work (Work queue), infrastructure (Version control, Items, Settings, Log), side tools (Installation, Undo, Benchmark, Explain, Call listener); `ch5/i2/elements/blackboxes.md`.
  They are the rows of the box. Method: Methods card "Clustering a structure".
- **Criteria (4.2)**, weights 3, 2, 1: Efficiency, Guidance, Two fronts, Guardrails; Tools, Lean output, Project
  state and recovery, Stays in bounds; Modularity, Version moves, Without an agent. Template: Methods card "Template:
  decision criterion".
- **Option search (4.3)** from now on runs per search unit (the main functions, at most about 20), every finder, no
  cap on options, plus a whole-module and a cross-module pass; a challenger may change the structure.
- **Q11.c** (contract tests from each component's users) and **Q21** (in memory first) came out of this chapter.

## Decided in chapters 2 and 3

The board holds every decision; this is the map.
- **Facets.** A requirement is written like a statute: the § is the requirement, the facets a, b, c are its parts.
  Each facet has its own verification and is cited as F4.b. Use facets wherever one thing is part of another.
- **Adds.** Every refinement level adds specificity, never restates its source. Both requirement tables have an
  "Adds" column.
- **Rules pull their weight** (Methods card "Rules pull their weight"). Admit a rule only if its failure class is
  likely without it, not caught elsewhere, and the rule is cheap. Sunset review at each overhaul; one in, one out.
  Ask of every item: "what do we lose without it?"
- **Qualities** were walked through the ISO 25010 tree as a checklist. A category that does not apply skips its subs.
  Safety never applies; phases 2 and 7 have no requirements (settled under the matrix). "Serves" is for value
  propositions only; requirements state which qualities apply.
- **Interfaces.** One requirement per context-diagram box (IF1 to IF10), a facet per relationship. Page and contract
  details belong to chapter 6.1.
- **Autonomy (F64).** Reserved acts: setting, override, backlog, bless, gate verdict. Only a person does them. The
  scale (blocked, mechanical, operational, tactical, strategic, ideation) comes from Quackitect v3
  `machines/scale.md`; lower rungs for agents are backlogged.
- **Data (C11, F63).** Store inputs, derive the rest. A derivation is calculation only, with no conditions. Cache only
  what is expensive to compute. Named values: define a value once, use it by link.
- **Project state (F4.f)** is derived from the repository; it may be cached in memory, never stored on disk.
- **Updates (F1.e).** SE tells the person a newer version exists and updates only on their yes. An update may change
  defaults.
- **Installing.** The one RUNME file (C14) installs; SE itself installs nothing.
- **Guards** are a wall by default; each has a level; overrides are logged and read by the retro. The push guard is a
  Git hook for everyone with SE installed (F26.d). No CI, because the corporate environment has none (DEC15).
- **Timing (DEC-U38).** Requirements give times, marked *: they hold on the reference machine (the cloud box,
  reference task about 2 s) and scale elsewhere (Methods: Timing budgets). Only the benchmark measures time. Every
  other test counts instructions (Cachegrind: these boxes have no hardware counters) against the time budget times a
  factor in instructions per millisecond, which the benchmark measures on the reference machine.
- **Foreign projects:** every SE rule only advises (F13.b).
- **Retro:** every 3* iterations, or when a person asks (F22).
- **Delivery-neutral.** Nothing in SE is specific to software. A CAD showcase is backlogged (Story 14, UC19).
- **Copilot** is backlogged (Story 13, UC18) and is not argued again; each gate reminds once.
- **Notes (F54).** A session keeps private notes; they become a field report when it ends; the retro reads both.
- **Gates (F61).** Before a gate, every open note gets one disposition: applied, dropped, backlogged, or open point
  for a later chapter. Only open points enter the gate, and they do not block it. Gate preparation prunes the whole
  iteration, not only the chapter.
- **Design direction** for chapters 4 and 5 (agreed, not requirements): `se next` computes status and writes nothing;
  `se tick` is next while the project is in the flow. A step template (SIPOC with parameters), a step library, one
  manifest per chapter that uses it; front matter is data written only through SE's tools. Prior art: SPEM 2.0, EPF
  Composer, Simulink library links and masks, Modelica modifiers, Doorstop, StrictDoc, Sphinx-Needs, CUE.
  Quackitect v1 to v4 are on remote branches `v1` to `v4` (fetch them). Pattern catalog for step 4.3:
  [patterns.md](patterns.md).

## Gates

- The step model a gate checks (F61.i) is the per-step table in the chapter's file (`ch<N>/chapter<N>.md`), not the
  board's one-line step text. A missing or partial output fails the gate.
- The method is on the Methods page: gate preparation, then rounds 1 to 8 (understandable and in form, verify,
  validate, goals and traces, red team, steelman, rate every finding, verdict).
- Preparation is the last step that changes the work. Write `preparation.md` with the evidence for each "Passes when"
  line and the table of note dispositions.
- A fresh session reviews: give it `work.md`, `stories/`, `use-cases/` and `method.md` from a new export, and
  `preparation.md`. It changes nothing and writes `report.md`.
- Show the person only the findings that need their judgment; fix the trivial ones and list them in `answers.md`.
- The person gives the verdict: passed; passed once the listed fixes are made; failed. Record the answers in
  `answers.md`, then apply the fixes on the boards.

## The boards

One whiteboard artifact holds the work, beside the Markdown in the repository:
- Main board `20692f79-3c29-47cc-ba39-941e40f6b13d`: chapters 1 to 7, the context diagram, the RAID register, the
  Methods page. Next free id: see its note e385.
- Learning path `3579083e-4ea0-473c-a883-37d3e08aa2da` and use cases `ad830b92-336a-4175-9d03-92604f5d12a4`: frozen.
  Their content moved to `stories/` and `use-cases/` in Markdown (CR-19); edit the files, not these boards.

Write protocol (main board):
- Set `board/claim-integrator` in its own call, without ifVersion. Delete it at the end with its version.
- Every update carries ifVersion. At most 50 ops a call. Partial updates merge deeply:
  `{"rows": {"r4": {"c5": "4"}}}` changes one cell.
- A new element needs a new id: take the highest id over ALL elements, arrows included. Send the whole `board/meta`
  order with it.

Export: save the main board with db_list (collection `elements`, as a file), then
`python3 -I tools/export_board.py <main file> <dir>` (work.md, method.md).

## The SE binary today

All packages build and pass their tests.
- **Works:** 21 registry tools (bench, change, check, checkpoint, config, correct, decide, explain, findings,
  house-rules, mcp, mode, new, push, raid, retro, showcase, state, step, test, trace); `se hook`; `runme`.
- **`se mcp`:** a working MCP server on stdin and stdout. Claude Code gets no MCP entry yet (CR-13 #814, reversed).
- **Hooks:** Claude Code only: SessionStart, PreToolUse (through `hooks/pre.sh`), PostToolUse, UserPromptExpansion,
  PreCompact, SessionEnd, Stop.
- **Not built:** `se version`; delegation; the retro reading the harness export; `se tick`; notes, field report and
  private check.

Gap list to start as the SE agent:
1. The process model with every chapter's steps.
2. The MCP entry for Claude Code, and the SE agent file told to use the MCP tools.
3. Delegation as child sessions, not sub-agents.
4. The book in the repository as Markdown and templates, off the board.
5. `se version`, notes and field report, and one real install on a clean machine.

## Scripts: port or drop

Everything SE ships or tests is Go. Scripts on `concept-research`: 41 files.

| Scripts | Verdict |
|---|---|
| `RUNME`, `RUNME.ps1` | Keep: the bootstrap |
| `tools/trace.py` | Port into `se trace` |
| `tools/pugh.py`, `ch5/i2/note51.py`, `ch5/i2/build51.py` | Port: chapter 5 step tools |
| `ch4/step42.py`, `step43.py`, `step44.py` | Port: chapter 4 step tools |
| `ch6/check62.py`, `ch6/iface.py` | Port into `se check` |
| `ch7/lint.py`, `claims.py`, `matrix.py`, `waves.py`, `scaffold.py`, `units.py` | Port: chapter 7 tools |
| `tools/board.py`, `tools/export_board.py`, `book/gen.py`, `book/build.sh` | Drop when the board goes |
| Board writers and exporters in `ch4` to `ch8`, `ch6/contracts.py`, `ch6/designs.py`, `ch7/export_reqs.py`, `ch8/gate8.py` | Drop; their data moves into the repository |
| `ch8/build.py`, `ch8/blockscan.sh` | Drop: `se push` and F38 replace them |
| `ch6/evidence/*.py` | Keep frozen as spike evidence |
| Branch `main` (the old SE, 272 script files) | Prior art only |

## Benchmarks

All benchmark work is owned by a bench manager session. The old bench manager and pilot sessions are closed. To run a
benchmark, start a new bench manager session from `BENCH-HANDOVER.md` on the orphan branch `bench-results`. That
branch owns every benchmark number: `LESSONS.md` and `runs/`. Do not copy its numbers into the book or the board;
refer to it. No run starts without the person.

Next for benchmarks: the Loop Tuner design (`designs/loop-tuner.md` on `bench-results`), a small `se next` test, and
the cheap third arm (a plain agent plus "ask for exact examples"). The open benchmarks so far do not test the bet
(RAID I1).

**Open, for the walk** (SE method or tool changes, found by the pilots, not yet made):
- No SE step owns the code: the default model ends at step 6.3, so the build has no step and no commit path.
- `se checkpoint` refuses while other changes are in the tree; agents loop on `git stash` and commit steps again.
- Kickoff does not ask about open points; it writes them as assumptions.
- `se trace` reads only items with front matter, not ids written inline (G1 in goals.md).
- `se new` never commits its own files, so a later checkpoint refuses them (`.gitignore`); agents commit them with plain git.
- A new task in a done project leaves SE green ("the work is done"): new input does not make the steps out of date.
- `RUNME setup install` does not replace an installed SE of the same version.
- SE's own process is costly on a small problem (benchmark lesson L2 and the `se-process` diagnostic).

**Iteration 2's first packages** (after the walk): the full installed model, `se next`, change intake, asking at
gaps; the MCP spike; the star architecture (CR-15).

## The person's expectations, from this iteration

- Guidance and tools serve the engineer as much as the agent: SE teaches the method while the engineer works.
- When told to do something, SE walks its own process. Only an explicit "skip the process" skips it.
- Agents write too much. Verbosity is stopped from the start, in prose and in code (backlog, "Verbosity").
- Each number has one owner that produces it; everyone else refers to it. Numbers that go out of date fast are not copied.
- Hard-to-measure things get no fake precision: rough markers of scale, not pass marks.
- Time has a low weight; tokens and quality count. Higher quality may cost more, in proportion.
- The Teams audio bridge is the first side tool, for a small `tools` folder. The person will send the existing code;
  judge whether to use it.

## What iteration 1 delivered
- **The concept book**, chapters 1 to 8: requirements, options, architecture, design, tests and the implementation. The closing note is at the top of [ch8/chapter8.md](ch8/chapter8.md).
- **The product**: SE in Go (`se/`), installed by `RUNME` at the repository root. `RUNME setup install` installs every missing dependency through the system package manager (apt; winget through `RUNME.ps1`, never run). Then it starts the person's agent with SE in the terminal. `RUNME showcase` starts the agent on a small sample goal.
- **The front page**: [README.md](README.md). The person wrote it. It is final; the person judges it, no test does.
- **Documentation v1**: [book/manifest.md](book/manifest.md), one file per chapter with a placeholder introduction and a generated part. Rendered with obs and obs-html: `OBS=<obs clone> sh book/build.sh` writes [book-out/se-book.html](book-out/se-book.html). `book/gen.py` is throw-away.
- **"Shipping"** means this artifact. No release branch exists; none was made.

## Where things are
- Repository `mb-89/SE`, branch `concept-research` only. Commit with `git -c core.hooksPath=/dev/null commit`.
- Change log: [changes/](changes/). CR-13 holds every change since gate 7, rows 1 to 846 and on.
- Gate reviews and answers: [gate-reviews/](gate-reviews/).
- Next-iteration input: [backlog.md](backlog.md) (one line per idea, with links).
- Benchmark: research in [ch8/benchmark-research.md](ch8/benchmark-research.md), the plan in [ch8/benchmark-proposal.md](ch8/benchmark-proposal.md), the pilots' brief in [ch8/bench-brief.md](ch8/bench-brief.md). Token counts of the first sessions: [ch8/token-counts.md](ch8/token-counts.md).
- Directions agreed for iteration 2: [ch8/flow-direction.md](ch8/flow-direction.md) (a plan, a design front and a build front, one review loop), [ch8/docs-direction.md](ch8/docs-direction.md).

## How to check the state
From `se/`:
- `go test ./...`: package tests.
- `go test ./tests/`: every work case, in memory with the fakes. This is the normal run.
- `SE_WRONG=1 go test ./tests/`: each case must fail when SE does nothing.
- `SE_REAL=1 go test ./internal/io/...`: the I/O suites, the doors against the real world, once.
- `SE_OVERHAUL=1 go test ./tests/`: only the time measurements (F10.v, Q2.v, Q2.vc, Q11.v). At overhauls.
- `SE_SUITE=1 go test ./tests/`: only the agent runs and judged tests, through a real model. At releases. Costs money.

## The person's standing rules
- **End every turn with the one thing.** In an interactive session, always say whether you need something from the person. If you do, name exactly one thing: the decision with the most impact.
- **Memory first.** Every case runs in memory. Only doors (I/O modules) meet the real world, once, through their I/O suites. Real runs are only agent runs and time measurements. No test runs twice, in two modes or to find flaky tests.
- **Test tiers.** Work tests always; time measurements only at overhauls; agent runs and judged tests only at releases.
- **Gate conditions block.** Every condition of a gate is fixed before further work. A non-blocking condition needs a stated, good reason. No gate passes with tests that fail for the wrong reason.
- **The bare host.** The only thing SE can rely on is the package manager (winget, apt). RUNME installs everything else, Git included. People who use Git know Git: the setup asks for the Git name and email only when Git has none.
- **The README is the front page.** No inside baseball: no Go, no build talk. The person owns its text.
- **Agents use MCP, people use the CLI** (from iteration 2, reverses CR-13 #814). Both are generated from the one registry, never by hand. Short, speaking tool names; descriptions load on demand. A spike first: how `se mcp` learns its chat.
- **No special treatment** for single commands (such as `se push release`).
- **obs and obs-html for documents.** Reports, field reports, retros, handovers and review documents are an obs vault
  (Markdown notes) built into one page with obs-html. Use what they provide; do not build a page by hand. obs and
  obs-html are accepted dependencies of SE's first iteration, Python and uv included, until the Go port replaces them.
  A handover is also published as a private artifact, so that it is not lost.
- **Bottom line up front, then progressive disclosure.** A document opens with its bottom line at the very top:
  the verdict and the actions. Then it goes over the whole matter again, with more detail on each pass. A reader
  reads from the top and stops at the depth they need; they never go through details to reach the actions. In an
  obs vault each chapter has one `[!bluf]` callout, whose first paragraph goes up into the abstract, and the
  chapters are ordered actions first, record last. In a retro the bottom line is what went badly and what we change.
- **Forgiveness, not permission.** Decide, record the choice and carry on. A question that `ch5/i2/records.md`
  answers is never asked again: follow the record and cite its id. Settled and not to be asked again: the proof of
  a person (DEC-U22) and the private pattern scrub (DEC-10c). An open point is only what no record answers and is
  hard to undo.
- **Merge and rerun before the report.** Every worker brief keeps this step: merge the integration branch, run all
  checks again, then report. A test must not depend on which fixtures or files other packages add.
- **The cockpit holds only what needs the person.** Every package's design input and output reach the cockpit,
  except boilerplate: the packages the plan marks trivial (DEC-U32), which the agent blesses and merges. Each item
  opens with an executive summary of exactly what the person blesses, in their terms; the documents are
  only for when that is unclear. A
  technical choice inside SE is the agent's, and recorded. A point settled in the chat leaves the cockpit.
- **A rule earns its keep.** A new process rule needs a failure that happened more than once or cost much. A slip
  that happened once is accepted, not ruled against.
- **One language.** Everything SE ships or tests is Go. This iteration's Python (chapter 6 and 7 checkers, chapter 8 tools, `tools/`, `book/gen.py`) is throw-away: port or drop it in iteration 2. obs and obs-html are the one accepted exception (above).
- **The card runner takes cards by itself.** A GitHub Actions job works one card at a time on API credits, with no
  session. Its report is a comment on the issue. `tools/card-runner.md` says what each comment asks of you.
  A design input of the runner is in the issue body and has no branch. A build of the runner ends in a pull
  request: merge it after the person blesses the output, and not before.
- **Agents pull their own cards.** A card with no tag goes to either box; `se:with-person` keeps it from the
  runner. A session takes a card only through `card_runner.py take`. A card with `se:runner` is the runner's
  now: do not change its labels, and do not push to its branch.
- **No sub-agents.** Delegated work runs as child sessions of the current session, which the person can watch; each reports to the integrator. One branch per session; the integrator merges.
- **Harness-neutral.** SE and its benchmark depend on no feature of one harness. Claude is built first; Copilot is
  backlogged (Story 13), not excluded. Windows is debt D1; macOS is untested.
- **No human tests**, TDD always.
- Simple technical English (ASD-STE100), sentences of at most 25 words. Each fact once. No ASCII diagrams.
- **No dates of discussions or decisions** in documents and on the board. Git knows when a line came in. Dates of sources (prior art) stay.
- The person's private data (name, email) and the corporate cockpit's data never go into the repository. Never name
  the corporate side in anything public; describe its ideas generically.
- No markers of the author's guesses in documents (F32.f): an open matter is an open point; else we are the source.
- Permanent documents get nothing that only organizes temporary work.
- Ask the person before a push or a pull request. Gate preparation commits may go to `concept-research`.
- Prior art means a real online search, with a link and a date per option.
- Trivial fixes: make them. Real choices: ask the person. When the person says "let's discuss", do not write it down yet.
- Gate verdicts: pass; pass once the blocking points are closed; or fail. Blocking is impact H, or impact M with difficulty H.

## Open at the close (carried to iteration 2)
- The outside review of the work since gate 8 round 2 (tiers, bare host, showcase, interactive start, the README) did not run. The person closed the iteration first. The first review of iteration 2 starts at the gate 8 round 2 state.
- `RUNME.ps1` (Windows) has never run, not even a parse.
- Q2.v (install time on a clean machine) has not run.
- The docs are not hosted as pages yet (backlog).
- Named gaps for the next chapter 8: the open points list in [ch8/chapter8.md](ch8/chapter8.md).
- 137 prose warnings of round 2 (mostly long sentences) stay.

## Lessons of iteration 1
- Workers in their own sessions and branches, merged by one integrator, worked. Row numbers in CR-13 collided twice: give each session its own range up front.
- Judged tests drift toward the judge's strictness. Write a rubric for the competent reader the person describes, and check the rubric before the run.
- A test that fails for the wrong reason hides real failures. `SE_WRONG=1` and the red classification catch it; run them before a gate.
- A long integrator session degrades. Hand over at the end of an iteration, or earlier.
- The harness's worktree isolation bases on `origin/main`, not on `concept-research`. Make worktrees by hand.
- Large board tables are the most expensive output. Keep outputs in Markdown.
- A session reports to whoever started it. Tell each worker session at the start whom it reports to.
- A benchmark pilot measures what actually ran. Check the transcripts for which SE steps ran before reading the scores.
- Hand over at the end of each chapter, not only each iteration: a fresh session per chapter avoids compaction.
