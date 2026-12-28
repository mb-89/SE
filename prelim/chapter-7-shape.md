# Chapter 7 on paper: a package is an issue

**In one sentence:** the flow already does what chapter 7 asks of its packages, so SE keeps only the words of the steps, one check at the gate, and a small way for a project without the flow.

This replaces the shape of 28 December, noon, which gave each package its own steps and states in SE. The words in quotes are the canvas's.

## What does it already

| The canvas asks | What does it |
| --- | --- |
| a package, "one output, the files it owns, what it serves" | an issue, with the card of 6.4 as its text |
| what a package waits for (6.7) | "blocked by" between the issues |
| "a ready package: its input blessed, the spikes it rests on done" | an issue whose input you blessed, with nothing open before it |
| "as late as possible" | the setting for how many steps out from finished work a design may run (3) |
| "within the worker cap" | the setting for the workers (10 here) |
| "bless on the work item page", "a bless freezes the input with its fingerprint" | your bless of the input, which counts for that text only |
| "bless the output, or send it back with a note" | your bless of the output, and send back |
| "merge the package onto main, run the affected tests on the merged result" | the merge of the flow, when the check is green on the newest base |
| "a question, with the options and a recommendation" | the issue waits for you, with the question on it |
| a change request | an issue of its own; the package is blocked by it |
| "parked ... the work goes on with the next ready package" | an issue that waits; the others go on |
| which front goes first | the work order of the flow |
| "a cap (time, cost, tries)" | the settings for minutes, dollars and send-backs |
| gate 7 waits for every package | the issue of the gate is blocked by them |

## What is left for SE

1. **The words:** what 7.1 to 7.4 each have to say, as the steps print it. They stand.
2. **One file for each package** in `ch7/`, with the design input, the output and what is handed on. It comes to main only with the merge, so a file on main means a merged package.
3. **One check in 7.5:** each package of the plan has its file on main, or stands in the backlog with its reason. It asks GitHub nothing.

## Without the flow

One agent, one package at a time, in the order of the plan. The current package is the first of the plan with no finished file. 7.1, 7.2 and 7.3 are done for that one, and then 7.1 comes again for the next. Your bless is your own act in your own terminal, the same one as at a gate. There are no two fronts and no parking: the agent stops at a question.

## What goes out

The steps for each package (`7.1.W3`), the states ready and parked, the line for each front, the reader of the plan's order, and their tests. About 300 lines of Go.

## What does not fit, and is yours to decide

1. **The red tests.** The canvas has them in the design input, before your bless. In the flow the input is only a text, and the branch begins after the bless. Then the tests are named in the input and written first in the build, or the flow changes.
2. **Work that nobody would notice** goes in by the flow's rule without your bless. The canvas gives it "an agent for enablers, spikes and tools" at the input, and says nothing of it at the output.
3. **A find with no later package** to go to: the canvas has no word for it.

## Time

About one hour of an agent, most of it tests.
