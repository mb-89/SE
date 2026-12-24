# A push asks one question about the tests

- **What is different:** `testsel.Push` runs the tests of the merge, the command and the checks of the project and the comparison at a green point, and gives the texts. That stood in
  `land/dev.go` as `tested`, with 26 names of `testsel`. The report and the refusal of a release ask `Lines`, `Refuses` and `SuiteOnlyFailed`. No user notices it: order, texts and codes are the same.
- **For whom:** a developer. About 110 lines went from `land` to `testsel`: this is a move, no saving.
- **The harm** of the wide connection: each new thing that a run can say changed `land` too.
- **The one rule:** the tests say themselves what they say to a push.
- **What is lost:** nothing.
- **How it comes back:** move `push.go` back into `land`.
