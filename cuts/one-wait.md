# One wait for an answer, and one way to look again

- **What is different:** `awaited` in `forward.go` asks something in the background. It waits for the answer, for an end or for a time. The forward, the supervisor, a
  bus that asks itself, and the router with the hub off use it. Each had its own code. `looks` in `last.go` looks again until a thing is there. Four places had a
  loop for that. They are the start of the server, a hub that leaves, the word to another hub, and the machine in memory.
- **For whom:** nobody notices it. The words of each refusal are the same.
- **The harm that it prevents:** a caller waits for ever, or for its whole time when nobody can answer any more.
- **The one rule that does it now:** the first of the answer, the end and the time counts.
- **What is lost:** nothing. A limit of 0 now means none; no caller gives 0.
- **How it comes back:** revert the changes of `forward.go`, `supervise.go`, `route.go`, `static.go`, `last.go`, `daemon.go`, `handover.go` and `local.go`.
