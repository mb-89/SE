# E10 evidence: I/O modules, fakes held by a contract suite, block lists (CR-3)

A cheap iteration, 8 Dec 2026, Go 1.24.7. Run from this folder: `go test ./...` and `go run ./blockscan sample`.
Throw-away: chapter 8 writes E10 again.

1. **One contract suite, two modules.** `files/` holds the files I/O module (C36): an interface, the real module on
   the disk, and a fake that is a map. `files/contract_test.go` runs the same four cases against both: write then
   read, a write to a path another element owns is refused with the owner, a missing file, a list. Both pass. The
   owned-path rule of C02 sits in the module, so no element can write outside its paths by mistake.
2. **Block lists are a check, not guidance.** `blockscan/` reads three block lists (files, programs, clock) and
   scans Go files with the Go parser. On `sample/` it reports the three walks around a module (an `os/exec` import,
   an aliased `time.Now`, an `os.WriteFile`) and nothing inside the modules that own them: 3 of 3. On SE's own
   `se/` folder it reports 13 uses in `se/tests/runner_test.go`: the first 7.2 runner spawns the binary and uses the
   real disk and git in every case. Under C9 it must run the cases in memory against the fakes; the real calls stay
   in the I/O modules' suites.
3. **The cost of a spawn.** `spawn/` answers "not implemented" 100 times by a spawned stand-in binary and 100 times
   by an in-memory call of the same main shape: 1.49 ms against 0.34 µs each. With a temporary git repository per
   case, the first runner took about 0.1 s a case (5 cases, 0.47 s); 200 cases would take some 20 s of the 120 s
   suite budget (Q11) before any real work. quack v5 measured the same shape: 8 spawning tests 862 ms, 33 in memory 43 ms.

What it does not show: the git, programs and harness modules (their fakes are larger: commits and trailers in memory,
a taught-command table, the recorded events of wave 0); the block lists read from the contracts instead of a table.
