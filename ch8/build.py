#!/usr/bin/env python3
"""Chapter 8 bootstrap build tool (8.2 step 5: until SE lands its own items). Throw-away: `se land` replaces it.

An item is the ready cases of one source (contract or element) in one wave. Its state comes only from the tests:
an item is done when its cases pass in memory on the default branch. Nothing else keeps a state.

Usage:
  build.py status [--wave N]   per item: ready cases and how many pass on this tree; the next item to build
  build.py brief ITEM          the worker's brief for ITEM (e.g. w1-C04): cases, design, contracts, paths it may write
  build.py land BRANCH         8.2: fetch the remote's default branch, merge it into BRANCH in a temporary tree, check it,
                               and move the default branch only when every check passes; then push (refused if
                               another worker landed first: run it again)
Default branch: concept-research (the only branch this run may push)."""
import json, glob, os, re, subprocess, sys, tempfile, shutil
from collections import defaultdict

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
MAIN = 'concept-research'
# Where each element's Go code lives. E4 also owns the wiring in app/ (the CLI is generated from the registry).
PKG = {'E1': ['se/internal/install/'], 'E2': ['se/internal/state/'], 'E3': ['se/internal/guidance/'],
       'E4': ['se/internal/cli/', 'se/internal/app/', 'se/cmd/se/'], 'E5': ['se/internal/delegate/'],
       'E6': ['se/internal/checks/'], 'E7': ['se/internal/testsel/'], 'E8': ['se/internal/land/'],
       'E9': ['se/internal/learn/'], 'E10': ['se/internal/io/']}
FIXED = ['se/tests/cases/', 'se/tests/events/', 'ch6/contracts.py', 'ch6/contracts.json', 'ch6/designs.py', 'ch6/designs.json']

def sh(cmd, cwd=ROOT, check=True, env=None):
    r = subprocess.run(cmd, cwd=cwd, shell=True, capture_output=True, text=True, env={**os.environ, **(env or {})})
    if check and r.returncode: sys.exit(f'failed: {cmd}\n{r.stdout[-3000:]}\n{r.stderr[-3000:]}')
    return r

def cases(root=ROOT):
    out = []
    for f in sorted(glob.glob(os.path.join(root, 'se/tests/cases/*.json'))):
        for c in json.load(open(f)):
            if c.get('status') == 'ready': out.append(c)
    return out

def results(root=ROOT):
    """Runs every ready case in memory, and the real-only cases in real mode; returns {case id: True/False}."""
    res = run(root, '')
    ro = [c for c in cases(root) if c.get('real_only')]
    if ro:
        srcs = ','.join(sorted({c['id'].split('.')[0] for c in ro}))
        real = run(root, f'SE_MODE=real SE_CASES={srcs} ')
        res.update({c['id']: real.get(c['id'], False) for c in ro})
    return res

def run(root, env):
    r = sh(env + 'go test ./tests/ -run TestCases -count=1 -json', cwd=os.path.join(root, 'se'), check=False)
    res = {}
    for line in r.stdout.splitlines():
        try: e = json.loads(line)
        except ValueError: continue
        t = e.get('Test', '')
        if t.startswith('TestCases/') and e.get('Action') in ('pass', 'fail', 'skip'):
            res[t.split('/', 1)[1]] = e['Action'] == 'pass'
    if not res and r.returncode: sys.exit('the runner did not run:\n' + r.stdout[-2000:] + r.stderr[-2000:])
    return res

def items(cs):
    it = defaultdict(list)
    for c in cs: it[f"w{c.get('wave', 0)}-{c['id'].split('.')[0]}"].append(c)
    return dict(sorted(it.items(), key=lambda kv: (int(kv[0][1:].split('-')[0]), kv[0])))

def owner(src):
    C = json.load(open(os.path.join(ROOT, 'ch6/contracts.json')))['contracts']
    if src in C: return C[src]['owner'].split()[0]
    return src if re.fullmatch(r'E\d+', src) else None

def status(wave=None):
    cs = cases(); res = results(); nxt = None
    for name, cl in items(cs).items():
        if wave and not name.startswith(f'w{wave}-'): continue
        ok = sum(res.get(c['id'], False) for c in cl)
        mark = 'done' if ok == len(cl) else 'open'
        if mark == 'open' and not nxt: nxt = name
        print(f'{name:12} {ok:3}/{len(cl):<3} {mark}')
    print('next:', nxt or 'none')

def brief(name):
    cl = items(cases())[name]
    src = name.split('-', 1)[1]; el = owner(src)
    D = json.load(open(os.path.join(ROOT, 'ch6/designs.json')))['designs']
    dk = next((k for k in D if k.split()[0] == el), None)
    print(f'# Item {name}\n\nCases (se/tests/cases/{src}.json): ' + ', '.join(c['id'] for c in cl))
    if el: print(f'Element: {dk}; design page ch6/pages/{el}.html; data ch6/designs.json["{dk}"]')
    else: print(f'Use case {src}: no single element; ch6/pages/ of the elements below')
    if dk: print('Contracts it offers:', ', '.join(D[dk]['offers']), '; uses:', ', '.join(D[dk]['uses']))
    need = sorted({e for c in cl for e in c.get('needs', [])} | ({el} if el else set()), key=lambda e: int(e[1:]))
    print('Elements its cases cross:', ', '.join(need))
    print('Paths it may write:', ', '.join(p for e in need for p in PKG.get(e, [])) + ' (the packages of those elements; se/internal/app/ wires the commands)')
    print(f'Run its tests: cd se && SE_CASES={src} go test ./tests/ -run TestCases -count=1')
    print('Never change: ' + ', '.join(FIXED))

def land(branch):
    # Several workers land from their own clones: start from the remote's default branch.
    sh(f'git fetch -q origin {MAIN}')
    if sh('git rev-parse --abbrev-ref HEAD').stdout.strip() != MAIN or sh('git status --porcelain -- se').stdout.strip():
        sys.exit(f'refused: the main tree is not a clean {MAIN}; remedy: commit, then git checkout {MAIN}')
    sh(f'git merge -q --ff-only origin/{MAIN}')
    base = sh(f'git rev-parse {MAIN}').stdout.strip()
    tmp = tempfile.mkdtemp(prefix='land-')
    try:
        sh(f'git worktree add --detach {tmp} {branch}')
        if sh(f'git merge --no-edit {MAIN}', cwd=tmp, check=False).returncode:
            sys.exit(f'refused: {branch} does not merge with {MAIN}; remedy: merge it in the worker tree')
        changed = sh(f'git diff --name-only {base} HEAD', cwd=tmp).stdout.split()
        bad = [p for p in changed if any(p.startswith(f) for f in FIXED)]
        if bad: sys.exit('refused: a test, contract or design changed: ' + ', '.join(bad) + '; remedy: a change request (8.4)')
        sh('gofmt -l . | (! grep .)', cwd=os.path.join(tmp, 'se'))
        sh('go vet ./...', cwd=os.path.join(tmp, 'se'))
        # The case runner may be red for later items; every other package must pass.
        other = sh('go test $(go list ./... | grep -v /tests$)', cwd=os.path.join(tmp, 'se'), check=False)
        if other.returncode: sys.exit('refused: a package test fails\n' + other.stdout[-3000:])
        scan = os.path.join(ROOT, 'ch8/blockscan.sh')
        if os.path.exists(scan):
            b = sh(f'bash {scan} {tmp}/se', check=False)
            if b.returncode: sys.exit('refused: a block-list use outside its module (F38)\n' + b.stdout[-2000:])
        if sh('git rev-parse HEAD').stdout.strip() != base or sh('git status --porcelain -- se').stdout.strip():
            sys.exit(f'refused: the main tree is not a clean {MAIN}; remedy: commit or check out {MAIN} there')
        before, after = results(ROOT), results(tmp)
        lost = sorted(i for i, ok in before.items() if ok and not after.get(i))
        if lost: sys.exit('refused: cases that passed now fail: ' + ', '.join(lost))
        gained = sorted(i for i, ok in after.items() if ok and not before.get(i))
        head = sh('git rev-parse HEAD', cwd=tmp).stdout.strip()
        sh(f'git merge --ff-only {head}')
        if sh(f'git push -q origin {MAIN}', check=False).returncode:
            sh(f'git reset -q --keep {base}')
            sys.exit(f'refused: another worker landed first; remedy: run build.py land {branch} again')
        print(f'landed {head[:8]} on {MAIN}; new passing cases: {len(gained)} ({", ".join(gained[:20])})')
    finally:
        sh(f'git worktree remove --force {tmp}', check=False); shutil.rmtree(tmp, ignore_errors=True)

if __name__ == '__main__':
    a = sys.argv[1:]
    if not a: sys.exit(__doc__)
    if a[0] == 'status': status(a[2] if a[1:2] == ['--wave'] else None)
    elif a[0] == 'brief': brief(a[1])
    elif a[0] == 'land': land(a[1])
    else: sys.exit(__doc__)
