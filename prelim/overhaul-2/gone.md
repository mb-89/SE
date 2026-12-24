# What went before the overhaul, and came back

**Bottom line.** Ten features were out of SE. The owner said no to that, so all ten are back, each in a commit of its own on `provisional/features-back`.
The words of the requirements and stories hold again. To take one out, revert its commit. Nothing of the ten is left out, but one ability of
feature 3: SE takes no project back to an older SE. The owner does not need older versions.

## The ten

The numbers are those of the first version of `features.md`. The commits are "Back, <number> of 12".

| Number | Feature | Commit | What the owner sees again | To take it out again |
|---|---|---|---|---|
| 1 | Table of old refusals | 34dccee5e | Nothing | Revert |
| 2 | Scripts and records of the old plan | 9b9c35e01 | A push that changes the old plan checks it, in 4 seconds | Revert, and 3 files by hand |
| 3 | Moving a project to a newer SE | 7029b79d6 | `se new` brings an old project along. Its settings change only in your own terminal or by `/se:cfg renew` | Revert, and 13 files by hand |
| 5 | Principles measured by a command | c34ddc264 | The overhaul has its chapter on the principles | Revert, and 4 files by hand |
| 6 | Notes in an artifact | df5d73d03 | Nothing yet: no program uses it before #2662 | Revert, and 13 files by hand |
| 7 | Risks by a command | a3514b1c6 | `se raid` writes the files in `raid/` | Revert, and 8 files by hand |
| 8 | Late ideas by a command | 54c5df269 | `se change` keeps a late idea as a change request in Git | Revert, and 11 files by hand |
| 10 | Named values | 944234586 | A value in several documents is changed in one place | Revert, and 18 files by hand |
| 11 | Benchmark of SE | 888f61a64 | Story 9 names the benchmark again. No command starts it before #2632 | Revert, and 12 files by hand |
| 12, in part | Smaller review of a late change | 57b897d6a | A late change in a chapter gets a small review, not a whole one. It gets none where it touches no requirement, interface, budget or decision: then the checks run, and your bless stands. So a changed sentence of plain text, such as "must stop" into "must not stop", comes to you without a review (F37.e) | Take 8 out first. Revert, and 7 files by hand |

Each revert was tried alone on this branch. The trial branch moved many folders since the features went, so most need a hand, and Git names those files.
The small review (12) is needed by 8. 7 and 8 share one function,
in the commit dbe453ae0; it stays while one of them does. After a revert, renew the generated files: run the test that is red with
`se test --update <test>`.

## Where something had come in its place

One way is kept in each case.

| Number | Kept | Not kept |
|---|---|---|
| 2 | `ch6/i2/trace.py` writes the trace, as the flow tool needs it | `tools/requirements.py`, a second copy |
| 2 | The pages that the scripts write stand not in Git: `ch6/i2/integration.md`, `red.md` and `verification.md`, `prelim/plan.md` and `reuse.md`, and the picture of the schedule | The copies in Git |
| 2 | `ch6/i2/plan.md` with the table that a test reads | The whole page. `plan67.py` stops with an error, now as before it went |
| 3 | An old setting is known by the name of its rule | The old rule numbers |
| 7 | One file for each entry in `raid/` | The one file `docs/raid.md` |
| 8 | A late idea is a change request | A late idea as a note, or as an issue |
| 11 | The advice to run or to skip stands in the issue that asks for a run | A second page for it |
| 12 | The small review of a late change | Always the whole chapter |

A late idea (8) can become an issue later: the flow tool writes the issue, with the step, the state and the reason that `docs/changes/CR-1.md` holds now.
`se change`, `se next` and the process view then read these requests from the issues, and `docs/changes` goes.

A command that is gone says what to do in its place. The one list for this is `se/internal/cli/gone.go`; only `config` is on it now.

## What is known and stays

| Number | What | Why it stays |
|---|---|---|
| 7 | Nobody notes who closed an entry in `raid/`, and when | The reason stands in the entry; Git has the person and the time |
| 7, 8 | Two branches can give the same number, such as R24 or CR-3 | Git stops the merge with a conflict, and no text is lost |
| 8, 12 | `se change gates` names a gate for a small review, and the gate then asks for the checks alone | A gate looks at the text of its own chapter. The answer says so now |
| 10 | An item that shows a changed value is not marked out of date | The plan decided that with IT2.2, against the words of F63.c |
| 10 | No page shows the values yet; `items/get` gives them | It was so before the feature went |

## Code that only tests called

No program called these parts, so nobody sees a change. The commits are on `provisional/less-weight`. Each is taken back by a revert of its commit.

| Part | Its issue | Commit |
|---|---|---|
| The three ways to show an item in a page: a page, a part and a table | The cockpit frame (#2564), open | Less weight, 6 |
| Each comment of a returned copy becomes a note, in `pages/data`; `se form` does this in its own way | SE has no web server (#2988), open | Less weight, 7 |
| The import of comments by a request of its own, `pages/import`, and by one set of one author; `se form` keeps its import | Comments brought back (#2562), closed | Less weight, 8 |
| Ways to ask the index of the items beside the filter; a filter from a `.base` file, and a filter written back as text | The index as its own module (#2655), closed | Less weight, 9 |

One part stays in the code though only tests call it: four functions of `internal/vc`, with which work goes on after a stop. The open issue on
rewriting version control (#2804) decides.
