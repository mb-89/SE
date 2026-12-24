# The words between the hook and the sentinel have a package

- **What is different:** `SendsTexts`, `Texts` and `TextMark` of `private` stand in `se/internal/msg/toolwords`. The hook writes the texts of a tool
  into the action with them, and the sentinel takes them out.
- **For whom:** a developer. A user sees nothing.
- **The harm it prevented:** none.
- **The one rule that does:** what two modules agree on stands with the messages.
- **What is lost:** nothing. The code is the same. The hook of the agent and the reader of shell lines no longer import the private check, so
  `between.yaml` has one line less. The check itself did not change.
- **How it comes back:** move the file back to `private/tool.go`.
