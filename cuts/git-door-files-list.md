# One list of the files of a commit, with the local paths in it

- **What is different:** the door keeps the list of a commit as Git has it, and leaves the machine-local paths out when it answers. Before, it kept
  one list for each set of local paths, and had to work out which list tells of which part. Nobody notices it.
- **The harm that the old way prevented:** a part of SE with local paths gave a list that lacks them to a part without.
- **The one rule that does:** what is kept is what Git says; who asks takes out its own local paths.
- **What is lost:** nothing. The whole list now answers for a part of the tree also where local paths stand in it, which read Git before.
- **How it comes back:** revert `Files` in `se/internal/io/vcs/kept.go` and `filesOf` in `shared.go`.
