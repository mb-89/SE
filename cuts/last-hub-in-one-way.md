# A hub takes what the last one had in one way

- **What is different:** A hub takes the values, the sessions and the reason of the last one at its start. It takes them again when another program tells it later.
  In `daemon.go` that stood twice. Both call `inherit` now.
- **For whom:** Nobody notices it: a user, an agent and a module see the same words and the same order.
- **The harm that it prevents:** after a crash the open sessions and the values are lost.
- **The one rule that does it now:** `inherit` takes them, whichever way they come.
- **What is lost:** nothing. When no session is known, one still counts as open.
- **How it comes back:** revert the change of `daemon.go`.
