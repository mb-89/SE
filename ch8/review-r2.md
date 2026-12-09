# Round 2 build review

Scope: `git diff df30e860 ed24a1a -- se/ ':!se/tests/cases'`. This is the build after gate 7: items i1 to i8 and the integrator's fixes, 106 files. Two commits landed during the review: 9905a2d (i4: the retro stores and runs RAID checks) and f68ef8d (F15.vh declares its module; the real runner gives cases `sh`). I read them only for findings 5 and 12. i9 (the release suite) had not landed. Reproductions used the built binaries (`go build -o <scratch>/se ./cmd/se`, and `./cmd/runme`) on scratch repositories, with git 2.43.0. Real Vale came from `go install github.com/vale-cli/vale/v3/cmd/vale@latest` (it reports "version master"). For the shell door I also ran the real Claude Code, 2.1.341.

## Runs

| Run | Result |
|---|---|
| `go vet ./...`, `gofmt -l .` | clean |
| `go test ./...` | every package passes |
| `go test ./tests/` (memory) | 199 cases: 157 pass, 0 fail, 0 not built; 33 real-mode only, 9 release suite; 0.13 s |
| `SE_MODE=real go test ./tests/` | 129 pass, 2 fail (F15.vh, F22.vd), 21 memory only, 26 release suite; 72 s. At f68ef8d both pass (F15.vh's test defect fixed; F22.vd built by 9905a2d) |
| `SE_WRONG=1 go test ./tests/` | want cannot fail: 0. Wrong exit not checked: 5 (api cases with no exit) |
| `SE_REAL=1 go test ./internal/io/...` | every module passes |
| `ch8/blockscan.sh se` | "0 findings", but the scan checks nothing (finding 7) |

## Checked and found right

- Old words are gone from product code: no `se land`, `se release`, `se install`, `se upgrade`, `CLAUDE_ENV_FILE` route, "se install --repair" or se-004 outside tests. `se install`, `se upgrade`, `se land` and `se release` are no longer in the registry. Leftovers are names and dead code only (finding 14).
- C8 (I/O only through `se/internal/io`): with a fixed copy of the scan (finding 7), no file under `internal/` outside `internal/io/` uses a blocked import or call. The only uses are in `cmd/runme/main.go` (a composition root like the exempt `cmd/se`) and in the test runner.
- Push to dev (C18 u1, u2, e4): on a work branch, `se push dev` merges with the trailer `SE-Push-Dev: <n>`. It says "no remote: the merge stays local" with no remote. It checks out the work branch again.
- Push to release (C32 u1 to u4, e4): the first release starts `release` from main and tags v0.1.0 on it. The report has every line of u1, including "tested on: linux". A "no" gives no push and no tag. If the remote refuses the push, there is no tag: "release not pushed: remote: denied by policy; remedy: se push release, once the remote takes the push".
- Settings (C04, K2): `/se-config set` writes `.se/sessions/<chat>.toml`. `se config show` names the layer and the default. An agent's `se config set` is refused, with the typed command as the remedy. If the chat file is not valid TOML, the layer is skipped with a warning (e3).
- The shell door (C29 u1, C39): an agent's Bash call gets `updatedInput` with `export SE_CHAT=<chat>; ` in front of the command. `git push --no-verify` and a write to `se.toml` are refused. `git push origin main` warns, with the remedy `se push dev`.
- Session start (C25 u1, u3, F10): "SE 7.2.0, a systematic engineering agent. Docs: ..." comes first, then the mode and the state. se-008 cases F10.vb, vd, vg and vh pass.
- Work tests (programs.Sealed, `-count=2`): a test of a module whose dependency is not in the module cache still runs and passes. The unsealed `go list` fetches the dependency first.
- SE's Vale style (CR-13 808): with real Vale, a 30-word sentence and "utilize", "in order to" give three doc-003 warnings (SE.Sentences, SE.Words).

## Choices of the workers and the integrator

| Choice | Verdict |
|---|---|
| i7: rework = an item that traces to a changed item; check = one step further | Right (C34 u2, E2 evidence). |
| i7: "not reached" leaves out gate steps | Right. A gate gets its own line from `se change gates` (C34 u3). |
| i7: delta review decided once per change, for every later gate | Right against C34 u3, whose example gives one list for gates 2 to 6. It may review more gates than need it; that is lenient (K6). |
| i7: full review only when the change names a decision of that gate | Right. SE cannot infer "overturns" (C34 e2) from traces. The change lists the decision. |
| i7: only Markdown front matter is read as trace data | Wrong against C30. See finding 10. |
| i5: rule ids mod-001, tst-001, tst-003 | Right. They follow the C05 pattern and match E6 (F38), E7 (F27) and F39. C05's list of named rules should get them (change request). tst-001 has no setting: finding 9. |
| Shell door: `updatedInput` with no `permissionDecision` | Right. Checked with Claude Code 2.1.341: a PreToolUse hook that answers only `updatedInput` (SE's form) made `claude -p` run the rewritten command (output "CHAT=c1" for `echo CHAT=unset`). The agent can still drop the ID in its own line (`unset SE_CHAT; se ...`); see finding 13. |
| Copilot shell calls refused | Right as a fallback (K3: no rewrite means no shell), but the MCP tool `shell` it relies on is not built. See finding 11. |
| programs.Sealed | Right (C9). Sockets that ignore the proxy variables are not cut off; the comment says so. |
| Work runs use `go test -count=2` | Right (F27: a flaky test shows). It doubles the time of a work run (Q2 budget). |
| `sh` on the program list for RAID checks | Right for the person's own lines, but nothing keeps the lines the person's. See finding 12. |
| The retro report is written, not committed | Right against F22.ve and C41. C41 names `docs/retros/` as a committed format, not who commits it. See finding 15. |
| SE's Vale style in `.vale/styles/SE` | Right. F32's rules need a style Vale lacks, and the person can tune it in the project. Small gaps: finding 16. |

## Findings

1. **error.** The shell door still holds its own rules. The shell block lists in the installation are not read. Where: `se/internal/checks/guard.go:928` (`rules`: se hook, se config, git), `:224` (`landings`), `:854` (`settingsRefusal`). `se/internal/install/release/checks/git.toml` has the form `refused = [...]`, and no code reads it. Reference: C29 u1 "applies the shell block lists of all I/O modules ... It has no rules of its own". C29 notes: `checks/<module>.toml`, `format = "blocklist/1"`, `[[entry]]` with `match`, `do`, `cause`, `remedy`. C29 e2. CR-11 K3, K10. What the code does: an edit of `checks/git.toml` changes nothing the door does. se-008 for a changed or missing list fires only because the file differs from the lockfile (F10.vd, F10.vg). Only git has a list file. Route: fix item.

2. **error.** The door logs no warning, and it logs a refusal by rule id, not by module and entry. Where: `se/internal/checks/guard.go:219` (only `unguardedLog` and refusals reach the op log). Reference: C29 u8 "Each refusal and warning is logged with its module and entry, so the retro can count the false ones". C31: the retro lists "refusals and warnings of the shell door". What the code does: a PreToolUse Bash `git push origin main` answers the warning "push to dev by hand ...; remedy: se push dev", exit 0, and adds no op-log line. `git push --no-verify` logs `refused rule=A8`. No Go test covers u8. Route: fix item.

3. **error.** `se push dev` refuses uncommitted changes. Where: `se/internal/land/dev.go:57` and `:59`. Reference: C18 u4 "the committed state is checked and pushed; the answer names the files that stay uncommitted", CR-11 K4. What the code does: with a changed tracked file, "se: refused: 1 file has uncommitted changes (a.md); remedy: se checkpoint --step <id>, or stash it, then se push dev", exit 2. i1-push's progress note names it as not built (a worktree in the git port is needed). Route: fix item.

4. **error.** A push to dev that the remote refuses still says "pushed". Where: `se/internal/land/dev.go:171` (the result line) with the warning at `:105`. Reference: C18 e3: "the merge stands; a warning (C43): merged a1b2c3 into main; not pushed: <the remote's reason>". C43: the answer says what happened. What the code does: with a `pre-receive` hook that refuses, stdout is "pushed 3a40fa to main: checks 0 error, ..." and stderr is "se: warning: merged 3a40fa into main; not pushed: remote: denied by policy; ...", exit 0. No Go test in `internal/land` covers e3 or e1 (behind the dev branch). Route: fix item.

5. **error.** A failed suite-only test does not make the next retro an overhaul when an open finding also stops the release. Where: `se/internal/land/release.go:154` returns the findings refusal with `findings=N` before `refuseFailed` (`:410`), which logs `suite-only=<ids>`. Reference: C32 u5: "the next `se retro` is an overhaul" (F15, F25). What the code does: in the F15.vh project before f68ef8d (code with no traces line), the report says "suite-only test failed: calc/e2e_test.go::TestEndToEnd; overhaul due: run se retro". The release is refused for three trc-001 warnings, and the op log has only `findings=3`. `se retro` then says "retro 1" with no overhaul. f68ef8d removed the findings from the case, so the case passes and the path is not reached. Route: fix item (log `suite-only=` on every refusal after the suite ran; a Go test).

6. **error.** On an operating system that is not tested, the OS door's suite runs in the foreground at every session start, with a real package install. Where: `se/internal/state/config.go:322` (`osSuite` in the session start), `se/internal/io/osdoor/suite.go:63` (`door.Install("vale")`). Reference: C25 u4 "starts the OS door's suite in the background (C19) and goes on". C25 u1 "in at most 5 s". What the code does: `install.TestedOn()` is `["linux"]`. On Windows, every session start runs `winget install --id vale` and waits for it. No result is kept, so the next start runs it again. i8-os's progress note names the missing background run. Route: fix item (with the background run of C19).

7. **warning.** `ch8/blockscan.sh` checks nothing. Where: `ch8/blockscan/main.go:41` looks for "Block list:", but since CR-11 the notes say "Code block list:" (and "Shell block list"), so no entry is read. `folder` (`:21`) lacks C44 (`internal/io/osdoor`). A root that does not exist gives "0 findings" (the Walk error is dropped), and `ch8/blockscan.sh se` resolves `se` under `ch8/blockscan/`. Reference: C8, F38. The landing (`ch8/build.py:115`) relies on it. What the code does: every landing of round 2 passed the scan with no check. A fixed copy (case, Shell-list cut, C44 folder) finds 0 uses under `internal/`, 4 in `cmd/runme/main.go` and 19 in the test runner. Route: fix item (integrator's tooling; exempt `cmd/runme/` as `cmd/se/`).

8. **warning.** The session start does not name pending upgrades. Where: `se/internal/state/config.go` (the session start), with no call of E1's list. Reference: C21 u9 "the session start asks E1 itself and its text names them, upgrades: se 7.2.0 -> 7.3.0; run RUNME setup upgrade". CR-11 K5. What the code does: `RUNME setup list` names upgrades (`se/internal/install/install.go:418`), but the session start does not. No case or Go test covers u9. Note: the real release source and the real `RUNME setup install` answer "not implemented" (i2-runme), so SE cannot be installed for real yet. Route: fix item.

9. **warning.** tst-001 cannot be switched off or lowered. Where: `se/internal/checks/check.go:352` (`levels` lists no tst-001, se-009 or se-008), which `Settings` (`:375`) uses for the keys. Reference: C04 notes "No setting is locked". C05: each named rule "has rule.<id>.on and rule.<id>.level like every rule". What the code does: `/se-config set rule.tst-001.on false` gives "refused: no setting rule.tst-001.on; closest: rule.tst-002.on or rule.tst-003.on". tst-001 is an error, so it stops a push to dev. The person cannot turn it off. Route: fix item.

10. **warning.** Change suspects read only Markdown front matter. Code that traces to a changed item is not a suspect. Where: `se/internal/checks/traces.go:13` (`Items`), used by `se/internal/state/change.go` (`suspectLines`, `:176`). The same package already reads code `traces:` lines for `se trace` (`se/internal/checks/trace.go:21`, `traceData`). That makes two readers of C30. Reference: C30 (a code file or test names its item in a `traces:` comment line). C34 u2 and e1: "the traces do not reach a chapter -> named". What the code does: a step that owns code tracing to a changed item gets no suspect. If it is no gate, it is listed as "not reached", which is wrong. Route: fix item (one trace reader for `se trace`, trc-001 and `se change`).

11. **warning.** The Copilot fallback is half built. Where: `se/internal/checks/guard.go:216` refuses every Copilot shell call with "run SE's commands through the tools of se mcp". Reference: C29 u11: "the MCP tool `shell` of `se mcp` (argument `command`) runs each command through the same door". CR-11 K3. What the code does: `se mcp` `tools/list` gives se, bench, change, check, checkpoint, config, correct, decide, explain, findings, house-rules, mode, new, push, raid, retro, state, step, test and trace. There is no `shell`. A Copilot agent can run no git, go or other command. Copilot is paused (K7). Route: fix item when Copilot resumes.

12. **warning.** The retro runs RAID check lines outside the door, and the agent can write them. Where: `se/internal/learn/raid.go` (9905a2d: `cameTrue` runs `x.Programs.Run("sh", "-c", <check>)`), `se/internal/io/programs/programs.go:23` (`sh` on the list). Reference: CR-13 806: "for the RAID register's check lines only (the person writes them)". C29: a write outside the repository is refused. What the code does: the agent can store a check (`se raid add --check`, also the `raid` tool of `se mcp`, or a Write to `docs/raid.md`). The person's next `se retro` runs it with `sh -c`, which no door sees. Route: change request (806 waits for the person). For example, the retro could show each new check line and ask before it runs.

13. **warning.** The agent's `se push release` passes the door, and the agent can answer the question. Where: `se/internal/checks/guard.go` (no entry for `se push release`), `se/internal/land/release.go` (the question reads stdin). Reference: C32 "Push to release (person, remote)". F16: the person confirms the delivery. Story 5 row 4. What the code does: a PreToolUse Bash `echo y | se push release` is allowed, with only the rewrite (exit 0). The question then takes the piped "y". The agent can also drop the chat ID itself (`unset SE_CHAT; se ...`); the door's own rule refuses only `se config set|reset`. Route: change request (does the door refuse an agent's `se push release`, as it refuses `se config set`?).

14. **info.** Dead code and old names remain. Where: `se/internal/learn/oplog.go:85` (`Confirms`, unused since K2 removed the hash check; i3 and i6 named it). `se/internal/checks/guard.go:35` to `:226` (`landing`, `landings`). Fixtures with "se land" and `SE-Landing` in `se/internal/io/harness/contract_test.go:76`, `se/internal/io/git/contract_test.go:398` and `se/internal/io/files/contract_test.go:55`. Reference: worker brief "Old code that the new words replace is removed". CR-11 Names ("Gone: landing, SE-Landing:"). Route: fix item.

15. **info.** No command commits the retro report. Where: `se/internal/learn/retro.go` (writes `docs/retros/retro-<n>.md`). Reference: C41 lists `docs/retros/` as committed. F22.ve wants main unchanged. What the code does: the report stays untracked until someone commits it by hand. No step owns it, so a later checkpoint may refuse it (i4-learn note). Route: chapter 9 (which step commits it).

16. **info.** Small gaps of SE's Vale style. Where: `se/internal/state/new.go` (writes `.vale/styles/SE/`), `se/internal/checks/vale.go`. Reference: C41 (the table of stored files lists `.vale.ini`, not `.vale/styles/SE/`). C43 (the remedy). What the code does: with `.vale/` removed, se-001 says "Vale did not run (E201 The StylesPath ... doesn't exist.); remedy: fix .vale.ini as Vale says", where `se new` writes the folder again. The SE.Sentences remedy is "rewrite \"We\"": it names the sentence's first word. Route: fix item, and C41 in a change request.

## Counts

| Severity | Count |
|---|---|
| critical | 0 |
| error | 6 |
| warning | 7 |
| info | 3 |
| total | 16 |

| Route | Count |
|---|---|
| fix item | 13 (findings 1 to 11, 14, 16; the C41 part of 16 is a change request) |
| change request | 2 (findings 12, 13) |
| chapter 9 | 1 (finding 15) |
| test defect | 0 (F15.vh's was fixed in f68ef8d during the review) |

TDD in two layers (CR-14): each package has Go tests, and most contract errors that the items touched have one. These have none: C18 e1 and e3 (finding 4), C29 u8 (finding 2), C21 u9 (finding 8), C32 u5 when findings also refuse (finding 5), and C34 e2 (only the case UC11.f2).
