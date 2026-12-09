# Review of wave 3 (b9e3c8c2..321ee4b0, se/ without tests/cases)

Reviewer: wave 3 reviewer, who did not build the code. Base: ch6/contracts.json, ch6/designs.json, ch6/pages/E*.html, CR-5, CR-6.
Runs: `go vet ./...` clean; `go test ./...` pass; memory cases 162 pass, 7 skipped (2 real-only, 5 not built); `SE_MODE=real` 164 pass, 4 not built; `SE_REAL=1` I/O suites pass.
Reproductions use the built binary on scratch repositories under /tmp/claude-0/s/981698735592/scratchpad.

## Findings

1. **error**. Where: se/internal/app/mcp.go:117-137, se/internal/state/config.go:21, se/internal/checks/guard.go:122. Reference: C04 error 2 "An agent runs `se config set` -> refused by the hook guard (C29)"; C33 "applies a change only from a typed-command event"; C28 "se mcp -> the same tools as an MCP server". What the code does: `tools/call` runs any command through `Run` with the environment of the MCP server process. The harness starts that process, not a shell call of the agent, so it has no `SE_CHAT_ID`, and `Caller` answers "person". The guard answers "not implemented" for MCP tool events, so nothing refuses. Reproduced: `tools/call config ["set","rule.doc-003.on","false","--project","--reason","agent wants"]` answered "set for the project; committed; logged" and made commit "settings: rule.doc-003.on = false". So an agent changes project settings through its normal tool list. Route: next-wave item (a call through `se mcp` is always the agent's).

2. **error**. Where: se/internal/checks/check.go:163-170, se/internal/land/release.go:62-63. Reference: C32 use 1 (the release report and "Tag? [y/N]"); F16. What the code does: the release checks every Markdown file of the tree with Vale. When Vale runs, reading its findings answers `ErrNotImplemented`, so `se release` answers "se: not implemented: release" (exit 3). When Vale is missing, se-001 is an open warning, so the release refuses. Reproduced with a project that holds only `README.md`: with a stand-in `vale` on PATH exit 3; without it "no tag: 1 open finding: se-001 warning in README.md". A project with any prose file cannot be released. C32.u1, C32.e1 and TestReleaseTags pass only because their trees have no Markdown file or the machine has no Vale. Route: next-wave item.

3. **error**. Where: se/internal/testsel/testsel.go:83-90 and 112-116, se/internal/land/release.go:65-68, 89-92, 97. Reference: C19 error 1 "its tests run in the release suite (R4)"; F16 "tag only after the confirm with no open warning"; the rule "a release refuses any warning". What the code does: in the release suite, a language with no runner (Rust) and a runner that did not run (no `go`, `go list` failed) are notes. The release prints them as warnings and still tags. The tag record says "passes: all checks, release suite (no tests)". Reproduced: a project with `Cargo.toml` and `src/lib.rs`: "tagged v0.1.0" with "se: warning: no test runner for rust: its tests did not run". Tests that a landing skipped with the promise of the release suite never run before a tag. Route: next-wave item.

4. **error**. Where: se/internal/io/files/files.go:89-133 (`where`, `rel`), se/cmd/se/main.go:36, se/internal/checks/guard.go:114-117, se/internal/checks/check.go:149-151. Reference: E6 design "Targets are resolved through symbolic links; the repository root ... count as inside"; C36 `files.rel`. What the code does: the repository root comes from `git rev-parse --show-toplevel`, which resolves symbolic links; `Rel` compares the event's path as text. Reproduced: with `cwd` and `file_path` under a symbolic link to an SE project, a Write to `notes/a.md` is refused "is outside the repository" (exit 2). The same happens for every Write and Edit when the project path holds a link (macOS `/tmp` and `/var`, a linked home folder), and PostToolUse then checks nothing. Route: next-wave item.

5. **warning**. Where: se/internal/checks/check.go:40 and 67. Reference: C17 use 1 "se check ch6/contracts.json"; the wave 3 item "subfolders". What the code does: a relative path is taken from the repository root, not from the working folder. Reproduced in `ch6/`: `se check contracts.json` and `se check ./contracts.json` answer "se: not implemented" (exit 3); `se check ../x` would be refused as outside. A missing or misspelled path also answers "not implemented", not a refusal with the cause. Route: next-wave item.

6. **warning**. Where: se/internal/checks/shell.go:69-76, se/internal/checks/guard.go:204-218. Reference: C04 error 3 (writes to the settings area); C29 "Each refusal is logged with its rule, so the retro can count the false ones". What the code does: `split` keeps the target of `<` with the redirects, and `line` treats every redirect target as a written file. Reproduced: `cat < se.toml` and `wc -l < .se/sessions/c1.toml` are refused "a write to se.toml changes the settings outside se config". `cat <<'X'` and `diff <(...)` answer "not implemented". Route: next-wave item.

7. **warning**. Where: se/internal/io/git/real.go:208-227 (`Changed`, `Files`) and `Untracked`. Reference: C37 "porcelain output where it exists"; C17 use 3 and C32 (check the whole release tree). What the code does: `ls-tree`, `diff --name-only` and `ls-files` run without `-z` or `core.quotePath=false`, so git quotes a path with non-ASCII bytes (`"\303\244/contracts.json"`). Reading that path fails as not found and the file is left out silently. Reproduced: `ä/contracts.json` with a des-004 error: `se check --all` says "checked 2 files" and misses it; the release would tag with it. The landing check and the test selection miss such files the same way. Route: next-wave item.

8. **warning**. Where: se/internal/checks/check.go:82-93, se/internal/land/release.go:73-85. Reference: C32 error 1 "An open warning, error or critical finding -> no tag"; C05 "a checker closes its own finding when the cause is gone (CR-6 E5)". What the code does: the release reads every open finding, also on paths that are not in the release tree. A finding on a file that was deleted and never committed stays open: `se check --all` does not list the file, and `se check <path>` removes the finding but answers "not implemented". Reproduced: the release refused with "des-004 error in ch6/contracts.json:1" after that file was gone; the remedy names a file that does not exist. Route: next-wave item.

9. **warning**. Where: se/tests/cases/C17.json (C17.u3), se/tests/cases/C32.json (C32.u1). Reference: C17 use 3 and C32 crosses "chat settings: ignored ... a rule switched off or lowered in a chat cannot hide a finding (Q9)". What the test does: the setup sets the chat layer, but the run step has no `"by": "agent"`, so the call has no chat and reads no chat layer. C17.u3 passes without `--release`: reproduced, `se check --all` as the person gives the des-004 error; as the agent (`SE_CHAT_ID=c1`) it gives 0 findings, and only `--release` brings it back. C32.u1 checks a fixed text of the report. Route: test defect.

10. **warning**. Where: se/internal/app/app.go:40, se/internal/learn/bench.go:50 and 137-143. Reference: the rules "the memory suite is fast and never reads the real clock (C6, C40)"; C31 use 3. What the code does: `se bench` always runs `learn.Reference`, a fixed 2e9-step loop of about 2 s, and the app gives tests no way to replace it. In memory C31.u3 takes 2.5 s of the 2.57 s of the whole memory suite. Route: next-wave item.

11. **warning**. Where: se/internal/learn/raid.go:84, se/internal/guidance/correct.go:61, se/internal/app/app.go:165-174 (`failed`). Reference: C43 use 2 (a missing input is a refusal, exit 2) and use 4; C41 error 1 "A file without a format line ... -> error finding"; CR-6 E1 (a landing reads every critical finding). What the code does: `se raid add` on a `docs/raid.md` without front matter answers "se: critical" (exit 1) and keeps se-006 critical "se raid". That finding blocks every landing until `se raid add` works again. Reproduced with a hand-written register: exit 1, then "2 open (1 critical, 1 error)". `se correct` has the same path for `.se/corrections.toml`. Route: next-wave item.

12. **warning**. Where: se/internal/land/release.go:62-92. Reference: C43 use 2 ("an unknown name ... changes nothing"); the rule that a refusal leaves no state changed. What the code does: the release runs the checks of the whole tree and the whole test suite, writes `.se/findings.json` and `.se/results/<tree>.json`, and only then refuses "not on main: a release tags main". Reproduced on a work branch: refused, with a new results file. Route: next-wave item (check the branch before the work).

13. **warning**. Where: se/internal/checks/guard.go:122 and 129, se/internal/checks/check.go:144, se/internal/cli/answer.go:117-118. Reference: C29 use 1 "Before a tool call: allow, or refuse"; C43 use 7 (stand-in exit 3). What the code does: every tool call the guard does not read gets "se: not implemented: hook PreToolUse" and exit 3: Read, Grep, Task, MCP tools, PostToolUse on Bash, and Bash lines with `mkdir`, `cp`, `rm`, a here-document or a subshell. For Claude Code exit 3 is a hook error shown on each such call. For a tool with nothing to guard (Read, Grep), "not built" is the wrong answer. Route: change request (C43 use 7 for hook answers: allow and log instead of exit 3).

14. **note**. Where: se/internal/app/mcp.go:16, 53, 138. Reference: C28 standard "MCP"; JSON-RPC 2.0. What the code does: it offers 2025-06-18 and older; the current MCP specification is 2025-11-25 (negotiation still works, with the older version). Valid JSON that is not a request object (an array, a message with no `method`) gets -32700 "parse error" or -32601 instead of -32600 "Invalid Request". Route: next-wave item.

15. **note**. Where: se/internal/app/app.go:36-69, se/internal/app/mcp.go:100-110. Reference: C28 use 2 "the steps and tools from the component registry"; E4 design "A component declares name, kind, group, help, inputs, outputs and needs. One generator writes the CLI, ... and the MCP tools from it"; C41 `registry/` (component/1). What the code does: the tools are a table in the code, and every MCP tool takes one free `args` string array; no component declaration is read. Route: next-wave item.

16. **note**. Where: se/internal/state/config.go:238-278 (`Start`). Reference: C13; F13 "foreign project -> state from nothing, no commits, house rules first"; F14. What the code does: in a foreign repository the session start gives the agent "no steps done; next: kickoff Kickoff" and a warning about `CLAUDE_ENV_FILE`. Reproduced in /home/user/SE (no `se.toml`). The context steers the agent to SE's process in a project that has its own rules. Route: next-wave item.

17. **note**. Where: se/internal/learn/oplog.go:129-150 (`write`). Reference: C06 "Append-only lines"; C41 use 1 "a first line `# format: op-log/1`". What the code does: it reads the log, then appends the format line when there is none, outside any lock. Reproduced: 40 parallel first calls left two format lines in 1 of 15 runs; another order can put a data line first. Route: next-wave item.

18. **note**. Where: se/cmd/se/main_test.go:50-90. Reference: the wave 3 item "no global state" (rule: no global mutable state). What the test does: it flags exported tables only. Unexported package-level maps and slices remain: se/internal/checks/guard.go:41-66 and 386-390, se/internal/checks/check.go:228 and 246, se/internal/checks/findings.go:52, se/internal/app/app.go:230, se/internal/io/harness/harness.go:29, se/internal/io/git/real.go:104; `cli.Stub` (se/internal/cli/answer.go:81) is an exported variable of a struct type. None is changed now; nothing stops a change. Route: test defect.

19. **note**. Where: se/internal/io/files/real.go:141-166. Reference: C40 block list (`time.Now`, `time.Since`, `time.Sleep`); C36 "parallel hooks lose nothing". What the code does: the lock reads the real clock and sleeps, outside the clock module. A lock older than 10 s is removed; two waiters that both see it stale can both remove and take the lock, and `unlock` removes whatever lock file is there. Route: next-wave item.

20. **note**. Where: se/internal/checks/check.go:236-249. Reference: CR-6 E3 and C05 list SE's own rules se-001 to se-005; C43 use 4 "a critical finding (F10)" names no rule. What the code does: it adds rule se-006 for SE's own failure, with a command ("se raid") as its path. The code had to guess. Route: change request (name se-006 and its path form in C05).

21. **note**. Where: se/internal/io/harness/harness.go:154-155 and 209. Reference: C25 use 1 "logs the SE version and the harness name and version (C06)"; C39. What the code does: it takes the harness version from `CLAUDE_CODE_VERSION`. No contract, recording or case names this variable, and the recorded events carry no version (C25.u1 note), so the log may always say "unknown". Route: change request (C39 to name the source of the harness version).

22. **note**. Where: se/internal/checks/guard.go:113-117. Reference: E6 design "write outside the repository -> refuse"; Q16 (SE's own writes may use the temp folder). What the code does: as designed, it refuses every Write and Edit outside the repository, also outside any repository and in a foreign project (reproduced: exit 2 for `~/.claude/plans/p.md` and for a folder with no git). The harness writes its own files with these tools (for example Claude Code plan files under `~/.claude/plans/`), and the temp folder is refused too. Route: change request (allow the harness's own folders and the temp folder).

23. **note**. Where: se/internal/testsel/golang.go:34-44, se/cmd/se/main.go:40. Reference: C19 standard "`go test` with `go list -deps`". What the code does: `go list ./...` runs in the repository root. A Go module in a subfolder (as `se/` in this repository) gives "go tests did not run" at every `se test` and landing. Route: next-wave item.

24. **note**. Where: se/internal/guidance/correct.go:50, se/internal/guidance/explain.go:15-24. Reference: C08 "proposed check: gen-001" and notes "A correction becomes a check, so E6 reads it"; C27 error 1 "explain works from the next step on". What the code does: `se correct` proposes no check and E6 reads no correction. No element writes `.se/load-ledger`, so `se explain` refuses in every session and its remedy never comes true. Route: next-wave item.

25. **note**. Where: se/internal/checks/guard.go:45 and 639-650. Reference: C04 error 3 "Any other write to `se.toml` or `.se/sessions/` (shell, Write, Edit) -> refused by the hook guard (C29)". What the code does: `git checkout HEAD~1 -- se.toml` and `git restore --source=HEAD~1 se.toml` are known git commands and are allowed without a log line. The se-004 hash check finds the change later. Route: next-wave item.

## Counts

| Severity | Count |
|---|---|
| error | 4 |
| warning | 9 |
| note | 12 |
| total | 25 |

| Route | Count |
|---|---|
| next-wave item | 19 |
| change request | 4 |
| test defect | 2 |

## Routing (integrator)

Wave 4 fix items (code), errors first:
- fix-G: findings 1, 2, 3, 4 (MCP calls are the agent's, CR-7 G1; reading Vale's findings so a project with prose can be released; se-007 stops the tag, G4; symbolic links in the repository path).
- fix-H: findings 5, 6, 7, 8, 11, 12, 13 (G2), 22 (G3) (relative paths from the hook cwd; guard logging; porcelain git output; release closes fixed findings; missing inputs are refusals; a refused release changes nothing).
- fix-I: findings 10, 14 to 21, 23 to 25 (bench reference task through the clock port so the memory suite stays fast; MCP protocol version 2025-11-25; registry-backed list; foreign-project start; op-log append; unexported globals; lock timing through the clock port; se-006 per G5; harness version per G6; go list scope; correction checks; remaining guard forms).
Change request CR-7 (changes/CR-7.md): findings 13, 20, 21, 22 and the wave 3 notes. Test defect (finding 9): CR-7 G11.
