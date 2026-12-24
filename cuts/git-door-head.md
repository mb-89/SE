# The newest commit of a ref is read in one way

- **What is different:** `Head` asks for the ID and then for the commit with that ID, which each process reads once. Before, it also kept the last
  commit of each ref and searched that list by ID. Nobody notices it. A ref that is not there costs no start of git now; it cost one.
- **The harm that the old way prevented:** a start of git for each question about a branch that did not move.
- **The one rule that does:** what a commit says never changes, so it is kept by its ID. What only git log can say goes into the same place.
- **What is lost:** nothing that somebody can ask for.
- **How it comes back:** revert the change of `Head` in `se/internal/io/vcs/real.go` and of `object` in `object.go`.
