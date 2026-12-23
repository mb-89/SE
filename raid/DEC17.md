---
id: DEC17
template: se-std/item/raid
type: decision
probability: 2
impact: 3
state: open
from: The person; CR-15
tripwire: the run without the hub is clearly cheaper or faster
---

The hub is an embedded NATS server: fast, parts can run on other machines, and other languages can connect. Kept by convergence. The hub can be switched off, as an experiment (CR-17). When it is off, the subjects resolve at start to direct calls inside the process, and the hook client reaches the daemon directly. The next benchmark round runs with and without the hub.
