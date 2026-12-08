**CR-1 delta review, gates 2 to 6: answers** (8 Dec 2026)

Review: `cr1-delta.md` (goldfish reviewer, rounds 1 to 6; about 210k tokens, 42 tool calls, 8 min). Proposed verdicts: gates 2, 4, 5 pass; gate 3 passes once #1 is closed; gate 6 passes once #1, #2 and #3 are closed. No second review.

Superseded in part by CR-2 (`changes/CR-2.md`, the person's decisions of 8 Dec): #2 is now the person's typed `/se-config` command through the prompt hook, not a permission prompt; #4 and #5 are closed; no setting is locked.

Round 7: every finding has an answer: fixed, open (with where it goes), or a decision for the person.

## Fixed in this pass

**#1 (blocking), session settings at landing and release. Fixed.**
- Q9 now reads: "When SE tags a release, SE shall use only the project settings and the defaults, not session settings, and list in the release every project setting that differs from its default." (`ch4/ch3.json`, board e337.)
- C04: a release reads the project layer and the defaults only. C32: its record lists every project setting off its default, and its report says "session settings: ignored". E8 principle, behaviour and Q9 cover follow.
- C18: the merge commit of a landing names each session setting in force (`SE-Session-Setting:` trailer). A landing under a session override stays visible in the history.
- 5.6 walk: the Q9 fitness test also lowers a level for the session and checks that the release used the project level.

**#2 (blocking), a confirmation the agent cannot answer. Fixed.**
- A `se config set` that loosens a guardrail (a rule off, a lower level) gets "ask" from the hook. The harness permission prompt asks the person, not the model. Without a yes it is refused. This is the same whether the person or the agent started the command.
- Where no person can answer (Copilot cloud agent and autopilot turn "ask" into "deny"), it is refused.
- In C04 errors, C33 errors, the E2 principle, behaviour and F12 cover, and the E6 principle and behaviour.
- Assumes (C04 note): a hook "ask" reaches the person in every Claude Code permission mode. Not checked; a chapter 7 test.

**#3 (blocking), the session file is not guarded. Fixed, with two lines.**
- The E6 guard refuses any write to the settings area (`se.toml`, `.se/sessions/`) except by `se config`: shell forms, and the Write and Edit tools.
- E2 detects what the guard cannot see: `se config` logs each file's hash, and a read that finds another hash (an interpreter wrote the file) raises a critical finding and skips that layer.
- Evidence: `ch6/evidence/e6_guard.py`, iteration 4. 12/12 on the designer's settings cases and 4/4 tool calls; the earlier sets still pass (17/17, 17/17). An interpreter write to `se.toml` is unguarded, as the sketch shows; that is why E2 checks the hash. The hash check itself is a design statement, with no sketch; a chapter 7 test.
- I kept the session layer as a file. The steelman (no session file; the override lives in the harness session) needs a way to hold SE values per session in both harnesses. Claude Code has `--settings`; I have not checked Copilot, so the steelman stays an option, not a rejection. Kill criterion stays: back to project scope only if the session layer cannot be guarded in both harnesses.

**#7, state per suspect.** `changes/CR-1.md` now has a table: each suspect, who found it, rework or check, and its state. It also lists the items the rule did not mark and the items the review found.

**#9, decision records.** `ch5/5.4-records.md`: DEC3 records K2.20 and K2.21 chosen, K2.18 and K2.19 rejected, F37, and that change request files touch its tripwire but do not trip it (they are a view in the repository, not a state file). DEC6 records K5.23 and K5.24 chosen, K5.22 and K5.25 rejected, F35 and F36, the move of K5.9, and that the Pugh marks still hold. The records go by option cluster, so the K5 options stay in DEC6 although f27 is on E2. The RAID lines of DEC3 and DEC6 do not change: no decision changed.

**#10, K5.9 on E6.** Moved to E2 with f27 (`ch5/elements.json`, `measure.json`). The 5.6 rows Q9 and Q10 and the Q10 allocation now name E2. E2 gets a Q10 cover.

**#6, the stale items it names.** Fixed: E1 `not_done`, E6 F28 cover, E7 constraint and F30 cover, C32. The rule itself stays open (below).

**#14, part.** E2's alternatives now include "settings on E6 with a separate marker on E2", with the reason it was rejected.

**#15, review class.** C34's sample now says "delta review: gates 2 to 6". Its text says that a function, an option choice and an allocation are decisions of chapters 4 and 5, so "tools only" is for a change that touches none of them. F37's words stay as the person said them.

**#16, part.** `ch4/trace.out.txt` regenerated (64, 37, 139, 0 gaps). "33 owned paths" in chapter 6 corrected to 34. CR-1.md now says "story 3 'Continue a project' (the epic)".

Checks after the fixes: `iface.py check` 35 contracts, 67/67, 0 errors; `check62.py` 0 errors, 2 named gaps (F20, Q6); trace 0 gaps; `arch.py measure` 37/37, none shared.

## Open points, with where they go

| # | Point | Impact | Goes to |
|---|---|---|---|
| 4 | Who may change what: values, tools, guidance and "every guardrail" loosen with no confirm; the agent's own changes; settings no scope can change; list values merge or override | M | CR-2, a small change request for chapters 3 and 4 (with #5, #12). The lock list is a decision for the person (below) |
| 5 | Session scope: end, resume, compaction, workers, cloud restart, foreign project, clean-up; F11 has no expiry test | M | CR-2. Both harnesses have a SessionEnd hook |
| 6 | The suspect rule misses the consumers of a changed flow, does not feed a changed neighbour back, and cannot see untraced items | M | Before the next change request: E2 suspects iteration 3, with an "always check" list (5.4 records, 5.6 walk, RAID) |
| 8 | F37's text does not match the rule; its test is circular | M | Chapter 7: a seeded set with a known answer (this CR's real rework list) gives a recall number. F37's text changes with #6 |
| 11 | f37 builds trace following again; contextgit stale links may give it | M | Chapter 7, first: try contextgit (DEC6 tripwire check), then decide E2's own following |
| 12 | f27 flow model: no confirm flow, no session start and end, f22 to f24 do not read `config` | M | CR-2 (chapter 4 flows) |
| 13 | Settings over time: unknown keys after an update, no schema version, two branches change `se.toml`, a session override hides a project change | M | Next pass of 6.1, with Gate 6 point 4 (formats and versions) |
| 14 | The E2 settings read inside E6's 0.2 s hook budget is not a split of that budget; E2 now hides four concerns | L | Chapter 7 measures the read; split the budget then |
| 16 | History in data (`move` fields, absent reason, contract notes); one fact in four places; option rows without ids; F11 holds a definition; F36 repeats F11 | L | Form pass after chapter 7; the requirement form goes to CR-2 |
| 17 | Process words in stories 3.1 and 3.2; UC11 has no dropped or deferred idea; no Assumes lines or RAID entries | L | CR-2 (chapter 2) |

## Decisions for the person
1. **Locked settings (#4).** Should some settings be fixed in every scope? My proposal: the critical level (SE's own failures), the guard of the settings area, and the path guard (Q16). Claude Code has the same idea (managed settings that no scope can override).
2. **CR-2.** Points 4, 5, 12, 16 (requirement form) and 17 are one small change request for chapters 2 to 4. Run it now, before chapter 7, or after chapter 7?

## Proposed verdicts (round 8 is the person's)
| Gate | Verdict |
|---|---|
| 2 | Pass. Open: #5, #17 |
| 3 | Pass: #1 closed (Q9). Open: #4, #5, #8, #16 |
| 4 | Pass. Open: #11, #12 |
| 5 | Pass: #9 and #10 done. Open: #14 |
| 6 | Pass: #1, #2, #3 closed. Open: #5, #6, #13 |
