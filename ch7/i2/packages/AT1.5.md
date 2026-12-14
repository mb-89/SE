---
id: AT1.5
title: Boundary import check
group: AT1
serves: [Q11.d]
in: [AT1.2, VC1.3]
where: [se/internal/checks/boundary/]
estimate_min: 240
---
# AT1.5 Boundary import check

**Bottom line: built, all tests green; ready for output review.** A static check of SE's Go source, run by
`go test`, keeps the outside world in the doors. The hub is no door any more (DEC-U63): its 19 uses of the
outside world now go through doors. Each of the 34 old breaks is fixed or kept out by a rule the check enforces.

**Outcome:** A test tells you at once when code reaches the outside world without going through a door.
Reached: `go test ./...` fails with one finding per break, and SE's tree has none.

## For the person

- Answer to your note: (1) The hub is no door (DEC-U63). Its process start, files and clock go through doors: a
  process door `sio.Process` in `internal/io/programs/`, a private files door and the clock port (B3, B11).
  (2) Nothing is less strict: each old break is fixed or kept out by a rule the check enforces (B4, B10).
- Test support stays out of scope; the check gives an error when non-test code imports it (B4).
- A main only wires doors: a fixed list of entry names of `os`, `os/signal` and `syscall` (B10).
- Your choice: the hub's NATS transport (a loopback port, the NATS client) counts as fabric, not as the network.

## Changes at bless

The person blessed with two changes. DEC-U63: "The hub is not a door." And: "we can't be less strict than in the
past. If they were false positives, that's okay, but if they are actual findings, then we need to fix them."

- B3: the doors are `internal/io/**` only. The hub is no door; its uses of the world go through doors (B11).
- B4: test support stays out of scope, with a new enforced rule: only test code and test support import it.
- B10 is new: a main may use only a fixed list of entry names of `os`, `os/signal` and `syscall`.
- B11 is new: the hub reaches the world through `hub.Doors`, which the mains build.
- Tests: I-3 drops the hub; I-7 becomes `TestHubIsNoDoor`; I-8 becomes `TestMainWiresDoors`; I-9 adds the import
  rule of test support.

## Interfaces

| Way | Who | Through what | Messages |
|---|---|---|---|
| Run the check | person, agent | `go test ./internal/checks/boundary/` in `se/` (also part of `go test ./...`); the test `TestTodaysTree` | the test fails with each finding's text |
| Call the check | another Go test (later: a module repository's own test, DEC-U46) | Go calls `boundary.Imports(fsys fs.FS) ([]msg.Finding, error)` and `boundary.Doors(fsys fs.FS) ([]msg.Finding, error)`, `fsys` the module's top folder | `msg.Finding`: `id` (`boundary.import@<path>:<line>`), `rule` `boundary.import`, `severity` `error`, `path`, `line`, `cause`, `expectation`, `remedy` (the door to use), `link`; an error only when a file does not parse or `ports.yaml` is missing |
| Read why | person, agent | `se help boundary.import` | help entry of kind `rule` |
| Start the hub | se's main | `hub.ForSE(dir, env, hub.Doors{Files, Process, Clock})`, `hub.Serve(dir, idle, done, doors)` | Go calls; no change on the bus |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| B1 | `imports.go`: `Imports(fsys)`, rule `boundary.import`. Parse rules and finding form of VC1.3 (`go/parser`, every file whatever its build tag). The rules are constants of the check. | Reuse; the implementer fixes the rules. | A rules list the caller passes in. |
| B2 | Outside world: imports of `os`, `os/exec`, `os/signal`, `os/user`, `net/**`, `syscall`, `golang.org/x/sys/**`, a model client; a use of `time.Now`, `Since`, `Until`, `Sleep`, `After`, `AfterFunc`, `Tick`, `NewTicker`, `NewTimer`, also as a value. Durations are fine. | IT29; time is the clock port's (CL1). | Forbid the `time` import. |
| B3 | The doors: `internal/io/**` only. | DEC-U63: only a door touches the world; the hub is fabric. | The whole hub as a door (hid 19 real uses). |
| B4 | Out of scope: `_test.go`, `tests/**`, `internal/testkit/**`. A non-test file outside them that imports them is an error. | Test support meets the world on purpose; the rule proves it never reaches a shipped program. | Check test support too: the benchmark needs the real clock. |
| B5 | `DoorOutside()` maps each folder of `internal/io/` to outside things of `ports.yaml`; `NoDoor()` gives the outside things with no door and why. A gap either way is an error. | IT29: each door has a contract; a new outside thing forces a decision. | Name matching. |
| B6 | VC1.3's Git check keeps Git libraries and Git program starts. | One report per call. | Two reports. |
| B7 | It runs as a Go test over SE's module, not in `se check`. | The rule is about SE's code. | A project rule. |
| B8 | SE's own parser, not a ready-made linter (see the send-back version). | Runs in `go test`, reads Windows files on Linux, no new dependency. | depguard, forbidigo, golangci-lint. |
| B9 | The frame takes a files door: the style check, the temporary vault and the page go through `sio.Files`. `frame.Real()` is gone; a main builds the doors. | No grandfathering. | A finding for PG1.4. |
| B10 | A main may use only `os.Args`, `Stdin`, `Stdout`, `Stderr`, `Exit`, `Environ`, `Getenv`, `Getwd`, `TempDir`, `UserCacheDir`, `Interrupt`, `Signal`, `signal.Notify` and `syscall.SIGTERM`. Other world imports and clock reads in a main are errors. | "A main only wires doors", as a rule the check can enforce. | Mains as doors (too loose); no world in mains (they must read their arguments). |
| B11 | The hub takes `hub.Doors`: `Files` (a private files door of its runtime folder), `Process` (`sio.Process`: own path, own id, detached start) and `Clock`. The static router takes its own clock. | DEC-U63. The detached start moved from the hub into the programs door, with its Windows starter. | A new door folder: the programs door already starts programs. |

## Today's offenders

The old scan: 34 breaks in 15 files (non-test files outside `internal/io/` and `cmd/`).

| Where | Breaks | What happened |
|---|---|---|
| `internal/hub/daemon.go` (`os`; `NewTicker`, `Now` x4, `Since`, `Sleep`) | 8 | fixed: files door, `Process.Pid`, clock port |
| `internal/hub/real.go` (`os`, `os/exec`, `time.Since`) | 3 | fixed: files door (claim line holds the clock's time), `Process.Detached` |
| `internal/hub/detach_unix.go`, `detach_windows.go` (`os`, `os/exec`, `syscall`) | 5 | fixed: moved into the programs door |
| `internal/hub/start.go` (`os.TempDir`) | 1 | fixed: the main gives the temp folder to `hub.Dir` |
| `internal/hub/static.go` (`time.After`) | 1 | fixed: the static router waits by its clock |
| `internal/hub/fakehub/fakehub.go` (`os`) | 1 | moved to `internal/testkit/fakehub`: test support (B4), only test code imports it |
| `internal/pages/frame/frame.go` (`os`) | 1 | fixed (B9) |
| `internal/testkit/cost/` (`os`, `os/exec`, 6 clock reads) | 9 | test support (B4), only test code imports it |
| `tests/fake`, `tests/sandbox/reset`, `tests/cases/casegen/write` mains, `tests/runner/judge.go` (`os`) | 4 | test support (B4), only test code imports or builds it |
| `internal/guard/shell/cmd/se-shell-hook/main.go` (`os`) | 1 | main (B10): uses only stdin, environment, stdout, stderr, exit |
| New under B10: `cmd/se-hook/main.go` (`os.Stat`) | 1 | fixed: the process door refuses a missing program |

The mains: `cmd/se`, `cmd/runme` and `se-shell-hook` only wire. `cmd/se-hook` did one piece of work, now in the
door. `tests/fake` does work (it reads a version file and writes a log), but it is a fake program in test support.

## Tests

`se/internal/checks/boundary/imports_test.go` (`fstest.MapFS`, and the tree test on `os.DirFS`):

- I-1 `TestPlantedOsImportIsError` (the card), I-2 `TestEachOutsideKind`, I-3 `TestDoorsMayTouch`.
- I-5 `TestEachDoorHasAnOutsideThing`, I-6 `TestTodaysTree` (`Imports` and `Doors` give no finding).
- I-7 `TestHubIsNoDoor`, I-8 `TestMainWiresDoors`, I-9 `TestTestSupportIsOutOfScope`, I-10 `TestOtherOSFileIsRead`.
- `TestBrokenFileIsAnError`, `TestImportRuleHasHelp`.
- Files door: the contract case "remove: an empty folder goes" (both modules), `TestRealPrivateModes`.
- The hub's suites, the frame's suites and the element suites on the fake hub stay green, hub on and hub off.

## Red

Against a stub `Imports` that gave no finding:

- I-1: `0 findings, want 1 at internal/plant/p.go:3`; I-2, I-9 the same; I-7: `... at internal/hub/lock.go:3`;
  I-8: `... at cmd/se/main.go:5`; I-10: `... at internal/plant/x_windows.go:5`.
- `TestBrokenFileIsAnError`: `a broken file passes`. I-5: `row with no door: []; want one error naming gone`.
- I-6, with the check built and before the fixes: 21 findings. 19 in the hub (`internal/hub/daemon.go:6 ... imports
  "os"`, `daemon.go:68 ... time.NewTicker`, ...), `internal/pages/frame/frame.go:9 ... imports "os"`, and
  `cmd/se-hook/main.go:74 ... uses os.Stat in a main`.
- Files door, the fake: `a folder with a file in it was removed`. The real module and the private modes passed at
  once: `os.Remove` already refuses a full folder, and the modes were written before their test.

## Output

### For the person

- What SE does: `go test ./...` fails with one error per reach of the outside world outside `internal/io/`,
  with the file, the line and the door to use. SE's tree has none.
- All 34 old breaks are in "Today's offenders": 19 fixed (18 in the hub, the frame), 15 out of the system by an
  enforced rule (test support, and the `se-shell-hook` main). The main rule found one new break in `se-hook`;
  it is fixed.
- Your choice: the hub's NATS transport counts as fabric; the check sees no break there, as before. Say so if the
  bus itself must go through a door.

**Outcome reached:** `go test ./...` fails with one finding per reach of the world outside a door; SE's tree has
none.

- `se/internal/checks/boundary/imports.go`: `Imports`, `Doors`, `DoorOutside`, `NoDoor`; help entry
  `boundary.import` in `internal/registry/manifests/checks.yaml`.
- `se/internal/io/io.go`: `sio.Process`; `Remove` also removes an empty folder.
- `se/internal/io/programs/process.go`, `detach_unix.go`, `detach_windows.go`: `programs.Process`.
- `se/internal/io/files/real.go`: `Private`, `ModesHold`; the fake removes an empty folder.
- `se/internal/hub/`: `Doors`, `ForSE(dir, env, doors)`, `Serve(..., doors)`, `Dir(..., temp)`,
  `NewStatic(clock)`. `se/internal/testkit/fakehub/` (moved). The mains wire the doors.
- `se/internal/pages/frame/frame.go`: `Frame.Files`, `CheckStyle(files, dir)`; no `Real()`.

`gofmt`, `go vet ./...`, `GOOS=windows go vet ./...` and `go test ./...` pass in `se/`, after the merge of the
night branch. `SE_REAL=1` passes for the files door, the programs door, the hub, `cmd/se` and `cmd/se-hook`.

**Differences from the design input:** no new door folder: the process start went into the programs door. The
static router got its own clock, not the bus's: a bus on a fake clock still times out a hung responder.

**Findings for later packages:**

- PG1.4: the frame removes a failed page through the files door as `PG1 Pages`. In the repository that needs an
  owner row, else the page stays.
- VC1.3: `GitDoors()` is still a list of named files that only shrinks. DEC-U52 asks for a rule instead.
- PR1: `programs.Real.Detach` says it starts SE in its own process group but sets no session. `Process.Detached`
  does; the two could share it.

## Merge port

estimate_min: 60. AT1.5 brought onto the night branch after BM1.1, AB6, PG1.2, PG1.4 and PG3.1 reached it.

### For the person

- **Bottom line:** merged; the check finds no break on the night branch; all Go checks pass.
- Your choice: a new door `internal/io/browser/`, named by role, leads to the browser of `ports.yaml`. It holds
  PG1.2's handler of one served page file and the two page addresses (`FileLink`, `LiveLink`). `browser` leaves
  `NoDoor()`: its reason ("no SE code reaches it") was no longer true.
- Rejected: an HTTP door named after the protocol (DEC-U67: role, not technique); the handler in the programs door
  (it starts servers, it does not speak HTTP); a door method for the address only (the handler would stay a break).
- Starting the file server on a port and opening the browser stay where PG1.2 put them: the `Servers` and
  `Browser` ports. No real `Browser` or `StartFile` is built yet; that is PG1.2's open point, not this port's.
- Two mains did work: `cmd/se` resolved its own path (now `programs.Process.Installed`), `se-replay` opened its
  folder (now `files.Folder`). Rejected: add them to B10's list of allowed names (that loosens the rule).

### What changed in the port

- `cmd/se-hook/main.go`: BM1.1's `hookclient.RunWith` kept; the hub opens through doors (`hub.ForSE(hub.Dir(...),
  env, doors)`). Its real test gives the hub its doors.
- `internal/pages/frame/frame.go`: PG1.4's and PG3.1's additions kept, without `os`. `view/real_test.go` and
  `review/real_test.go` build the frame with its doors, as the frame's own real suite does (B9).
- Every new import of `internal/hub/fakehub` now points at `internal/testkit/fakehub`.
- `tools/benchmark/replay`: `hub.NewStatic` takes its clock.
- `internal/pages/data/fileserver.go` is gone; its test moved to the browser door with a new test of the
  addresses. `open.go` builds its links through the door.
- New door tests (`SE_REAL=1`): `TestRealInstalledResolvesLinks`, `TestRealFolderReadsTheFolder`.

Checks: `gofmt`, `go vet ./...`, `GOOS=windows go vet ./...` and `go test ./...` pass in `se/`. `SE_REAL=1` passes
for the files, programs and browser doors, the hub, `cmd/se` and `cmd/se-hook`.

### Time

- **Work:** 25 (the browser door, the two main fixes, the frame test port).
- **Overhead:** 15 (reading the brief and the package, the merge, full test runs).
- **Lost:** 3 (a `git rm` refused for a staged file).
