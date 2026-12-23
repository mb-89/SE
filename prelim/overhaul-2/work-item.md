---
template: work-item
template_version: 2
kind: change
element: Tools
serves: ["F22.g", "F22.b", "Q22", "Q11.a"]
blocked_by: []
where: ["se/internal/learn/retro.go", "se/internal/learn/retro/debt.go (new)", "se/internal/learn/retro/debt_test.go (new)", "se/internal/learn/retro/report.go", "se/internal/learn/retro/judged.go", "se/internal/learn/module.yaml", "se/internal/learn/agents/se-retro.md", "se/internal/learn/agents/se-overhaul.md (new)", "requirements/F22.md"]
refs: ["prelim/overhaul-2/: debt.md has the measures, contests.md the rules, guidance.md the new texts"]
inherited: []
guidance: [work agent, Go code]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
estimate_min: 240
---
# Every overhaul counts what the project owes, and contests halve it

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-23 | Design | session:session_01HPuFoJ5m8cX2tECRoeN1RQ | From the owner's word on pruning contests, and from the preparation of the first one. |

## Overview

Goal: every overhaul strikes down what the project owes, and you see what each cut would cost you.

Today an overhaul only counts. It names central files, copies, and rules that never fired. Nobody has to make anything smaller, so
the project only grows. SE has 290,000 lines now, and one full run of its tests takes 18 minutes.

You asked for a contest for each measure of debt, with half as the goal: several agents try the same thing, each for itself, and
the best result wins. Seven measures are proposed: what is unfinished, lines of code, how far one change reaches, functions that are not
pure, lines of tests, time of the check, and the size of the repository.

What you will see:

- The report of an overhaul starts with the seven numbers, their change since the last one, and half as the goal.
- It has a chapter "Contests", with one line for each entry: what it reached, what goes, and what you lose.
- One question before it starts: what may the contests cost?
- Your yes or no to each cut that you would notice, on the one issue of the retro. Nothing goes before it.
- A new look is shown to you side by side, in a session.

Some things no contest may cut: your yes, your data, and the stops that you rely on.

Outcome: after each overhaul the project owes clearly less, or you know why not.

| ID | Question | Met | ! | Evidence |
|---|---|---|---|---|
| O1 | Is it one thing? | yes | | "An overhaul holds contests and reports their results." |
| O2 | Which checks show it is done? | yes | | F22.g: `TestAnOverhaulCountsTheDebt` gives each measure for a sample project, and the change since the last overhaul. `TestAnEntryNamesItsLoss` refuses an entry with a cut that says no loss. F22.b: `TestTheReportHasTheContests` shows two entries with their numbers, and the cuts as decisions of the person. Q22 and Q11.a: the first overhaul with it, in SE's own repository, reports all seven numbers before and after. |
| O3 | Do the run flags follow the criteria? | yes | | An agent can design and build it alone. Not trivial: a new part of the report, and a new agent text. |

Bottom line: an overhaul no longer only counts, it also pays debt, and you decide what you would miss.

## Design

**How it works today.** `se retro --overhaul` runs `overhaul` in `se/internal/learn/retro.go`. It measures files, principles and rules.
The agent `se-retro` judges and gives its findings back with the input `findings`.

**The change.**

1. **The debt.** `Debt(tree, flow) []Measure` in the new file `debt.go` gives the seven numbers. Lines of code, lines of tests and
   the check time come from the flow tool, whose tab Statistics shows them, by its new command `numbers`. Reach uses `Reach`, and
   not pure uses the principle "Pure functions": both are there. Unfinished and size are new. A number that nobody can count
   says so. The record of the retro keeps them all, and the next overhaul names the change.
2. **The time here.** The overhaul reads it from the newest full run that `se test --all` kept. With none it names the command. It
   runs no test itself.
3. **The entries.** The input `findings` takes a second form: `contest`, `entry`, `reached`, `branch` and `cuts`. Each cut has `what`,
   `lines`, `loss` and `back`: how it returns. SE refuses a cut that lacks one of them.
4. **The report.** A chapter "Contests" shows the entries of each contest, the best first. A cut with a loss becomes a decision of
   the person, as each choice of a retro does. One without a loss is a plan.
5. **The agent.** A new text `se-overhaul.md` holds the list of the measures, their order and the rules of the contests. `guidance.md` has its
   words. It names what nobody may cut. The agent `se-retro` leads to it.

The contests themselves are work of agents. SE starts none by itself: it says in the report how many agents a contest takes, and
your yes at the start of the overhaul covers them.

**Tests** stand in `se/internal/learn/retro/debt_test.go` and beside the files that change.

| ID | Question | Met | ! | Evidence |
|---|---|---|---|---|
| D1 | Are all interfaces named? | yes | | New: `Debt` and `Measure` in `debt.go`, the command `numbers` of the flow tool, the form `contest` of the input `findings`, the chapter "Contests", the text `se-overhaul.md`. Used: `overhaul`, `AddFindings`, the record of a retro. |
| D2 | Does it change a contract? | yes | | The tool `se_retro` takes one more form of findings. The old form stays. |
| D3 | Which traps could sink the implementation? | yes | | 1. An entry can win by a trick, such as long lines or code moved into data: no other measure may get more than 3 % worse, and the judge takes tricks out. 2. A test that is gone makes every number better: the judge puts old faults back in, and those that were found before must be found again. 3. A project in another language: the kinds come from the endings of files, as SE knows them already. 4. The report stays on this machine, and the issue holds no measured time. |
| D4 | Will the implementation be trivial? | no | | A new form of input, and a new chapter with decisions. |
| D5 | Can the implementation run in an API session? | yes | | Go code with tests in memory, and texts. |
| D7 | Does the module state only things about itself? | yes | | Each project gets its own numbers. What nobody may cut is said in general words, not by files of SE. |

### Choices

| ID | Choice | Instead of | Why |
|---|---|---|---|
| CH1 | The contests stand in the overhaul. | A command of their own. | The overhaul measures already, and its report is the one place for your answers. |
| CH2 | SE measures and shows, agents compete. | SE starts the agents itself. | SE starts no agent today, and how many may run is yours to say. |
| CH3 | Each cut says what you lose. | Only the lines that go. | Half of the lines is easy to reach when nobody says what is missing. |
| CH4 | One review, then the author proves the repairs. | Rounds until nothing is found. | Your rule for every review. |
| CH5 | Every overhaul holds contests, and only the cost is asked. | Contests only when you name them. | Your word of 23 December: every overhaul has very ambitious goals. |

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
|---|---|---|---|---|---|---|

Bottom line: SE counts what the project owes, takes the results of the contests into the report, and you decide on each cut that you would notice.
