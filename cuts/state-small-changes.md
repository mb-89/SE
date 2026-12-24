# State and keep: what stood twice

Nobody sees a difference, but for the point under "Seen".

- **The state of a project** is the answer of the Work queue (`wstate.States`) with what the project adds. It was a copy, field by field. A step holds the step of the
  Work queue in the same way.
- **The settings in force:** one function finds the value of a key. `Get` and `Who` had the loop each. A settings file was parsed twice for each read; now once.
- **The end of a step** has one refusal, "step ... is not done; nothing committed", and not five.
- **`SetHooks` went:** only tests called it. They call `StartHooks`, which does the same and more.
- **`Make` takes the goal,** and the layer `create` went. `state.Newer` and `state.CheckFormat` were other names of those in `api`.
- **`keep`:** one walk copies a tree of YAML, in place of two. The items of a list that stay are found first, and the new ones are put between them. An empty text and `{}` are one case.
- **`CommitStep` always takes its `Ending`.**

**Seen:** when Git or a file fails while SE looks what a step lacks, SE still asks the other two questions. The answer is the same first error.

- **The harm** that each copy prevented: none; they were written at different times.
- **The one rule:** each thing once.
- **What is lost:** nothing.
- **Back:** revert the commits "State: the state of the project ...", "Keep, new and start ..." and "State: one search ...".
