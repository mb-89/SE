**Gate 8 (Implementation), round 2: review by an outside reviewer** (9 Dec 2026)

## Verdict

**Pass with conditions.** The build does what the gate asks. Every ready test passes in memory and in real mode. The block-list scan works and can fail. The contract lines I sampled are in the code and in a test. The integrator's decisions are sound under the person's rules. The named gaps are honest, and none of them is a reason to stop.

Three things stand in the way of a clean pass:
- One error: the installer fails when it runs from the home folder. That is the folder of the install line in C21 use 1, so it is the person's first contact with SE.
- One case change has no change request row (F15.v, F15.vb, F40.vd in `dcdeca6`). A "passes when" line forbids that.
- CR-13 #820 changed the answer of `se push dev`, but C18 still gives the old text. The code and its contract disagree.

Counts: 0 critical, 1 error, 6 warnings, 5 info. The conditions are at the end.

What I read: `ch8/method8.md`, the round 2 part of `ch8/chapter8.md`, CR-13 part 7 (rows 801 to 820), CR-14, `ch8/review-r2.md`, `ch8/prose-review-r2.md`, `ch8/progress/`, `ch6/contracts.json` (C18, C21, C29, C32, C44 and the block lists), the cases, and the code where a check needed it. I did not run the release suite (`SE_SUITE=1`). I read its results in `chapter8.md` and `progress/i9-suite.md`.

Setup: a clone of `concept-research` at `e73c922`, Go 1.24.7, git 2.43.0, Vale 3.30.0 and Lefthook 1.13.6 from `go install` (as the task says). The walk-throughs used `se` and `RUNME` built from that clone, scratch repositories, a bare remote with a refusing `pre-receive` hook, a scratch `HOME`, and hook events sent to the installed `hooks/pre.sh` on stdin.

## Conditions, one by one

### 1. Every step has its inputs and its outputs
Pass. Round 2 ran as nine items, not waves (stated in `chapter8.md:3`). Each item has its hand-in note in `ch8/progress/`, its commits and its landing. There is one build review (`review-r2.md`), one prose review (`prose-review-r2.md`) and this gate review.

### 2. Every ready test passes on the default branch (tool)
Pass. My runs:

| Command | Result |
|---|---|
| `cd se && go vet ./... && go test ./...` | clean; every package ok |
| `go test -count=1 -v ./tests/` (memory) | 157 pass, 0 fail, 42 skip (real-mode only or release suite); 3.2 s |
| `SE_WRONG=1 go test -count=1 -v ./tests/` | ok; "want cannot fail: 0"; "wrong exit not checked: 5" (api cases with no exit, as before) |
| `SE_REAL=1 go test -count=1 ./internal/io/...` | every module ok (clock, files, git, harness, osdoor, programs, releases) |
| `PATH=$PATH:$HOME/gobin SE_MODE=real go test -count=1 -v ./tests/` | 145 pass, 0 fail, 54 skip; 103 s. The runner lists 4 reference-machine skips: F3.ve, Q17.vc, Q17.vd, Q17.ve |

The case count agrees with the chapter: 199 cases in 24 files, 191 ready, 8 judged, 4 with the `reference` key. The code has 16 161 lines, the package tests 8 300 and the runner 2 749 (the chapter says 16 100, 8 300 and 2 700).

### 3. Every wave's integration test passed through the real program and the real I/O modules (tool)
Pass, with one gap. The real-mode run above uses the spawned `se`, real git, real Vale and Lefthook, and the harness stand-in. The 4 reference-machine cases have not run in real mode in this gate. Nothing records that they ran anywhere (finding 6).

### 4. No block-list use outside its module; no code region that traces to nothing (tools)
The block-list part passes. The trace part stays open, as the author says.
- `sh ch8/blockscan.sh se` gives "0 findings", exit 0.
- `sh ch8/blockscan.sh nonexist` gives exit 2 (a bad root no longer passes; review-r2 #7 is fixed).
- In a scratch copy I planted `os.ReadFile`, `time.Now` and an `os/exec` import in `internal/land/zz_plant.go`. The scan gives 3 findings and exit 1. A planted `os.WriteFile` in `internal/runme/` is found too. The same call in `cmd/runme/` is not, as the exempt list says (`cmd/runme/main.go` is 51 lines).
- F31: SE has a trace rule now (trc-001, `se/internal/checks/check.go:341`), but SE's own code has no `traces:` lines and no `modules.toml`. So nothing checks this line (finding 5).

### 5. No open error or critical finding (tool)
Pass for the findings of `review-r2`. I re-checked errors 1 to 5 by hand:
- #1 and #2: the door reads the installed lists and logs module and entry. The op log has `warned module=git entry=git push {dev}` and `refused module=harness entry=se config set`.
- #3: `se push dev` with an uncommitted `README.md` pushes the committed state and says "1 file stays uncommitted: README.md". The file is still modified afterwards.
- #4: with a refusing remote it says "merged 12d0b4 into main" and warns "not pushed: remote: denied by policy".
- #5: `TestSuiteOnlyFailedWithFindings` covers it.
- #6 is fixed in part, as the chapter says (named gap).

This review adds one error (finding 1). There is still no tool for this line. It was checked by hand, as at the first pass.

### 6. Each wave had one review by an agent that did not build it; each finding fixed or a change request
Pass, with a note. `review-r2.md` reviewed the build up to `ed24a1a`. Its 16 findings are fixed, sent to chapter 9, or closed under the person's rule (#12). The work that landed after `ed24a1a` had no build review: i9-suite (the real installer, the real release source), fix-r1 (the door's block lists), fix-r2, and the integrator's #812 to #820. This gate sampled that work. The installer error (finding 1) is in it (info 1).

### 7. Every parked item and question answered, or carried to chapter 9 as a named gap
Pass. The open points in `chapter8.md:46-51` name each gap. The decisions the person must still confirm are listed (`chapter8.md:36-44`). My judgment of them is in the section "Decisions taken without the person" below.

### 8. The prose review read all prose outputs together (F32)
Pass. `prose-review-r2.md` read the round 2 prose and the text of `se`. It found 23 errors in 13 numbered findings and 137 warnings. `c3d1004` fixed the 13. I checked five of them: #3, #4, #7, #12 and #13 are fixed. Two stale lines are left over (info 4 and info 5).

### 9. No test, contract or design changed except through a change request (tool)
Not met, but small. I ran `git log df30e860..HEAD -- se/tests/cases ch6/contracts.py ch6/designs.py`, plus `--full-history` and `git diff --stat`: 12 commits, no merge adds more. Eleven of them map to a CR-13 row (801 to 820) or a review-r2 fix that names its row:
- 6ada758: 801, 802
- 227ae79: 803, 804
- 260d86b: 805
- 8c480da: 809
- d17d7e0: 810, 811
- f68ef8d: 801 (F15.vh)
- 6e1e61e: 814
- 50b73fa: 815 to 817
- 48b7371: 818
- c3d1004: 820
- be300d9: C41, through 808 and review-r2 #16

The twelfth is `dcdeca6`. It adds `.se` to the allowed changes of F15.v, F15.vb and F40.vd, and no row names it (finding 2). `c3d1004` also changed two case notes (RF.json F5.vb, S7.json S7.r1). They are notes, not wants, and the prose review asked for them.

The reverse also happens: #820 changed what `se push dev` answers, but the C18 contract was not changed with it (finding 3).

## Code against its contracts (sample of 5)

| Contract line | Code | Test | Seen in a walk-through |
|---|---|---|---|
| C29 shell door: the block lists of the modules, rewrite of `se` calls only (u1, #815, #817) | `se/internal/checks/guard.go`, `blocklist.go`; installed `checks/*.toml` | `internal/checks/door_test.go` (`TestDoorAppliesInstalledLists`, `TestDoorLogsModuleAndEntry`), `guard_test.go` | Through the installed `hooks/pre.sh`: `git push --no-verify` and `git -c core.hooksPath=...` are refused (exit 2). `git push origin main` and `go test ./...` warn with their remedies. `se config set` is refused with the typed command. `se state && ls`, `cd sub && se state`, `se state \| head` and `timeout 30 se test` become `se --chat c1 ...`. `echo use se state here` and `git commit -m "se state"` pass unchanged. Ok. |
| C18 push to dev (u1, u4, e3, e4) | `se/internal/land/dev.go` | `internal/land/dev_test.go` (`TestPushDevUncommitted`, `TestPushDevRemoteRefuses`, `TestPushDevBehind`) | Uncommitted, no remote, refusing remote and a good push all behave as the contract wants. The merge has the trailer `SE-Push-Dev: 1`. The no-remote text differs from C18 (finding 3). The remedy after a refused push loops (finding 4). |
| C32 push to release (u1, u3, e1, e4) | `se/internal/land/release.go` | `internal/land/release_test.go` (`TestReleaseTags`, `TestReleaseOpenWarning`, `TestSuiteOnlyFailedWithFindings`) | "n" gives no push and no tag. "y" pushes `release` and tags v0.1.0, then v0.1.1. A refusing remote gives "no tag: release not pushed: remote: denied by policy", exit 2. An open warning gives "checks: 1 open finding: doc-003 (warning)" and no question. Empty stdin gives "no push, no tag". Ok. git-cliff never runs (finding 7). |
| C21 the installer (u1, u3, u4) | `se/internal/install/`, `cmd/runme` | `internal/install/install_test.go` | From a project folder: "SE 7.2.0 installed for claude". It writes `bin/se` and `hooks/pre.sh` with mode 0755, the lockfile with the SHA-256 of each file, the hooks in `~/.claude/settings.json`, and no MCP entry (#814). `RUNME setup list` and `repair` work. From the home folder it fails (finding 1). |
| C44 the OS door (u1 to u7, u9) | `se/internal/io/osdoor/` | `contract_test.go` (`TestReal`, `TestFakePackages`, `TestOnlyTheOSDoorDependsOnTheOS`), `suite_test.go`; `internal/testsel/ossuite.go` | `SE_REAL=1` passes. The suite gives se-009, info when it passes, and the session start skips it once a result is kept. It runs in the foreground (named gap, review-r2 #6). Ok. |

## Decisions taken without the person

None of them is a reason not to pass. Each is lenient and guards against mistakes.

| Decision | Judgment |
|---|---|
| #806 `sh` for RAID check lines | Right under the rule "mistakes, not malice". The person writes those lines. |
| #808 SE's own Vale style | Right. F32 needs rules Vale lacks, and the person can tune the style in the project. |
| #814 no MCP entry for Claude Code | Right. One path makes the chat ID reliable. `se mcp` stays for a harness that cannot rewrite. C23 was updated in the same commit. |
| #815 rewrite only the `se` calls | Right, and I checked it: permission rules of the person stay in force, and other commands pass unchanged. A call inside `$(...)` is not rewritten (info 3). |
| #817 no door entry for an agent's `se push release` | Right in effect, but for another reason than the one written. With clean checks the release's own checks do not refuse. The y/N question stops it: an agent's call with empty stdin gives "no push, no tag". Only a piped "y" releases, which is outside the "mistakes" rule (info 2). |
| #818 the `reference` case key | Right. A test must not change the host's packages. But the 4 cases now run nowhere (finding 6). |
| Workers' choices (mod-001, tst-001, tst-003; `-count=2`; `step.<tool>.manual` in the guard only; suspects from Markdown front matter; one release offered) | Acceptable. The front-matter limit is review-r2 #10, a named gap. The single release waits for a published release. |

## Named gaps

None blocks the gate. Each one is real and named:
- the background OS suite (Windows and macOS are test debt)
- change suspects from front matter only
- the Copilot shell tool (Copilot is paused)
- who commits the retro report
- the corrections file has no reader
- F32.vb needs E5's `se-prose-review` agent
- no trace tool for F31
- one background run at a time
- no release listing on GitHub
- F30.v timing and the runner's tally

Two release-suite failures are honest and wait for the first release (Q11.v, Q4.vb).

Two of these need care in chapter 9, because they touch the evidence itself:
- The runner's tally once counted 0 failures in a run where a case failed (open point 4). My runs had no failure, so I could not check it.
- Nothing checks F31 on SE's own code (finding 5).

## Findings

### Critical
None.

### Error

1. **The installer fails when it runs from the home folder.**
   - Where: `se/internal/io/files/files.go:92-114` (`where`). A relative path, or a path under the repository root, is classed as the repository before the installation and home roots are tried. When `RUNME` runs from the home folder or above, the repository root is that folder, and the installation `~/.se/` lies inside it.
   - Reference: C21 use 1, the install line `git clone <SE repository> ~/.se && ~/.se/RUNME setup install`. A new terminal starts in the home folder.
   - Reproduction (scratch `HOME`, `RUNME` and `se` in `~/.se/`): `cd ~ && ./.se/RUNME setup install` gives "se: critical: cannot write the installation (.se/agents/se.md is owned by no element); remedy: RUNME setup install, once the cause is fixed", exit 1. The same from `~/w` gives "SE 7.2.0 installed for claude", exit 0. From the parent of the home folder it fails the same way.
   - No case runs the installer from the home folder: real-mode runs use a project folder and a separate scratch home.
   - Fix: in `where`, the most specific root wins. Test the installation, temp and home roots before the repository when the repository contains them. Add a Go test with the repository root equal to the home folder, and a real-mode step that runs the install line from the scratch home.

### Warning

2. **A case change with no change request row.**
   - Where: `dcdeca6` adds `.se` to the `unchanged` list (the paths that may change) of F15.v (`se/tests/cases/RF.json:1665`), F15.vb (`:1735`) and F40.vd (`:5244`).
   - Reference: method8 "passes when", the last line. CR-13 #804 is the same change for F26.vc only.
   - Fix: a CR-13 row 821 (or widen 804's unit to these three cases).

3. **C18 still gives the old answer of `se push dev`.**
   - Where: `ch6/contracts.py` C18 (from line 155). Use 1 and error 4 say "pushed a1b2c3 to main; no remote: the merge stays local". `se/internal/land/dev.go:123-124` now says "merged <id> into main ...; no remote, so nothing is pushed" (CR-13 #820). The cases were changed with #820. The contract was not.
   - Fix: feed #820 into C18 error 4. Check C05 and C33 for the `se findings` and `se config show` parts of #820 too.

4. **The remedy after a refused push to dev leads into a loop.**
   - Where: `se/internal/land/dev.go:125-127`. The warning's remedy is "fix what the remote names, then git push origin main".
   - What happens:
     - The shell door warns against exactly that command ("push to dev by hand ...; remedy: se push dev").
     - `se push dev` then refuses: "nothing to push: work has no commit that main lacks".
     - An agent that follows the remedies goes in a circle, and the merge is never pushed by SE.
   - Reference: C43 (a remedy that works), C18 error 3.
   - Fix: when the work branch has nothing new but main is ahead of its remote, `se push dev` pushes main and says so. Make the remedy "se push dev, once the remote takes the push", as C32 error 4 does for a release.

5. **The F31 line of the gate is not checked, although a tool now exists.**
   - Where: `ch8/chapter8.md:30` says "there is still no tool for it". trc-001 (`se/internal/checks/check.go:341`) and `se trace` exist. SE's own code has no `traces:` lines and no `modules.toml`, so the rule has nothing to read.
   - Fix: for chapter 9, give SE's own tree a `modules.toml` that maps each `internal/` folder to its element. Then trc-001 can check the line. Change the chapter's words to "a tool exists; SE's code is not set up for it".

6. **Four real-mode cases have run nowhere.**
   - Where: F3.ve, Q17.vc, Q17.vd and Q17.ve (`reference` key, CR-13 #818). They skip in real mode unless `SE_REFERENCE=1`, and no progress note or chapter line records a run on a reference machine.
   - Reference: method8 "every wave's integration test passed through the real program and the real I/O modules".
   - Fix: run them once on a clean Ubuntu (a throwaway container with apt is enough) before the first release, and record the result in `chapter8.md`. Until then, name them as a gap.

7. **git-cliff is never installed, and the release's remedy for it does nothing.**
   - Where: `se/internal/land/release.go:295-299` runs `git-cliff --bumped-version`. The installer's pinned table (`se/internal/io/releases/releases.go:27`) has only git, vale and lefthook.
   - What happens: every release warns "git-cliff did not run (git-cliff is not installed; remedy: RUNME setup repair) ...; remedy: RUNME setup repair". `RUNME setup repair` answers "nothing to repair". The remedy is also written twice.
   - Reference: C32 standard (Conventional Commits through git-cliff), C22 notes (git-cliff from PyPI), C43.
   - Fix: install git-cliff as a component (through uv, C22), or name it as a gap and change the remedy to the real install command. One remedy per line.

### Info

1. **The code after `ed24a1a` had no build review.** i9-suite, fix-r1, fix-r2 and #812 to #820 landed after `review-r2`. This gate sampled them, and finding 1 is in that code. Fix: the first review of the next iteration starts from `ed24a1a`.

2. **The reason given for #817 is not the real one.** `chapter8.md:42` and CR-13 #817 say "the release's own checks refuse it". With clean checks they do not. The y/N question stops an agent's call, because empty stdin answers no (checked). Fix the wording. No code change is needed under the person's rule.

3. **A `se` call inside `$(...)` is not rewritten.** `echo $(se state)` passes with no `--chat`, so it runs as the person. An agent may write that by mistake. Fix (lenient): rewrite `se` after `$(` too, or leave it and note it in the C29 notes.

4. **Stale lines.**
   - `ch8/chapter8.md:3` and `:33` say CR-13 part 7 is "801 to 818". It has rows up to 820.
   - `se/tests/README.md:187` still says "Before the build each call answers `not implemented`".
   - Fix: "801 to 820"; drop or date the README sentence.

5. **`RUNME setup list` names the wrong source for a tool that was there before.** It says "vale 3.30.0 (apt)" for a Vale from `go install`, and the lockfile has `"source": "apt", "before": true`. C21 use 3 wants the source it came from. Fix: "(before SE)" when `before` is true.

## Conditions for a pass

1. Fix finding 1 (the installer from the home folder) with a Go test, and run the install line from the scratch home once in real mode.
2. Add the change request row for `dcdeca6` (finding 2), and feed #820 into C18 (finding 3). Correct "801 to 818" in `chapter8.md` (info 4).
3. Name findings 4 to 7 in the open points of `chapter8.md` for chapter 9, or fix them. None of them needs to be fixed before the gate.

When 1 and 2 are done, gate 8 passes. Another outside review is not needed: a rerun of the memory and real-mode suites and the new test is enough evidence.
