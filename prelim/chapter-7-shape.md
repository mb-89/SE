# Chapter 7 on paper: one package after the other

**In one sentence:** each package of the plan gets its own three steps, 7.1 to 7.3, and SE reads its state from the commits, as for every other step. Nothing of this is built. It is for you to see first.

The words in quotes are from your canvas (`board-export/work.md` at `7ed54e215`, 21 December). All else is how SE would do it, by an agent, **provisional**.

## What a package is

6.4 makes it: "one process sentence, one output, the files it owns, what it serves, the contracts it offers and uses, its tests, its reviewer". Its name is W1, W2 and so on. 6.7 gives the order and what each package waits for.

## Its state, and where that stands

SE reads the plan and makes three steps for each package, such as `7.1.W3`, `7.2.W3` and `7.3.W3`.

| State | How SE knows |
| --- | --- |
| waits | a package that it needs is not merged, or a spike that it rests on is not done |
| ready | all that it needs is merged |
| input written | `ch7/W3/design-input.md` has "the change, its tests (red), its plan", and the commit says `SE-Step: 7.1.W3` |
| input blessed | the commit with your yes, for exactly this text ("A bless freezes the input with its fingerprint") |
| built | "its tests are green", in SE's own run, and `ch7/W3/output.md` has "the result per goal with evidence, the deviations, the checks handed to later packages, the learnings" |
| output blessed | your yes to that text, or your note that sends it back |
| merged | its commit is on main |
| parked | `ch7/W3/parked.md` has a question, a change request or a finding with no answer yet |
| backlogged | "backlogged with its reason", as with a requirement today |

- **No second store.** The state is in the commits and the files, so it is the same after a clone and for two workers.
- **Without the flow** the files above are all there is.
- **With the flow a card is the package.** The flow gives it out, asks you for both blesses and merges. The merge names the card and your bless, so SE reads "merged" and "blessed" from Git in both cases. SE does not ask GitHub. What is under way or parked there, the flow says.

## What `se next` says

The canvas: write the design input "as late as possible", and "nothing is detailed further ahead than needed". So:

1. A package that is begun goes to its end first.
2. Else the first ready package of the plan: "enabler packages and spikes first, then risky packages, then the longest remaining chain".
3. When several are ready, the answer names the first and says how many more there are: "next: 7.1 Design input of W4; ready too: W6, W9". A second worker takes W6.
4. When a package waits only for your bless, the work goes on behind it, and the answer marks what stands on it.
5. When none is ready, the answer says what each one waits for, and what you decide. "The run stops when no ready package is left."

## How a find goes into a later package

"Each finding goes into a later package's design input." The output of W3 has a line such as "for W7: the reader needs an empty list". `7.1.W7` reads it, and does not end before its text answers it. Was that input written already, then SE shows it as out of date. Your bless of the old text does not count for the new one. A find that names no package stops the end of 7.3; it can also go "to nobody", with a reason.

## What 7.4 parks

"The package and what waits on it are parked; the work goes on with the next ready package." 7.4 is no step at the end. It is a way out of 7.2 and 7.3 for one package at any time. The file says what it is ("a test that looks wrong; a contract that lacks something; a design input that does not say; a part of the outside world that does not answer as assumed"), what was tried, and where it goes: "a question, with the options and a recommendation", "a change request" or "a finding on the package". Your answer, or the change, brings it back. "It never stops to wait for an answer."

## When gate 7 opens

7.5 is next when each package of the plan is merged or backlogged. SE checks the lines of your list that it can: packages, green points, tests on main, open errors, and "no test or contract changed ... (tool: diff against the gate 6 tag)". A parked package does not keep the gate closed for ever: "every parked item and question is answered by the person, or carried to chapter 8 as a named gap". The proof of each requirement goes out of 7.3: it is "Not here ... (chapter 8)".

## A project in the middle of today's chapter 7

| Where it is | What happens |
| --- | --- |
| before 7.1 | nothing to do |
| 7.1, 7.2 or 7.3 done once for all packages | the commits name no package, so they count for none. The files stay. SE says it once, and offers to take each package's part of the old text into its folder |
| a package whose code is there and whose tests pass | its output is written and shown to you; it is not built again |
| gate 7 passed | it stays passed; a later change walks the new way |

**Provisional:** an old project finishes chapter 7 in the new way. The other answer: it finishes in the old one, and only new projects get this.

## What the canvas leaves open

SE shows each as "open, the person decides".

1. Who blesses the **output** of an enabler, a spike or a tool? For the input the canvas says "an agent". For the output it says only "Bless the output". Another line (F64) says that no agent blesses.
2. Does a **trivial** package ask you for nothing? 6.4 says "from the plan to the merge under the plan bless, with no review of their own". 7.1 and 7.3 do not name it.
3. The **caps** at which a run stops, "time, cost, tries": which numbers?
4. The merge comes after the bless in 7.3. Your word of 28 December: work may be on main before it, and the commit says "provisional". Does this hold for the packages of chapter 7 too?
5. The **prose review** stands on no list of the steps of chapter 7. Where does it go, and what does it read?

## My time

This is the time of an agent, not of a person: two to four hours. The larger part is waiting for tests, for one wide run takes 30 to 60 minutes here, and it needs two or three. The least sure part is the pages: they show a fixed list of steps today, and I have not read their code yet.
