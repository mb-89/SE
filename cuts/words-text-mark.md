# `TextMark` stands with the messages

- **What is different:** `private.TextMark` is `msg.TextMark`. It is a part of the form of an action, which `private` writes and the sentinel reads.
- **For whom:** a developer. A user sees nothing.
- **The harm it prevented:** none.
- **The one rule that does:** what two modules agree on stands in `msg`.
- **What is lost:** nothing. The reader of shell lines no longer hangs on the private check for one word.
- **How it comes back:** move the constant to `private/tool.go`.
