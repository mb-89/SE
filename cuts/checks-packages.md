# The package checks is eleven packages

**What is different.** `se/internal/checks` held all. Now these stand on their own, each for those who need it:

| Package | What it holds | Who needs it |
|---|---|---|
| `checks/trace` | The graph: its nodes, what each rests on, and what nothing needs. It reads no file | The other packages of the checks |
| `checks/worktree` | One look at the working tree: its files, its modules, its process, its last push | The test runner, the command line |
| `checks/looks` | What to look at again, `se fits`, and what a requirement stands at | The test runner, the command line, the prompt |
| `checks/itemlist` | What the project holds: the items, `se trace`, the backlog | The command line, the push |
| `checks/store` | The open findings on the hub, their shape and their levels | The test runner, the command line, the push |
| `checks/takes` | What a commit or a push takes: a handover, a retro, a derived or a large file | The push, the hook of Git, the sentinel |
| `checks/joinloss` | What a join of two branches lost | The push |
| `checks/edits` | The look before an edit is written | The sentinel |
| `checks/prose` | The rules of a text | The checks, `se bench` |
| `checks/say` | A count, a list that is cut, a place | The packages of the checks |
| `checks` | The rules, the owner of the findings, `se check` | The command line, the push, the sentinel |

Whether a file is code, a test or the work of a program says `keep`. The words of the refusal of a retro stand in `learn/retro/tracked`.

`issuerefs`, `errshape`, `boundary`, `deps` and `datalang` stood apart before.

**For whom.** The author of a module: `checks.Open` is `store.Open`, `checks.Fits` is `looks.Fits`, `checks.CommitTakes` is `takes.CommitTakes`. No user sees it.

- **The harm** that the one package prevented: none.
- **The one rule** that does: a caller imports what it uses.
- **What is lost:** nothing. Two lists got longer, for they name folders: `se/tests/modules/testdata/between.yaml` (the same modules import the
  same module, by more folders) and `se/internal/app/testdata/pending.yaml`. `se/tests/silent_test.go` looks at the new folders too.

**Where a test of the start went.** Each test stands in its old file under its old name; only `big_test.go` and `sends_test.go` moved, to
`checks/takes`, and `lost_test.go`, to `checks/joinloss`. An old name has the package before it and a capital letter: `newGraph` is `trace.NewGraph`, `openAt` is `store.OpenAt`. These names
are other ones:

| Before | Now |
|---|---|
| `apply`, `critical`, `keptFile{p, ids, shaped}` | `store.ApplyIn`, `store.AllCritical`, `store.KeptFile{Path, IDs, Shaped}` |
| `looks`, `unneeded`, `publishTrace`, `traceOf` | `looks.Open`, `trace.NotNeeded`, `looks.Publish`, `looks.Message` |
| `ServingTest`, `servedBy` | `trace.Node`, `trace.Named` |
| `Prose`, `itoa` | `prose.Find`, `strconv.Itoa` |
| `run.refs.found` | `run.last.refs()` |
| `byText(t, p, b, found)` and its kin, for a list | `byText(b, f)`, for one finding |

**How it comes back:** revert the commits that move the files.
