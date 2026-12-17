---
id: UN1
title: Undo as a side tool
group: UN1
serves: [F4.e, Q19.b, DEC-4d]
in: [TL1.1]
where: [tools/undo/]
estimate_min: 45
---
# UN1 Undo as a side tool

Outcome: An agent takes back its last local Git step with a known, safe command, and SE counts each use per
session, so the sunset review of DEC-U58 has numbers.

## For the person

- Answer to your note: you are right. The tool would be a thin wrap of two Git commands. Proposal: drop the tool,
  keep undo as plain Git, and keep the count of DEC-U58 in SE's hook.
- The two Git commands: `git switch -` takes back a checkout. `git reset --keep HEAD@{1}` takes back a commit, a
  merge, a reset or a pull. `--keep` refuses when uncommitted edits are in the way, so nothing is lost.
- The tool would add only four things. It picks which of the two commands fits. A second call goes one more step
  back, where `HEAD@{1}` would redo. It refuses a commit already on the remote. It writes the count line.
- None of these needs a program. The choice of command and the push warning fit in two lines of agent guidance.
  The count fits in SE's pre-tool hook, which already reads every shell line of the agent.
- Proposed instead (option A, about 45 minutes): one guidance line for agents, a hook that logs each undo as one
  Log line, and the removal of `tool undo` and of jj. Rejected: option B, the side tool, about 150 minutes
  for little more than A gives.
- Your choice: bless A, or say "B" to build the tool as shown below.

## Changes after send-back

- The person asked for the tool's shape and why it is more than a wrap around Git. The shape is below, and it
  is only a wrap. So option A replaces the tool, and the design of the tool is kept short as option B.
- Merged the base. Headings follow DEC-U80. Every error has an ID (DEC-U81).

## The shape (option B, the tool, rejected)

The person or agent types one command, with no words after it. A worked example: an agent merged the wrong branch.

```
$ git log --oneline -2
5d1e0aa Merge branch 'feature/x' into main
9f8e7d6 3.2 requirements
$ se tool undo
undone: merge feature/x into main; main is at 9f8e7d6 again. Nothing was pushed.
$ se tool undo
undone: commit 9f8e7d6 "3.2 requirements"; main is at 41c2b07 again. Nothing was pushed.
```

The same with plain Git:

```
$ git reset --keep HEAD@{1}      # merge gone; main at 9f8e7d6
$ git reset --keep HEAD@{1}      # careful: this redoes the merge; HEAD@{2} would go further back
```

Its errors, each `se: refused: <ID>: <description>; remedy: <remedy>`, exit 2:

| ID | Description | Remedy |
|---|---|---|
| `UNDO-WORDS` | `se tool undo` takes no words | run `se tool undo` alone |
| `UNDO-PUSHED` | the commit to take back is already on the remote | `git revert <commit>` and push it |
| `UNDO-KIND` | a step of this kind (for example a rebase) is not taken back | `git reflog`, then `git reset --keep <commit>` |
| `UNDO-GIT` | Git refused the reset or the switch; Git's first line follows | commit or stash the edits, then try again |

Outside a repository: `nothing to undo: not a repository`, exit 0.

## Option A in detail (proposed)

- **Guidance (agents):** one line in the agent guidance of version control: "To take back your last local step:
  `git switch -` after a checkout, else `git reset --keep HEAD@{1}`. Never for a pushed commit: use `git revert`.
  Look at `git reflog -5` first."
- **Count (DEC-U58):** the pre-tool hook client (`se/internal/agent/hookclient/`) gets a small rule. On an agent
  shell line with `git reset --keep`, `git reset --hard`, `git switch -`, `git checkout -` or `git revert`, it
  adds one Log line: kind `operation`, source `hook`, text `undo: <the git line>`. It never refuses. The hook event
  carries the session; the guard's `action` message does not, so the guard is the wrong place.
- **Removal (DEC-U52, DEC-U57):** the command `tool undo` leaves `shell.yaml` and its help; the side-tool term
  names only the call listener. `jj` leaves the Programs door's list. The fixture `manifests-built-into-se.yaml`
  follows. The card's `where` becomes `se/internal/agent/hookclient/`.
- **Risk:** the count sees only undo lines the guard reads. A person's own Git use in a terminal is not counted.
  DEC-U58 counts agents, so this is enough.

## Interfaces (option A)

- **Agent, in its shell:** the Git commands above. No SE command.
- **Harness to SE:** the PreToolUse hook event, as today. The hook client reads the session and the shell line.
  `guard/check` is asked as before; its verdict does not change.
- **Hook client to the Log:** `log/append` with a `log` message: `session` (the hook event's session),
  `kind: operation`, `text: "undo: <line>"`. No new message type, no contract change.
- **Person:** nothing new. The sunset review counts the `undo:` lines of the Log.

## Tests (option A)

- T1 `TestUndoLineCounted`: `git reset --keep HEAD@{1}` from an agent passes and gives one Log line with its
  session.
- T2 `TestEachUndoFormCounted`: each of the five forms gives one line; `git reset HEAD~1 --soft` gives none.
- T3 `TestOtherLinesNotCounted`: `git status` and `git log` give no Log line.
- T4 `TestNoToolUndo`: `se tool undo` is no command; the help names no undo and no jj.
- T5 `TestRunListHasNoJJ`: `programs/run` refuses `jj`.

## Open

- Option A changes the card (`where` and `test`). The integrator updates it after your choice.
