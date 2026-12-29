# Last reader over chapters 4 to 7, on provisional/all 1a9af4788 (29 December)

Everything here is **read, not run**. I wrote one trial test in a scratch copy, a hook refused `go test`, and I deleted the copy. The worktree is unchanged. Paths are below `se/`. "The timer" is project (a), "the program" is project (b).

## Heavy

**1. 7.2 can end without running the tests of the package just built.**
- The hold asks for one line "Test command" somewhere in the folder `ch7/build/` and does not say in which file (`process/chapters/holds/ch7.cue:29-30`).
- SE joins all files of the folder and takes the first such line (`internal/work/state/holds.go:663-667`, `line` at 860-866). `W1.md` is read before `W2.md`, and before a file such as `run.md`.
- An agent that writes the line in each package's file, which is natural, meets one of two cases:
  - **Code first:** W1 says `pytest src/a_test.py` and W2 says `pytest src/a_test.py src/b_test.py`. SE runs only the line of W1. It ends W2 with "pass" in the trailer, and the tests of W2 never ran. Nothing says so. If the command in 6.5 covers `src/`, 7.5 sees it at the very end.
  - **Spike first (the program):** `W1.md` says "Test command: none", which is allowed. W2 with its own correct line is then refused: "no test command is written down, write the line ... in ch7/build/" (`internal/state/checkpoint.go:259-260`). The line is there, and nothing points to `W1.md`.
- `walk-ends.md` has only a light form of the second case, a single stale "none". It does not have the first case, nor that a line in a package's file hides a later one.
- Repair: name one file for the line, or refuse when two lines differ.

**2. Without the flow, SE never tells the person that a package was put off.**
- 6.7 says of the backlog "Only the person puts one there, so propose it to them" (`holds/ch6.cue:108`). The question that the person answers with yes lists streams, order, reviewers, hand-offs, green points, projection and trivial packages, but not the backlog (`holds/ch6.cue:116-119`; `internal/app/handin.go:285`).
- The gate text has a part "In the backlog", but it reads only pages with `state: backlogged` in their front matter, plus notes and points (`internal/app/backlog.go:29-37`, `internal/checks/traces.go:47-62`). The list below "Backlog" in `ch6/work-plan/` is in neither.
- At gate 7 the person reads of it only when the agent wrote its own test command and "Left out" names the package, or when every package is in the backlog (`internal/app/gatepage.go:192-213`). The criterion "merged into main, or backlogged with its reason" is met, so the opening does not show it.
- So a person can pass 6.7, gate 6 and gate 7 without SE saying once that W3 was not built. They hear it only if they open the plan, or if the reviewer happens to write it.
- Repair: add the backlog to the question of 6.7, and the items of the plan's backlog to `backlogged`.

## Medium

**3. 5.4 asks for a yes to ratings and sends the person to a folder that need not have them.**
- The person decides "the rating of each decision: impact ..., and how likely" (`holds/ch5.cue:90`). SE says "Read ch5/decision-records/" (`handin.go:277,285`).
- The ratings stand in `docs/raid.md`. The labels of 5.4 have none for them (`holds/ch5.cue:80-87`).
- The check "changed while you answered" also looks only at the folder. This is not the known point about a rating that changes after the yes.

**4. 5.1 asks for something that nobody can do honestly.**
- "Marked by" covers the agents that marked the facets "and the lines as wholes", and says that each had "not the lines" (`holds/ch5.cue:15`). The required line is "Fresh context: yes, <what it got>", for an agent that got only the box, the options and the criteria.
- Step 6 of the same text has a fresh agent mark the optimal line, the datum and the lines of 4.4 (`chapters/5-8/ch5.cue:45`). That agent must get the lines.
- An honest answer contradicts the text, and "no" tells the person at gate 5 "Not met", which is false.

**5. A card with "none" and a reason locks a spike out of 7.2.**
- 6.4 takes "None, the trial is thrown away" below "Files" and "Tests" (`internal/work/state/files.go:313-317`).
- 7.1 and 7.2 treat a package as one without code only when the card has the bare word none (`files.go:372`; `isNone`, `holds.go:1252-1254`).
- 7.1 then says "says too little below Tests", and 7.2 asks for code in `src/` and a test command. Neither says that the card is the cause.
- The repair is a change in chapter 6 after gate 6, which puts out of date what reads 6.4.

**6. The budget of the spikes is asked after it is spent.**
- "The person decides: the budget of the spikes" (`holds/ch5.cue:51`), and step 3 has the budget written before the run (`ch5.cue:99`).
- The end of 5.2 is the only place where SE asks, and it takes no record without a "Result" (`holds/ch5.cue:40`). So the yes always comes after the run. No open point says this.

**7. "The next chapter waits for it" is not true without the flow.**
- The gate says "Until then they are one ordinary issue, and the next chapter waits for it" (`process/gates/gates.cue:108`).
- Without the flow there is no issue, and `behind` looks only at whether the gate has passed (`internal/app/target.go:182-190`). SE prints the listed fixes at the gate and at the kickoff after it (`target.go:267-284`), then never again.
- The person said yes to "passed, once the listed fixes are made", and nobody checks that or tells them.

**8. 7.3 takes a package that is not merged.**
- It asks for "the commit that brings it to main" (`holds/ch7.cue:40`). SE checks only that Git here knows some commit named there (`checkpoint.go:235`), so the commit of 7.2 on the work branch passes.
- Gate 7 asks "every package of the plan is merged into main" (`ch7.cue:13`), and nothing compares the commit with main. No open point says so.

**9. The half-built code of a parked package goes in with the next one.**
- 7.4 parks W2, and the work goes on with W3. No text says what to do with what W2 left in `src/`.
- `se 7.2` for W3 commits every changed file that 7.2 owns, so all of `src/` (`checkpoint.go:44-52`). The warning about code that was only tried is for packages without code alone (`target.go:325-328`).

## Light

**10. A message with no errors cannot say none in 6.3.** "Errors" has no `none` (`holds/ch6.cue:41`), so "Errors: none" gives "says too little". "It has no errors" passes. The one simple message of a timer meets this.

**11. 5.5 does not read the requirements where they stand in for the functions.** With 4.1 left out (the timer), each requirement "sits on an element" (`holds/ch5.cue:123`). The inputs of 5.5 have no 3.2 or 3.3 (`ch5.cue:230`), so the printed inputs do not name them, and a changed requirement does not put 5.5 out of date by itself.

**12. Gate 7 can be read as letting a parked package stand as a named gap** (`ch7.cue:19`). The ends of 7.1 to 7.3 do not: once only parked packages are left they are due again (`files.go:248-249`), and the only way out is to merge them or put them into the backlog of 6.7. 7.4 does not say this.

## What holds, by reading

- The skips of 4.1, 5.2, 5.4, 6.3, 6.6 and 7.4 for the timer.
- 5.1 to 5.2 and back: it ends, and `se step done` does not ask again for a step that is still done.
- A bare spike as the first package through 7.1 to 7.3, when its card says exactly "none".
- 7.5 with a package in the backlog and its own test command.
- A changed plan in chapter 7: gate 6 stays passed.
- A gate that is sent back needs a new preparation and a new report.

## Not checked

- No step, end or test was run.
- With the flow tool: the issues, blesses and merges on GitHub were not followed, only the texts that SE writes for them.
- The method cards beside those of the gates, the glossary, the scoring in `se doc create pugh`, and `se push --into`.
- The checks behind `se check --trace` and `--all`: whether they can be at exit 0 at 6.2 I take from `walk-ends.md`.
- Chapters 1 to 3, but for what chapters 4 to 7 read from them.


