# Still wanted after the sweep, line release

## The background merge of the release has no starter

- **What:** the hidden command `se release-run`, with `release.Run`, `internal/app/release.go` and `MergeInto` of the Git door. It
  merges the default branch into the release branch. It was the second half of the old `release/start`; today `se release`
  answers through `land`, and nothing starts this command.
- **For whom:** nobody can use it: no help names it, and no program starts it.
- **How big:** small. Three files, their tests, and the value `release/status` with its reader.
- **Proposal:** remove it. The release of today makes its merge in the pull request. The value `release/status` goes too, or `se release`
  writes it: this command is its only writer, and the agent, the command line and the pages read it.
