**Gate 4: answers to the review** (the review is in `gate-reviews/gate4-first-pass.md`)

A candidate is one full design: for each cluster row of the box, it takes one choice of options. L0 to L4 are the candidates.

Each open point is rated like a risk. Impact: what breaks if it stays open. Difficulty: how hard it is to close, or how likely it is that it cannot be closed. Blocking: impact H, or impact M with difficulty H. Gate 4 passes when the blocking points are closed. No second review.

| # | Open point | Impact | Difficulty | Blocking | Status |
|---|---|---|---|---|---|
| 1 | No option for f15 Explain the guidance (F9) in any candidate | H | L | yes | Closed: the miss check found 6 options. L1: `se explain` from frontmatter and a load ledger, plus the InstructionsLoaded hook and the VS Code Diagnostics view. L2: `se explain`. L4: the vendor views. L0 lists it as absent by decision |
| 2 | The search missed 2026 prior art that the reviewer found (Agent Plugins 1.0, AGENTS.md, Agent Skills standard, Markdown trace tools, GSD) | H | L | yes | Closed. Cause: the first search took its list from the model's memory and used the web only to confirm those names. Fix: a miss check went online by function; 4.3 prior art must now search online, from what changed, with a link and date per option. The miss check ran (41 options, 6 prunes, all 8 claims confirmed); the new options are in the candidates; 4.3 has a miss-check step: one query per function, in vendor changelogs, standards bodies and package registries |
| 3 | A7 rests on an old fact (Copilot reads Claude's manifest) | H | L | yes | Closed: A7 is now: one package with two manifests (Agent Plugins 1.0, Claude's plugin.json) registers SE in both harnesses |
| 4 | Chapter 3 gaps: Modularity and Without an agent had no requirement; F8, F20, F28, Q5 had no source | H | L | yes | Closed: Q17 (modularity, a quality), F34 (every step and tool from a CLI); sources added |
| 5 | Each candidate missed 2 to 10 functions | H | L | yes | Closed: gaps filled; the reference candidate L3 and the baseline L0 list their gaps as absent by design; `tools/trace.py` gives 0 gaps |
| 6 | The candidate check was hollow (list indices, 5 pairs) | H | L | yes | Closed: `tools/trace.py` checks source → requirement → function → option → candidate by ID |
| 7 | Shape missing: SE as its own agent on the vendor SDKs (its own agent loop, outside the Claude Code and Copilot apps) | L | L | no | Closed: out. It breaks IF1 (SE runs as an agent in Claude Code and in Copilot). The SDK options stay in the list, unused |
| 8 | 4.1 has no black box | L | L | no | Closed: boundary flows per outside actor, from `functions.json` |
| 9 | Two prunes break no requirement | L | L | no | Closed: marked as known failures |
| 10 | Own review rounds in 4.5 not run before the outside review | M | L | no | Accepted: the outside review ran the rounds; 4.3 now has a miss check |
| 11 | Pre-push hooks can be skipped (A8) | M | M | no | Moved to 5.2 |
| 12 | A row in a candidate can hold more than one option | M | M | no | Kept: options that work together are one choice; the alternatives are in the other candidates |
| 13 | Too much text for the decision value | M | M | no | The board format changes after this run |
| 14 | Effort undercounted (researcher tokens) | M | L | no | Token count across all sessions at the end of the run |
| 15 | The 3 judgment exclusions are not checked by the person | L | L | no | Delegated, like the criteria order and weights |

Rejected:
- "SE owns design input, an outside framework does design output" as a missing candidate. SE writes design input as Obsidian-compatible Markdown, so other tools can connect to it. SE builds its own design-output guidance. No candidate for an outside framework is wanted.
- "A7 to A11 are in no file": they are in the RAID register (RAID page).

Verdict, by the person (7 Dec): pass. All blocking points are closed; no second review.
