# State and keep: what stood twice

Nobody sees a difference, but for the points under "Seen".

- **The state of a project** is the answer of the Work queue (`wstate.States`) with what the project adds. It was a copy, field by field. A step holds the step of the
  Work queue in the same way.
- **The settings in force:** one function finds the value of a key. `Get` and `Who` had the loop each. A settings file was parsed twice for each read; now once.
- **The end of a step** has one refusal, "step ... is not done; nothing committed", and not five.
- **`SetHooks` went:** only tests called it. They call `StartHooks`, which does the same and more.
- **`Make` takes the goal,** and the layer `create` went. `state.Newer` and `state.CheckFormat` were other names of those in `api`.
- **`keep`:** one walk copies a tree of YAML, in place of two. The items of a list that stay are found first, and the new ones are put between them.
  40,000 changes of lists, made by chance, give the same text as the start, byte for byte; `TestTheItemsOfAListThatStay` holds twelve. An empty text and `{}` are one case.
- **`CommitStep` always takes its `Ending`.**
- **A text of the settings** (`state.Text`) stands in place of the same three lines at five callers. The error that each dropped has one row in `silent.md`.
- **The list of the documents and the `.gitignore`** are texts of the pure functions `withDocs` and `ignoring`.
- **`notYAML` went,** an error with a refusal of its own that nobody read. An error becomes a refusal in `api.AsRefusal` alone. Its two callers in a push and a release, and that
  of `session`, get errors of the process, of a stored file and of the RAID list. A release reads the same settings before, and refuses there. The words of the error are the same.

**Seen:**
1. When Git or a file fails while SE looks what a step lacks, SE still asks the other two questions. The answer is the same first error.
2. A step of the project's own process can own `docs/gates/`. Another step with the person writes what they decided into a file there, and commits it. If that file had
   changes before, the answer said "left as they are: ... commits docs/gates/decided-<step>.md" of a file that it had just committed. It no longer says that.

- **The harm** that each copy prevented: none; they were written at different times.
- **The one rule:** each thing once.
- **What is lost:** nothing.
- **Back:** revert the commit "Review: ..." first, then "State: the state of the project ...", "Keep, new and start ..." and "State: one search ...".
