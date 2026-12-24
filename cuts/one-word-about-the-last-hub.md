# A hub takes what the last one left in one way

**One rare case is different.** All other cases are the same.

- **What is different:** a hub got the word about the last one at its start, or later in the request `hub.crashed`. Each way had its own code. Now both run the same function.
- **The rare case:** a part of the hub was stuck, and the next hub was so slow that it started twice. Then the folders and the sessions come in a variable.
  When both are too long for it, the sessions are left out. The new hub now counts one session as open, as after a crash. Before, it counted none.
- **Who notices it:** nobody at the desk. That hub can stay up to 12 hours longer when nobody uses it. The old way could end a hub under an open session.
- **The harm** that the count prevents: a hub ends while a session needs it.
- **The one rule:** nobody knows which sessions are open, so one counts as open.
- **What is lost:** nothing that a person has.
- **How it comes back:** `before` in `daemon.go` asks for `k.Handed` too.
