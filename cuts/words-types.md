# One list of the message types

- **What is different:** `msg.go` had the 15 types in a list of names and in a switch. Now one list gives both, and the name is that of the Go type.
  `Fields` no longer looks into embedded structs.
- **For whom:** nobody sees it. The names, their order and the JSON are the same.
- **The harm it prevented:** the loop for embedded structs read types written by hand, which embedded the stamp. CUE generates the types now
  (MSG1.4), with each field written out: no type of a message embeds another.
- **The one rule that does:** a new type is one entry in `types()` and one line `message()` in `message.go`.
- **What is lost:** a Go type whose name is not the name of its message. There is none, and `TestEveryTypeHasASample` finds one.
- **How it comes back:** revert `types`, `newEmpty` and `Fields` in `msg.go`.
