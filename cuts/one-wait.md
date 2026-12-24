# One wait for an answer, and one way to look again

- **What is different:** four places asked something in the background and waited for the answer, for an end or for a time. `awaited` in `forward.go` does it for
  the forward, the supervisor, a bus that asks itself, and the router with the hub off. `looks` in `last.go` looks again and again until something is there. Five
  places had a loop for that: the start of the server, a hub that leaves, the word to another hub, and two of the machine in memory.
- **For whom:** nobody notices it. The words of each refusal are the same.
- **The harm that it prevents:** a caller waits for ever, or for its whole time when nobody can answer any more.
- **The one rule that does it now:** the first of the answer, the end and the time counts.
- **What is lost:** nothing. A limit of 0 now means none; no caller gives 0.
- **How it comes back:** revert the changes of `forward.go`, `supervise.go`, `route.go`, `static.go`, `last.go`, `daemon.go`, `handover.go` and `local.go`.
