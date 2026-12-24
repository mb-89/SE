# A commit asks git three things, not four

- **What is different:** `Commit` asked `git status`, `git ls-files`, `git add` and `git commit`. The status already says which of the paths have something to add, so `ls-files` goes. Nobody
  notices it but in the time. A path that is nowhere, one that is ignored and one that is staged as gone give the same words of git as before.
- `SameContent` reads the files of the base from the kept process and not with a `git rev-parse`. In the retro, which asks it for each branch, this is one start less for each. A program that asks nothing else
  would start one process more; there is none.
- **The harm that the old way prevented:** `git add` refuses a path that is nowhere.
- **The one rule that does:** only a path whose file is otherwise than in the index is added.
- **What is lost:** nothing.
- **Also shorter:** `Trailed` reads the known history into commits once, and works out a range from these. Before, it wrote the range as a text of git and read it again.
- **How it comes back:** revert the commit "A commit starts git three times, not four".
