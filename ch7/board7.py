"""Chapter 7 method draft: one source for the board elements and ch7/method7.md."""
import json
X, Y = 2605.861880550825, 8300.0
INTRO = """Steps after verification planning (NASA verification matrix, 15288 verification), ISO/IEC/IEEE 29119-3 test documentation and the integration strategies of Pezzè and Young (ch. 21). Sources: `ch7/sources.md`. Draft, 8 Dec. Tests are written before the build, from the outside: requirements, contracts, designs, use cases. Their order in waves is the build order of chapter 8.
- 7.1 Verification plan: each requirement keeps its method from chapter 3 and gets a level (element, contract, system) and the name of its test. Each assumption a design rests on gets a test first (wave 0).
- 7.2 Tests and stand-ins: contract tests from the usage examples, element tests from the behaviours, system tests from the use cases. Each element gets a stand-in that answers "not implemented".
- 7.3 Waves: a tool orders the tests. Wave 0: the assumptions, against the real harnesses and bought parts. Wave 1: a walking skeleton through every element, with settings, the op log and the guard. Then what unblocks the most; then whole end-to-end paths, so a worker finishes a path and frees its slot.
- 7.4 Red for the right reason: a tool runs every test against the stand-ins; each must fail with "not implemented". An early pass or another failure is a finding. Once, here; chapter 8 does not check it again.
- Not here: the code."""
GOALS = """**Goals** (draft)
- The build starts with every test written and red for the right reason.
- Tests come from the outside (requirements, contracts, use cases), not from the code.
- The waves are the build order. Each wave ends green before the next starts. The first wave is a thin path through every element.
- What a design assumes about the harnesses and bought parts is tested first, before anything is built on it."""
PASSES = """**Passes when** (draft)
- every step above has its inputs and its outputs
- each requirement has a method and a level; each one verified by test has a test (tool)
- each contract has a test per usage example and per error; each element has a stand-in
- each behaviour in a design has a test
- every test is in one wave; no test needs a later wave; wave 1 crosses every element (tool)
- every test is red for the right reason (tool)
- wave 0 has run: each assumption is held or failed; a failed one is a change request
- `tools/trace.py` shows no gaps, requirement to test"""
STEPS = ['Kickoff', '7.1 Verification plan', '7.2 Tests and stand-ins', '7.3 Waves', '7.4 Red for the right reason', '7.5 Gate preparation', 'Gate 7: open']
M = {
'7.1 Verification plan': [
 ('Suppliers', "- Chapter 3: the requirements with their verification field\n- 6.1: the contracts\n- 6.2: the designs with their covers, behaviours and budgets\n- RAID: the assumptions and dependencies\n- The person"),
 ('Inputs', "- Each requirement with its verification method\n- Each design cover (which element or contract carries which requirement)\n- The budgets\n- The assumptions a design rests on"),
 ('Process', "1. Matrix (tool): each requirement with its method from chapter 3, the elements and contracts that cover it (6.2), and a level: element, contract or system.\n2. Method (agent): chapter 3 gives each requirement its method. Only where its field names more than one (\"Inspection and test\"), say which part each method checks.\n3. Assumptions (agent): each assumption or dependency a design rests on gets a test against the real thing (wave 0).\n4. Check (tool): each requirement has a method and a level; each one verified by test names its test."),
 ('Outputs', "- The verification matrix: requirement, method, level, element or contract, test name\n- The wave 0 list: the assumptions to test first"),
 ('Customers', "- 7.2: what to write\n- 7.3: wave 0\n- Chapter 9 Verification and validation: the matrix is its checklist\n- Gate 7"),
 ('Enablers', "- Requirements verification matrix (NASA SE Handbook, appendix D)\n- Verification planned with the requirements (NASA SWE-028)\n- Tools: `tools/trace.py`; a matrix tool (to build)"),
 ('Why the step pays', "A requirement with no planned verification is found at the end, when it costs most. The matrix shows it now."),
 ('Skip', "Never. A change request runs it for its changed requirements only."),
],
'7.2 Tests and stand-ins': [
 ('Suppliers', "- 7.1: the matrix\n- 6.1: the contracts with their usage examples and errors\n- 6.2: the designs with their behaviours and evidence sketches\n- Chapter 2: the use cases"),
 ('Inputs', "- Each contract use and error\n- Each behaviour in a design\n- Each use case path, variation and failure\n- Each budget"),
 ('Process', "1. Scaffold (tool): one test file per element and per contract; one stand-in per element, where every offered call answers \"not implemented\".\n2. Contract tests (agent): one test per usage example and per error. The same test runs against the stand-in now and against the element later.\n3. Element tests (agent): one test per behaviour. A design sketch's cases become tests. Where a design rests on a sketch, a blind case set by someone who did not write the design.\n4. System tests (agent): one per use case path, from the person's side; a timed test per budget.\n5. Fakes (agent): one for each slow or outside part (git remote, harness, model), so a test needs no person, no model and no wall clock (C6)."),
 ('Outputs', "- Test files; each test names its requirement or contract\n- Stand-ins and fakes"),
 ('Customers', "- 7.3: the tests to order\n- 7.4: the tests to run\n- Chapter 8: what to make green"),
 ('Enablers', "- Outside-in, double-loop TDD (Freeman and Pryce)\n- Usage examples in the contracts (6.1)\n- Tools: the scaffold (to build), pytest, go test"),
 ('Why the step pays', "Tests written after the code test what the code does, not what was asked."),
 ('Skip', "When the contracts, designs and use cases of an element did not change."),
],
'7.3 Waves': [
 ('Suppliers', "- 7.2: the tests and stand-ins\n- 6.1: the contracts and their users (who needs whom)\n- 7.1: the wave 0 list\n- Settings: the worker cap (default 1)"),
 ('Inputs', "- Each test with the elements it needs\n- The element dependency graph from the contracts\n- The worker cap"),
 ('Process', "1. Graph (tool): which element needs which, from the contracts each uses.\n2. Wave 0 (tool): the assumption tests. They run now, against the real harnesses and parts.\n3. Wave 1 (tool; the agent checks it): a walking skeleton. The thinnest path through every element, end to end, with the trivial case of each contract. Plus what every element needs first: settings, the op log, the guard.\n4. Later waves (tool): first what unblocks the most elements; then tests grouped by end-to-end path (use case), so a worker finishes a whole path and frees its slot.\n5. Check (tool): every test is in one wave; no test needs a later wave; each wave can run within the worker cap."),
 ('Outputs', "- The wave plan: per wave its tests, its elements and the paths it finishes. It is the build order of chapter 8\n- Wave 0 results: each assumption held or failed"),
 ('Customers', "- 7.4\n- Chapter 8: build order; one worker per path\n- The person: progress as waves turn green"),
 ('Enablers', "- Walking skeleton (Cockburn)\n- Integration order: top-down with stand-ins, thread-based by feature (Pezzè and Young, ch. 21)\n- Kanban: stop starting, start finishing\n- Tools: a topological sort (to build)"),
 ('Why the step pays', "Without an order, workers build parts that wait for each other, and no path works until the end."),
 ('Skip', "When a change adds no test that crosses elements: its tests join the first open wave."),
],
'7.4 Red for the right reason': [
 ('Suppliers', "- 7.2: the tests, stand-ins and fakes\n- 7.3: the wave plan"),
 ('Inputs', "- Every test except wave 0\n- The stand-ins"),
 ('Process', "1. Run (tool): every test against the stand-ins.\n2. Sort (tool): fails with \"not implemented\" from a stand-in: right. Passes: a finding (the test checks nothing, or the stand-in does too much). Fails for another reason (an import, a fixture, a typo): a finding.\n3. Fix (agent): each finding, until every test is red for the right reason.\n4. Record (tool): the expected failure per test (pytest `xfail(strict=True, raises=NotImplementedError)`, or the same in Go). In chapter 8 a test that passes is reported, and its mark comes off."),
 ('Outputs', "- The red report: every test and why it fails\n- The recorded expected failures"),
 ('Customers', "- Chapter 8\n- Gate 7"),
 ('Enablers', "- See it fail first (TDD)\n- pytest xfail strict (Ganssle)\n- Tools: the test runner report"),
 ('Why the step pays', "A test that never failed may test nothing. Checked once here, it is not checked again in chapter 8."),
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
    L = ['# Chapter 7 method (draft, 8 Dec 2026; the board is the source)', '', INTRO, '', GOALS, '', PASSES]
    for name, rows in M.items():
        L += ['', f'## {name}']
        for a, b in rows: L += [f'**{a}**', b, '']
    return '\n'.join(L)
if __name__ == '__main__':
    import sys
    els, nxt = board()
    if sys.argv[1:] == ['md']: open('ch7/method7.md', 'w').write(md()); print('method7.md written')
    else: json.dump({'els': els, 'next': nxt}, open(sys.argv[1], 'w'), ensure_ascii=False); print(len(els), 'elements; next free', nxt)
