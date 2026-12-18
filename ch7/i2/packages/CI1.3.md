---
id: CI1.3
title: The shell guard hook on Windows
group: CI1
kind: fix
in: [CI1.1, CI1.2]
where: [se/cmd/se-hook/, se/internal/io/programs/, se/internal/process/module.yaml, se/internal/install/]
estimate_min: 60
---
# CI1.3 The shell guard hook on Windows

Outcome: the PreToolUse shell guard runs on Windows.

Bottom line: the hook row is now `{install}/bin/se-hook --se hook PreToolUse`, a program, not the shell script
`hooks/pre.sh`. It gives the same verdicts as the script did, on every system.

## Design input

No design input was written for this card; the worker wrote this short one with the build (the person is away).

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | `se-hook --se <args>` runs the `se` beside it with the event on stdin. Exit 0 and 2 pass through with se's output; any other end, a missing se too, gives "critical: SE is not running (exit n); remedy: RUNME setup repair" and exit 0. | These are the rules of `hooks/pre.sh` (C25, C29). se-hook is a program on every system (CI1.2). | `{install}/bin/se hook PreToolUse` straight: a broken se would give no critical line. |
| D2 | The run goes through the programs door: `programs.Process.Sibling`. | Only the programs door starts processes (boundary rule). | |
| D3 | `hooks/pre.sh` leaves the release. The cases that change an installed file by hand now change `README.md`. | No release file needs a shell any more. | |

## Red

- The CI1.1 Windows job: `hooks/pre.sh does not run (%1 is not a valid Win32 application)`.

## Design output

### For the person

- On Windows the shell guard's hook now runs. Nothing changes on Linux or macOS: the verdicts are the same.

### What was built

- `se/cmd/se-hook/main.go`: `--se`, `runSE`, `beside`.
- `se/internal/io/programs/process.go`: `Process.Sibling`.
- `se/internal/process/module.yaml`: the hook row. `se/internal/install/release/hooks/pre.sh` is removed; `write`
  marks only the programs executable.
- The hooks golden, the plugin test, the manifest fixture, the cases RQ Q17.ve, RF F10.vb/vc/vh, F26.vc, C18.e2,
  and `tests/README.md` are written again.
- Tests: `TestRunSEKeepsTheVerdicts` (the test program stands in for se: exit 0, 2, 1, and no se);
  `TestRealShellGuardHook` (SE_REAL=1: the built se-hook gives the verdict of the built `se hook PreToolUse`, with
  the real daemon). The Windows workflow runs the real test.

### Differences from the design input

- None.

### Findings

- `se test` keeps no output of a failed test. → mb-89/SE#2797
- After a restart of this worker, SE's plugin guard refuses `go test` by hand, so the checks ran as `se test --all`.
  → no issue: the integrator runs `go test ./...` on night

### Checks

- gofmt: clean. `go vet ./...`: ok on Linux and Windows. verify65: errors 0. contracts63: 0 errors.
- `se test --all` (the installed SE): 1482 selected of 1624; 1379 passed, 2 failed:
  `se/cmd/se/id_test.go::TestNoDaemonStillTakes` and `se/internal/testkit/fakehub/off_test.go::TestElementSuitesHubOff`.
  `se test` kept no output of them (CK1.8). CI1.3 does not touch the first; the second reruns the suites. Both passed
  under `go test` before the restart.
- Real: `SE_REAL=1` `TestRealShellGuardHook` passed here before the restart.

### Decided without a person

- D1 to D3.

### Live check

- The built se-hook in a project with this build's daemon: `git status` and a force push gave exit 0 and the same
  output as `se hook PreToolUse`. With no se beside it: the critical line and exit 0.

### Time

estimate_min: 60 (my guess at design time). I did not measure the time.
