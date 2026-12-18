---
id: CI1.4
title: A test fixture with Unix paths
group: CI1
kind: fix
in: [CI1.1]
where: [se/internal/io/programs/tool_test.go]
estimate_min: 15
---
# CI1.4 A test fixture with Unix paths

Outcome: `TestFakeTool` passes on Windows.

Bottom line: the test builds its tool cache in a temp folder with `filepath`, so the paths are absolute on Windows
too. The door's rule (only absolute paths inside the cache) does not change.

## Design input

No design input was written for this card; the worker wrote this short one with the build (the person is away).

| # | Decision | Reason | Rejected |
|---|---|---|---|
| D1 | The cache is `filepath.Join(t.TempDir(), ".build", "tools")`; each tool path is joined from it. | `/copy/...` has no drive, so Windows does not count it as absolute, and the door refuses it. | Letting the fake accept a path with no drive: the fake must behave like the real door. |

## Red

- The CI1.1 Windows job: "/copy/.build/tools/undo/k1/undo is not a program in the tool cache of SE".

## Design output

### For the person

- Nothing changes for the person: only a test changed.

### What was built

- `se/internal/io/programs/tool_test.go`: `TestFakeTool` with paths from `filepath`.

### Differences from the design input

- None.

### Findings

- None.

### Decided without a person

- D1.

### Live check

- See the report: the CI1.1 Windows job on this commit.

### Time

estimate_min: 15 (my guess at design time). I did not measure the time.
