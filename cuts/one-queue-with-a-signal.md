# A watch waits for its next entry with a condition

**Nobody notices it.**

- **What is different:** the queue of a watch woke its reader over a channel with room for one word. Now it uses `sync.Cond`, which is made for this.
- **The harm** that the channel prevented: a reader that sleeps while an entry waits. The condition prevents it too, as both hold the lock of the queue.
- **The one rule:** look at the queue under its lock, and sleep only when it is empty and open.
- **What is lost:** nothing.
- **How it comes back:** revert the change of `watcher` in `watch.go`.
