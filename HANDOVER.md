# Handover: SE concept book, first run (state on 7 Dec 2026, 21:40 UTC)

Read this first. The transcripts hold more detail, but you should not need them.

## Where things are
- Board (whiteboard artifact): slug `20692f79-3c29-47cc-ba39-941e40f6b13d`, https://claude.ai/artifact/518WpqqSdxeDUH5KTTfsbr. Page p1 holds the concept book (chapters as containers with step models), p2 the methods (gate review rounds e172 to e179), p4 the RAID register (table e321).
- Repository `mb-89/SE`, branch `concept-research` only. Commit with `git -c core.hooksPath=/dev/null commit`.
- `ch4/`: chapter 4 data and tools. `ch5/`: chapter 5 data, tools and outputs. `tools/`: shared tools. `gate-reviews/`: outside reviews and answers.

## State
- Gates 1 to 4 passed. Gate 4 answers and rated open points: `gate-reviews/gate4-answers.md` (also on the board under Gate 4, e946 to e948).
- Chapter 5 first pass is done. Outputs are in Markdown, not on the board (the person agreed: board writes are too expensive): `ch5/chapter5.md`, which links `ch5/5.1-pugh.md`, `ch5/spikes.md` and `ch5/5.4-records.md`.
- Gate 5: outside review done: `gate-reviews/gate5-first-pass.md`, 18 rated points. On the board: card e949 and table e950 (below the chapter 5 container), RAID rows r24 to r45 in e321. Proposed verdict: pass once points 1 and 2 are closed, no second review. Point 1: add the OS-level sandboxes of both harnesses (Copilot local sandbox, GA 7 Oct 2026; Claude Code Bash sandbox) as a K5 option, graft them into W, and move Q16 and the write part of Q3 onto them, with the hook as a second line. Point 2: give Q1 a budget for SE's own overhead per element, with a fitness test. The cheap non-blocking points (3 to 7) can close in the same pass.
- The person's answers to points 1, 2 and 11 (sandbox first, two-level benchmark, Go for fixed tools, discovery through generated skills and MCP): `gate-reviews/gate5-answers.md`. Next: put them into the data, then the person gives the Gate 5 verdict. Next talk: what could change this architecture, and how much breaks on a change back toward the old system.
- Then the person gives the Gate 5 verdict. After that the board format changes (the person finds it unreviewable). That is the next topic, before chapter 6.

## The chapter 5 result
The declared winner W is L1 Harness-native with two grafts: steps as build targets with scaffolds (K4.10, K4.11), and Microsoft APM as the installer (K1.14). Pugh: W 32, L1 26, L2 21, L4 3, L0 0, L3 vetoed. Nine elements (E1 Installer to E9 Learning). 17 qualities walked by a fresh agent: 4 addressed, 13 at risk, 0 unaddressed.

How W meets "runs in Claude Code and Copilot" (IF1):
- One source, two outputs. `apm.yml` declares skills, rules, agents, hooks and MCP servers with targets `claude` and `copilot`. `apm install` writes `.claude/` (and hooks into `.claude/settings.json`) for Claude Code, and `.github/` (hooks in `.github/hooks/`, skills in `.agents/skills/`) for Copilot. A lockfile pins each file by SHA-256.
- Shared formats both harnesses read: Agent Skills (an open standard since October 2026), AGENTS.md (Copilot reads it; Claude Code reads it when there is no CLAUDE.md), MCP.
- Harness-specific parts, kept thin: the hook payloads (camelCase against snake_case) need one small adapter per harness over the same check scripts; nested subagents need a spawn depth of 3 or more (Claude Code `CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH`, Copilot CLI default 4, VS Code off by default); "what loaded" comes from Claude's InstructionsLoaded hook and VS Code's Diagnostics view; usage comes from ccusage and Copilot's OpenTelemetry file.
- Everything also runs without an agent: a component registry generates the CLI and the task targets.
- Not yet tried on Copilot. The risks are RAID R5 to R17; the three biggest are in `ch5/chapter5.md` (hooks as the only write guard; many tools from several ecosystems; harness features that differ).

## Tools (all deterministic; same input, same output)
- `tools/board.py plan EL.jsonl BOARD.jsonl CHANGES.json --claim c15skb05 --out DIR`: plans board writes from a db_list snapshot (as_file). Call 1 is the claim, call 2 holds the elements, the meta order, the "Next free id" note (e385) and the claim clear. CHANGES.json: `{"set":{id:data},"update":{id:partial},"delete":[ids]}`. Next free id: e951.
- `tools/trace.py ch4/ch3.json ch4/functions.json ch4/step44.out.json --criteria ch4/criteria.json --map ch4/option_functions.json`: source → requirement → function → option → candidate. 0 gaps now.
- `tools/pugh.py ch4/criteria.json ch5/marks.json`: totals, vetoes, Pareto front, weak spots, weight and mark flips.
- `ch4/step43.py`, `ch4/step44.py`: options and candidates (IDs are stable; new options append at the end of a cluster).
- `ch5/arch.py records|seed|measure`: decision record drafts, element seed, numbers per element and the requirement count. `ch5/step55.ts`: clustering (it grouped almost nothing on the seed). `ch5/export5.py`: rebuilds `ch5/chapter5.md`.

## The person's standing rules
- Simple technical English (ASD-STE100). Each fact once. No history, no forward claims.
- Old systems are input, not answers. Prior art before solutions, and prior art means a real online search: start from what changed (vendor changelogs, GitHub search, package registries, standards bodies), one query per function, a link and a date per option. Memory only gives search words.
- Trivial fixes: make them. Real choices: ask the person. When the person says "let's discuss", do not write it down yet.
- At most one sub-agent at a time, in the background.
- Do mechanical work with tools; use judgment where it matters.
- Gate verdicts: pass; pass once the blocking points are closed (no second review); or fail. Rate each open point by impact and difficulty; blocking is impact H, or impact M with difficulty H.
- Board writes: claim first, ifVersion on every update, at most 50 ops a call, the whole order list in board/meta, update the e385 note, clear the claim last, read before you write (the person edits at the same time).

## Lessons of this run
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
