# The hub keeps what it serves for the module host in one map

- **What is different:** In `forward.go` the stop of a watch or a responder stood in one map and its name in a second one. Now one entry holds both. Five ways to end one are one function, `end`. `orGone` is the one place that asks a program and
  hears of its end; the supervisor uses it too.
- **For whom:** Nobody notices it: a user, an agent and a module see the same words and the same order.
- **The harm that it prevents:** a responder of a process that ended keeps the new one out, and an ask to a process that ended waits for its whole time.
- **The one rule that does it now:** `end` stops what fits, and `orGone` gives an error once the process has gone.
- **What is lost:** nothing. The name and the stop now come and go together; before there was a moment between them.
- **How it comes back:** revert the change of `forward.go`, `records.go` and `supervise.go`.
