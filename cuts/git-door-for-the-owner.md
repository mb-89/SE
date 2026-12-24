# For the owner: what of the doors to Git and to GitHub could go

Nothing here is done.

- **The door to GitHub for pull requests, releases and pages.** No program calls these functions: `se/cmd/se/testdata/unreached.yaml` names 18, with the card VC3.2. The flow tool has a
  client of its own. With them go `se/internal/io/forge/pulls.go`, nearly all of `se/internal/issues`, and their tests: about 700 lines of code. What stays is the read of the issue with the yes of a person.
- **The merge of a push with no git merge** (`MergeOver`, 80 lines). It saves two starts of git in a push, and it asks for every hook and setting that a merge heeds. A push would be a
  moment slower without it.
