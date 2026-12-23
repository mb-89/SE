# What we owe: seven measures of technical debt

**In one line:** debt is what each later change pays for. Seven measures show it, each has a contest to halve it, and one program
counts them: `debt.py`. Nothing starts before the owner says so.

Measured at `provisional/dev` on 23 December, 18:30 UTC: SE 82cd2410d, the flow tool 39d312d56, obs 5203b8bee, obs-html
784654065. The numbers move with the branches.

## The list

| # | Measure | What we owe | SE | Flow tool | obs | obs-html | Goal for SE |
|---|---|---|---|---|---|---|---|
| 1 | **Unfinished** | It was begun, no program does it, and no open card holds it | 230 to 268 | 0 | 0 | 0 | 134 |
| 2 | **Code**, lines | Each line is read and kept right at each change near it | 128,979 | 22,749 | 9,743 | 33,578 | 64,500 |
| 3 | **Reach** of a change | One change can break this share of the code | 40 % | 37 % | 37 % | 38 % | 20 % |
| 4 | **Not pure**, functions | They cannot be tested or kept without the real world | 704 | 385 | 115 | 387 | 352 |
| 5 | **Tests**, lines | Each test changes with the code it holds | 122,064 | 21,309 | 17,406 | 42,112 | 61,000 |
| 6 | **Check time** | Each change waits for it | 32 min | 5.5 min | not read | not read | 16 min |
|   | the same here, 4 cores, all tests | | 18 min | 8.6 min | 15 s | 2 min | 9 min |
| 7 | **Size** of the files | Each clone and each agent carries it | 15.8 MB | 3.9 MB | 2.0 MB | 8.6 MB | 7.9 MB |
|   | the same with the history, packed | | 36 MB, and 22 of one program | 5 MB | 8 MB | 18 MB | may not grow |

The order is the order of the contests. The time on GitHub is the median of the green runs on the main branch, as the tab
Statistics takes it. This session may not read the runs of obs and obs-html.

**One place counts.**

- Code, tests and check time are the numbers of the tab Statistics. `debt.py` calls the same functions (`src/statistics.js` of
  the flow tool), so the two cannot differ.
- Reach, not pure, unfinished and size stand on no page today. `debt.py` counts them.
- Not pure in SE comes from `gopure`, the analyzer of `prelim/pure` (issue #3011): functions that touch files, programs, net, clock or
  chance by themselves and stand in no door. Its predecessor here, `reach.go.txt`, found 661 of the same functions and none besides.
  `gopure` finds 43 more, mostly calls to the hub's network. So it stays, and `reach.go.txt` counts only what each command needs.
- The other three are counted by the names that a function uses, and they have no list of doors. So compare a repository with
  itself, never with another.

## Each measure: how it is counted, how one could cheat, what stops that

| # | Counted | Cheat | What stops it |
|---|---|---|---|
| 1 | With no open card, of the entries in SE's own lists: 303 functions that no program reaches, 18 names that nobody answers, 23 commands not on the hub, 16 known faults of contracts, 5 requirements without a test, 124 of 435 acceptance cases that run nothing | Call a part once without use. Name it a tool for tests. Delete the line of the story | A part counts as finished only when a person or a program can use it, and the entry shows how. The lists of exceptions and the 435 cases are frozen. A dropped line of a story is a cut that the owner sees |
| 2 | Lines of program that the project wrote | Long lines, joined files, code moved into data or into a library, a foreign copy | The formatter runs first. Data, settings and written files are counted beside it (`count.py`), and size must not grow. A new library is a cut to be named |
| 3 | For the last 200 commits: the code in the modules that they touched and in all that import them, as a share; then the mean | Calls by a text or a message, one place that knows all, a module cut in two, code moved to another repository | The list of the 200 commits is frozen at the start. A name on the hub counts as an import in the judge's reading. A moved file keeps its old commits |
| 4 | Functions outside the I/O modules that touch the world by themselves | One big function in place of many. A read handed in as a function. A module that is only called a door | Their lines count too (26 % of the lines outside the doors today), and must fall as well. The judge reads the list of the doors. The lines of the I/O modules may not grow by more than 3 % |
| 5 | Lines of tests that the project wrote | Tests thrown away, tables moved into data | 60 faults put in, half of them real old ones: what was found before is found after. Data of tests is counted beside it |
| 6 | The median on the main branch, and one full run here with nothing kept | Results used again, tests moved out of the run, more machines | The faults put in, as for 5. The number of tests that ran is shown beside the time. A kept answer needs a check that it follows its inputs. The same machines |
| 7 | All files that Git holds now, and the history packed | Packing files into archives, moving them to another place that is still loaded | Both numbers count: an archive makes only the first one smaller. What a test or a setup loads from outside is added |

**The warning for 6 is real.** On 27 November the check of SE fell from 6 minutes to less than 1, because results were used again.
The worst trouble followed from 2 to 4 December, and the number did not show it.

## What the history of SE and the flow tool says

- **No number of a whole repository is proven to stand before trouble.** There are about 8 troubles, they overlap, and quiet days are
  few. Lines, tests, size and packages only grow with the days. The check time was high before one trouble and missed four.
- **File by file there is more to see.** Files that changed often in the days before needed more repairs later, in all four
  repositories, and more than their size explains. In SE's Go the same holds for files that import much, in the flow tool weakly, in
  Python not. That speaks for reach.
- **But** these numbers say where work will come, not where it goes wrong. Once the later changes are taken out too, almost nothing is left.
- Reach itself does not foretell how many modules a commit really touches. It says what a change can break.

So the list rests on what each measure costs every day, and not on a proof that it foretells trouble. Repairs were found by the
words of the commits, and about 3 in 10 of these were wrong.

## What each number is made of

- **Unfinished, SE:** only what no open card holds is owed: 268 of 489. For 38 of them another open card names the same file, so it may
  hold them: the sweep found four such parts. That leaves 230 for sure. The other 175 are the plan of this iteration, and 46 are
  in the backlog. Owed are 131 functions that no program reaches, 108 acceptance cases that run nothing, 16 faults of contracts, 8 names
  and 5 requirements. For many of the functions the card was closed and the part stayed. The most functions that nothing reaches, plan
  included, are in `internal/pages/review` (39 functions), `internal/vc` (32), `internal/io/forge` (31),
  `internal/learn/notes` (27) and `internal/agent/notes` (24). They have about 4,300 lines.
- **Reach, SE:** `internal/io` (92 % of the code hangs on it), `internal/sedoc`, `internal/learn`, `internal/checks`, `internal/hub`.
  No Go package imports in a circle, but by folder 17 parts stand in one circle.
- **Reach, others:** `src/acts.js`, `src/merge.js`, `src/template/checks.js` in the flow tool; `src/obs/components.py` in obs;
  `bars/comments.js`, `artifact.js`, `table.js`, `tables.js` in obs-html.
- **Size, SE:** of the history 21.7 MB are one compiled program, `se/se`, that came in with a commit of 17 December and is gone from the files.
  10 MB are pictures. Of the files 1.5 MB are the built flow tool, and 1.3 MB one picture, `ch4/i2/box/box.png`.
- **Size, obs-html:** it was 55.7 MB, and 48.3 of them were recordings of the browser. Another session cut them on the same evening:
  8.6 MB now, 1.0 of them recordings, and all tests in 2 minutes where they took 4. So half was easy here, and this contest is won.
- **The history can only shrink by writing it anew.** That is a force push, and it changes the name of each commit. No contest does that,
  and the compiled program is counted apart. A new clone can be small in another way: only the newest state of SE is 6 MB.

## How hard is half?

| # | Half in SE | Why |
|---|---|---|
| 1 | Likely | Half of them are functions that can go. The cases are harder: each must be written, or its line in the story dropped |
| 2 | Hard | Features that few use are 30 % at most. The rest must come from writing the same thing shorter |
| 3 | Very hard | The 40 best single cuts of imports bring it from 40 only to about 27 %. More needs a stable face for about 10 busy modules. In obs and obs-html about 20 cuts are enough |
| 4 | Hard | More than half of them ask for files or for Git. They must get the content handed in |
| 5 | Likely, after 2 and 4 | Tests of cut code go with it, and pure functions need no set-up |
| 6 | Likely | On GitHub the job `real` runs 1,474 s of tests that need no real program. obs runs 1,539 tests in 15 seconds |
| 7 | Easy for the files | A few big files. The history is left alone |

## Looked at and left out

| Left out | Why |
|---|---|
| Copies | Under 1 % of SE's program lines, and 9 pairs of equal functions. Across the repositories it is a short list (below) |
| Big files, long functions | Long functions are 9 to 10 % of the code everywhere, and big files are the size again. Cutting a file in two would halve it |
| Functions with many branches | 17 % of the code in SE. No sign that they cost later changes once their size is taken out |
| Modules in one commit | It is what we want to see fall, but smaller commits lower it at once |
| Open findings | SE 28, and those I looked at were false alarms. In the others it is mostly the length of sentences |
| Exceptions and switched-off checks | 57 lasting ones in SE. Those that were read have a reason. There is no open TODO |
| Requirements without a test | Counted in 1 by SE's own list. By letter it is 30 of 278, and up to a third of those is wrong |
| Exported names that nobody uses | 955 in SE. It moves with the lines, and renaming would lower it |
| Settings, commands and rules that nobody uses | Few, and not in Git who uses them. The list of the features has them (`features.yaml`) |
| Dependencies | 10 direct ones in SE, none in the flow tool |
| Texts that no longer hold | About 14 places in all four. To repair once |
| Branches | Work in progress. Deleting them would "halve" it |

**Code and tests** always moved together: about one line of tests for each line of program. Both stay all the same, for one can fall alone,
and the owner named both.

## To repair once, with no contest

- Two commands for the settings: `se config` and `se cfg`. Two ways to read a setting.
- `dictate.js` stands in SE and in the flow tool, and each says that the other is the source. `RUNME.cmd` stands in three repositories.
- Two clients for GitHub: SE's `internal/io/forge`, mostly not reached, and the flow tool's.
- obs-html declares `markdown-it-py` and imports it nowhere. obs has two versions of itself: 10.6.3 in `se.yaml`, 0.2.3 in
  `pyproject.toml`.
- 90 marks in SE's case tables name requirements that are gone.
- The rule `chk-028` of `se check` says that parts such as F54.e do not exist, though they do.

## How sure is this

- Two programs, written apart, counted the reach. They differ by less than one point.
- Not pure outside SE: of 30 hits 1 was wrong and is repaired; a name that is both a word of the page and a variable can still
  fool it. Of what it calls pure, nothing was read.
- Which card holds a function was guessed for those that the list does not name one by one: the card with the most parts of the same
  package. A case counts as planned only when an open card names its line of a story, so a few of the 108 may be planned all the same.
- SE's own lists give "unfinished". What nobody wrote into a list is missing, so 0 for the others means "no list", not "nothing open".
- One full run each gave the times here. That of the flow tool ran nearly alone, and that of obs while others worked. The time and the
  size of obs-html are those that its own session measured.
- Nobody but the people who build SE was asked what they use.
