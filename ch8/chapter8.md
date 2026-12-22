# Chapter 8 Implementation: round 2 outputs and gate preparation (9 Dec 2026)

## Close of iteration 1 (10 Dec 2026)
The person closed iteration 1 on 10 Dec. What changed after gate 8 round 2, each a row of [CR-13](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-13.md):

- **The 5 failing release tests**, explained and fixed ([progress/fix-suite.md](https://github.com/mb-89/SE/blob/543b5fc2/ch8/progress/fix-suite.md)):
  - F32.vb passes 7 of 7: the `se-prose-review` agent is built (#826).
  - Q11.v passes (98 s of 120): it reads the build under test, not a release (#823).
  - Q15.v passes: `se test` prints the progress line and runs each test once (#825, #827).
  - S3.r3c passes: the prompt names the project, and the judge sees the whole run (#824, #832).
  - Q4.vb is removed: the person judges the README.
- **Fewer tools.** Vale and Lefthook are gone: neither is in Ubuntu's apt. SE checks its two prose rules in Go and has no Git hook (#828, #829). The Ubuntu reference tests failed on exactly that.
- **Memory first and tiers** (#836, #837). Every case runs once, in memory. The doors meet the real world in their I/O suites. Time measurements run only at overhauls, agent runs and judged tests only at releases.
- **The bare host** (#838, #841, #844, #845). `RUNME` is at the root. It installs Git and Go through apt when they are missing, asks for the Git name and email when Git has none. Then it hands the terminal to the person's agent. `RUNME.ps1` does the same through winget; it has not run.
- **The showcase** (#842): `RUNME showcase` starts the agent with SE on a small sample goal in a scratch project.
- **The landing page.** The person wrote [README.md](../README.md). Documentation v1 is [book/](https://github.com/mb-89/SE/tree/543b5fc2/book) and its render [book-out/se-book.html](https://github.com/mb-89/SE/blob/543b5fc2/book-out/se-book.html).
- **The provisional decisions** have the person's answers. #806 confirmed (a RAID check line is a command or a script; exit 0 means the risk did not happen). The answer in #829 replaces the provisional decision of #808. #814 confirmed for this iteration and reversed for the next (agents use MCP). #817 confirmed (no special treatment for `se push release`). #602 with #833 (the retro asks before it deletes a branch that did not land). Gate 7 confirmed under an obligation, now met (#840, [gate7-answers.md](https://github.com/mb-89/SE/blob/543b5fc2/gate-reviews/gate7-answers.md)).
- **At the close:** `go test ./...` passes; `go test ./tests/` gives 177 pass, 0 fail, in memory; `SE_WRONG=1` passes; the I/O suites (`SE_REAL=1`) pass. The newcomer test Q4.vb is removed (#847).
- **Not done:** the outside review of these changes; a run of `RUNME.ps1`; Q2.v on a clean machine. They are in [HANDOVER.md](../RULES.md), "Open at the close".


Round 2 rebuilt the code after the chapter 7 rework (CR-11 to CR-14). Gate 7 passed provisionally ([gate7-second-pass.md](https://github.com/mb-89/SE/blob/543b5fc2/gate-reviews/gate7-second-pass.md)). Round 1 follows below as history. Method: [method8.md](https://github.com/mb-89/SE/blob/543b5fc2/ch8/method8.md), with one change: round 2 ran as nine items, not waves (`ch8/items.json`). Each item was built in a visible cloud session on its own branch and landed by `python3 ch8/build.py land`. Change requests: [CR-11](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-11.md), [CR-12](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-12.md), [CR-13](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-13.md) (part 7: the integrator's rows 801 to 822), [CR-14](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-14.md). [CR-15](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-15.md) (the hub) is for the next iteration.

## Bottom line (round 2)
- Gate 8 (round 2) passes. The outside review ([gate8-r2.md](https://github.com/mb-89/SE/blob/543b5fc2/gate-reviews/gate8-r2.md)) gave pass with conditions. Conditions 1 and 2 are fixed, and condition 3 is in the open points. After the fixes: memory 157 pass, real mode 145 pass, 0 fail. The person still confirms the provisional decisions (below).
- Every ready work test passes: in memory (157 pass, 0 fail). Every ready work test also passes through the real program with real files, git, Vale, Lefthook and harness events (145 pass, 0 fail). Four cases reinstall a package through apt and run only on the reference machine (CR-13 #818).
- The release suite (agent runs, judged and timed tests, `SE_SUITE=1`, real mode): 20 of 25 pass. The 5 that fail are named below.
- These parts were built in round 2 and are absent in round 1. The first are the installer for real (`RUNME setup`, `bin/se`, hooks with mode 0755, the lockfile check) and push to dev and to release. Also: the shell door with block lists as data files, the OS door (C44), the retro and the operation log. Also: the change flow, and the session start.
- Named gaps for chapter 9 are in the open points below.

## Outputs (round 2)
- The code: `se/` (Go), 16 100 lines, plus 8 300 lines of package tests. The runner (`se/tests/`) has 2 700 lines.
- The cases: 199 in 24 files (CR-14 cut 423 cases that served only a contract line or a design behaviour; package tests check those now). Of the 199 cases, 191 are ready and 8 judged. 20 are agent runs and 5 are timed; all 25 run only in the release suite.
- Items: i1-push, i2-runme, i3-state, i4-learn, i5-checks, i6-start, i7-change, i8-os, i9-suite. Each item's hand-in note is in [progress/](https://github.com/mb-89/SE/tree/543b5fc2/ch8/progress).
- Review: [review-r2.md](https://github.com/mb-89/SE/blob/543b5fc2/ch8/review-r2.md) (16 findings: 0 critical, 6 errors, 7 warnings, 3 info). Two fix items ([fix-r1](https://github.com/mb-89/SE/blob/543b5fc2/ch8/progress/fix-r1.md): findings 1, 2, 13 and 14; [fix-r2](https://github.com/mb-89/SE/blob/543b5fc2/ch8/progress/fix-r2.md): 3 to 6 and 8) and the integrator (7, 9, 14 and 16) fixed them. Four went to chapter 9 (below), and #12 was closed under the person's rule: SE guards against mistakes, not malice.
- 52 commits and 58 merges since the gate 7 state (`df30e860`, 21:13 UTC), in about 1 h 40 min.

## Release suite (round 2)
The method runs the whole suite at a release, not at this gate (8, "Not here"). It ran once here, after CR-13 #815. The runs are claude -p with the person's allow list, headless. 20 of 25 pass ([progress/i9-suite.md](https://github.com/mb-89/SE/blob/543b5fc2/ch8/progress/i9-suite.md)): F10.v, F19.v, F8.vb, Q2.v, Q2.vb, Q2.vc, S2.r1b, S2.r2c, S2.r4b, S3.1.r4c, S3.2.r2, S3.r3, S3.r3b, S3.r4b, S4.r1d, S5.r2, UC6.f1, UC6.v1 and the two smoke cases. The run cost 1.58 USD for 18 agent runs, plus 6 small grader calls, and took about 7 minutes. The 5 that fail:
- Q11.v and Q4.vb: they read SE's own `release` branch on GitHub. SE has no release yet. They pass after the first release.
- F32.vb (4 of 7 criteria): it needs the `se-prose-review` agent of E5, which is not built. Named gap.
- Q15.v (a timed test): 135 s for a 65 s run, against a limit of 120 s, and `se test` gives no "se: progress:" line. Named gap: the progress line and the overhead (it may run the test twice: `go test -count=2`, a worker's choice for flaky tests).
- S3.r3c is flaky. It passed the run before. In this run the agent asked for the goals and started no worker: the prompt describes no project. The case could name the project, as S3.r3 does.

Seen in the transcripts, without a failing case: after `se kickoff`, `se explain` still answers "no step open". A step tool with no output (`se s2`) refuses ("nothing committed") instead of opening the step. Both go to chapter 9.

## 8.5 Gate preparation (round 2, the author's pass)
- Every ready test passes on the default branch. Commands: `cd se && go test ./...`; `go test ./tests/` (157 pass); `SE_MODE=real go test ./tests/` (145 pass, 4 reference-machine only), with vale 3.30.0 and lefthook on `PATH`; `SE_WRONG=1 go test ./tests/` passes; `SE_REAL=1 go test ./internal/io/...` passes. Ok.
- No block-list use outside its module: `sh ch8/blockscan.sh se` gives 0 findings. In round 1 the scan read the wrong list and checked nothing (review-r2 #7); it now reads the code block lists. A planted `os.ReadFile` and a planted `time.Now` each give a finding. Ok.
- No code region that traces to nothing (F31): a tool exists (`se trace`, rule trc-001), but SE's own code is not set up for it. SE's code has no `modules.toml` and no `traces:` lines. Open: chapter 9 gives SE's tree a `modules.toml`.
- No open error or critical finding: each of review-r2's 6 errors is fixed. #6 is fixed in part: the result is kept, but the background run for an untested OS is not built. That is a named gap. Ok, with that note.
- One outside review of the build: review-r2. Ok.
- No test, contract or design changed except through a change request: each change since `df30e860` is a row of CR-13 part 7 (801 to 822). Ok.
- The prose review read all round 2 prose ([prose-review-r2.md](https://github.com/mb-89/SE/blob/543b5fc2/ch8/prose-review-r2.md)): 23 errors and 137 warnings. The integrator fixed the 13 numbered errors (CR-13 #820). The warnings, most of them sentences over 25 words, stay for the next iteration. Ok, with that note.
- The gate review: [gate8-r2.md](https://github.com/mb-89/SE/blob/543b5fc2/gate-reviews/gate8-r2.md), pass with conditions. It counts 0 critical, 1 error, 6 warnings, 5 info. Condition 1, the installer run from the home folder, is fixed (CR-13 #822). The fix is a Go test, and the install line run once from a scratch home. Condition 2: CR-13 #821, #820 fed into C18, C05, C32 and C33, and the row count corrected. Condition 3: findings 4 to 7 are open points below. Ok.

## Decisions taken without the person (to confirm)
- CR-13 #806: RAID checks run through `sh` on the programs module.
- CR-13 #808: SE writes its own Vale style (`.vale/styles/SE`: sentences of at most 25 words, a word list).
- CR-13 #814: Claude Code gets no MCP entry. `se` in the shell is the only path, and `se mcp` stays for a harness that cannot rewrite.
- CR-13 #815 (found in a real agent run): the door rewrites only the `se` calls of a command, to `se --chat <id>`. Before, it put `export SE_CHAT=...;` in front of every command, and Claude Code then asked approval for each shell call under an allow list. The door gives no allow decision.
- CR-13 #817: no door entry refuses an agent's `se push release`. An open finding stops the release, and with clean checks the y/N question stops an agent's call (its stdin is empty, so it answers no). This reverses the provisional decision for review-r2 #13.
- CR-13 #818: the `reference` case key.
- Choices the workers made beyond the words (in their progress notes) follow. These rule ids: mod-001 (a block list use), tst-001 (a failed, flaky or pending test) and tst-003 (a stale I/O suite). `go test -count=2` for flaky tests. `step.<tool>.manual` is known only to the guard. Change suspects read only Markdown front matter. The release source offers only the release this build carries (no network listing yet).

## Open points for the reviewer (round 2)
1. Named gaps for chapter 9: the background test run for an untested OS (review-r2 #6). A change suspect read only from Markdown front matter (#10). Copilot's fallback MCP shell tool (#11, Copilot paused). Who commits the retro report (#15). The corrections file has no reader (C08). F32.vb needs the `se-prose-review` agent (E5). F31 has no trace tool.
2. Not built: one background run at a time (a new change does not stop the old run). The release source lists no releases on GitHub.
3. To review: `install.File` (E1) and the `{args}` placeholder of the block lists (C29 notes, CR-13 #816). `agents/se.md`, which i9 wrote: it is E5's file. `osdoor.Fake.Mode` ignoring a path that is not on disk.
4. F30.v (background test runs) failed once in five full real runs and passed alone. It looks timing-bound. In that run the tally also counted 0 failures, so the runner's count misses a failure that comes late. Both go to chapter 9.
5. From the gate 8 review ([gate8-r2.md](https://github.com/mb-89/SE/blob/543b5fc2/gate-reviews/gate8-r2.md)), for chapter 9:
   - After a refused push to dev, the remedy "git push origin main" is warned by the shell door, and `se push dev` then refuses "nothing to push". The remedies go in a circle (finding 4). Fix: `se push dev` pushes a main that is ahead of its remote.
   - The four `reference` cases (F3.ve, Q17.vc, Q17.vd, Q17.ve) have not run on a reference machine yet (finding 6). Run them once on a clean Ubuntu before the first release.
   - git-cliff is never installed, so every release warns. The remedy, `RUNME setup repair`, does nothing (finding 7).
   - The code that landed after review-r2 (`ed24a1a`) had no build review, only this gate's sample. The first review of the next iteration starts there (info 1).
   - An `se` call inside `$(...)` is not rewritten, so it runs as the person's (info 3).
   - `RUNME setup list` says "(apt)" for a tool that was there before SE (info 5).
6. Windows and macOS stay test debt through the OS door. Copilot is paused until January.

---

# Round 1 (history)

Method: [method8.md](https://github.com/mb-89/SE/blob/543b5fc2/ch8/method8.md) (the board is the source). CR-5 to CR-10 ran through this chapter: [CR-5](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-5.md), [CR-6](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-6.md), [CR-7](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-7.md), [CR-8](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-8.md), [CR-9](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-9.md), [CR-10](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-10.md). The integrator decided CR-5 to CR-8 during the unattended run and CR-10 from the gate review; they are open to the person's review. CR-9 follows the person's answer at the gate preparation. Gate review: [gate8-first-pass.md](https://github.com/mb-89/SE/blob/543b5fc2/gate-reviews/gate8-first-pass.md), answers in [gate8-answers.md](https://github.com/mb-89/SE/blob/543b5fc2/gate-reviews/gate8-answers.md).

## Bottom line
- What is built passes: every ready case passes, in memory and through the real program with real files, git and harness events.
- Some parts are not built (stand-ins, named gaps for chapter 9). One is the installer (`se install`, so no hooks are registered in a harness; `se upgrade`, `se version`). Not built either: the installed process model (a 5-step sketch with no gate step, so F5 "pushed at every gate" never fires). Nor is the guidance content (5 entries for 6.1). The same holds for `se trace` and `se change`, handing a step to a worker (E5). It also holds for the prose rules as Vale styles, and PreCompact. 27 requirements that need a test have no ready case: C6, C9, F1, F2, F3, F9, F13, F17, F19, F21, F25, F27, F30, F31, F32, F37, F38, F39, IF1, IF2, IF3, Q2, Q4, Q6, Q11, Q12, Q15. Most wait for the installer, a real harness, or a contract that says enough.
- The person answered the two questions; CR-9 follows the answers (end of this file).
- 29 cases stay manual because a contract or design does not say enough. Each one names the missing fact. They go to chapter 9 as named gaps, or to a change request.

## Outputs
- The code: `se/` (Go), about 17 600 lines, 5 800 of them package tests. One package per element; the I/O modules (E10) are in `se/internal/io/`.
- The cases: 331 in `se/tests/cases/` (63 files): 193 ready, 111 manual, 27 eval. At gate 7 there were 141 ready; the change requests and the gate preparation added the rest.
- Five waves, each closed with a checkpoint commit (`SE-Wave: N`):

| Wave | Closed (UTC) | Time | Agent tokens | Review |
|---|---|---|---|---|
| 1 | 8 Dec 21:14 | 50 min | over 0.83 M (two workers not recorded) | [review-w1.md](https://github.com/mb-89/SE/blob/543b5fc2/ch8/review-w1.md) |
| 2 | 8 Dec 22:39 | 1 h 25 min | 1.78 M | [review-w2.md](https://github.com/mb-89/SE/blob/543b5fc2/ch8/review-w2.md) |
| 3 | 9 Dec 00:35 | 2 h | 2.06 M | [review-w3.md](https://github.com/mb-89/SE/blob/543b5fc2/ch8/review-w3.md) |
| 4 | 9 Dec 02:26 | 1 h 51 min | 2.01 M | [review-w4.md](https://github.com/mb-89/SE/blob/543b5fc2/ch8/review-w4.md) |
| 5 | 9 Dec 03:28 | 1 h 2 min | 1.01 M (then 8.5: about 0.46 M, the prose review and fix-M) | [review-w5.md](https://github.com/mb-89/SE/blob/543b5fc2/ch8/review-w5.md) |

- Gaps found per wave and the choices the workers made: [wave-notes.md](https://github.com/mb-89/SE/blob/543b5fc2/ch8/wave-notes.md). Workers' hand-in notes: [progress.md](https://github.com/mb-89/SE/blob/543b5fc2/ch8/progress.md).
- Prose review (8.5): [prose-review.md](https://github.com/mb-89/SE/blob/543b5fc2/ch8/prose-review.md); after it, fix-M (the text `se` shows).
- CR-9 (the person's answers): fix-N, its review [review-cr9.md](review-cr9.md) (0 critical, 1 error), and fix-O (13:09 UTC). About 0.53 M agent tokens.
- Lists for the gate: `python3 ch8/gate8.py` (the cases that are not ready, by how they are checked).

## 8.5 Gate preparation (the author's pass)
Passes when, each with its evidence:
- Every step has its inputs and its outputs: above. Ok.
- Every ready test passes on the default branch: `cd se && go test ./tests/` (190 pass, 3 real-only skip, 0.13 s) and `SE_MODE=real go test ./tests/` (193 pass, 60 s), after fix-P. Ok.
- Every wave's integration test passed through the real program and the real I/O modules: the five `SE-Wave` commits, each after a real-mode run. Ok.
- No block-list use outside its module: `ch8/blockscan.sh se`, 0 findings. Ok. No code region that traces to nothing (F31): no tool yet (`tools/trace.py` stops at the options). Open.
- No open error or critical finding is left. Each error and critical finding of the five reviews was fixed by a fix item (fix-1 to fix-L) or became a change request. The last item, w5-B (8 cases), had no review of its own. Ok, with that note.
- Each wave had one review by an agent that did not build it: review-w1 to review-w5. Ok.
- Every parked item and question is answered by the person, or carried to chapter 9 as a named gap: no item was parked. Two questions are open (below). Open.
- The prose review read all prose outputs together: [prose-review.md](https://github.com/mb-89/SE/blob/543b5fc2/ch8/prose-review.md), 70 warnings and 5 on the set. The stale case notes are fixed (18 notes). The CR questions now point here. fix-M cleaned up the text that `se` shows (help, "not built yet" in the list, no book ids, shorter answers). The rest are warnings for the gate reviewer. Ok.
- No test, contract or design changed during the build except through a change request: `git log 147bbb9c..HEAD -- se/tests/cases ch6/contracts.py ch6/designs.py`. Each change is one of three things. It is a change request (CR-5 to CR-9 and their ripples). Or it is a test defect that a review routed to the integrator (UC5.f1, UC5.v2, UC5.f3, UC7.v1, E8.b9, C43.u4, C02.u4). Or it is a manual case written once its contract said enough. Ok, with these exceptions, which the method should allow by name. First, test defects fixed by the integrator with the review finding as the evidence. Second, manual cases made ready once their contract said enough (`0c776693`, 11 cases). Third, the runner (`se/tests/*_test.go`) changed by workers in seven commits (`989913ff`, `6271bd57`, `7abb291e`, `c8f528a0`, `04202179`, `58485d0c`, `507f4adc`; `build.py` does not protect it). Fourth, I/O operations added to the Go interfaces before their change request (fix-1, fix-A, fix-D, fix-H; each folded into CR-5 to CR-7).

The manual and eval cases (`python3 ch8/gate8.py`):

| How it is checked | Cases | At the gate |
|---|---|---|
| An I/O contract suite, against the fake and the real module | 42 | `SE_REAL=1 go test ./internal/io/...`: 138 suite cases pass |
| The two runner modes or red mode | 2 | done above |
| A person on a real machine or a real harness | 29 | demonstrations for chapter 9; Copilot and Windows need the person's machine |
| A person reads code, files or documents | 7 | the gate reviewer |
| An agent judges | 27 | eval cases for chapter 9 |
| Underspecified: a contract or design does not say enough | 29 | named gaps (below) |
| Other | 2 | C41.e2 (a book tool, not `se`); E10.b6 (a finding note) |

Open points for the reviewer (this list owns the open points of chapter 8; the change requests and the wave notes refer here):
1. Gaps that a change request should fill (from the cases that stay manual). They are: C41 keys of `modules.toml` and `io-suites.toml`; C35 the change/1 syntax, its trace data and an open or closed state. Also: the tree argument of C10 `results_for`; the event that starts E9's step-cost extraction; the installed path (C01). Also: the suite-only test marker (E7); the prose rules as Vale styles (E6.b7); the broken-link check (UC10).
2. Gaps found by the build, without a case. They are: which step commits a change of `process/`, `registry/` or `.gitignore`; how a project component runs (the manifest does not say). Also: who commits the retro report (so the retro stays due); PreCompact is not wired; `process/model.toml` has its own reader, not the TOML library.
3. Ready cases that check book ids or long answers in what the user sees held fix-M back. These are: "(A8)" in the `--no-verify` refusal (C18.e3, C29.u2, C43.u6), "checks 0 error" and "no error finding" in the landing answer (C18.u1). A hook warning prints twice on stderr. A change request should let these cases check the cause, not the id.
4. The harness module changed for w5-B (SessionEnd events, transcripts with no timed entry): a change request against C39 is still to be written.
5. Which repository decides the mode of a call: the event's folder or the target's own repository ([review-cr9.md](review-cr9.md) finding 2)? Today a call from a nested foreign repository (a submodule, a vendored clone) may write the SE project's `se.toml`. Recommendation: the target's repository. A change request for the next session.
6. Wave 0's Copilot halves (A13, A8, A14, A12, A7, DEP4) still wait for the person's machine; the Copilot dialect has no recorded events.

## The person's answers (9 Dec)
1. Foreign projects: SE must work in them (UC6, F13, Q3). The agent writes as usual, the guard does not fire, and SE writes nothing of its own unless the person asks. The E6 design had drifted from the requirements. [CR-9](https://github.com/mb-89/SE/blob/543b5fc2/changes/CR-9.md) K1 to K3.
2. "SE folders in the person's project" was a wrong question: the designs mixed SE's own code folders with the project's paths. CR-9 K4 splits them. A new project gets SE's layout; an existing one keeps its own, and the agent uses judgment within the house rules.
3. Backlog for the next session: the SE code folders (12 plus 3 files) break the rule of 5.

Gate 8 tag: the commit that holds this file is the gate 8 state.
