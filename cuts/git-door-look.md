# The next look at the working tree is one shared question

- **What is different:** who comes while a look runs waits for the next one through `shared`, as every other question to git does. Before, the look had a
  waiting line of its own. Nobody notices it.
- **The harm that it prevents:** ten parts that ask at once start git ten times, or a part gets a look from before its own edit.
- **The one rule that does:** who comes while a look runs shares the one that starts after it, and nobody joins a look that began.
- **What is lost:** nothing. A part still waits six seconds at most for a git that hangs, and then looks by itself.
- **How it comes back:** revert `look` in `se/internal/io/vcs/shared.go`.
