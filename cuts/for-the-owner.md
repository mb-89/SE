# What we left in, for the owner

These would save lines, and each one takes something away. So they stay.

1. **The counts of who uses a resource** (`claims.go`, `claims_daemon.go`, about 320 lines). No program of SE asks for them today; MOD2 #2863 plans them.
   Proposal: decide with that issue whether they come. Without them the hub also needs no connection to the system account.
2. **A hub that ends because a part of its own is stuck** (about 70 lines in `daemon.go`, `parts.go` and `core.go`). The parts of the modules run in a program of their own now.
   In the hub only two small functions can be stuck. Proposal: a finding is enough there, and the restart goes.
3. **The services of NATS** (`services.go`, about 100 lines). SE counts by itself for `se hub services`. The micro services serve only somebody who asks with the tools of NATS.
   Proposal: ask whether anybody does.
4. **Each value is written at the start of a workspace with its default.** The reader has the same defaults, so an entry that is not there could mean the default.
   Each new workspace would then start without a hundred writes. An older SE that is still open would read nothing. So this needs a step for both.
5. **The programs in memory** (`fakeprocs.go`, 184 lines) are for the tests of the hub only. They could be a test file. That moves lines and saves none, so we did not count on it.
