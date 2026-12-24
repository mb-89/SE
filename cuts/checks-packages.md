# The package checks is six packages

**What is different.** `se/internal/checks` held all: the trace, the store of the findings, the rules, and the looks at a commit. Now these stand on their own:

| Package | What it holds | Who needs it |
|---|---|---|
| `checks/trace` | The nodes, the graph, the looks, the verdict of a requirement, and what one look at the project shares | The checks, the test runner, the command line, the push |
| `checks/store` | The open findings on the hub, their shape and their levels | The same |
| `checks/takes` | What a commit or a push takes: a handover, a retro, a derived or a large file | The push, the hook of Git, the sentinel |
| `checks/prose` | The rules of a text | The checks, `se bench` |
| `checks/testfile` | Whether a file is code, a test, or the work of a program | All of them, and the work |
| `checks` | The rules, the owner of the findings, `se check` | The command line, the push, the sentinel |

**For whom.** The author of a module: `checks.Open` is `store.Open`, `checks.Fits` is `trace.Fits`, `checks.CommitTakes` is `takes.CommitTakes`. No user sees it.

- **The harm** that the one package prevented: none.
- **The one rule** that does: a caller imports what it uses.
- **What is lost:** nothing. Two lists got longer, for they name folders: `se/tests/modules/testdata/between.yaml` (the same modules import the
  same module, by more folders) and `se/internal/app/testdata/pending.yaml`. `se/tests/silent_test.go` looks at the new folders too.

**Where a test of the start went.** Each test stands in its old file under its old name; only `big_test.go` and `sends_test.go` moved, to
`checks/takes`. An old name has the package before it and a capital letter: `newGraph` is `trace.NewGraph`, `openAt` is `store.OpenAt`. These names
are other ones:

| Before | Now |
|---|---|
| `apply`, `critical`, `keptFile{p, ids, shaped}` | `store.ApplyIn`, `store.AllCritical`, `store.KeptFile{Path, IDs, Shaped}` |
| `looks`, `unneeded`, `publishTrace`, `traceOf` | `trace.LooksIn`, `trace.NotNeeded`, `trace.Publish`, `trace.Message` |
| `ServingTest`, `servedBy` | `trace.Node`, `trace.Named` |
| `Prose`, `itoa` | `prose.Find`, `strconv.Itoa` |
| `run.refs.found` | `run.last.refs()` |
| `byText(t, p, b, found)` and its kin, for a list | `byText(b, f)`, for one finding |

**How it comes back:** revert the three commits that move the files.
