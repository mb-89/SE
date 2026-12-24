# The catalog and the shape of the examples say each thing once

- **What is different:** a request of `contracts.cue` asks a `request` and answers an `answer` when it says nothing else, and an `answer` meets `#Answer`. A definition that is no message type carries
  `@go(-)` itself, and the list at the end is gone. A list for the export names its words in one line. In `examples.cue` the examples and the error cases of a request share one shape.
- **Also:** a value that is a set gets its `invariant` from its `type` and its `key`. Six definitions such as `#Steps` said the same by hand, and they are gone.
- **For whom:** who writes a contract leaves out two lines for most requests. A user or an agent sees nothing.
- **The harm that the old way prevents:** a request with no type. It still cannot come: the type is known, and a wrong one conflicts with `assume`.
- **The one rule:** what a contract does not say is the usual case.
- **What is lost:** nothing. The export of the catalog and of the full contracts is the same JSON before and after (in the list `fields` of an example the order is another one), and the Go types are the same bytes. Thirty planted
  changes in the examples (a wrong word, a wrong type, a wrong mark) get the same verdict before and after.
- **How it comes back:** revert the commit.
