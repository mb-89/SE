"""cell.py JOBS OUT: runs lines in the real bash, in a cell of its own: mount, net and process namespaces, a root on a tmpfs, the user
nobody, at most 400 processes, 5 s and 1 GB for each line. The act of a line is the program `act`, which writes only the folder it runs in.
oracle.py starts it. A job: {id, line, ok, x, var}. ok: the programs (make, ls, npm ...) succeed. x: '', 'dir' or 'file', what the
names x are. var: the value of the variables X, R and CI, '' for none."""
import json, os, shutil, subprocess, sys
R = '/mnt'
sh = lambda *a: subprocess.run(a, check=True)
sh('mount', '--make-rprivate', '/')
JOBS = [json.loads(l) for l in open(sys.argv[1])]
OUT = open(sys.argv[2], 'w')
sh('mount', '-t', 'tmpfs', '-o', 'size=200m,mode=755', 'cell', R)
for d in ('usr', 'proc', 'dev', 'etc', 'stub', 'tmp', 'w', 'other', 'home', 'log'):
    os.mkdir(f'{R}/{d}')
sh('mount', '--bind', '/usr', R + '/usr')
sh('mount', '-o', 'remount,bind,ro', R + '/usr')
for d in ('bin', 'lib', 'lib64', 'sbin'):
    os.symlink('usr/' + d, f'{R}/{d}')
shutil.copy('/etc/ld.so.cache', R + '/etc')
open(R + '/etc/passwd', 'w').write('root:x:0:0::/:/bin/sh\nnobody:x:65534:65534::/home/p:/bin/bash\n')
for d in ('null', 'zero', 'urandom'):
    open(f'{R}/dev/{d}', 'w').close()
    sh('mount', '--bind', '/dev/' + d, f'{R}/dev/{d}')
os.symlink('/proc/self/fd', R + '/dev/fd')


def stub(name, text):
    with open(f'{R}/stub/{name}', 'w') as f:
        f.write('#!/bin/sh\n' + text)
    os.chmod(f'{R}/stub/{name}', 0o755)


stub('act', 'pwd -P >> /log/places\n')
stub('sleep', 'exit 0\n')
END = '[ -n "$OK" ]\n'
for n in 'make npm npx node go curl wget kubectl'.split():
    stub(n, END)
stub('ls', '[ -n "$OK" ] || exit 2\necho a\necho b\n')
stub('grep', '[ -n "$OK" ]\n')
LAST = 'last=; for a in "$@"; do case $a in -*|http*|HEAD|origin/*|o/r) ;; *) last=$a;; esac; done\n'
stub('git', LAST + 'case "$1 $2" in clone*|"worktree add") mkdir -p "$last"; echo made; exit 0;; init*) [ "$last" = init ] || mkdir -p "$last"; exit 0;; "rev-parse --show-toplevel") echo /w/proj; exit 0;; esac\n' + END)
stub('gh', 'if [ "$1 $2" = "repo clone" ]; then mkdir -p "$4"; exit 0; fi\n' + END)
stub('python3', 'if [ "$1 $2" = "-m venv" ]; then mkdir -p "$3"; exit 0; fi\n' + END)
stub('tar', 'while [ $# -gt 0 ]; do if [ "$1" = -C ] && [ "$2" = /tmp/se ]; then mkdir -p /tmp/se/new /tmp/se/missing; exit 0; fi; shift; done\n' + END)
with open(R + '/first', 'w') as f:  # the first process of a line: it waits for what the line left behind, and its end stops the rest
    f.write('''$SIG{ALRM} = sub { exit 124 }; alarm 5;
my $p = fork; if (!$p) { exec "/usr/bin/bash", "-c", 'ulimit -u 400; ulimit -v 1000000; ulimit -t 5; cd /w/proj; unset OLDPWD; exec setpriv --reuid 65534 --regid 65534 --clear-groups bash -c "$LINE"'; }
my $end = 0; while ((my $q = wait) != -1) { $end = $? >> 8 if $q == $p; } exit $end;
''')
FOLDERS = json.load(open(os.path.dirname(os.path.abspath(__file__)) + '/world-forms.json'))['Folders']
own = lambda p: os.chown(p, 65534, 65534)
for j in JOBS:
    for d in ('w', 'other', 'home', 'log', 'tmp'):
        shutil.rmtree(f'{R}/{d}', ignore_errors=True)
    for d in sorted(FOLDERS):
        if d != '/':
            os.makedirs(R + d, exist_ok=True)
            own(R + d)
    os.makedirs(R + '/log')
    own(R + '/log')
    for f in ('/w/proj/se.yaml', '/w/proj/a.txt', '/w/proj/a.md'):
        open(R + f, 'w').write('x\n')
        own(R + f)
    for d in ('/w/proj/x', '/other/x'):
        if j['x'] == 'dir':
            os.mkdir(R + d)
            own(R + d)
        elif j['x'] == 'file':
            open(R + d, 'w').close()
    env = {'PATH': '/stub:/usr/bin:/bin', 'HOME': '/home/p', 'TMPDIR': '/tmp/se', 'LINE': j['line'], 'LC_ALL': 'C'}
    if j['ok']:
        env['OK'] = '1'
    if j['var']:
        env.update(X=j['var'], R=j['var'], CI=j['var'])
    try:
        r = subprocess.run(['unshare', '--pid', '--fork', '--kill-child', '--mount-proc=' + R + '/proc', '/usr/sbin/chroot', R, '/usr/bin/perl', '/first'], env=env, stdin=subprocess.DEVNULL, capture_output=True, timeout=20)
        end, err = r.returncode, r.stderr.decode(errors='replace')
    except subprocess.TimeoutExpired:
        end, err = 124, ''
    if end not in (0, 124) and ('unshare:' in err or 'chroot:' in err or 'setpriv:' in err or 'ulimit:' in err):
        sys.exit('the cell does not work: ' + err)
    try:
        places = sorted(set(open(R + '/log/places').read().split('\n')) - {''})
    except OSError:
        places = []
    OUT.write(json.dumps({'id': j['id'], 'places': places, 'end': end, 'err': err[-300:]}) + '\n')
    OUT.flush()
