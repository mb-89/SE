**CR-1: change how SE behaves (story 3.1) and feed forward a late idea (story 3.2)** (8 Dec 2026)

The first run of story 3.2 on this book. The idea came during chapter 6; it belongs in chapter 2.

## The idea
The person's words (8 Dec): "we need to be able to configure the behavior of the system while it's running ... override the level for certain monitor events ... while bootstrapping, we can switch off something that is only halfway working. That would be an operation that gets logged ... Every config value has a default value ... that file that also marks a repo as a SE repo ... contains config overrides for the current repo ... an SE command where we, for the current session, can override again." And: "during an iteration, we see that we missed something and we want to feed forward."

Decided with the person:
- Two stories under story 3 "Continue a project" (the epic): 3.1 Change how SE behaves, 3.2 Feed forward a late idea.
- 3.1 has two scopes, session and project. A change for everyone is a change to SE itself, through its own release. No personal or machine layer.
- The person changes the session through a chat command (a person in a cloud session has no shell).
- A change that touches no requirement, interface, budget or decision skips the outside review; the tools still run.

## Entry: chapter 2 (board)
- Story 3.1 (e983 to e985), story 3.2 (e986 to e988). Story 3 row 6 (switch a rule off) moved into 3.1.
- UC5 "Switch off a rule" became "Change how SE behaves" (e272), from story 3.1. New UC11 "Feed forward a late idea" (e989), from story 3.2.

## Chapter 3 (board e336, e337, e315; data `ch4/ch3.json`)
- Changed: F11 (change a setting per scope, logged, listed at session start), F12 (no rule off and no lower level without the person).
- New: F35 (a default per setting; session over project over default), F36 (show what is set, with its scope), F37 (feed forward).
- Check-only neighbours from the suspect tool: F8 (no change) and Q9 (changed: the release lists every project setting off its default).
- Matrix: UC5 renamed, UC11 marked for phase 5a.

## Suspects (tool: `ch6/evidence/e2_suspects.py F11 F12 F35 F36 F37 UC5 UC11`)
Before the rework (`ch6/evidence/e2_suspects.out.txt`): f27; options K5.1, K5.9, K5.13; element E6; contracts C04, C30; design E6. F35 to F37 not reached (no function). After the rework: `changes/CR-1-suspects-after.txt`.

## Chapter 4
- 4.1 (`ch4/functions.json`): f27 "Switch a rule off" became "Change a setting" (F11, F12, F35, F36); new f37 "Feed a change forward" (F37, cluster K2). New flows: settings-report, change-q, change-requests, suspects. f11 (next step) reads the change requests.
- 4.2: criteria and weights unchanged (no criterion names F11, F12 or the new requirements).
- 4.3 (`ch4/options-gap-search.md`, last two sections): K5.22 to K5.25 (layered settings: Claude Code scopes, git config scopes with origin, koanf, quack v3 layers); K2.18 to K2.21 (suspect links, OpenFastTrace revisions, change classes, quack v3 tickets). Each with a link and the date read. Option ids before K5.22 and K2.18 are unchanged.
- 4.4 (`ch4/step44.py`): L1 gains K5.23, K5.24, K2.20, K2.21; L0 gains K2.21; f37 is absent by decision in L2 and L4 (5.x chose W, so only the lines W comes from get an option).
- `tools/trace.py`: UC11 known; 0 gaps, 64 requirements, 37 functions, 139 options.
- Not changed: the chapter 4 tables on the board. The data files are the source (Gate 6 point 19).

## Chapter 5
- 5.5 (`ch5/elements.json`, `ch5/measure.json`): f27 moves from E6 to E2, because the project settings live in the marker file and E2 owns the mode: one file, one owner. f37 goes to E2. 37/37 functions allocated, none shared.
- Pugh marks: unchanged. The new options sit in W's line as patterns; no criterion changed. W's mark for Removable rules (K5.9 severity per rule) stays 1.

## Chapter 6
- 6.1 (`ch6/contracts.py`): C04 "Settings" now owned by E2, with three layers; C13 names the marker file `se.toml`; C06 adds E2 as a user; C30 keeps only the trace; new C33 "Change a setting (person)", C34 "Feed a change forward (person)", C35 "Change requests" (internal to E2). `iface.py check`: 35 contracts, 67/67, 0 errors.
- 6.2 (`ch6/designs.py`): E2 offers C04, C33, C34, C35; owns `se.toml`, `.se/sessions/`, `docs/changes/`; principle and behaviour extended; covers F11, F12, F35, F36, F37. E6 no longer owns `se.toml` and uses C04. E8's Q9 cover changed. `check62.py`: 0 errors, the two named gaps of Gate 6 (F20, Q6).
- Design evidence: `ch6/evidence/e2_suspects.py`. Iteration 1 marked 42 options and 18 contracts (noise); iteration 2 marked 1 function, 3 options, 1 element, 2 contracts, 1 design.

## State per suspect (C35 shape; added in round 7, delta review finding 7)
| Item | Chapter | Found by | Kind | State |
|---|---|---|---|---|
| F11, F12 | 3 | the change | rework | done |
| F35, F36, F37 | 3 | the change (new) | rework | done |
| F8 | 3 | tool, check only | check | done: no change |
| Q9 | 3 | tool, check only | check, then rework | done: changed at entry, and again in round 7 (a release ignores session settings) |
| f27, f37 | 4.1 | tool | rework | done |
| f11 | 4.1 | not marked (the author) | rework | done: reads the change requests |
| K2.18 to K2.21, K5.22 to K5.25 | 4.3 | the change (new) | rework | done |
| K5.1, K5.13 | 4.3 | tool (they serve f27) | check | done: no change; f27 still switches rules |
| K5.9 | 4.3, 5.5 | tool | check, then rework | done in round 7: moved from E6 to E2 with f27 (finding 10) |
| L0, L1 | 4.4 | not marked (the author) | rework | done: new options in the lines; Pugh marks still hold (notes in DEC3 and DEC6) |
| L2, L4 | 4.4 | tool | rework | done: f37 absent by decision |
| E2, E6 | 5.5 | tool | rework | done |
| C04, C33, C34, C35 | 6.1 | tool | rework | done; C04, C33, C34 again in round 7 |
| C02, C06 | 6.1 | tool (stores `repo`, `op-log`) | check | done: no change (shared stores; noise of the rule) |
| C13, C30 | 6.1 | not marked / tool | rework | done |
| E2, E6, E8 designs | 6.2 | tool / not marked | rework | done; again in round 7 |
| E9 design | 6.2 | tool (store `op-log`) | check | done: no change |
| Missed by the rule: E1 `not_done`, E6 F28 cover, E7 constraint and F30 cover, C32, 5.6 rows Q9 and Q10, DEC3, DEC6 | 5, 6 | the delta review (finding 6) | rework | done in round 7 |
| C18 (landing names session settings), E6 guard iteration 4 | 6 | the delta review (findings 1 to 3) | rework | done in round 7 |

## Gates crossed
| Gate | Touched | Review |
|---|---|---|
| 2 | stories, use cases | delta review |
| 3 | requirements | delta review |
| 4 | functions, options, candidate lines | delta review |
| 5 | allocation (f27 moves between elements) | delta review |
| 6 | interfaces, designs | delta review |

One outside reviewer runs the delta review for all five gates, as at the Gate 3 delta review.

## Not reached
Chapters 7 to 10: no trace data yet. Chapter 7 starts with this change in.

## Review
Delta review of gates 2 to 6: `gate-reviews/cr1-delta.md`. Answers (round 7): `gate-reviews/cr1-answers.md`.
Package review with CR-2: `gate-reviews/package-cr1-cr2-delta.md`, answers `gate-reviews/package-answers.md`. State: done; blessed by the person (8 Dec).
