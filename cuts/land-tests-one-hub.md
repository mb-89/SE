# The tests of a push and of a release share one hub

**What is different:** the tests of `se/internal/land` start one machine with one hub, and each of their worlds has a workspace of its own on it. Before, each world had a machine and a hub of its own.
**For whom:** who runs the tests. No user notices it.

- **The harm that it prevented:** one world sees what another one wrote.
- **The one rule:** a workspace shares nothing with another one, as with two projects on one real machine.
- **What is lost:** nothing that a test asks. No test of `land` ends its hub, and each fault is made between the command and the hub, not in the hub.
- **What it brings:** a hub compiles the contracts of SE at its start, and that was two thirds of the time. The tests take 70 s of the processor and not 227 s.

**How it comes back:** `hubkit.Machine` and `hubkit.Open` in `indexHub` in `se/internal/land/dev_test.go`.
