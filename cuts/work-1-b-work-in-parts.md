# The work in four parts

A user notices nothing. A developer finds these names at another place:

| Before | Now |
| --- | --- |
| `state.Documents`, `state.Document`, `state.FieldName`, `state.HistorySuffix`, `state.Junk`, `state.Text` in `se/internal/work/state` | `output.…` in `se/internal/work/output` |
| `work.SavedQueue`, `work.Waiting`, `work.PackagesName`, `work.ReadIssue`, `work.SavedIssue`, `work.SavedComment`, `work.AskIssue`, `work.CanAsk`, `work.Answered`, `work.Unneeded` in `se/internal/work` | `known.…` in `se/internal/work/known` |
| `state.Writer` in `se/internal/work/state` | `Writer` in `se/internal/work`, beside the one module that calls it. Its field `States` is the states, and no function that gives them |

- **The harm that it prevents:** the documents (`sedoc`) imported the whole derivation of the states for two words. So each change of it reached 41 % of SE.
- **The one rule:** the text of an output is read by a package that knows no step.
- **What is lost:** nothing.
- **The yes of the owner** went over byte for byte. `answered.go` and `issue.go` differ from the start in their line `package` alone:
  `git diff -M 10d73dad9 HEAD -- se/internal/work` shows it.
- **One walk:** `output.EachFile` goes through a folder for the hash of the inputs, for the text and for the count. Before, three functions did. The lines of the hash are the same, so no
  checkpoint gets out of date. `state.Files` of a file gives 1, and gave 0; its one caller asks for a folder.
- **The tests** of the writer moved with it: `writer_test.go` and `hubfindings_test.go`.
- **The check of the contract tests changed:** `ImportFaults` in `se/tests/contracts/claim.go` built the path of the test's own element with `se/` twice. So it refused an import of
  the own element too, and its text says "another element's package". It refuses each other element and the real hub as before.
- **How it comes back:** move the files back.
