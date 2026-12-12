# Handover: SE, iteration 2, chapter 3 (walk in progress)

Chapters 1 and 2 are walked and Gates 1 and 2 passed. Chapter 3 is half walked: its first decisions are on the board.
The next session goes on with the chapter 3 walk, in the person's project (claude.ai Code project, as a thread).
Start from this file alone. Each chapter gets a fresh integrator session, so that no session runs long.

## Start here

**How we work.** Iteration 2 runs SE's own process by hand, against the boards. Every project that uses SE uses SE's
process, SE included. The integrator session is not an SE agent, so SE's hooks do not fire on it.

**The walk.** For each chapter: walk it with the person, put each change where it belongs, prepare the gate, then let
a fresh cloud session do the gate. Order: chapters 1 and 2 (done), chapter 3 (in progress), then the rest.

**Delegation.** Child sessions only (create_session), never sub-agents. Tell each child whom it reports to. A child
needs a branch that exists on GitHub: `concept-research`.

**Chapter 2 lives on three boards.** The main board holds the chapter, the context diagram and the RAID register.
The stories are on the learning path board, the use cases on the use case board:
- Learning path: slug `3579083e-4ea0-473c-a883-37d3e08aa2da`. A developer joins a team that uses SE; two weeks of
  days; stories branch from the days; Story 9 is a side story of the SE developer.
- Use cases UC1 to UC17: slug `ad830b92-336a-4175-9d03-92604f5d12a4`. Each names its stories and the assumptions it
  relies on ("Relies on").
- `tools/export_board.py` exports only the main board; a gate review needs all three.

## Decided in chapter 2

- **Notes and the retro.** A session keeps private notes ("make a note of this"). When it ends, they become a field
  report; both pass the private check. The retro reads the notes and field reports since the last retro, and the
  overridden guards. Claude first: notes in a session artifact; Copilot: local files. A session that ends without a
  report loses its notes (R18, accepted). Story 7, UC9.
- **Feature planning.** Streams exist only inside chapter 8 and are planned in chapter 7, with sync points between
  them. "Backlogged" is an attribute with a reason on any trace item; it clips the item and its subtree from the trace
  and the reviews. Only a person backlogs and signs off a gate; an agent may only at the top of the autonomy dial.
  Story 12, UC16.
- **Guards.** A wall by default. Each guard has an error level in the settings; overriding one, or all at once (god
  mode), is logged, and the retro reads it.
- **Workers.** Two caps, both settings: outside a wave one dispatcher, one integrator, one worker (the integrator may
  do the work itself); inside a wave about 3.
- **Delegation: no sub-agents.** Delegated work runs as child sessions of the current session: transparent, and they
  do not block. The code still assumes sub-agents at depth 3 (`se/internal/delegate`, A12, C1); change it.
- **Claude first.** Copilot support for the inner loop is backlogged; the adapters keep the door open.
- **Templates.** Iteration 2 builds them. DEC10 is dropped: a format is not a decision for the register. Chapter 3
  states what the source must do (F44 to F50, C10, C11); the format is a chapter 4 option. Class design:
  [backlog.md](backlog.md).
- **The cockpit is the person's main UI**: the review queue, the work buffer, the work in progress.
- **The inner loop prototype**: [ch8/inner-loop-prototype.md](ch8/inner-loop-prototype.md), a discussion and a
  build plan in stages. `se tick` decides, with no LLM; the integrator acts.
- **Pattern catalog** for step 4.3 and the overhaul: [patterns.md](patterns.md), a proposal.

## Chapter 3 so far

**On the board** (main board, chapter 3 tables `e336` and `e337`, RAID `e321`):
- F1: "with only Git present" dropped (G2-1).
- F7: a person or an agent asks; the answer changes no state; a test that two calls give the same answer.
- F33 traces to Tools, Efficiency. Q1 restated: same or better quality at lower total effort (tokens and the
  person's answers, blessings, tabs sent back, correction rounds), judged by three zones. Traces to Efficiency, I1.
- New: F41 "what next" in the flow; F42 state changes only through named tools, as events; F43 a step defined once,
  used with declared parameters; F44 template inheritance by delta, nesting; F45 where a value comes from;
  F46 frozen inputs per work item; F47 rigor per chapter; F48 one source file, derived views never committed;
  F49 data fields checked against the template; F50 checks and completion in the editor (LSP); F51 guards are a
  wall; F52 overrides logged; F53 only a person backlogs or signs off a gate.
- New constraints: C10 YAML for data people or agents edit (alone or as front matter), JSON only for protocols;
  C11 data fields are declarative.
- DEC10 deleted from the RAID register and its heat map (`e320`).
- Table `e336` grew by 15 rows; check that it still fits the chapter 3 container.

**Agreed, the design direction behind them** (for chapters 4 and 5, not requirements):
- `se next` computes the status from the plan, the event log and the steps, and writes nothing. `se tick` goes: it
  is `se next` while the project is in the flow. Queue and flow are project states, not session kinds.
- Pull with a short brief: next names the action, the item, what is missing, the tool. The full package is a
  separate read. Preparation work (a spike) is its own work item.
- A command piggybacked on the next call may change state: it travels with next, it is not part of it.
- The process model: a step template (suppliers, inputs, process, outputs, customers, enablers, parameters); a
  library of step definitions; one manifest per chapter that uses them, sets declared parameters (a Simulink
  mask) and holds the connections as wiki links. Overrides resolve down the chain: parent template, child, use.
  Instances link to the library, not copy. Manifests are Markdown too: the body is the chapter's introduction,
  so the book moves off the board. `model.toml` goes.
- Front matter is data, written only through SE's tools; the body is prose. The engine reads only front matter.
- F45 is the existing `se explain`, not a new command: one command per question.
- Red team mitigations taken: a fixed keyword list (strict-safe JSON Schema), at most 2 levels of `extends`, typed
  YAML decode that refuses unknown fields, anchors, aliases and tags; ids as strings; one formatter; a template
  `version` and `se migrate`. YAML library: `go.yaml.in/yaml/v3` (security fixes only) or `goccy/go-yaml`
  (active, better errors), a chapter 4 choice. Prior art: SPEM 2.0 and EPF Composer (method content vs process),
  Simulink library links and masks, Modelica modifiers, GitHub reusable workflows, Astro content collections,
  Doorstop, StrictDoc, Sphinx-Needs, Pkl, CUE, Kustomize. Search again for links when chapter 4 needs them.

**Parked by the person** (build in during chapter 3, or not at all):
- Read inputs once, cache them, batch every pass over a static list.
- Piggyback: findings ride on the next answer and do not block; SE's question is answered on the agent's next
  call; batched commands such as next plus take (take checks the item is still free). MCP has no protocol batches,
  so the batch goes into the tool's arguments.
- `se next` filtered by caller: on the CLI, what waits for a person; for an agent, what is pending in its own
  domain and project. Open: workers probably do not call next; their work item holds the task.

**Open questions for the walk:**
- Named values: prose cites a front matter field or a named number instead of writing the value. Not found in
  SE, Quackitect or kern; the person thinks it may exist on the corporate side. Ask before writing a requirement.
- UC10 says "standard links"; the person wants wiki links. Settle the wording.
- Rigor levels: F47 needs them defined. Prior art: quack v1 ladder (vibe, lean, systematic), quack v3
  `rigor_matrix/rows/`.
- The work item page's look: an interface requirement ([backlog.md](backlog.md)).
- A sandbox repository for stages 3 to 6 of the inner loop build plan.
- The iteration goal (for the chapter 7 plan): use SE without the whiteboard, with the SE agent running on the Go
  binary through its MCP server and hooks.
- Enforce the system's shape: "logic lives in the Go binary" and "functional core, imperative shell" as C kind
  constraints, chapter 5 governance rules, and a guardrail check (F38 extended to script files outside the
  bootstrap and to I/O outside the I/O modules).
- Requirements still missing for the other new stories and use cases (UC9 notes, UC13, UC14, UC15, UC17).
- Gate 3 preparation: `tools/export_board.py` exports only the main board; a gate review needs all three.

**Prior art found in this walk:** Quackitect v1 to v4 are remote branches `v1` to `v4` (the clone is shallow:
fetch them). v1 had Markdown templates with front matter in one home; v4 had YAML processes whose activities are
SIPOC rows; v5 copies the route into the ticket and freezes it. None had a step library with masks. The old SE
(`origin/main:docs/templates.md`) had Markdown template notes with typed fields, `extends`, versions and overlays.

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
| `tools/pugh.py`, `ch5/note51.py`, `ch5/arch.py` | Port: chapter 5 step tools |
| `ch4/step42.py`, `step43.py`, `step44.py` | Port: chapter 4 step tools |
| `ch6/check62.py`, `ch6/iface.py` | Port into `se check` |
| `ch7/lint.py`, `claims.py`, `matrix.py`, `waves.py`, `scaffold.py`, `units.py` | Port: chapter 7 tools |
| `tools/board.py`, `tools/export_board.py`, `book/gen.py`, `book/build.sh` | Drop when the board goes |
| Board writers and exporters in `ch4` to `ch8`, `ch6/contracts.py`, `ch6/designs.py`, `ch7/export_reqs.py`, `ch8/gate8.py` | Drop; their data moves into the repository |
| `ch8/build.py`, `ch8/blockscan.sh` | Drop: `se push` and F38 replace them |
| `ch6/evidence/*.py` | Keep frozen as spike evidence |
| Branch `main` (the old SE, 272 script files) | Prior art only |

## Gates

- The method is on the board's Methods page: gate preparation (e357), then rounds 1 to 8 (understandable and in form,
  verify, validate, goals and traces, red team, steelman, rate every finding, verdict).
- Gate preparation is always done. It is the last step that changes the work.
- The gate does not change anything; it only writes its report. A fresh cloud session reviews (the "goldfish"):
  give it the exported chapter (`tools/export_board.py`) and the method. It reports to the integrator.
- Verdicts: passed; passed once the listed fixes are made; failed. Failed means it is clear or very likely that we do
  not meet our goals, or the work is too incomplete to judge. Complete work with small flaws does not fail.
- The person gives the verdict. Record the person's answers in `answers.md` next to the report.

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

## The board

The board is a whiteboard artifact, slug `20692f79-3c29-47cc-ba39-941e40f6b13d`. Write protocol (also in note e385):
- Claim `board/claim-integrator` in its own call first. Read it with db_get; if it is missing, set it without ifVersion.
- Every update carries ifVersion. At most 50 ops a call.
- When ids are added, send the whole `board/meta` order and raise the "Next free id" in e385.
- Clear the claim with `{ids: {__delete__: true}}`.
- `tools/board.py plan ELEMENTS BOARD CHANGES --claim integrator --out DIR` makes the calls from a db_list snapshot.
  `tools/export_board.py` exports a page to Markdown for a reviewer.
- Partial updates merge deeply: `{"rows": {"r4": {"c5": "4"}}}` changes one cell of a table.

## What iteration 1 delivered
- **The concept book**, chapters 1 to 8: requirements, options, architecture, design, tests and the implementation. The closing note is at the top of [ch8/chapter8.md](ch8/chapter8.md).
- **The product**: SE in Go (`se/`), installed by `RUNME` at the repository root. `RUNME setup install` installs every missing dependency through the system package manager (apt; winget through `RUNME.ps1`, never run). Then it starts the person's agent with SE in the terminal. `RUNME showcase` starts the agent on a small sample goal.
- **The landing page**: [README.md](README.md). The person wrote it. It is final; the person judges it, no test does.
- **Documentation v1**: [book/manifest.md](book/manifest.md), one file per chapter with a placeholder introduction and a generated part. Rendered with obs and obs-html: `OBS=<obs clone> sh book/build.sh` writes [book-out/se-book.html](book-out/se-book.html). `book/gen.py` is throw-away.
- **"Shipping"** means this artifact. No release branch exists; none was made.

## Where things are
- Repository `mb-89/SE`, branch `concept-research` only. Commit with `git -c core.hooksPath=/dev/null commit`.
- Change log: [changes/](changes/). CR-13 holds every change since gate 7, rows 1 to 846 and on.
- Gate reviews and answers: [gate-reviews/](gate-reviews/).
- Next-iteration input: [backlog.md](backlog.md) (one line per idea, with links).
- Benchmark: research in [ch8/benchmark-research.md](ch8/benchmark-research.md), the plan in [ch8/benchmark-proposal.md](ch8/benchmark-proposal.md), the pilots' brief in [ch8/bench-brief.md](ch8/bench-brief.md). Token counts of the first sessions: [ch8/token-counts.md](ch8/token-counts.md).
- Directions agreed for iteration 2: [ch8/flow-direction.md](ch8/flow-direction.md) (a plan, a design front and a build front, one review loop), [ch8/docs-direction.md](ch8/docs-direction.md).
- The board (whiteboard artifact, slug `20692f79-3c29-47cc-ba39-941e40f6b13d`) holds the method models and gate results up to chapter 8 round 1, and iteration 2's work. Write to it with the protocol in its note e385; `tools/board.py plan` turns a change file into the write calls.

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
- **The README is a landing page.** No inside baseball: no Go, no build talk. The person owns its text.
- **Agents use MCP, people use the CLI** (from iteration 2, reverses CR-13 #814). Both are generated from the one registry, never by hand. Short, speaking tool names; descriptions load on demand. A spike first: how `se mcp` learns its chat.
- **No special treatment** for single commands (such as `se push release`).
- **One language.** Everything SE ships or tests is Go. This iteration's Python (chapter 6 and 7 checkers, chapter 8 tools, `tools/`, `book/gen.py`) is throw-away: port or drop it in iteration 2.
- **No sub-agents.** Delegated work runs as child sessions of the current session, which the person can watch; each reports to the integrator. One branch per session; the integrator lands.
- **Lenient by default.** Copilot is paused until January. Windows and macOS are test debt.
- **No human tests**, TDD always.
- Simple technical English (ASD-STE100), sentences of at most 25 words. Each fact once. No ASCII diagrams.
- **No dates of discussions or decisions** in documents and on the board. Git knows when a line came in. Dates of sources (prior art) stay.
- The person's private data (name, email) and the LUNA cockpit data never go into the repository.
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
- Workers in their own sessions and branches, landed by one integrator, worked. Row numbers in CR-13 collided twice: give each session its own range up front.
- Judged tests drift toward the judge's strictness. Write a rubric for the competent reader the person describes, and check the rubric before the run.
- A test that fails for the wrong reason hides real failures. `SE_WRONG=1` and the red classification catch it; run them before a gate.
- A long integrator session degrades. Hand over at the end of an iteration, or earlier.
- The harness's worktree isolation bases on `origin/main`, not on `concept-research`. Make worktrees by hand.
- Large board tables are the most expensive output. Keep outputs in Markdown.
- A session reports to whoever started it. Tell each worker session at the start whom it reports to.
- A benchmark pilot measures what actually ran. Check the transcripts for which SE steps ran before reading the scores.
- Hand over at the end of each chapter, not only each iteration: a fresh session per chapter avoids compaction.
