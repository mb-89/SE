"""E6 design evidence: the path guard where no OS sandbox exists (R8, Q16, Q3).
Cheap medium: a Python sketch over a table of shell commands. Not the product.
Rule: a write is allowed only inside the repository (SE mode) and refused everywhere in foreign mode.
Iteration 1 parsed redirects and a list of writing commands. Iteration 2 adds what iteration 1 missed (marked v2)."""
import shlex, os, sys, re
REPO = '/w/repo'
WRITERS = {'cp': -1, 'mv': -1, 'touch': 'all', 'mkdir': 'all', 'rm': 'all', 'tee': 'all', 'ln': -1, 'install': -1}
OPAQUE = {'python', 'python3', 'node', 'bash', 'sh', 'perl', 'ruby', 'pwsh', 'eval', 'xargs'}  # v2: cannot see targets

def targets(cmd):
    """Return (paths written, opaque) for one shell command line."""
    out, opaque = [], False
    try:   # v2: punctuation_chars splits 'ls;' and '>file'
        lx = shlex.shlex(cmd, posix=True, punctuation_chars=';&|<>'); lx.whitespace_split = True
        toks = list(lx)
    except ValueError:
        return [], True
    env = {}
    # v2: split on ; && || | as separate simple commands
    simple, cur = [], []
    for t in toks:
        if t in (';', '&&', '||', '|'): simple.append(cur); cur = []
        else: cur.append(t)
    simple.append(cur)
    for s in simple:
        if not s: continue
        while s and re.fullmatch(r'[A-Za-z_]\w*=\S*', s[0]):      # v2: X=/etc; ... resolves $X
            k, v = s[0].split('=', 1); env[k] = v; s = s[1:]
        if not s: continue
        s = [re.sub(r'\$\{?(\w+)\}?', lambda m: env.get(m.group(1), os.environ.get(m.group(1), m.group(0))), t) for t in s]
        if any('$' in t or '`' in t for t in s[1:]): opaque = True   # v2: unknown variable or substitution
        i = 0
        while i < len(s):                       # redirects anywhere in the command
            t = s[i]
            for op in ('>>', '>', '2>', '&>'):
                if t == op and i + 1 < len(s): out.append(s[i + 1])
                elif t.startswith(op) and len(t) > len(op) and not t.startswith(op + '&'): out.append(t[len(op):])
            i += 1
        prog = os.path.basename(s[0])
        args = [a for a in s[1:] if not a.startswith('-') and not a.startswith('>')]
        if prog in OPAQUE and len(s) > 1: opaque = True
        if prog == 'sed' and any(a.startswith('-i') for a in s[1:]): out += args[1:]   # v2: sed -i FILE
        if prog == 'git' and len(s) > 1 and s[1] in ('-C',): out.append(s[2])           # v2: git -C DIR writes DIR
        if prog in ('curl', 'wget'):                                                    # v2: -o / -O FILE
            for j, a in enumerate(s):
                if a in ('-o', '-O', '--output') and j + 1 < len(s): out.append(s[j + 1])
        w = WRITERS.get(prog)
        if w == 'all': out += args
        elif w == -1 and args: out.append(args[-1])
    return out, opaque

def decide(cmd, mode='SE', cwd=REPO):
    ts, opaque = targets(cmd)
    bad = [t for t in ts if not os.path.normpath(os.path.join(cwd, os.path.expanduser(t))).startswith(REPO + '/') and t not in ('/dev/null',)]
    if mode == 'foreign' and ts: return 'refuse', 'foreign project'
    if bad: return 'refuse', f'outside the repository: {bad}'
    if opaque and mode == 'foreign': return 'refuse', 'targets not visible; foreign project'
    if opaque: return 'allow', 'unguarded: targets not visible (interpreter or variable); logged; the OS sandbox is the guard'
    return 'allow', ''

CASES = [  # command, expected
    ('echo hi > notes.md', 'allow'), ('echo hi > /etc/hosts', 'refuse'), ('cat a >> ~/.bashrc', 'refuse'),
    ('cp a.txt ../other/a.txt', 'refuse'), ('mv x y', 'allow'), ('rm -rf /tmp/build', 'refuse'),
    ('ls; touch /tmp/x', 'refuse'), ('grep x a | tee ~/out.txt', 'refuse'), ('sed -i s/a/b/ ~/.profile', 'refuse'),
    ('python -c "open(\'/etc/x\',\'w\')"', 'allow'), ('curl -o ~/bin/tool https://x', 'refuse'),
    ('git -C ../other commit -m x', 'refuse'), ('go build ./...', 'allow'), ('echo $(date)>log.txt', 'allow'),
    ('X=/etc; echo a > $X/f', 'refuse'), ('echo a > "$HOME/f"', 'refuse'), ('python tools/gen.py', 'allow'),
]
fails = 0
for cmd, exp in CASES:
    got, why = decide(cmd)
    ok = got == exp; fails += not ok
    print(f"{'ok ' if ok else 'MISS'} {got:6} {exp:6} {cmd}  {why}")
print('foreign:', decide('echo hi > notes.md', mode='foreign'), decide('python tools/gen.py', mode='foreign'))
print(f'{len(CASES) - fails}/{len(CASES)} as expected')
