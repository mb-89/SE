# Chapter 7 on paper: one package after the other

**In one sentence:** each package of the plan gets its own three steps, 7.1 to 7.3, and SE reads its state from the commits, as for every other step.

How SE keeps the state is SE's to make, **provisional**. What a step asks is the canvas's: those words are in quotes, from `board-export/work.md` at `7ed54e215`. The dispatcher said yes to this shape on 28 December, with nine points that are in it now.

## What a package is

6.4 makes it: "one process sentence, one output, the files it owns, what it serves, the contracts it offers and uses, its tests, its reviewer". Its name is W1, W2 and so on. 6.7 gives the order and what each package waits for.

## Its state, and where that stands

SE reads the plan and makes three steps for each package, such as `7.1.W3`, `7.2.W3` and `7.3.W3`.

| State | How SE knows |
| --- | --- |
| waits | a package that it needs is not merged |
| next for the design front | all that it needs is merged, and its design input is not written |
| design input written | "the change, its tests (red), its plan", and the open points "each with a proposal"; the commit says `SE-Step: 7.1.W3` |
| ready | "its input blessed, the spikes it rests on done". The word means only this, as on the canvas |
| built | "until its tests are green. It changes no test and no contract."; SE ran the tests itself; the output has "the result per goal with evidence, the deviations, the checks handed to later packages, the learnings" |
| output blessed, or sent back | "Bless the output, or send it back with a note" |
| merged | its commit is on main |
| parked | it has a question, a change request or a finding with no answer yet |
| backlogged | "every package of the plan is merged into main, or backlogged with its reason" |

- **No second store.** The state is in the commits and the files, so it is the same after a clone and for two workers.
- **Without the flow** the files are all there is: `ch7/W3/design-input.md`, `ch7/W3/output.md`, `ch7/W3/stuck.md`.
- **With the flow a card is the package.** The flow gives it out, asks for both blesses and merges. The merge names the card and the bless, so SE reads "merged" and "blessed" from Git in both cases, and asks GitHub nothing.

## Two fronts, and what `se next` says

"The design front writes the next package's design input and its tests, as late as possible"; "the build front makes the package's tests green and writes its output".

- **The design front** gets the next package of the plan whose needs are merged. "Nothing is detailed further ahead than needed."
- **The build front** gets the first ready package, in the order of the plan: "enabler packages and spikes first, then risky packages, then the longest remaining chain".
- `se next` names one line for each front, and says which packages are ready too. An agent alone takes the build line when there is one, else the design line. **This order for an agent alone has no words on the canvas: question 6.**
- "A worker takes a ready package, **within the worker cap**." The cap is a setting; SE names no more packages under way than it allows.
- **7.2 takes a package only with its input blessed.** While the bless is missing the design front goes on with the next package. Nothing is built behind a missing bless of an input.

## The merge

"Merge the package onto main, run the affected tests on the merged result, push the tested commit." `se push --into` does this today, and the rules of main that stand decide. "At a green point, its integration test runs": when the package is the last one that an integration test needs, 7.3 runs that test, and the output names "the green points reached".

## How a find goes into a later package

"Each finding goes into a later package's design input." The output of W3 has a line such as "for W7: the reader needs an empty list". `7.1.W7` reads it. Was that input written already, then it is **out of date, and this is the same thing as for each step today**: what the step read has another hash than at its commit. The bless of the old text does not count for a new one.

## What 7.4 parks

It is a way out of 7.2 and 7.3 for one package, at any time. It has the name ("a test that looks wrong; a contract that lacks something; a design input that does not say; a part of the outside world that does not answer as assumed"), what the worker tried, and where it goes: "a choice for the person -> a question, with the options and a recommendation; a gap in an earlier chapter -> a change request; a test defect -> a finding on the package, with the evidence".

"The package and what waits on it are parked; the work goes on with the next ready package."

**The run stops at three places:** "when no ready package is left, at a cap (time, cost, tries), or when main cannot be made green. It never stops to wait for an answer." All three are in; only the numbers of the caps are open.

## When gate 7 opens

7.5 is next when each package of the plan is merged or backlogged with its reason. Of "Passes when" SE checks what a tool can check: the packages, "each spike held or failed; a failed one is a change request", the green points, the tests on main, the open errors, and "no test or contract changed during the work except through a change request". "Every parked item and question is answered by the person, or carried to chapter 8 as a named gap", so a parked package does not close the gate for ever. The proof of each requirement goes out of 7.3: "Not here: ... (chapter 8)".

## A project in the middle of today's chapter 7

**A proposal, with no words on the canvas: question 7.** The commits of today's 7.1 to 7.3 name no package, so they count for none. The files stay. SE says it once. A gate 7 that was passed stays passed.

## Time

The time of an agent: two to four hours, the larger part waiting for tests.
