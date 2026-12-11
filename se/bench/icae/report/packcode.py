# Packs, per result folder, the files each run's agent wrote and ICAE's _eval JSON files into agent-code-and-eval.tar.xz.
# Usage: python3 packcode.py <result folder> <ledger>... ; rows need task, arm, repeat (optional) and append_id.
import json, os, sys, tarfile, io, re
R = '/home/user/bench/ICAE-EVAL/results'
SKIP_DIRS = {'node_modules', '__pycache__', '.venv', 'venv', 'env', 'vendor', 'site-packages', 'dist', 'build', 'target',
             '.mypy_cache', '.pytest_cache', '.cache', 'wheels', 'wheelhouse', '.tox', '.eggs', 'stdout', '.git', 'pkg', 'bin', 'obj', '.gocache', 'gocache', '.gomodcache', 'gomodcache', 'go-build', '.build', '.bin', '.gopath', 'gopath', 'go-mod-cache', '.go', '.deps', '_vendor', 'third_party'}
SKIP_EXT = re.compile(r'\.(whl|tar|gz|tgz|zip|xz|bz2|so|a|o|pyc|pyo|exe|dll|jar|class|bin|egg)$', re.I)
START = {'start.md'}
MAXF = 512 * 1024
folder, ledgers = sys.argv[1], sys.argv[2:]
out = os.path.join(folder, 'agent-code-and-eval.tar.xz')
skipped = []; n = 0
with tarfile.open(out, 'w:xz', preset=9) as tf:
    for lp in ledgers:
        tag = os.path.basename(lp).replace('.jsonl', '')
        for l in open(lp):
            e = json.loads(l)
            name = f"{e['task'].replace('@', '_')}-{e['arm']}" + (f"-r{e['repeat']}" if 'repeat' in e and 'stage2' in folder else '')
            if tag != 'ledger': name += '-' + ('1st' if 'pilot-1' in e.get('run', '') and e['arm'] == 'se' else tag.replace('ledger-', ''))
            ws = f"{R}/{e['append_id']}/{e['task']}"
            if not os.path.isdir(ws): skipped.append((name, 'no workspace')); continue
            for root, dirs, files in os.walk(ws):
                dirs[:] = [d for d in dirs if d not in SKIP_DIRS and not d.endswith('.egg-info')]
                for fn in files:
                    p = os.path.join(root, fn); rel = os.path.relpath(p, ws)
                    if rel in START or SKIP_EXT.search(fn) or os.path.islink(p): continue
                    if rel.startswith('rcb_tests/stdout'): continue
                    if os.path.getsize(p) > MAXF: skipped.append((name, rel, os.path.getsize(p))); continue
                    with open(p, 'rb') as fh:
                        head = fh.read(4096)
                    if b'\0' in head: continue  # binary
                    tf.add(p, arcname=f"{name}/code/{rel}"); n += 1
            ev = f"{R}/{e['append_id']}/_eval/{e['task']}"
            for fn in ('objective.json', 'structural.json', 'subjective.json'):
                if os.path.exists(f'{ev}/{fn}'): tf.add(f'{ev}/{fn}', arcname=f'{name}/eval/{fn}')
print(out, n, 'files', round(os.path.getsize(out) / 1e6, 1), 'MB; skipped', len(skipped))
json.dump(skipped, open(os.path.join(folder, 'agent-code-skipped.json'), 'w'), indent=1)
