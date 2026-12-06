# Gate 3 review: Chapter 3 Requirements (first pass, rounds 1 to 6)

## Round 1: Form (fails)
- Order: the functional table comes before the step note, the kickoff and the matrix. Headings 3.2 and 3.4 are apart from their content, and 3.5 is empty. A newcomer cannot tell which output belongs to which step.
- Said twice: F17 and Q5 (a delivery passes every guardrail); F34's second sentence and F35 (proven-affected tests); F12 and F13 (only on request); F22, F33 and Q17 (step logs and timestamps); F3 and Q9 (updates).
- Undefined terms: monitor (F11), landing (F23, F30), impact check (F23), contract (F36), integrator and worker (C1), release branch (F16), dev branch (F30), "the action it belongs to" (F28).
- History in Why breaks "no history": C3 ("made bad work before"), F34 ("tested themselves to death"), F35 ("made the batteries slow").
- "SE's test suite" means SE's own tests in C6 and Q14. F34's test tool runs the project's tests, and C6's second sentence covers project outputs. One name is used for two things.

## Round 2: Verify
- Gate 3 pass criteria: none are stated (chapter 1 had "Passes when"), so the gate cannot be checked: fail.
- Steps: the kickoff, 3.1, 3.2 and 3.3 have outputs: ok. All nine RAID entries listed in 3.4 exist: ok. 3.5 Gate preparation has no output: fail.
- Record fields: all seven are present, with Kind and Phase sharing a column and Verification and pass sharing another: ok.
- From must name a use case, a value proposition (VP) or a RAID entry. F21 (Q2, Q3, Q14), F32 (C5), F33 (Q17), C4 (F8) and C3 (1.7) cite requirements or a section instead: fail.
- Subject is not "SE shall": Q2, Q7, Q13, Q16, C2, C4, C5, C6 and F34's second sentence. Q7 needs "provide a person with the ability to".
- More than one condition: F16 (When + while), F17 (state + event), F32 (event + configuration) and Q12 (If + while). F38 adds a second statement. F36 uses "If" for a wanted event.
- Numbers with neither * nor a source: Q18 (1 second, once a minute).
- Says how, not what: F16 (release branch), F21 (what the calibration run contains), F30 (dev and main branches), F34 (test tool), F35 and F36 (the impact algorithm), Q17 (counted from the program's start), C1 to C4 (agent structure, logged as I3).
- Vague or unverifiable: F3 "outdated", F8 "only what it needs", F20 "stay available", Q8 "inspection of every message". Q1 rests on a benchmark that does not exist (I1).
- Why cannot be read without the sources: F17 ("fully green"), F23 ("the loop"), F35 ("batteries").

## Round 3: Validate
- Prior art scan not done (no web access). The chapter records no scan either. F34 to F36 build test-impact selection and weigh no existing alternative.
- Missing, the bet itself (DEC1, To-be, Press release): no requirement says SE asks instead of assuming, records decisions, or produces design input in a checked shape. The "Today" failures (it assumes, it overbuilds) have no counter-requirement.
- Missing: shape checks from the gap claim (monitors are never tied to templates); deterministic tools (Tools VP); hosting another framework at design output (Scope); "small change lands in minutes" (Press release); keeping C3 liftable for "Later, and must slot in".
- No use case asks for self-update: F3 "update itself", F19 and Q9.
- Assumptions to log: Claude Code hooks (DEP4 covers Copilot only); Copilot exposes agent logs (F22) and sub-agents (C1, F20); a dev and main branch model (F30); "this cloud box" stays the reference machine.

## Round 4: Goals and traces
- UC1: failures (a dependency fails, no agent is found) have no requirement. Q8 is generic and traces to Guardrails.
- UC2: the failure (repository cannot be created, state incomplete or conflicting) has none.
- UC3: the variation (nothing open, so done) and the failure (cannot tell, so asks) have none.
- UC4: the main path's "asks what it needs, records decisions, produces outputs" has none. The variation "overrule, then record and follow" has none. On failure, F28 warns the agent, not the person.
- UC5: the failure (unclear rule, so asks) has none. UC6: the variation (no written house rules, so follow code and history) has none.
- UC7: the variation "one artifact" has none, because F16 and F17 tag the whole repository. "Fixes it or asks" and story 5's re-check have none.
- UC8: the failure (cannot remove, so say how to remove by hand) has none. UC9: covered by F22 to F27.
- Input: UC6 and UC9 define no failures. UC8, UC9 and stories 6 and 7 sit after "Gate 2: passed", and story 6 is marked a guess.
- VP Guidance: met by F8, F9 and F10, but no requirement cites it.
- VP Guardrails: partly met. F12, F13, F16, F17, Q5 and Q12 deliver the release and switch-off parts. F32 (refuse mode) and F34 contradict "lenient while working". No requirement serves the measure "improper work reaching a commit": F30 covers dev and main only.
- VP Tools: partly met by F24 to F26 and C5. The measure needs tokens, but F22 logs only time. Nothing requires tools to be deterministic.
- VP Speed and the goal "speed": not met. Only Q1 delivers it, and Q1 is a "should" (a wish) with a guessed 80% and no benchmark.
- Goal "good output from raw ideas": not met. No requirement covers the path from raw idea to design input.
- From: every ID resolves. F21, F32, F33, C4 and C3 cite the wrong kind of source, and C3's "1.7" is ambiguous in chapter 1's order. These sources do not say what the requirement claims: F3 and Q9 (UC1), F19 and Q11 (UC2), F11 (UC4).
- Matrix: every marked cell has a requirement. Requirements sit in unmarked cells: F13 (UC5, 5b), Q12 (UC5 and UC7, 5b), F19 (UC2, 6), Q2 (Performance, 4), Q17 and F33 (Maintainability, 5a).
- Safety is unmarked because SE causes "no physical harm". ISO/IEC 25010 safety also covers property, and SE installs, uninstalls and runs commands on your machine.

## Round 5: Red team
- The bet is unbuilt (round 3). Kill: no requirement fails when SE assumes instead of asking.
- R1 again: F31, F34 to F38, C6 and Q14 build a test-impact engine, the kind of heavy workflow that ground quack down. Kill: on the benchmark, the engine costs more agent time than it saves.
- F35 "in doubt, not affected" plus F30 means missed impacts land on dev unflagged until release (R4). Kill: release runs regularly fail on misses.
- F17 blocks on any warning, so people may switch off rules just to ship (Q12 only lists them). Kill: rules switched off per release rise over retros.
- F14 lets house rules win, and nothing ranks Q10 and Q11 above them. Kill: a foreign repository's rules can make SE send content elsewhere.
- F34 has no foreign-project condition and contradicts F14 and UC6. Kill: SE refuses a foreign project's own test command.
- F18 removes "everything it installed", which may include dependencies other programs use. Kill: uninstall breaks another program.
- F3 and Q9 update SE and every project silently, with no rollback. Kill: an update breaks a project with no way back.
- F11 says monitors use no agent turns, but F28 pushes findings into the agent. Kill: findings measurably consume agent context.
- F22, F23, F28 and F32 need logs and hooks that Copilot may lack. Kill: UC9 or the blocks fail in one of the two harnesses (IF1).

## Round 6: Steelman the opposite
Build no own guardrail and test machinery. Adopt a spec framework's EARS-style input (Kiro, BMAD), add a CLAUDE.md with templates, and add one strict check at release. quack v1 to v5 each ground down from doing too much (R1: P4, I5). About a third of chapter 3 (monitors, landing blocks, test impact, retros) rebuilds that workflow. The bet, design input, gets almost nothing. Models change fast enough that rules need re-testing per model (1.4). With no benchmark (I1), no measure yet makes a case for the machinery ("A measure needs a case"). A thin SE ships the Guidance VP and the release half of Guardrails in days, and anything heavier waits until the benchmark shows it pays.

## Verdict (recommended)
Fail. The goal "good output from raw ideas" and the Speed VP have no binding requirement, and round 4 says an unmet goal fails the gate. Most other findings are open points.
