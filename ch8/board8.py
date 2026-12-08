"""Chapter 8 method draft: one source for the board elements and ch8/method8.md."""
import json
X, Y = 2605.861880550825, 10100.0
FIRST = 1020   # next free board id
INTRO = """Steps after the implementation and integration processes of ISO/IEC/IEEE 15288 (6.4.7, 6.4.8), the "not rocket science" rule, and Anthropic's harnesses for long-running agents (2025, 2026). Sources: `ch8/sources.md`. Draft, 8 Dec. The build makes the tests of chapter 7 pass, wave by wave, in the order of 7.3. There is no separate plan: the waves, the designs and the tests are the plan. It can run without the person for hours: the tests and the tools decide what is done, not the agent.
- 8.1 Build an item: a worker takes the next item of the wave (its tests, its design, the contracts it uses, the paths it may write), makes its tests pass in its own worktree, then improves the code with the tests green. It changes no test, contract or design.
- 8.2 Land an item: a tool merges the default branch first, checks the merged tree, runs the affected tests, and moves the default branch only when all pass.
- 8.3 Close a wave: the wave's integration test (its cases through the real `se` program and the real I/O modules) and one review by an agent that did not build the wave. Then the next wave starts.
- 8.4 When stuck (optional): a question for the person, a change request or a parked item. The build goes on with the next item; it never waits and never works around a test.
- 8.5 Gate preparation: one review agent reads all prose outputs together against the prose rules (F32), then the gate review.
- Not here: new requirements or designs (a change request goes back to its chapter); the whole suite (it runs at a release); the proof that SE meets its requirements (chapter 9)."""
GOALS = """**Goals** (draft)
- Every ready test of chapter 7 passes, and no test, contract or design changed to make it pass.
- The default branch passes its tests at every moment.
- The build runs without the person for hours; it never waits for an answer.
- Each wave ends with its integration test green and one review by an agent that did not build it."""
PASSES = """**Passes when** (draft)
- every step above has its inputs and its outputs
- every ready test passes on the default branch (tool)
- every wave's integration test passed through the real program and the real I/O modules (tool)
- no block-list use outside its module; no code region that traces to nothing (tools, F38, F31)
- no open error or critical finding (tool)
- each wave had one review by an agent that did not build it; each finding is fixed or a change request
- every parked item and question is answered by the person, or carried to chapter 9 as a named gap
- the prose review read all prose outputs together; each break is a finding at its rule's severity (F32)
- no test, contract or design changed during the build except through a change request (tool: diff against the gate 7 tag)"""
STEPS = ['Kickoff', '8.1 Build an item', '8.2 Land an item', '8.3 Close a wave', '8.4 When stuck (optional)', '8.5 Gate preparation', 'Gate 8: open']
M = {
'8.1 Build an item': [
 ('Suppliers', "- 7.3: the waves (the order)\n- 7.2: the tests, stand-ins and fakes\n- 6.2: the designs (owned paths, behaviours)\n- 6.1: the contracts\n- The integrator: a worktree from the default branch"),
 ('Inputs', "- The next item of the wave: its tests, its design, the contracts it uses and offers, the paths it may write\n- The progress note and the recent history"),
 ('Process', "1. Take (tool): the next item of the current wave whose tests are red and that no worker holds; at most the worker cap (`work.max_workers`) at once. An item is done when its tests pass on the default branch; no list keeps a state that the tests do not show.\n2. Start (agent): read the design, the contracts and the progress note; run the item's tests and see them red for the right reason.\n3. Make it pass (agent): the least code that turns the item's tests green, inside its owned paths, through the I/O modules only. The tests run in memory, with the fakes.\n4. Improve (agent): with the tests green, make the code simpler; run the affected tests after each change.\n5. Hand in (agent): commit with the item's id; a short note: what was done, what the next worker should know. Then stop: the next item is the tool's choice.\n6. Never: change a test, a contract or a design; skip or mark a test; write outside the owned paths. Each is a stuck case (8.4)."),
 ('Outputs', "- A commit on the item's branch\n- The progress note"),
 ('Customers', "- 8.2"),
 ('Enablers', "- Red, green, refactor (Beck); outside-in TDD (Freeman and Pryce)\n- One feature at a time; a pass field only the harness changes (Anthropic, 2025)\n- Done means stop (v5)\n- Tools: the in-memory test runner, the affected-test selector (F29)"),
 ('Why the step pays', "One small item at a time leaves no half-built work when a context ends, and the tests say when it is done. The design is detailed enough to build from; a second plan would repeat it."),
 ('Skip', "Never."),
],
'8.2 Land an item': [
 ('Suppliers', "- 8.1: the item's commit\n- The default branch"),
 ('Inputs', "- The item's branch\n- The checks and the affected tests"),
 ('Process', "1. Merge (tool): the default branch into the item's branch, in a temporary tree.\n2. Check (tool): the checks on the changed files, the block lists (F38), the contract suites (F39), the affected tests (F29). An I/O module that changed runs its suite against the real module here (C9).\n3. Land (tool): only when all pass, move the default branch to exactly that tree.\n4. Refuse (tool): otherwise, the item goes back to its worker with the failure; after the third refusal it is parked (8.4).\n5. Bootstrap: until SE's own landing (E8) has landed, a short build script does steps 1 to 4; from then on, SE lands its own items."),
 ('Outputs', "- A default branch that passes its tests"),
 ('Customers', "- 8.3\n- The other workers: they start from the new default branch"),
 ('Enablers', "- The \"not rocket science\" rule (Hoare; DEC8)\n- Tools: the land script, later `se land`"),
 ('Why the step pays', "A broken default branch stops every worker. Testing the merged tree before it moves keeps it green."),
 ('Skip', "Never."),
],
'8.3 Close a wave': [
 ('Suppliers', "- 8.2: the landed items of the wave\n- 7.3: the wave's cases"),
 ('Inputs', "- The default branch when the wave's tests all pass\n- The wave's cases, designs and contracts"),
 ('Process', "1. Integration test (tool): the wave's cases, run through the real `se` program with the real I/O modules (real files, real git, real harness events) in a temporary project. The same case tables as in memory; only the I/O modules differ.\n2. Review (agent, not a builder of the wave): one per wave. The wave's code against its designs and contracts, with no knowledge of the builders' notes. Each finding with its evidence.\n3. Fix (agent): each finding becomes an item of the next wave, or a change request.\n4. Checkpoint (tool): a commit with the wave's trailer and its time and cost."),
 ('Outputs', "- A wave whose integration test passed, reviewed once"),
 ('Customers', "- The next wave\n- 8.5"),
 ('Enablers', "- Separate the agent that builds from the agent that judges (Anthropic, 2026)\n- The gate review method (goldfish reviewer)\n- Tools: the test runner in real mode"),
 ('Why the step pays', "The fakes can hide a wrong assumption about the outside; the integration test finds it once per wave, not once per item. The builder judges its own work too kindly; a fresh reviewer finds drift while it is small."),
 ('Skip', "Never."),
],
'8.4 When stuck (optional)': [
 ('Suppliers', "- 8.1 and 8.2: an item that cannot pass"),
 ('Inputs', "- The item, its failure and what the worker tried"),
 ('Process', "1. Name it (agent): a test that looks wrong; a contract that lacks something; a design that does not say; a part of the outside world that does not answer as assumed.\n2. Route it (agent): a choice for the person -> a question, with the options and a recommendation; a gap in an earlier chapter -> a change request (story 3.2); a test or fake defect -> an item for the integrator, with the evidence.\n3. Park it (tool): the item and what waits on it are parked; the build goes on with the next item.\n4. Stop (tool): the run stops when no item is left, at a cap (time, cost, tries), or when the default branch cannot be made green. It never stops to wait for an answer."),
 ('Outputs', "- Questions for the person\n- Change requests\n- Parked items"),
 ('Customers', "- The person\n- Chapters 3 to 7: change requests\n- 8.1: unparked items"),
 ('Enablers', "- Write a note and go on (practitioner reports on unattended runs)\n- Change requests and feed forward (story 3.2, F37)"),
 ('Why the step pays', "An agent alone at night either waits, guesses or works around a test. A note keeps the work moving and the choices with the person."),
 ('Skip', "When nothing is stuck."),
],
}
def board():
    els = {}
    n = [FIRST]
    def nid():
        i = f'e{n[0]}'; n[0] += 1; return i
    c = nid(); els[c] = dict(type='container', x=X, y=Y, w=1392, h=1820, text='Chapter 8 · Implementation: the steps to the eighth gate')
    t = nid(); els[t] = dict(type='text', size='small', x=X + 24, y=Y + 24, wrap=1340, text=INTRO)
    g = nid(); els[g] = dict(type='shape', kind='rect', color='white', size='small', x=X + 24, y=Y + 560, w=300, h=330, textAlign='left', text=GOALS)
    p = nid(); els[p] = dict(type='shape', kind='rect', color='white', size='small', x=X + 984, y=Y + 1000, w=380, h=380, textAlign='left', text=PASSES)
    ids = []
    for k, s in enumerate(STEPS):
        i = nid(); ids.append(i)
        els[i] = dict(type='shape', kind='rounded', color='blue' if s[0].isdigit() else 'white', size='body', x=X + 576, y=Y + 560 + 140 * k, w=240, h=60, text=s)
    for a, b in zip(ids, ids[1:]):
        els[nid()] = dict(type='arrow', **{'from': a}, to=b, fromSide='bottom', toSide='top')
    tabs = []
    for k, (name, rows) in enumerate(M.items()):
        r = {'r0': {'at': 0, 'c1': name, 'c2': 'Step model: suppliers, inputs, process, outputs, customers, enablers'}}
        for j, (a, b) in enumerate(rows, 1): r[f'r{j}'] = {'at': j, 'c1': a, 'c2': b}
        tabs.append(nid()); els[tabs[-1]] = dict(type='table', size='small', x=4100 + 780 * k, y=Y, cols={'c1': {'at': 1, 'w': 130}, 'c2': {'at': 2, 'w': 600}}, rows=r)
    dash = dict(type='arrow', dash=True, head='none')   # as chapters 6 and 7
    els[nid()] = dict(dash, **{'from': g}, to=ids[0], fromSide='right', toSide='left')
    els[nid()] = dict(dash, **{'from': ids[-1]}, to=p, fromSide='right', toSide='left')
    for tb, st in zip(tabs, ids[1:5]): els[nid()] = dict(dash, **{'from': tb}, to=st)
    els[nid()] = dict(type='arrow', color='ink', head='none', heads=['none', 'none'], **{'from': c}, to='e52')   # to "8 Implementation"
    return els, f'e{n[0]}'
def md():
    L = ['# Chapter 8 method (draft, 8 Dec 2026; the board is the source)', '', INTRO, '', GOALS, '', PASSES]
    for name, rows in M.items():
        L += ['', f'## {name}']
        for a, b in rows: L += [f'**{a}**', b, '']
    return '\n'.join(L)
if __name__ == '__main__':
    import sys
    els, nxt = board()
    if sys.argv[1:] == ['md']: open('ch8/method8.md', 'w').write(md()); print('method8.md written')
    else: json.dump({'els': els, 'next': nxt}, open(sys.argv[1], 'w'), ensure_ascii=False); print(len(els), 'elements; next free', nxt)
