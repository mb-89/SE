# The doubles of Git and of GitHub are shorter

Only tests use them. A user would not notice it.

- **The double of Git** (`vcs.Fake`) works out once each: the commits of a range (`span`), the commits that two share (`both`), those that a remote has (`reached`), the tree before a commit
  (`before`), and the refusal of a folder that is no repository (`inRepo`).
- **It has no other working trees any more** (`AddWorktree`, `Worktree`). Only the contract suite of the door itself used them, for one case: a branch that another working tree has checked out moves forward. The suite
  keeps the case, with a map of its own for the double. The double then no longer refuses to delete a branch of another working tree. No case looked at that, and no program deletes a branch.
- **`SetShallow` went:** `SetCut("shallow")` says the same. The field `Bare.Notes` had no user.
- **The double reads the trailers of a message as git does,** also a value that goes on in the next line, a comment and a space before the colon. One case of the contract holds the two together. `Below` is the folder from
  which a commit of the double takes its paths.
- **`Lost` and `Outgoing` of the double** ask the same function what the remote has (`thereOf`).
- **`LogSince` of the double** names a text by the ID that Git gives it. Before, it was another sum.
- **The double of GitHub** (`issues.Fake`) builds what the real door does (`OpenPull`, `MakeRelease`, `Attach`) from the calls of GitHub itself. Each call takes the lock for itself, so two at the
  same time can meet between two steps, as with the real one.
- **What is lost:** a test outside the door that wants a second working tree in memory. None does.
- **How it comes back:** the functions at 824da17a.
