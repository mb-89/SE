# Small copies of one thing in the test runner

**A user notices nothing.**

| What went | Why nothing is lost |
|---|---|
| The type `ran`, which was copied field by field into `Outcome` | An adapter gives an `Outcome` itself |
| The four results of `goPackages`, and `asked`, which packed them | It gives the `listing` |
| `frozen`, a door that keeps each file as at its first read | `sio.Still` does it. It also keeps that a file is not there, so a file that comes while the breaks run is not taken: this is stricter |
| `sameBeside`, `keysOf`, `pick` | `maps.Equal` and `maps.DeleteFunc` |
| `look` and `hash` of the runs in the background | The map of the changed files is made anew at each look, so what is no longer changed is forgotten |
| `casesOf`, which took a pattern of go apart again | The ask keeps the cases as they were written, and the pattern is made where go is started |
| `keepSeen`, `Tell`, `passed`, `sep` | Each had one caller, or one line |
| The second reader of a Go module, for `--mutate`; the copy of `go list` with its own fields | One `moduleOf` reads a module for both. What is kept of `go list` is the listing itself |
| `Choice` and `Choose` with their maps | The rule judges one test at a time, and its test holds the same cases |
| The strict reading of `TestMain` by a pattern | The syntax tree says it, so a `TestMain` over several lines is no test either |

**Tried by hand** with a se of the start and one of this branch, on a small Go project, 17 runs each. The answers are the same but for the times:

- **A kept result holds no longer than its inputs.** Tried: the same again, an input that changed, and back to the commit. The list of the packages is kept too, so a new import
  was tried.
- **No test is left out without a word.** Tried: a test that skips itself, a case that does, a case that is not there, a flag, and `--dry-run`.
- **Nothing is green that did not run.** Tried: a test that fails, and a package that does not build. Then the same with no test in it, a `TestMain` that fails, and a package over
  its time.

**One mistake on the way, and the test that found it.** The hook after an edit asked for the list of packages in goroutines of its own. A fault there would end the daemon, for
`Soon` catches only its own goroutine. `TestAnEditDoesNotWaitForASlowGo` stopped at it. So the hook asks in its own goroutine again.

**One mistake that a test found.** The key of the kept list of packages had lost the folder of its module. Two modules with a file in common would take each other's list.
`TestEachPartOfTheKeyOfAKeptList` was red, and the key has the folder again.
