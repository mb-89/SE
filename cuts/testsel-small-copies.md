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
| `keepSeen`, `Tell`, `passed`, `takesM`, `sep` | Each had one caller, or one line |

**Tried by hand** with a se of the start and one of this branch, on a small Go project, 17 runs each. The answers are the same but for the times:

- **A kept result holds no longer than its inputs:** the same again, an input that changed, back to the commit, and a new import, for the list of the packages is kept too.
- **No test is left out without a word:** a test that skips itself, a case that does, a case that is not there, a flag, and `--dry-run`.
- **Nothing is green that did not run:** a fail, a package that does not build, one with no test that does not build, a `TestMain` that fails, and a package over its time.

**One mistake on the way, and the test that found it:** the hook after an edit asked for the list of packages in goroutines of its own. A fault there would end the daemon, for
`Soon` catches only its own. `TestAnEditDoesNotWaitForASlowGo` stopped, and the hook asks in its own goroutine again.
