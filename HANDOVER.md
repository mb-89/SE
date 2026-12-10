# Handover: SE, after iteration 1 (state on 10 Dec 2026, evening UTC)

Iteration 1 is closed. The person closed it on 10 Dec. Start the next session from this file alone. Nothing in iteration 1 needs to change; its open points are carried below.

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
- Benchmark design (research only, nothing built): [ch8/benchmark-research.md](ch8/benchmark-research.md). Token counts of the first sessions: [ch8/token-counts.md](ch8/token-counts.md). The person gives the benchmark to a new session.
- Directions agreed for iteration 2: [ch8/flow-direction.md](ch8/flow-direction.md) (a plan, a design front and a build front, one review loop), [ch8/docs-direction.md](ch8/docs-direction.md).
- The board (whiteboard artifact, slug `20692f79-3c29-47cc-ba39-941e40f6b13d`) holds the method models and gate results up to chapter 8 round 1. Since then the outputs are Markdown only.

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
- The outside review of the work since gate 8 round 2 (10 Dec: tiers, bare host, showcase, interactive start, the README) did not run. The person closed the iteration first. The first review of iteration 2 starts at the gate 8 round 2 state.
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
