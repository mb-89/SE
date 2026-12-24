# For the owner: what could go in the door of Git, and stands here still

1. **The pull requests, releases and pages of `io/forge`, with their ports and their double in `se/internal/issues`:** 272 lines in `pulls.go`, about 100 of the ports and 280 of the double. No program calls them, and
   the flow tool has a client for GitHub too. Lost: SE itself could not open a pull request or a release on GitHub.
2. **`BranchDelete`** of the port of Git: no program calls it (#2801 has it). Lost: the retro could not clean up branches without a new method.
3. **`Shallow`** says the same as `Cut`: a clone is shallow where `Cut` is not empty. One caller, in `learn/retro.go`. Lost: a name that reads well.

**Not tested on this branch:** the tests that start a real git (`SE_REAL=1`), Windows, and a run with the race detector. In their place each method of the door was called on a real git in a temp folder, on the
start and on this branch, and the answers compared; and each start of git was made to fail once in 39 operations, which gave no wrong answer that the start does not give too.
