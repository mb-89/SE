# Chapter 5 method and the gate review method (exported from the board, 7 Dec 2026)

Steps after quack v3's gate M5 "architecture" (`rigor_matrix/rows/M5_*`), with merges and two moves. Accepted by the person, 7 Dec. An outlined step is optional.
- 5.1 Pugh matrix: mark every option per facet against what exists today, pick the best per facet that fits, and check the result as a whole against the lines. Fresh agents score, without the composer's reasoning. Only conflicts need a judgment. Feasibility is no criterion. The matrix proposes a winner and shows how few changes flip it.
- 5.2 Spikes (optional): an experiment for each guessed mark that can flip the winner, and for each feasibility doubt of a candidate that can win; then back to the matrix. Skipped when the choice holds and nothing that can win is in doubt.
- 5.3 Synergies: search the box for options that do more together than apart, and for combinations that show something chapters 3 and 4 missed (flagged as findings); then the winner is declared, here and not before.
- 5.4 Decision records: one per architectural decision, in the RAID register, with its rejected options and the requirement that forced it.
- 5.5 Element structure: the winner becomes elements. A tool seeds one element per option of the winner and proposes clusters; the agent merges or splits, each move with its driver. The allocation (functions to elements), the element DSM and the interfaces follow.
- 5.6 Allocation and fit: every requirement reaches the structure, through its functions or named on the element or interface that answers it. A number budget is split over the elements on its path. A fresh agent walks the quality scenarios: addressed, at risk (a RAID risk) or unaddressed (a RAID issue). A failure sends the work back to 5.5, 5.1 or 4.4.

**Goals** (draft)
- A choice anyone can check: change a weight or a mark and see whether the winner holds.
- Better than today, or keep today: the datum is what exists now.
- Close calls rest on evidence, not on guesses.
- Every requirement has a home in the structure, and each decision is recorded once.

**Passes when** (draft)
- every step above has its outputs
- each guessed mark that can flip the winner, and each feasibility doubt of a candidate that can win, was spiked, or the skip has a reason
- the matrix computes the winner against what exists today
- the optimal line was picked per facet, each conflict judged, and the combination search was done, each combination with its result
- each architectural decision has a record with its rejected options and its requirement
- each function sits on an element, each flow between elements has an interface, and each split or merge names its driver
- every requirement reaches the structure, none left; each number budget adds up
- each quality scenario has a verdict from a fresh agent; each one at risk is a RAID risk, each one unaddressed a RAID issue

## 5.1 Pugh matrix
**Suppliers**
- 4.2: criteria and weights
- 4.4 and Gate 4: the candidate set, the baseline line
- 4.3: prior art, for the marks
- A fresh scoring agent
- The person: bless and changes

**Inputs**
- Candidates with their cards and feasibility doubts
- Criteria with weights, fixed in 4.2
- What exists today: the datum
- Measured values, where they exist

**Process**
1. Write the decision note (SE decision skill): current situation, the problem, what others do, then the matrix.
2. Datum: what exists today, facet by facet: the baseline line's option in each facet of the box. Where nothing exists: the strongest rival.
3. Facet matrices: a fresh agent per module marks every option of each facet against the datum's option, only on the criteria that facet touches (the rest stay 0), each mark with its reason. It gets the box, the option descriptions and the criteria, not the lines, the composer's reasoning or the person's preferences. A measured value gives its mark by ratio.
4. Pick per facet: the engine scores each option (weight times mark) and takes the best of each facet. Where the box excludes a pair or a condition is not met, it takes the combination that fits and loses least. The result is the optimal line, with its close facets (a lead no larger than the smallest weight) and ties.
5. Conflicts and close facets are the only judgments left: each is named with its options and brought to the person.
6. Check what adding up misses: a line-level matrix of the optimal line, the datum and the lines of 4.4, marked as wholes by a fresh agent. The engine computes totals, vetoes, the Pareto front, weak spots and sensitivity. If the optimal line does not lead, an interaction between options hides there: find it and correct the facet marks.
7. Feasibility is no criterion: a candidate shown infeasible is vetoed, with the reason. A veto looks ahead: where an option of another line fits in the box and removes the cause, the candidate is not vetoed. A format that a chosen outside tool forces comes with the tool (C10) and vetoes nothing. A candidate that can win and is in doubt goes to 5.2.
8. Answer the nine checklist items. Note each criterion on which no option differs.
9. A close call that rests on a guessed mark goes to 5.2, then back here.
10. The person blesses, or prefers another option. Then the engine names the weight changes that option needs: small changes support the preference; strange ones say it is wrong.

**Outputs**
- Facet matrices: every option of every facet marked against the datum's option, with reasons
- The optimal line: the best option per facet that fits, with its close facets, ties and conflicts
- Decision note: the line-level matrix, verdict, sensitivity, weak spots, checklist answers
- Each losing option with its reason
- Close calls and feasibility doubts for 5.2

**Customers**
- 5.2 Spikes: the close calls and feasibility doubts
- 5.3 Synergies: the optimal line, its close facets and the unused options
- 5.4 Decision records: the note is the record
- Gate 5 and the person

**Enablers**
- SE decision skill: note form, checklist, rules dec-001 to dec-010
- obs `pugh` fence and engine: marks, gates, vetoes, sensitivity, weak spots. Seeded: the same note gives the same verdict
- The facet engine (`ch5/i2/facets.py`): best option per facet, fit check, close facets
- Fresh scoring agents, one per module, in parallel
- The person, to bless

**Why the step pays**
Marking per facet picks the best of everything, so no option loses for the line it was drawn in; only conflicts need a judgment. The line-level matrix shows how far the winner leads and how easily it flips. Without it, the winner is the composer's favourite. Marks with reasons name why each loser lost, so nobody proposes it again.

**Skip rule**
No skip. With one candidate, the matrix is that candidate against what exists today: keep or change.

## 5.2 Spikes (optional)
**Suppliers**
- 5.1: the sensitivity report, the marks with their reasons, the feasibility doubts
- 4.4: what each candidate leans on
- RAID register: open assumptions
- The person: the budget, and the value calls

**Inputs**
- The close call: the choice depends on the weights, or two candidates are too close to tell apart
- The marks behind it, with their reasons: guessed or measured
- Feasibility doubts of the candidates that can win
- The budget: the tokens a spike may cost

**Process**
1. Sort. A weight is a value: that call goes to the person, no spike. A guessed mark, or a doubt that a candidate can be built, is a claim about a fact: it can be tested.
2. Spike only what can change the decision, cheapest first: the marks whose change by one step flips the winner (a tool lists them), and the feasibility doubts of candidates that can win.
3. Before the run, write the experiment: the claim (a mark, or "this can be built and does X"), the prediction, the result that refutes it, the budget.
4. Build the cheapest run that could refute the claim. The code is thrown away after.
5. Record the result: survived, refuted, or no answer within the budget.
6. Back to 5.1: a mark becomes a measured value or cites the spike; a refuted feasibility vetoes the candidate. The engine decides again. Still close, with nothing cheap left to test: the person decides, with a tripwire (dec-007).

**Outputs**
- One record per spike: claim, prediction, refutation, budget, result, the mark or veto it changed
- Changed marks and vetoes in the 5.1 matrix
- RAID assumptions confirmed or refuted
- What the spike taught about the technology

**Customers**
- 5.1 Pugh matrix: the changed marks and vetoes
- 5.4 Decision records: the evidence for a close choice
- RAID register
- Chapter 6 Design: what the spike taught, not its code

**Enablers**
- Method card: Experiment (Methods page)
- Spike and tracer bullet (quack v3 has a card)
- The engine's sensitivity report; a tool for the marks that flip the winner
- Workers: as many in parallel as allowed
- The person, for the value calls

**Why the step pays**
A guessed mark that decides the winner, or a winner nobody knows can be built, is the weakest point of the choice. A spike turns it into evidence for a small, fixed cost, before the winner is declared. Only what can change the decision is spiked.

**Skip rule**
Skip when the choice holds and no candidate that can win is in doubt, or when the close call rests only on weights. Record why.

## 5.3 Synergies (combination search, then the winner)
**Suppliers**
- 5.1: the optimal line, its close facets, the facet marks with reasons
- 5.2: what the spikes found
- 4.4: the box, its exclusions, the unused options
- The person

**Inputs**
- The optimal line through the box
- The close facets and the unused options
- Exclusions and conditions: what fits
- What we learned since 4.4

**Process**
1. Search the box for combinations: options from different facets that do more together than apart (one mechanism serving two facets, one option making another free, two options that remove a seam between them). This is the box's creative purpose.
2. Each combination found is a finding. One that would change the optimal line is marked as one more column by a fresh agent, and the engine decides again; one in doubt is spiked (5.2) before it can win.
3. A combination that shows a function, requirement or use we did not think of in chapters 3 and 4 is flagged to the person as a finding and recorded in the RAID register.
4. Declare the winner, here and not before.
One search, not a loop. Each combination tried is recorded, with why it was kept, dropped or flagged.

**Outputs**
- The declared winner: its line through the box
- Combinations found, each kept, dropped or flagged, with its reason
- Findings for chapters 3 and 4

**Customers**
- 5.4 Decision records: the winner and the dropped combinations
- 5.5 Element structure: the winner's line
- Chapters 3 and 4, through the RAID register: the flagged findings
- Gate 5 and the person

**Enablers**
- The facet engine and the fit check of 4.4
- A fresh scoring agent
- Prior art: combine and improve (Ulrich & Eppinger); morphological analysis as a creativity method (Zwicky); better combinations from the first variants (Pahl & Beitz)

**Why the step pays**
The box exists to find combinations nobody drew. Per-facet picking finds the best parts; only a look across facets finds parts that are better together, and ideas the requirements missed.

**Skip rule**
No skip: the search is cheap and its findings feed the next iteration.

## 5.4 Decision records
**Suppliers**
- 5.3: the declared winner, its line through the box, the combinations tried
- 5.1: the decision note, marks with reasons
- 4.4: the box, the other options of each row, the exclusions
- 4.3: the sources of the options
- 5.2: the spike records
- The person

**Inputs**
- The winner's line: one chosen option per row
- The other options of each row, with their marks or exclusion reasons
- The requirement or criterion behind each choice
- The evidence: spikes, prior art

**Process**
1. One record per row of the winner's line that had more than one option: each is an architectural decision. Fixed blocks need no record.
2. A tool fills each record from the box and the matrix: the choice in one line, the rejected options with their reasons, the requirement or criterion that forced it, the evidence.
3. The agent adds what the tool cannot know: the consequences (what the choice binds from now on) and, where the chosen option has a published ancestor, the back-check: what the original does better, what cost it paid that we have not, what it learned.
4. Rate each record as a RAID entry: impact if it proves wrong, and how likely that is. A high one gets a tripwire and a fallback (dec-007).

**Outputs**
- Decision entries in the RAID register: choice, rejected options, source requirement, evidence, consequences, back-check, probability and impact, tripwire

**Customers**
- 5.5 Element structure: the decisions each element hides
- 5.6 Allocation and fit: what binds
- Chapter 6 Design: the constraints
- Later iterations: why not X, without arguing the selection again
- RAID review, Gate 5 and the person

**Enablers**
- RAID register: the decision type and its scales
- A tool that drafts the records from the box and the matrix
- SE decision skill: the record; quack v3 record-adrs: the back-check
- The person, for the ratings

**Why the step pays**
The Pugh note decides whole candidates. Later work changes one part at a time. A record per decision says what that part was chosen for and what it binds, so a changed requirement finds the decisions it touches. Without it, the next change argues the whole selection again.

**Skip**
When no row of the winner's line had more than one option.

## 5.5 Element structure
**Suppliers**
- 5.3: the winner's line through the box, one option per cluster
- 4.1: functions, typed flows, clusters, function DSM
- 5.4: the decision records
- What exists today: its elements, its code, its git history
- The person

**Inputs**
- The winner's options, one per cluster
- The function DSM and the clusters
- The decisions, with what each one touches
- Where code exists: imports between files, changes per file, tests per file

**Process**
1. Seed (tool): one element per option of the winner's line. Existing elements join as they are. The allocation, functions to elements (a DMM), follows from the clusters.
2. Compute (tool): the decision DSM: the decisions of 5.4 and the design rules (the hub, the message types, outside formats and services); x depends on y when a change to y may force a change to x, and on a shared record, never on its producer. A fresh agent checks it. Also the element DSM of flows (interface load) and, where code exists, a co-change DSM.
3. Propose (tool): candidate groupings: flow clusters, the person's axes, and the agent's variants. What the person placed by hand stays.
4. Score (tool), per candidate (Methods: Scoring a structure): M-score, evenness of element sizes outside the infrastructure layer, their signal (square root of the product), propagation cost, every cycle between elements; fan-in per infrastructure element (used by fewer than two is a bad sign); functions repeated across elements (a missing infrastructure element); per element: the types crossing its edge, and whether each side runs without the other; size against one agent's budget.
5. Choose (agent, then the person): among the candidates where neither score rises without the other falling, by drivers. Each move names its driver; a move that trades one number for another goes to the person.
6. Black box per element: what it does, its crossing flows (the interfaces), make, reuse, buy or integrate, and its drivers.

**Outputs**
- Elements with their black boxes
- The allocation (DMM) and the element DSM, derived
- The interfaces: each element pair that a flow crosses
- The numbers per element, with each move and its driver

**Customers**
- 5.6 Allocation and fit: the structure to judge
- Chapter 6 Design: one design per element
- Chapter 7 Tests: each element tested alone
- Chapter 8: parallel work, one element per agent
- Gate 5

**Enablers**
- Drivers (no split without one): tested alone, change rate, hides one decision (Parnas), exchangeable, fits one agent
- Heuristics: deep elements (Ousterhout), low external complexity (Maier & Rechtin), no loops, depend on the slower element (Martin); the four axes that change on their own: actors (agent or person), process, work, infrastructure
- Tools: decision DSM scoring (`ch5/i2/elements/dl55.py`); flow clustering to propose groups; quack's trace view
- Method cards: Scoring a structure, DSM and DMM, Function structure, Clustering a structure, Trace view
- A fresh agent, for the dependencies

**Why the step pays**
A structure picked by taste is argued again at every change. Here most of it is derived from the box, the flows and the decisions, and each judgment names its driver. A change to one decision then touches one element, and one agent can build and test each element.

**Skip**
Never in a new architecture. In a small change, new functions go into the existing elements. Wanting a new element means the architecture moves.

## 5.6 Allocation and fit
**Suppliers**
- 5.5: elements, allocation, element DSM, interfaces, the numbers per element
- 5.4: the decision records
- Chapter 3: the requirements, each quality with its scenario and measure
- The RAID register
- The person

**Inputs**
- The structure from 5.5
- All requirements: functions, qualities, constraints
- The quality scenarios, each with a measure and the damage if it fails
- The decisions

**Process**
1. Trace (tool): a functional requirement reaches the structure through its functions. The tool counts what is reached and what is not.
2. Allocate (agent): a requirement that no function carries (a quality, a constraint, a requirement on an interface) is named on the element or interface that answers it. The tool counts again: every requirement reached, by one path or the other, none left.
3. Budgets (tool): a quality with a number (time, tokens, cost, size) is split over the elements on its path. The parts must add up to the requirement.
4. Walk (fresh agent): each quality scenario, the worst damage first. Addressed: the path is the evidence; name the decision where one carries it. At risk: name the hinge and the tradeoff; a RAID risk. Unaddressed: a RAID issue.
5. The numbers from 5.5 stand beside the walk. Target: no loops, no untyped crossing flow, no decision shared by two elements.
6. Flag each scenario whose measure a test can check: a fitness test for chapter 7.
7. A failure sends the work back: to 5.5 when another structure meets it, to 5.1 without the candidate, to 4.4 when no candidate is left, to chapter 3 when the requirement is wrong.

**Outputs**
- The trace: every requirement reached, the direct allocations listed
- Budgets per element
- The walk: each scenario with its verdict and its carrying decision
- RAID risks and issues
- Fitness test candidates

**Customers**
- Gate 5
- Chapter 6 Design: the qualities and budgets each element must meet
- Chapter 7 Tests: the fitness tests
- Chapter 9 V&V: the trace
- RAID review and the person

**Enablers**
- ATAM (Kazman et al. 2000), light: scenarios, sensitivity and tradeoff points, risks; quack v3 evaluate-architecture
- Quack v3 decompose-structure: the two trace paths
- Budgets: technical performance measures (NASA SE handbook)
- Tools: trace count; the trace view's V shows how much of each level reaches the next
- A fresh agent for the walk

**Why the step pays**
4.4 and 5.1 judged options and whole candidates against the criteria. No one has yet checked every requirement against the structure. Here most of that is counted by a tool; only the qualities are judged, by an agent who did not build the structure, before chapter 6 builds on it.

**Skip**
Never in a new architecture. In a small change: only the new requirements, and the qualities whose path changed.

## Gate review method (Methods page)

Gate review: increasing scrutiny

**1 Form**
Is it brief, and does it say each thing once? Can a newcomer follow it (elephant-goldfish, left)?
Fill: each finding, with where. A failed form stops the review.

**2 Verify: built it right**
First: are the open points of the last review closed? Then: does every step have its outputs, and do they meet the gate's pass criteria?
Fill: one line per criterion, with its verdict.

**3 Validate: built the right thing**
Does the work answer this chapter's question, against the vision and a live prior art scan?
Fill: what is missing, wrong or out of scope; assumptions to log.

**4 Goals and traces**
Does the work serve the goals written at the kickoff, the value propositions and the earlier chapters? A step's own claim that it is complete counts for nothing. A value proposition is met only by a step that delivers it, cited by its place (story 7, step 3); a mention does not count.
Fill: one row per value proposition or goal: met by which step; cross-cutting; or not met, which fails the gate.

**5 Red team**
Attack the work: where does it break, what was overlooked?
Fill: one finding per line, and the kill criterion.

**6 Steelman the opposite**
Make the strongest case for the opposite choice, such as not building this at all.
Fill: the case, in its best form.

**7 Answer every finding**
Each finding from 5 and 6 is fixed, carried as an open point (with where), or rejected with a reason. Trivial, obvious fixes are made and listed, not brought to the person.

**8 Verdict, by the person**
Pass; pass once the blocking points are closed, with no second review; or fail, only when the work is broken at its core, which brings a second round. Each point is rated: impact and difficulty; blocking is impact H, or M with difficulty H. A blocking point stops the pass until it is closed. An open point is carried, with where, and does not stop the pass. Agents always find something, so most findings are open points.

From quack v3's review rounds (`meth-review-rounds.md`), with form first and the steelman added. Rounds 2 to 6 run as a goldfish: a fresh session that gets the work and this method, never the author's context, because the author reads in what they meant. Round 1 has its own goldfish check. A first pass reviews everything. A later iteration reviews only what changed since the last passed gate, and what that change touches. Until tracing is mechanical, round 4 checks traces by hand.
