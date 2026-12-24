# One way to look at the working tree

- **What is different:** `Changed`, `Staged` and `Uncommitted` each looked at the tree and each decided whether the look tells all. Now one function does it (`glimpse`). The parts of a process
  that look at the same time wait at one place (`look`): one runs, one waits, and all others share the answer of the one that waits.
- **For whom:** nobody notices it.
- **The harm that it prevents:** ten starts of `git status` at once, and an answer that misses an edit of just before the call.
- **The one rule:** a look counts for you only when it began after your question.
- **What is lost:** nothing. A look that hangs holds the next one for three seconds, and nobody after that one, as before. 60 parts in five rounds each saw their own edit, also with the race detector of Go.
- **How it comes back:** take back the changes of `look` in `shared.go`.
