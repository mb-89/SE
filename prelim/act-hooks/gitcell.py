# serves: F26
"""gitcell.py JOBS OUT: runs lines with a real git in a cell (see cell.py), once without and once with the hooks, and says what moved.
A job: {id, line, kind, branch, ok, x, var}. kind: '' or 'force' (the remote branch has another commit)."""
import json, os, shutil, subprocess, sys
R, H = '/mnt', os.path.dirname(os.path.abspath(__file__))
sh = lambda *a, **k: subprocess.run(a, check=True, **k)
sh('mount', '--make-rprivate', '/')
JOBS = [json.loads(l) for l in open(sys.argv[1])]
OUT = open(sys.argv[2], 'w')
sh('mount', '-t', 'tmpfs', '-o', 'size=400m,mode=755', 'cell', R)
for d in ('usr', 'proc', 'dev', 'etc', 'stub', 'tmp', 'w', 'other', 'home', 'log', 'srv', 'hooks'):
    os.mkdir(f'{R}/{d}')
sh('mount', '--bind', '/usr', R + '/usr')
sh('mount', '-o', 'remount,bind,ro', R + '/usr')
for d in ('bin', 'lib', 'lib64', 'sbin'):
    os.symlink('usr/' + d, f'{R}/{d}')
shutil.copy('/etc/ld.so.cache', R + '/etc')
open(R + '/etc/passwd', 'w').write('root:x:0:0::/:/bin/sh\nnobody:x:65534:65534::/home/p:/bin/bash\n')
open(R + '/etc/gitconfig', 'w').write('[user]\n name=t\n email=t@example.com\n[safe]\n directory=*\n[init]\n defaultBranch=main\n[protocol "file"]\n allow=always\n[advice]\n detachedHead=false\n[url "/srv/e/"]\n insteadOf=https://e.com/\n')
for d in ('null', 'zero', 'urandom'):
    open(f'{R}/dev/{d}', 'w').close()
    sh('mount', '--bind', '/dev/' + d, f'{R}/dev/{d}')
os.symlink('/proc/self/fd', R + '/dev/fd')
for n in os.listdir(H + '/hooks'):
    shutil.copy(f'{H}/hooks/{n}', f'{R}/hooks/{n}')
    os.chmod(f'{R}/hooks/{n}', 0o755)


def stub(name, text):
    with open(f'{R}/stub/{name}', 'w') as f:
        f.write('#!/bin/sh\n' + text)
    os.chmod(f'{R}/stub/{name}', 0o755)


stub('sleep', 'exit 0\n')
END = '[ -n "$OK" ]\n'
for n in 'make npm npx node go curl wget kubectl'.split():
    stub(n, END)
stub('ls', '[ -n "$OK" ] || exit 2\necho a\necho b\n')
stub('grep', '[ -n "$OK" ]\n')
stub('git', 'case "$1" in push|commit|merge|clone|init|worktree|rev-parse) exec /usr/bin/git "$@";; esac\n[ -n "$OK" ] || exit 1\nexec /usr/bin/git "$@"\n')
stub('gh', 'if [ "$1 $2" = "repo clone" ]; then exec /usr/bin/git clone -q /srv/e/x.git "$4"; fi\n' + END)
stub('python3', 'if [ "$1 $2" = "-m venv" ]; then mkdir -p "$3"; exit 0; fi\n' + END)
stub('tar', 'while [ $# -gt 0 ]; do if [ "$1" = -C ] && [ "$2" = /tmp/se ]; then mkdir -p /tmp/se/new /tmp/se/missing; exit 0; fi; shift; done\n' + END)
open(R + '/first', 'w').write('''$SIG{ALRM} = sub { exit 124 }; alarm 10;
my $p = fork; if (!$p) { exec "/usr/bin/bash", "-c", 'ulimit -u 400; ulimit -v 2000000; ulimit -t 5; cd /w/proj; unset OLDPWD; exec setpriv --reuid 65534 --regid 65534 --clear-groups bash -c "$LINE"'; }
my $end = 0; while ((my $q = wait) != -1) { $end = $? >> 8 if $q == $p; } exit $end;
''')
GE = {'PATH': '/usr/bin:/bin', 'HOME': '/home/p', 'GIT_AUTHOR_DATE': '1700000000 +0000', 'GIT_COMMITTER_DATE': '1700000000 +0000', 'LC_ALL': 'C'}


def inside(script):
    sh('/usr/sbin/chroot', R, '/bin/sh', '-ec', script, env=GE, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)


FOLDERS = [d for d in json.load(open(H + '/world-forms.json'))['Folders'] if d != '/']
for d in FOLDERS:
    os.makedirs(R + d, exist_ok=True)
inside('''
for r in x a b; do git init -q --bare /srv/e/$r.git; git init -q /tmp/t; cd /tmp/t; mkdir -p a sub docs; echo $r > a/f; echo 1 > build.js; git add -A; git commit -qm $r; git push -q /srv/e/$r.git main; cd /; rm -rf /tmp/t; done
cp -a /srv/e/x.git /srv/e/x; cp -a /srv/e/a.git /srv/e/a; cp -a /srv/e/b.git /srv/e/b
git init -q --bare /srv/remote.git
cd /w/proj; for d in $(find . -type d -not -path '*/.git*' -not -name .); do echo k > $d/keep; done
printf 'project:\\n  name: proj\\n' > se.yaml; echo a > a.txt; echo a > a.md; printf '.se/\\n' > .gitignore
git init -q; git add -A; git commit -qm one; git branch -M main; echo main > .git/se-project; git remote add origin /srv/remote.git; git push -q -u origin main
echo two > two.txt; git add two.txt; git commit -qm two
git checkout -q -b w2; echo w > w.txt; git add w.txt; git commit -qm w2; git checkout -q main
git checkout -q -b work/x; git push -q -u origin work/x; echo n > n.txt; git add n.txt; git commit -qm n; echo change > a.txt; git add a.txt
''')
T = R + '/template'
os.mkdir(T)
for k, extra in (('work/x', ''), ('main', 'cd /w/proj; git stash -q; git checkout -q main; git merge -q --ff-only origin/main 2>/dev/null; git stash pop -q || true; git add -A'),
                 ('merge', 'cd /w/proj; git reset -q --hard; git checkout -q main'),
                 ('force', 'cd /w/proj; git checkout -q -f work/x; git clone -q -b work/x /srv/remote.git /tmp/o; cd /tmp/o; echo other > o.txt; git add o.txt; git commit -qm other; git push -q origin work/x; cd /w/proj; git fetch -q; rm -rf /tmp/o')):
    if extra:
        inside(extra)
    d = f'{T}/{k.replace("/", "_")}'
    os.mkdir(d)
    for x in ('w', 'srv', 'tmp', 'other', 'home'):
        sh('cp', '-a', f'{R}/{x}', d)
        sh('chown', '-R', '65534:65534', f'{d}/{x}')
    if k in ('main', 'merge'):  # the last one begins from the first again
        for x in ('w', 'srv'):
            shutil.rmtree(f'{R}/{x}')
            sh('cp', '-a', f'{T}/work_x/{x}', R)


def refs(path):
    r = subprocess.run(['/usr/bin/git', '-c', 'safe.directory=*', '--git-dir', path, 'for-each-ref', '--format=%(refname) %(objectname)'], capture_output=True, text=True)
    return dict(l.split(' ') for l in r.stdout.split('\n') if l)


def state():
    got = {}
    for top in ('/srv', '/w', '/tmp', '/other', '/home'):
        for p, ds, fs in os.walk(R + top):
            if 'HEAD' in fs and 'objects' in ds:
                got[p[len(R):]] = refs(p)
                ds[:] = []
            else:
                ds[:] = [d for d in ds if d not in ('keep',)]
    return got


def run(j, hooks):
    for d in ('w', 'srv', 'other', 'home', 'tmp', 'log'):
        shutil.rmtree(f'{R}/{d}', ignore_errors=True)
    t = f'{T}/' + (j['kind'] or j['branch'].replace('/', '_'))
    sh('cp', '-a', *[f'{t}/{x}' for x in ('w', 'srv', 'tmp', 'other', 'home')], R)
    os.makedirs(R + '/log')
    os.chown(R + '/log', 65534, 65534)
    for d in ('/w/proj/x', '/other/x'):
        if j['x'] == 'dir':
            os.mkdir(R + d)
            os.chown(R + d, 65534, 65534)
        elif j['x'] == 'file':
            open(R + d, 'w').close()
    env = dict(GE, PATH='/stub:/usr/bin:/bin', TMPDIR='/tmp/se', LINE=j['line'], GIT_TERMINAL_PROMPT='0', GIT_EDITOR='true')
    if j['ok']:
        env['OK'] = '1'
    if j['var']:
        env.update(X=j['var'], R=j['var'], CI=j['var'])
    env['CLAUDECODE'] = '1'
    if hooks:
        env.update(GIT_CONFIG_COUNT='1', GIT_CONFIG_KEY_0='core.hooksPath', GIT_CONFIG_VALUE_0='/hooks', SE_HOOK_LOG='/log/verdict')
    try:
        r = subprocess.run(['unshare', '--pid', '--fork', '--kill-child', '--mount-proc=' + R + '/proc', '/usr/sbin/chroot', R, '/usr/bin/perl', '/first'], env=env, stdin=subprocess.DEVNULL, capture_output=True, timeout=30)
        end, err = r.returncode, (r.stdout + r.stderr).decode(errors='replace')
    except subprocess.TimeoutExpired:
        end, err = 124, ''
    said = open(R + '/log/verdict').read().split('\n')[:-1] if os.path.exists(R + '/log/verdict') else []
    return state(), said, end, err[-400:]


start = {}
for j in JOBS:
    k = j['kind'] or j['branch']
    if k not in start:
        run(dict(j, line='true'), False)
        start[k] = state()
    (a, _, e1, t1), (b, said, e2, t2) = run(j, False), run(j, True)

    def moved(s):
        out = []
        for repo in sorted(set(s) | set(start[k])):
            x, y = start[k].get(repo, {}), s.get(repo, {})
            out += [f'{repo} {r}' for r in sorted(set(x) | set(y)) if x.get(r) != y.get(r)]
        return out
    OUT.write(json.dumps(dict(id=j['id'], off=moved(a), on=moved(b), said=said, end=[e1, e2], err=[t1, t2])) + '\n')
    OUT.flush()
