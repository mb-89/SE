"""oracle.py: asks the real bash where the act of each form of the table runs, and keeps it in places.json. forms.py calls it; only a form that
is new is run. A form runs in each world that can matter to it: its programs succeed or fail, x is there or not, the variables have a value or not."""
import itertools, json, os, re, subprocess, sys
H = os.path.dirname(os.path.abspath(__file__))
KEPT = H + '/places.json'


def worlds(form):
    xs = ['', 'dir', 'file'] if re.search(r'-[dfe] (/other/)?x\b|cat x|\bcd x\b', form) else ['']
    vs = ['', '/w/proj', '/other'] if re.search(r'\$\{?(X|R|CI)\b', form) and not re.search(r'\bX=/', form) else ['']
    return [dict(ok=o, x=x, var=v) for o, x, v in itertools.product((True, False), xs, vs)]


def places(forms):
    """gives form -> {places, ran: how many worlds ran the act, worlds, late: worlds that did not end}"""
    kept = json.load(open(KEPT)) if os.path.exists(KEPT) else {}
    new = [f for f in dict.fromkeys(forms) if f not in kept]
    if new:
        jobs = [dict(id=[i, k], line=f.replace('%s', 'act'), **w) for i, f in enumerate(new) for k, w in enumerate(worlds(f))]
        os.makedirs(H + '/out', exist_ok=True)
        ps = []
        for n in range(4):
            a, b = f'{H}/out/cell.{n}.in', f'{H}/out/cell.{n}.out'
            open(a, 'w').write(''.join(json.dumps(j) + '\n' for j in jobs[n::4]))
            ps.append((b, subprocess.Popen(['timeout', '-k', '5', '580', 'unshare', '--mount', '--net', '--ipc', sys.executable, '-I', H + '/cell.py', a, b], stdin=subprocess.DEVNULL, stderr=subprocess.PIPE, text=True)))
        got = {}
        for b, p in ps:
            err = p.communicate()[1]
            if p.returncode:
                sys.exit(f'oracle.py: a cell ended with {p.returncode}: {err[-2000:]}')
            for l in open(b):
                r = json.loads(l)
                got.setdefault(r['id'][0], []).append(r)
        for i, rs in got.items():
            kept[new[i]] = dict(var=any(w['var'] for w in worlds(new[i])), places=sorted({re.sub(r'/tmp\.\w{10}', '/tmp.*', p) for r in rs for p in r['places']}), ran=sum(bool(r['places']) for r in rs), worlds=len(rs), late=sum(r['end'] == 124 for r in rs), err=next((r['err'] for r in rs if r['err'] and not r['places']), ''))
        json.dump(kept, open(KEPT, 'w'), indent=1)
    return kept
