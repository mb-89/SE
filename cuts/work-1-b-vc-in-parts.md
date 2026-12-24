# vc in four parts

A user notices nothing. A developer finds some names at another place, and an import of `vc` for one word is now an import of a small package.

| Before | Now | Who needs it |
| --- | --- | --- |
| `vc.TrailerStep` and the other trailers, `vc.YesSection`, `vc.Marks`, `vc.AskRelease`, `vc.IsAsk`, `vc.Behind` | `trail.…` in `se/internal/vc/trail` | who reads what stands in a commit |
| `vc.Ask`, `vc.AskPath` | `toperson.Issue`, `toperson.Path` in `se/internal/vc/toperson` | the hand-in of a step and the release, which write a question to the person |
| `vc.ItemID`, `vc.NameID`, `vc.NormalID`, `vc.ItemForm`, `vc.IDText`, `vc.SitePage`, `vc.FrontKeys`, `vc.Ledger`, `vc.Taken`, `vc.TakenPrefix`, `vc.PrefixKeys` | `idform.…` in `se/internal/vc/idform` | who reads an ID and takes none |
| `vc.Prefixes()` | `idform.Own()`; `idform.Known(files)` has those of the project too | the same |

- **The harm that it prevents:** a change of the checkpoints or of `se id` could break 45 % of SE. Now it reaches the program alone.
- **The one rule:** who only reads a word of a commit or of an ID imports no service.
- **A list grew:** `se/tests/modules/testdata/between.yaml` (and `se/internal/app/testdata/pending.yaml`) names each package that a module imports from another one. It names the small packages now, so it has more lines, and no
  module imports a module that it did not import before.
- **What is lost:** nothing. `se/tests/silent_test.go` looks into the new folders too.
- **The tests:** `TestBehindIsSaidFromTheLastFetch` and `TestMarksOfASquash` stand in `vc/trail`. `TestIDInputCaseInsensitive`, `TestItemIDOfAPage` and `TestAnItemWithWindowsLineEnds`
  stand in `vc/idform`.
- **How it comes back:** move the files back into `vc` and put `vc.` before the names.
- **What stays as wide as it was:** the connections. Each caller names as many words of `vc` and `work` as before, at a narrower place.
