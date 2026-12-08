"""E2 design evidence: state from commit trailers and the next step from the process model (DEC3, F5-F7, Q2 5 s).
Cheap medium: a Python sketch on a throwaway Git repository. Not the product.
Iteration 1: done = steps with an SE-Step trailer; next = first step in model order not done.
Iteration 2: next = first step whose inputs are all done (marked v2); resume = changed files of the open step.
Iteration 3 (Gate 6 review, finding 7; marked v3): the empty-repository case was switched off in iteration 2.
Switched on, `git log` failed on a repository with no commits. Now no commits = no steps done."""
import subprocess, tempfile, os, time, json
MODEL = {  # step: steps it needs (the process model, a DAG)
    'kickoff': [], '6.1': ['kickoff'], '6.2': ['6.1'], '6.3': ['6.2'], 'notes': [],
}
OWNS = {'6.1': ['ch6/contracts.json'], '6.2': ['ch6/designs/'], '6.3': ['ch6/chapter6.md'], 'kickoff': ['ch6/goals.md'], 'notes': ['notes/']}
def git(d, *a): return subprocess.run(['git', '-C', d, *a], capture_output=True, text=True, check=True).stdout
def checkpoint(d, step, path):
    p = os.path.join(d, path); os.makedirs(os.path.dirname(p), exist_ok=True); open(p, 'a').write('x\n')
    git(d, 'add', '-A'); git(d, 'commit', '-qm', f'step {step}\n\nSE-Step: {step}\nSE-Version: 7.2.0')

def state(d):
    has_commits = subprocess.run(['git', '-C', d, 'rev-parse', '-q', '--verify', 'HEAD'], capture_output=True).returncode == 0
    log = git(d, 'log', '--format=%(trailers:key=SE-Step,valueonly)') if has_commits else ''   # v3
    done = {l.strip() for l in log.splitlines() if l.strip()}
    ready = [s for s in MODEL if s not in done and all(n in done for n in MODEL[s])]      # v2
    changed = git(d, 'status', '--porcelain').split('\n')
    files = [l[3:] for l in changed if l]
    resume = {s: [f for f in files if any(f.startswith(o) for o in OWNS[s])] for s in ready}
    open_step = next((s for s in ready if resume[s]), None)
    return {'done': sorted(done), 'open': open_step, 'next': open_step or (ready[0] if ready else None), 'ready': ready}

d = tempfile.mkdtemp()
git(d, 'init', '-q'); git(d, 'config', 'user.email', 'se@example.invalid'); git(d, 'config', 'user.name', 'se')
print('empty    ', state(d))
checkpoint(d, 'kickoff', 'ch6/goals.md'); print('kickoff  ', state(d))
checkpoint(d, '6.1', 'ch6/contracts.json'); print('6.1 done ', state(d))
os.makedirs(os.path.join(d, 'ch6/designs')); open(os.path.join(d, 'ch6/designs/E6.json'), 'w').write('{}')
print('crash in 6.2 (file left, no commit):', state(d))
for i in range(300): checkpoint(d, 'notes' if i % 2 else 'kickoff', f'notes/n{i}.md')
t = time.time(); s = state(d); print(f'after 300 more commits: {time.time() - t:.3f} s for state (budget 5 s)')
