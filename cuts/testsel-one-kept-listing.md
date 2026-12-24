# One form of the kept answer of go list

- **What is different:** the answer of go list has one form in memory, on the disk and in a run, and one function reads it from the disk. Before there were three forms and two readers. The file
  `.se/results/go-list-*.txt` has the same fields; the field `key` now is the hash of the tree alone; a file of the SE before is read too, by the look at what changed. The names of packages of go itself are
  dropped when the answer comes, and not only when it is written.
- **For whom:** nobody notices it.
- **The harm** that the cache prevents: go list takes up to half a minute on a slow machine, for each edit and each run.
- **The one rule:** an answer holds while its question (module, arguments, settings of go) is the same and the tree is the same, or changed only where go list does not look.
- **Its inputs, and what I tried for each:** the tests `TestEachRuleOfAKeptList`, `TestEachPartOfTheKeyOfAKeptList`, `TestACommandAsksGoAfterEachChangeThatGoSees`, `TestAFailedQuestionTakesNoKeptList`,
  `TestAFileThatChangesWhileGoLooks` and `TestAPushAndAReleaseAskGoWhateverIsKept` change each one: a Go file, an import, a build line, an embedded file, `go.mod`, `go.work`, the settings of go, a file that Git
  ignores, the age, a file that changes meanwhile, a Git or disk that fails. All are as they were, but for the names of the fields.
- **What is lost:** nothing. The question and the settings are now compared in both ways, before only after an edit: this is stricter.
- **How it comes back:** revert the commit.
