"""Chapter 8 method draft: one source for the board elements and ch8/method8.md."""
import json
X, Y = 2605.861880550825, 10100.0
FIRST = 1020   # next free board id
INTRO = """Steps after the implementation and integration processes of ISO/IEC/IEEE 15288 (6.4.7, 6.4.8), the "not rocket science" rule, and Anthropic's harnesses for long-running agents (2025, 2026). Sources: `ch8/sources.md`. Draft, 8 Dec. The build makes the tests of chapter 7 pass, wave by wave, in the order of 7.3. It can run without the person for hours: the tests and the tools decide what is done, not the agent.
- 8.1 Build plan: a tool turns the waves into work items. Each item has its tests (fixed), its design, the contracts it uses and the paths it may write. A list holds each item's state; only a tool changes it.
- 8.2 Build an item: a worker, in its own worktree, makes the item's tests pass, then improves the code with the tests green. It changes no test, contract or design.
- 8.3 Land an item: a tool merges the default branch first, checks the merged tree, runs the affected tests, and moves the default branch only when all pass.
- 8.4 Close a wave: the whole suite, the real outside suites and a review by an agent that did not build the wave. Then the next wave starts.
- 8.5 When stuck: a question for the person, a change request or a parked item. The build goes on with the next item; it never waits and never works around a test.
- Not here: new requirements or designs (a change request goes back to its chapter); the proof that SE meets its requirements (chapter 9)."""
GOALS = """**Goals** (draft)
- Every ready test of chapter 7 passes, and no test, contract or design changed to make it pass.
- The default branch passes all its tests at every moment.
- The build runs without the person for hours; the morning shows what is done, what is parked and what the person must decide.
- Each wave ends green, reviewed by an agent that did not build it."""
PASSES = """**Passes when** (draft)
- every step above has its inputs and its outputs
- every ready test passes on the default branch (tool)
- every I/O module's suite has passed against the real module (tool, C9)
- no block-list use outside its module; no code region that traces to nothing (tools, F38, F31)
- the open findings are at or below the baseline (tool)
- each wave had a review by an agent that did not build it; each finding is fixed or a change request
- every parked item and question is answered by the person, or carried to chapter 9 as a named gap
- no test, contract or design changed during the build except through a change request (tool: diff against the gate 7 tag)"""
STEPS = ['Kickoff', '8.1 Build plan', '8.2 Build an item', '8.3 Land an item', '8.4 Close a wave', '8.5 When stuck', '8.6 Gate preparation', 'Gate 8: open']
M = {
'8.1 Build plan': [
 ('Suppliers', "- 7.3: the waves\n- 7.2: the tests, stand-ins and fakes\n- 6.2: the designs (owned paths, behaviours)\n- 6.1: the contracts\n- Settings: the worker cap"),
 ('Inputs', "- Each test with its wave and the elements it needs\n- The owned paths of each element\n- The worker cap and the caps of the run (time, cost, tries)"),
 ('Process', "1. Items (tool): one work item per unit of a wave. Wave 1: one item per element (its thin path), the outside parts first, because every test needs their fakes. Later waves: one item per contract suite, per element's behaviours, or per use-case path.\n2. Brief (tool): per item, its tests, its design page, the contracts it uses and offers, the paths it may write, and the command that runs its tests.\n3. Build list (tool): one file with every item and its state (open, building, green, landed, parked). Only the tools change a state, from test results; an agent cannot mark an item done.\n4. Check (tool): every ready test is in one item; no two items in one wave write the same path."),
 ('Outputs', "- The build list\n- One brief per item"),
 ('Customers', "- 8.2: the workers\n- 8.3: what an item must pass\n- The person: the progress, read from the build list"),
 ('Enablers', "- Feature list with a pass field only the harness changes (Anthropic, 2025)\n- Kanban: stop starting, start finishing\n- Tools: the build-list tool (to build)"),
 ('Why the step pays', "A worker that knows its tests, its paths and its contracts does one thing and finishes it. Without a list, an agent declares the job done too early."),
 ('Skip', "Never. A change request makes items for its changed tests only."),
],
'8.2 Build an item': [
 ('Suppliers', "- 8.1: the item's brief\n- The integrator: a worktree from the default branch"),
 ('Inputs', "- The item's tests (red for the right reason, 7.4)\n- Its design, contracts and fakes"),
 ('Process', "1. Start (agent): read the brief, the progress note and the recent history; run the item's tests and see them red for the right reason.\n2. Make it pass (agent): the least code that turns the item's tests green, inside its owned paths, through the I/O modules only.\n3. Improve (agent): with the tests green, make the code simpler; run the affected tests after each change.\n4. Hand in (agent): commit with the item's id; a short note: what was done, what the next worker should know.\n5. Never: change a test, a contract or a design; skip or mark a test; write outside the owned paths. Each is a stuck case (8.5)."),
 ('Outputs', "- A commit on the item's branch\n- The progress note"),
 ('Customers', "- 8.3"),
 ('Enablers', "- Red, green, refactor (Beck); outside-in TDD (Freeman and Pryce)\n- One feature at a time (Anthropic, 2025)\n- Tools: the test runner, the affected-test selector (F29)"),
 ('Why the step pays', "One small item at a time leaves no half-built work when a context ends, and the tests say when it is done."),
 ('Skip', "Never."),
],
'8.3 Land an item': [
 ('Suppliers', "- 8.2: the item's commit\n- The default branch"),
 ('Inputs', "- The item's branch\n- The checks, the affected tests and the findings baseline"),
 ('Process', "1. Merge (tool): the default branch into the item's branch, in a temporary tree.\n2. Check (tool): the checks on the changed files, the block lists (F38), the contract suites (F39), the affected tests (F29), the findings against the baseline.\n3. Land (tool): only when all pass, move the default branch to exactly that tree; set the item to landed in the build list.\n4. Refuse (tool): otherwise, the item goes back to its worker with the failure; after the third refusal it is parked (8.5).\n5. Bootstrap: until SE's own landing (E8) has landed, a short build script does steps 1 to 4; from then on, SE lands its own items."),
 ('Outputs', "- A default branch that passes all its tests\n- The build list, updated"),
 ('Customers', "- 8.4\n- The other workers: they start from the new default branch"),
 ('Enablers', "- The \"not rocket science\" rule (Hoare; DEC8)\n- Tools: the land script, later `se land`"),
 ('Why the step pays', "A broken default branch stops every worker. Testing the merged tree before it moves keeps it green."),
 ('Skip', "Never."),
],
'8.4 Close a wave': [
 ('Suppliers', "- 8.3: the landed items of the wave\n- 7.3: what the wave must show"),
 ('Inputs', "- The default branch at the end of the wave\n- The wave's tests and designs"),
 ('Process', "1. Suite (tool): the whole suite, and the real suites of the I/O modules that changed (C9).\n2. Review (agent, not a builder of the wave): the wave's code against its designs and contracts; with no knowledge of the builders' notes. Each finding with its evidence.\n3. Fix (agent): each finding becomes an item in the next wave, or a change request.\n4. Checkpoint (tool): a commit with the wave's trailer; the progress report for the person (done, parked, questions, time and cost)."),
 ('Outputs', "- A green, reviewed wave\n- The progress report"),
 ('Customers', "- The next wave\n- The person: the morning report\n- 8.6"),
 ('Enablers', "- Separate the agent that builds from the agent that judges (Anthropic, 2026)\n- The gate review method (goldfish reviewer)\n- Tools: the suite runner, the report"),
 ('Why the step pays', "The builder judges its own work too kindly. A fresh reviewer per wave finds drift while it is small."),
 ('Skip', "The review, when the wave only adds tests to code that a reviewed wave made."),
],
'8.5 When stuck': [
 ('Suppliers', "- 8.2 and 8.3: an item that cannot pass"),
 ('Inputs', "- The item, its failure and what the worker tried"),
 ('Process', "1. Name it (agent): a test that looks wrong; a contract that lacks something; a design that does not say; a part of the outside world that does not answer as assumed.\n2. Route it (agent): a choice for the person -> a question in the person's queue; a gap in an earlier chapter -> a change request (story 3.2); a test or fake defect -> an item for the integrator, with the evidence.\n3. Park it (tool): the item and what waits on it are parked; the build goes on with the next open item.\n4. Stop (tool): the run stops when no open item is left, at a cap (time, cost, tries), or when the default branch cannot be made green. It never stops by waiting for an answer."),
 ('Outputs', "- The person's queue: questions, each with the options and a recommendation\n- Change requests\n- Parked items"),
 ('Customers', "- The person\n- Chapter 3 to 7: change requests\n- 8.1: unparked items"),
 ('Enablers', "- Write a note and go on (practitioner reports on unattended runs)\n- Change requests and feed forward (story 3.2, F37)\n- Tools: the build list, the queue"),
 ('Why the step pays', "An agent alone at night either waits, guesses or works around a test. A queue keeps the work moving and the choices with the person."),
 ('Skip', "Never."),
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
    for tb, st in zip(tabs, ids[1:6]): els[nid()] = dict(dash, **{'from': tb}, to=st)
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
