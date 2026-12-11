# Handover: SE, iteration 2, chapter 2

Iteration 1 is closed. In iteration 2, chapter 1 is walked and Gate 1 passed. The next session walks chapter 2.
Start the next session from this file alone. Each chapter gets a fresh integrator session, so that no session runs long.

## Start here

**How we work.** Iteration 2 runs SE's own process by hand, against the board. Iteration 3 moves to SE's own tooling
(Markdown, templates) and leaves the board. Every project that uses SE uses SE's process, SE included. The integrator
session is not an SE agent, so SE's hooks do not fire on it.

**The walk.** For each chapter: walk it with the person, put each change where it belongs, prepare the gate, then let
a fresh cloud session do the gate. Order: chapter 1 (done), chapter 2 (next), chapter 3, then the rest.

**Chapter 1: done.** Gate 1 passed. The review, the person's answers and the notes for later chapters are in
[gate-reviews/i2-gate1/](gate-reviews/i2-gate1/) (`report.md`, `answers.md`). Read `answers.md` first: its section
"Notes for later reviews" is the input to chapters 2 and 3.

## Next: chapter 2

Read the board's chapter 2 first (Concept book page). Then walk these, with the person:
1. **The learning path** (container e1064: table e1066, notes e1067). "You" are a developer who joins a team that uses
   SE. The path runs over two weeks, with days; the stories branch from it. Side stories exist per human stakeholder
   (the SE developer in Story 9; a product manager later). The notes card lists decisions and open points.
2. **The new stories.** Story 9, develop and release SE (e1054), a side story. Story 10, bless a work item (e1070).
   Story 11, build your product on two fronts (e1074). Notes e1057 and e1058 are Story 9's trace draft.
3. **The notes system** (a chapter 2 function, from Gate 1). A review writes notes about later chapters; they do not
   count in its verdict; the next chapter's review reads them. Gate preparation lists the last review's open points
   and notes, each with its state (method page, e357 and e178).
4. **Feature planning: to discuss with the person; not decided.** Ideas and stories can be written early, in full, but
   one iteration cannot take all of them. Something must decide what goes into which iteration. The person's leaning:
   this sits after chapter 2, at chapter 2's granularity. A story or idea is enabled "later" and waits in the backlog.
   Detailed decisions made too early get reverted, because things change. Discuss before writing anything down.
5. **The work item's form** (Story 10; [ch8/flow-direction.md](ch8/flow-direction.md), "The work item"). Draft its
   look as an HTML mock-up. The look is design input, like an interface. It is used everywhere: it is how SE asks the
   person to decide. The person wants energy put into it.
6. **Gate 2**: prepare it, then a fresh cloud session reviews (board e387 "How to run a gate"). The Gate 2 review card
   is e284.

**Board layout, chapter 2.** Middle column, the stories in path order: 1, 3, 10, 3.1, 9, 2, 3.2, 11, 5. Right column:
the learning path, then "Off the path" (stories 4, 6, 7, 8), then the Gate 2 review.

**After chapter 2: chapter 3.** Use cases, the context diagram and the requirements for the new stories, with traces.
The Gate 1 notes for chapter 3: restate Q1 without its time target; retrace Q1 and F33 from the old "Speed" to
Efficiency or Tools; judge Q1 by three zones (clear failure, clear win, the middle), not by exact thresholds.

**Naming.** Review findings are numbered F1, F2 and so on in each report. Requirements in chapter 3 also use F
(functional). The person found this confusing: give review findings their own prefix from Gate 2 on.

**Still unsettled.** Does iteration 2 build the templates and their HTML rendering, or only draft them? The
integrator recommended building them in iteration 2. The person has not answered.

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
- **No sub-agents.** Delegated work runs as cloud sessions the person can watch; each reports to the integrator with a message. One branch per session; the integrator lands.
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
