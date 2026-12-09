# Wave 4 review

Scope: `git diff a816bd8f HEAD -- se/ ':!se/tests/cases'` (fix-G, fix-H, fix-I, E4.b2, E9.b7). All suites pass: `go test ./...`, `SE_REAL=1` for `internal/io`, TestCases in memory (0.08 s) and `SE_MODE=real`; `go vet` is clean. The block lists of C36 to C40 hold outside `internal/io` and `cmd/se`. No package-level mutable state is left. Reproductions used the built binary on scratch repositories under the scratchpad.

Checked and found right: MCP 2025-11-25. The server negotiates the version, answers -32700, -32600 and -32602 without an id where it cannot read one, rejects batches and a null id, gives `isError` results for refusals and bad `args`, and makes every tools/call the agent's (`se config set` over MCP is refused). The lock, `Head` and the op-log format line also read right. Release refusals on another branch now come first.

Vale: a real Vale 3.9.1 (release download) was run against the adapter. Alerts parse correctly (`Line`, `Check`, `Message`, `Match`, `Action`; exit 1 with alerts, `{}` and exit 0 for nothing). The runtime-error path does not match: see finding 5.

## Findings

1. **error.** A release honours a chat setting for se-007 and for the settings findings. Where: `se/internal/checks/findings.go:182` (`Apply` reads the levels with the caller's chat), called at `se/internal/land/release.go:85`. Reference: C32 "it reads the project layer and the defaults only ... so a rule switched off or lowered in a chat cannot hide a finding (Q9)". C04: "A release ignores the chat layer (Q9)". CR-7 G4 and G11. What the code does: the person types `/se-config set rule.se-007.on false` in chat c1, then runs `SE_CHAT_ID=c1 se release` in a project with `x.rb`. The release closes the open se-007 finding and offers the tag. Its report says "tests not run: ruby ... chat settings: ignored". Without the chat it refuses with se-007. A chat `rule.se-007.level = "info"` would hide the finding the same way. Route: next-wave item. Also a test defect: no case shows a chat setting is ignored for se-007.

2. **error.** The guard reads some write targets against the wrong folder. It allows these writes outside the repository and does not log them. Where: `se/internal/checks/shell.go:160` (`expand` leaves `~` as it is) and `se/internal/checks/guard.go:353` (`strip` drops `env -C` and `sudo -D` without changing the folder). `git -C <dir>` is not followed either. Reference: C29 (CR-7): "A write outside the repository -> allowed when it is in the harness's own folders ... or the temp folder; else refused". The E6 principle also lists `git -C` among the target forms. What the code does: with `HOME=/root`, the guard allows `echo x > ~/.ssh/x`, `cp a ~root/x`, `env -C /etc touch x`, `env --chdir=/etc touch x`, `sudo -D /etc touch x` and `git -C /etc init`, all with exit 0 and no op-log line. `echo x > $HOME/.ssh/x` is refused (Q16). Route: next-wave item.

3. **error.** A step target answers "up to date" for a step that never ran. Where: `se/internal/app/target.go:46` and `:54`. The input hash is logged with the "run" answer, which only tells the integrator what to write. Reference: E4 principle "A step target reruns only when the hash of its input names and contents changed". C42: "A step is done when a checkpoint commit with its `SE-Step:` trailer exists". What the code does: in a new project, `se 6.1` answers "run (inputs ch6/goals.md)" and the second `se 6.1` answers "up to date", while `se state` says "no steps done; next: kickoff". `se kickoff` (no inputs) is "up to date" from its second call for good. `se 6.1` also runs while its input step is not done: the missing input is hashed as "ch6/goals.md missing". Route: next-wave item. Also a test defect: `TestStepTarget` (`se/internal/app/app_test.go:373`) and case E4.b2 assert "up to date" after a bare answer, with no checkpoint between.

4. **error.** A checkpoint commits the person's files in any folder that the owner table names, with any step. Where: `se/internal/state/checkpoint.go:48` and `:93` (`elementOnly`), over `se/internal/io/files/files.go:19`. That table lists SE's own source folders: `cli/`, `checks/`, `hooks/`, `land/`, `learn/`, `testsel/`, `install/`, `templates/`, `rules/`, `skills/`, `agents/`, plus `.gitignore`, `process/` and `apm.lock`. Reference: C02 errors "A file outside the step's owned paths -> refused, with the path and its owner". C02 (CR-7 G8) allows only "AGENTS.md, `.se/corrections.toml`, `docs/decisions/`". What the code does: with `ch6/goals.md` and the person's `cli/main.go` changed, `se checkpoint --step kickoff` gives "committed ...: step kickoff (2 files)" and the commit holds `cli/main.go`. Route: next-wave item.

5. **warning.** The Vale runtime-error path breaks the one-line answer and names the wrong remedy. Where: `se/internal/checks/vale.go:91`. The remedy is set at `se/internal/checks/check.go:233`. Reference: C43 "one line of cause and remedy". C38 "Program missing -> ... se install --repair" covers only a missing program. What the code does: real Vale 3.9.1 with no `.vale.ini` exits 2. Its stderr is `{"Code":"E100","Text":"E100 [.vale.ini not found] Runtime error\n\nno config file found\n\nExecution stopped with code 1."}`. `se check docs/a.md` then gives a se-001 cause of four lines with "E100 E100". The remedy "se install --repair" does not fix a missing config. Route: next-wave item. Also a test defect: `TestValeDidNotRun` (`se/internal/checks/vale_test.go:77`) uses an invented stderr: a Text without the code and with no line breaks.

6. **warning.** No element writes a Vale configuration. Every Markdown file of an SE project is therefore se-001 ("vale did not run") once Vale is installed. Because a release refuses any warning, every project with prose is blocked until the person switches se-001 off. Where: `se/internal/checks/vale.go:47` runs Vale in the repository root. Nothing writes `.vale.ini` or `styles/` (`se new` writes `se.toml` and `.gitignore` only). Reference: E6 owns `styles/` and buys "Vale 3.x". F32 "Vale and the word rules". No contract names the config file or its owner. Route: change request.

7. **warning.** After a tool call, Vale never runs on the changed Markdown file. Where: `se/internal/checks/check.go:205`. `After` calls `checkFile`, which reads only `fileRules`, not `prose`. Reference: C29 "After a tool call: findings on the changed file, passed to the agent". E6 behaviour: "a prose file changed -> Vale and the word rules in the background". F10: within 1 minute. What the code does: a PostToolUse `Write` of `docs/a.md` with two Vale alerts answers nothing, exit 0. `se check docs/a.md` reports both. Route: next-wave item.

8. **warning.** `After` logs "unguarded: <tool>" for every post-tool event that is not Write, Edit or MultiEdit. That includes every Bash call the pre-tool guard read in full. Where: `se/internal/checks/check.go:197`. Reference: C29: "A tool call the guard does not read ... allowed and logged 'unguarded: <tool>'". C31: the retro counts the log. What the code does: a PostToolUse for `ls` adds "after Bash allowed unguarded: Bash", and each Read is logged twice (pre and post). The unguarded counts the retro reads become wrong. Route: next-wave item.

9. **warning.** The shell guard refuses a write to any file named `se.toml`, and to any `.se/sessions/`, at any depth and outside the repository. Where: `se/internal/checks/guard.go:623`. Reference: C04 and C13: the settings are the marker file `se.toml` in the repository root and `.se/sessions/`. What the code does: `echo x > /tmp/other/se.toml` in Bash is refused (C04), but the Write tool on the same path is allowed. `docs/examples/se.toml` is refused too. These are false refusals, which C29 asks to count. Route: next-wave item.

10. **warning.** Writing programs that the E6 design lists as read are only unguarded. Where: `se/internal/checks/guard.go:441` (`writers`). The `notBuilt` list (curl, wget, find, tar, unzip) was dropped without adding these programs. Reference: E6 principle: target forms "-C, -d, -o, of=, sed -i, find -delete, git -C". C04 error: "Any other write to `se.toml` or `.se/sessions/` (shell, Write, Edit) -> refused". E6: "A link to outside ... refused". What the code does: `curl -o se.toml http://x`, `find . -name se.toml -delete`, `tar xf a.tar` and `unzip -o a.zip` are allowed and logged as unguarded. `ln -s /etc/passwd p2` is allowed as a write inside the repository. Route: next-wave item.

11. **warning.** In a foreign project, session start tells the agent "SE stays out of this project". The guard refuses every write the agent makes there. Where: `se/internal/state/config.go:242` against `se/internal/checks/guard.go` (`write`: "foreign project: a write to a.txt"). Reference: CR-7 G3 and its open question for the person. F13. What the code does: in a plain Git repository, a Write of `a.txt` and `echo hi > a.txt` are refused (exit 2). The session start says SE stays out. Route: change request (answer the open question of CR-7; until then the two must say the same).

12. **warning.** Test defect: the Vale tests rely on fields that Vale 3.9.1 does not write. Where: `se/internal/checks/vale_test.go:16`. The `"Suggestions": ["the"]` field gives the remedy `replace "teh" with "the"`. Reference: C38 "the adapter of a program turns its output into SE's types". What the code does: real Vale 3.9.1 writes no `Suggestions` for a spelling alert (`Action` "suggest", Params ["spellings"]), so the remedy is `rewrite "Teh"`. Its "edit" action (Params ["truncate", " "]) is not covered at all. The tests pass on a shape the real program does not give. Route: test defect.

13. **note.** The shell parser ends a subshell at `)` but keeps its `cd`. Where: `se/internal/checks/shell.go:104` with `cd` in `guard.go`. Reference: E6 principle "tracks `cd`". What the code does: `(cd /tmp); echo x > se.toml` is refused as "a write to /tmp/se.toml". The refusal holds only because of finding 9. A relative target after such a line is judged against the wrong folder. Route: next-wave item.

14. **note.** A refused `se raid close` still makes the `docs/` folder. Where: `se/internal/io/files/real.go:110` (`target` runs `MkdirAll` before `Update` calls `change`). Reference: C43 "a refusal ... changes nothing". What the code does: in a project without a register, `se raid close R1 --reason x` refuses (exit 2) and leaves an empty `docs/`. Route: next-wave item.

15. **note.** The harness version comes only from transcript entries already written, so a new chat's session start logs "unknown". Where: `se/internal/io/harness/harness.go:251`. Reference: CR-7 G6 and C25 "logs ... the harness name and version". What the code does: at a SessionStart with source "startup", the chat has no entry yet. No test covers a new chat; the fake reads `Chats`. This is not reproduced against a live Claude Code. Route: change request (G6 picked a source that is empty when C25 needs it).

16. **note.** A project component is listed but cannot run. The manifest reader is not TOML. Where: `se/internal/app/app.go:157` (`se fmt` for `registry/fmt.toml` answers "se: not implemented: fmt", exit 3) and `se/internal/app/registry.go:78`. A trailing `# comment` makes a manifest "left out". Reference: E4 behaviour "a project component (an accepted tool proposal, F24) -> read next to the installed ones". C41 `registry/` component/1. The schema (name, kind, group, help, inputs, outputs, needs) says nothing about how a project tool runs, and the code had to guess. Route: change request.

17. **note.** `se retro` refuses for missing Copilot telemetry only when Copilot is the only harness found. Where: `se/internal/learn/retro.go:59`. With Claude Code and Copilot both installed, the Copilot chats are left out without a word. Reference: C31 "A retro reads the transcripts of every chat of the project". E9 behaviour "no transcripts -> a message that names the missing setting". Route: next-wave item.

## Counts

| Severity | Count |
|---|---|
| error | 4 |
| warning | 8 |
| note | 5 |
| total | 17 |

| Route | Count |
|---|---|
| next-wave item | 12 (findings 1 to 5, 7 to 10, 13, 14, 17) |
| change request | 4 (findings 6, 11, 15, 16) |
| test defect | 1 (finding 12) |

Findings 1, 3 and 5 also carry a test defect, which is not counted above.

## Routing (integrator)

Fix items (code) before the gate, errors first:
- fix-J: findings 1, 2, 3 (with CR-8 H1), 4 (only the CR-7 G8 files outside the step's paths).
- fix-K: findings 5, 6 (H2), 7, 8, 9, 10, 11 (H3), 12 (package test: the Vale fields of Vale 3.9.1), 13, 14, 15 (H4), 16 (H5), 17.
Change request CR-8 (changes/CR-8.md): findings 3, 6, 11, 15, 16; one design question for the gate (finding 4: plain folder names).
