# Chapter 7 method (draft, 8 Dec 2026; the board is the source)

Steps after verification planning (NASA verification matrix, 15288 verification), ISO/IEC/IEEE 29119-3 test documentation and the integration strategies of Pezzè and Young (ch. 21). Sources: `ch7/sources.md`. Draft, 8 Dec. Tests are written before the build, from the outside: requirements, contracts, designs, use cases. Their order in waves is the build order of chapter 8.
- 7.1 Verification plan: each requirement gets a method (test, demonstration, inspection, analysis) and a level (element, contract, system). Each assumption a design rests on gets a test first (wave 0).
- 7.2 Tests and stand-ins: contract tests from the usage examples, element tests from the behaviours, system tests from the use cases. Each element gets a stand-in that answers "not implemented".
- 7.3 Waves: a tool orders the tests. Wave 0: the assumptions, against the real harnesses and bought parts. Wave 1: a walking skeleton through every element, with settings, the op log and the guard. Then what unblocks the most; then whole end-to-end paths, so a worker finishes a path and frees its slot.
- 7.4 Red for the right reason: a tool runs every test against the stand-ins; each must fail with "not implemented". An early pass or another failure is a finding. Once, here; chapter 8 does not check it again.
- Not here: the code.

**Goals** (draft)
- The build starts with every test written and red for the right reason.
- Tests come from the outside (requirements, contracts, use cases), not from the code.
- The waves are the build order. Each wave ends green before the next starts. The first wave is a thin path through every element.
- What a design assumes about the harnesses and bought parts is tested first, before anything is built on it.

**Passes when** (draft)
- every step above has its inputs and its outputs
- each requirement has a method and a level; each one verified by test has a test (tool)
- each contract has a test per usage example and per error; each element has a stand-in
- each behaviour in a design has a test
- every test is in one wave; no test needs a later wave; wave 1 crosses every element (tool)
- every test is red for the right reason (tool)
- wave 0 has run: each assumption is held or failed; a failed one is a change request
- `tools/trace.py` shows no gaps, requirement to test

## 7.1 Verification plan
**Suppliers**
- Chapter 3: the requirements with their verification field
- 6.1: the contracts
- 6.2: the designs with their covers, behaviours and budgets
- RAID: the assumptions and dependencies
- The person

**Inputs**
- Each requirement with its verification method
- Each design cover (which element or contract carries which requirement)
- The budgets
- The assumptions a design rests on

**Process**
1. Matrix (tool): each requirement with its method from chapter 3, the elements and contracts that cover it (6.2), and a level: element, contract or system.
2. Method (agent): where the field names more than one method, give each part one: test, demonstration, inspection or analysis. Test where a machine can decide; the person only where judgement is the point.
3. Assumptions (agent): each assumption or dependency a design rests on gets a test against the real thing (wave 0).
4. Check (tool): each requirement has a method and a level; each one verified by test names its test.

**Outputs**
- The verification matrix: requirement, method, level, element or contract, test name
- The wave 0 list: the assumptions to test first

**Customers**
- 7.2: what to write
- 7.3: wave 0
- The verification at the end: the matrix is its checklist
- Gate 7

**Enablers**
- Requirements verification matrix (NASA SE Handbook, appendix D)
- Verification planned with the requirements (NASA SWE-028)
- Tools: `tools/trace.py`; a matrix tool (to build)

**Why the step pays**
A requirement with no planned verification is found at the end, when it costs most. The matrix shows it now.

**Skip**
Never. A change request runs it for its changed requirements only.


## 7.2 Tests and stand-ins
**Suppliers**
- 7.1: the matrix
- 6.1: the contracts with their usage examples and errors
- 6.2: the designs with their behaviours and evidence sketches
- Chapter 2: the use cases

**Inputs**
- Each contract use and error
- Each behaviour in a design
- Each use case path, variation and failure
- Each budget

**Process**
1. Scaffold (tool): one test file per element and per contract; one stand-in per element, where every offered call answers "not implemented".
2. Contract tests (agent): one test per usage example and per error. The same test runs against the stand-in now and against the element later.
3. Element tests (agent): one test per behaviour. A design sketch's cases become tests. Where a design rests on a sketch, a blind case set by someone who did not write the design.
4. System tests (agent): one per use case path, from the person's side; a timed test per budget.
5. Fakes (agent): one for each slow or outside part (git remote, harness, model), so a test needs no person, no model and no wall clock (C6).

**Outputs**
- Test files; each test names its requirement or contract
- Stand-ins and fakes

**Customers**
- 7.3: the tests to order
- 7.4: the tests to run
- Chapter 8: what to make green

**Enablers**
- Outside-in, double-loop TDD (Freeman and Pryce)
- Usage examples in the contracts (6.1)
- Tools: the scaffold (to build), pytest, go test

**Why the step pays**
Tests written after the code test what the code does, not what was asked.

**Skip**
When the contracts, designs and use cases of an element did not change.


## 7.3 Waves
**Suppliers**
- 7.2: the tests and stand-ins
- 6.1: the contracts and their users (who needs whom)
- 7.1: the wave 0 list
- Settings: the worker cap (default 1)

**Inputs**
- Each test with the elements it needs
- The element dependency graph from the contracts
- The worker cap

**Process**
1. Graph (tool): which element needs which, from the contracts each uses.
2. Wave 0 (tool): the assumption tests. They run now, against the real harnesses and parts.
3. Wave 1 (tool; the agent checks it): a walking skeleton. The thinnest path through every element, end to end, with the trivial case of each contract. Plus what every element needs first: settings, the op log, the guard.
4. Later waves (tool): first what unblocks the most elements; then tests grouped by end-to-end path (use case), so a worker finishes a whole path and frees its slot.
5. Check (tool): every test is in one wave; no test needs a later wave; each wave can run within the worker cap.

**Outputs**
- The wave plan: per wave its tests, its elements and the paths it finishes. It is the build order of chapter 8
- Wave 0 results: each assumption held or failed

**Customers**
- 7.4
- Chapter 8: build order; one worker per path
- The person: progress as waves turn green

**Enablers**
- Walking skeleton (Cockburn)
- Integration order: top-down with stand-ins, thread-based by feature (Pezzè and Young, ch. 21)
- Kanban: stop starting, start finishing
- Tools: a topological sort (to build)

**Why the step pays**
Without an order, workers build parts that wait for each other, and no path works until the end.

**Skip**
When a change adds no test that crosses elements: its tests join the first open wave.


## 7.4 Red for the right reason
**Suppliers**
- 7.2: the tests, stand-ins and fakes
- 7.3: the wave plan

**Inputs**
- Every test except wave 0
- The stand-ins

**Process**
1. Run (tool): every test against the stand-ins.
2. Sort (tool): fails with "not implemented" from a stand-in: right. Passes: a finding (the test checks nothing, or the stand-in does too much). Fails for another reason (an import, a fixture, a typo): a finding.
3. Fix (agent): each finding, until every test is red for the right reason.
4. Record (tool): the expected failure per test (pytest `xfail(strict=True, raises=NotImplementedError)`, or the same in Go). In chapter 8 a test that passes is reported, and its mark comes off.

**Outputs**
- The red report: every test and why it fails
- The recorded expected failures

**Customers**
- Chapter 8
- Gate 7

**Enablers**
- See it fail first (TDD)
- pytest xfail strict (Ganssle)
- Tools: the test runner report

**Why the step pays**
A test that never failed may test nothing. Checked once here, it is not checked again in chapter 8.

**Skip**
Never for a new test.
