# Smaller things that were written twice

A user would not notice any of them.

- **One way to ask vc/read.** The index asks with `AskPort`, which `AskRecord` uses too. An answer that is no single item gives the refusal of `AskRecord`, and the first ask tries again for four seconds,
  as it does when nobody answers. Before, it was an error with words of its own. It comes back with `client.read` of the start commit.
- **A burst reads each file in one loop.** `items/changed` names a new file in the order of the paths, and no longer behind the known ones. Git is still asked once at most for each list, and only for a path
  that the index does not know. It comes back with the list `fresh` in `flush`.
- **One loop starts the index again** (`retry`). The waits are the same: from 50 ms, twice as long each time, 11 tries; and each minute after the folder of the project was replaced.
- **After an ask that finds the folder of the project replaced,** the old watcher tries each minute to start the index again, as it did before only when it saw the change itself. It ends with the first start that
  holds, or with the daemon. Before, a start that failed there waited for the next ask. It comes back when `run` looks at its own finding and not at `moved`.
- **An ask with no watcher leaves no mark behind.** Before, each such ask kept one entry in `waits` until the process ended.
- **The filter** gives the first refusal and stops there. `filter.Names` went: the trace is worked out when a filter reads it. Methods with no args are one line each.
- **Lists that follow the folder** `items/index`: the test of the dropped errors looks there too, with the same 12 places and reasons. The measurement of a day changes `watch.go` at its new place.
- **What is lost:** nothing.
