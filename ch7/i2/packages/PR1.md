---
id: PR1
title: Programs
group: PR1
serves: [Q11.d, Q11.e]
in: [HUB1.2, MSG1.2]
where: [se/internal/io/programs/]
---
# PR1 Programs

## What the package does

It runs outside programs with an argument list, never through a shell. It is the Programs element on the hub: it
answers `programs/run` for the four programs of the contract (go, vale, git-cliff, jj) and logs each run with
`log/append`. It is also the one Go package that starts processes. A module scan proves that. Other packages may
start a process only through a named door exception with a reason. On Windows, the module builds the command line
itself with a pure function, so the quoting is tested on Linux.

There is no design input of a PR1 group in `prelim/design-input/`. The decisions below come from the card, the
contract `programs/run`, the old module and the HUB1.1 and HUB1.2 findings.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| P1 | Narrow and extend the old module in place. The door `sio.Programs` (`Real`, `Fake`) stays for its old callers. A new element `Runner` answers `programs/run` on the port of instance `programs`, with its own closed list: go, vale, git-cliff, jj. | The contract's `assume` names these four. The old callers (testsel, learn, install, app) still need the old door until their packages move to the hub. | Cut the old list to four now: the old features (pytest, jest, claude, copilot, RAID check lines) break. |
| P2 | Named door exceptions, not "everything through PR1". The scan allows a process start only in `programs` and in named files: the Git door (`io/git/real.go`, `io/git/kept.go`), the hub's detached start (`hub/real.go`, `hub/detach_unix.go`, `hub/detach_windows.go`) and the OS door (`io/osdoor/real.go`). Each has a reason in the test. A file on the list that no longer starts a process fails the test, so the list only shrinks. | The contract gives `programs/run` only the programs "that no other I/O module owns": Git belongs to the VC door. The kept `git cat-file` needs a long-lived pipe that request and answer cannot carry (VC1.1). The hub must start before any bus exists, so its start cannot go through `programs/run`. | Route every start through a Go function of PR1: the other door would still choose program and arguments, so the gain is only the letter of the scan, and the hub's detach and the kept pipe would need new start forms here. |
| P3 | The scan works on the parsed Go files of the module (not test files): an import of `os/exec`, or a call of `os.StartProcess`, `syscall.StartProcess`, `syscall.ForkExec` or `syscall.Exec`. | An import is the plain sign of a start; the four calls are the other ways in the standard library. Test files may start processes in their own suites (the real suites). | A text search: it matches comments and strings. |
| P4 | No shell: `Runner` refuses any program outside its list, so no shell can be asked for. The old list keeps `sh` as a named exception (RAID check lines, F22). On Windows, a program that resolves to `.bat` or `.cmd` is refused, because Windows runs it through `cmd.exe`. | "Never a shell" (the card). A batch file reads its arguments with `cmd.exe` rules, which no argument list can make safe. | Quote for `cmd.exe` too: no quoting is safe for every batch file. |
| P5 | On Windows, `Real` sets `SysProcAttr.CmdLine` from the pure function `WindowsCommandLine`. The function follows the rules of `CommandLineToArgvW` and the C runtime. An argument with a NUL byte is refused on every system. | The test then checks the line that really runs. Go's own `syscall.EscapeArg` exists only on Windows, so a Linux test cannot call it. | Trust Go's quoting: no test on Linux could show it. |
| P6 | Every program `Real` starts gets `SE_WORKSPACE_TOKEN` and `SE_WORKSPACE` of the open bus, when one is open. `Real.Hub` gives them; `hub.Lazy.ChildEnv` and `hub.Bus.ChildEnv` give the pair. Without an open bus, the child inherits the process environment. | HUB1.2 finding: whoever starts a child SE process must set both. A child of an agent can be an se hook. | Set them only in `Detach`: an interactive agent session starts se hooks too. |
| P7 | The answer of `programs/run` is `#Answer` with `text` the program's output (stdout, then stderr). A non-zero exit is an answer, not a refusal. A missing program, a program not on the list or an ask outside `assume` is a Q5 refusal. | The contract's examples in `checks` read "FAIL" or "ok" from `text`. Q5 for every refusal. | A refusal on a non-zero exit: `go test` with a failing test is a normal answer. |
| P8 | Each run calls `log/append` with kind `operation` and the command line as text, in the session of the ask. An ask with no session logs nothing. | The contract's `programs.log` port. A log line needs a session (`#Log`). | A made-up session name. |

## Ports and message types

- Answers `programs/run` (instance `programs`, port `run`): asks `request`, answers `answer`.
- Calls `log/append` (port `log`): asks `log`, gets `answer`.
- Uses the door `sio.Programs` to run the program, `sio.HubPort` from HUB1.2, and the kit and fake hub of MSG1.2 and
  HUB1.2.

## Tests

- T1 `TestContractAnswersVale` (contract `programs/run` 1): the example "vale on the changed prose"; the answer meets
  `#Answer` and holds vale's output; the only calls are `log/append`.
- T2 `TestContractRefusesNewer` (contract `programs/run` 2): the example's ask with `v: 2` is refused with Q5, by the
  hub and by `RunRaw`; nothing runs.
- T3 `TestContractLogSendsWithinAssume` (contract `log/append` 1): each `log/append` ask the element sends is a `#Log`
  that meets the kit fixture.
- T4 `TestContractLogTakesTheAnswer` (contract `log/append` 2): the scripted answer "an operation"; the run does not
  fail.
- T5 `TestRunRefusesOutsideAssume`: a shell, git, an extra key, a bad argument list, no program; each a Q5 refusal,
  and the door runs nothing.
- T6 `TestNoProcessOutsidePrograms` (the card, first part): the module scan with the named exceptions.
- T7 `TestNoShellOnTheLists`: the element's list holds no shell; the old list holds only the named `sh`.
- T8 `TestWindowsCommandLineRoundTrip` (the card, second part): fixed hard cases and random arguments come back
  unchanged through a parser of the Windows rules.
- T9 `TestBatchFilesRefused`: `.bat` and `.cmd` in any case are refused; `.exe` is not.
- T10 `TestNulArgumentRefused`.
- T11 `TestChildEnv`: the token and workspace of the bus replace inherited ones; with no bus, nothing is added.
- T12 `TestRealQuotedArgumentArrives` (real suite, `SE_REAL=1`): the test binary runs itself as the program and
  writes back its arguments and the two variables; each arrives unchanged.
- T13 `TestBusChildEnv` (hub): `Open` and `OpenSE` give the token and workspace; a lazy hub gives none before its
  first port.

## Red

The tests ran first against stubs: `WindowsCommandLine` gave "", `viaShell` gave false, `checkArgs` passed all,
`ChildEnv` gave its base, `RunList` was empty, `Run` and `RunRaw` gave no answer and no error, and
`Bus.ChildEnv` gave nil. Each test failed as below.

- T1 `TestContractAnswersVale`: `run_test.go:55: Ask: [] <nil>`.
- T2 `TestContractRefusesNewer`: `kit: want a refusal with cause, expectation and remedy (Q5), got no refusal` (two
  lines: the bytes entry point and `Run`).
- T3 `TestContractLogSendsWithinAssume`: `0 log/append asks, want 1`.
- T4 `TestContractLogTakesTheAnswer`: `run_test.go:130: Ask: [] <nil>`.
- T5 `TestRunRefusesOutsideAssume`: `kit: want a refusal with cause, expectation and remedy (Q5), got no refusal` in
  each of the eight cases.
- T7 `TestNoShellOnTheLists`: `RunList []; want [go vale git-cliff jj]`.
- T8 `TestWindowsCommandLineRoundTrip`: `[""] gave the line , which Windows reads as [""]` (one line per case).
  `TestWindowsCommandLineRefuses`: `a quote in the program path`, `a NUL byte in an argument`.
- T9 `TestBatchFilesRefused`: `viaShell(C:\npm\git-cliff.cmd) = false` (and `.BAT`, `.Cmd`).
- T10 `TestNulArgumentRefused`: `a NUL byte passed`.
- T11 `TestChildEnv`: `["PATH=/bin" "SE_WORKSPACE_TOKEN=old" "HOME=/h" "SE_WORKSPACE=old-ws"]; want [... "SE_WORKSPACE=brake-rig-1a2b3c4d" "SE_WORKSPACE_TOKEN=new"]`.
- T13 `TestBusChildEnv`: `the starter's child env: map[]`.
- T6 `TestNoProcessOutsidePrograms` and `TestScanSeesEachStart` passed in red: the scan is code of the test, and
  the module already keeps the rule. Two mutation checks showed that T6 can fail. With an empty door list:
  `internal/hub/detach_unix.go imports os/exec: only se/internal/io/programs starts processes; ...` (one line per
  door). With a planted file: `internal/plant/p.go calls os.StartProcess: only se/internal/io/programs starts
  processes; ...`.
- T12 is in the real suite; it was not run in red.

After the first build, T3 failed for a fault of the fixture, not of the element: `the element's log message lacks
the fields step, tokens that the fixture log/an-operation.yaml carries`. A program run has no step and no tokens,
and `#Log` makes both optional. As the kit's Open 3 says, a second fixture `log/a-program-run.yaml` records the
message without them.

A mutation check after green: with the doubled backslashes before a quote cut to one, T8 fails
(`["x" "\\\"" "y"] gave the line C:\Go\bin\go.exe x "\\"" y, which Windows reads as [... "\\\" y"]`).

## Design output

**Built.**

- `se/internal/io/programs/run.go`: the element `Runner` (`NewRunner`, `Serve`, `Run`, `RunRaw`), `RunList` and the
  check of `assume`. It answers `programs/run` and calls `log/append`.
- `se/internal/io/programs/cmdline.go`: `WindowsCommandLine`, `viaShell`, `checkArgs`, `ChildEnv`.
  `cmdline_windows.go` sets `SysProcAttr.CmdLine` from `WindowsCommandLine` and refuses a batch file;
  `cmdline_other.go` does nothing.
- `se/internal/io/programs/programs.go`: `Real.command` is now the one place that builds a process. `Run`, `Sealed`,
  `Interactive` and `Detach` all go through it. `Real.Hub` gives the bus's token and workspace to every child.
- `se/internal/hub/route.go`: `Bus.ChildEnv` and `Lazy.ChildEnv`; the bus keeps the token of `Start` or of the
  inherited environment.
- `se/cmd/se/main.go`: `programs.Real{Dir: top, Hub: h.ChildEnv}` with the lazy hub `h`.
- `se/internal/msg/kit/fixtures/`: `request/vale-on-the-changed-prose.yaml` and `log/a-program-run.yaml`.
- Tests: `run_test.go` (T1 to T5, T7, and a lost log line), `cmdline_test.go` (T8 to T11 and the Windows parser),
  `scan_test.go` (T6), `real_args_test.go` (T12), `hub/route_test.go` (T13).

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old tests included. `SE_REAL=1 go test
./internal/io/programs/ ./internal/hub/` passes; T12 ran on Linux. `GOOS=windows go build ./...`,
`GOOS=windows go vet` of the two packages and `GOOS=darwin go build ./...` pass.

**Differences from the design input.**

- A run whose `log/append` is refused still answers. The answer's `lines` then say that the run was not logged.
  The program ran already, and LOG1 says a lost line is never silent.
- The element's door must have the list `RunList`. The element checks the list itself too, so a door with the old
  list cannot widen it.
- No element instance `programs` is started in `main` yet. No caller (checks, learn) is built, and the lazy hub
  would then start the hub at every `se` call. The element is ready for the daemon or the first caller.

**Findings for later packages.**

- CK3.1, CK4.1, CK5.5, PC1 and the learn element: call `programs/run` with `{program, args}`. The answer's `text`
  is stdout then stderr. The exit code is not in the answer (Open 2). `go test -json` carries pass and fail in its
  output; vale's alerts are in its output.
- Any new code that starts a process fails `TestNoProcessOutsidePrograms`. Use `programs.Real` (or `programs/run`)
  or add a door to `doors` in `scan_test.go` with its reason.
- The old test `TestStartsThroughTheOSDoor` (C38 use 3) asks for the reverse rule: every start through the OS door.
  It skips today. PR1 makes the programs module the one starter, as the card says. The old test should go when
  C38 and C44 are written again.
- The old door list (C38) and the contract list differ: the old one has no vale and no jj, and has pytest, jest,
  claude, copilot, apm, contextgit and `sh`. The old callers still use it.
- On Windows, npm installs some tools as `.cmd` shims (for example git-cliff). PR1 refuses them. RUNME (IN1) must
  install the native `.exe` of vale, git-cliff and jj.
- `Real.Sealed` (C9) cuts git and proxies; Q11.e's first half builds on it. The second half of Q11.e, "a stand-in
  whose suite has not passed against the real module since either changed is an error", is not built (Open 4).

## Open

1. **Named door exceptions (P2).** Provisional decision: the Git door, the hub's detached start and the OS door may
   start processes; the test names each file with its reason. Question for the person: should the OS door's starts
   (`uname`, `cmd /c ver`, apt, winget) move to PR1? `cmd /c ver` is a shell call, which the card forbids. The hub's
   Windows detach also runs `cmd /c start` (HUB1.1 open 2). Both need a decision on C44.
2. **No exit code in the answer (P7).** `#Answer` has no field for it. Provisional decision: the output only.
   Question: should `programs/run` give the exit code, for example as a line `exit 1` in `lines`, or does every
   caller read pass and fail from the output?
3. **`sh` on the old list.** The RAID check lines (F22) run with `sh -c`. This is a shell, which the card forbids.
   Provisional decision: keep it as the one named shell of the old door (T7), because the person writes those lines.
   Question: may RAID check lines run in a shell, or must they become argument lists?
4. **Q11.e, second half, not built.** The record of when each door's real suite last passed against its stand-in
   needs a store and a check run. No card of PR1 names it beyond the sentence. Question: which package owns it (CK1,
   AT1.4)?
5. **The real Windows run is open.** T8 tests the quoting on Linux, and `cmdline_windows.go` builds. T12 has not run
   on Windows. Question: when does a Windows machine run `SE_REAL=1 go test ./internal/io/programs/`?
6. **An ask with no session logs nothing (P8).** Question: should such a run be logged in a session of the machine?
