# Handover: SE concept book, first run (state on 9 Dec 2026, early morning UTC)

Read this first. The transcripts hold more detail, but you should not need them.

## Where things are
- Board (whiteboard artifact): slug `20692f79-3c29-47cc-ba39-941e40f6b13d`, https://claude.ai/artifact/518WpqqSdxeDUH5KTTfsbr. Page p1 holds the concept book (chapters as containers with step models), p2 the methods (gate review rounds e172 to e179), p4 the RAID register (table e321).
- Repository `mb-89/SE`, branch `concept-research` only. Commit with `git -c core.hooksPath=/dev/null commit`.
- `ch4/`: chapter 4 data and tools. `ch5/`: chapter 5 data, tools and outputs. `tools/`: shared tools. `gate-reviews/`: outside reviews and answers.

## State
- Gates 1 to 4 passed. Gate 4 answers and rated open points: `gate-reviews/gate4-answers.md` (also on the board under Gate 4, e946 to e948).
- Chapter 5 first pass is done. Outputs are in Markdown, not on the board (the person agreed: board writes are too expensive): `ch5/chapter5.md`, which links `ch5/5.1-pugh.md`, `ch5/spikes.md` and `ch5/5.4-records.md`.
- Gate 5 passed (7 Dec): `gate-reviews/gate5-first-pass.md`, answers and changes in `gate-reviews/gate5-answers.md`. Board: Gate 5 e754, card e949, table e950 (points 3 to 18 open as notes), RAID rows r24 to r45 in e321, backlog card e951 (talk items: change impact, tool dependency rule, sandbox-only access through SE tools, the two benchmarks).
- Chapter 6 (Design) method agreed on 8 Dec: 6.1 Interfaces (all at once), 6.2 Element design (one element at a time, just enough: full design only where a decision is expensive to change after the build), 6.3 Gate preparation. Board: container e952, step models e974 (6.1) and e976 (6.2), result card e978. Sources: `ch6/sources.md`. The case per element moved into 5.5 (step 7 there).
- Chapter 6 first pass done: `ch6/chapter6.md` (outputs, gate preparation, open points), `ch6/pages/index.html` (one design page per element). Gate 6 passed (8 Dec): review `gate-reviews/gate6-first-pass.md`, answers and verdict `gate-reviews/gate6-answers.md`; board card e980, table e982.
- CR-1 (stories 3.1 and 3.2) fed forward through chapters 2 to 6: `changes/CR-1.md`. Delta review `gate-reviews/cr1-delta.md`; answers `gate-reviews/cr1-answers.md` (blocking #1 to #3 fixed); board card e990, table e991. Verdict per gate: the person's (round 8).
- CR-1 and CR-2 done and blessed (8 Dec): `changes/`, reviews in `gate-reviews/` (cr1-*, package-*). The person's rules from it: a CR's verdict is one blessing, and each gate it crosses counts as passed; SE guards against mistakes, not malice (log and retro); a release runs in its own new chat with the release agent; parallel workers each in their own git worktree.
- CR-3 (testability: I/O modules, block lists, contract suites; C8, C9, F38, F39; element E10 Outside) fed through chapters 3 to 6: `changes/CR-3.md`. The person's go-ahead (8 Dec): "now you go running, you do what you planned".
- CR-4 (catch-up before the build) decided and fed through chapters 3 to 7: `changes/CR-4.md` (decisions, the person's words), input `changes/CR-4-inventory.md`. Key rules: landing refuses only error and critical findings, a release any warning; no ratchet; one prose review agent over all prose at the end of implementation (warnings for now); only winget or apt as the start of every install chain; every component removable through the RUNME script; no machine factor (ratio to a reference task); new contracts C41 stored formats, C42 process model, C43 answers and refusals.
- Chapter 7 Tests: method on the board (e992 to e1012), `ch7/method7.md`. Wave 0: `ch7/wave0.md` (Claude halves done; Copilot halves wait for the person's machine). Cases: `se/tests/cases/*.json`; matrix `ch7/matrix.py --tests ch7/tests.json` (from `ch7/board-export.json`, made by `ch7/export_reqs.py` from a board snapshot); drafts `ch7/scaffold.py`; waves `ch7/waves.py`. Runner: in memory with the fakes by default, `SE_MODE=real` for the wave's integration test.
- Backlog (ideas and open work for the next iteration): `backlog.md`.
- Chapter 8 Implementation: method `ch8/method8.md` (board container e1020; from `ch8/board8.py`).
- Chapter 8 build (8 to 9 Dec, unattended), built; gate 8 prepared in `ch8/chapter8.md`, which owns the open questions and gaps.
  - Tools: `ch8/build.py status|brief|land`, `ch8/blockscan.sh se`, `ch8/gate8.py` (the cases that are not ready, by how they are checked).
  - Workers: one at a time, each in its own worktree (see Lessons). Brief: `ch8/worker.md`. Hand-in notes: `ch8/progress.md`.
  - Wave state: `git log --grep SE-Wave`. For details, see `ch8/wave-notes.md`. Reviews: `ch8/review-w1.md` to `ch8/review-w5.md`. Prose review: `ch8/prose-review.md`.
  - Change requests CR-5 to CR-8 (`changes/`): decided by the integrator, open to the person's review. CR-9: from the person's answers.
  - After each review: contract gaps into a CR (`ch6/contracts.py`, then `ch7/scaffold.py`; never change an existing contract line's text without restoring its written case), a case writer for the drafts, then fix items, then the wave's own items.
  - **Rework since 9 Dec evening (the person's order):** gate 7 failed on its outside review (`gate-reviews/gate7-first-pass.md`, answers `gate7-answers.md`); gate 8's pass stands on weak tests, so chapter 7 is reworked and chapter 8 runs again to green and a new gate 8. Method 7, second version: `ch7/method7.md` (board e992 to e1012). CR-11 and CR-12 fed through chapters 2, 3 and 6 (F40 new, C44 the OS door; choices for the person at the end of each CR). Steps: runner upgrade (session "SE ch7 rework: test runner upgrade"), then case writers by scope (stories and use cases; requirements; C01 to C22; C23 to C44 and the I/O suites; designs and evals), each its own session, one at a time, gaps into `changes/CR-13.md`; then an independent look back, waves, red, gate 7 review; then chapter 8 to green, gate 8 review. Workers now run as separate sessions the person can watch, and report to the integrator session.
  - Documentation direction (agreed): `ch8/docs-direction.md`; chapters 9 and 10 go if it holds.
  - Flow direction for the second iteration (agreed 9 Dec): `ch8/flow-direction.md`. The plan replaces the waves in chapter 7 (renamed: tests and planning); chapter 8 runs a design front and a build front with reviews between; the review loop (checks, reviewer agent, the person's small queue) becomes the one way SE asks the person for a decision, in every chapter. Research: `ch8/flow-research.md` (in progress).
  - The person's decisions of 9 Dec (Copilot paused until January; lenient by default; `RUNME setup` owns the life cycle): end of `gate-reviews/gate8-answers.md`.
  - Next: the person's gate 8 verdict (`gate-reviews/gate8-answers.md`: accept or reverse CR-5 to CR-8 and CR-10; the default of `step.land.manual`). Then chapter 9. Backlog for the next session: group SE's code folders (rule of 5).

## The chapter 5 result
The declared winner W is L1 Harness-native with three grafts: steps as build targets with scaffolds (K4.10, K4.11), Microsoft APM as the installer (K1.14), and the harness sandboxes as the first write guard (K5.21, added at Gate 5). Pugh: W 35, L1 26, L2 21, L4 3, L0 0, L3 vetoed. Nine elements then (E1 Installer to E9 Learning); CR-3 added E10 Outside. 17 qualities walked by a fresh agent: 4 addressed, 13 at risk, 0 unaddressed.

How W meets "runs in Claude Code and Copilot" (IF1):
- One source, two outputs. `apm.yml` declares skills, rules, agents, hooks and MCP servers with targets `claude` and `copilot`. `apm install` writes `.claude/` (and hooks into `.claude/settings.json`) for Claude Code, and `.github/` (hooks in `.github/hooks/`, skills in `.agents/skills/`) for Copilot. A lockfile pins each file by SHA-256.
- Shared formats both harnesses read: Agent Skills (an open standard since October 2026), AGENTS.md (Copilot reads it; Claude Code reads it when there is no CLAUDE.md), MCP.
- Harness-specific parts, kept thin: the hook payloads (camelCase against snake_case) need one small adapter per harness over the same check scripts; nested subagents need a spawn depth of 3 or more (Claude Code `CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH`, Copilot CLI default 4, VS Code off by default); "what loaded" comes from Claude's InstructionsLoaded hook and VS Code's Diagnostics view; usage comes from ccusage and Copilot's OpenTelemetry file.
- Everything also runs without an agent: a component registry generates the CLI and the task targets.
- Not yet tried on Copilot. The risks are RAID R5 to R17; the three biggest are in `ch5/chapter5.md` (hooks as the only write guard; many tools from several ecosystems; harness features that differ).

## Tools (all deterministic; same input, same output)
- `ch6/iface.py list` and `ch6/iface.py check ch6/contracts.json ch6/designs.json`: crossing flows, outside flows, stores; one contract and one owner each; both ends name the contract. `ch6/contracts.py` and `ch6/designs.py` hold the data and write the JSON.
- `ch6/check62.py ch6/designs.json`: requirements per element covered, budgets add up, no path with two owners, full designs complete. `ch6/pages.py`: the HTML pages. `ch6/export6.py`: rebuilds `ch6/chapter6.md`.
- `tools/board.py plan EL.jsonl BOARD.jsonl CHANGES.json --claim c15skb05 --out DIR`: plans board writes from a db_list snapshot (as_file). Call 1 is the claim, call 2 holds the elements, the meta order, the "Next free id" note (e385) and the claim clear. CHANGES.json: `{"set":{id:data},"update":{id:partial},"delete":[ids]}`. Next free id: see the e385 note (e1052 on 8 Dec).
- `tools/trace.py ch4/ch3.json ch4/functions.json ch4/step44.out.json --criteria ch4/criteria.json --map ch4/option_functions.json`: source → requirement → function → option → candidate. 0 gaps now.
- `tools/pugh.py ch4/criteria.json ch5/marks.json`: totals, vetoes, Pareto front, weak spots, weight and mark flips.
- `ch4/step43.py`, `ch4/step44.py`: options and candidates (IDs are stable; new options append at the end of a cluster).
- `ch5/arch.py records|seed|measure`: decision record drafts, element seed, numbers per element and the requirement count. `ch5/step55.ts`: clustering (it grouped almost nothing on the seed). `ch5/export5.py`: rebuilds `ch5/chapter5.md`.

## The person's standing rules
- **End every turn with the one thing (10 Dec).** In an interactive session, always end by saying whether you need something from the person. If you do, name exactly one thing: the decision with the most impact. Never more than one.
- **Memory first (10 Dec).** Test in memory everything that can reasonably be tested in memory. Test outside memory only what needs the outside. Never run the same case in both modes.
- **Gate conditions block (10 Dec).** A gate that passes with conditions means: fix the conditions before any further work. Every condition is blocking by default. A non-blocking condition needs a stated, good reason.
- **Exact examples in chapter 6 (proposed 9 Dec, next iteration).** Every contract line is an exact example: the call, the exact answer, the exit code, what changes and what stays. A tool checks the form. Then chapter 7 is transcription, and a gap shows at chapter 6, not at a review or in the build (CR-5 to CR-10 and CR-13 found 61 use lines that were missing or vague). No "manual" escape: a line that cannot be exact is a gap.
- **One language (decided 9 Dec, applies from the next iteration).** Everything that is part of SE's output, and everything we write a test for, is in the one tested language, Go, as an `se` tool or package with its own cases. Writing a test for something is the sign that it is not a throw-away script. No Python (we do not test Python). Exception: the setup that must run before SE exists (`RUNME setup` bootstrap). This iteration keeps its Python scripts to finish the loop; they are throw-away. To port or drop in the next iteration: the chapter 7 checkers (`ch7/matrix.py`, `waves.py`, `claims.py`, `lint.py`, `units.py`), the chapter 6 checks (`ch6/iface.py`, `check62.py`, and the generators `contracts.py`, `designs.py`), the chapter 8 tools (`ch8/build.py`, `gate8.py`, `blockscan.sh`), `tools/trace.py` (`se trace` is a stub), `tools/pugh.py`, and the board exports (they go with the board).
- Simple technical English (ASD-STE100). Each fact once. No history, no forward claims.
- Old systems are input, not answers. Prior art before solutions, and prior art means a real online search: start from what changed (vendor changelogs, GitHub search, package registries, standards bodies), one query per function, a link and a date per option. Memory only gives search words.
- Trivial fixes: make them. Real choices: ask the person. When the person says "let's discuss", do not write it down yet.
- No sub-agents, ever: they cannot be seen. Delegated work runs as sessions the person can watch, and each reports back with a message. Sessions may run in parallel when their inputs are ready and each works in its own files. The number of parallel sessions is governed by a fixed rule or, once it is in place, by the flow (`ch8/flow-direction.md`); too many lose sync.
- Only the person changes settings; SE guards against mistakes, not malice. A session is one chat. Releases run in their own new chat with the release agent.
- One system language for SE's own code (Go now; quick to install). Agents choose the language of ad hoc scripts freely; code SE keeps and tests is never a script.
- The method is for any engineering field: no tool or harness names in step models.
- No step that only checks again; just enough in every step. Ask a question when its answer can still be used without a loop.
- While the process is under discussion, run no tools on the content.
- Do mechanical work with tools; use judgment where it matters.
- Gate verdicts: pass; pass once the blocking points are closed (no second review); or fail. Rate each open point by impact and difficulty; blocking is impact H, or impact M with difficulty H.
- Board writes: claim first (if the claim document is gone, create it with set and no ifVersion), ifVersion on every update, at most 50 ops a call, the whole order list in board/meta, update the e385 note, clear the claim last, read before you write (the person edits at the same time).

## Lessons of this run
- Build workers: the harness's own worktree isolation bases the worktree on `origin/main` (the old SE), not on `concept-research`. Make the worktree yourself (`git worktree add -b build/<item> /home/user/wt/<item> concept-research`) and point the worker at it; land with `ch8/build.py land build/<item>`.
- The first option search used memory and only confirmed names on the web; the reviewer found 2026 tools it missed. Fixed in the 4.3 method (miss check, online-first).
- A trace tool would have found the chapter 3 gaps early. Run `tools/trace.py` at every gate.
- This cloud environment sets `CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH=1`; a `claude -p` run with depth 3 showed nesting works.
- Large tables on the board are the most expensive part; keep outputs in Markdown and put only gate results on the board.

## Token counts (from the transcripts, for the benchmark)
This session (`d6d79261-69f8-57ec-96dd-9817f18722c3`, transcript `/root/.claude/projects/-home-user-SE/d6d79261-69f8-57ec-96dd-9817f18722c3.jsonl`). Output tokens are the measure of work; the cache reads grow with the context size (about 220k to 290k tokens a call in the main session), not with the work.

| Phase (UTC) | Main calls | Main output | Sub-agent calls | Sub-agent output |
|---|---|---|---|---|
| 17:00 to 20:24 method talk for chapters 4 and 5, board | 296 | 323,564 | 119 | 64,955 |
| 20:24 to 20:44 chapter 4 run | 78 | 125,643 | 34 | 32,087 |
| 20:44 to 21:14 Gate 4 review and fixes | 81 | 108,725 | 33 | 48,070 |
| 21:14 to 21:30 chapter 5 run | 84 | 75,131 | 32 | 51,360 |
| 21:30 on handover, Gate 5 review end | 9 | 9,841 | 29 | 35,484 |

Session total: 540 main calls, 634,148 main output; 244 sub-agent calls, 218,958 sub-agent output (the Gate 5 review agent alone reported 204,709 tokens in total). Spike run (`claude -p`): 11 calls, 2,281 output.

Earlier sessions (chapters 1 to 3, archived) are not in these numbers: find them with `list_sessions` (claude-code-remote) and count their events with `list_events`. To count again, sum `message.usage` per unique `message.id` over the session's JSONL and its `subagents/` folder, split by timestamp.
