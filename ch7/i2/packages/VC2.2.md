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
| Short form | The agent binding (AB5), through the work element that writes `work/state` | Go: `vc.Resume(g, fetch)`, then `Report.Short()` | `g sio.VersionControl`, `fetch bool` (true at session start and after a checkpoint only) | `string`, the status bar words; it goes into `work/state` field `step` |
| Long form | An agent or the person on demand (AB4.3 after a compaction; a command later) | Go: `vc.Resume(g, fetch)`, then `Report.Lines()` | `g`, `fetch` | `[]string`, at most four lines (R6) |
| Report | Another module | Go: `vc.Resume(g, fetch) (Report, error)` | `g`, `fetch` | `Report{Found bool, Last Checkpoint, ID string, After []string, Changed []string, Remote string, Newer *Checkpoint, NewerID string, Warning string}` |
| Git, out | VC2.2 | `sio.VersionControl` | `Log("HEAD")`, `Changed("HEAD")`, `Untracked()`, `Branch()`, `DefaultBranch()`, `Fetch(remote, branch)` (one branch, no tag), `Log("<remote>/<branch>")` | commits, paths, names, errors |

No NATS subject, no MCP tool, no HTTP route, no file.

## Ports and message types

`sio.VersionControl`: `Log`, `Changed`, `Untracked`, `Branch`, `DefaultBranch`, `Fetch(remote, branch)`. No hub message, no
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
- R-9 `TestFetchOnlyTheBranchAndOnlyWhenAsked` (rework, DEC-U60): one fetch of the branch checked out, only with
  `fetch`; no other branch arrives.
- R-10 `TestBranchNotPushedYet`: a branch that is not on the remote yet gives no warning.
- Door contract (rework, DEC-U60), `se/internal/io/git/contract_test.go`, fake and `SE_REAL=1`: "fetch brings the
  named branch only, no other branch and no tag". The bare remote has two extra branches and a tag.

Door suite (`SE_REAL=1`): R-1 on two real clones of a bare repository in a temporary folder (DEC-U40).

## Rework after review (DEC-U60)

The integrator measured a problem: `Resume` called `Fetch(remote)`, and the real door ran `git fetch -q --tags
<remote>`. That fetched every branch and every tag on each call, about 113 MiB of benchmark archives twice in one
minute. DEC-U60: SE fetches branches by name only.

- The port is now `Fetch(remote, branch string) error`. The real door runs `git fetch -q --no-tags <remote>
  +refs/heads/<branch>:refs/remotes/<remote>/<branch>`. A branch the remote lacks answers `ErrNotFound`.
- The fake does the same. No all-branch variant is left (DEC-U52).
- Callers changed: `Resume`, `vc/write` op `fetch` (the named branch, else the branch checked out; the contract's
  `branch` is optional), and the sandbox guard and `Reset` (branch `main`; an empty sandbox gives `ErrNotFound`).
- `Resume(g, fetch bool)`: the caller passes `fetch` at session start and after a checkpoint only. Without it,
  `Resume` compares with the remote-tracking branch of the last fetch and makes no network call. No package state.
- Rejected: a time value that the caller passes. The two moments are events, not times, and a clock port adds
  nothing here.

## Red

The tests ran first against a stub `resume.go`: the types, and functions that answer nothing. Each test failed
because the stub found no checkpoint and gave no words:

- R-1 `resume_test.go:74: last checkpoint: {Found:false Last:{Step: …} … Remote: Newer:<nil> …}`
- R-2 `resume_test.go:96: changed: []`
- R-3 `resume_test.go:114: last checkpoint: {Found:false …}`
- R-4 `resume_test.go:134: after: []`
- R-5 `resume_test.go:152: status bar: ""`
- R-6 `resume_test.go:178: {Found:false … Warning:}`
- R-7 `resume_test.go:203: no checkpoint: []`
- R-8 `resume_test.go:228: got "", want "3.2 done, next 3.3"` (and one line for each of the ten cases)
- Door contract (rework), on the fake and on real Git, before the door changed: `contract_test.go:482: the fetch
  brought more than main: … after map[… refs/remotes/origin/bench-results:… refs/remotes/origin/other:…
  refs/tags/v9.9.9:…]` and `contract_test.go:485: a branch the remote lacks: <nil>, want ErrNotFound`.
- R-9 and R-10 were written with the change to `Resume`; they were not seen red.

## Design output

Outcome: A new session, on any machine, starts where the work stopped, without you explaining it again.
Reached for the report: `vc.Resume` names the last checkpoint, what follows it and a newer checkpoint on the
remote, on the fake and on two real clones. Not yet seen by a person: the status bar (AB5) must call
`Report.Short()` to show it.

For the person:

- The status bar words are as in "Status bar words", unchanged. Example after a crash: `3.2 done, next 3.3; after
  it: 2 files`. Example on a clone that is behind: `3.2 done, next 3.3; remote has 3.3, pull first`.
- Nothing shows them yet. AB5 is not built, and no code writes `work/state` today. AB5 calls `Report.Short()`.
- The longer form (`Report.Lines()`) has no command yet. AB4.3 or a later command shows it on demand.

### What was built

- `se/internal/vc/resume.go`: `Resume(g, fetch) (Report, error)`, `Report.Short()` (R7) and `Report.Lines()` (R6).
- `se/internal/vc/resume_test.go`: R-1 to R-8 on the Git fake, and the door test `TestResumeRealTwoClones` on two
  real clones of a bare repository (`SE_REAL=1`). It also pulls and then reads `3.3 done, next 3.4`.
- `TestStopAndResume` of VC2.1 had its own loop to find the last checkpoint. It now calls `Resume` (DEC-U52: one
  reader, the old loop is removed).

### Differences from the design input

- R4 names "the branch's upstream remote". The port has no call for the upstream of the current branch. `Resume`
  takes the remote that `DefaultBranch` gives: the default branch's upstream, else the only remote. It then compares
  `<remote>/<current branch>`. A project with two remotes and no upstream on the default branch gets no remote check.
- R4 compares by commit ids: a remote checkpoint is newer when HEAD's history does not hold its commit. `Unpushed`
  was not used, because `git cherry` drops an empty commit whose patch equals another, and a handover-only
  checkpoint is an empty commit.
- R6 line 3 lists the changed files by name, as R-2 asks. With many files the line is long.
- The `Remotes` call of the design input is not used; `DefaultBranch` gives the remote.

### Checks

`gofmt -l .` is empty; `go vet ./...` and `go test ./...` in `se/` pass, the old tests included. With `SE_REAL=1`
the door test passes in `se/internal/vc`.

### Findings for later packages

- AB5: put `Report.Short()` into the `step` field of `work/state`. The contract's `step` is "the step in work"; the
  words fit as text, so no contract change is needed. If AB5 wants the step id alone, it reads `Report.Last.Step`.
- `state.Status.Lines()` (C03) also gives a resume point: "<step> changed after its last checkpoint: <files>". It
  reads the process model, `Resume` does not. Two resume texts exist now. A later package (AB5 or the `se status`
  owner) picks one for the session start and removes the other (DEC-U52).
- AB5: call `Resume(g, true)` at session start and after a checkpoint, and `Resume(g, false)` on every other
  refresh. Only the first fetches, and only the one branch.
- `internal/checks/git.go` checks the agent's own git commands. It does not yet refuse a plain `git fetch <remote>`
  with no branch (DEC-U60, "SE and its agents"). That belongs to CK1 or the hook package.

## Open

- None that needs the person. The choice of remote (first difference above) is the smallest decision; a later
  port call for the current branch's upstream would replace it.
