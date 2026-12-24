# The router with the hub off keeps its buckets and streams in one way

- **What is different:** Two registries of names are gone from `values.go` and `streams.go`: `once` of `records.go` does it. Each act on a bucket in memory goes through `use`.
  It looks at the connection, takes the lock and acts. `Keys`, `Under` and `All` read the entries in one function.
- **For whom:** Nobody. An empty bucket now gives no list of keys in place of an empty one; its callers only loop over it.
- **The harm that it prevents:** with the hub off, two buses of one process share their values. A closed connection refuses each act.
- **The one rule that does it now:** `use` checks the connection and holds the lock for every act.
- **What is lost:** nothing. The watchers still run after the lock is free, so one may write again.
- **How it comes back:** revert the change of the three files.
