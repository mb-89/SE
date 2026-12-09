# i8-os: the OS door and the finding se-009

## Part 1: the OS door (C44)
- Built `se/internal/io/osdoor/`: Real (Go `os`, `os/exec`, `filepath`; flock on Unix, LockFileEx on Windows) and
  Fake (an OS the test names, a table of taught programs). Both share `sys`: separator, line ending, package manager
  (`apt install -y` / `winget install --id`), and the first meaningful line of a failed install.
- The contract suite passes on the fake and with `SE_REAL=1` on Linux. Real `Install` uses `sudo -n apt` when SE does
  not run as root, and refuses with the C44 remedy when the manager is not on the PATH.
- Fake: a taught line answers its run and any run that starts with it plus a space ("apt install" answers every
  install); the longest match wins. `Fake.Mode` changes the real file (tests hand it temporary files).

## Part 2: se-009 at session start (F40, S1.r4)
- `osdoor.Suite(door)` runs each C44 use once (u1 name ... u7 install of vale) and names the failed ones
  ("C44.u7: ..."). The fake's shell answers `echo`, and its package manager installs unless told to fail.
- E7 `testsel.OSSuite` / call `E7.os_suite {tested_on}` gives se-009: info on a pass, a warning naming the failed
  cases. E1 `install.TestedOn()` gives ["linux"]. E2 `state.Start` calls `E7.os_suite` through `x.Calls` (testsel
  imports state, so no direct call) when `x.OS` names a system not in TestedOn; the finding goes in the answer.
- `sio.IO.OS` is wired (with the integrator's leave): `cmd/se` main and real mode hand `osdoor.Real{}`; memory mode
  hands `memory.door()`, the fake of the case's os step (fail, fail output, installed, `manager: none`, takes),
  Linux when the case has none. `internal/app` registers `E7.os_suite`. F40.vb/vc/ve/vf and S1.r4/r4b/r4c pass.
  F40.vd fails until `se push release` says "tested on: <x.OS.Name()>" (i1-push).
- Open: the suite runs inside the session start, not in the background (no background run exists yet, C19
  `se test --suite os --background` is a command of E4/E7); move it to the programs module's background start once
  i5-checks lands one. On a real untested system the install (u7) can take
  longer than the 5 s of C25. TestedOn is a constant until the installed release records its systems (C01 use 4).
