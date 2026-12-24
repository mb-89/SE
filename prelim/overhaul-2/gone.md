# What went before the overhaul

**Bottom line.** Ten features are out of SE, each in a commit of its own. To take one back, revert its commit. The words of the requirements and
stories are unchanged. The owner decides for each: the words follow, or the feature comes back.

## The ten

The numbers are those of the first version of `features.md`, as the commits have them. The commits are "Gone, <number> of 12".

| Number | Feature | What the owner sees | Taken back with |
|---|---|---|---|
| 1 | Table of old refusals | Nothing | Its commit |
| 2 | Scripts and records of the old plan | A push checks the trace in place of the plan | Its commit |
| 3 | Moving a project to a newer SE | An old project opens as it is; an old setting is a finding | Its commit |
| 5 | Principles measured by a command | The overhaul has no chapter on the principles | Its commit |
| 6 | Notes in an artifact | Nothing: no program used it | Its commit; tried once, two small conflicts |
| 7 | Risks by a command | A risk is a file in `raid/`, written by hand | Two commits, the second part first |
| 8 | Late ideas by a command | A late idea is a note or an issue | Its commit |
| 10 | Named values | A value in several documents is changed in each | Its commit |
| 11 | Benchmark of SE | No numbers of SE on whether SE helps | Two commits, the second part first |
| 12, in part | Smaller review of a late change | A changed chapter is reviewed as a whole | Its commit |

A command that is gone says what to do in its place. The one list for this is `se/internal/cli/gone.go`.

After a feature came back, the generated files are written anew: run the test that is red with `se test --update <test>`.

## Code that only tests called

No program called these parts, so nobody sees a change. The commits are on `provisional/less-weight`. Each is taken back by a revert of its commit.

| Part | Its issue | Commit |
|---|---|---|
| The three ways to show an item in a page: a page, a part and a table | The cockpit frame (#2564), open | Less weight, 6 |
| Each comment of a returned copy becomes a note, in `pages/data`; `se form` does this in its own way | SE has no web server (#2988), open | Less weight, 7 |
| The import of comments by a request of its own, `pages/import`, and by one set of one author; `se form` keeps its import | Comments brought back (#2562), closed | Less weight, 8 |
| Ways to ask the index of the items beside the filter; a filter from a `.base` file, and a filter written back as text | The index as its own module (#2655), closed | Less weight, 9 |

Two things stay in the code though only tests call them:

- **Work goes on after a stop.** Four functions of `internal/vc`. The open issue on rewriting version control (#2804) decides.
- **The check of an item against its template when it is written over the hub.** The contract of `items/put` promises it, and no program switches it
  on. Either a program does, or the promise goes. The editor checks the same items itself.

## Sentences that no longer hold

| Where | The sentence, or what of it | Since |
|---|---|---|
| Q6 | "SE shall bring every SE project to that version without manual migration" | 3 |
| IT6 in `ch6/i2/integration.yaml` | "after the upgrade, se.yaml records 0.4.1" | 3 |
| `PRINCIPLES.md` | "the overhaul checks them", and "The overhaul reports ..." in all but the last principle | 5 |
| F54.b, with its test | "in one private notes artifact per project where the harness offers artifacts"; "a retro on another machine collects it" | 6 |
| IF1 | "SE keeps notes in a session artifact where the harness offers one" | 6 |
| Story 7, UC9 | "in a notes artifact" | 6 |
| F37.a, F37.g | "record it as a change request at once"; "keeps its change request, closed or open" | 8 |
| F37.f | "name each chapter the traces do not reach, and ask the person" | 8 |
| Story 3.2 | Each line with CR-4, and "the agent writes the CR" | 8 |
| UC11 | "the change request stays"; the two failures | 8 |
| Chapters 6 and 7 in `se/process/chapters` | "a gap is a change request"; "a change request (story 3.2)" | 8 |
| F63 | All of it | 10 |
| C11 | "every other value is stored as its derivation from named values (F63)" | 10 |
| F55, IF7, UC13 | All of each | 11 |
| Q1 | Its proof by benchmark runs; the goal stays | 11 |
| F22.g | "Where the benchmark component is installed, ..." | 11 |
| IF4.c, IT22 | "the benchmark ask" | 11 |
| Story 9 | "Run the benchmark on 0.4.0?" and each line with `benchmark` | 11 |
| `RULES.md` | "SE and its benchmark" | 11 |
| F37.e, F61.f | "give each gate it crosses a delta review"; "a late change gets a delta review" | 12 |
| Story 3.2, UC11 | "a delta review"; "only what changed since the last review there" | 12 |
| Chapters 5 and 6 in `se/process/chapters` | The tools `facets.py`, `dl55.py`, `trace56.py` and `plan67.py` | 2 |

F63, C11, F55 and IF7 have no test any more. They stand with that reason in `se/internal/checks/own_test.go`.
