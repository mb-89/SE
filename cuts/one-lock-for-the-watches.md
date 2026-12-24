# The watches of a bucket have one lock

**Nobody notices it.**

- **What is different:** each consumer had a lock of its own, beside the lock of the bucket. Now the one lock guards both.
- **The harm** that the second lock prevented: a consumer that starts holds up the entries of another one. That start is one request to the hub, so the wait is short.
  The entries wait in the queue of NATS, and none is lost.
- **The one rule:** a watcher has a queue of its own, so a slow one holds no other.
- **What is lost:** nothing. `TestRealTheWatchesShareOneConsumer` still shows both: one consumer, and a slow watch that holds no other.
- **How it comes back:** revert the change of `watch.go`.
