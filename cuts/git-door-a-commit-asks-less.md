# A commit starts git once less

- **The harm that it prevents:** each commit of SE started git five times, and each start is slow on many machines.
- **The one rule:** `git status` says already what is there to add. So nobody has to ask `git ls-files` too.
- **What is different:** `Commit` adds only the named paths of which the working tree has something that the index does not have. Before, it added each path that is there. Where all is staged already, `git add` does
  not start either.
- **`git status` names the files from the top folder,** and `git ls-files` named them from the folder of the caller. So SE asks git once more where it stands below the top: that is only where git did not say in time which
  folder is the top.
- **For whom:** each step, push and release that commits is a little faster. The commits, the refusals and their words are the same.
- **What is lost:** nothing. 23 cases with a real git in a temp folder gave the same commit, the same rest and the same error before and after: a staged removal, a move with one side named, a file that is ignored or
  local, one that is nowhere, a mode, a link, a repository in the repository.
- **How it comes back:** `Commit` in `real.go` at 824da17a.
