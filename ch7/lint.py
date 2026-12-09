"""7.2 Case lint (tool): checks the form of every case in se/tests/cases.
Errors:
  - a case has no "serves", or an empty one (but in a file whose name starts with "_": runner smoke tests)
  - a status other than ready and judged (no case needs a person, R2)
  - a case that wants exit 2 (a refusal) and no "remedy" (Q5, C43)
  - a judged test with no "rubric" or no "pass" ("all", or a number from 1 to the number of criteria)
  - a want key the runner does not know
  - a case sets SE_CALLER, or a variable that no contract names (ch6/contracts.json), in an env step
  - a timed case ("within" in want) that is not suite-only: "suite": true, or an agent run (C6: a test during work
    reads no wall clock)
Counted, not errors: the ready cli, prompt, hook and suite cases with no "exit" in want (they rely on the runner's
default exit 0), and the ready cases with a todo (not written yet).
Usage: python3 ch7/lint.py   -> the errors and the counts; exit 1 on an error"""
import re, sys
from collections import Counter
from units import ROOT, cases

WANT_KEYS = {'exit', 'stdout_contains', 'stderr_contains', 'stdout_not_contains', 'stderr_not_contains',
             'transcript_contains', 'files', 'git_log_contains', 'refs', 'branch_log', 'tags', 'remote', 'head', 'files_not_contains', 'commit_files',
             'stdout_empty', 'stderr_empty', 'count',
             'unchanged', 'remedy', 'result', 'error', 'within', 'stdout_starts', 'stdout_ends'}


def agent_run(r):
    return isinstance(r, dict) and (bool(r.get('agent')) or any(agent_run(x) for x in r.get('steps') or []))
with open(ROOT + '/ch6/contracts.json') as f:
    NAMED = set(re.findall(r'\b[A-Z][A-Z0-9_]{2,}\b', f.read())) - {'SE_CALLER'}

errors, default_exit, todo, n = [], [], [], Counter()


def err(cid, what, detail=''):
    errors.append((what, cid + (f' ({detail})' if detail else '')))


for f, x in cases():
    cid, st, want = x.get('id', '?'), x.get('status'), x.get('want') or {}
    n[st] += 1
    if 'serves' not in x:
        err(cid, 'no serves')
    elif not x['serves'] and not f.startswith('_'):
        err(cid, 'serves nothing')
    if st not in ('ready', 'judged'):
        err(cid, 'a status other than ready and judged', st)
    if x.get('todo'):
        todo.append(cid)
    elif st == 'ready' and x.get('kind') in ('cli', 'prompt', 'hook', 'suite') and 'exit' not in want:
        default_exit.append(cid)
    if want.get('exit') == 2 and 'remedy' not in want:
        err(cid, 'exit 2 (a refusal) with no remedy')
    if st == 'judged':
        rubric, rule = x.get('rubric') or [], x.get('pass')
        if not rubric:
            err(cid, 'judged test with no rubric')
        if not (rule == 'all' or (isinstance(rule, int) and 1 <= rule <= max(len(rubric), 1))):
            err(cid, 'judged test with no pass rule ("all" or a number of criteria)', repr(rule))
    if 'within' in want and not (x.get('suite') is True or agent_run(x.get('run'))):
        err(cid, 'a timed case that is not suite-only ("suite": true, or an agent run)')
    if 'suite' in x and x['suite'] is not True:
        err(cid, '"suite" is true or absent', repr(x['suite']))
    for k in want:
        if k not in WANT_KEYS:
            err(cid, 'a want key the runner does not know', k)
    for step in x.get('setup') or []:
        for k in (step.get('env') or {}):
            if k == 'SE_CALLER' or k not in NAMED:
                err(cid, 'sets a variable no contract names', k)

print(f"{sum(n.values())} cases: {', '.join(f'{k} {v}' for k, v in sorted(n.items(), key=str))}; "
      f"ready with a todo (not written yet): {len(todo)}")
print(f'ready cli, prompt, hook and suite cases relying on the default exit 0: {len(default_exit)}')
print(f'errors: {len(errors)}')
for what, k in Counter(w for w, _ in errors).most_common():
    ids = [c for w, c in errors if w == what]
    print(f'  {k:3d}  {what}: ' + (' '.join(ids) if '-v' in sys.argv or len(ids) <= 6 else ' '.join(ids[:6]) + ' ...'))
if errors and '-v' not in sys.argv:
    print('(add -v to list every case)')
sys.exit(1 if errors else 0)
