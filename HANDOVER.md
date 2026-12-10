# Handover: SE, iteration 2 starts

Iteration 1 is closed. Iteration 2 has started with stories and benchmarks. Start the next session from this file alone.

## Iteration 2: read this first

**How we work.** Iteration 2 runs SE's own process by hand, against the board. Iteration 3 moves to SE's own tooling
(Markdown, templates) and leaves the board. Every project that uses SE uses SE's process, SE included. The integrator
session is not an SE agent, so SE's hooks do not fire on it.

**Next session: walk the walk.** The person and the integrator walk chapter 2 and then chapter 3 with the new stories,
and do the details. In this order:
1. **Chapter 2, the learning path** (board container e1064: table e1066, notes e1067). "You" are a developer who joins
   a team that uses SE. The path runs over two weeks; the stories branch from it. The notes card lists the decisions
   and the open points.
2. **The new stories.** Story 9, develop and release SE (e1054), a side story. Story 10, bless a work item (e1070).
   Story 11, build your product on two fronts (e1074). Then their use cases, the context diagram and the
   requirements in chapter 3, with traces and reviews. The notes in e1057 and e1058 are Story 9's trace draft.
3. **The work item's form** (Story 10; [ch8/flow-direction.md](ch8/flow-direction.md), "The work item"). Draft its
   look as an HTML mock-up. Drafting the look is design input, like an interface: implementation comes later. The
   person wants energy put into this form, because it is used everywhere: it is how SE asks the person to decide.
4. **The method for the rest:** the review queue holds work items. The plan and the two fronts are defined when we
   reach chapter 7 (assumed: chapter 7 becomes "tests and planning").
5. **Iteration 2's plan:** the SE breakages below, the MCP spike, the star architecture (CR-15).

**Board layout, chapter 2.** Middle column, the stories in path order: 1, 3, 10, 3.1, 9, 2, 3.2, 11, 5. Right column:
the learning path, then "Off the path" (stories 4, 6, 7, 8), then the Gate 2 review. Next free id: see e385.

**The person's expectations, new in this session.**
- Guidance and tools serve the engineer as much as the agent: SE teaches the method while the engineer works.
- When told to do something, SE does it through its own method, not freestyle.
- Agents write too much. Verbosity is stopped from the start, in prose and in code (backlog, "Verbosity").
- The Teams audio bridge is the first side tool, for a small `tools` folder. The person sends it later.

**Benchmarks.** The bench manager session (session_01HPuFoJB2tNQt7gLYJTWPLy) owns all benchmark work. Results go to
the orphan branch `bench-results`. After each run it writes learnings.md: findings, causes from the transcripts, and
ranked change-request candidates. The pilots: SlopCodeBench (session_01HPuFoKuoemiTcRqiNdP2m4, branch
`bench/scb-pilot`) and ICAE-Bench (session_01HPuFoFsnkZYHm5bxuCSpEQ, branch `bench/icae-pilot`). Forward any pilot
message that reaches the integrator to the bench manager.

**Overnight.** A worker session (session_01HPuFoGJiSxGPZLTsQUSETD, branch `fix/pilot-breakages`) fixes the breakages
below, with no change to the method. The integrator lands the fix on `concept-research` and sends the commit to the
bench manager, which then runs stage 2 on it (proposal, section 6), after a gate check that SE's process runs. The
diagnostic `se-process` (the SE agent told to follow SE's process) also finishes. The person's rule for the fix: when
SE is given a task, it walks its own process from top to bottom; only an explicit "skip the process" skips it.

What the pilots show, at n = 1:
- On SlopCodeBench the two arms cannot be told apart. Hidden tests 91.4% bare, 87.8% SE; cost and verbosity inside
  noise. The regression gap is two early misses counted again at each later checkpoint.
- On ICAE-Bench SE passed 52% strict against 25%, mostly through one task where the bare agent used a wrong format.
- **SE's process never ran.** The agent read "next: kickoff" and skipped it every time.
- The bench manager's summary and ranked change-request candidates: `runs/PILOT-SUMMARY.md` on `bench-results`.
  Benchmark cost so far about $77, of which $26 was an ICAE harness fault. Its advice: run stage 2 only after the
  first three breakages below are fixed (kickoff, `se` on PATH, headless install).

**SE breakages found by the pilots: fixed** (branch `fix/pilot-breakages`, landed at e82b02f3). A task now means
walking SE's process; `se` is on the agent's PATH; the install runs headless; the session start names version, docs
and next step; the friction from the `se-process` diagnostic is gone (checkpoint, explain, trace, change, config,
step done). Stage 2 runs on this version.

**Open, for the walk** (method or tool changes, not made in the fix):
- No SE step owns the code: the default model ends at step 6.3, so the build has no step and no commit path.
- `se checkpoint` refuses while other changes are in the tree; agents loop on `git stash` and commit steps again.
- Kickoff does not ask about open points; it writes them as assumptions.
- `se trace` reads only items with front matter, not ids written inline (G1 in goals.md).
- `se new` never commits its own files, so a later checkpoint refuses them (`.gitignore`); agents commit them with plain git.
- A new task in a done project leaves SE green ("the work is done"): new input does not make the steps out of date.
- `RUNME setup install` does not replace an installed SE of the same version.
- The process costs 3.4 times a bare run on one problem (diagnostic, n = 1); SE's own steps took 56% of the output.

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
