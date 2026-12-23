# Still wanted after the sweep, line recover

## Work goes on after a stop

- **What:** `vc.Resume`, `vc.Commit`, `vc.Report.Lines` and `vc.Report.Short`, in `internal/vc/resume.go` and
  `checkpoint.go`. They put work back after a stop and say what they found. No program calls them.
- **For whom:** the person whose session broke off in the middle of a step.
- **How big:** small to connect: one call at the start of a session, and its lines in the first answer.
- **Proposal:** the open card RD1.5 (#2804) decides. It rewrites both files and says that they stay. While nothing calls
  them, that rewrite is work on code nobody uses. So RD1.5 either calls them at the start of a session, or deletes them
  before it rewrites.
