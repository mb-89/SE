# The counts of the claims are published where they change

- **What is different:** In `claims.go` the tally gave each changed count back, and its two callers published it. Now the tally publishes it. The hub closes the connection of the claims at its end, which ends
  its subscriptions too. It exports the claims once, and not for each workspace.
- **For whom:** A watcher of a count can hear of a change a moment before the claimer gets its answer. Before, it was the other way round. No program uses the claims yet (#2863 plans it).
- **The harm that it prevents:** a module version may only end when nobody uses it any more.
- **The one rule that does it now:** a count that changed is told, whoever changed it.
- **What is lost:** nothing.
- **How it comes back:** revert the change of `claims.go`, `claims_daemon.go` and `static.go`.
