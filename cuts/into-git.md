# What a commit brings into Git stands in a package of its own

- **What is different:** `se/internal/checks/handover.go` and `big.go` are the package `se/internal/checks/intogit` now, with their tests. `IsTest`, `Made` and
  `isCode` are the package `se/internal/checks/codefile`: `IsTest`, `Made`, `Is`. The code is the same.
- **For whom:** only the author of a module sees it: `checks.PushTakes` is `intogit.PushTakes`, and so on. No user and no agent notices it.
- **The harm that it prevents:** a change of the rule for large files made the test runner and all checks count as changed, though they use nothing of it.
- **The one rule:** who asks what a commit takes imports only that; `work` asks only whether a file is a test, and does not import the checks for it.
- **What is lost:** nothing. The words of the remedy for a retro report stand in two places now, for the two packages know nothing of each other.
- **How it comes back:** move the files back and put `checks.` before the names.
