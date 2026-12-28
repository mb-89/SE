# Fresh reader over chapters 4 to 7, on night-base 445bcebdb (28 December)

Read, not run.

Read of chapters 4 to 7 as one way (branch `provisional/night-base`, head 445bcebdb). I read everything and ran no test and no `se` step. "Read in code" means I followed the check in the source. I changed nothing. Paths are below `the root of the repository`; the step files are in `se/process/chapters/1-4/ch4.cue` and `se/process/chapters/5-8/ch5.cue` to `ch7.cue`. `holds/` means `se/process/chapters/holds/`.

## HEAVY

**H1. A spike or other package without code, taken first, cannot end 7.2.**
- 6.4 allows "none" for Files and for Tests (`holds/ch6.cue:62,65`). It makes a spike a package (`ch6.cue:181`), and 6.7 puts spikes first (`ch6.cue:302`).
- 7.2 always requires text in `src/` and a run with at least one test that passes (`holds/ch7.cue:32-34`). `Missing` says "src/ says nothing" (`se/internal/work/state/holds.go:45`), and `runTests` refuses "runs no test" (`se/internal/state/checkpoint.go:242`). `NothingDue` helps only when every package is in the backlog (`files.go:354`).
- Two ways out: leave throw-away code and a test in `src/`, or build the next package first, although it may rest on the spike.
- Read in code.

**H2. Nothing in chapter 7 checks that the tests of chapter 6 turn green.**
- The first goal is "Every test of chapter 6 passes" (`kickoff.cue`, goals 7).
- 6.8 checks that `tests/` fails. 7.2 runs only "the tests of the packages that are built" (`holds/ch7.cue:29`). 7.3 only asks for the text "Green points" once for the whole folder, and "none" is accepted (`holds/ch7.cue:44`). A "none" written at W1 still passes after the last package.
- 6.8 names "Chapter 7: what to make green" as its customer (`ch6.cue:351`), but no step of chapter 7 has 6.6 or 6.8 as an input (`ch7.cue:28,74,111,153`). 7.3 line 5 still needs the integration tests.
- So `tests/` can be red to the end while every step is green. Only the words of the gate review can catch it, and its list claims "(tool)" for it (`ch7.cue:15-16`).
- Read in code.

## MEDIUM

**M1. Chapter 8 does not exist, and gate 7 points there.**
- `ch7.cue:19` lets a parked item pass when "carried to chapter 8 as a named gap". The gate's own end refuses that: "no later chapter with a gate, so nobody would ask for it again" (`se/internal/app/gateprep.go:344-345`).
- Chapter 8 is also a customer at `ch5.cue:319`, `ch6.cue:270` and `ch7.cue:136`, and is named in the intro at `ch7.cue:8`. After gate 7, SE says "the work is done" (`checkpoint.go:320`). No open point says that chapter 8 is missing.
- Read in code.

**M2. The skip that 4.3 allows does not pass gate 4.**
- `ch4.cue:168` and `holds/ch4.cue:91` let the search go for a cluster with one obvious option.
- The gate asks that "each cluster has options from prior art, and trimming was tried" (`ch4.cue:13`), and the Coverage line says that a skip of these two "does not pass there" (`holds/ch4.cue:87`).
- The kitchen timer is exactly this case.

**M3. When 4.1 is skipped, later steps ask for things that do not exist.**
- The timer is "likely one element", so 4.1 goes. Its rule covers only the box rows.
- 5.5 still starts from functions and clusters (`ch5.cue:247-248`). 5.6 still prints `- F1: FN1` as the form and "No path jumps to an element" (`ch5.cue:301`, `parts.go` throughSay).
- The code asks for nothing there (`parts.go`, throughFaults: `len(by) == 0`), but the text does not say so.

**M4. A skipped step still waits for the person.**
- `Decides` (`do.go:51`) ignores a "Skipped:" output. Without the flow, `askHere` (`handin.go:221`) then refuses the agent until the person types yes.
- This hits 4.1 ("the clusters"), 5.2 ("the budget of the spikes") and 5.4 ("the rating of each decision") where there is nothing to decide. A small project meets all three.
- Read in code.

**M5. Items written in the printed order are refused with a false message.**
- `AsksEach` prints the headings first and the items last (`holds.go:341-369`), but the first line that starts with an ID defines the item (`holds.go`, `item`).
- In 5.5, a line `- E1: FN1, FN2` below "Allocation", or a table row `| E1 |`, before the element gives "E1 has no Does: ...", although it stands further down. The same happens with separate files if `allocation.md` is read before `elements.md`. I did not check the order in which files are listed.
- 4.1 (FN below "Function DSM" or "Clusters") and 6.3 (CT below "Contract tests") have the same trap. No text says that the definition must come first.
- Read in code.

**M6. The fitness tests of 5.6 get lost.**
- 6.5 lists them as a supplier (`ch6.cue:212`), but no process line, output or hold of chapter 6 or 7 mentions them again.

**M7. 6.5 needs an order that nobody has written yet.**
- It splits by "packages on one chain" and "unordered packages" (`ch6.cue:220`). 6.7 takes "the packages and their dependencies" as an input (`ch6.cue:296`).
- The package file of 6.4 has no part for dependencies (`holds/ch6.cue:58-70`). "The packages that it waits for" is first written in 6.7.

**M8. 5.6 sends a requirement into a form that does not fit it.**
- A requirement that binds every function goes "to a design rule of chapter 4" (`ch5.cue:301`).
- The DR item there is "a type that about a third of the functions or more write or read", with the required labels Owner, Version and Contract tests (`holds/ch4.cue:34-41`). A cost limit or a response time is no type.
- 5.6 also does not say that this reopens 4.1 and puts 4.3, 4.4 and 5.5 out of date.

**M9. 5.1 and 5.2: the order of the bless is unclear.**
- 5.1 line 9 sends a close call to 5.2 "then back here", and line 10 is the bless (`ch5.cue:48-49`). But 5.2 reads 5.1, so SE names 5.2 only after 5.1 has ended, and 5.1 ends only with the person's yes.
- With a spike the person blesses the matrix twice, first a result that is still in doubt. Nothing says so. The way is not endless: `se step done` closes it.

**M10. Tools are named that a project does not have, and no open point says what to do.**
- 6.2 has such an open point. These do not:
  - 4.1: DSM derivation and clustering (`ch4.cue:58`)
  - 4.2: comparison tool and rating function (`:88,107`)
  - 4.4: fit check (`:214`)
  - 5.1: "decision skill", matrix engine with vetoes, Pareto front and sensitivity, facet engine (`ch5.cue:40,65-67`)
  - 5.4: drafting tool (`:216`)
  - 5.5: scoring tool (`:247-250`)
  - 6.3: tool report (`ch6.cue:132-133`; its end requires "Report", `holds/ch6.cue:50`)
  - 6.7: scheduler (`ch6.cue:317`)
- By search I found no such tools in `se/internal`. SE does have a Pugh template (`se/std/pugh/`) that computes totals, and 5.1 does not name it.

**M11. SE's own history, files and design print for a project.** All rows of the step model are printed (`se/internal/msg/way.go`).
- `ch6.cue:31,39`: `stories/`, `use-cases/`, `stories/README.md`. A project has `ch2/user-stories/` and `ch2/use-cases/`.
- `ch6.cue:341`: "Before the runner is built, the tool checks the plan". `:356`: "the case runner of iteration 1". `:13,63,256`: the runner, "a filter language".
- `ch6.cue:342`: "does not answer on the hub ... no responder", which is not true for a one-part timer.
- `ch7.cue:17`: "no block-list use outside its module"; block-list is explained nowhere in the process files.
- `ch7.cue:21`: "diff against the gate 6 tag"; I found no code or step that sets such a tag.
- `ch6.cue:8` and `ch7.cue:8`: "Draft", "No waves", "No stand-ins", "walked with the person when chapter 7 starts".
- `se/process/cards/glossary.md`, which each kickoff names: "CR-15 in changes/CR-15.md", "Q14", "F58", "C1.b", "Worker: see C1".

**M12. Findings of the last package: the gate contradicts the open point.**
- 7.3 says that a finding with no later package "stays here ... and nobody takes it up" (`holds/ch7.cue:46`). Gate 7 asks that "every note has a disposition" (`ch7.cue:18`).
- For a one-package project this is every finding. For change requests, 7.4 already names an issue or the RAID register.

## LIGHT

- **L1. Customer rows with no matching input.**
  - 4.2 and 4.3 name 5.3 as customer (`ch4.cue:103,154`), but 5.3 reads neither (`ch5.cue:133`).
  - 4.4 gives 5.5 the winner's seams (`ch4.cue:209`), but 5.5 does not read 4.4 (`ch5.cue:230`).
- **L2. An honest "none" is refused.** The places are 6.2 Findings, 6.1 Places (a timer page has no commands), 6.4 Element for a spike, 7.1 Tests (the card in 6.4 allows none), 7.4 Parked packages after the last one is free, and the Deadline line in 6.7. A sentence such as "There is no finding" passes, but the text does not say so.
- **L3. 7.4 does not say how a package is unparked.** Its number must be taken out of "Parked packages", or it waits until no other package is left (`files.go:241`).
- **L4. 6.8 starts with "Run".** No step says who writes the usage of 6.1 and the contract tests of 6.3 as files in `tests/`.
- **L5. 6.2 works with "the design inputs and the plan as they stand"** (`ch6.cue:80,84,90`). Neither exists yet in a new project. The open point covers only where a finding goes.
- **L6. Words never explained:**
  - "facet" in 5.1 is a row of the box; in chapter 3 it is part of a requirement
  - "module" in "one agent per module"
  - "work item page" (`ch7.cue:50,53,92`; the end asks for a file `W1.md`)
  - "Methods page" and "SyA 01" on the cards
  - "publish the packages" (`ch6.cue:182`)
- **L7. "Each spike held or failed"** (`ch7.cue:14`): no output of chapter 7 asks for the outcome of a spike by name.
- **L8. The prose review "read all prose outputs"** (`ch7.cue:20`), but prose-7 reads only 7.2 and 7.3 (`se/process/gates/gates.cue`).

## What holds
- The order package by package, parking, and the backlog agree between text and code. An existing test, `TestThePackagesGoOneAfterTheOther`, walks them (read, not run).
- Going back to an earlier chapter ends: a passed gate stays passed, and `se step done` closes what is only out of date. I found no endless loop.
- 5.2, 5.4, 5.5 and 5.6 reach 7.1. 5.3's "Changed line" and 5.6's "Failures" ask the person only when needed. The open points of the kickoff match what I saw of the code.
- No chapter is clean. Chapter 5 has the fewest contradictions of its own.

## Not checked
- No step was run, and no output was written to try an end. The refusals above come from reading the code.
- The flow tool, the cockpit pages, the text of the gate's review task, and most method cards.
- Chapters 1 to 3, except where chapters 4 to 7 read them.
- Whether the installed `se` is the same version as this branch.


