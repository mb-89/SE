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
