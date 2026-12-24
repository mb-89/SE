# The examples of the contracts are a package for tests

- **What is different:** `contract.Full` is `examples.Full`. `ExamplePatterns` and `ExampleFiles` are one function, `examples.Files`.
  `TestSameRefusals` and `TestEveryNameHasItsExamples` moved with them, and so did `replies.json`. `contract.Source` is new: it gives the joined text.
- **For whom:** a developer who writes a test. A user sees nothing: no program called these.
- **The harm it prevented:** a name without an example. The same tests still find it.
- **The one rule that does:** code that only tests use stands in a package that only tests import.
- **What is lost:** nothing.
- **How it comes back:** move `examples.go` back into `contract`.
