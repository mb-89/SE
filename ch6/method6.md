# Chapter 6 method and the gate review method (exported from the board, 8 Dec 2026)

Steps after ISO/IEC/IEEE 15288 design definition (6.4.5), Pahl & Beitz embodiment design and IEEE 1016 design descriptions; quack v3 has no design gate. Sources: `ch6/sources.md`. Draft, 8 Dec. The chapter is a loop over all elements: short for each element, broad over the system.
- 6.1 Interfaces: all at once, before the element designs, so that each interface is designed once. Each flow that crosses an element edge (data, signal, energy, material, force, command), outside actors included, gets one contract with one owner, written from the user's side. Each shared store gets one owner. A tool checks that both sides agree.
- 6.2 Element design: one element at a time, just enough. Every element: what it owns, its constraints, what it does not do. An element with a decision that is expensive to change after the build (a hard algorithm, a control loop, state and recovery) also gets its principle of operation, its behaviour, the alternatives considered and design evidence: one or two cheap iterations in a cheaper medium (a calculation, a simulation, a model, pseudocode) until it meets its requirements and budgets. Chapter 8 then builds it in the target medium and does not design it again.
- Each design is one HTML page. A query puts what exists already next to the design. Collecting is not a step.
- Not here: the case per element (part of 5.5); a new prior-art search; spikes; a check by a fresh agent. When the implementer cannot work from a design, that is recorded as a failure of the design.

**Goals** (draft)
- The implementer works on one side of an interface: one design, the contracts it uses and the tests, not the whole system. Where this is reasonably possible, the borders are clean at the end of the designs.
- Each interface is designed from the user's side, before anyone knows the inside.
- The hard design work is done here, in a cheap medium. Chapter 8 builds; it does not design.
- Just enough: the depth of a design follows the cost of changing its decisions after the build.

**Passes when** (draft)
- every step above has its inputs and its outputs
- each flow that crosses an element edge, and each shared store, has one contract and one owner; both sides agree (tool)
- each element has a design: what it owns, its constraints, what it does not do
- each element with a decision that is expensive to change also has its principle of operation, behaviour, alternatives and design evidence
- each allocated requirement is in a design, and the budgets add up (tools)
- the trace check (`se/internal/checks/trace`) shows no gaps

## 6.1 Interfaces
**Suppliers**
- 5.5: the elements with their black boxes and cases, the interfaces (each element pair that a flow crosses), the element DSM
- 4.1: the typed flows, the outside actors
- 5.4: the decision records
- 4.3: the sources of the parts that are bought or reused (the interfaces they fix)
- The person

**Inputs**
- Each flow that crosses an element edge, outside actors included, with its type (data, signal, energy, material, force, command) and its two ends
- The shared stores and the elements that use them
- The interfaces that a bought or reused part or a standard fixes (a protocol, a file format, a connector)
- The decisions that bind an interface

**Process**
1. List (tool): each crossing flow and each shared store, with its ends, from 5.5.
2. Owner (agent): one owner per contract: the element that offers it. A shared store has one owner; the other elements go through it.
3. Usage first (agent): for each use, write how the user of the interface wants to use it, before anything about the inside is known, with one usage example. Then the contract: what crosses, in which direction, its type, units and limits, the errors and the refusals.
4. Fixed interfaces (agent): where a bought or reused part or a standard fixes the interface, the contract names it and its version. It is not written again. One element holds the adapter to it.
5. Check (tool): each crossing flow and each store has one contract and one owner; both ends name the same contract and version.

**Outputs**
- One contract per crossing flow and per shared store: owner, users, what crosses (type, units, limits), usage examples, errors and refusals; or the standard and its version
- The store list: each store with its owner and its users
- The tool report

**Customers**
- 6.2 Element design: the contracts each element offers and uses
- Chapter 7 Tests: a contract test per interface, a stand-in for the other side; the usage examples become tests
- Chapter 8 Implementation: each implementer works on one side of a contract
- Gate 6

**Enablers**
- Design first: the users review the contract before the build; an interface made after the build mirrors its inside (design-first APIs)
- Interface control documents (NASA SE Handbook)
- Small interfaces, deep elements (Ousterhout); each element hides one decision (Parnas)
- Gate 5 rule: each outside dependency behind one interface
- Tools: a contract check (to build), the trace check (`se/internal/checks/trace`)

**Why the step pays**
An interface that each side designs alone is designed twice, and the halves do not fit: a loop. Designed once, from the user's side, each element can then be designed, tested and built alone, on one side of a border.

**Skip**
When a change adds no crossing flow and no store. A change to a contract starts here.


## 6.2 Element design
**Suppliers**
- 6.1: the contracts, their owners, the stores
- 5.5: the element, its black box, its case, its functions, make, buy or reuse
- 5.6: the requirements allocated to it, its part of each budget
- 5.4: the decisions that bind it
- The RAID register: its risks
- The person

**Inputs**
- The contracts the element offers and uses
- Its functions, requirements and budgets
- The decisions and risks on it
- Make, buy or reuse, and the target medium

**Process**
1. Collect (tool): one HTML page per element with what exists: functions, requirements, budgets, decisions, flows, RAID entries, contracts. The designer reads this page, not the whole system.
2. Depth (agent; the person decides when it is not clear): a full design when the element holds a decision that is expensive to change after the build (a hard algorithm, a control loop, state and recovery, a part with a long lead time); otherwise a thin design (it only passes things on, or wraps a bought part).
3. Every element: what it owns (its parts; in software its files and stores; no other element changes them); its constraints (the target medium, its part of each budget, the bought or reused part and its version); what it does not do, and which element does it.
4. Full design only: the principle of operation; the behaviour (states, sequences, errors, refusals); the alternatives considered and why this one; the design evidence: one or two cheap iterations in a cheaper medium (calculation, simulation, model, pseudocode) until the design meets its requirements and budgets.
5. Check (tool): each allocated requirement is in the design; the parts of each budget add up; nothing has two owners.

**Outputs**
- One design page per element (HTML), thin or full, with the collected references
- The design evidence of each full design
- The tool report

**Customers**
- Chapter 7 Tests: the behaviour becomes tests
- Chapter 8 Implementation: builds in the target medium and does not design again
- Gate 6: does it make sense, in principle, to build it this way?

**Enablers**
- ISO/IEC/IEEE 15288 design definition (6.4.5): design characteristics and enablers per element
- Pahl & Beitz embodiment design: the definitive layout, the last cheap point to judge viability
- IEEE 1016 views: context, composition, information, interface, interaction, state dynamics, algorithm, resource
- Model-based design: the algorithm runs against a model before the target is built (model in the loop)
- Design docs: goals and non-goals, alternatives considered; no doc when it is only an implementation manual
- Pseudocode first (McConnell, Code Complete ch. 9)
- A design page generator (to build)

**Why the step pays**
The hard design work is done once, in a cheap medium, where a change costs little. Chapter 8 then builds and does not find out there that the design is bad. The depth follows the cost of change, so a thin element costs almost nothing.

**Skip**
An element that does not change in this version.


## Gate preparation (every chapter)
**Suppliers**
- The chapter's steps: their outputs
- The kickoff: the chapter's goals
- The gate: its Passes when and its review rounds

**Inputs**
- The chapter's outputs
- Passes when
- The review rounds the gate runs

**Process**
1. Check each Passes-when item against the outputs; fill the gaps.
2. Run the gate's review rounds on the own work, and fix each finding.
3. Prune: remove what no consumer needs, and each repeated fact. No drafts stay.
4. Check the handover: a fresh agent can go on from the written outputs alone. Nothing lives only in the context.
5. List each Passes-when item with a link to its evidence.
Then the gate starts outside reviewers, each with a fresh context.

**Outputs**
- The chapter's outputs, cleaned
- Passes when, each item with a link to its evidence

**Customers**
- The gate's reviewers: outside agents with a fresh context
- The next chapter's fresh agent
- The person, for the verdict

**Enablers**
- Gate review method (this page)
- Validators: form, links, traces
- Prose review rules
- The usefulness test of the step model

**Why the step pays**
The gate aims to pass without findings. A finding the author fixes costs less than one an outside reviewer must load the whole chapter to find. Pruning also keeps the next agent's reading short.

**Skip rule**
No skip. For a small chapter it is a short pass.


## Gate review method (Methods page)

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
