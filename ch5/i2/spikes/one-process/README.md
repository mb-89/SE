# One process: numbers for hub-pugh-2.md

`main.go` measures one design of SE from the outside, with the built `se` and `se-hook` of a folder. Each run has a
home, a runtime folder, a hook port and two small projects of its own. It never uses the installed SE. It runs on
Linux only, as it reads `/proc`.

```sh
go build -o bench .
./bench -bin <folder with se and se-hook> -name one -part speed   # or memory, check, swap, fault, slow, memfault, two
```

- `check` needs `-repo <a clone of the repository>`.
- `fault`, `slow` and `memfault` need a build with planted faults: `plant/plant.sh <a copy of se/> <output folder>`.
  An ask that holds `fault-panic`, `fault-goroutine`, `fault-hang`, `fault-spin` or `fault-memory` starts the fault.
  The guard has the faults (today in the hub process), and so has sedoc (today in the module host).
- `memfault` ran under `ulimit -v 5000000`, so a process that takes all memory ends as on a full machine.

`results/` holds the raw lines. `today` is `se/` of main. `today-fix` is the same with the fix of the contract
checker only. `one` is this branch. The machine is a Linux container with 4 cores, not the reference machine.

How to read a line of `swap` and `fault`: three sessions ask all the time while the event happens. A hook asks for a
push that the guard must deny. "Passed with no check" is an answer without the guard, so it counts as lost.

The memory lines of `one` "before the fix of the checker" show the leak that main has too.

The files `merged-*.txt` are the newest: `base` is the overhaul branch at `cfbb386`, `one` is this branch after it took
that work over. The older files compare with main at `4b24f4e`.
