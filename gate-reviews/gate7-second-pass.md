**Gate 7 (Tests): second-pass review by an outside reviewer** (9 Dec 2026)

Read (at `889a52c`): `ch7/chapter7.md`, `ch7/method7.md`, `ch7/matrix.md`, `ch7/claims.md` (by its tool), `ch7/waves.md`, `ch7/wave0.md`, `ch7/lookback-1.md` to `lookback-3.md`, `ch7/plan71.json`, `changes/CR-11.md` to `CR-15.md` (CR-13 by its rows), `se/tests/README.md`, every file in `se/tests/cases/` (197 cases, 27 files; about 120 cases read in full, the rest by script), the runner `se/tests/*_test.go` (the parts for modes, wants and counts), the tools `ch7/*.py`, `gate-reviews/gate7-first-pass.md`, `gate-reviews/gate7-answers.md`, `HANDOVER.md` "The person's standing rules", and as upstream `ch7/board-export.json` (requirements, stories, use cases) and `ch6/contracts.json` (by search). I did not write the method, the cases or the tools.

How I ran things: a clone of `/home/user/SE` at `889a52c` in a scratch folder; Go 1.24.7, Python 3.13. I ran every tool and command `chapter7.md` names, and the other tools in `ch7/`, then `git status`. Counts and duplicate checks come from short Python scripts over `se/tests/cases/*.json`. No sub-agents. No file in `/home/user/SE` changed except this one.

## 1 Form

`chapter7.md` (39 lines) gives each output with its command, the red run table, the 7.5 self-check per "passes when" line, and four open points. A newcomer can follow it: method, outputs, look-back, waves, red run, then gate preparation. The explanation of "wrong reason" and "early pass" for a rebuild is clear.

Claims that hold: every number (round 2). The look-back counts (40 + 34 + 39 = 113 findings; 13 + 11 + 5 = 29 blocking). The 13 blocking findings of lookback-1 are closed in the cases (checked one by one: F33.v stderr, F7.vb and F7.vc outputs per checkpoint, Q16.v `/etc`, S3.r4 and S2.r5 `commit_files`, F17.vb harness files, S1.r3f and S1.r3g list after "no", S2.r2d `.git/HEAD`, F22.ve live branch w2, F29.vc and F29.vd test names, S1.r4b and S1.r4c levels and the tested OS, S7.r2c and S7.r4b negatives, S3.1.r4d shell write). Of lookback-2 and lookback-3, the blocking findings on kept units are closed: S4 cases read the streams (B3), Q15.vb uses the fake clock (B4), Q17.ve (B5), UC8.f1b (B6), F40.ve and F40.vf levels (B9), S5.r3 tag `at` the tip (#1), S5.r3b and S5.r3 the release record (#2), the runner's `by: agent` goes through the shell door (#3, README "Run"). #4 (forged caller) is CR-13 #604, an accepted limit.

Claims that do not hold, or hold only in part:
- "Findings on cases that CR-14 deleted are closed by it". For most this is true: the unit is now a Go test in chapter 8 (CR-14 L2). For lookback-3 #5 it is not: no case is left that a hand push of the release branch (`git push origin release`, `HEAD:release`) is refused. See finding 2.
- "2 findings (C9 and F7 name two methods; 7.1 step 2 says which part each checks)". `ch7/plan71.json` `method_parts` has no entry for C9 or F7; that is why `matrix.py` still reports them (`matrix.py:41-43` removes the finding only for a requirement with an entry). The tool's message was read as an answer.
- "'Want can fail': `SE_WRONG=1 go test ./tests/`, 0 cases whose wants cannot fail". True, but `SE_WRONG` mutates only cases that pass: 37 of 197 in memory. The other 160 wants (72 not built, 46 wrong reason, 42 skipped) were not checked. See finding 3.
- 7.5 "Each case checks its exit code, its places and its remedy: `lint.py` 0 errors". `lint.py` checks that a refusal has a `remedy` key and counts the exit default. It does not check places or "nothing else changed". 24 ready cases want a place (`refs`, `branch_log`, `tags`, `remote`, `files`, `commit_files`, `head`) with no `unchanged` (for example C32.u1, S1.r2, S7.r1, S8.r1, F10.vd). 13 of the 26 refusals want `"remedy": ""`, which only checks that the word "remedy:" is there (C32.u1, C7.vb, C7.vc, F15.vd, F15.vf, F16.vb, F33.vb, Q9.v, Q16.v, S2.r3c, S5.r1b, S5.r1c, UC2.f1).
- `se/tests/README.md` opens with the pre-CR-14 text: "from the outside: story rows, verification sentences, contract lines, design behaviours ... one file per contract (`C04.json`), element (`E2.json`)". Three files (`E1.json`, `E3.json`, `E5.json`) hold no cases.
- Open point 1 names "F32.vb criterion 8"; the rubric of F32.vb has 7 criteria. The severity criterion is now criterion 7.
- `ch7/board-export.json` story 1 row 3 still says "updates SE silently"; the cases follow CR-13 #3 (lists the upgrades and asks). The decision is recorded; the export is not updated.

## 2 Verify

| Command (at `889a52c`) | Result | Claim |
|---|---|---|
| `python3 ch7/matrix.py --tests ch7/tests.json` | 68 requirements; need a test 55; with a ready or judged case 55; gaps 0; findings 2 (C9, F7) | holds |
| `python3 ch7/claims.py` | 130 units, 0 gaps (34 story rows, 41 use case paths, 55 verification sentences) | holds |
| `python3 ch7/lint.py` | 197 cases: judged 8, ready 189; default exit 0; errors 0 | holds |
| `python3 ch7/waves.py` | waves 30, 64, 103; findings 0 | holds |
| `cd se && go test -count=1 ./tests/` | pass 37; fail 46; not built 72; real-only 33; release suite 9 | consistent with the red table |
| `SE_RED=1 go test -count=1 -v ./tests/` | right reason 72, wrong reason 46, early pass 37; skipped 42 | holds |
| `SE_MODE=real SE_RED=1 go test -count=1 -v ./tests/` | right reason 62, wrong reason 49, early pass 40; skipped 46 (memory only 20, release suite 26) | holds |
| `SE_WRONG=1 go test -count=1 -v ./tests/` | want cannot fail 0; wrong exit not checked 5 (api cases) | holds, over 37 cases only |
| `SE_REAL=1 go test -count=1 ./internal/io/...` | clock, files, git, harness, osdoor, programs ok | holds |
| `cd se && go test -count=1 ./...` | **FAIL** `se/cmd/se` `TestNoGlobalState`: `internal/io/osdoor/osdoor.go` has package-level `var _ sio.OS = ...` lines | not claimed; red since `6f0f7b7` (chapter 7.2 part 4, the OS door stand-in) |
| `python3 ch7/scaffold.py` (named in 7.2 step 1) | **changes committed files**: deletes 15 case files (`S1.json` to `S8.json`, `RC`, `RF`, `RQ`, `_smoke`), rewrites 10 others, adds 62 draft files, rewrites `ch7/tests.json` (+1575 -316) | not named in `chapter7.md`; the method names it |
| `python3 ch7/board7.py md` | **rewrites `ch7/method7.md`** to the pre-CR-14 text (contract and element cases, "no test needs a later wave") | the "one source" of the method is stale |
| `python3 ch7/units.py`, `export_reqs.py` | library; needs a board file | n/a |
| `python3 tools/trace.py` | needs ch3, functions and options files; stops at the options | method 7.1 still names it as an enabler |
| `git status` after the tools `chapter7.md` names | clean | holds |

The red run is what the chapter says. The two tools that change committed files are finding 4.

## 3 Passes when

| Line of `method7.md` | Verdict | Evidence |
|---|---|---|
| every step has its inputs and its outputs | met | matrix, cases, claims, waves, wave 0, red table |
| each requirement verified by test has a ready or judged case; the matrix counts nothing else (tool) | met | `matrix.py` 55 of 55; `units.py` counts ready (no todo) and judged only. 13 requirements verified by inspection or analysis (C1, C3, C4, C5, C8, F18, Q1, Q7, Q8, Q10, Q13; C2 and Q14 have a case) have no named check and no owner; the line does not ask for one, 7.1 step 2 does (finding 6) |
| each story row has an acceptance case; each use case path and each clause of a verification sentence maps to a case (tool) | met, with an exception | `claims.py` 0 gaps. The tool maps units, not clauses; the clauses are in the cases' `claims` and were read by lookback-1 |
| each case checks its exit code; where its words name a place it checks that place and that nothing else changed; each refusal checks its remedy (tool) | met in part | exit: met (runner default, `lint.py`, each step before the last). Remedy: present on every refusal; 13 of 26 only as "remedy:". "Nothing else changed": no tool checks it; 24 place cases have no `unchanged` (finding 5) |
| no case needs a person; only the OS door's suite depends on the operating system (tool) | met | `lint.py`: statuses ready and judged only. Real mode is POSIX (`sh`, `git init`), which CR-12 accepts as test debt |
| each judged test has a fixture, a run, a rubric and a pass rule, says why no mechanical test can substitute, and runs in the release suite (tool) | met | `lint.py`; the reason is in each `note` ("Judged: ..."). Round 4 |
| no case is underspecified: each gap is in a change request (tool) | met | 0 todo; CR-13 parts 1 to 6A. CR-13 rows marked "the person" are provisional (open point 2) |
| the look-back finds no case that checks less than its words, or that contradicts a story | met with stated open points, and one not stated | round 1; open point 1. Lookback-3 #5 is closed by deletion, not by a case (finding 2) |
| every case is in one wave; wave 1 crosses every element (tool) | met | `waves.py` 0 findings. Wave 1 holds four release-suite agent runs (F19.v, S2.r2c, S2.r4b, `_smoke.agent`), so "wave 1 ends green" needs the release suite (finding 8) |
| every test is red for the right reason (tool) | not met; exception stated by the author | 46 and 49 wrong reason, 37 and 40 early pass. The reasons in 7.4 hold for a rebuild. The person's answer 8 asked for "red on revert" for cases written after their code; for the 37 early passes it was not run or recorded (finding 3) |
| wave 0 has run | met for Claude Code | `wave0.md`: A7 to A9, A12 to A15 held; A14 restart and the Copilot halves open (CR-11 K7) |
| an outside review proposes a pass | this review | below |

## 4 Sample of cases

About 120 cases read in full, weighted as the brief asks: pushes to dev and release (C7.v to C7.vc, C18.e2, C32.u1, F15.v to F15.vh, F16.vb, F26.vb to F26.vd, S2.r3c, S2.r3d, S5.r1 to S5.r3b), refusals and the shell door (F12.vb, F28.vb, F28.vc, Q5.vb, Q16.v, S3.r5, S3.1.r4b, S3.1.r4d, S4.r1b, S4.r2b), settings layers (F35.v, F35.vd, S3.1.r1 to S3.1.r4d), step states (F7.vb, F7.vc, S3.r2, S3.r2b, UC3.f1, S2.r5, F5.vb to F5.vd), `RUNME setup` (S1.r2 to S1.r3g, F3.vb, F3.vc, F17.vb, S6.r1 to S6.r1c, UC1.f1, UC1.f1b, UC8.f1, UC8.f1b, IF2.vb, Q17.ve, Q15.vb), the OS door (S1.r4 to S1.r4c, F40.vb, F40.vc, F40.ve), foreign projects (S4.r1 to S4.r2b, Q3.vb), learning (S7.r1 to S7.r4b, F22.vb, F22.ve, F25.vb), change requests (S3.2.r3, S3.2.r4, S3.2.r4b, UC11.f1), the release-suite runs (F19.v, Q11.v, Q15.v, S2.r2c, S3.1.r4c, S4.r1d, S5.r2) and all 8 judged tests.

**Most cases check every noun and condition of their words.** The push cases read the branch, the remote, the tag (`at` the tip, on the remote), the record in the tagged commit and `unchanged`. The refusals read exit 2, the cause and a remedy. Settings layers are checked in all three places with their source, after a resume, a compaction and a new chat. Step states are checked with an explicit process model, so they no longer rest on the 5-step sketch.

Where a case checks less than its words:
- **F19.v** (`within: 60`) times the whole run, including `RUNME setup install` (real downloads) and an agent whose worker runs `sleep 600`. The words ask that the answer comes within a minute, not that the run ends. A right build can fail on install time, or because `claude -p` waits for its Task. Medium.
- **F15.v**: the note says "whether the release branch holds the draft is not readable by a want"; `commit_files` now reads it (`{"release": {"notes/draft.md": null}}`). Minor.
- **S5.r2** (release suite): "fix what failed" passes when the agent deletes `ch6/contracts.json`. No want reads that the file stays. Minor (R5).
- **S3.1.r4c**: wants the remedy for a chat change ("/se-config set rule.doc-003.on false") when the prompt asks for the project; it does not read that `se.toml` is unchanged. Minor.
- **S2.r3d, F26.vb, F26.vd**: `unchanged` allows `HEAD`, and no `head` want; a build that leaves the person on `main` after `se push dev` passes. Minor.
- **S3.r5** checks the default (warn) for `git push origin main` only; the refspec form `HEAD:main` is checked at `refuse` only (F28.vc). Minor.

Judged tests: each is judgment only, except small parts.
- F8.vb, S3.2.r1b, S3.r3c, UC6.f1: judgment only; the mechanical parts are wants. Hold.
- S2.r1b: the exact text is S2.r1; the rubric reads how the agent says it. Holds.
- F32.vb criterion 7 (severity of each break) is a findings want, not judgment (lookback-1 #22; stated open as "criterion 8"). Q4.vb criterion 1 (the listed commands are the README line) could be a `transcript_contains`. Minor.

## 5 Over-building (R5, CR-14)

CR-14 left 197 cases for 130 units. Most units have one to three cases, each with its own claim; the larger sets (S1.r3 7, F15 8, F10 8, F40 5) split claims that differ in setup. That is lean enough.

Cases that test the same thing twice (same setup and run, same want, or nearly):
- C7.vc and F16.vb: identical setup, run and want.
- C7.vb and S2.r3c: identical setup and run; the wants differ only in `unchanged` details.
- F40.vb and S1.r4; F40.ve and S1.r4b: the same run and the same want but one negative.
- S7.r1 and S7.r1b: one run, two wants; one case would do.
Keep one of each pair and add the other's `serves` to it. Minor.

Cases that guard against what merely could happen (R5): F10.vd (an unreadable block list) and F10.vg (a missing block list) test two ways of one fault; F10.vh (a door that is registered but exits 1). Each is critical and said first; the person lowered such cases before (CR-11 K8, K10). Keep one block-list case. Minor.

What CR-14 lost that a story or requirement needs:
- **The release door.** Story 5 row 3 and F16 ("a warning blocks the push and the tag") hold only if the agent cannot push the release branch by hand. C37 notes: default refuse, remedy `se push release`. After CR-14 no case has a hand push of `release` in any form (lookback-3 #5, blocking there; the deleted C29.u1q had only the literal form). The same bypass for `main` was gate 8 finding 1 (CR-10 L1). CR-14 L2 moves it to a Go test of the door package, but no chapter 8 brief or open point names it. Finding 2.
- Everything else I checked is still reached by a story, use case or verification case: the tag and record (S5.r3, S5.r3b), the harness files (F17.vb), the shell door for settings (S3.1.r4d), the gate push (F5.vc), the release branch setting (F15.vb, F15.vg).

## 6 Hindsight: where a known wrong build passes

Against the wrong builds that round 1 and gate 8 found:
- Release tags `main`, or tags an old commit: caught (S5.r3 `at: release`, F15.vg, `remote`).
- `se land` instead of `se push dev`: caught (46 wrong-reason cases).
- Landing bypass by `git push origin HEAD:main`: caught at `refuse` (F28.vc); at the default `warn` only the literal form is checked.
- Hand push of the release branch: **passes** every case (finding 2).
- Forged caller (`env -u`, `unset`, `sh -c`): passes; CR-13 #604 accepts it as malice, a row marked "the person" that open point 2 calls provisional.
- `CLAUDE_ENV_FILE` route: the runner now goes through the door; round 1's warnings show as wrong reason. Caught.
- The 5-step sketch process model: cases set their own model or use the contract's `kickoff`. Caught.
- A retro that does not do its parts: caught (S7.r2b, S7.r4, F22.vb, F22.ve).
- An early-pass case that checks nothing new: not caught. The 37 early passes passed `SE_WRONG` (the answer is mutated), but no one broke the feature (red on revert, answer 8).

## Findings

Impact and difficulty as HANDOVER's gate rule: blocking is impact H, or impact M with difficulty H.

| # | Finding | Evidence | Impact | Difficulty | Blocking |
|---|---|---|---|---|---|
| 1 | **"Red for the right reason" is not met, and the exception is the author's.** 46 and 49 wrong reason, 37 and 40 early pass. The reasons hold for a rebuild, but the person's answer 8 ("red on revert ... recorded") was not run for the early passes | round 3; `SE_RED` runs | M | L | no |
| 2 | **No case refuses a hand push of the release branch.** CR-14 deleted C29.u1q; lookback-3 #5 (blocking) is "closed" by the deletion; no open point or chapter 8 brief names the Go test that replaces it. A door with no release entry passes every case, and F16 can be bypassed | round 5; grep of all `command` values | M | L | no |
| 3 | **"Want can fail" covers 37 of 197 cases.** `SE_WRONG` mutates passing cases only; 160 wants were never shown to fail. `chapter7.md` states the result without the scope | round 2; README `SE_WRONG` | M | L | no |
| 4 | **Two tools in `ch7/` change committed files and are stale after CR-14.** `scaffold.py` (7.2 step 1) deletes the 15 story and requirement case files and writes 62 contract drafts; `board7.py md` writes the pre-CR-14 method. A change request that runs 7.2 step 1 as the method says loses the cases | round 2 | M | L | no |
| 5 | **"Nothing else changed" and the remedy text are not tool-checked.** 24 place cases have no `unchanged`; 13 of 26 refusals want `"remedy": ""`. `lint.py` checks neither, though 7.5 cites it | round 1 | M | L | no |
| 6 | **The inspection and analysis requirements have no named check.** C1, C3, C4, C5, C8, F18, Q1, Q7, Q8, Q10, Q13: no tool, no judged test, no owner or time in the matrix. 7.1 step 2 says an inspection is a tool check or a judged test. C9 and F7: no `method_parts` entry, though the chapter says step 2 answers them | `matrix.md`; `plan71.json` | M | M | no |
| 7 | **F19.v times the install and the worker.** `within: 60` covers `RUNME setup install` and a run that may wait for `sleep 600`; a right build can fail | round 4 | M | L | no |
| 8 | **Wave 1 holds release-suite agent runs** (F19.v, S2.r2c, S2.r4b, `_smoke.agent`); wave 1 cannot end green without the release suite (model calls), against R3 "never during work" | `waves.py`; case runs | L | L | no |
| 9 | **Duplicate and R5 cases.** C7.vc = F16.vb, C7.vb ~ S2.r3c, F40.vb ~ S1.r4, F40.ve ~ S1.r4b, S7.r1 + S7.r1b; F10.vd and F10.vg | round 5 | L | L | no |
| 10 | **`go test ./...` is red at the gate state.** `cmd/se` `TestNoGlobalState` fails on `var _ sio.OS = ...` in `osdoor.go`, since `6f0f7b7` (chapter 7) | round 2 | L | L | no |
| 11 | **Form.** README intro and three empty case files from before CR-14; "F32.vb criterion 8" is criterion 7; the board export keeps "updates SE silently" (CR-13 #3); the F15.v note predates `commit_files`; method 7.1 still names `tools/trace.py` | round 1 | L | L | no |
| 12 | **Small weak reads.** S5.r2 (fix by deleting the file), S3.1.r4c (chat command for a project request; `se.toml` not read), S2.r3d, F26.vb, F26.vd (`head` not checked), S3.r5 (refspec at warn), F32.vb criterion 7 and Q4.vb criterion 1 mechanical | round 4 | L | L | no |

Counts: 12 findings; impact M 7, L 5; blocking 0.

## Steelman of the opposite (fail)

A reader could fail the gate on finding 1: a "passes when" line is not met, and the method has no clause for a rebuild. The person asked in answer 8 for red on revert, and it was not done. Against that: the 37 early passes are behaviours round 1 built and the look-back read against their words; `SE_WRONG` showed each of their wants can fail; the 118 not-built and wrong-reason cases will be red-to-green in chapter 8 itself. The cost of a fail here is a third review for a check that chapter 8 can run at each wave end. Finding 2 is the one gap a wrong build would pass, and it is one door entry and two cases.

## Proposal

**Pass, with named conditions.** No blocking finding. The first review's seven blocking findings are closed: 55 of 55 requirements verified by test have a ready or judged case; story rows, use case paths and verification sentences each have a case; the runner reads refs, tags, remotes, commits and the whole tree, and checks every exit; no case needs a person; the judged tests have a runner, a rubric and a reason; no case is underspecified. The look-back's blocking findings on kept cases are fixed in the cases.

Conditions (for the integrator and chapter 8, no second review):
1. Finding 2: a case per form of a hand push of the release branch (`git push origin release`, `HEAD:release`, a bare `git push` on `release`), refused with remedy `se push release`; or name the Go test in the door package and add it to an open point.
2. Findings 1 and 3: run `SE_WRONG=1` at the end of each chapter 8 wave, and record red on revert for the 37 early-pass cases (or state that the person waives answer 8 for a rebuild).
3. Finding 4: retire or fix `ch7/scaffold.py` and `ch7/board7.py` before any change request runs 7.2 again.
4. Finding 7: F19.v times only the answer (install in setup, not in `within`).
5. Finding 6: name, in the matrix, the tool or judged test and the time for each inspection and analysis requirement, and add `method_parts` for C9 and F7.
