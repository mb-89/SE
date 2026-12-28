# Chapters 6 and 7 from the canvas: the list, and how a package keeps its state

Bottom line: SE gets each field below with its words from the canvas, and what has none goes out. A package gets steps of its own, 7.1 to 7.3, made from the plan when SE reads the process. So the state of a package is that of a step: it is read from the commits, and no second store is made.

The source is `board-export/work.md` at `7ed54e215`. A number such as "work 843" is the line in that file or, in the lists of the integrator, of the present one; the words are what counts. Nothing is built yet: the shape with a quote for each field comes on `provisional/canvas-base`.

## 1. The list

"New" is not asked today. "Out" has no words on the canvas.

### 6.1 Usage in the stories

| Field | The words of the canvas | Today |
| --- | --- | --- |
| each row of each story: usage and expected result | "story by story, row by row. For each row, the usage as a user would like to use it (the command, agent tool or page action) and the expected result" | each story, not each row |
| where each block runs | "each block names where it runs: shell, session, cloud or page" | new |
| the outside interfaces | "The outside interfaces: commands, agent tools, page actions" | new |
| each design change with its reason | "each design change with its reason"; "The design changes with their reasons; new spikes" | new |
| the walk with the person | "Walk (agent with the person)" | new: see part 3 |
| skip | "Never for a change that a user sees. A change inside one element starts at 6.3." | no skip today: stays, with the words |

### 6.2 Consistency check

| Field | The words of the canvas | Today |
| --- | --- | --- |
| who read it | "a fresh reader with the export and the repository, not one session's memory" | new |
| each finding with where it went, or its reason | "The findings, each fed forward or with its reason" | "what did not fit together, and what was changed" |
| the tools at exit 0 | "The tools at exit 0" | new |
| each synergy, each conflict | "Each new synergy: is it used? Each conflict: resolve it, or name why not." | new |
| skip | "Never, once 6.1 changed something." | any reason passes: out |

### 6.3 Contracts between elements

| Field | The words of the canvas | Today |
| --- | --- | --- |
| one contract for each type of message | "One contract per message type, with its examples" | one for each call between two elements: out |
| in each: owner, version, fields, errors, examples | "owner, version, fields, errors and examples, written from the readers' side" | input, output, errors, one example |
| the ports of each element | "each element names the types it sends and reads, locally"; "The ports per element" | new |
| the wiring file | "a wiring file binds each port to a hub subject with one writer"; "and the wiring file" | new |
| the contract tests of each element | "The contract tests per element" | new |
| the report of the tool | "both sides agree; no contract runs between two elements past the hub; each outside thing has one I/O module"; "The tool report" | new |
| skip | "When a change adds no crossing flow, no store and no message type." | any reason passes: the reason must say these three |

The note `guidance/interfaces` says "one contract for each interface between two elements" and "step 6.1": both change.

### 6.4 Work packages

| Field | The words of the canvas | Today |
| --- | --- | --- |
| one sentence, one output | "each doing one thing (DEC-U26): one process sentence, one output" | one sentence |
| the files it owns | "the files it owns" | new |
| what it serves | "what it serves" | there |
| the contracts it offers and uses | "the contracts it offers and uses" | new |
| its tests, its reviewer | "its tests, its reviewer" | new |
| no estimate | "No estimate." | no step asks for one; the form of a work item does (`estimate_min`): out |
| the mark trivial | "Mark trivial: boilerplate packages that meet the person nowhere and use only fixed contracts" | new |
| the prepared card | "each card gives its worker what it needs to start at once: the inputs with their links, the references and what to look for in them, and the open points it inherits" | new |
| enabler packages and spikes | "Enablers: the modules most other packages use, the tools the iteration needs, and a spike for each assumption a design rests on, each as a package." | new |
| its element | "each package names its element, its files, what it serves and its contracts" (the gate's list) | there |

### 6.5 Package verification

| Field | The words of the canvas | Today |
| --- | --- | --- |
| for each package its sentences and contract tests | "Per package: the sentences and contract tests it must pass, on its card" | "each package with the checks it must pass" |
| the sentences that go on to 6.6 | "The sentences that span unordered packages" | new |
| the line "Test command" | none | SE needs it to run the tests: this is how SE does it, not what the process asks. It stays, and is told as SE's own need |

### 6.6 Integration tests

| Field | The words of the canvas | Today |
| --- | --- | --- |
| one test for each such sentence | "one integration test per such sentence"; "Each verification sentence that unordered packages serve and no story acceptance test covers" | "each test that needs more than one package" |
| the words it serves, the packages it needs | "each naming the words it serves and the packages it needs" | "what it shows" |
| the read by another reader | "a reader who did not write the tests"; "The change requests from the read" | new |
| where a test is judged | "a fixture, a rubric, a pass rule, and why no mechanical test can substitute" | new, only where one is judged |
| skip | "When every sentence sits with a package or a story acceptance test." | any reason passes |

### 6.7 Work plan

| Field | The words of the canvas | Today |
| --- | --- | --- |
| the streams | "The packages in streams, scheduled" | new |
| the order | "enabler packages and spikes first, then risky packages, then the longest remaining chain" | "the packages in their order, with what each waits for" |
| the green points | "The green points: the only milestones"; "each integration test at the last package it needs" | new |
| the projection | "The projection against the deadline (F58.b); the baseline of the progress map" | new: see question 4 |
| the bless of the plan | "Bless (the person, in the cockpit)." | new: see part 3 |

### 6.8 Red for the right reason

| Field | The words of the canvas | Today |
| --- | --- | --- |
| every test of this chapter, red, with its reason | "Every test written in this chapter"; "Every test red, each with its reason" | the tests of every F requirement: out. The tests of a package belong to its design input |
| each want can fail | "a test that passes before the build, or that holds if SE does nothing, tests nothing" | one red test is enough for the whole run |
| the tests mended | "The tests that failed for a wrong reason, fixed" | new |

### 7.1 Design input, for one package

| Field | The words of the canvas | Today |
| --- | --- | --- |
| the change | "the change, its tests (red), its plan" | "how it will work inside, and the traps": out |
| its tests, red | "Its tests, red" | in 6.8, for all |
| its plan | "its plan" | new |
| open points and decisions, each with a proposal | "Open points and decisions are marked, each with a proposal." | new |
| the checks before the review | "every mechanical check runs before anyone reviews" | new |
| the bless, which freezes it | "the person for what touches the product, an agent for enablers, spikes and tools. A bless freezes the input with its fingerprint." | new: see part 3 and question 1 |
| the findings that came to it | "The findings handed to it" | new |

### 7.2 Build, for one package

| Field | The words of the canvas | Today |
| --- | --- | --- |
| it starts only when ready | "A ready package: its input blessed, the spikes it rests on done" | new |
| its tests are green | "until its tests are green"; "SE runs the tests itself; the agent's claim is no evidence" | all tests of the project |
| no test and no contract changed | "It changes no test and no contract." | new |
| the result for each goal with evidence, the deviations, the checks handed on, the learnings | "the result per goal with evidence, the deviations, the checks handed to later packages, the learnings" | "its code and what changed against its design" |

### 7.3 Output and merge, for one package

| Field | The words of the canvas | Today |
| --- | --- | --- |
| the bless, or sent back with a note | "Bless the output, or send it back with a note" | new: see part 3 |
| the merge onto main, with the affected tests | "merge the package onto main, run the affected tests on the merged result, push the tested commit" | new; the rules of main that stand decide |
| each finding into a later package | "each finding goes into a later package's design input"; "The findings handed forward" | new |
| the green points reached | "At a green point, its integration test runs."; "The green points reached" | new |
| a result for each F and Q requirement on the real program | "Not here: ... the proof that SE meets its requirements (chapter 8)" | out |

### 7.4 When stuck

| Field | The words of the canvas | Today |
| --- | --- | --- |
| the name of the trouble | "a test that looks wrong; a contract that lacks something; a design input that does not say; a part of the outside world that does not answer as assumed" | "what did not work" |
| what was tried | "The package, its failure and what the worker tried" | there |
| where it goes | "a choice for the person -> a question, with the options and a recommendation; a gap in an earlier chapter -> a change request (story 3.2); a test defect -> a finding on the package, with the evidence" | "who decides" |
| the package is parked, and what waits on it | "the package and what waits on it are parked; the work goes on with the next ready package" | new: today 7.4 comes after all |
| when the run stops | "no ready package is left, at a cap (time, cost, tries), or when main cannot be made green. It never stops to wait for an answer." | new: see question 5 |
| skip | "When nothing is stuck." | any reason passes |

### The text for the agent (difference 50)

These lines of `se.md` go out, for the canvas says the opposite: "After the answer, work to the end without another question. Do not ask the person to approve the text you wrote"; "You may write the outputs of several steps in one go and end them in order". In their place: the step says where the person decides, chooses or blesses, and the agent sends that question; the work may go on behind it, marked.

## 2. How the state of a package is kept

**A package is an item of 6.4** (W1, W2 ...), and the plan of 6.7 gives the order and what each waits for.

**The way.** The process says once that 7.1, 7.2 and 7.3 are done "for each package". When SE reads the process it makes three steps for each package of the plan: `7.1.W3`, `7.2.W3`, `7.3.W3`. From there on they are steps like all others.

| Matter | How |
| --- | --- |
| Where a package writes | `ch7/W3/design-input.md`, `ch7/W3/output.md`, and the files that its card in 6.4 names. A file of another package is a finding |
| The state | the state of its three steps, read from the commits as today: the line `SE-Step: 7.1.W3` with the hash of what it read and wrote. Nothing new is stored, and it works after a clone |
| What 7.1.W3 reads | its card, the contracts that it offers and uses, its sentences of 6.5, and the output of each package that it waits for |
| The next step | the first package of the plan that is ready: all that it waits for is merged. It goes to its end before the next one's design input starts, so that one is written "as late as possible". With more workers the second front takes the next ready one |
| A finding for a later package | a line in the output, "for W7: ...". It is an input of 7.1.W7. Was that written already, then it is out of date by itself, and the next run of `se state` says so |
| The bless of the input, and of the output | the same question with a number as at a gate. The commit has `SE-Blessed` with the step, so the bless counts for exactly this text: another text needs another yes |
| Not blessed yet | the work goes on behind it, marked "on a provisional input", as behind a gate |
| Merged | the commit of 7.3.W3 is on the branch that work lands in. `se push --into` does the merge by the rules that stand: only an open error or critical finding stops it, and it says "provisional" while the bless is missing |
| Parked | a line in `ch7/W3/parked.md` with the question, the change request or the finding. The next step then leaves out W3 and each package that waits for it. When the answer stands there, it is back in |
| Backlogged with its reason | as for a requirement today: `state: backlogged` and `reason:` |
| The chapter is done | each package of the plan is merged, or backlogged with its reason. That is the first line of the gate's list, and SE can then check it by itself |

**In a project with the flow a card is the package.** 6.4 says "publish the packages when the cut is done": each package gets the number of its card. SE proposes no step there, as today; the flow gives the work out, asks for both blesses and merges. SE reads from the merge what it needs: the commit names the card (`SE-Issue`) and the bless (`SE-Blessed`). So "merged" and "blessed" come from Git in both cases, and SE asks GitHub nothing. What is parked or under way in the flow, the flow tells.

**Why not another way.** One file with the state of all packages is a second truth beside the commits, and two workers would write it at the same time. A step for each package, written by hand into the process, does not follow when the plan changes.

**What it touches, largest first:** the reading of the process (three steps for each package), the next step (ready, parked), the end of a step (what a package may write; its own tests), the bless inside a step, the gate's list, the pages that show the steps. The old steps 7.1 to 7.3 of a project that is under way: their commits name no package; they count for no package, and SE says so once.

**In which order I build it:** the fields of chapter 6; then the three steps for each package with the next step; then parked; then the blesses; then the text for the agent.

## 3. The person inside a step

All places of chapters 6 and 7 where the canvas names them:

| Step | The words |
| --- | --- |
| 6.1 | "Walk (agent with the person)"; "The person" as a supplier |
| 6.7 | "Bless (the person, in the cockpit)."; "The person: the deadline (`plan.deadline`)" |
| 7.1 | "Bless on the work item page: the person for what touches the product" |
| 7.3 | "Bless the output, or send it back with a note, on the work item page." |
| 7.4 | "a choice for the person -> a question, with the options and a recommendation"; the answer unparks the package |

**The mechanism** is the question with a number that a gate has; I make it usable for a step and build no second one. The branch `provisional/2985-shown`, whose five choices I shall use, is not on GitHub under this name: I need its name or its commit.

## 4. Where the canvas is silent, or can be read in two ways

SE shows each as "open, the person decides". The number is for the talk about it.

1. **Who blesses the output of an enabler, a spike or a tool?** 7.1 says for the input "an agent for enablers, spikes and tools". 7.3 only says "Bless the output". F64 says that no agent blesses.
2. **A trivial package:** 6.4 says that it goes "from the plan to the merge under the plan bless, with no review of their own". 7.1 and 7.3 say nothing of it. Do its 7.1 and 7.3 ask for nothing at all?
3. **The hub in 6.3:** "no contract runs between two elements past the hub", "binds each port to a hub subject". Is that SE's own build, or a rule for every project? A small program has no hub.
4. **The projection in 6.7:** from what, when there is no estimate? F58.b says from measured times, and the first plan has none.
5. **The caps in 7.4** ("time, cost, tries"): no number stands there.
6. **6.1 and 6.3:** "A change inside one element starts at 6.3", and 6.3 may be left out when no flow, store or message type is added. Where does such a change start then?
7. **6.2 names 6.4 as a customer, and 6.4 does not name 6.2.** Does 6.4 read the findings?
8. **The number of workers in 6.7** is an input; in a project of one agent nobody says it. Is it 1?
9. **"Every test written in this chapter" in 6.8:** the tests of 6.1 and 6.6, and also the contract tests of 6.3 that a tool makes?
10. **The prose review** (F32, "at the end of the implementation step") stands on no list of the steps of chapter 7. Where does it belong, and which outputs does it read?

## 5. What an agent added and goes out

For `prelim/not-on-the-canvas.md`, each with its line of reason when it goes: the result for each F and Q requirement in 7.3; the red tests of every F requirement in 6.8; "the traps" in 7.1; "who decides" in 7.4; the skips of 6.2, 6.3, 6.6 and 7.4 with any reason; the estimate in the form of a work item; the step "prose-7" (open until question 10 has its answer).
