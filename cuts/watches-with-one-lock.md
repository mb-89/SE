# The watches of a bucket have one lock, and a consumer has no code of its own

- **What is different:** In `watch.go` the consumer kept its watchers in a map of maps behind a second lock. Now `watches` has the one lock. Its queue is `module.Queue` now, which the lines of
  a record use too. Each had one of its own.
- **For whom:** Nobody notices it: a user, an agent and a module see the same words and the same order.
- **The harm that it prevents:** each consumer wakes the hub every 5 seconds, so all watches of a bucket share one. A slow watch holds no other.
- **The one rule that does it now:** one consumer for each pattern, one queue for each watch.
- **What is lost:** nothing. While a consumer starts, an entry for another one waits; it does not go. A watch after the end of the
  connection still asks for a new consumer, for `run` takes the ended one off the list.
- **How it comes back:** revert the change of `watch.go` and of `watching` in `local.go`.
