**CR-7: contract gaps found in wave 3** (9 Dec 2026)

State: decided by the integrator during the unattended build (8.4); open to the person's review. Input: [ch8/review-w3.md](../ch8/review-w3.md) (findings 1, 3, 13, 20, 21, 22) and the wave 3 part of [ch8/wave-notes.md](../ch8/wave-notes.md).

## Decisions
| # | Source | Contract | Decision |
|---|---|---|---|
| G1 | f1 | C28 | `se mcp` serves the agent: every tools/call is the agent's call, so the agent's limits hold there too. |
| G2 | f13 | C29 | A tool call the guard does not read is allowed and logged "unguarded: <tool>", exit 0; never "not implemented". |
| G3 | f22 | C29 | A write outside the repository is allowed in the harness's own folders (Claude Code `~/.claude/`) and the temp folder; else refused. In a foreign project every write in the repository is refused (the E6 design, gate 6); with no repository a write is allowed and nothing is logged (no op log there). Corrected after fix-H: the first text said a foreign project allows all writes, against the E6 design. |
| G4 | f3 | C32, C05 | Tests that did not run give the warning se-007; like every warning it stops the tag until fixed or switched off. |
| G5 | f20 | C05 | se-006 is "SE failed": critical, on the path `se <command>`; the same command working again closes it. |
| G6 | f21 | C39 | The harness version comes from the `version` field of the transcript entries (Claude Code), else "unknown"; never an undocumented variable. |
| G7 | notes | C38, C05 | Each check adapter declares the rules it serves; a tool that did not run reports se-001 at the strictest level in force of those rules. |
| G8 | notes | C02, C07 | An element-owned file outside every step (AGENTS.md, `.se/corrections.toml`, `docs/decisions/`) is committed with the checkpoint of the step in which it changed. |
| G9 | notes | C09 | A risk is high at impact 4 or more; each risk is open or closed (`se raid close`); the release lists the open high risks. |
| G10 | notes | C37 | `git.files(ref)`, `git.tags()`, `git.tag(name, message)` for the release. |
| G11 | f9 | ch7 | Test defects: C17.u3 and C32.u1 must show that a chat setting is ignored by the release checks. |
| G12 | fix-H | C36, C39 | `files.within(path, dirs)` and `harness.folders()` for the guard. |

## Ripple
| Chapter | Change |
|---|---|
| 6.1 | C02, C05, C09, C28, C29, C32, C37, C38, C39 |
| 7 | 9 new cases (scaffold, then written); G11 |
| 8 | wave 4 fix items |

## Question for the person
- E6 (gate 6) refuses every write of the agent in a foreign project (a repository without `se.toml`). So SE, once installed in a harness, blocks the agent's edits in every other repository until it becomes an SE project. Keep this, or let SE stay out of foreign projects (allow and do nothing)? Recommendation: stay out, because SE is installed per harness and the person works in other repositories too. Kept as designed until the person answers.
