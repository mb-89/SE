"""Chapter 7 method draft: one source for the board elements and ch7/method7.md."""
import json
X, Y = 2605.861880550825, 8300.0
INTRO = """Steps after verification planning (NASA verification matrix, 15288 verification), ISO/IEC/IEEE 29119-3 test documentation, the integration strategies of Pezzè and Young (ch. 21) and double-loop TDD (Freeman and Pryce; acceptance tests from stories, Adzic). Sources: `ch7/sources.md`. Second version, 9 Dec, after the failed gate 7 (`gate-reviews/gate7-answers.md`). Tests are written before the build, from the outside. The outer loop: each story row becomes an acceptance case. The inner loop (red, green, refactor) is chapter 8. Every case runs with no person. What depends on the operating system is tested only in the OS door's suite; another operating system is accepted test debt (CR-12).
- 7.1 Verification plan: each requirement keeps its method from chapter 3 and gets a level and its cases. Only a ready or judged case counts. Each assumption a design rests on gets a test first (wave 0).
- 7.2 Tests and stand-ins: acceptance cases from the story rows; requirement cases from each verification sentence; contract cases from each claim of each usage example and error; element cases from the behaviours; judged tests only where no mechanical test can check. A reader who did not write them looks back from each case to the words it serves. A gap goes to a change request now.
- 7.3 Waves: a tool orders the tests. Wave 0: the assumptions, against the real harnesses and bought parts. Wave 1: a walking skeleton through every element. Then what unblocks the most; then whole end-to-end paths.
- 7.4 Red for the right reason: every case fails against the stand-ins for the right reason, and its want can fail.
- 7.5 Gate preparation, then an outside review. Chapter 8 does not start before gate 7 passes.
- Not here: the code."""
GOALS = """**Goals**
- The build starts with every test written and red for the right reason.
- Tests come from the outside (stories, requirements, contracts), not from the code. Each case checks all that its words say, and says which words it serves.
- No case needs a person, and almost none a model. Work tests (every change) need no model, no clock and no real harness. The release suite adds the suite-only tests: real headless agent runs, timed tests, and judged tests (a model judges against a rubric) where no mechanical test can substitute. The benchmark runs at overhauls.
- The waves are the build order. Each wave ends green before the next starts. The first wave is a thin path through every element.
- What a design assumes about the harnesses and bought parts is tested first, before anything is built on it."""
PASSES = """**Passes when**
- every step above has its inputs and its outputs
- each requirement verified by test has a ready or judged case; the matrix counts nothing else (tool)
- each story row has an acceptance case; each clause of a verification sentence and each claim of a contract line maps to a case (tool)
- each case checks its exit code; where its words name a place (branch, tag, remote, file), it checks that place and that nothing else changed; each refusal checks its remedy (tool)
- no case needs a person; only the OS door's suite depends on the operating system (tool)
- each judged test has a fixture, a run, a rubric and a pass rule, says why no mechanical test can substitute, and runs in the release suite (tool)
- no case is underspecified: each gap is in a change request (tool)
- the look-back read finds no case that checks less than its words, or that contradicts a story
- every test is in one wave; no test needs a later wave; wave 1 crosses every element (tool)
- every test is red for the right reason (tool)
- wave 0 has run: each assumption is held or failed; a failed one is a change request
- an outside review proposes a pass"""
STEPS = ['Kickoff', '7.1 Verification plan', '7.2 Tests and stand-ins', '7.3 Waves', '7.4 Red for the right reason', '7.5 Gate preparation', 'Gate 7: open']
M = {
'7.1 Verification plan': [
 ('Suppliers', "- Chapter 2: the stories and use cases\n- Chapter 3: the requirements with their verification field\n- 6.1: the contracts\n- 6.2: the designs with their covers, behaviours and budgets\n- RAID: the assumptions and dependencies\n- The person"),
 ('Inputs', "- Each requirement with its verification method and sentence\n- Each design cover (which element or contract carries which requirement)\n- The budgets\n- The assumptions a design rests on"),
 ('Process', "1. Matrix (tool): each requirement with its method from chapter 3, the elements and contracts that cover it (6.2), a level (element, contract or system) and its cases. Only a ready or judged case counts; a requirement verified by test with neither is a gap.\n2. Method (agent): a demonstration is a system case through the real program, run headless. An inspection is a tool check, or a judged test where only judgment can read it. Where a field names more than one method, say which part each checks.\n3. Assumptions (agent): each assumption or dependency a design rests on gets a test against the real thing (wave 0).\n4. Check (tool): each requirement has a method and a level; each one verified by test has a ready or judged case."),
 ('Outputs', "- The verification matrix: requirement, method, level, element or contract, cases\n- The gap list (empty at the gate)\n- The wave 0 list: the assumptions to test first"),
 ('Customers', "- 7.2: what to write\n- 7.3: wave 0\n- Chapter 8: its definition of done\n- Gate 7"),
 ('Enablers', "- Requirements verification matrix (NASA SE Handbook, appendix D)\n- Verification planned with the requirements (NASA SWE-028)\n- Tools: `ch7/matrix.py`, the trace check (`se/internal/checks/trace`)"),
 ('Why the step pays', "A requirement with no planned verification is found at the end, when it costs most. The matrix shows it now, and counts only what runs."),
 ('Skip', "Never. A change request runs it for its changed requirements only."),
],
'7.2 Tests and stand-ins': [
 ('Suppliers', "- 7.1: the matrix\n- Chapter 2: the stories and use cases\n- Chapter 3: the verification sentences\n- 6.1: the contracts with their usage examples and errors\n- 6.2: the designs with their behaviours and evidence sketches"),
 ('Inputs', "- Each story row (you do, SE does)\n- Each verification sentence\n- Each contract use and error, claim by claim\n- Each behaviour in a design\n- Each use case path, variation and failure\n- Each budget"),
 ('Process', "1. Scaffold (tool): one case file per source; one stand-in per element, where every offered call answers \"not implemented\"; one draft per story row, verification clause and contract claim.\n2. Acceptance cases (agent): one per story row, from the person's side, through the real program. The outer loop.\n3. Requirement cases (agent): from each verification sentence. Each noun and condition in it (who, where, when, which branch, tag or file) is checked.\n4. Contract and element cases (agent): every claim of each usage example and error, not only the first; every behaviour. Each case checks its exit code; where the words name a place, the case checks that place and that nothing else changed; each refusal checks its remedy.\n5. Judged tests (agent): avoid them. First split: what the engine decides is an exact case; only the agent's judgment is left. A judged test has a fixture, a run, a rubric and a pass rule; a model judges; it runs in the release suite only (C6 suite-only). A deterministic result is never a judged test.\n6. Fakes (agent): one for each slow or outside part (git remote, harness, model, clock, operating system), so a case needs no person and no wall clock (C6). The real harness runs headless.\n7. Look back (agent that did not write the cases): from each case to the words it serves and the value behind them. A case that checks less than its words, or that contradicts a story, is a finding; a story that contradicts a design goes back to 6.2.\n8. Gaps (agent): a case that cannot be written because a contract or design does not say enough is a change request against chapter 6, now. No case stays underspecified."),
 ('Outputs', "- Case files; each case names the story row, requirement clause or contract claim it serves\n- Stand-ins and fakes\n- The look-back findings and the change requests for the gaps"),
 ('Customers', "- 7.3: the tests to order\n- 7.4: the tests to run\n- Chapter 8: what to make green"),
 ('Enablers', "- Outside-in, double-loop TDD (Freeman and Pryce)\n- Specification by example (Adzic)\n- Usage examples in the contracts (6.1)\n- Tools: `ch7/scaffold.py`, the claim check, the case lint, the judged-test runner, go test"),
 ('Why the step pays', "Tests written after the code test what the code does, not what was asked. A case that checks only part of its words lets a wrong build pass; the look back finds it before the build."),
 ('Skip', "When the stories, requirements, contracts and designs of an element did not change."),
],
'7.3 Waves': [
 ('Suppliers', "- 7.2: the tests and stand-ins\n- 6.1: the contracts and their users (who needs whom)\n- 7.1: the wave 0 list\n- Settings: the worker cap (default 1)"),
 ('Inputs', "- Each test with the elements it needs\n- The element dependency graph from the contracts\n- The worker cap"),
 ('Process', "1. Graph (tool): which element needs which, from the contracts each uses.\n2. Wave 0 (tool): the assumption tests. They run now, against the real harnesses and parts.\n3. Wave 1 (tool; the agent checks it): a walking skeleton. The thinnest path through every element, end to end, with the trivial case of each contract. Plus what every element needs first: settings, the op log, the guard.\n4. Later waves (tool): first what unblocks the most elements; then tests grouped by end-to-end path (story), so a worker finishes a whole path and frees its slot.\n5. Check (tool): every test is in one wave; no test needs an element first built in a later wave; each wave can run within the worker cap."),
 ('Outputs', "- The wave plan: per wave its tests, its elements and the paths it finishes. It is the build order of chapter 8\n- Wave 0 results: each assumption held or failed"),
 ('Customers', "- 7.4\n- Chapter 8: build order; one worker per path\n- The person: progress as waves turn green"),
 ('Enablers', "- Walking skeleton (Cockburn)\n- Integration order: top-down with stand-ins, thread-based by feature (Pezzè and Young, ch. 21)\n- Kanban: stop starting, start finishing\n- Tools: `ch7/waves.py`"),
 ('Why the step pays', "Without an order, workers build parts that wait for each other, and no path works until the end."),
 ('Skip', "When a change adds no test that crosses elements: its tests join the first open wave."),
],
'7.4 Red for the right reason': [
 ('Suppliers', "- 7.2: the tests, stand-ins and fakes\n- 7.3: the wave plan"),
 ('Inputs', "- Every test except wave 0\n- The stand-ins, or the built code for a case written after it"),
 ('Process', "1. Run (tool): every test against the stand-ins.\n2. Sort (tool): fails with \"not implemented\" from a stand-in: right. Passes: a finding (the test checks nothing, or the stand-in does too much). Fails for another reason (a fixture, a typo): a finding.\n3. Can fail (tool): each want once against a wrong answer: the right text with the wrong exit code, or the right result in the wrong place. The case must fail. For a case written after its code: break the feature once and see the case fail (red on revert).\n4. Fix (agent): each finding, until every test is red for the right reason.\n5. Record (tool): the red report, kept with the cases."),
 ('Outputs', "- The red report: every test, why it fails, and that its want can fail"),
 ('Customers', "- Chapter 8\n- Gate 7"),
 ('Enablers', "- See it fail first (TDD)\n- Mutation of the expected answer (a small form of mutation testing)\n- Tools: the test runner (`SE_RED=1`, `SE_WRONG=1`)"),
 ('Why the step pays', "A test that never failed may test nothing. A want that cannot fail lets a wrong build pass."),
 ('Skip', "Never for a new test."),
],
}
def board():
    els = {}
    n = [992]
    def nid():
        i = f'e{n[0]}'; n[0] += 1; return i
    c = nid(); els[c] = dict(type='container', x=X, y=Y, w=1392, h=1500, text='Chapter 7 · Tests: the steps to the seventh gate')
    t = nid(); els[t] = dict(type='text', size='small', x=X + 24, y=Y + 24, wrap=1340, text=INTRO)
    g = nid(); els[g] = dict(type='shape', kind='rect', color='white', size='small', x=X + 24, y=Y + 520, w=300, h=330, textAlign='left', text=GOALS)
    p = nid(); els[p] = dict(type='shape', kind='rect', color='white', size='small', x=X + 984, y=Y + 720, w=380, h=330, textAlign='left', text=PASSES)
    ids = []
    for k, s in enumerate(STEPS):
        i = nid(); ids.append(i)
        els[i] = dict(type='shape', kind='rounded', color='blue' if s[0].isdigit() else 'white', size='body', x=X + 576, y=Y + 520 + 140 * k, w=240, h=60, text=s)
    for a, b in zip(ids, ids[1:]):
        els[nid()] = dict(type='arrow', **{'from': a}, to=b, fromSide='bottom', toSide='top')
    tabs = []
    for k, (name, rows) in enumerate(M.items()):
        r = {'r0': {'at': 0, 'c1': name, 'c2': 'Step model: suppliers, inputs, process, outputs, customers, enablers'}}
        for j, (a, b) in enumerate(rows, 1): r[f'r{j}'] = {'at': j, 'c1': a, 'c2': b}
        tabs.append(nid()); els[tabs[-1]] = dict(type='table', size='small', x=4100 + 780 * k, y=Y, cols={'c1': {'at': 1, 'w': 130}, 'c2': {'at': 2, 'w': 600}}, rows=r)
    dash = dict(type='arrow', dash=True, head='none')   # as chapter 6: goals to kickoff, gate to passes, step model to its step
    els[nid()] = dict(dash, **{'from': g}, to=ids[0], fromSide='right', toSide='left')
    els[nid()] = dict(dash, **{'from': ids[-1]}, to=p, fromSide='right', toSide='left')
    for tb, st in zip(tabs, ids[1:5]): els[nid()] = dict(dash, **{'from': tb}, to=st)
    els[nid()] = dict(type='arrow', color='ink', head='none', heads=['none', 'none'], **{'from': c}, to='e51')   # to "7 Tests" in the part overview
    return els, f'e{n[0]}'
def md():
    L = ['# Chapter 7 method (second version, 9 Dec 2026; the board is the source)', '', INTRO, '', GOALS, '', PASSES]
    for name, rows in M.items():
        L += ['', f'## {name}']
        for a, b in rows: L += [f'**{a}**', b, '']
    return '\n'.join(L)
if __name__ == '__main__':
    import sys
    els, nxt = board()
    if sys.argv[1:] == ['md']: sys.exit('Retired by CR-14: method7.md is edited by hand now; this text is the pre-CR-14 method.')
    else: json.dump({'els': els, 'next': nxt}, open(sys.argv[1], 'w'), ensure_ascii=False); print(len(els), 'elements; next free', nxt)
