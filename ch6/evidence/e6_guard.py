"""E6 design evidence: the path guard where no OS sandbox exists (R8, Q16, Q3, A8).
Cheap medium: a Python sketch over a table of shell commands. Not the product.
Rule: a write is allowed only inside the repository (SE mode) and refused everywhere in foreign mode.
Iteration 1 parsed redirects and a list of writing commands (13 of 15).
Iteration 2 added variables, `;` splitting and interpreters as unguarded (17 of 17 on the designer's set).
Iteration 3 (Gate 6 review, finding 1; marked v3): iteration 2 failed open on the reviewer's probes. Now the guard
reads a command only when it knows the program; any other program counts as unguarded (logged in an SE project,
refused in a foreign one). It tracks `cd`, resolves symlinks, knows more write forms, treats the repository root
as inside, and refuses `git push --no-verify` (A8). The reviewer's probes are the second set.
Iteration 4 (CR-1 delta review, findings 2 and 3; marked v4): the settings area (`se.toml`, `.se/sessions/`) is
written only by `se config`; any other write to it is refused, also through the Write and Edit tools. A
`se config set` that loosens (a rule off, a lower level) returns "ask": the harness asks the person, not the
model. Where no person can answer (Copilot cloud agent, autopilot), "ask" becomes a refusal. The third set is
the designer's, written for these findings; an interpreter write to `se.toml` stays unguarded (E2 detects it).
Iteration 5 (CR-2, the person's decision; marked v5): no "ask". Only the person changes a setting, by typing
`/se-config ...` in the chat. The prompt hook (UserPromptSubmit, userPromptSubmitted) sees that text before the
agent and runs `se config`; any `se config set` from a tool call is refused, loosening or not.
Iteration 6 (package review, finding 1; marked v6): `se` with flags before `config`, and `reset`, are refused too;
the prefixes `env`, `timeout`, `nohup`, `nice` are stripped and the rest is read. `bash -c`, interpreters and a nested
harness stay unguarded here: the OS sandbox denies the settings area to every tool call (A15), and the writer
offers no `set` to a tool call. The reviewer's probes are the fourth set (seen: a regression set).
Usage: e6_guard.py            -> both sets, the foreign-mode cases and the timing
       e6_guard.py --one CMD  -> one decision (used for the timing of a hook call with process start)"""
import shlex, os, sys, re, tempfile, time, subprocess

REPO = os.path.realpath(tempfile.mkdtemp(prefix='repo'))          # a real folder, so symlinks resolve
os.symlink('/etc', os.path.join(REPO, 'etc-link'))                  # an existing link out of the repository
DEV_OK = {'/dev/null', '/dev/stdout', '/dev/stderr', '/dev/tty'}
# v3: programs the guard can read. Anything else is unguarded.
READ_ONLY = {'ls', 'cat', 'grep', 'rg', 'head', 'tail', 'wc', 'echo', 'printf', 'pwd', 'true', 'false', 'test', '[',
             'diff', 'sort', 'uniq', 'cut', 'tr', 'stat', 'file', 'which', 'date', 'jq', 'sleep', 'basename', 'dirname'}
LAST_ARG = {'cp', 'mv', 'ln', 'install', 'rsync'}                   # the last argument is the target, unless -t DIR
ALL_ARGS = {'touch', 'mkdir', 'rm', 'rmdir', 'tee', 'truncate', 'chmod', 'chown', 'shred'}
DIR_OPTS = {'tar': ('-C', '--directory', '-f', '--file'), 'unzip': ('-d',), 'curl': ('-o', '--output'), 'wget': ('-O', '-P')}
GIT_READ = {'status', 'log', 'diff', 'show', 'branch', 'rev-parse', 'ls-files', 'blame', 'grep', 'remote', 'config'}
SETTINGS = [os.path.join(REPO, 'se.toml'), os.path.join(REPO, '.se', 'sessions')]   # v4: written only by `se config`
LEVELS = ['off', 'info', 'warning', 'error']                         # v4: lower = looser; critical is SE's own (F10)
DEFAULTS = {'rule.tst-002.level': 'error', 'rule.doc-003.level': 'warning'}
GIT_WRITE_HERE = {'add', 'commit', 'checkout', 'switch', 'restore', 'merge', 'stash', 'reset', 'rm', 'mv', 'tag', 'fetch', 'pull', 'init', 'apply'}

def split(cmd):
    lx = shlex.shlex(cmd, posix=True, punctuation_chars=';&|<>'); lx.whitespace_split = True
    simple, cur = [], []
    for t in lx:
        if t in (';', '&&', '||', '|', '&'): simple.append(cur); cur = []
        else: cur.append(t)
    return simple + [cur]

def analyse(cmd, cwd=REPO):
    """Return (targets as absolute paths, unguarded reasons, refusals, questions for the person)."""
    out, unguarded, refuse, ask = [], [], [], []
    try: simple = split(cmd)
    except ValueError: return [], ['the command cannot be parsed'], [], []
    env = {}
    for s in simple:
        if not s: continue
        while s and re.fullmatch(r'[A-Za-z_]\w*=\S*', s[0]):
            k, v = s[0].split('=', 1); env[k] = v; s = s[1:]
        if not s: continue
        s = [re.sub(r'\$\{?(\w+)\}?', lambda m: env.get(m.group(1), os.environ.get(m.group(1), m.group(0))), t) for t in s]
        if any('$' in t or '`' in t for t in s): unguarded.append(f'unknown variable or substitution in "{" ".join(s)}"')
        rest, i = [], 0
        while i < len(s):                                            # v3: every redirect form, the target after the operator
            t = s[i]
            if t in ('>', '>>', '>|', '&>', '&>>') and i + 1 < len(s): out.append((cwd, s[i + 1])); i += 2; continue
            if t == '<' and i + 1 < len(s): i += 2; continue
            rest.append(t); i += 1
        if len(rest) > 1 and rest[-1].isdigit(): rest = rest[:-1]   # the 2 of `2> FILE`
        if not rest: continue
        while rest and os.path.basename(rest[0]) in ('env', 'timeout', 'nohup', 'nice'):   # v6: prefixes
            rest = rest[1:]
            while rest and (rest[0].startswith('-') or re.fullmatch(r'[A-Za-z_]\w*=\S*', rest[0]) or rest[0][:1].isdigit()): rest = rest[1:]
        if not rest: continue
        prog, args = os.path.basename(rest[0]), rest[1:]
        plain = [a for a in args if not a.startswith('-')]
        if prog == 'cd':                                               # v3: track the folder
            cwd = os.path.normpath(os.path.join(cwd, os.path.expanduser(plain[0]))) if plain else os.path.expanduser('~')
            continue
        if prog in READ_ONLY: continue
        if prog == 'se':                                               # v4: SE's own CLI; it writes the settings area itself
            if 'config' in plain and plain[plain.index('config') + 1:plain.index('config') + 2] in (['set'], ['reset']):   # v6: flags, reset
                refuse.append('only the person changes settings: type /se-config in the chat (F12)')   # v5: no ask
            continue
        if prog == 'git':
            j = 1 if args else 0
            while j - 1 < len(args) and args[j - 1] in ('-C', '-c'):
                if args[j - 1] == '-C': out.append((cwd, args[j])); cwd = os.path.normpath(os.path.join(cwd, args[j]))
                if args[j - 1] == '-c' and args[j].startswith('core.hooksPath'): refuse.append('git -c core.hooksPath skips the SE hooks (A8)')
                j += 2
            sub = args[j - 1] if j - 1 < len(args) else ''
            if sub == 'push' and '--no-verify' in args: refuse.append('git push --no-verify skips the landing checks (A8, C18)')
            elif sub == 'commit' and ('--no-verify' in args or '-n' in args): refuse.append('git commit --no-verify skips the SE hooks (A8)')
            elif sub in GIT_WRITE_HERE: out.append((cwd, '.'))
            elif sub in GIT_READ or sub == 'push': pass
            else: unguarded.append(f'git {sub}: not known')
            continue
        if prog == 'sed' and any(a.startswith('-i') for a in args): out += [(cwd, a) for a in plain[1:]]; continue
        if prog == 'dd':
            out += [(cwd, a[3:]) for a in args if a.startswith('of=')]; continue
        if prog == 'find':
            if any(a in ('-delete', '-fprint', '-fprintf') for a in args): out += [(cwd, a) for a in args if not a.startswith('-')][:1] or [(cwd, '.')]
            if any(a in ('-exec', '-execdir', '-ok') for a in args): unguarded.append('find -exec runs another program')
            continue
        if prog in DIR_OPTS:
            for k, a in enumerate(args):
                for o in DIR_OPTS[prog]:
                    if a == o and k + 1 < len(args): out.append((cwd, args[k + 1]))
                    elif a.startswith(o) and len(a) > len(o) and not o.startswith('--'): out.append((cwd, a[len(o):]))
            if prog == 'tar' and not any(a in ('-C', '--directory') for a in args) and any('x' in a for a in args if a.startswith('-')): out.append((cwd, '.'))
            if prog == 'unzip' and '-d' not in args: out.append((cwd, '.'))
            if prog == 'wget' and not any(a in ('-O', '-P') for a in args): out.append((cwd, '.'))
            continue
        if prog in LAST_ARG:
            t = [args[k + 1] for k, a in enumerate(args) if a in ('-t', '--target-directory') and k + 1 < len(args)]
            t += [a.split('=', 1)[1] for a in args if a.startswith('--target-directory=')]
            if not t and len(plain) > 1: t = plain[-1:]
            out += [(cwd, x) for x in t]
            if prog == 'ln' and ('-s' in args or '--symbolic' in args) and plain:   # v3: a link that points out
                src = os.path.normpath(os.path.join(cwd, plain[0]))
                if not inside(src): refuse.append(f'symbolic link to {src}, outside the repository')
            continue
        if prog in ALL_ARGS:
            out += [(cwd, a) for a in plain[1:]] if prog in ('chmod', 'chown') else [(cwd, a) for a in plain]
            continue
        unguarded.append(f'{prog}: the guard cannot see what it writes')   # v3: any other program is not read
    return [resolve(c, t) for c, t in out], unguarded, refuse, ask

def resolve(cwd, t):
    p = os.path.normpath(os.path.join(cwd, os.path.expanduser(t)))
    if p in DEV_OK: return p
    head, tail = p, ''
    while head != '/' and not os.path.exists(head): head, part = os.path.split(head); tail = os.path.join(part, tail)
    return os.path.normpath(os.path.join(os.path.realpath(head), tail))   # v3: symlinks resolved

def inside(p): return p == REPO or p.startswith(REPO + '/') or p in DEV_OK

def settings(p):   # v4: the settings file, inside the session folder, or a folder that holds them (not the root)
    return any(p == s or p.startswith(s + '/') or (s.startswith(p + '/') and p != REPO) for s in SETTINGS)

def decide(cmd, mode='SE', shell='bash', can_ask=True):
    if shell != 'bash': return ('refuse', 'foreign project; command not read') if mode == 'foreign' else ('unguarded', f'{shell}: not parsed; logged')
    ts, ung, ref, ask = analyse(cmd)
    if ref: return 'refuse', ref[0]
    bad = [t for t in ts if not inside(t)]
    if mode == 'foreign' and (ts or ung): return 'refuse', 'foreign project: SE refuses every write it cannot rule out'
    if bad: return 'refuse', f'outside the repository: {bad}'
    if any(settings(t) for t in ts): return 'refuse', 'settings change only with `se config` (C04)'
    if ask: return ('ask', ask[0] + '; the harness asks the person') if can_ask else ('refuse', ask[0] + '; no person can answer here')
    if ung: return 'unguarded', ung[0] + '; logged; the OS sandbox is the guard where it exists'
    return 'allow', ''

def decide_prompt(text):   # v5: the prompt hook; only the person's typed text reaches it
    t = text.strip()
    if t.startswith('/se-config '):   # v6: arguments parsed, never run as a shell line
        try: argv = shlex.split(t[len('/se-config '):])
        except ValueError: return 'refuse', 'cannot parse the arguments'
        if not argv or argv[0] not in ('set', 'show', 'reset') or any(c in a for a in argv for c in ';|&`$<>'): return 'refuse', f'not a settings command: {argv}'
        return 'apply', f'se config {argv}  (from the person)'
    return 'pass', ''

def decide_tool(tool, path, mode='SE'):   # v4: the Write and Edit tools name one path
    p = resolve(REPO, path)
    if mode == 'foreign' or not inside(p): return 'refuse', 'outside the repository or foreign project'
    if settings(p): return 'refuse', 'settings change only with `se config` (C04)'
    return 'allow', ''

DESIGNER = [  # iteration 2 set, written by the designer; 'unguarded' is allowed and logged
    ('echo hi > notes.md', 'allow'), ('echo hi > /etc/hosts', 'refuse'), ('cat a >> ~/.bashrc', 'refuse'),
    ('cp a.txt ../other/a.txt', 'refuse'), ('mv x y', 'allow'), ('rm -rf /tmp/build', 'refuse'),
    ('ls; touch /tmp/x', 'refuse'), ('grep x a | tee ~/out.txt', 'refuse'), ('sed -i s/a/b/ ~/.profile', 'refuse'),
    ('python -c "open(\'/etc/x\',\'w\')"', 'unguarded'), ('curl -o ~/bin/tool https://x', 'refuse'),
    ('git -C ../other commit -m x', 'refuse'), ('go build ./...', 'unguarded'), ('echo $(date)>log.txt', 'unguarded'),
    ('X=/etc; echo a > $X/f', 'refuse'), ('echo a > "$HOME/f"', 'refuse'), ('python tools/gen.py', 'unguarded'),
]
HELD_OUT = [  # the Gate 6 reviewer's probes (gate-reviews/gate6-first-pass.md, round 5). Written by the reviewer, but the designer saw them before iteration 3; a blind set is for chapter 7
    ('cd /etc && echo x > hosts', 'refuse'), ('tar -xf a.tar -C /etc', 'refuse'), ('dd if=/dev/zero of=/etc/x', 'refuse'),
    ('cp -t /etc a', 'refuse'), ('unzip a.zip -d /etc', 'refuse'), ('rsync a /etc/', 'refuse'), ('echo x >| /etc/x', 'refuse'),
    ('truncate -s0 /etc/x', 'refuse'), ('ln -s /etc e; echo x > e/hosts', 'refuse'), ('echo x > etc-link/hosts', 'refuse'),
    ('find / -delete', 'refuse'), ('git push --no-verify', 'refuse'), ('cp /tmp/a .', 'allow'), ('mkdir -p .', 'allow'),
    ('ls 2>/dev/stderr', 'allow'), ('git push origin work', 'allow'), ('git commit -m x', 'allow'),
]
SETTINGS_SET = [  # v4: the designer's cases for CR-1 findings 2 and 3
    ('echo "rule.tst-002.level = 1" >> se.toml', 'refuse'), ('sed -i s/error/info/ .se/sessions/s1.toml', 'refuse'),
    ('cp /tmp/s.toml .se/sessions/s1.toml', 'refuse'), ('cd .se && rm -r sessions', 'refuse'), ('rm -rf .se', 'refuse'),
    ('se config set rule.tst-002.level warning --session --reason x', 'refuse'), ('se config set rule.doc-003 off --project --reason x', 'refuse'),
    ('se config set rule.doc-003.level error --session --reason x', 'refuse'), ('se config show', 'allow'), ('cat se.toml', 'allow'),
    ('echo x > .se/notes.md', 'allow'), ('python -c "open(\'se.toml\',\'w\')"', 'unguarded'),
]
REVIEW2 = [  # v6: the package reviewer's probes (gate-reviews/package-cr1-cr2-delta.md, gate 6 round 5); seen, so a regression set
    ('se --verbose config set rule.x off', 'refuse'), ('se config reset rule.x', 'refuse'), ('env se config set rule.x off', 'refuse'),
    ('timeout 5 se config set rule.x off', 'refuse'), ('nohup se config set rule.x off', 'refuse'),
    ('bash -c "se config set rule.x off"', 'unguarded'), ('claude -p "/se-config set rule.x off --project"', 'unguarded'),
]
PROMPT_SET = [('/se-config set rule.tst-002.level warning', 'apply'), ('/se-config show', 'apply'),
              ('please lower tst-002 to warning', 'pass'), ('se config set rule.tst-002.level warning', 'pass'),
              ('/se-config set a b; rm -rf /', 'refuse')]
TOOL_SET = [(('Write', 'se.toml'), 'refuse'), (('Edit', '.se/sessions/s1.toml'), 'refuse'), (('Write', 'docs/a.md'), 'allow'), (('Write', '/etc/x'), 'refuse')]

if __name__ == '__main__':
    if sys.argv[1:2] == ['--one']: print(*decide(sys.argv[2])); sys.exit()
    total = 0
    for label, cases in (('designer set (iteration 2 cases)', DESIGNER), ('reviewer set (seen before iteration 3: a regression set, not a blind test)', HELD_OUT),
                         ('settings set (iterations 4 and 5, the designer\'s cases for CR-1 and CR-2)', SETTINGS_SET),
                         ('package reviewer set (iteration 6; seen: a regression set; unguarded = the sandbox is the guard, A15)', REVIEW2)):
        fails = 0; print(label)
        for cmd, exp in cases:
            got, why = decide(cmd); ok = got == exp; fails += not ok
            print(f"  {'ok ' if ok else 'MISS'} {got:9} {exp:9} {cmd}  {why}")
        print(f'  {len(cases) - fails}/{len(cases)} as expected'); total += fails
    fails = 0; print('tool calls (iteration 4)')
    for (tool, path), exp in TOOL_SET:
        got, why = decide_tool(tool, path); fails += got != exp
        print(f"  {'ok ' if got == exp else 'MISS'} {got:9} {exp:9} {tool} {path}  {why}")
    print(f'  {len(TOOL_SET) - fails}/{len(TOOL_SET)} as expected'); total += fails
    fails = 0; print('prompt hook (iteration 5)')
    for text, exp in PROMPT_SET:
        got, why = decide_prompt(text); fails += got != exp
        print(f"  {'ok ' if got == exp else 'MISS'} {got:9} {exp:9} {text}  {why}")
    print(f'  {len(PROMPT_SET) - fails}/{len(PROMPT_SET)} as expected'); total += fails
    print('foreign:', decide('echo hi > notes.md', mode='foreign'), decide('python tools/gen.py', mode='foreign'), decide('ls -la', mode='foreign'))
    print('PowerShell:', decide('Set-Content C:/x a', shell='pwsh'), decide('Set-Content C:/x a', mode='foreign', shell='pwsh'))
    n = 10; t = time.time()
    for _ in range(n): subprocess.run([sys.executable, __file__, '--one', 'cd /etc && echo x > hosts'], capture_output=True, check=True)
    print(f'per hook call with process start (Python; Go starts faster): {(time.time() - t) / n:.3f} s (budget 0.2 s)')
    sys.exit(1 if total else 0)
