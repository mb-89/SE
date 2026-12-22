# Chapter 7 method (second version, 9 Dec 2026; the board is the source)

Steps after verification planning (NASA verification matrix, 15288 verification), ISO/IEC/IEEE 29119-3 test documentation, the integration strategies of Pezzè and Young (ch. 21) and double-loop TDD (Freeman and Pryce; acceptance tests from stories, Adzic). Sources: `ch7/sources.md`. Second version, 9 Dec, after the failed gate 7 (`gate-reviews/gate7-answers.md`). Tests are written before the build, from the outside. The outer loop: each story row becomes an acceptance case. The inner loop (red, green, refactor) is chapter 8. Every case runs with no person. What depends on the operating system is tested only in the OS door's suite; another operating system is accepted test debt (CR-12).
- 7.1 Verification plan: each requirement keeps its method from chapter 3 and gets a level and its cases. Only a ready or judged case counts. Each assumption a design rests on gets a test first (wave 0).
- 7.2 Tests and stand-ins: acceptance cases from the story rows. Requirement cases come from each verification sentence. Contract lines and design behaviours get no cases (CR-14: their checks are Go tests next to the code, written test-first in chapter 8). Judged tests exist only where no mechanical test can check. A reader who did not write them looks back from each case to the words it serves. A gap goes to a change request now.
- 7.3 Waves: a tool orders the tests. Wave 0: the assumptions, against the real harnesses and bought parts. Wave 1: a walking skeleton through every element. Then what unblocks the most; then whole end-to-end paths.
- 7.4 Red for the right reason: every case fails against the stand-ins for the right reason, and its want can fail.
- 7.5 Gate preparation, then an outside review. Chapter 8 does not start before gate 7 passes.
- Not here: the code.

**Goals**
- The build starts with every test written and red for the right reason.
- Cases come from the outside (stories, use cases, requirements), not from the code. Edge cases and contract lines are Go tests in the package that owns them (CR-14). Each case checks all that its words say, and says which words it serves.
- No case needs a person, and almost none a model. Work tests (every change) need no model, no clock and no real harness. The release suite adds the suite-only tests. These are real headless agent runs, timed tests, and judged tests (a model judges against a rubric) where no mechanical test can substitute. The benchmark runs at overhauls.
- The waves are the build order. Each wave ends green before the next starts. The first wave is a thin path through every element.
- What a design assumes about the harnesses and bought parts is tested first, before anything is built on it.

**Passes when**
- every step above has its inputs and its outputs
- each requirement verified by test has a ready or judged case; the matrix counts nothing else (tool)
- each story row has an acceptance case; each use case path and each clause of a verification sentence maps to a case (tool)
- each case checks its exit code. Where its words name a place (branch, tag, remote, file), it checks that place and that nothing else changed. Each refusal checks its remedy (tool)
- no case needs a person; only the OS door's suite depends on the operating system (tool)
- each judged test has a fixture, a run, a rubric and a pass rule. The test says why no mechanical test can substitute, and the test runs in the release suite (tool)
- no case is underspecified: each gap is in a change request (tool)
- the look-back read finds no case that checks less than its words, or that contradicts a story
- every case is in one wave; wave 1 crosses every element (tool)
- every test is red for the right reason (tool)
- wave 0 has run: each assumption is held or failed; a failed one is a change request
- an outside review proposes a pass

## 7.1 Verification plan
**Suppliers**
- Chapter 2: the stories and use cases
- Chapter 3: the requirements with their verification field
- 6.1: the contracts
- 6.2: the designs with their covers, behaviours and budgets
- RAID: the assumptions and dependencies
- The person

**Inputs**
- Each requirement with its verification method and sentence
- Each design cover (which element or contract carries which requirement)
- The budgets
- The assumptions a design rests on

**Process**
1. Matrix (tool): each requirement with its method from chapter 3 and the elements and contracts that cover it (6.2). The matrix also gives each requirement a level (element, contract or system) and its cases. Only a ready or judged case counts; a requirement verified by test with neither is a gap.
2. Method (agent): a demonstration is a system case through the real program, run headless. An inspection is a tool check, or a judged test where only judgment can read it. Where a field names more than one method, say which part each checks.
3. Assumptions (agent): each assumption or dependency a design rests on gets a test against the real thing (wave 0).
4. Check (tool): each requirement has a method and a level; each one verified by test has a ready or judged case.

**Outputs**
- The verification matrix: requirement, method, level, element or contract, cases
- The gap list (empty at the gate)
- The wave 0 list: the assumptions to test first

**Customers**
- 7.2: what to write
- 7.3: wave 0
- Chapter 8: its definition of done
- Gate 7

**Enablers**
- Requirements verification matrix (NASA SE Handbook, appendix D)
- Verification planned with the requirements (NASA SWE-028)
- Tools: `ch7/matrix.py`, the trace check (`se/internal/checks/trace`)

**Why the step pays**
A requirement with no planned verification is found at the end, when it costs most. The matrix shows it now, and counts only what runs.

**Skip**
Never. A change request runs it for its changed requirements only.


## 7.2 Tests and stand-ins
**Suppliers**
- 7.1: the matrix
- Chapter 2: the stories and use cases
- Chapter 3: the verification sentences
- 6.1: the contracts with their usage examples and errors
- 6.2: the designs with their behaviours and evidence sketches

**Inputs**
- Each story row (you do, SE does)
- Each verification sentence
- Each use case path, variation and failure
- Each budget

**Process**
1. Scaffold (tool): one case file per source. The tool also writes one stand-in per element, where every offered call answers "not implemented". The tool also writes one draft per story row, use case path and verification clause.
2. Acceptance cases (agent): one per story row, from the person's side, through the real program. The outer loop.
3. Requirement cases (agent): from each verification sentence. Each noun and condition in it (who, where, when, which branch, tag or file) is checked.
4. Form of every case (agent): Each case checks its exit code. Where the words name a place, the case checks that place and that nothing else changed. Each refusal checks its remedy.
5. Judged tests (agent): avoid them. First split: what the engine decides is an exact case; only the agent's judgment is left. A judged test has a fixture, a run, a rubric and a pass rule. A model judges. A judged test runs in the release suite only (C6 suite-only). A deterministic result is never a judged test.
6. Fakes (agent): one for each slow or outside part (git remote, harness, model, clock, operating system). With these fakes, a case needs no person and no wall clock (C6). The real harness runs headless.
7. Look back (agent that did not write the cases): from each case to the words it serves and the value behind them. A case that checks less than its words, or that contradicts a story, is a finding. A story that contradicts a design goes back to 6.2.
8. Gaps (agent): a case that cannot be written because a contract or design does not say enough is a change request against chapter 6, now. No case stays underspecified.

**Outputs**
- Case files; each case names the story row, requirement clause or contract claim it serves
- Stand-ins and fakes
- The look-back findings and the change requests for the gaps

**Customers**
- 7.3: the tests to order
- 7.4: the tests to run
- Chapter 8: what to make green

**Enablers**
- Outside-in, double-loop TDD (Freeman and Pryce)
- Specification by example (Adzic)
- Usage examples in the contracts (6.1)
- Tools: `ch7/scaffold.py`, the claim check, the case lint, the judged-test runner, go test

**Why the step pays**
Tests written after the code test what the code does, not what was asked. A case that checks only part of its words lets a wrong build pass; the look back finds it before the build.

**Skip**
When the stories, requirements, contracts and designs of an element did not change.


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
3. Wave 1 (tool; the agent checks it): a walking skeleton. It has the smoke cases, install and first session (stories 1 and 2), and one case per element not yet crossed.
4. Wave 2 (tool): the other story rows and use case paths. Wave 3: the requirements' verification cases, the judged tests and any case not written yet.
5. Check (tool): every case is in one wave; wave 1 crosses every element.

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
- Tools: `ch7/waves.py`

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
- The stand-ins, or the built code for a case written after it

**Process**
1. Run (tool): every test against the stand-ins.
2. Sort (tool): fails with "not implemented" from a stand-in: right. Passes: a finding (the test checks nothing, or the stand-in does too much). Fails for another reason (a fixture, a typo): a finding.
3. Can fail (tool): each want once against a wrong answer. A wrong answer is the right text with the wrong exit code, or the right result in the wrong place. The case must fail. For a case written after its code: break the feature once and see the case fail (red on revert).
4. Fix (agent): each finding, until every test is red for the right reason.
5. Record (tool): the red report, kept with the cases.

**Outputs**
- The red report: every test, why it fails, and that its want can fail

**Customers**
- Chapter 8
- Gate 7

**Enablers**
- See it fail first (TDD)
- Mutation of the expected answer (a small form of mutation testing)
- Tools: the test runner (`SE_RED=1`, `SE_WRONG=1`)

**Why the step pays**
A test that never failed may test nothing. A want that cannot fail lets a wrong build pass.

**Skip**
Never for a new test.
