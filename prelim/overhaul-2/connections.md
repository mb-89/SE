# Contracts that force rework, and the blocks of SE

**Bottom line.** The circle is open: no folder of the code needs another one in a circle any more, and a test keeps it so. The parts with no link are apart, and each module has its
contracts in a file of its own. A change now breaks at most 27 % of SE, and 48 % at the start. What is left to do:

1. **Part these next:** `resolve`, `io`, `cli`, each used by 39 to 60 % of SE for different things. Together they hold about 9 points.
2. **Leave these pairs apart:** `hub` with `module`, and `settings` with `settings/settingsfile`. Each was joined on trial, and the reach got worse.
3. **At each overhaul,** run the matrix again (below).

The rest of this page is the way there: what was found before the circle was opened.

Measured at 3d80a9f4f, over 1,186 different commits of the last two weeks, with `matrix.py`.

## What a change costs

When a commit touches a package, on average 34 % of SE hangs on that package. At the start of the contests it was 42 % over the same commits. If we count what hangs on the very
functions and types that changed, it is 5 %. So most of the reach is no real need: it comes from packages that hold things together which have different users. Parting can win
at most what lies between the two numbers.

A contract itself seldom breaks: most changes add something or stay inside. When one breaks, the same commit has to rework other modules. The ten with the most rework:

| Contract | What it is | Broke, in two weeks | Modules that it reaches | Places reworked in other modules |
|---|---|---|---|---|
| `state` | The state of the steps, the settings in force, checkpoints | 62 times | 6 | 291 |
| `api` | Small shared words, such as the levels of a finding | 7 | 5 | 222 |
| `resolve` | The manifests of the modules, read into one register | 25 | 15 | 215 |
| `cli` | Answers and refusals of a command | 43 | 10 | 170 |
| `msg` | The messages between modules | few | 35 | 148 |
| `io` | The doors to files, Git, clock, network | 15 | 33 | 131 |
| `hub` | The program that connects the modules | 155 | 2 | 123 |
| `checks` | The findings and their rules | 142 | 4 | 117 |
| `vc` | Checkpoints and IDs in Git | - | - | 93 |
| `work/state` | What waits, and for whom | 14 | 5 | 75 |

The last column is counted by names, so it is about right and not exact. `hub` breaks most often, but nearly nobody outside sees it: that is how it should be.

## Where parting pays

Points of reach that lie between "by packages" and "by declarations". One package can win a part of it, never all.

| Package | Points | Touched by commits | Of SE hangs on it |
|---|---|---|---|
| `io` | 6.8 | 111 | 91 % |
| `checks` | 4.0 | 234 | 24 % |
| `resolve` | 3.7 | 80 | 64 % |
| `io/files` | 3.1 | 64 | 60 % |
| `state` | 3.0 | 145 | 27 % |
| `cli` | 2.6 | 81 | 41 % |
| `msg` | 2.1 | 28 | 95 % |
| `vc` | 2.0 | 54 | 45 % |
| `work/state` | 1.9 | 61 | 41 % |
| `install` | 1.9 | 76 | 31 % |

One cut alone wins little: the best single one, out of `state`, 1.4 points. The way through another package stays open until several are cut. So a contest needs a plan for a few at once.

## The circle of 16, as it was

`agent checks cli install items land learn lsp process release sedoc sentinel settings state testsel work`. These links close it:

| From | To | What it takes from there |
|---|---|---|
| `release` | `sentinel` | the name of the module |
| `work` | `checks` | one question: is this file a test |
| `sedoc` | `settings` | the folders that stand for a component |
| `sentinel` | `land` | one question on commits beyond the main branch |
| `work` | `process` | two names of files |
| `learn` | `sentinel` | one question: is this line a script |
| `learn` | `install` | which agent is installed |
| `sentinel` | `testsel` | two questions on tests started by hand |
| `agent` | `install` | the installed version and its date |
| `work` | `state` | four names on merges |
| `sentinel` | `checks` | five questions on a changed text |
| `state` | `install` | twelve names: the folders that a person builds from |

Each one is a small thing that belongs further down, or a question that the caller can hand in. Only the last is work. A smaller circle of five (`api io module msg resolve`) hangs on four
uses, and `pages` with the pages of the process on 26.

## The matrix

`matrix.svg`: a row uses the column, dark means many uses, and the number is how many commits changed both. All marks right of the grey line close a circle.

## Always together

The next chapter but one has the pairs. A border between two parts that always change together saves nothing, so
nobody should part them further.

## As a part of each overhaul

1. Run `matrix.py` with `--circles --split 16 --picture`. It reads the history once; SE itself reads none.
2. Part what has no link. Open the circles. Both need a review and no contest.
3. Play the contest on the top of the list, a few packages at once. The number stays the reach (`fair.py`). A split whose halves change in the same commit wins nothing there, and neither does
   a name that moves to a third place which everybody uses.
4. Close calls go into the retro, with the picture.

## The messages between modules

**`contracts.cue` should be parted by module.** Its 55 names have 17 owners, and most changes touch the names of one owner only. Yet the file stands in `msg`, on which 95 % of SE hangs.

- 94 different commits changed the file in two weeks. 89 of them changed 12 blocks or fewer, and 58 of these only names of one module.
- By the block that changed, 3.9 of 18 modules must be worked on again, on average. By the file it is all of them.
- **What stays shared:** the 49 types, such as a finding or a step. Five of them caused most of the rework, `State`, `Step` and `Action` first.
- **The widest names** change seldom: `settings/effective` reaches 13 modules and changed twice, `log/append` 11 and once. They cost little.
- **The proposal:** each module has its names in a `contract.cue` of its own, beside its `examples.cue`, as a module from outside has already. The types stay in `msg`.

`messages.py` counts this.

## Pairs that always change together

| Pair | Together | Reach of SE when joined, on trial |
|---|---|---|
| `hub` and `module` | 30 of 32 commits | 35.4 to 35.6 %: a module from outside would link the hub with its whole server |
| `settings` and `settings/settingsfile` | 11 of 13 | 35.4 to 35.9 %: three parts read the file alone |

## What was not measured

- The formats of files and items (`se/std` changed in 43 commits).
- A change of behaviour behind an unchanged head of a function, and a use by text.
- About 5,000 changed declarations have no place today, because they are gone. They count in "places reworked", not in the rest.
