# The sweep of what is unfinished

Read first: the part "The sweep" in `play.md`. One worker takes one line, and there is no contest: each entry gets its answer.

Repository: mb-89/SE. Start at: `406f75125`. Branch: `provisional/ovh-unfinished-<name>`.

## Parts that no program reaches, and no open card holds

- **items** (18):
  - IT1.6 #2655: `internal/items.Index.Backlinks`, `internal/items.Index.Broken`, `internal/items.Index.ByID`, `internal/items.Index.Linked`, `internal/items.Index.Search`, `internal/items.Index.generation`, `internal/items.Index.stale`, `internal/items.Reporter.Templates`, `internal/items.Reporter.checks`, `internal/items.Server.Raw`, `internal/items.Server.Report`, `internal/items.Server.Serve`, `internal/items/values.Shape`, `internal/items/filter.Parse`, `internal/items/filter.ParseYAML`, `internal/items/filter.Run`, `internal/items/filter.Shorthand`, `internal/items/filter.String`
- **git-door** (11):
  - CK5.2 #2537: `internal/io/vcs.Real.AddWorktree`, `internal/io/vcs.Real.RemoveWorktree`
  - none: the owner decides what happens to the door to GitHub: `internal/io/forge.Real.AddLabels`, `internal/io/forge.Real.Blockers`, `internal/io/forge.Real.Comment`, `internal/io/forge.Real.Create`, `internal/io/forge.Real.Labels`, `internal/io/forge.Real.Link`, `internal/io/forge.Real.NewLabel`, `internal/io/forge.Real.Unlink`, `internal/io/forge.Real.Update`
- **words** (11):
  - AB2.1 #2547: `the name session/start of the hub, which nobody answers`
  - AB3.2 #2551: `the name person/ask of the hub, which nobody answers`
  - CK5.2 #2537: `the name programs/run of the hub, which nobody answers`
  - CK5.4 #2539: `the name release/confirm of the hub, which nobody answers`
  - PG3.3 #2562: `the name pages/import of the hub, which nobody answers`
  - PG6 #2566: `the name plan/bless of the hub, which nobody answers`
  - WQ5.4 #2595: `the name work/send-back of the hub, which nobody answers`
  - none yet: `internal/log.Notes.Serve`, `internal/msg.Wiring.NamesOf`, `internal/msg.Wiring.Port`
  - none: the owner decides what happens to the door to GitHub: `the name host/issues of the hub, which nobody answers`
- **work** (4):
  - WQ1.5 #2580: `internal/vc.Commit`, `internal/vc.Report.Lines`, `internal/vc.Report.Short`, `internal/vc.Resume`
- **pages** (3):
  - PG3.3 #2562: `internal/pages/review`, `internal/pages/review/comments.Checker.Defines`
  - none yet: OP1 of #2988: `internal/pages/data.ReadBack`
- **sedoc** (3):
  - none yet: `internal/sedoc.Registry.Code`, `internal/sedoc.SetTrust`, `internal/sedoc.Template.Accepts`
- **doors** (2):
  - CK5.2 #2537: `internal/io/programs.NewRunner`, `internal/io/programs.Runner.Serve`
- **settings** (2):
  - none yet: `internal/resolve.CompileSchema`, `internal/resolve.Schema.Source`
- **testsel** (2):
  - CK5.2 #2537: `internal/testsel.SelectAsk`, `internal/testsel.ViaHub`
- **guard** (1):
  - none yet: `internal/process/vale`
- **land** (1):
  - CK5.2 #2537: `internal/release.Starter.Serve`

## Acceptance cases that run nothing

Each line is one worker. The number holds all cases of the file that run nothing. A few of them belong to an open card: leave those.

- `se/tests/cases/i2/integration.yaml`: 32
- `se/tests/cases/i2/story-03.2-feed-forward-a-late-idea.yaml`: 13
- `se/tests/cases/i2/story-12-run-the-build-in-streams.yaml`: 12
- `se/tests/cases/i2/story-15-share-for-review-and-discuss-in-a-call.yaml`: 12
- `se/tests/cases/i2/story-09-develop-and-release-se.yaml`: 10
- `se/tests/cases/i2/story-11-build-your-product-on-two-fronts.yaml`: 10
- `se/tests/cases/i2/story-10-bless-a-work-item.yaml`: 8
- `se/tests/cases/i2/story-03.1-change-how-se-behaves.yaml`: 7
- `se/tests/cases/i2/story-07-se-learns-from-its-own-work.yaml`: 6
- `se/tests/cases/i2/story-16-use-a-tool-with-or-without-se.yaml`: 6
- `se/tests/cases/S7.yaml`: 3
- `se/tests/cases/RF.yaml`: 2
- `se/tests/cases/i2/story-05-deliver.yaml`: 2
- `se/tests/cases/i2/story-03-continue-a-project.yaml`: 1

## The rest

- **lists**: the lines of `se/tests/contracts/known.txt`, and `noTestYet` in `se/internal/checks/own_test.go`
