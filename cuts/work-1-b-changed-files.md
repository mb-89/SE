# One question for the changed files

Three places asked Git what changed, each with another way out when Git did not answer. Now `differs` in `se/internal/vc/serve.go` asks for all.

- **What is different:** when `git diff` fails in a repository that has a commit, `vc.Commit` and `se id` say so. Before, they took the list of the files that Git does not track, and
  went on as if no other file had changed. In a repository with no commit, each file is new, as before.
- **For whom:** a person whose Git fails there. `vc.Commit` and `vc.Resume` are called by no program yet (#2804).
- **The harm that it prevents:** a checkpoint that leaves out changed files and does not say it.
- **The one rule:** only a repository with no commit has no list of changes.
- **What is lost:** `se id` gives no ID where `git diff` fails and `git ls-files` works. It names the cause.
- **How it comes back:** ask `Untracked` after each error of `Changed`, in `workingTree` and `Commit`.
