# For the owner: what a push and a release could still lose

1. **Each hub in a test compiles the contracts of SE again** (`Local.Spawn` in `se/internal/hub`, `hubkit.Contracts`). In the tests of `land` that was two thirds of the time. When a machine of the tests
   took the contracts that the process compiled before, the tests of the other modules that start a hub would get faster too. How much was not measured. Lost: nothing that is known.
2. **A module that wants to make a push narrower needs its neighbours.** `land` names 41 elements of the checks, 39 of the test runner and 37 of the state. One question to each, "may this commit go", would halve
   them, and it changes `checks`, `testsel` and `state`, which other entries change now.
3. **The first push of the default branch does not ask for a look that waits for a yes.** `se push` from a work branch stops for it (`Waits`), and `PushWork` on the default branch does not read it. It was so
   before this entry. Read in the code, not tried.

**Not tested on this branch:** the tests with real programs (`SE_REAL=1`), and a run with the race detector.
