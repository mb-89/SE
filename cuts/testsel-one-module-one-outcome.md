# One reader of a Go module, and one outcome of a run

- **What is different:** a run of the tests and `se test --mutate` read a Go module by one function (`moduleOf`); before, each read the packages, the tests and the files by itself. A runner answers with
  the same type that the whole run has. The rule of what runs (`Ask.leaves`) judges one test at a time and builds no lists. The files that `--mutate` freezes are those of `sio.Still`, which did that already.
- **For whom:** nobody notices it. The texts are the same.
- **The harm** of the two: a new kind of input had to be taught twice.
- **The one rule:** what a test binary is built from is worked out in one place.
- **What is lost:** nothing. `Choose` was a function for a list of tests; its cases stand in `TestChoose` for one test each. `se test --mutate` on two files gave the same counts with the old and the new program.
- **How it comes back:** revert the commit.
- **Tried by hand,** the old and the new program side by side in one small project with 23 calls, and all answers were the same: nothing changed, `--all` twice, an edit in a function, a break, a new import, a
  Go file that Git ignores comes and goes, a package with no test that does not build, a case, a case that is not there, flags, an unknown name, `--dry-run`, a Python test without the plugin, the time limit, `--leg`, `--mutate`.
