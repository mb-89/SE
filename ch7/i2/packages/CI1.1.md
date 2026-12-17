---
id: CI1.1
title: A Windows runner for the install tests
group: CI1
kind: feature
serves: [HUB1.12]
in: [HUB1.10, HUB1.12]
where: [.github/workflows/, se/cmd/runme/, se/internal/io/files/]
estimate_min: 60
---
# CI1.1 A Windows runner for the install tests

Outcome: SE's install and hub hand-over tests run on a Windows runner for each push to night, and their result is
visible on the commit.

Bottom line: the job `windows-install` runs on windows-latest for each push to night. It found a real bug at once:
the files door read a Windows drive path (`D:/...`) as a path of the project, so no install could work on Windows.
That is fixed. The job is still red: the installed programs have no `.exe` name and `hooks/pre.sh` cannot run on
Windows. Those are new cards.

## Design input

No design input was written for this card; the worker wrote this short one with the build (the person is away).

| # | Decision | Reason | Rejected |
|---|---|---|---|
| W1 | A workflow `.github/workflows/windows-install.yml` on night's tree: on a push to night (and to the branch that builds it, to check it), and by hand. | The card. Night has no `.github`; a push runs the workflows of its own tree. | A job in main's `check.yml`: it does not run for night. |
| W2 | Step 1: the unit tests of the install, the files door, the programs door and the hub. Step 2: `SE_REAL=1` `TestRealInstallOverRunningHub`, which always runs. | The card: the install tests, HUB1.12's included. | The whole suite: most of it does not touch Windows. |
| W3 | A new real test: two builds of one release, install the first, start the hub from it, install the second while it runs. The install succeeds; on Windows `se.exe.old` exists; the hub hands over to the new build; the next hook reaches it. | The card's live path (HUB1.10, HUB1.12). | Only unit tests: they never run the real swap. |
| W4 | No `core.autocrlf` on the runner, and the temp folder by its long name. | The tests compare bytes, and the runner's default temp folder is an 8.3 short name. | |

## Red

- Before the files fix, on the runner: the install fails with "cannot read D:\a\_temp\...\001/.se/apm.lock (open
  D:\a\_temp\...\002\D:\a\_temp\...\001\.se\apm.lock …)": the install path was joined to the project folder.
- `TestDrivePathIsAbsolute` does not compile without `abs`; with `path.IsAbs`, a `D:\` path is no install path.

## Design output

### For the person

1. Each push to night now runs `windows-install` on a Windows runner. Its result shows on the commit.
2. It found a real bug at once: SE could not install on Windows at all, because the files door read `D:/...` as a
   project path. That is fixed (`files.abs`), and the first install now succeeds on the runner.
3. **The job is still red.** Three gaps remain, each a new card:
   - The installed programs are `bin/se` and `bin/se-hook`, with no `.exe`: Windows cannot run them, so no hub
     starts from the installation.
   - `hooks/pre.sh` is a shell script, which Windows cannot run as a program.
   - `TestFakeTool` builds a Unix path in its own fixture.
4. I kept the job red rather than skip these tests: the red is what the runner is for. Say so if you want it only
   by hand until the cards are done.

### What was built

- `.github/workflows/windows-install.yml`: the job `windows-install` (W1, W2, W4).
- `se/cmd/runme/install_real_test.go`: `TestRealInstallOverRunningHub` (W3). It passes on Linux in 8 s: the daemon
  hands over to the new build after the install.
- `se/internal/io/files/files.go`: `abs` treats `C:/...` as absolute on every system; `abs_test.go` tests it.

### Runs on the runner

| Run | Commit | Result |
|---|---|---|
| 50181148368 | a099187c | unit tests: CRLF from the checkout, and the drive path bug |
| 50181602314 | 3a2576b2 | unit tests pass with three skipped; the real install fails: the drive path bug |
| 50183119821 | e.g. the files fix | the install passes the drive path; programs with no `.exe` |
| 50183921348 | latest | as above; the real test: "no hub after se status" |

### Findings

- The installed programs have no `.exe` on Windows, so `se` cannot start from the installation there. → new card:
  Windows install names its programs .exe
- `hooks/pre.sh` cannot run on Windows (`%1 is not a valid Win32 application`). → new card: Windows hook without
  sh
- `TestFakeTool` builds `/copy/.build/tools` in its fixture, a Unix path. → new card: Windows paths in the programs
  door's tool test
- The runner's temp folder has an 8.3 short name (`RUNNER~1`); a home under it does not match the long name of the
  same folder. → new card: the files door and 8.3 short paths
- Night's `.github` folder holds only this workflow; main has its own. → no issue: night runs its own workflows

### Decided without a person

- The workflow also runs on pushes to this worker's branch, to check it before night has it.
- The job stays red until the three cards are done.
- The drive-path fix was in scope: without it nothing of the job could run.

### Time

estimate_min: 60 (my guess). I did not measure the time.
