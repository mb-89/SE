# The counts of the claims are published where they change

- **What is different:** In `claims.go` the tally gave each changed count back, and its two callers published it. Now it publishes itself, by a function that it gets. The hub no longer ends its own subscriptions one by one
  before it closes their connection, and it exports the claims once and not for each workspace.
- **For whom:** A watcher of a count can hear of a change a moment before the claimer gets its answer. Before, it was the other way round. No program uses the claims yet (#2863 plans it).
- **The harm that it prevents:** a module version may only end when nobody uses it any more.
- **The one rule that does it now:** a count that changed is told, whoever changed it.
- **What is lost:** nothing.
- **How it comes back:** revert the change of `claims.go`, `claims_daemon.go` and `static.go`.
