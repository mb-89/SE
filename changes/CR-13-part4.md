**CR-13 part 4: gaps found in the contract lines of C23 to C44** (9 Dec 2026)

State: open; the person reviews. The integrator folds this table into [CR-13](CR-13.md). Cases: `se/tests/cases/C23.json` to `C44.json`. Each answer is the simplest one that keeps the person's rules; the contract lines are changed in `ch6/contracts.py`.

## Part 4: the contract lines of C23 to C44, with the I/O modules' own suites (7.2)
| # | Unit | What is missing | Proposed answer | Chosen by |
|---|---|---|---|---|
| 401 | C23.u1 | `.claude/` and `.github/` name no folder: the project or the home. `RUNME setup install` runs with no project, and F10.ve already changes `~/.claude/settings.json`. | The harness files go to the home folder: Claude Code `~/.claude/` (`agents/se.md`, `skills/<name>/SKILL.md`, `settings.json` with the hooks of the session start and of the shell door before and after a tool call) and the MCP entry in `~/.claude.json`; Copilot its user folder. Runner: a `files` want `{home}/<path>` reads the scratch home. | agent |
| 402 | C23.e1 | No line says which harness version reads which file kind, so no fixture can name a version that does not read one. | The release names the first version of each harness that reads each file kind; the harness answers `--version`. Warning: "se: warning: claude 1.9.0 does not read skills (needs 2.0.0); remedy: update Claude Code". Runner: the setup step `{"fake": {"name", "version"}}`. | agent |
| 403 | C25.u1 | "then with the mode" gives no text for the mode. | The line "mode: SE". | agent |
| 404 | C25.u2 | The hook scripts and what they run are not named, so no case can make `se` missing or crashed. | The hook scripts run the installed `bin/se` (C01), next to part 5's #503 (the hook script and the pre-push hook). | agent |
| 405 | C27.u1 | The load ledger (C41, ledger/1) has no form, so no case can give `se explain` a ledger. | ledger/1: first line `# format: ledger/1`, then one line per load: chat (none for the person), step, kind, name, why, source, separated by tabs. | agent |
| 406 | C29 notes, C29.u1 | The form of a shell block list (`checks/<module>.toml`) is not fixed, so "the door has no rules of its own" cannot be set up (an empty list). | TOML with `format = "blocklist/1"` and one `[[entry]]` per entry: `match`, `do` (warn, refuse, or the setting `step.<id>.manual`), `cause`, `remedy`; a list with no entry blocks nothing. | agent |
| 407 | C29.u11 | The MCP tool of the K3 fallback has no name (CR-11 choice 14). | The MCP tool `shell` of `se mcp`, argument `command`; it answers the command's output or the door's refusal. | agent |
| 408 | C32.e4 | The answer kind of a failed push of the release branch is not fixed (refusal or warning). | Refused (exit 2) with the remote's first line; remedy "se push release, once the remote takes the push". | agent |
| 409 | C39.u4 / C36 notes | "Only after the person confirms" names no confirmation, and nothing stops the agent from writing the harness settings (the files list allows the harness's folders). | The person confirms by running `RUNME setup`; `se` and the agent never write the harness settings: a write to `~/.claude/settings.json` is an entry of the files module's shell block list, refused, remedy `RUNME setup repair`. | agent |
| 410 | C38.u3 vs E5, E9 | C38.u3 lists the adapters without the harness programs claude and copilot, which E5 (delegation) and E9 (retro, bench) run. | C38.u3 adds "the harness programs claude and copilot (E5, E9)". | agent |
| 411 | C41.e2 | "Two owners for one path -> error at the iface check (6.1)" is a check of SE's own design by a book tool (`ch6/iface.py`), not a behaviour of `se`: no case can run it. | The line moves from the errors of C41 to its notes. | agent |
| 412 | C43.e1 | "A refusal without a remedy -> a defect: a contract-suite case fails" is a rule for the cases, which the case lint and each refusal case's `remedy` want already apply; no case of `se` can show it. | The line moves to the notes of C43. C43.u7 (the stand-in answer) stays: case C43.u7 runs the stand-in answer itself (`internal/cli` TestStub), so it holds before and after the build. | agent |

## Tools changed for these cases (not gaps)
- Runner: run kind `suite` (`{"suite": "files", "test": "<suite case>"}`): one case of an I/O module's contract suite, the fake in memory and the real module in real mode; exit 3 "not implemented" when the suite case skips as a stand-in. `cli` names the answer-form test of C43.
- Runner: a `files` want `{home}/<path>` (the scratch home); `{tmp}` in a hook event (the temp folder); the fake harness answers `--version` (`{"fake": {"name", "version"}}`).
- `ch7/lint.py`: a `suite` case counts with the cases that state their exit.
- Stand-ins: the OS door (`se/internal/io/osdoor`, interface `sio.OS`) with its contract suite (C44); git `LogSince`, `WorktreeRemove`, `BranchDelete`, `TagTarget` (C37 uses 2, 4, 15). Their suite cases skip with "not implemented" before the build, so `go test ./...` stays green.
- Suite cases added: files (a path that leaves a folder through ".."), git (uses 2, 4, 15), harness (agent end, pre-compact), programs (the adapter list, programs start through the OS door, the remedy RUNME setup repair).

## Fakes and the real world
- The files module: its fake and its real module agree on `<repository>/../outside.txt`: both refuse it in `files.write`, and both say it is not within the repository (suite cases C36.e2, C36.u8, run in both modes). Part 2's Q16.v passes in memory and fails in real mode for another reason: in real mode the case folder is in the system temp folder (`/tmp/TestCases.../`), so `{root}/../outside.txt` lies in the temp folder, which the files list allows (C36 notes). The fixture, not the module, differs: Q16.v needs a path outside the temp folder too (such as `/etc/se-test.conf`, as C29.u1f does). Not changed here: Q16.v is part 2's.
- The programs module: in real mode the case C38.e1 needs a machine without Vale (the suite case skips where Vale is installed).
- The OS door: the package manager (C44 use 7, errors 1 and 2) is checked against the fake only, in both modes: a real install changes the machine.
