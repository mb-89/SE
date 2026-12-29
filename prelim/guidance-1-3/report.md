# How to do each step of chapters 1 to 3

`provisional/guidance-1-3`, code `aa7f76ce7`. It stands on `provisional/passes-when` (a part of #2515, PS5.1), which must go in first. Issue #2502 (closed) said that chapters 1 to 3 have no step models; no open issue covers them. A draft is in `issue.md`.

**What a person sees.** The agent gets steps to follow for the vision, the stories and the requirements, as it already does for chapters 4 to 7. Before, it had the name of the step and the folder.

## What is built

- The 16 steps of chapters 1 to 3 (1.1 to 1.9, 2.1 to 2.3, 3.1 to 3.4) have their `model:`: who hands in, what goes in, how it is done, what comes out, who takes it, what helps, and why. The form is the one of chapters 4 to 7.
- The words are from `board-export/method.md` and `work.md`. Of 294 lines, 32 are mine. Each of these ends with `// not on the board` in the file.
- Each heading and each label that SE asks for in an output is named in the guidance of its step, so the agent does not learn it from a refusal.
- No step of a running project is open again: the definitions have the same hash as before.

## Tests

`TestChapters1to3SayHow` compares the guidance with the installed process: a supplier stands before the step and a customer after it, names are right, every asked part is named, and a way to leave a step out is told only where SE takes it. Planted faults were caught. `TestStepModelRowsInOneStep` said that each model has a table on the board; it now allows chapters 1 to 3 to have none, and only these.

`se test` by impact against `6fc784fff`, `claude` off the PATH: chosen 484, passed 479, failed 0, not run 5 (real Git or real modules, and one with cases that wait for a build, a walk or a paid agent).

## The second reader

Its finds are worked in: assumptions go into the RAID register before gate 2; the fields and condition words of 3.2 are told; headings and labels stand in the outputs; the order of 1.3 and 1.4; two tables in 2.2; no claim on 7.3 in 3.3. Nobody read the repair.

## Not checked

- No agent has worked with it.
- The lines "Method card: ..." name cards that no installed file ships. This is the same in chapters 4 to 7.

## Conflicts (git merge-tree)

None with `provisional/all`.

## Message for provisional/all

Provisional GUIDE1

What the person sees: the agent knows how to work out your vision, your stories and your requirements with you, step by step, as it does for the later chapters.

Provisional decisions:
- OP1: 32 lines of the guidance are not on your board and are marked so; instead of only your own lines; why: without them the agent learns what SE asks for only when SE refuses its work; if no: the marked lines go out
- the guidance names method cards that SE does not bring along; instead of leaving the names out; why: the later chapters do the same, and an agent mostly knows the methods; if no: the names go out of all chapters, or the cards come in
