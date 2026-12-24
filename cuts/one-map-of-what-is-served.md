# The hub keeps what it serves for the module host in one map

- **What is different:** In `forward.go` the stop of a watch or a responder stood in one map and its name in a second one. Now one entry holds both. Five ways to end one are one function, `end`. The wait for a program that can
  end is in `awaited` now (see `one-wait.md`).
- **For whom:** Nobody notices it: a user, an agent and a module see the same words and the same order.
- **The harm that it prevents:** a responder of a process that ended keeps the new one out. An ask to such a process waits for its whole time.
- **The one rule that does it now:** `end` stops what fits.
- **What is lost:** nothing. The name and the stop now come and go together; before there was a moment between them.
- **How it comes back:** revert the change of `forward.go`, `records.go` and `supervise.go`.
