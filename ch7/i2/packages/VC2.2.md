---
id: VC2.2
title: Resume from the last checkpoint
group: VC2
serves: [F4.c, DEC-4c]
in: [VC2.1]
where: [se/internal/vc/resume.go]
---
# VC2.2 Resume from the last checkpoint

For the person:

- When a session starts, SE says where the work stands: the last checkpoint (its step and title), what was done,
  what is open, and what comes next, as the checkpoint's handover wrote them.
- It also says what came after the checkpoint: later commits, and changes not yet checkpointed (what a crash left).
- On another machine it works the same, because the handover travels in the checkpoint commit. When the remote
  holds a newer checkpoint than this clone, SE names it and says to pull first.
- With no network, SE reports from the local clone and says that it could not look at the remote.
- Left out: where this report shows (the session start of the agent binding) and pushing at a gate.

## Hub decision

No change from DEC-U46.

## What the package does

It reads the last checkpoint that VC2.1 wrote and reports it with what follows it. AB4.3 shows the report at
session start (F4.c); VC2.2 only builds it.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| R1 | `vc.Resume(g) (Report, error)` in `se/internal/vc/resume.go`. A function on the version control port; no hub message. | No contract names a resume; F4.c's owner is AB4.3, after VC2.2. | A new request: a change to `contracts.cue`. |
| R2 | The last checkpoint is the newest commit of `Log("HEAD")` that `vc.Read` accepts (VC2.1 K8, its finding). A handover-only checkpoint names its open step from `Handover.Open`. | VC2.1's finding. One reader of checkpoints. | A state file: state is derived (the person's rule). |
| R3 | "What follows": the commits after the checkpoint on `HEAD` (count and titles, at most five), and `Changed("HEAD")` (the files not committed). The handover's `next:` is the next step. | The story's "3.2 done, 3.3 next"; after a crash the uncommitted files are what a person must see. | Ask Process steps for the next step: a call no contract has; the handover already holds it. |
| R4 | Another machine: when the branch has an upstream remote, `Resume` fetches it once. If the remote branch holds a checkpoint that `HEAD` lacks, the report names it and gives the remedy "pull the branch first". A failed fetch is a warning in the report; the local result stands. | DEC-4c: the handover reaches every machine with the branch. A clone may be behind. | Pull by itself: SE changes no branch without being asked. Skip the fetch: a stale clone would resume from an old step. |
| R5 | No checkpoint on the branch: the report says "no checkpoint yet" and lists the changed files. Not an error. | A new project has none. | Refuse. |
| R6 | The report has a text form of at most four lines: `last checkpoint: <step> <title> (<short id>)`, `done: … / open: … / next: …`, `after it: <n> commits, <m> changed files`, and the remote line when R4 applies. | Short, for the start of a session; the status bar (AB5) shows only the step. | A long log. |

## Ports and message types

`sio.VersionControl`: `Log`, `Changed`, `Branch`, `DefaultBranch`, `Remotes`, `Fetch`. No hub message, no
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

Door suite (`SE_REAL=1`): R-1 on two real clones of a bare repository in a temporary folder (DEC-U40).
