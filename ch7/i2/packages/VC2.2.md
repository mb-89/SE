---
id: VC2.2
title: Resume from the last checkpoint
group: VC2
serves: [F4.c, DEC-4c]
in: [VC2.1]
where: [se/internal/vc/resume.go]
estimate_min: 60
---
# VC2.2 Resume from the last checkpoint

Outcome: A new session, on any machine, starts where the work stopped, without you explaining it again.

Bottom line: SE reads the last checkpoint and gives a few words for the status bar, for example "3.2 done, next
3.3". The longer report is there when you ask for it.

For the person:

- The status bar says in a few words where the work stands: the last checkpoint's step and the next step. Each case
  has fixed words; see "Status bar words".
- A short marker follows when work after the checkpoint is not checkpointed ("after it: 2 files") or when the
  remote is newer ("remote has 3.4, pull first").
- The status bar (AB5) is not built yet. VC2.2 gives the short form as a function, `Report.Short()`. AB5 puts it
  into the `step` field of `work/state`, the status bar's one feed.
- The longer report (R6, at most four lines) is on demand only, not at every session start.
- With no network, the words come from the local clone and end with "remote not checked".

- The longer report gives the last checkpoint (its step and title), what was done, what is open and what comes
  next, as the checkpoint's handover wrote them. It also gives the later commits and the files not checkpointed.
- On another machine it works the same, because the handover travels in the checkpoint commit. When the remote
  holds a newer checkpoint than this clone, SE names it and says to pull first.
- With no network, SE reports from the local clone and says that it could not look at the remote.
- Left out: drawing the status bar (AB5), the command that shows the longer report, and pushing at a gate.

## Changes at bless

The person blessed it with changes: "ok, but very vague. i think if the status bar works, it would just be a few
words there. that would be best".

- The report is mainly a few words in the status bar. The section "Status bar words" names the exact words for each
  case, with an example.
- New decision R7: the short form, `Report.Short()`. It feeds the `step` field of `work/state`
  (`ch6/i2/contracts/contracts.cue`), the status summary that the agent binding draws the bar from
  (`ch6/i2/contracts/ports.yaml`, port `agent`).
- The status bar is not built yet: no code in `se/` draws it or writes `work/state` (only test fixtures do). So
  VC2.2 exposes the function, and AB5 calls it. No contract changes.
- R6, the longer form, stays. It is shown on demand only, not at every session start.
- R1 to R5 stay. The Outcome line (DEC-U53), "Interfaces" and `estimate_min` are added.

## Hub decision

No change from DEC-U46.

## What the package does

It reads the last checkpoint that VC2.1 wrote and reports it with what follows it. It gives the report in two forms:
a few words for the status bar (R7), and at most four lines on demand (R6). AB5 draws the bar and AB4.3 restates
the state after a compaction (F4.c); VC2.2 only builds the report.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | `vc.Resume(g) (Report, error)` in `se/internal/vc/resume.go`. A function on the version control port; no hub message. | No contract names a resume; F4.c's owner is AB4.3, after VC2.2. | A new request: a change to `contracts.cue`. |
| R2 | The last checkpoint is the newest commit of `Log("HEAD")` that `vc.Read` accepts (VC2.1 K8, its finding). A handover-only checkpoint names its open step from `Handover.Open`. | VC2.1's finding. One reader of checkpoints. | A state file: state is derived (the person's rule). |
| R3 | "What follows": the commits after the checkpoint on `HEAD` (count and titles, at most five), and `Changed("HEAD")` (the files not committed). The handover's `next:` is the next step. | The story's "3.2 done, 3.3 next"; after a crash the uncommitted files are what a person must see. | Ask Process steps for the next step: a call no contract has; the handover already holds it. |
| R4 | Another machine: when the branch has an upstream remote, `Resume` fetches it once. If the remote branch holds a checkpoint that `HEAD` lacks, the report names it and gives the remedy "pull the branch first". A failed fetch is a warning in the report; the local result stands. | DEC-4c: the handover reaches every machine with the branch. A clone may be behind. | Pull by itself: SE changes no branch without being asked. Skip the fetch: a stale clone would resume from an old step. |
| R5 | No checkpoint on the branch: the report says "no checkpoint yet" and lists the changed files. Not an error. | A new project has none. | Refuse. |
| R6 | The report has a text form of at most four lines: `last checkpoint: <step> <title> (<short id>)`, `done: … / open: … / next: …`, `after it: <n> commits, <m> changed files`, and the remote line when R4 applies. | On demand: the person or an agent asks for more than the status bar gives. | A long log. Showing it at every session start (the person: "a few words there"). |
| R7 | The short form `Report.Short()`: one line of a few words, fixed per case (see "Status bar words"). The next step is the first word of the handover's `next:`. | The person's change at bless. The bar has room for a few words only. | The full handover in the bar. A new field in `work/state`: a contract change; the `step` text field holds it. |

## Status bar words

The words are fixed. Markers are joined with "; ". The next step is the first word of the handover's `next:`.

| Case | Words | Example |
|---|---|---|
| Checkpoint found, nothing after it | `<step> done, next <next>` | `3.2 done, next 3.3` |
| Handover-only checkpoint | `<open> open, next <next>` | `3.3 open, next 3.3` |
| The handover names no next step | `<step> done, nothing next` | `6.4 done, nothing next` |
| Work after it is not checkpointed | add `after it: <n> commits, <m> files` (zero parts left out; "1 commit", "1 file") | `3.2 done, next 3.3; after it: 2 files` |
| The remote holds a newer checkpoint | add `remote has <step>, pull first` | `3.2 done, next 3.3; remote has 3.4, pull first` |
| No checkpoint yet | `no checkpoint yet`, and `<m> files changed` when there are some | `no checkpoint yet; 4 files changed` |
| Offline: the fetch failed | add `remote not checked` | `3.2 done, next 3.3; remote not checked` |

A newer remote checkpoint that is handover-only reads `remote has a newer handover, pull first`. A clone with no
remote gets no remote marker.

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Short form | The agent binding (AB5), through the work element that writes `work/state` | Go: `vc.Resume(g)`, then `Report.Short()` | `g sio.VersionControl` | `string`, the status bar words; it goes into `work/state` field `step` |
| Long form | An agent or the person on demand (AB4.3 after a compaction; a command later) | Go: `vc.Resume(g)`, then `Report.Lines()` | `g sio.VersionControl` | `[]string`, at most four lines (R6) |
| Report | Another module | Go: `vc.Resume(g) (Report, error)` | `g` | `Report{Found bool, Last Checkpoint, ID string, After []string, Changed []string, Remote string, Newer *Checkpoint, NewerID string, Warning string}` |
| Git, out | VC2.2 | `sio.VersionControl` | `Log("HEAD")`, `Changed("HEAD")`, `Untracked()`, `Branch()`, `DefaultBranch()`, `Fetch(remote)`, `Log("<remote>/<branch>")` | commits, paths, names, errors |

No NATS subject, no MCP tool, no HTTP route, no file.

## Ports and message types

`sio.VersionControl`: `Log`, `Changed`, `Untracked`, `Branch`, `DefaultBranch`, `Fetch`. No hub message, no
contract row.

## Tests

`se/internal/vc/resume_test.go` (Git fake):

- R-1 `TestResumeNamesLastCheckpointOnAnotherMachine` (the card): a checkpoint pushed from one clone is named by
  `Resume` on a second clone after the fetch; the second clone was behind, so the report says to pull first.
- R-2 `TestAfterCrashListsUncommitted`: a checkpoint, then two changed files: both are listed.
- R-3 `TestHandoverOnlyCheckpoint`: the open step comes from the handover.
- R-4 `TestCommitsAfterCheckpoint`: three later commits, their count and titles.
- R-5 `TestNoCheckpointYet`.
- R-6 `TestFetchFailsLocalStands`: the warning is in the report.
- R-7 `TestTextForm`: at most four lines.
- R-8 `TestStatusBarWords`: the words and the example of each case in "Status bar words".

Door suite (`SE_REAL=1`): R-1 on two real clones of a bare repository in a temporary folder (DEC-U40).
