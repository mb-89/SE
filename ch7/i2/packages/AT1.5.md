---
id: AT1.5
title: Boundary import check
group: AT1
serves: [Q11.d]
in: [AT1.2, VC1.3]
where: [se/internal/checks/boundary/]
---
# AT1.5 Boundary import check

For the person:

- A check in SE's own test run keeps the outside world at SE's edges. Only the door modules may touch the file
  system, Git, other programs, the network, the clock or a model. Everything else stays pure, so it runs in memory
  in tests.
- A module outside the doors that touches one of these is an error finding naming the file, the line and the door
  to use instead.
- Each door must match one outside thing of the contracts, so every door has a contract.
- Old code that breaks the rule today is listed by name, each with its reason. The list may only shrink; a listed
  file that no longer breaks the rule is an error too.
- Rejected: a check through the compiler's type information (slow and fragile); a text search (it hits comments
  and help texts).

## What the package does

It extends VC1.3's Git boundary check and PR1's process-start scan to every outside thing: it parses each non-test
Go file of the module and reports each import or call that reaches the outside world outside the door modules.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| B1 | `se/internal/checks/boundary/imports.go`: `Imports(fsys, doors) ([]msg.Finding, error)`, rule `boundary.import`, the same parse rules as VC1.3 G1 (`go/parser`, no test files, no `testdata`, `vendor` or hidden folders) and the same finding form (G5). | Reuse of a merged pattern. | A separate tool. |
| B2 | What counts as the outside world: an import of `os`, `os/exec`, `os/signal`, `net` and its subpackages, `syscall`, `golang.org/x/sys`, a Git library (VC1.3 G2), or a model client (an import path with `anthropic` or `openai`); and a call of `time.Now`, `Since`, `Until`, `Sleep`, `After`, `AfterFunc`, `Tick`, `NewTicker`, `NewTimer`. Importing `time` for durations is fine. | IT29's list: file system, Git, os/exec, net, time, a model client. Time is the clock port's (CL1); a duration is no clock. | Forbid the `time` import: every timeout value would break the rule. |
| B3 | The doors: `internal/io/**`, `cmd/**` (the mains wire the real doors), and named files with a reason each (the hub's transport and detached start, as PR1 P2 names). | Doors meet the world; mains build them. | Allow whole old packages: the rule would hide new breaks there. |
| B4 | Today's offenders in old code are named, each with a reason and the package that will move it behind a door. A named file that no longer breaks the rule is an error, so the list only shrinks (PR1 P2, VC1.3 G3). | The brief: name an offender, do not change another package. | Fail the build now: old SE's packages would all fail. |
| B5 | Each folder of `internal/io/` maps to one outside thing of `ports.yaml` (`git` to `git`, `clock` to `clock`, ...). A door with no outside thing, or an outside thing with no door, is an error finding. The map is a table in the check, with the reason for each pair. | IT29: each boundary module has a contract. | Name matching by folder name: `logfile` and `statedir` share `state-folder`. |
| B6 | VC1.3's Git check stays as it is; the import check calls it for the Git part, so a Git call is reported once. | One rule per thing. | Two reports for one call. |
| B7 | It runs as a Go test over SE's own module (VC1.3 G6), not in `se check` for projects. | The rule is about SE's code. | |

## Ports and message types

None. It reads Go source through an `fs.FS` and gives `msg.Finding` values.

## Tests

`se/internal/checks/boundary/imports_test.go` (`fstest.MapFS`, and the tree test on `os.DirFS` of the module):

- I-1 `TestPlantedOsImportIsError` (the card): a planted module outside the doors that imports `os` gives one
  error with its path and line.
- I-2 `TestEachOutsideKind`: `os/exec`, `net/http`, `syscall`, a model client import and `time.Now()` each give one;
  `time.Second` gives none.
- I-3 `TestDoorsMayTouch`: the same code inside `internal/io/` and `cmd/` gives none.
- I-4 `TestNamedOffenderStillNeeded`: a named file that no longer breaks the rule is an error.
- I-5 `TestEachDoorHasAnOutsideThing`.
- I-6 `TestTodaysTree`: SE's module has no finding beyond the named offenders.
