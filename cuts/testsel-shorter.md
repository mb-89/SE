# The runs of the tests in fewer words

**What is different:** nothing that anybody sees. The same things are said once.

- **A run of a module's tests** kept five maps with the package as the key. It keeps one value for each package now, `goBuilt`.
- **What the adapters gave** was copied from `ran` into `Outcome`, field by field. An `Outcome` holds the `ran` now.
- **`se test` and `se test --dry-run`** each worked out what a run takes. Both ask `chosen` now, so they cannot differ.
- **`se test --leg`** made two tables of every reason before it looked at the changed files. It asks for each changed file now.
- **The breaks:** the name of a method comes from Go's own printer of types. A call and a write that a break leaves out share one path.

**What is lost:** nothing. Each of them is the same rule, and its tests did not change.

**How it comes back:** revert the commit.

**Second part:**

- **`se test --mutate`** worked out again what each package builds from. It asks `builtOf` now, as every other run does.
- **One content while the breaks are tried:** that was a files door of its own, `frozen`. `sio.Still` does the same: it answers each read as
  the first one. Its map has a lock, and `builtOf` reads at the same time.
- **A named run** counted for each requirement in three lists. It counts once now. Its words are the same.

**Tried by hand** with the `se` of the start and that of this branch, in one small project, 41 commands with the same answers:

| Danger | Input | Answer of both |
|---|---|---|
| A kept result holds too long | The code goes wrong after a pass, and comes back | Red, then the pass of before |
| The same | A Go file that Git ignores goes wrong, is repaired, and goes | Red, green, "does not build" |
| A test is left out in silence | A new test file comes after a kept list of packages | It runs, and fails |
| A run says green when something did not run | A language with no runner; a package over its time; a test that skips itself; a check that ends with 3 | Each is named; the package and the check give exit 1 |

**Found on the way and repaired:** an edit asked for each Go module in a goroutine of its own, so a panic there would have ended the daemon.
The tests in `soon_test.go` showed it. The questions of an edit stay in the goroutine that catches it.

**The table of dropped errors** (`se/tests/silent.md`) follows the new names. Its test looks into the new packages too, so no place left its sight.
Seven places asked in their own words whether a file is gone. They ask `isGone` now, with one row for its reason. So the test names no longer who
asks it: a new caller of `isGone` gets no row of its own.

**Third part, written new and not joined** (the way of letter b):

- **The line in place of a test command by hand** (`Instead`) had two special cases for the whole project. One rule gives both now.
- **The breaks:** a value that says nothing is known by its text, `types.ExprString`. The names of the two added files stand where they are written.
- **A forbidden use** that comes twice is told once, by `slices.Compact` after the sort, and not by a table of its own.

**Fourth part, what stood twice** (the way of letter a): the finding that replaces an open one is closed by `closing`, as every other. `--mutate` with
`--update` is refused where the other pairs of words are. The words are the same. Outside a Git repository that refusal now comes before the one on Git.
