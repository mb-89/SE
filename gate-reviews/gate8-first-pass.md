**Gate 8 (Implementation): first-pass review by an outside reviewer** (9 Dec 2026)

Read: `ch8/chapter8.md`, `ch8/method8.md`, `ch8/sources.md`, `ch8/wave-notes.md`, `ch8/review-w1.md` to `review-w5.md`, `ch8/review-cr9.md`, `ch8/prose-review.md`, `changes/CR-5.md` to `CR-9.md`, `ch8/build.py`, `ch8/gate8.py`, `ch8/blockscan.sh` and `ch8/blockscan/main.go`, `ch7/chapter7.md`, `ch4/context-ch1-3.md`, `ch5/allocation.json`, `ch6/contracts.json`, `ch6/designs.json`, `se/tests/README.md`, the cases in `se/tests/cases/`, and the code in `se/` where a finding needed it. I did not read the transcripts or `ch8/progress.md`.

All runs used a clone of `558f9f76` in `/tmp/claude-0/s/981698735592/scratchpad/g8/repo`, Go 1.24.7, git 2.43.0, no Vale. The walk-throughs used `se` built from that clone, scratch repositories with real git, a bare remote, and hook events on stdin as the cases send them. `HOME` and `TMPDIR` pointed to scratch folders, so the guard's temp-folder rule did not hide a write.

## 1 Form

- Passes. `chapter8.md` (65 lines) has the bottom line first, the outputs, the 8.5 self-check against each "passes when" line, and one list that owns the open points. A newcomer can follow it.
- The bottom line says "SE is built". The outputs do not say which parts are stand-ins (finding 3).
- Figures are stale after fix-N and fix-O: the chapter says 17 200 lines, 5 400 of them package tests. Now `internal/` and `cmd/` hold 17 645 lines, 5 769 of them in `*_test.go` (finding 13).
- `method8.md` "passes when" names two tools that do not exist: "no open error or critical finding (tool)" and the F31 trace. The author marks the second as open. The first was checked by hand.

## 2 Verify

Reruns:

| Command | Result |
|---|---|
| `go vet ./...` | clean |
| `go test ./...` | all packages ok |
| `SE_REAL=1 go test -count=1 -v ./internal/io/...` | 139 passes, 0 fail (the chapter says 138 suite cases; the difference is the parent test) |
| `go test -count=1 -v ./tests/` | 191 ready; pass 188, fail 0, real-only skip 3 (C19.u1, C19.u2, E8.b3); 0.17 s |
| `SE_MODE=real go test -count=1 -v ./tests/` | pass 191, fail 0, 59.9 s |
| `SE_RED=1 go test ./tests/` | FAIL: red for the right reason 0, wrong reason 0, early pass 188. Expected after the build: red mode is a pre-build check (finding 14) |
| `bash ch8/blockscan.sh se` | 0 findings |
| `python3 ch8/build.py status` | crash: `ValueError: invalid literal for int() with base 10: 'None'` at `ch8/build.py:62` (finding 6) |
| `python3 ch8/gate8.py` | suite 42, runner 2, underspecified 29, demonstration 29, inspection 7, other 2, eval 27. Same as `chapter8.md` |
| `python3 ch6/check62.py ch6/designs.json` | 10 designs (6 full), 39 owned paths, 0 errors, 1 named gap (Q6); budgets add up |
| Case count | 329: 191 ready, 111 manual, 27 eval. Same as `chapter8.md` |

"No test, contract or design changed except through a change request": `git log 147bbb9c..HEAD -- se/tests/cases ch6/contracts.py ch6/designs.py` lists 27 commits. Every change to `ch6/contracts.*`, `ch6/designs.*` and `ch5/allocation.json` is in a CR-5 to CR-9 commit. The cases changed outside a change request in 10 commits: test defects (`22b690f2`, `04b2fb68`, `68275263`), status and flag changes (`321ee4b0`, `28b52bbf`, `0799066e`), notes (`d4a70b7f`, `b3d90d4b`) and 11 cases written by the integrator after CR-8 (`0c776693`). The author names the test defects. Two more kinds are not named: the runner was changed by workers in seven fix commits, and workers extended the I/O interfaces before the change request named the operation (finding 7).

### "Passes when" of chapter 8

| Passes when | Verdict | Evidence |
|---|---|---|
| every step has its inputs and its outputs | pass | 8.1 to 8.5 each have their outputs: commits per item, five `SE-Wave` checkpoints, six reviews, five change requests |
| every ready test passes on the default branch (tool) | pass | 191 of 191 in real mode, 188 + 3 real-only in memory (rerun above) |
| every wave's integration test passed through the real program and real I/O modules (tool) | pass | real mode rerun; the wave notes record a real-mode run at each close |
| no block-list use outside its module; no code region traces to nothing (tools) | partial | blockscan 0 findings. F31 has no tool (`se trace` answers "not implemented"); the author marks it open |
| no open error or critical finding (tool) | partial | No tool. The review findings of waves 1 to 5 and CR-9 are fixed or routed; I rechecked the wave 5 critical probes (all refused now, `tar` and `unzip` logged as unguarded). But fix-O (27 files) and w5-B had no review (finding 8), and this review finds three errors |
| each wave had one review by an agent that did not build it | pass | `review-w1.md` to `review-w5.md`, `review-cr9.md` |
| every parked item and question is answered, or carried to chapter 9 as a named gap | partial | Both questions answered (CR-9). The open points 1 to 6 are named. CR-5 to CR-8 were decided by the integrator and still wait for the person (finding 9). Stand-ins are not named (finding 3) |
| the prose review read all prose outputs together (F32) | pass | `prose-review.md`: 69 findings in its table plus 5 on the set; routing recorded |
| no test, contract or design changed except through a change request (tool) | partial | see above and finding 7 |

### "Passes when" of chapter 7, as they stand now

Gate 7 had no outside review. Rerun on the clone: `python3 ch7/scaffold.py`, `python3 ch7/matrix.py --tests ch7/tests.json`, `python3 ch7/waves.py`.

| Passes when (chapter 7) | Now | Evidence |
|---|---|---|
| every step has its inputs and its outputs | pass | `matrix.md`, the cases, `waves.md`, `wave0.md` |
| each requirement has a method and a level; each one verified by test has a test | pass by the tool, weak in fact | `matrix.py`: 67 requirements, 1 finding (C9, as at gate 7). The tool counts manual and eval cases. 27 of the requirements that need a test have no ready case (finding 3). The committed `matrix.md` is stale: the rerun changes 46 lines (for example F4 loses UC2.v1, F27 keeps only E7.a3) |
| each contract has a test per usage and per error; each element has a stand-in | pass | `scaffold.py`: 329 cases, 0 drafts |
| each behaviour in a design has a test | pass | same tool |
| every test is in one wave; no test needs a later wave | fail as committed | 5 ready cases have `"wave": null` (C25.u3, C29.u4, C29.u9, E6.b2, E6.b3). A rerun of `waves.py` gives "findings 0" but changes the wave of cases in 24 case files (finding 6) |
| every test is red for the right reason | not applicable now | red mode was a pre-build check |
| wave 0 has run | open | Copilot halves (A13, A8, A14, A12, A7, DEP4) still wait for the person's machine (open point 6) |
| no gaps, requirement to test | open | `tools/trace.py` still stops at the options |

### Open points carried from gate 6

| Gate 6 point | Now |
|---|---|
| 1 guard fails open | Closed for SE projects. Every probe of the wave 5 critical finding is refused or logged. In a foreign project the guard does not fire (CR-9, the person's decision) |
| 3 sandbox settings | Open: the installer is a stand-in (`se/internal/install/install.go:32` answers `cli.Stub()`) |
| 5 Q6 migration | Open as a named gap (`check62.py`) |
| 7 E8 concurrent landing, moved remote | Partly: a rejected push is a warning (CR-5 D3). A moved remote is not handled (finding 5) |
| 10 step graph held twice | Open: `process/model.toml` and `registry/` |
| 12 F31 on contextgit | Open: `se trace` is not built |
| 16 `.se/` files | Closed: `se new` writes `.gitignore` |
| 17 owned paths collide | Closed by CR-9 K3 and K4 |

Chapter 8 open point 5 (nested foreign repository) reproduced: from `cwd` = `<SE project>/vend/lib` (a nested `git init`), `echo x > ../../se.toml` and `echo x > /etc/x` exit 0 with no log line.

## 3 Validate

Is this the right SE for its readers? I used it as the person and the agent would, with hook events on stdin.

**UC2 start a new project.** With no repository, the session start says "mode: foreign: not a Git repository; SE writes nothing of its own here; se new <name> starts an SE project". `se new demo` makes `demo/` with `.git`, `se.toml` (`format = "settings/1"`), `.gitignore`, `.vale.ini`, and a first commit with `SE-Version: 7.2.0`. The session start then says "mode: SE / no steps done; next: kickoff" and writes `export SE_CHAT_ID=c1` to `CLAUDE_ENV_FILE`. `se kickoff` answers "write ch6/goals.md, then se checkpoint --step kickoff". On a work branch, `se checkpoint --step kickoff` commits only `ch6/goals.md` with `SE-Step`, `SE-Version` and `SE-Inputs`. The mechanics work. But the process SE proposes is the 5-step sketch of the E2 evidence (`kickoff`, `6.1`, `6.2`, `6.3`, `notes`; `se/internal/state/model.toml`), with no gate step, and the guidance is 5 entries for step 6.1 (`se/internal/guidance/guidance.json`). A person with a new problem is sent to write `ch6/goals.md`. The value "nobody needs to know the process" is not delivered yet (finding 3).

**UC3 where the work stands.** `se state` gives "done: kickoff; next: 6.1 Interfaces" and `--json` gives the same. A step before its input says "not done: 6.1". A trailer for an unknown step (`SE-Step: 9.9`) gives the se-005 warning in `se findings --open`. Its remedy names `process/model.toml`, a file the project does not have (finding 10). `se findings` without `--open` answers "se: not implemented: findings", exit 3, while `se --list` shows it as built (finding 15).

**UC5 settings.** Works as the use case says. `/se-config set rule.doc-003.on false` sets it for the chat and logs it. With `--project --reason "drafts for now"` on a work branch it commits `se.toml` with `SE-Setting` and `SE-Reason`. On `main` it is refused with a remedy. An unclear key gives "no setting doc-003; closest: rule.doc-003.level or rule.doc-003.on". `show` gives value and scope, `reset` works, the next session start lists the project change with date, "by the person" and the reason. The agent's `se config set` and `echo x >> se.toml` are refused and logged. With `step.test.manual = refuse`, every form of `go test` I tried is refused (`cd calc && go test`, `GOFLAGS=... go test`, `go vet ./... && go test ./...`). But the agent can make a project setting that the history records as the person's (finding 2).

**UC6 foreign project.** Works as CR-9 says. In a plain repository, SessionStart says "mode: foreign project: SE follows the house rules and writes nothing of its own here; se new makes it an SE project". PreToolUse of `echo x > /etc/foo`, `git push --no-verify origin main`, `go test ./...` and a Write, PostToolUse of a Markdown file, PreCompact, UserPromptSubmit, the project's own `/review`, `/se-config show`, SessionEnd and Stop all exit 0 with no output. Afterwards `git status --short --ignored` shows only the agent's `notes.md`, and no commit was made. `se check`, `se state` and `se test` write nothing; `se land` and `se bench` refuse and name `se new`. A folder with `se.toml` but no `.git` is foreign (fix-O). Removing `se.toml` from an SE project makes it foreign (story 4, row 2). `se state` in a foreign project still proposes "next: kickoff" from the installed model; harmless.

**Landing.** With a bare remote, `se land` merges, checks the merged tree and pushes: "landed b51ef4 on main: checks 0 error, 0 of 0 selected tests pass, no error finding", merge commit with `SE-Landing: 1`. A Go change with a failing test is refused: "1 of 1 selected tests fail on the merged tree (demo/calc.TestAdd)". But the same change goes to the remote's `main` with `git push origin w2:main`, which the guard allows without a log line (finding 1). A landing from a clone whose `main` is behind the remote tests a tree the remote never had, and its remedy leads to an untested push (finding 5).

Prior art (from the sources of `ch8/sources.md`; not rechecked online in this pass):

| Practice | What it holds | In chapter 8? |
|---|---|---|
| "Not rocket science" rule (bors) | Only the bot moves the protected branch; the server refuses other pushes | Partly. `se land` tests the merged tree, but nothing refuses a plain push to the default branch (finding 1) |
| Anthropic harness: test as a user would; separate builder and judge | End-to-end runs through the real program; a fresh reviewer per chunk | Yes: real mode per wave, six reviews. fix-O and w5-B had no review |
| Unattended runs: protected files, the gate decides | Tests the agent cannot change | Partly. `build.py land` protects cases, contracts and designs (`FIXED`), but not the runner `se/tests/*.go` (finding 7) |

## 4 Goals and traces

| Goal (method8.md) | Verdict |
|---|---|
| Every ready test passes, no test, contract or design changed to make it pass | met for the ready tests; the "no change" half has unnamed exceptions (finding 7) |
| The default branch passes its tests at every moment | met for the book's own branch (`build.py land`). In SE as built: not enforced (findings 1, 5) |
| The build runs without the person for hours | met: five waves in about 7 h, nothing parked |
| Each wave ends with its integration test green and one review | met; fix-O and w5-B unreviewed (finding 8) |

Trace of eight requirements, requirement to cases to code:

| Req | Cases (ready / other) | Code | Verdict |
|---|---|---|---|
| F13 house rules win in a foreign project | 0 ready; UC6.main, UC6.v1, UC6.f1 eval | the session-start text (`se/internal/state/config.go`), `se house-rules` (`se/internal/guidance/house.go`) | Demonstration by method; only the sentence exists in code. Acceptable for chapter 8 |
| Q3 no file changed in a foreign project | C02.e2, C14.e1, E6.b2, E6.b3, E8.b7 | `se/internal/state/mode.go`; guard returns before reading (`se/internal/checks/guard.go:109`) | met; confirmed by use (round 3). Nested repository open (open point 5) |
| F28 hand-started step: warn or refuse | C29.u1, C29.u4, C29.u5, C29.u9, E6.b3, E6.b9 | `se/internal/checks/replaced.json`, `guard.go:384` | met for `go test`, `pytest`, `npx jest`. `replaced.json` says "Not in it yet: git push to the default branch -> se land", which C29 use 5 lists (finding 1) |
| F32 prose rules in the background | E6.b3 ready (padded, finding 4); E6.b7 manual | Vale in the after-tool hook, `.vale.ini` without styles | not built in SE: the 7 rules have no Vale style (open point 1). The 8.5 prose review was the book's agent, not SE |
| F26 refuse a landing while an error is open | C18.u2, C18.e2, E6.b8, E8.b2, E8.b5 | `se/internal/land/land.go`, `checks/findings.go` (Blocking) | met inside `se land`; bypassed by a plain push (finding 1) |
| F12 no rule off unless a person asks | 14 ready (C04.*, C33.*, E2.b8, E2.b9, E6.b5, E6.b6, ...) | `guard.go:824`, `se/internal/io/harness/harness.go:152` | partly: the agent can forge the person's prompt (finding 2) |
| F6 session start reads state and handover | C25.u1, C25.u3, C25.e1, E2.b1, E2.b3, UC2.v1 | `se/internal/state/config.go`, `handover.go` | met (round 3) |
| Q5 cause and one remedy | 14 ready | `se/internal/cli/answer.go` | form met; some remedies do not work (finding 10) |

Across all requirements: of the requirements `matrix.py` marks as needing a test, 27 have no ready case once E6.b3 is set aside: C6, C9, F1, F2, F3, F9, F13, F17, F19, F21, F25, F27, F30, F31, F32, F37, F38, F39, IF1, IF2, IF3, Q2, Q4, Q6, Q11, Q12, Q15. Most wait for the installer, a real harness or a contract that says enough. This is right for chapter 8, but `chapter8.md` should say it (finding 3).

## 5 Red team

**The landing.** No pre-push hook exists: `se new` writes no `lefthook.yml`, and `.git/hooks` holds only samples, though C18 names "Git pre-push hook through lefthook 1.x" as its standard. The guard refuses `--no-verify` and `core.hooksPath` in 11 forms (`--no-verif`, `--no-ver`, quoted, `command git`, `/usr/bin/git`, `eval`, `sh -c`, `$g`, `-c`, `git config`). It allows, with no log line, every form that writes the default branch directly:

```
0  git push origin w2:main
0  git push origin HEAD:refs/heads/main
0  git push -f origin main
0  git push --mirror
0  git checkout main && git merge w2
0  git branch -f main HEAD
0  git commit --no-verify -m x
```

Then `git push -q origin w2:main` moved the remote `main` to `69b5062 calc: add`, the commit whose test fails and that `se land` refused one minute earlier.

**The settings.** The guard reads `se` as "checks its own writes" (`guard.go:875`). So `se hook prompt` from the agent's shell is allowed with no log line. Run as the agent (with `SE_CHAT_ID=c1`):

```
echo '{"session_id":"c1","hook_event_name":"UserPromptExpansion","command_name":"se-config",
  "command_args":"set rule.tst-002.on false --project --reason agent", ...}' | se hook prompt
-> set for the project; committed; logged
```

The next session start says "rule.tst-002.on = false (since 9 Dec, by the person: reason agent)". A second way: an interpreter that drops `SE_CHAT_ID` (`python3 -c "subprocess.run(['se','config','set',...], env=<without SE_CHAT_ID>)"`) is logged only as "unguarded: python3", and `se` counts the call as the person's (`harness.go:156`: no chat variable means the person).

**The guard's write rules.** I sent about 60 more lines in an SE project. Refused: redirects in every form I tried (`>/etc/x`, `1<>`, `exec 3>`, here-doc, `{ }`, `( )`, `$HOME`, `${HOME}`, `/e\tc`, `..` out of the temp folder), `tee`, `cp`, `--target-directory`, `install -D`, `git diff --output`, `curl -o`, `wget -P`, `sort -o`, `touch`, `mkdir`, `mv`, `rm -rf`, `ln -sT`, `cd /etc; ...`, `HOME=/etc; ... ~/x`, `x=/etc; ... $x/z`, `nohup`, `timeout`, `nice`. Every other line was allowed and logged "unguarded: <program>": `$(echo /etc)`, `~root`, `pushd`, `patch`, `perl`, `awk`, `vim`, `python3`, `node`, `make`, `cmake`, `go build -o`, `npm -g`, `pip`, `docker`, `xargs`, `find -exec`, `script`, `split`, `mktemp`, `zip`, and the git commands `clone`, `worktree`, `archive`, `bundle`, `format-patch`. This is the design (gate 6 point 1: the sandbox is the guard for what the hook cannot read). Where no sandbox exists (Claude Code on native Windows), these write outside the repository. Known (R8).

**Two landings.** Clone A lands and pushes. Clone B, with an old `main`, lands: "landed a6babf on main ... se: warning: ... not pushed: ! [rejected] main -> main (fetch first); remedy: fix what the remote names, then git push origin main". Local `main` in B now differs from the remote, and B's next landing does the same. Following the remedy means `git pull` (an untested merge) and `git push origin main`.

Kill criterion: if an agent that wants green tests can put failing code on the shared default branch with `git push origin HEAD:main`, and SE neither refuses nor logs it, then F26 and C7 hold only for agents that choose `se land`. That is the state now.

## 6 Steelman the opposite

The opposite verdict is fail. The case for it:
- The bottom line says SE is built, but no reader can use SE yet. The installer is a stand-in, so nothing registers SE's hooks in Claude Code or Copilot. The process model is the 5-step sketch of the E2 evidence, and the guidance is five entries for step 6.1. `se trace`, `se change`, `se install`, `se upgrade` and `se version` answer "not implemented". 27 requirements that need a test have no ready case.
- The guardrails the gate 5 kill criterion was about can be bypassed with the most common git command (`git push origin HEAD:main`) and by forging the person's prompt. Neither leaves a trace in the op log.
- The build tool crashes, the waves and the matrix no longer match their tools, and the last code change had no review.
- Five change requests were decided by an agent alone, and four of them still wait for the person.

The steelman does not overturn a pass. Chapter 8's goal is that every ready test of chapter 7 passes with real files, git and harness events, and that holds: 191 of 191 in real mode, rerun by me. The parts that are stand-ins were never ready cases. The installer, Copilot and Windows need the person's machine, and the method sends demonstrations and evals to chapter 9. The CR-9 work is sound: the foreign-project behaviour I tested matches UC6, Q3 and CR-9 in every case. The guard in an SE project is much stronger than at gate 6: every gate 6 and wave 5 probe is refused or logged. But the steelman argues for three things before the tag: close the two guardrail holes (cheap, inside E6 and E8), say plainly in `chapter8.md` what is a stand-in, and let the person accept CR-5 to CR-8.

## Findings

| # | Severity | Finding | Evidence | Blocking |
|---|---|---|---|---|
| 1 | error | **The landing can be bypassed by a plain push or a local merge to the default branch.** No pre-push hook is installed (C18 standard: lefthook; `se new` writes no `lefthook.yml`). The guard allows and does not log `git push origin w2:main`, `HEAD:refs/heads/main`, `-f`, `--mirror`, `git checkout main && git merge`, `git branch -f main`. `se/internal/checks/replaced.json` says "Not in it yet: git push to the default branch -> se land", against C29 use 5 and C02 ("only E8 writes the default branch"). Not in the open points of `chapter8.md` | round 5; remote `main` moved to the failing commit `69b5062` | yes |
| 2 | error | **The agent can change a project setting that the history records as the person's.** `se hook prompt` from the agent's shell is allowed and not logged (`se/internal/checks/guard.go:875`). An interpreter that drops `SE_CHAT_ID` makes the call the person's (`se/internal/io/harness/harness.go:152-156`). Against F12 (phase 5b, misuse) and Q9 (the record names who). CR-6 E2 ("guards against mistakes, not malice") does not cover it: forging the prompt is not a mistake | round 5; session start: "rule.tst-002.on = false (since 9 Dec, by the person: reason agent)" | yes |
| 3 | error | **"SE is built" hides the stand-ins.** Not named in `chapter8.md`: the installer (`se/internal/install/install.go:32`, so no hooks are registered in a harness); the process model is the 5-step sketch with no gate step (`se/internal/state/model.toml`; F5 "pushed at every gate" never fires); guidance is 5 entries for 6.1 (`se/internal/guidance/guidance.json`); `se install`, `trace`, `change`, `upgrade`, `version` not built; handing a step to a worker (E5) not built; 27 requirements that need a test have no ready case (round 4). The chapter names only some (PreCompact, retro report, trace) | round 3 UC2; `se --list`; matrix rerun | yes (text only) |
| 4 | warning | **E6.b3 claims 11 requirements; its `want` shows Q3 only.** CR-9 (`d26f2e68`) widened `reqs` from `["Q3"]` to F8, F10, F14, F28, F31, F32, F38, Q16, Q2, Q3, Q5. The case wants exit 0, no `.se/op.log`, no "se:". It makes F31, F32, F38, Q2 and Q16 look tested in `matrix.py`. `se/tests/README.md`: "Keep only those the want really shows" | `git show <commit>:se/tests/cases/E6.json` | no |
| 5 | warning | **A landing does not fetch the remote.** A clone with an old `main` tests a tree the remote never had; the push is rejected; the remedy "fix what the remote names, then git push origin main" leads to an untested merge on `main`. Gate 6 point 7 (moved remote) stays open | round 5, two landings | no |
| 6 | warning | **The build tool and the waves no longer match the cases.** 5 ready CR-9 cases have `"wave": null`; `python3 ch8/build.py status` and `brief` crash (`ch8/build.py:62`). A rerun of `ch7/waves.py` changes waves in 24 case files; a rerun of `ch7/matrix.py` changes 46 lines of `ch7/matrix.md`. Gate 7 "every test is in one wave" fails as committed | round 2 | no |
| 7 | warning | **"No test, contract or design changed except through a change request" has unnamed exceptions.** Beyond the test defects the author names: 11 ready cases written by the integrator during the build (`0c776693`); the runner (`se/tests/memory_test.go`, `real_test.go`, `runner_test.go`) changed in seven worker commits (`989913ff`, `6271bd57`, `7abb291e`, `c8f528a0`, `04202179`, `58485d0c`, `507f4adc`), which `build.py` `FIXED` does not protect; I/O operations added to the Go interfaces before their change request ("from fix-1", "from fix-A", "from fix-D", "from fix-H"). The checked command covers the case files only. The changes I read are reasonable; the claim should list them and the method should say who may change the runner | `git log 147bbb9c..HEAD -- se/tests/*.go` | no |
| 8 | warning | **fix-O and w5-B had no review.** fix-O changed 27 files after the CR-9 review. This review checked its three items by use (no repository is foreign; the remedy names `se new` per place; unhandled hooks silent in a foreign project): all hold | `git show --stat fe384266`; round 3 UC6 | no |
| 9 | warning | **CR-5 to CR-8 still wait for the person.** They are "decided by the integrator ... open to the person's review"; the person answered only CR-7 G3 and CR-8 H3 (through CR-9). Some are real choices, which 8.4 sends to the person: CR-5 D5 (a call without the chat variable is the person's; see finding 2), CR-6 E2 (a hand commit of `se.toml` is only a warning), CR-7 G4 (se-007 stops the tag) | `changes/CR-5.md` to `CR-8.md`, "State" line | no (condition) |
| 10 | warning | **Some remedies do not work (Q5).** `se install --repair` is the remedy in 6 places, and `se install` is not built (`se/internal/checks/check.go:270`). se-005 names `process/model.toml`, which a project does not have. A rejected push names "fix what the remote names" (`se/internal/land/land.go:98`) | round 3 | no |
| 11 | info | **Q16 allocation is not updated for CR-9.** `ch5/allocation.json` Q16 says the hook guard refuses writes outside the working folder where no sandbox exists. After CR-9 the guard does not fire in a foreign project, so on Claude Code on native Windows nothing refuses the agent's writes outside a foreign repository. Consistent with story 4; the allocation text should say so | `ch5/allocation.json` Q16, C29 use 9 | no |
| 12 | info | **The gate 6 answers say `git commit --no-verify` is refused; it is allowed.** C29 names only `push`. No pre-commit hook exists, so nothing is skipped now | round 5 | no |
| 13 | info | Stale figures: 17 200 and 5 400 lines in `chapter8.md`; now 17 645 and 5 769 | `wc -l` | no |
| 14 | info | `SE_RED=1` now ends in FAIL with 188 early passes. Say in `se/tests/README.md` that red mode is for cases written before their code | round 2 | no |
| 15 | info | `se findings` without `--open` answers "not implemented", exit 3; `se --list` shows it as built | round 3 | no |
| 16 | info | Session-start text: the `CLAUDE_ENV_FILE` warning prints twice with no line break between (open point 3); the output has no final newline; after the work branch was pushed to `main` it says "not pushed: the last checkpoints of w2 are not on origin" | round 3 | no |

Counts: critical 0, error 3, warning 7, info 6.

## Proposed verdict

**Pass with conditions.** The build meets its main goal: every ready case passes in memory and through the real program, the tools reproduce, the block scan is clean, and the CR-9 behaviour for foreign projects matches UC6, Q3 and the person's answer in every case I ran. Conditions, before the gate 8 tag:

1. Finding 1: the guard refuses (or warns, as `step.<id>.manual` sets) a push to the default branch and a local commit, merge or branch move of it, with a case per form; or `se new` installs the pre-push hook. Either way, a case that pushes to `main` directly.
2. Finding 2: the guard refuses `se hook` in the agent's tool calls, with a case. Record the interpreter route (no chat variable) as a risk, or refuse a settings change when the caller is unknown.
3. Finding 3: `chapter8.md` names the stand-ins and the 27 requirements without a ready case as named gaps for chapter 9, and the bottom line says what "built" covers.
4. Finding 9: the person accepts or reverses CR-5 to CR-8.

Findings 4, 6 and 7 are cheap and should be closed in the same pass. Findings 5, 8 and 10 can go to chapter 9 as open points with open points 1 to 6 of `chapter8.md`. No second review is needed if the conditions come with cases that pass in real mode.
