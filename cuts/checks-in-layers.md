# The checks in layers

- **Different:** `se/internal/checks` was one package that seven others saw whole. Now each caller sees the layer that it asks, and nothing below it is told.
- **For whom:** a developer of SE. A person and an agent see no difference: commands, words, findings and files are the same.
- **The harm** that it prevents: a change of one rule could break the test runner and the work of a card, which need no rule.
- **The one rule** that does: a layer imports only the ones under it.
- **What is lost:** the short name. `checks.Open` is `finds.Open`; the table has each move.
- **How it comes back:** revert the commit "checks in layers" and the two that follow it.

| Package | What it holds | Who sees it |
|---|---|---|
| `checks` | the rules of a file, the owner of the findings, `se check`, what a push asks | app, land |
| `checks/looks` | what a run reads of a project, the open looks, what each requirement stands at | app, land, testsel |
| `checks/itemlist` | the items of the trace and of the backlog, for the pages and a card | app, land |
| `checks/edits` | what the sentinel asks before an edit | sentinel |
| `checks/takes` | what a commit and a push may not take | app, land, sentinel |
| `checks/joinloss` | what a join lost | land |
| `checks/finds` | the open findings: their shape, their levels, their set on the hub | app, land, testsel |
| `checks/trace` | the graph of the trace and the tests of a file, from their text alone | app, testsel, work |
| `checks/wording` | the prose rules | app |
| `checks/worktree` | the files and the modules of a project | app, land, testsel |
| `checks/say` | the small words of an answer | the checks |

New names beside the new places: `checks.Prose` is `wording.Check`, `checks.Takes` is `takes.Added`.
