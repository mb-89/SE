---
id: UN1
title: Undo as a side tool
group: UN1
serves: [F4.e, Q19.b, DEC-4d]
in: [TL1.1]
where: [tools/undo/]
estimate_min: 150
---
# UN1 Undo as a side tool

Outcome: An agent or the person takes back the last local Git step (a commit, a merge, a checkout) with one command,
and SE counts each use per session, so the sunset review of DEC-U58 has numbers.

## For the person

- `se tool undo` goes one step back through Git's reflog. A second call goes one more step back; it never redoes.
  Rejected: a second call that takes the undo back (a toggle), because an agent that undoes twice wants two steps.
- It takes back a commit, a merge, a checkout, a reset, a pull and a cherry-pick. Other steps, such as a rebase, are
  refused with the Git line that does it by hand. Uncommitted edits are never touched or brought back.
- It never pushes. It refuses to take back a commit that is already on the branch's remote; the remedy is a new
  commit that reverts it.
- Each call in a repository writes one line in the Log of the calling agent's session, with what was undone or
  why it was refused. A call by the person, with no agent, goes to the session `shell`. Outside a repository it says
  "nothing to undo: not a repository" and logs nothing.
- jj goes from SE (DEC-U58): the help of `tool undo` names the reflog, and `jj` leaves the Programs door's list.
- Risk taken: the tool writes its Log line straight into the Log's file, not through the hub. It repeats the line
  format of the Log in about 30 lines of its own. A shared test file catches a drift.

## Interfaces

- **Agent or person, in a shell:** `se tool undo`, no further words. The launcher (TL1.1) runs the built tool in the
  caller's folder. Any word after `undo` is refused: `se: refused: se tool undo takes no words; expected: se tool
  undo; remedy: run se tool undo alone`, exit 2. `-h` prints the help of the manifest (TL1.1's command line).
- **Answers of the tool, on stdout, exit 0:**
  - `undone: commit 1a2b3c4 "subject"; main is at 9f8e7d6 again. Nothing was pushed.`
  - `undone: merge feature/x into main; main is at 9f8e7d6 again. Nothing was pushed.`
  - `undone: checkout from main to feature/x; main is checked out again.`
  - `nothing to undo: not a repository` and `nothing to undo: the reflog of HEAD is empty`.
- **Refusals, on stderr, exit 2,** each in the form `se: refused: <cause>; expected: ...; remedy: ...`:
  - the step is already pushed: remedy `git revert <commit>`;
  - a kind of step the tool does not take back (for example `rebase (finish)`): remedy `git reflog`, then
    `git reset --keep <commit>`;
  - Git refused the reset or the switch (uncommitted edits in the way): Git's first line, remedy "commit or stash
    the edits, then run se tool undo again".
- **Command line to the launcher (changed):** `tools.Launcher` gets a field `Env map[string]string`. The app sets it
  to `SE_CHAT=<chat>` when the call came with `--chat` (the agent's door adds it, CR-13 #815). The launcher hands it
  to the Programs door.
- **Launcher to the Programs door (changed):** `Tool(path, args, env, stdin, stdout, stderr) (exit, err)`. `env` is
  added over the inherited environment. Real door and fake change together. This is a small contract change inside
  SE (DEC-U75); no hub message changes.
- **Tool to Git:** the tool's own `vcs` door, a port with these calls, each one `git` process:
  `Top()` (`rev-parse --show-toplevel`), `Branch()` (`symbolic-ref -q --short HEAD`), `Reflog(50)`
  (`reflog show -n 50 --format=%H%x09%gs HEAD`), `Pushed(commit)` (`rev-parse --abbrev-ref @{u}`, then
  `merge-base --is-ancestor <commit> @{u}`), `Subject(commit)` (`log -1 --format=%s`), `ResetKeep(commit)`
  (`reset --keep <commit>`), `Switch(branch)` (`switch <branch>`, or `switch --detach <commit>`). The two writing
  calls run with `GIT_REFLOG_ACTION=se-undo`, so the tool finds its own steps in the reflog.
- **Tool to the Log's file:** one append to `<state>/se/<workspace>/sessions/<session>.log`. The state folder rule
  is `statedir.Root`; the workspace is `hub.Workspace(<repository top>)`, or `SE_WORKSPACE` when set. A new file
  starts with `# format: se-log/1`. The line has the fields of `log.Line`, tab-separated: time (UTC, ms),
  session, source `undo`, kind `operation`, text. The text is `undo by=agent: <the answer>` or
  `undo by=person: <the answer>`; a refusal gives `undo by=agent: refused: <cause>`. The session is `SE_CHAT`, else
  `shell`. A failed append gives one warning line on stderr and does not change the exit code.
- **Hub, MCP, NATS:** none (TL1.1 L9). The tool opens no port and calls no subject.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| U1 | A step is one entry of HEAD's reflog. The tool walks it from the newest entry. Each `se-undo` entry skips one older entry. The first entry not skipped is the step to undo. | Git's reflog alone did every case of the spike (SP3). The skip makes a second undo go one step further back. | jj's operation log (DEC-U58, SP3). A toggle that redoes. A list of steps with `--list`: one more form the agent must learn (DEC-U62). |
| U2 | A checkout step (`checkout: moving from A to B`) is undone by `switch A`; a detached A by `switch --detach` to the commit before. Every other step is undone by `reset --keep` to the commit of the next older entry. | `--keep` refuses when edits are in the way, so no uncommitted work is lost. Switch keeps the branch attached; SP3 J-9 showed a detached HEAD after a jj undo. | `reset --hard`: it throws edits away. A snapshot ref for uncommitted edits (SP3 O2): DEC-U58 keeps undo small while on probation; quackitect's edit journal is the place for edits. |
| U3 | Undone kinds: `commit` (with `initial`, `amend`, `merge`), `merge`, `checkout`, `reset`, `pull`, `cherry-pick`. Any other kind is refused with the hand remedy. | One entry of these kinds is one whole step. A rebase writes many entries; one of them is a half step. | Undo every entry blindly: a rebase would stop halfway. |
| U4 | A step that removes a commit already on the upstream is refused. A branch with no upstream counts as not pushed. | Undo is local and never pushes (5.5). A reset behind the remote invites a force push. | Undo it and warn. |
| U5 | The tool is its own Go module with the standard library only. It does not import `se/internal/...`. | TL1.1's cache key hashes only `tools/undo/`. An import of SE's code would keep an old build after SE changed. | `replace se => ../../se`: it compiles, but the cache goes stale silently. |
| U6 | The tool appends its Log line straight to the Log's file, the way the Log's door does (`O_APPEND`, one write, a line break first when the file ends in a part line). | A side tool runs without the hub (TL1.1 L9, F62.b). The Log's door already keeps processes apart with `O_APPEND`. | A hub call: it fails exactly where a side tool must work. A file of undo's own: DEC-U58 says the Log. |
| U7 | A golden file `tools/undo/testdata/log-line.txt` holds one entry and its line. A test in the tool and a test in `se/internal/log` (with `log.Line`) both check it. | U5 and U6 copy the line format, the state folder rule and the workspace rule; the golden file catches a drift on either side. | No check: a silent drift breaks the count. |
| U8 | The session is `SE_CHAT`, which the launcher now passes. No chat gives the session `shell` and `by=person`. | `SE_CHAT` is how SE already tells the agent from the person (C39). The Log refuses an empty session. | The harness's own variables in the tool: they name a product (DEC-U67) and miss Copilot. |
| U9 | Outside a repository: "nothing to undo: not a repository", exit 0, no Git write, no Log line. | TL1.1 L-9. With no repository there is no workspace, so no Log file. | A refusal with exit 2: nothing is wrong. |
| U10 | The manifest's help of `tool undo` becomes: "Goes one step back through Git's reflog. Nothing is pushed, and each use is logged." `needs` becomes `[git]`. `jj` leaves `programs.RunList`. The fixture `manifests-built-into-se.yaml` follows. | Card test. DEC-U58: jj goes; SP3 O3. DEC-U52: remove the old. | Keep jj on the list "for later": DEC-U57, a dependency nothing uses goes. |

## Ports and message types

- No hub name and no message type (`not_commands`).
- Inside the tool: the ports `vcs` (Git, U1 to U4), `env` (variables), `logfile` (append) and `clock`. Each has a
  real adapter in `main.go` and a fake in the tests.
- In SE: `sio.Programs.Tool` gains `env`; `tools.Launcher` gains `Env`. Nothing else in `contracts.cue` changes.

## Tests

Tool tests run in memory on the fake `vcs` with a reflog model. The real-Git suite runs only with `SE_REAL=1`.
Command: `go -C tools/undo test ./...`.

- T1 `TestUndoCommit` (card): after a commit, one undo resets the branch to the commit before with `--keep`.
- T2 `TestUndoMerge` (card): after a merge, the branch is at its commit before the merge.
- T3 `TestUndoCheckout` (card): after a checkout, the old branch is checked out again, attached.
- T4 `TestUndoTwiceGoesTwoBack` (U1): commit, commit, undo, undo gives the first commit's parent, not a redo.
- T5 `TestPushedRefused` (card, U4): a commit on the upstream is refused, nothing changes, exit 2.
- T6 `TestOtherKindRefused` (U3): a `rebase (finish)` entry is refused with the hand remedy.
- T7 `TestEditsInTheWay` (U2): Git's refusal of `reset --keep` gives a refusal with Git's first line, exit 2.
- T8 `TestNotARepository` (TL1.1 L-9): the answer, exit 0, no Git write, no Log line.
- T9 `TestEmptyReflog`: "nothing to undo: the reflog of HEAD is empty", exit 0.
- T10 `TestEachUseLogged` (card, DEC-U58): one line per call, in the file of `SE_CHAT` with `by=agent`; without it
  in `shell.log` with `by=person`; a refusal is logged too. A new file starts with the head line.
- T11 `TestLogFails`: an append that fails gives one warning line; the exit code stays.
- T12 `TestWordsRefused`: `se tool undo now` is refused, exit 2.
- T13 `TestLogLineGolden` (U7), in the tool and in `se/internal/log`.
- T14 `TestRealGit` (`SE_REAL=1`, card "nothing pushed"): on temporary repositories with a bare remote, undo of a
  commit, a merge and a checkout gives the state before, and the remote's refs do not change.
- T15 `TestHelpNamesReflog` (card), in `se/internal/registry`: the help of `tool undo` names the reflog and not jj;
  `needs` has no jj.
- T16 `TestChatReachesTool`, in `se/internal/app`: `se --chat c1 tool undo` hands `SE_CHAT=c1` to the tool.
- T17 `TestRunListHasNoJJ`, in `se/internal/io/programs`: `jj` is refused by `programs/run`.

## Open

- None for the person. Finding for later: `go test ./...` in `se/` does not run the tests of the tool modules in
  `tools/`. There is no CI in the repository. A later package should add the tool modules to the check that the
  integrator runs.
