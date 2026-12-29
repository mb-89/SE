---
template: work-item
template_version: 2
kind: design
element: Process
serves: [F31.b, F61.i]
blocked_by: 
where: ["se/process/chapters/", "se/process/gates/", "se/process/cards/"]
refs: 
corrects:
inherited:
guidance: [work agent, RULES.md]
design_api: false
design_trivial: false
implementation_api: true
implementation_trivial: false
noticed: a step asks only what you want it to ask
design_model:
implementation_model:
estimate_min: 60
---
# You say which additions of agents come back

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-29 | Card |  | Written from the open points of 28 and 29 December. |

## Overview

**What this is.** Until 28 December the steps of SE had much that agents had written and your canvas does not say. It is out now. Each line below is one such thing, with the reason why an agent had it. Nothing has to come back.

**How to answer.** Name what you want back. What you do not name stays out, and this issue closes.

The three branches with full texts are `provisional/guidance-1-3` (how to do each step), `provisional/form-steps` with `provisional/forms-1-3` (13 forms), and `provisional/method-cards` (what a fresh agent stumbled over in chapter 1). They may go when this issue closes.

### For more than one step

- How to do each step of 1.1 to 3.4, line by line, with suppliers, inputs, customers and "why" (The canvas has step tables only from 4.1 on, and an agent with no table guessed). Reason: `provisional/guidance-1-3`
- 13 forms, one for each kind of output (A form shows an empty field before the end of the step does). Reason: `provisional/form-steps`, `provisional/forms-1-3`
- When nobody answers a question, the agent goes on with a proposal marked "Provisional" (A walk with no person at hand stood still). Reason: `provisional/method-cards`
- The cards spike and tracer bullet, prior art before solutions as a method, and own sentences in 22 cards (The page of the canvas is short for a reader who does not know the method). Reason: `provisional/method-cards`
- The card Elephant-goldfish at 1.8 and 1.9 (A fresh reader finds what the author reads into the text; the canvas gives the card to no step). Reason: `provisional/guidance-1-3`
- A line that only mentions an item is not counted as one ("UC1 to UC9 stand in SPEC.md" counted as a new use case). Reason: `provisional/items`

### Chapter 1

- **1.1:** Ask the person wherever you would guess. Reason: The vision is theirs
- **1.2:** What today costs: time, errors, money. Reason: It makes the need visible in 1.5
- **1.4:** Skip it for a throwaway tool. Reason: A scan can cost more than such a tool
- **1.4:** Search online, never from memory; each find with its link and the date. Reason: A model remembers old or wrong things
- **1.4:** Search also for what breaks the gap claim. Reason: Else the search only confirms it
- **1.5:** For whom each value is; take out one that is for nobody. Reason: It keeps the list short
- **1.5:** IDs V1, V2. Reason: A program finds an ID more surely than a name
- **1.6:** Each risk with a Sign and an Answer. Reason: One sees when it comes true, and what to do
- **1.6:** A tripwire for each risk with an impact of 4 or 5. Reason: One sees in time that a bad risk comes true
- **1.6, 3.4:** A shell command that checks an entry (the column "check"); the field stays possible. Reason: The retro finds by itself what came true
- **1.7:** A reason for each non-goal. Reason: It ends the same question the second time
- **1.7:** Each value has something in the scope that delivers it. Reason: A value with nothing in scope is a gap
- **1.8:** Skip it when only the person uses the result. Reason: Nobody has to be convinced
- **1.8:** A question with no answer goes back to its step, or into the register. Reason: Else it is lost
- **1.9:** One paragraph; no word that praises; a reader says it back. Reason: What cannot be said in short is not clear yet

### Chapter 2

- **2.1:** Failures in the stories too. Reason: The person meets them there first
- **2.2:** Two short tables in place of a drawing. Reason: A program can read them
- **2.2:** Take out a box that no story names. Reason: It has no user
- **2.3:** List the story steps and tick each one off. Reason: It is the check of "each story step is in a use case" by hand

### Chapter 3

- **3.1:** Skip it for a small tool with one use case. Reason: The table would have one row
- **3.2:** Each check has an example: the input, and the output one expects. Reason: It becomes a test with no further question
- **3.2:** The gaps, sent back to chapter 2. Reason: A missing use case shows here first
- **3.3:** Skip it when nothing matters beyond "it works". Reason: Small tools have few qualities
- **3.3:** Each quality has a number and a unit. Reason: A number can be tested
- **3.3:** How a person measures it on their own machine. Reason: Not every project has a reference machine
- **3.4:** If wrong: what breaks, and how one would see it. Reason: It tells which assumption to test first
- **3.4:** The cheapest try that could prove it wrong. Reason: It prepares the spikes of 5.2
- **3.4:** Skip it when nothing is taken as true unchecked. Reason: An empty list is no use

### Chapters 4 and 5

- 4.1 "who reads it" for each store: it shows a store that nobody needs.
- 5.1 "Winner: which candidate wins, and what could change that": it said the result early. The canvas has it in 5.3.
- 5.5 "what it hides" for each element: it names the one decision that the element keeps inside. The canvas has it among the drivers.
- 5.5 "Files: where its code is": a later step finds the code by it. The canvas has the files in 6.4.
- 5.6 "each element with the requirements it carries": it is short to read. The canvas forbids the direct link.

### Chapters 6 and 7

- a result for each F and Q requirement, on the real program (7.3). Reason: to see before the last gate that the program does what was asked. The canvas has it in chapter 8
- the red tests of every F requirement (6.8). Reason: one place to see that all is red. The canvas has the tests of a package in its design input
- "how it will work inside, and the traps" (7.1). Reason: a short form of a design input
- "who decides" (7.4). Reason: a short form of where the trouble goes
- "Findings: what did not fit together, and what was changed" (6.2). Reason: a short form of the findings, each fed forward or with its reason
- each call between two elements: input, output, errors (6.3). Reason: a contract that a small project can write without types of messages
- a skip with any reason (6.2, 6.3, 6.6, 7.4). Reason: short work for small projects
- the estimate in the form of a work item (`estimate_min`). Reason: the flow tool wanted a number
- "work to the end without another question", "write the outputs of several steps in one go" (the text for the agent). Reason: few questions, and speed
- the step "prose-7" before the preparation of gate 7 (chapter 7). Reason: the canvas asks for the review and names no step. It stays for now; the row CH7 has the decision
- the four notes on contracts in `guidance/interfaces` (shown in 6.3). Reason: help for the writer of a contract. They said "one contract for each interface between two elements"; the canvas has one for each message type. No step shows them now. The files are still there, for three tests use them as a sample
- the headings "Rows", "Where it runs", "Reader", "Checked", "Can fail" and the like (the outputs of chapter 6). Reason: how SE asks: each stands for a sentence of the canvas that its list of outputs does not repeat

### The gates

- The yes before each pruned item: it protects against a wrong removal.
- The headings "Pruning" and "Handover" in the preparation: the first shows that the question of F61.h was asked, the second gives a fresh reviewer a start.
- The answer `retro` for a note: it saves you a question on a note that nobody at the gate knows.
- "What is done of the backlog" in the preparation: the gate then shows what left it.
- The table of open points with IDs, criticality, needs and places: a point can be copied into an issue as it is.
- The refusal of a pass while a point has no place: no point is lost.
- The word of the reviewer as a proposal ("Verdict: ..."): it saves you gates that are not ready.
- The fixes before you see the gate: you then see the repaired chapter.
- `--as-it-is` and the question after two failed reviews: it stops an endless round of repairs.
- The yes that stands after a small review with no finding: it saves you a second yes.
- The line "In short:" of the reviewer: a fresh reader says in plain words what the chapter says.

Outcome: each line is back in its step on the word of the person, or gone for good.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes |  | The additions come back or stay out. |
| O2 | Which checks show it is done? | yes |  | F31.b: each line that comes back is marked in the process as not from the canvas, with the date of the yes. F61.i: a list in the issue names what stays out. |
| O3 | Do the run flags follow the criteria? | yes |  | The choice is the person's. The implementation needs nobody. Neither is trivial. |

Bottom line: you decide what SE asks beyond your canvas, and not an agent.
