# Wave 1 review

Scope: `git diff 2c27b676 HEAD -- se/` (23 files). Reference: ch6/contracts.json, ch6/designs.json, ch6/pages, the
wave 1 cases. All 29 wave 1 cases pass in memory. In real mode 28 pass and 1 is skipped (finding 24). `go vet` is
clean. Paths below are under `se/`. The scratch runs used the built `se` binary on temporary repositories.

## Findings

1. **error**: `se land` loses uncommitted work and checks the working tree, not the merged tree.
   - Where: internal/land/land.go:63-71, land.go:102 (`Changed(base)`).
   - Reference: C18 errors: "merge locally first, then check the merged tree (K7.4)". E8 behaviour: "merge breaks a test -> refused (the merged tree is tested)". The doc comment on `Land` says a refusal leaves the work branch checked out as it was.
   - What the code does: there is no clean-tree check. `Checkout(main)` keeps local changes. `Changed(base)` diffs main against the working tree and adds untracked files. So uncommitted content gets checked, and on success it is carried onto main without being committed.
   - Repro: a staged change that made a file equal to main's version. After the refusal, the change was gone from both the index and the working tree. It survives only in the orphaned merge commit.
   - Route: next-wave item. Refuse a dirty tree before the checkout, with cause and remedy. Check the committed merged tree.

2. **error**: a commit takes unrelated files.
   - Where: internal/io/git/real.go:75 (`git add -A`); internal/state/config.go:111; internal/state/checkpoint.go:98.
   - Reference: C02 uses: each element "leaves them uncommitted" and the commit goes through E2 per step. C41 says `.se/op.log` and `.se/sessions/` are local and ignored by Git.
   - What the code does: `/se-config set ... --project` committed a `wip` file of the person (`unrelated.txt`) and `.se/op.log` together with `se.toml` (repro on a real repository). `Checkpoint` checks `Changed` first and then runs `add -A`, so a file written in between is also taken.
   - Route: change request. C37 `git.commit(message, trailers)` takes no paths. Add the paths to commit. Then a next-wave item: commit only `se.toml`, or only the step's owned paths.

3. **error**: `config set --project` drops committed settings.
   - Where: internal/state/config.go:96-101.
   - Reference: C04 error 4 says a layer changed outside `se config` "is not used until the person sets it again". It does not say the other keys are erased.
   - What the code does: when `se.toml` has an uncommitted hand edit, `read` gives no keys. `set` then writes a file with only the new key and commits it. Repro: a committed `rule.doc-003.on = false` was removed without a word.
   - Route: change request. Say what "sets it again" keeps; the proposal is to start from HEAD's `se.toml`. Then a next-wave item.

4. **error**: `se checkpoint` is refused as soon as SE has written any local file.
   - Where: internal/state/checkpoint.go:85-94.
   - Reference: C41: local files (`.se/op.log`, `.se/sessions/`, `.se/findings.json`) are "ignored by Git". E2 behaviour: `se new` writes `.gitignore`.
   - What the code does: no `.gitignore` exists unless `se new` wrote it, and `se new` is not built. After one `/se-config set`, `se checkpoint --step kickoff` answered "`.se/op.log` is outside the owned paths of step kickoff; its owner is E9 Learning; remedy: ... move it into ch6/goals.md" (exit 2). The remedy makes no sense.
   - Route: next-wave item. Leave the C41 local paths out of the step check and the commit. Also a test defect: the git fake has no ignore rules, and no case has an `.se/` file present before a checkpoint.

5. **error**: stale and foreign findings block every later landing.
   - Where: internal/checks/findings.go:54-58; internal/checks/check.go:203-206.
   - Reference: C05: open findings are the current state. The comment on `Blocking` says "A deleted file has no findings".
   - What the code does:
     - `checkFile` returns on `ErrNotFound` before `keep`, so a deleted file's findings are never removed.
     - `Blocking` also returns every open finding in `.se/findings.json`, including findings on files the landing does not touch, and it checks untracked files.
   - Repro: an untracked `scratch/contracts.json` refused the landing. After it was deleted, the landing stayed refused with the same finding.
   - Route: next-wave item.

6. **error**: E2 commits on the default branch.
   - Where: internal/state/checkpoint.go:98; internal/state/config.go:111.
   - Reference: C02 crosses: "Only E2 commits on the work branch; only E8 writes the default branch and tags (C18)."
   - What the code does: neither `Checkpoint` nor `set --project` checks the branch. The repro committed `settings: ...` directly on `main`. This skips the landing gate.
   - Route: next-wave item. The refusal text is a gap, because C02 lists no error for it.

7. **warning**: the push guard can be bypassed in forms it can read, and these are not even logged.
   - Where: internal/checks/guard.go:216 (exact `--no-verify` only), guard.go:134-145 (assignments dropped unread), guard.go:41 (`config` known), guard.go:37 (`sort`, `uniq` read-only).
   - Reference: C29 uses 2 and 3; C04 error 3 (writes to `se.toml` refused).
   - Commands that came back as allowed (exit 0) with no log line:
     - `git push --no-verif ...`: git accepts unique long-option prefixes; verified, the pre-push hook did not run.
     - `GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath ... git push`
     - `git config core.hooksPath /dev/null`
     - `sort -o se.toml x`
   - Route: next-wave item.

8. **warning**: an unknown hook payload answers exit 3 and is not logged.
   - Where: internal/app/app.go:86-87.
   - Reference: C29 error 1: "allow and log 'unknown hook payload'". internal/io/harness/harness.go:19 says "The caller allows and logs it".
   - What the code does: it returns `cli.Stub`. Claude Code shows "se: not implemented: hook PreToolUse" as a hook error, and nothing is logged.
   - Route: next-wave item. Case C29.e1 is wave 3, so the stand-in is allowed for now, but the code contradicts the harness module's comment.

9. **warning**: findings and warnings from a hook do not reach the agent.
   - Where: internal/cli/answer.go:84-92; internal/io/harness/harness.go:68-78.
   - Reference: C29 use 6: "findings on the changed file, passed to the agent". C29 use 5: "allowed with a warning". C43 use 5: "as additional context".
   - What the code does: the context goes to plain stdout with exit 0. For PreToolUse and PostToolUse, Claude Code shows plain stdout only in the transcript view. The model gets it only through `hookSpecificOutput.additionalContext` JSON (or exit 2 on stderr).
   - Route: next-wave item, and a test defect. C29.u6 passes because it only checks that stdout contains "des-004".

10. **warning**: SE writes in a foreign project.
    - Where: internal/state/config.go:89-105 (chat `set`); internal/guidance/decide.go:62; internal/checks/check.go:156 (`prose` keeps findings with no mode check).
    - Reference: C13 notes: "Every writer in SE asks for the mode first". E2 constraint: "Every write asks C13 first".
    - Repro: in a plain git repository, `se config set ...` wrote `.se/sessions/c1.toml` and `.se/op.log`, and `se decide` wrote `docs/decisions/0001-use-x.md`.
    - Route: next-wave item.

11. **warning**: the landing line reports tests and checks that were not run.
    - Where: internal/land/land.go:113-119.
    - Reference: C18 use 1 ("tests 34/34 (selected)"). C10 names E8 as the user of `results_for`.
    - What the code does: `Land` never calls `ResultsFor`. It prints `tests n/n` where n is the number of selected tests, with no run. "checks 0 error" and "no error finding" are fixed text. Warnings from the checks are not shown.
    - Today `For` returns not-implemented for every language with a selector, so this is latent.
    - Route: next-wave item.

12. **warning**: refusal lines run over several lines.
    - Where: internal/land/land.go:38, 64, 85; internal/io/git/real.go:39-50.
    - Reference: C43 crosses: "one line of cause and remedy (Q5)".
    - What the code does: git's multi-line stderr is pasted into the cause. Repro: "se: refused: cannot check out main (error: Your local changes ...\n\tch6/contracts.json\nPlease commit ...); remedy: ...".
    - Route: next-wave item. Keep the first line, or join the lines.

13. **warning**: a failed push after a local landing is reported as a refusal.
    - Where: internal/land/land.go:84-87.
    - Reference: C37 error 1 (pass the remote's reason) and C43 (exit 2 = refused). C18 does not say what a push failure after the merge is. C26 says that for checkpoints "the checkpoint stays local", as a state, not a refusal.
    - What the code does: main has already moved, yet the answer is exit 2 "refused".
    - Route: change request. Proposal: a result with a warning, or its own kind.

14. **warning**: the op log is rewritten whole, not appended.
    - Where: internal/learn/oplog.go:33-46.
    - Reference: C06: "Append-only lines".
    - What the code does: it reads the file and writes it back in full. Hooks of parallel tool calls run at the same time, so lines can be lost. That also loses the `sha256` lines that C04 relies on, and a lost hash line makes a later `Logged` check fail.
    - Route: change request. C36 Files has no append operation.

15. **warning**: the chat and the caller come from environment variables that no contract defines.
    - Where: internal/io/io.go:101; internal/state/config.go:19-22; internal/land/land.go:54.
    - Reference: C04 (the chat layer), C18 (`SE-Chat-Setting` trailer, F11), C33.
    - What the code does: it reads `SE_CHAT_ID` and `SE_CALLER`. Nothing in SE or the harness sets them; only the test runner does (tests/memory_test.go:51, real_test.go:139). In a real session, `se land` run from a tool call sees no chat, so the merge commit names no chat setting. The agent's `se config set`, when the guard cannot read the form, is not refused by `Config`.
    - Route: change request. C39 needs an operation that gives the chat and the caller of a CLI call.

16. **warning**: a harness variable is read outside E10.
    - Where: internal/delegate/delegate.go:117, 131-139; cmd/se/main.go:24 copies the whole environment into `IO.Env`.
    - Reference: C39 notes, block list: "the harness environment variables (`CLAUDE_*`, `COPILOT_*`)".
    - What the code does: when the variable is unset, the check passes. C20 does not give the harness default.
    - Route: change request. Add a C39 operation for the spawn depth, and state the default.

17. **warning**: the default branch and the remote are fixed names.
    - Where: internal/land/land.go:19-21 (`main`, `origin`).
    - Reference: no contract names where the default branch comes from.
    - What the code does: in a repository whose default branch is `master`, `se land` fails as critical ("cannot read main").
    - Route: change request. Name the source, for example git's `origin/HEAD` or a setting.

18. **note**: chat settings are joined into one trailer.
    - Where: internal/land/land.go:60-61; internal/io/io.go:39.
    - Reference: C18 crosses shows one `SE-Chat-Setting: key=value` trailer per setting.
    - What the code does: it writes `SE-Chat-Setting: a=b, c=d`. The `map[string]string` trailers of C37 cannot repeat a key.
    - Route: change request on the C37 trailer type.

19. **note**: format checks do not follow C41.
    - Where: internal/checks/findings.go:46-48; internal/testsel/results.go:201-203; internal/state/setting.go:180-185.
    - Reference: C41: a newer major is refused with "findings/2 is newer than this SE reads; run RUNME --upgrade"; an older major is read; a file without a format line is an error finding. C10: "Result per test and input hash".
    - What the code does:
      - findings and results refuse any other value with "X is findings/2, not findings/1".
      - `se.toml` without `format` is accepted silently.
      - results/1 holds only totals.
    - Route: next-wave item.

20. **note**: the session-start line has no date.
    - Where: internal/state/config.go:174-197.
    - Reference: C33 use 4: "... (since 3 Dec, by the person: reason ...)".
    - What the code does: "since <date>" is missing. With no project setting it answers exit 3, so every session start shows a hook error.
    - Route: next-wave item, and a test defect: C33.u4 does not check the date.

21. **note**: C07 has a gap.
    - Where: internal/guidance/decide.go:22-47.
    - Reference: C07 error: "A decision with no options -> rejected: 'a decision names at least two options'".
    - What the code does: `se decide <title>` takes no options, so this error cannot happen there. The template writes placeholder options. The frontmatter line `format: madr/4` is invented; C41 names MADR 4.0 and no SE format line.
    - Route: change request. Say when the options check runs, and the format line of a decision.

22. **note**: the process model and the version are guessed.
    - Where: internal/state/checkpoint.go:15 (`Version = "7.2.0"`), checkpoint.go:41-47 (`defaultModel`), checkpoint.go:50-59 (`process/model.toml` answers not-implemented).
    - Reference: C42 (one model file); C03 notes: "the SE version is in the lock (C01)".
    - Route: change request. C42 should give the starting model of a new project, and C01 should say how E2 reads the version.

23. **note**: global mutable state and data held as code.
    - Where: internal/state/setting.go:33-36 (`defaults`, filled by `app.init` through `Declare`, app.go:44-48); internal/api/api.go:19 (filled by package `init`); internal/checks/guard.go:27 (`replaced`).
    - Reference: the functional-core rule. C29 use 5: "the map of replaced commands is data in `checks/`".
    - What the code does: `state.Setting` used without `app` has an empty schema, so every key is unknown. The replaced-command map is Go code.
    - Route: next-wave item. Pass the schema explicitly, and load the map as data.

24. **note**: real mode depends on the host machine.
    - Where: tests/real_test.go:137 (the host `PATH` is appended).
    - Reference: C21.e2 assumes "No harness is on PATH". C43.u4 assumes vale is missing.
    - What the code does: on this machine `claude` is on `PATH`. So C21.e2 got "not implemented" in real mode and was skipped, not run.
    - Route: test defect. Give the spawned binary a `PATH` with only the fakes and the tools it needs.

25. **note**: reading a setting can run git twice per hook call.
    - Where: internal/state/setting.go:186, 193-197.
    - Reference: C29 use 1 and the E2 budget: 0.2 s per hook.
    - What the code does: after a clone the op log is empty, so a committed `se.toml` with keys is "not logged". Every `Setting` call then runs `git diff` and `git ls-files --others`. `checkFile` calls `Setting` up to three times per rule, and the guard calls it once per replaced command. On a large repository this can exceed the budget.
    - Route: next-wave item. Read the layers once per call, and compare with HEAD only when the hash is unknown.

## Counts

- By severity: 6 errors, 11 warnings, 8 notes.
- By first route: 14 next-wave items (1, 4-12, 19, 20, 23, 25), 10 change requests (2, 3, 13-18, 21, 22), 1 test defect (24).
- Second routes: findings 2 and 3 also need a next-wave fix once their change request is decided. Findings 4, 9 and 20 also have a test defect.

## Routing (integrator)

Wave 2 fix items (code; the contract already says it). They go first in wave 2, errors first.
- fix-1: findings 1, 6, 12 (land and checkpoint: dirty tree refused before checkout; check the committed merged tree; E2 refuses a commit on the default branch; one-line refusals).
- fix-2: findings 4, 5 (C41 local paths out of the step check and the commit; findings on deleted and untouched files; untracked files out of the landing check; git fake ignore rules).
- fix-3: findings 7, 8, 9, 10 (guard forms; unknown hook payload allowed and logged; hook context as additionalContext; mode check before every write).
- fix-4: findings 11, 19, 20, 23, 25 (landing line from real results; C41 format checks; session-start date and no exit 3; schema passed explicitly, replaced map as data; layers read once).
- fix-5: finding 24 and the C21.e2 note (the real runner gives the spawned `se` a PATH the case controls).

Change request CR-5 (contracts, then cases): findings 2, 3, 13, 14, 15, 16, 17, 18, 21, 22, and from wave-notes.md: C06 read of the log, C37 date and author in log, C39 hook cwd, C33 error 2 against C43, C18 and E8 say landing runs no prose check, test defects E9.b6, C29.u6, C33.u4, a case with `.se/` files before a checkpoint.
