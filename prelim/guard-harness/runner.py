"""runner.py: runs a probe program over a file of lines and gives the outcomes. A line whose reading does not end stops the
program (exit 7); then it goes on behind that line, and the lines after it with the same Form count as no answer too."""
import json, os, subprocess, sys, threading
H = os.path.dirname(os.path.abspath(__file__))
QUIET = ['bash', '/tmp/claude-0/s/380879927047/scratchpad/winfix/quiet.sh']
SLOTS = threading.Semaphore(4)


def run(prog, lines, world, tag, **env):
    """prog: what build.build gave. lines: a file. gives the list of outcomes, one per line."""
    exe, cwd, name = prog
    out = f'{H}/out/{name}.{tag}.jsonl'
    os.makedirs(H + '/out', exist_ok=True)
    open(out, 'w').close()
    skip = 0
    while True:
        with SLOTS:
            e = {'GF_IN': lines, 'GF_OUT': out, 'GF_WORLD': world, 'GF_SKIP': str(skip), **{k: str(v) for k, v in env.items()}}
            r = subprocess.run(QUIET + ['env'] + [f'{k}={v}' for k, v in e.items()] + ['timeout', '-k', '5', '900', exe],
                               cwd=cwd, stdin=subprocess.DEVNULL, capture_output=True, text=True)
        with open(out) as f:
            n = sum(1 for _ in f)
        if r.returncode == 0:
            break
        if r.returncode != 7 or n <= skip:
            sys.exit(f'runner.py: {name} {tag} ended with {r.returncode} after {n} lines:\n{(r.stdout + r.stderr)[-3000:]}')
        skip = n
        with open(lines) as f, open(out, 'a') as o:  # the next lines of the same form do not end either: only their act differs
            ls = f.readlines()
            g = json.loads(ls[n - 1]).get('Form')
            while g is not None and skip < len(ls) and json.loads(ls[skip]).get('Form') == g:
                o.write(json.dumps({'I': json.loads(ls[skip])['I'], 'None': True, 'Rules': None, 'Us': 0, 'Wall': 0, 'Lookups': 0, 'Copied': True}) + '\n')
                skip += 1
    return [json.loads(x) for x in open(out)]


def together(jobs):
    """runs the functions side by side and gives their values."""
    got, bad = [None] * len(jobs), []

    def one(i, j):
        try:
            got[i] = j()
        except BaseException as x:
            bad.append(x)
    ts = [threading.Thread(target=one, args=x) for x in enumerate(jobs)]
    [t.start() for t in ts]
    [t.join() for t in ts]
    if bad:
        raise bad[0]
    return got
