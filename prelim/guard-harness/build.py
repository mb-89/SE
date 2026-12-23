"""build.py: makes the probe of one version of the guard. A version is a commit of /home/user/SE, or the path of a worktree.
The probe file stands beside the package through an overlay only: the worktree gets no file. The programs are in bin/, the sources of commits in src/."""
import hashlib, json, os, subprocess, sys
H = os.path.dirname(os.path.abspath(__file__))
QUIET = ['bash', '/tmp/claude-0/s/380879927047/scratchpad/winfix/quiet.sh']
REPO = '/home/user/SE'


def build(spec, race=False):
    """gives (program, folder to run it in, short name)."""
    os.makedirs(H + '/bin', exist_ok=True)
    probe = H + '/gf_probe.go'
    if os.path.isdir(spec):
        top = os.path.abspath(spec)
        name = os.path.basename(top) + '-' + hashlib.sha256(top.encode()).hexdigest()[:4]  # two folders of one name stay apart
        out = f'{H}/bin/{name}.exe'
    else:
        sha = subprocess.run(['git', '-C', REPO, 'rev-parse', '--verify', spec + '^{commit}'], check=True, capture_output=True, text=True).stdout.strip()
        name = sha[:9]
        top = f'{H}/src/{name}'
        if not os.path.exists(top + '/.whole'):
            os.makedirs(top, exist_ok=True)
            a = subprocess.Popen(['git', '-C', REPO, 'archive', sha], stdout=subprocess.PIPE)
            subprocess.run(['tar', 'x', '-C', top], stdin=a.stdout, check=True)
            assert a.wait() == 0
            open(top + '/.whole', 'w').close()
        out = f'{H}/bin/{name}-{hashlib.sha256(open(probe, "rb").read()).hexdigest()[:8]}.exe'
    pkg = top + '/se/internal/guard'
    if os.path.isdir(spec) or not os.path.exists(out):
        over = {pkg + '/gf_probe.go': probe, top + '/se/cmd/gfprobe/main.go': H + '/gfprobe_main.go'}
        lay = f'{H}/bin/{name}.overlay.json'
        json.dump({'Replace': over}, open(lay, 'w'))
        r = subprocess.run(QUIET + ['timeout', '550', 'go', 'build', '-p', '3', '-buildvcs=false', '-overlay', lay, '-o', out, './cmd/gfprobe'], cwd=top + '/se', capture_output=True, text=True)
        if r.returncode:
            sys.exit(f'build.py: {spec} does not build:\n{r.stdout}{r.stderr}'[:6000])
    return out, pkg, name


if __name__ == '__main__':
    for s in sys.argv[1:]:
        print(*build(s))
