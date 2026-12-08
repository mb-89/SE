# Wave 2 review

Scope: `git diff f5e1de7b HEAD -- se/ ':!se/tests/cases'` (47 files). Reviewer did not build this code.
Test runs: `go test ./...` passes; `go test ./tests/ -run TestCases` passes 127 and skips 29 (all wave 1 and 2 cases
pass); `SE_MODE=real` passes 126 and skips 29; `SE_REAL=1 go test ./internal/io/...` passes; blockscan: 0 findings.
Reproductions used the built binary on scratch repositories outside /home/user/SE.

## Findings

1. **error**. `internal/state/config.go:227-253` (Start), `internal/io/harness/harness.go:99-112`,
   `internal/io/io.go:136-144`. Reference: C39 use 5, "Claude Code: the SessionStart hook writes `SE_CHAT_ID` to
   `CLAUDE_ENV_FILE`". Nothing writes it: the Harness interface has no operation for it and Start does not do it
   (the harness.go comment says it does). So `Caller()` is always "person" in real use. Effects: `Config` never
   refuses an agent (config.go:19-21); `se land` names no chat setting (land.go:66, F11); `se check` and the
   landing checks ignore the chat layer. Reproduced: a SessionStart hook with `CLAUDE_ENV_FILE` set left the file
   empty; the guard allowed `sh -c "se config set rule.des-004.on false --project --reason x"` (exit 0), and the
   same command then committed the project setting. Route: next-wave item.

2. **error**. `internal/checks/check.go:43-61` (After). Reference: C43 use 6 and C29, "findings after a tool call
   go to the agent as additional context". After passes `tool_input.file_path` unchanged to `checkFile`. Claude Code
   sends an absolute path, so `formatOf` matches nothing and `files.Read` refuses it as outside the repository.
   Reproduced: a PostToolUse Write of `<repo>/docs/changes/c1.md` (no format line) answered nothing; the relative
   path gave the se-002 finding. The Guard makes the path relative (guard.go:139); After does not. Route: next-wave
   item.

3. **error**. `internal/checks/findings.go:204-226` (keep, save), `internal/io/files/real.go:182-193`. Reference:
   C05 (open findings are one file), task rule on parallel hooks. Each finding update reads, changes and rewrites
   `.se/findings.json` with `os.WriteFile` (truncate, then write), with no lock and no atomic rename. Reproduced: 30
   parallel PostToolUse hooks, each on its own file with one se-002 error: 11 findings kept, 17 hooks answered
   "cannot check ... (.se/findings.json: unexpected end of JSON input)". Lost error findings can let a landing
   pass; a reader that meets a half-written file fails. Route: next-wave item.

4. **error**. `cmd/se/main.go:19-33`, `internal/checks/guard.go:139-150` (inRepo). Reference: C13 ("SE when the
   marker file se.toml is in the repository root"), C39 use 7 (each event carries `cwd`). The files and git modules
   take the process working folder as the repository root, and the guard takes the event's `cwd` as the root. No
   code asks git for the top level. Reproduced in a subfolder of an SE project: `se mode` says "foreign",
   `se checkpoint --step 6.1` is refused "foreign project". A PreToolUse Write of `<repo>/notes/a.md` with
   `cwd = <repo>/ch6` is refused "is outside the repository". Route: next-wave item.

5. **error**. `internal/state/config.go:126-141`, `internal/state/setting.go:272`. Reference: C06 error 1 ("the
   operation goes on"), C04. When the op log cannot be written, `set` writes the layer, answers "set for this chat"
   with a warning, but the hash is never logged. The next read sees a hash that the log does not name, skips the
   layer and reports a critical "changed outside se config". Reproduced with `.se/op.log` as a folder: after
   `/se-config set rule.tst-002.level warning`, `se config show` in that chat said "every setting is at its
   default" and findings.json held se-004 critical. The person's own change is not used. Route: next-wave item.

6. **error**. `internal/checks/findings.go:96-122` (Blocking), `internal/land/land.go:117`. Reference: C18 error 2,
   "An error or critical finding open -> refused (F26)"; C25, "only the landing and the release refuse while SE
   is down". Blocking reads only open findings whose path is in the changed files. SE's own critical findings sit
   on local paths (`.se/op.log`, `.se/sessions/...`), so they never block. Reproduced: with se-003 critical open
   ("op-log not written"), `se land` answered "landed ... no error finding". The rule "only findings of the changed
   files" (land_test.go:84) is in no contract and not in CR-5. Route: change request (decide which open findings a
   landing reads; include critical ones).

7. **error**. `cmd/se/main.go:31` (`harness.Real{}`), `internal/io/harness/harness.go:122-141`,
   `internal/learn/retro.go:46`. Reference: C39 use 3 (`harness.transcript(chat)`), C39 error 2. `TranscriptDir` is
   never set, so the real `Transcript` always answers "no session log" and `se retro` is always refused. Every
   recorded Claude Code event carries `transcript_path` (tests/events/claude/*.json); the adapter ignores it.
   Retro also asks for the caller's chat, which is empty for the person. C39.e2 passes because the real program
   can give no other answer. Reproduced with a transcript under `$HOME/.claude/projects/x/c1.jsonl`. Route:
   next-wave item.

8. **warning**. `internal/checks/guard.go:186-210, 263-336`. Reference: C04 error 3, "Any other write to `se.toml`
   or `.se/sessions/` (shell, Write, Edit) -> refused by the hook guard"; E6 principle (tracks `cd`, last argument,
   `-t`, `sed -i`). Only redirects, `sort -o`, `uniq` and the Write/Edit tools are read. Reproduced: `cp /tmp/x
   se.toml`, `mv x se.toml`, `tee se.toml`, `sed -i s/a/b/ se.toml`, `printf x | tee -a .se/sessions/c9.toml` and
   `cd .se/sessions && echo a > c9.toml` answer exit 3 ("not implemented"), which Claude Code does not block. Case
   C04.e3 checks only the Write tool. Route: next-wave item.

9. **warning**. `internal/state/setting.go:272, 282-286`. Reference: C04 error 4 (only an uncommitted change is
   flagged; a pull or checkout is not). A hand change to `se.toml` that is then committed is used and its finding
   closed. The guard allows `git commit -am`. Reproduced: `sed -i` on se.toml, then `git commit -am tweak`;
   `se config show` lists the new value as a project setting with no finding. The code cannot tell a pull from a
   local commit with no `SE-Setting:` trailer. Route: change request.

10. **warning**. `internal/state/setting.go:295-343` (settings, render), `internal/state/config.go:118-123`.
    Reference: C04 standard "TOML 1.0"; "only the person changes a setting". A set rewrites the whole layer from
    the parsed keys: comments, blank lines and table layout are dropped and the answer does not say so. Inline
    tables and multi-line arrays are misread. Reproduced: a committed se.toml with a `# why: ...` comment and
    `[learn]`/`[rule.tst-002]` tables lost both comments after `se config set work.max_workers 2 --project`.
    Route: next-wave item.

11. **warning**. `internal/state/status.go:228-230`, `internal/app/app.go:106-110`,
    `internal/state/checkpoint.go:28-31`, `internal/learn/oplog.go:65-79, 112-126`. Reference: C41 use 2, "A reader
    meets a newer major -> refused". A `process/model.toml` in `process/2` gives "se: critical: ...", exit 1, from
    `se state`, `se --list` and `se checkpoint`, not a refusal with exit 2. The op log reader and writer never read
    its format line: with `# format: op-log/2` first, SE appended op-log/1 lines to it. Both reproduced. Route:
    next-wave item.

12. **warning**. `internal/state/status.go:55-103`, `internal/state/checkpoint.go:120, 131-139`. Reference: C42, "A
    step is done when a checkpoint commit with its `SE-Step:` trailer exists and its owned paths existed in that
    commit". ReadStatus counts any commit with the trailer. Reproduced: two empty commits with `SE-Step: kickoff`
    and `SE-Step: 6.2` give "done: kickoff, 6.2" with no owned file in the tree. `se step done` checks the working
    tree, not a commit: with the output untracked it commits, and `se state` then shows the step open. Route:
    next-wave item.

13. **warning**. `internal/state/checkpoint.go:67-80` (onDefault). Reference: C02 error 4, "A checkpoint or a
    project setting on the default branch -> refused". When `DefaultBranch` fails, or HEAD is detached, the check
    lets the commit through. Reproduced: a repository whose one branch is `trunk` (no origin/HEAD, no
    init.defaultBranch) accepts `se checkpoint --step kickoff` on trunk, while `se land` refuses "no default
    branch". Route: next-wave item.

14. **warning**. `internal/app/app.go:85-90`, `internal/cli/answer.go:67`. Reference: C43 use 4, "SE failed ->
    ... exit 1, a critical finding (F10)". Only the Vale, op-log and settings paths keep a critical finding; every
    other `cli.Fail` (commit failed, model unreadable, findings unreadable) keeps none, so `se state` does not show
    it and the landing cannot read it. Reproduced: the "process/2" failure of finding 11 left no findings file.
    C43.u4 passes through the Vale path only. Route: next-wave item.

15. **note**. `se/tests/memory_test.go:52-53, 89`, `se/tests/real_test.go:126, 157-158`, `se/tests/cases/*.json`.
    Reference: C39 uses 3, 5 and 7. The runner gives SE what the product does not: a case run "by agent" sets
    `SE_CALLER=agent`, which no code reads (the harness suite asserts it is ignored); agent cases pass only because
    the chat step sets `SE_CHAT_ID`, which the product never sets (finding 1). Every case `file_path` is relative,
    and `tests/events/claude/` has no Write, Edit or PostToolUse recording (finding 2). No setup gives a transcript
    (finding 7). Route: test defect.

16. **note**. `internal/state/setting.go:188-203, 272-277`, `internal/state/status.go:113, 150-164`,
    `internal/learn/oplog.go:48`. Reference: functional core, I/O at the edge. Reading a setting, reading the state
    and appending a log line each write or close a finding through `api.Call`. Reads become writes of
    findings.json in every hook, which feeds the race of finding 3, and E2 reaches E6 through a string registry
    instead of a value it returns. Route: next-wave item.

17. **note**. `internal/app/app.go:54-57`, `internal/api` (Registry filled by `init` in app, checks, learn, state),
    `internal/io/files/files.go:19, 39`. Reference: no global mutable state. `commands` is changed in `init`;
    `api.Registry` is a package map written by five `init` functions; `files.Default` and `files.Local` (new) are
    exported mutable variables. Route: next-wave item.

18. **note**. `internal/checks/check.go:94`, `findings.go`, `setting.go:186`, `oplog.go:53`, `status.go:15`.
    Reference: C05, C04 (each rule declares its default level). The rule ids se-001 to se-005 are in no contract.
    Only se-002 has `rule.se-002.on/level` settings; se-003, se-004 and se-005 have fixed severities and no
    setting. Route: change request.

19. **note**. `internal/io/files/files.go:20`. Reference: designs.json "owns" of E2 (`process/`, `se.toml`,
    `.se/sessions/`, `docs/changes/`, `docs/handover.md`). The code adds `.gitignore` as owned by E2; the designs
    do not list it, so the iface check (C41 error 2) cannot see it. Route: change request.

20. **note**. `internal/state/config.go:235`. Reference: C25, "logs the SE version and the harness name and
    version". The log line has `harness=claude` and no harness version. Route: next-wave item.

21. **note**. `internal/state/config.go:87-88`. Reference: C43 ("an unknown name lists the closest names"), F33
    (correct only when one reading is certain). The remedy takes the first closest key and the person's value:
    `se config set x 1` gives "remedy: /se-config set rule.all.on 1", a command that would be refused.
    Route: next-wave item.

22. **note**. `internal/state/config.go:137`, `internal/app/app.go:87-88`. Reference: E4 comment "each command logs
    one line" (C06). `se config set` writes two op-log lines, one with the hash and one from Run without it.
    Route: next-wave item.

## Counts

| Severity | Count |
|---|---|
| error | 7 |
| warning | 7 |
| note | 8 |

| Route | Count |
|---|---|
| next-wave item | 17 |
| change request | 4 |
| test defect | 1 |

## Routing (integrator)

Wave 3 fix items (code; the contract says it), errors first:
- fix-D: findings 1, 2, 3, 4, 13 (chat id through CLAUDE_ENV_FILE at session start; absolute paths in After; findings.json written safely under parallel hooks; `se` from a subfolder finds the repository root; onDefault).
- fix-E: findings 5, 6 (with CR-6 E1), 7 (with CR-6 E9), 8, 9 (with CR-6 E2), 18 (CR-6 E3).
- fix-F: findings 10, 11, 12, 14, 16, 17, 20, 21, 22 (pure reads; op-log format; owned paths existed in the checkpoint commit; critical answers; no global state; harness version in the start line; closest names; one log line per command).
Change request CR-6 (changes/CR-6.md): findings 6, 9, 18, 19 and the wave 2 notes. Test defect (finding 15): in CR-6 E10.
