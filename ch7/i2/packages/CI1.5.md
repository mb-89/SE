---
id: CI1.5
title: Short 8.3 paths in the files door
group: CI1
kind: fix
in: [CI1.1]
where: [se/internal/io/files/, .github/workflows/windows-install.yml]
estimate_min: 45
---
# CI1.5 Short 8.3 paths in the files door

Outcome: the files door gives the same answer for a short 8.3 path (`RUNNER~1`) and its long name.

Bottom line: on Windows, the files door turns the existing part of a path into its long name before it resolves
links and compares paths. The workflow no longer sets TEMP to the long name.

## Design input

No design input was written for this card; the worker wrote this short one with the build (the person is away).

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | `realPath` first calls `long(p)`: on Windows, `GetLongPathName` on the longest part of p that exists; the rest is added as it is. Elsewhere `long` gives p unchanged. | The rules compare paths as text, and both sides (the path and the area roots) go through `realPath`. | Comparing with `os.SameFile`: the rules work on paths that do not exist yet. |
| D2 | The Windows test lives behind the OS door (`osdoor/short_windows_test.go`, C44 use 9): `USERPROFILE` and its short name give the same real path, and a file under the short name is within the long folder. | Only Windows has 8.3 names. The runner's profile has one (RUNNER~1). | A fake: it would not show what Windows does. |
| D3 | The workflow step "The temp folder by its long name" is removed. | The card: the job is green without it. | |

## Red

- The CI1.1 Windows job needed TEMP set to the long name: with the default (RUNNER~1), the files door did not match
  the temp folder against its long name.

## Design output

### For the person

- On Windows, SE treats a short 8.3 path and its long name as the same place.

### What was built

- `se/internal/io/files/long_windows.go` (`long`, `longName`), `long_other.go`, and `realPath` in `real.go`.
- Tests: `TestFilesDoorReadsShortNamesAsLong` (Windows, in the OS door, as C44 use 9 asks) and
  `TestLongKeepsTheRest` (files, every system). The workflow without the TEMP step.

### Differences from the design input

- The first push had the Windows test in the files package; the integrator's `go test` refused it (C44 use 9: no
  test outside the OS door is OS-specific). It now lives in the OS door, and the files package has a plain test.

### Findings

- None.

### Checks

- gofmt clean; `go vet ./...` ok on Linux and Windows.
- `se test`: 1029 selected, 931 passed, 1 failed: `TestNoDaemonStillTakes`, which fails in this session only (it
  passes in the integrator's `go test` on night).
- The Windows job runs `TestFilesDoorReadsShortNamesAsLong` in its own step, and the install tests without the TEMP
  step.

### Decided without a person

- D1 to D3.

### Time

estimate_min: 45 (my guess at design time). I did not measure the time.
