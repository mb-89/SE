# i8-os: the OS door and the finding se-009

## Part 1: the OS door (C44)
- Built `se/internal/io/osdoor/`: Real (Go `os`, `os/exec`, `filepath`; flock on Unix, LockFileEx on Windows) and
  Fake (an OS the test names, a table of taught programs). Both share `sys`: separator, line ending, package manager
  (`apt install -y` / `winget install --id`), and the first meaningful line of a failed install.
- The contract suite passes on the fake and with `SE_REAL=1` on Linux. Real `Install` uses `sudo -n apt` when SE does
  not run as root, and refuses with the C44 remedy when the manager is not on the PATH.
- Fake: a taught line answers its run and any run that starts with it plus a space ("apt install" answers every
  install); the longest match wins. `Fake.Mode` changes the real file (tests hand it temporary files).
