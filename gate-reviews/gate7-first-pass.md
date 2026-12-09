**Gate 7 (Tests): first-pass review by an outside reviewer** (9 Dec 2026)

Read (at `147bbb9`): `ch7/chapter7.md`, `ch7/method7.md`, `ch7/matrix.md`, `ch7/waves.md`, `ch7/wave0.md`, `ch7/7.2-findings.md`, `ch7/sources.md`, `se/tests/README.md`, all 63 files in `se/tests/cases/`, `se/tests/*_test.go`, `ch7/matrix.py`, `ch7/scaffold.py`, `ch7/waves.py`, `ch7/export_reqs.py`, `ch7/board-export.json` (the requirements as the tools read them), `ch4/ch3.json`, `ch6/contracts.json`, `ch6/designs.json`, `changes/CR-1-board-after.md` (stories and use cases), `changes/CR-3.md`, `changes/CR-4.md`. Hindsight (at HEAD `5d1e804`): `ch8/chapter8.md`, `ch8/wave-notes.md`, `gate-reviews/gate8-first-pass.md`, `gate-reviews/gate8-answers.md`, `changes/CR-5.md` to `CR-11.md`. I did not read `ch4/context-ch1-3.md` in full; the requirement texts came from `ch7/board-export.json` and the chapter 3 table in `CR-1-board-after.md`.

How I ran things: a clone of `/home/user/SE` checked out at `147bbb9` in a scratch folder; Go 1.24.7, Python 3.13. I ran each tool there and checked `git status` after: no tool changed a committed file. Case counts and traces come from short Python scripts over `se/tests/cases/*.json` and `ch7/matrix.json`. The classes of manual cases come from `ch8/gate8.py` (HEAD) run against the `147bbb9` cases. No file in `/home/user/SE` changed except this one.

Rules. Rounds 1 to 6 judge the chapter against `method7.md` as written. The person's rules of 9 Dec (R1 test-driven, R2 no human test, R3 evals in the definition of done, R4 stories as acceptance tests, R5 lenient, R6 Copilot paused) are applied in separate paragraphs marked "New rules". Copilot halves are not counted (R6).

## 1 Form

- `chapter7.md` (29 lines) gives each output with its evidence, then the 7.5 self-check against each "passes when" line, then five open points. A newcomer can follow the order. The method link and the tool commands are present.
- Claims that do not hold:
  - "No gaps, requirement to test: `matrix.py` joins the requirements to the cases (no requirement without a test)". The join counts manual and eval cases. 31 of the 54 requirements that need a test have no ready case (round 4).
  - Open point 1 names three underspecified cases (E8.b4, E6.b7, C42.u2). 41 manual cases have a note that starts "Underspecified" (`gate8.py` class). `7.2-findings.md` lists 40 underspecified case ids; 35 of them are still manual at the gate. `chapter7.md` does not route them to chapter 6 or to a change request.
  - "28 are I/O contract lines that only the module's own suite can check". `gate8.py` finds 27.
  - `7.2-findings.md`, heading "Runner gaps (7.2, fixed with the in-memory runner of CR-3)". Three of its four gaps are still open at `147bbb9`: `gitLog()` reads HEAD only (`se/tests/memory_test.go:204`, `real_test.go:208`), no want key reads a tag, and `result` checks objects only (C19.u3, C42.u2 stay manual as "Runner gap").
  - The 7.5 line for `tools/trace.py` says "Ok by the matrix". The method line names `tools/trace.py`, which stops at the options. As written, that line is not met.
- The status word `manual` covers six different things (`gate8.py` classes at `147bbb9`): I/O suite 27, runner 2, runner gap 2, underspecified 41, a person on a real machine 28, a person reads 7, other 2. 27 of the 109 are automated I/O suite tests. The word hides both the automated ones and the real gaps.
- Small: the real-mode red run took 34 s here (chapter: 28 s). `7.2-findings.md` keeps its draft counts (204 cases); that is a dated snapshot.

## 2 Verify

| Command (at `147bbb9`) | Result | Claim |
|---|---|---|
| `python3 ch7/scaffold.py` | 277 cases in 63 files; contract 172, element 63, system 42; draft 0; no diff | holds |
| `python3 ch7/matrix.py --tests ch7/tests.json` | 67 requirements; element 14, contract 36, system 17; need a test 54; 1 finding (C9); no diff | holds |
| `python3 ch7/waves.py` | waves 1 to 5: 29, 28, 37, 38, 145 cases; findings 0; no diff | holds (ready 29, 28, 37, 38, 9) |
| case statuses | ready 141, manual 109, eval 27 | holds |
| `cd se && go test ./...` | all packages ok | holds |
| `SE_REAL=1 go test -count=1 ./internal/io/...` | clock, files, git, harness, programs ok; 70 subtests pass | holds |
| `cd se && go test -count=1 -v ./tests/` | "pass: 0; not built yet (skipped): 141; fail: 0", then `ok` | holds, see below |
| `SE_RED=1 go test -count=1 -v ./tests/` | 141 right reason, 0 wrong, 0 early pass, 0.02 s | holds |
| `SE_MODE=real SE_RED=1 go test -count=1 -v ./tests/` | 141 right reason, 0 wrong, 0 early pass, 34 s | holds |

The numbers of `chapter7.md` reproduce. What the numbers mean is weaker than the text says:
- Normal mode returns `ok` with 141 of 141 cases skipped. A build that has made nothing passes `go test ./tests/`. Only `ch8/build.py` counts a skip as not passing (open point 5).
- 7.4 step 4 (record the expected failure per test; an unexpected pass fails the run) is not built as a mark. Red mode is a separate run.
- Red mode shows that each ready case reaches the stand-in. It cannot show that the `want` can tell a right SE from a wrong one (round 5).
- No manual or eval case has `run` or `want`: 0 of 109 and 0 of 27. 136 of 277 cases cannot be run or be red.
- `waves.py` check "no case needs an element that no earlier or equal wave has": the code subtracts all elements (`miss := set(x['needs']) - seen - els`), so the check can flag only names that are not elements. It cannot fire for a real dependency. Waves are planned per element, not per operation.

## 3 Validate

Do the cases check what the requirements and stories mean? Sample of 21 requirements, each followed to its cases (status at `147bbb9`).

| Req (kind) | Verification in chapter 3 | Ready cases and what they check | Verdict |
|---|---|---|---|
| F2 (func) | "Test: the first message has both" | none. C24.u2 is eval with no run or want | lost: a testable session-start text became an agent judgment. C25.u1 runs the session start but does not want "SE" or a docs link |
| F5 (func) | "a session killed after a step loses nothing; a new machine gets the state of the last gate" | C02.u2 (checkpoint trailers), C26.e1, E2.b6 ("not pushed" text) | partly lost: no case pushes at a gate (C26.u1 manual: "which steps are gates is not fixed"), no case clones |
| F6 (func) | "Test on a clone on another machine, and after a forced compaction" | C25.u1, E2.b1, E2.b3 (state text) | partly lost: the handover (E2.b13) is manual; no case sends a compaction or resume event and checks the handover is read |
| F7 (func) | Demonstration on the benchmark | C03.u1, C03.e1, C24.e1, C42.e2, E2.b2, E9.b6 | deterministic half met; the cases assume the 5-step sketch model of the E2 evidence (10 ready notes say "sketch") |
| F11 (func) | per scope; holds after a resume; gone in a new chat; the record exists | C04.u1, C33.u1, C33.u2, E2.b7, UC5.main, UC5.v1, E6.b10 | met, except a machine restart (C04.e5 manual, A14) |
| F12 (func, 5b) | an agent's request is refused; the person's applies | 9 ready (C04.e2, C33.e1, E2.b8, E6.b5, ...) | the "agent" is the runner's `SE_CALLER=agent` (`memory_test.go:51`), a signal no contract names and no harness sends. The real signal is not tested |
| F14 (func) | Test | C13.u2: no des-004 finding from PostToolUse in a foreign repo | met. But see Q3 |
| F15 (func) | "passing and failing release branches; work goes on meanwhile; a second release run reuses passed results" | UC7.main ("passes: all checks"), UC7.f1 (des-004 on stderr) | lost: no clause of the verification is checked. No branch, no background, no reuse, no overhaul start (F25) |
| F16 (func) | "a warning blocks the tag; a clean branch gets it" | C32.e1, E8.b8, E8.b9: a finding id on stderr | half lost: no case reads a tag; "a clean branch gets it" has no case |
| F26 (func) | "an error blocks; a warning does not" | C18.u2, C18.e2, E6.b8, E8.b2, E8.b5 | met for the answer text. No case checks that `main` did not move |
| F29 (func) | direct command refused; small subset; users closed while contract results hold | C29.u5, C19.u1 (real only), C19.e1, E7.b1, E6.b9 | third clause (contract results keep users closed) has no case |
| F36 (func) | after a project and a chat change, both show with their scope | C04.u3, C33.u3, C33.u4, E2.b11, UC5.v2, UC5.f3 | met |
| Q3 (quality) | SE changes no file in a foreign project unless a person asks | C02.e2, C14.e1, E8.b7 (SE's writers refuse); E6.b2, E6.b3 (the guard refuses the agent's write and `python`) | E6.b2 and E6.b3 test the E6 design, not Q3: Q3 limits SE, not the agent. They contradict story 4 ("works as usual ... its guardrails do not fire") and UC6. No case checks that the whole tree is unchanged |
| Q5 (quality) | every refusal and failure carries a cause and a remedy | 15 ready | only 10 of 28 ready refusal cases want a remedy. C43.e1 (manual, inspection) says each one does; that is false |
| Q9 (quality) | release record lists project settings; the release refuses the tag | C04.u4, C17.u3, C32.u1, E2.b10, E8.b9, E8.b10, UC7.v1 | met for stdout. The tag and the record in `.se/releases/` are not read |
| Q11 (quality) | suite-only test, timed | none. E7.a2 manual: "a person runs go test ./tests/ there" | lost: CR-4 G-1 made budgets a ratio to a reference task timed in the same run, so a machine can time it |
| Q15 (quality) | test with a slow operation | none. C21.u5 manual: "A test reads no clock (C6)" | lost: the C40 fake clock "moves only when told" (suite test `TestFakeMovesOnlyWhenTold`); that is what makes this testable |
| IF2 (interface) | demonstration on a clean machine with only winget or apt | none. C22.u1, E1.a1 manual | the Linux half ran by hand in wave 0; a clean container with only apt and git automates it |
| IF3 (interface) | inspection; test with a broken link | none. UC10.f1 manual: "no design names the check" | the test half is a named gap, not routed |
| C7 (constraint) | a landing without network access to CI | C18.u1 (no remote) | partly: C7 also says "before the push"; no case checks the pre-push hook (C18 standard: lefthook) |
| C9 (constraint) | with the network and git cut off, every test outside the I/O suites passes | none. E10.b1 manual: "checked by the two runner modes" | met in substance by the memory mode; not a case |

Stories ("You do | SE does", `CR-1-board-after.md`). The cases come from use-case paths (method 7.2 step 4), not from story rows. 31 rows have an "SE does" part. 11 have a ready case that checks at least part of the row: story 2 rows 2, 3, 5; story 3 rows 1, 2, 4; story 3.1 rows 1 to 4; story 5 row 1. Stories 1, 3.2, 6, 7 and 8 have no ready case. Story 4 row 1 has ready cases that contradict it (E6.b2, E6.b3); story 4 row 2 (remove the marker file) has no case at all. Story 5 row 3 ("Tags the release") cannot be checked by any want key.

Use cases: 41 cases, 9 ready (UC4.f1, UC5.main, UC5.v1, UC5.v2, UC5.f1, UC5.f3, UC7.main, UC7.v1, UC7.f1), 20 manual, 12 eval.

**New rules.** R4 fails: 20 of 31 story rows have no automated acceptance case. R1 fails: 31 requirements that need a test have no ready case.

## 4 Goals and traces

"Passes when" of `method7.md`, as written:

| Passes when | Verdict | Evidence |
|---|---|---|
| every step has its inputs and its outputs | pass | `matrix.md`, the cases, `waves.md`, `wave0.md`, red runs |
| each requirement has a method and a level; each one verified by test has a test (tool) | partial | `matrix.py` 1 finding (C9, answered in `plan71.json`). The tool counts manual and eval cases. 31 of 54 have no ready case: C6, C9, F1, F2, F3, F9, F13, F17, F19, F21, F23, F24, F25, F27, F30, F31, F32, F33, F37, F38, F39, IF1, IF2, IF3, Q2, Q4, Q6, Q11, Q12, Q15, Q17. 7.2 step 5 says a test "needs no person, no model and no wall clock (C6)", and C6 asks that a test is code; a manual case with no `run` and no `want` is neither |
| each contract has a test per use and per error; each element has a stand-in | pass by count | `scaffold.py`: 0 drafts. 41 of the cases are underspecified placeholders. One stand-in (`internal/app`, `internal/api`) serves all elements; the method says one per element |
| each behaviour in a design has a test | pass by count | same tool, same caveat |
| every test is in one wave; no test needs a later wave; wave 1 crosses every element (tool) | partial | `waves.py` 0 findings, but the "later wave" check cannot fire (round 2). Wave 5 holds 145 of 277 cases, 136 of them cannot run, so wave 5 cannot "end green" (goal 3) |
| every test is red for the right reason (tool) | partial | 141 of 141 ready, both modes. 136 cases cannot be red. 7.4 step 4 (recorded expected failure) not built |
| wave 0 has run; each assumption held or failed | pass, Claude side | A13, A8, A9, DEC6, IF2 (Linux) held; A14 holds for compaction and resume, machine restart open; A12 from spike 1 (2.1.337), not rerun on 2.1.339. Copilot halves not counted (R6) |
| `tools/trace.py` shows no gaps, requirement to test | fail as written | `trace.py` stops at the options; the author used the matrix instead |

Goals:
- "The build starts with every test written and red for the right reason": not met. 136 of 277 cases are not executable.
- "Tests come from the outside (requirements, contracts, use cases)": met for contracts and designs. Not met for the requirement verification sentences and the story rows; E6.b2 and E6.b3 follow a design that contradicts story 4.
- "The waves are the build order ... first wave is a thin path through every element": met.
- "What a design assumes ... is tested first": met for the Claude side.

Where words got lost, requirement -> contract -> case:

| Requirement words | Contract or design | Case | Lost |
|---|---|---|---|
| F15 "on the release branch" | C32 and E8 say "the release tree"; CR-4 I-1 says "on the release branch, later" | UC7.main, UC7.f1: answer text only; note "The tag itself cannot be read by a want key" | the branch, the background run, the reuse of results. Confirmed: the known example holds, and CR-4 I-1 deferred the branch during chapter 7 without a named gap |
| F16 "SE shall tag it" | C32 "Tag? [y/N]" | C32.u1 answers n; C32.e1, E8.b8, E8.b9 check a finding id | the tag |
| F5 "pushed at every gate" | C26 use: push at every gate | C26.u1 manual (gates not fixed); C02.u2 and others assume the 5-step sketch with no gate | the push |
| C29 use 5 "`git push` to the default branch -> `se land`" | C29 | C29.u5 tests `go test ./...` only | the push to the default branch |
| F2 "Test: the first message has both" | C24 use 2 | C24.u2 eval | the test |
| Story 4 "its guardrails do not fire" | E6 "foreign project -> refuse every write" | E6.b2, E6.b3 want exit 2 | the story |
| F12 "an agent's request" | C33 error 1 "from a tool call" | runner `SE_CALLER=agent` | how SE knows the caller |
| Q15 "test with a slow operation" | C21 use 5 | C21.u5 manual "A test reads no clock" | the fake clock |

Root cause: `scaffold.py` makes one case per contract line, design behaviour and use-case path. No step makes a case from a requirement's verification sentence or from a story row. `matrix.py` checks that a requirement id appears in some case's `reqs`; it does not check the verification clauses. A contract line with several claims gets one case, which checks the first claim.

## 5 Red team

Ways a wrong SE passes the 141 ready cases:

1. **The wrong branch.** The runner reads the log of HEAD of the case folder only. C18.u1 checks out `work`, runs `se land`, and wants `SE-Landing:` in HEAD's log. A wrong SE that commits the landing on `work`, never moves `main`, and prints "landed x on main: checks 0 error ... no error finding" passes. A right SE that moves `main` and leaves HEAD on `work` fails (the note says "assumes HEAD shows the landing commit"). E8.b10 has the same form.
2. **No tag, or a tag anywhere.** No want key reads tags, other branches, the remote or another repository (E2.b14: "the first checkpoint is in demo's history, which git_log_contains cannot read"). A release that prints "passes: all checks" and tags nothing passes UC7.main. A release that prints "doc-003" as a warning and then tags passes C32.e1.
3. **Substrings only.** 99 of 141 ready cases do not check the exit code. Only 3 use `stdout_not_contains`. A wrong SE that prints the wanted fragment and also does the forbidden thing passes. E9.b6 passed by accident in wave 1: it wanted "retro" and found `learn.retro_every` (`ch8/wave-notes.md`).
4. **Nothing else changed.** `files` checks named paths only. No case checks that the rest of the tree, the op log or the remote is unchanged. Q3 and Q16 ("changes nothing") are checked on one or two named files.
5. **One breach for everything.** 15 ready cases use des-004 on a contract with an empty `users` list as the only known breach ("Assumes des-004 flags a contract with an empty users list"). An SE with one rule passes the monitor, landing and release cases (F10, F16, F26, Q9).
6. **Invented signals and formats.** The runner tells SE the caller by `SE_CALLER=agent` (no contract), writes the chat op-log line with a `sha256=` field (`runner_test.go:226`), and 69 ready notes "assume" a form the contract does not fix (stderr for refusals, findings on stdout, `value` and `scope` fields). An SE that reads the runner's signal passes F12 and fails in a real harness. Hook cases put relative `file_path` over recorded events that hold absolute paths (fixed in chapter 8, CR-6 E10).
7. **The sketch process model.** 10 ready cases assume the 5-step sketch of the E2 evidence. An SE that ships the sketch passes; it did (gate 8 finding 3).
8. **The skip is green.** `go test ./tests/` gives `ok` with every case skipped. Only `ch8/build.py` stops this.
9. **The programs fake.** Every taught program answers exit 0; an untaught one counts as "not implemented" and so as a skip, not a failure (C19.u1, C19.u2 and E8.b3 became real-only in chapter 8).

Red mode cannot find 1 to 7: the stand-in fails every case before its `want` matters. A check that does: break or revert the built feature and see the case go red (mutation or "red on revert").

## 6 Steelman the opposite

**Chapter 7 was good enough.** The tools reproduce with no diff. Every contract line, behaviour and use-case path has a case, and each case that is not ready says why in its note; "the tag itself cannot be read by a want key" was written down, not hidden. Wave 0 ran against the real Claude Code and changed two contracts (C33 after A13, C29 after A8). The fakes are held by contract suites that pass against the real modules. On these tables chapter 8 built about 17 600 lines in five waves in about 7 h without the person, and all 191 ready cases passed in real mode. Most manual cases wait for the installer, a real harness or Windows, which chapter 8 never built; an automated case for an installer whose contract changes (CR-11 K5 moves it to `RUNME setup`) would have been rewritten. Under R5 (lenient), not every gap needs a guard before it bites. Six of the eight "passes when" lines pass by tool.

**A different strategy.** Acceptance first, from the outside words: one executable case per requirement verification sentence (54) and per story row (31), written as given / when / then from the "You do | SE does" table, before any case per contract line. A runner that reads refs, tags, the remote and the whole tree (snapshot diff), and checks exit 0 by default. An eval layer that runs headless (`claude -p`, as wave 0 did) with a fixture, a rubric and a pass rule, marked suite-only (C6). Clean-machine cases in a Linux container; Windows on a CI runner. Instead of "red for the right reason" against one stand-in, "red on revert": each case must fail when its feature is broken. Fewer, deeper cases: about 85 acceptance cases plus the I/O suites, instead of 277 cases of which 136 cannot run.

The steelman does not change the verdict. The build was fast because the ready cases were narrow; the cost moved to chapter 8 (four change requests of contract gaps, about 20 test defects, the runner changed by workers in seven commits) and to chapter 9 (27 requirements and 56 human or agent-judged cases).

## New rules: where they fail the chapter

| Rule | At `147bbb9` | Fails? |
|---|---|---|
| R1 test-driven | 31 of 54 requirements that need a test have no ready case; `go test ./tests/` is green with 141 skips | yes |
| R2 no human test | 28 cases need "a person on a real machine", 7 "a person reads". Of the 28, these can run with no person on Linux: C01.u1, C04.e5, C20.e3, C21.u2, C21.u3, C21.u4, C21.u5, C22.e1, C23.u1, C25.u2, C27.u1, C39.u4, E2.b15, E7.a2, E9.b3, E9.b5, UC1.f1, UC8.main, UC8.f1, UC9.main, UC9.v1, UC11.main (22: containers, recorded events, the fake clock, kept inputs such as `ch6/evidence/e9_calls.json`). Linux halves of C21.u1, C22.u1, E1.a1, UC1.main can run in a container too. Cannot run here: the Windows halves (C21.u1, C22.u1, E1.a1, UC8.v1; need a Windows machine, can run on a CI runner), Q4's "newcomer" (a person by definition; an agent with only the README is a proxy eval), C31.u4 (a model benchmark: an eval). All 7 "a person reads" cases can be a tool: the files fake already refuses writes to another owner's path (C02.u1); C43.e1 is a lint over the tables | yes |
| R3 evals in the definition of done | 27 eval cases, 0 with setup, run or want; no grader, no rubric, no runner. They were planned "at the gate" and went to chapter 9 | yes |
| R4 stories as acceptance tests | 20 of 31 rows with no ready case; story 4 row 1 contradicted | yes |
| R5 lenient | cases that guard against what could happen: C04.e4 and E2.b9 (a hand-written chat file -> critical), C04.e3, C43.u4 (Vale missing -> critical). The person reversed these in CR-6 and CR-11 (se-004 removed, se-003 and se-006 warnings) | partly |
| R6 Copilot paused | not counted | n/a |

## Findings

| # | Finding | Evidence | Impact | Difficulty | Blocking |
|---|---|---|---|---|---|
| 1 | **31 of 54 requirements that need a test have no ready case; the matrix counts manual and eval cases as tests.** "No requirement without a test" is true only by that count | round 4; `ch7/matrix.json` joined with case statuses | H | H | yes |
| 2 | **Words lost from requirement to case.** No case comes from a requirement's verification sentence or a story row; one case per contract line checks only its first claim. F15 release branch (deferred in CR-4 I-1 with no named gap), F16 tag, F5 push at a gate, C29 use 5 push to the default branch, F2, Q15 | round 4 table; `ch7/scaffold.py` docstring | H | M | yes |
| 3 | **The runner cannot see where things happen.** HEAD-only log, no refs, tags, remote or other repositories; substring wants; exit unchecked in 99 of 141; 3 negative checks; no "nothing else changed". A wrong SE passes C18.u1, UC7.main, C32.e1. `7.2-findings.md` calls these gaps fixed | round 5 items 1 to 4; `memory_test.go:204`, `real_test.go:208`, `runner_test.go:334` | H | M | yes |
| 4 | **Tests follow a design that contradicts the stories.** E6.b2 and E6.b3 (ready, Q3) want the guard to refuse in a foreign project; story 4 and UC6 say SE works as usual there and its guardrails do not fire. 11 of 31 story rows have a ready case; stories 1, 3.2, 6, 7, 8 none | round 3 | H | M | yes |
| 5 | **41 underspecified cases not routed.** `7.2-findings.md` promised each gap "fixed in chapter 6, or named as open"; 35 of its 40 ids are still manual; `chapter7.md` names 3 | round 1; `gate8.py` classes | H | L | yes |
| 6 | **Manual cases where a machine can do the work (new rule R2).** 22 of 28 "person on a real machine" cases and all 7 "person reads" cases can run with no person on Linux; 0 of 109 manual cases has `run` or `want`. Against the method as written: 7.2 step 5 and C6 ask that a test needs no person | "New rules" table | H | M | yes |
| 7 | **Eval cases cannot run (new rule R3).** 27 eval cases, 0 with setup, run or want; no grader or runner. F2 is eval although the session-start text is deterministic | round 2; C24.u2 | H | M | yes |
| 8 | **Red mode is the only proof a case works, and it proves little.** It shows the stand-in was reached, not that the `want` can fail (E9.b6 passed by accident). Normal mode is `ok` with 141 skips; 7.4 step 4 (recorded expected failure) not built | round 2; round 5 items 3, 8 | M | L | no |
| 9 | **The runner and the notes fix formats no contract fixes.** `SE_CALLER=agent`, the `sha256=` op-log line, stderr and exit 2 for refusals, findings on stdout, `value`/`scope`; 69 ready notes "assume". The tests became the spec; several choices were reversed later (CR-5 D2, CR-6 E2, CR-11 K2) | round 5 item 6 | M | M | no |
| 10 | **Q5 is checked on half the refusals.** 10 of 28 ready refusal cases want a remedy; C43.e1 says all do | round 3 Q5 | M | L | no |
| 11 | **One breach and one process model stand for all.** 15 ready cases use des-004 on an empty `users` list; 10 assume the 5-step sketch model | round 5 items 5, 7 | M | L | no |
| 12 | **`waves.py` "no test needs a later wave" cannot fire; wave 5 cannot end green.** The check subtracts all elements; 136 of wave 5's 145 cases cannot run | round 2 | M | L | no |
| 13 | **Cases guard against what could happen (new rule R5).** C04.e4, E2.b9, C04.e3, C43.u4 | "New rules" table | M | L | no |
| 14 | **Wave 0, Claude side, not complete.** A14 machine restart open (C04.e5 manual); A12 not rerun on 2.1.339 | `ch7/wave0.md` | L | L | no |
| 15 | **Form.** `trace.py` line called "Ok by the matrix"; "28" I/O lines (27); `manual` covers six classes, 27 of them automated suites; book ids such as "(A8)" in wanted text (C18.e3, C29.u2, C43.u5) | round 1 | L | L | no |

Counts: 15 findings; impact H 7, M 6, L 2; blocking 7 (findings 1 to 7). Findings 6 and 7 are blocking under the new rules R2 and R3; under the method as written they are partial (7.2 step 5 and C6 for finding 6; the method sends evals to the gate, so finding 7 is M there).

## Cost in chapter 8

| Chapter 8 problem | Chapter 7 cause |
|---|---|
| The release branch of F15 was lost; `se release` tags `main`; CR-11 K1 restores it; gate 8 method finding | Confirmed. C32 and E8 say "release tree"; CR-4 I-1 (during chapter 7) says "on the release branch, later" with no named gap; no case from F15's verification sentence; the runner cannot read refs or tags (UC7.main note). Findings 2, 3 |
| No case ever checked that a release tags anything (F16 "a clean branch gets it") | C32.u1 answers n; the other release cases check a finding id only. Findings 2, 3 |
| The landing could be bypassed with `git push origin HEAD:main` (gate 8 finding 1, CR-10 L1) | C29 use 5 names the push to the default branch; C29.u5 tests `go test` only. No case checks the pre-push hook of C18 or C7 "before the push". Finding 2 |
| The agent could pass its call off as the person's (gate 8 finding 2, CR-10 L2 and L3, CR-11 K3) | The F12 cases mark the agent with the runner's `SE_CALLER=agent`, which no contract names and no harness sends; the real caller signal was chosen in the build (CR-5 D5) and never tested against a forged call. Finding 9 |
| Foreign projects: design, guard and code drifted from UC6, F13, Q3; the person intervened (CR-9 K1 to K3) | E6.b2 and E6.b3 were ready cases that wanted the guard to refuse in a foreign project, against story 4. The build made them pass. Finding 4 |
| "SE is built" hid the stand-ins; the process model is the 5-step sketch with no gate, so F5 "pushed at every gate" never fires (gate 8 finding 3) | 10 ready cases assume the sketch; C26.u1 (push at a gate) manual. Findings 1, 11 |
| 27 requirements with no ready case reached gate 8 | 31 at gate 7; the matrix counted manual and eval cases. 4 got ready cases in the build (F23, F24, F33, Q17). Finding 1 |
| 29 cases need "a person on a real machine" at gate 8 | 28 at gate 7, none with run or want; most can be automated (finding 6). C19.u3 moved to this class in the build |
| 29 underspecified cases at gate 8; CR-5 to CR-8 (about 47 integrator decisions, unattended); the person reversed CR-5 D2, D16, CR-6 E2, E3 (se-003), CR-7 G5 | 41 underspecified cases at gate 7 not routed to chapter 6 (finding 5). The decisions filled gaps that `7.2-findings.md` already listed: C07.e1 options (D9), C31 transcripts (E9), C16.u1 step target (H1), E4.b4 manifest (H5), the process model (D10) |
| About 20 test defects fixed in the build: C02.u2, E2.b4, C33.u2 (commit on `main`), E9.b6, C29.u6, C33.u4 (CR-5 D17); chat set by `SE_CHAT_ID`, relative `file_path` (CR-6 E10); C17.u3, C32.u1 (CR-7 G11); UC7.v1, E8.b9, UC5.f1, UC5.v2, UC5.f3, C43.u4 | Red mode cannot find a wrong `want` or setup (finding 8); the runner overlays invented fields on recorded events (finding 9) |
| The runner changed by workers in seven commits (gate 8 finding 7); C21.e2 skipped in real mode (PATH); C19.u1, C19.u2, E8.b3 real-only | Runner gaps left open at the gate (finding 3); the programs fake turns an untaught program into a skip (round 5 item 9) |
| 27 eval cases and the demonstrations went to chapter 9; chapter 8 was "done" without them | No eval runner, no rubric, no run or want (finding 7) |
| Book ids "(A8)" in ready wants held fix-M back (chapter 8 open point 3) | Cases copied contract examples verbatim (finding 15) |
| se-004 removed, se-003 and se-006 lowered to warnings (CR-11 K8, K10) | C04.e4, E2.b9, C43.u4 wanted critical findings for what could happen (finding 13) |

## Proposed verdict

**Fail.** Judged against `method7.md` as written, two "passes when" lines are not met in substance (each requirement verified by test has a test; `tools/trace.py` shows no gaps) and three pass only by a tool that cannot see the gap. Under the person's rules R1 to R4 the chapter fails on every count. The cost is visible in chapter 8: the release branch, the landing bypass, the foreign-project drift and four change requests of contract gaps trace back to findings 1 to 5. Closing needs new cases written and a new runner, so a second review is needed; "pass once closed" does not fit.

What closing each blocking point takes now that the code exists (new cases can no longer be red against a stand-in; use "red on revert": break or revert the feature and see the case fail, once, recorded):

1. Finding 1: one ready case per requirement that needs a test, from its verification sentence, for the 27 still open after chapter 8; a matrix that counts only ready cases and reports the rest as named gaps. Several wait for CR-11 (K1 push to dev and release, K5 `RUNME setup`), so this goes with the chapter 7 part of CR-11.
2. Finding 2: a check (tool) that each verification clause and each contract-line claim maps to a case; then the missing cases: the release branch and tag (F15, F16, CR-11 K1 already asks "a case that checks the branch a release uses"), the push at a gate (F5, once the process model has gates), the push to the default branch (exists since CR-10, C29.u10), F2 identity in the session-start text, Q15 with the fake clock.
3. Finding 3: want keys for refs, tags, branches and the remote (`refs`, `tag_exists`, `remote_log`), a whole-tree snapshot (`unchanged` except named paths), and exit 0 as the default; rerun the 193 ready cases and fix C18.u1, E8.b10 and the release cases.
4. Finding 4: one acceptance case per story row (31), from the person's side; E6.b2 and E6.b3 are already rewritten by CR-9; add story 4 row 2 (remove the marker file).
5. Finding 5: route each of the 29 underspecified cases left at gate 8 to a change request or to a named gap with an owner; `ch8/chapter8.md` open point 1 lists most of them, so this is a list, not new work.
6. Finding 6 (R2): automate the 22 Linux-runnable demonstrations and the 7 inspections (containers with only apt and git, recorded events, the fake clock, kept inputs); keep the Windows halves for a CI runner and Q4 as a proxy eval; name each that stays manual and why.
7. Finding 7 (R3): an eval runner (headless `claude -p`, a fixture per case, a rubric, a pass rule, suite-only per C6), with setup, run and want for each of the 27 eval cases, and the evals in the definition of done of chapter 8 work; move F2 to a ready case.
