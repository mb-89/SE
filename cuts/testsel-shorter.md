# The runs of the tests in fewer words

**What is different:** nothing that anybody sees. The same things are said once.

- **A run of a module's tests** kept five maps with the package as the key. It keeps one value for each package now, `goBuilt`.
- **What the adapters gave** was copied from `ran` into `Outcome`, field by field. An `Outcome` holds the `ran` now.
- **`se test` and `se test --dry-run`** each worked out what a run takes. Both ask `chosen` now, so they cannot differ.
- **`se test --leg`** made two tables of every reason before it looked at the changed files. It asks for each changed file now.
- **The breaks:** the name of a method comes from Go's own printer of types. A call and a write that a break leaves out share one path.

**What is lost:** nothing. Each of them is the same rule, and its tests did not change.

**How it comes back:** revert the commit.
