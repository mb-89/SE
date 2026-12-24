# The text of a question to the person has its own package

- **What is different:** `vc.Ask` is `toperson.Issue` and `vc.AskPath` is `toperson.Path`, in `se/internal/vc/toperson`. Only the hand-in of a step
  and the release write such a text, but 25 packages built it. `vc.AskRelease` and `vc.IsAsk` stay, for the step states ask them.
- **For whom:** a developer. The text itself is the same to the letter.
- **The harm it prevented:** none. **The one rule:** what two read does not stand where 25 read. **What is lost:** nothing.
- **How it comes back:** move the file to `se/internal/vc/ask.go`.
