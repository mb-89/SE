# What others read of the work needs no module

- **What is different:** `se/internal/work` held the module, which only the program se starts, and four small readers that the band, the retro, the
  hand-in and the release use. The readers are now `se/internal/work/known`: `SavedQueue`, `ReadIssue`, `AskIssue`, `CanAsk` and `Unneeded`.
- **For whom:** a developer. The names are the same, with `known.` before them. The yes of the owner and its proof (`answered.go`) went over as they are; only
  the list of the roles of a project stands once now, not twice.
- **The harm it prevented:** none. **The one rule:** a reader does not build the module. **What is lost:** nothing.
- **A list that got longer:** in `se/tests/modules/testdata/between.yaml` the module shell has one line more, `internal/work/known`; for agent and sentinel it stands in place of
  `internal/work`. `se/tests/modules/doors_test.go` names `queue.go` at its new place.
- **The tests:** the test of an issue and the first three tests of the queue went with their code.
- **How it comes back:** move the files of `known` one folder up.
- **Another list:** `se/internal/app/testdata/pending.yaml` names `work/known` in place of `work`.
