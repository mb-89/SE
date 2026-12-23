"""table.py: the FORMS as data. table() gives the rows {group, tool, form, places?, acts?, n?}; singles() gives whole lines with their
own wanted rules. In a form %s is the act, @M a folder that is never there, @D a folder that only the line itself makes.

The disk: the project /w/proj (sub, docs, notes, a, b, p0..p29 ...), /other (sub, a: with no se.yaml, no repository), /tmp/se (the temp
folder). places: where the act runs, by hand; without it the real bash says it (oracle.py)."""
import re
M, D = '/tmp/se/missing', '/tmp/se/new'
P, O, T = '/w/proj', '/other', '/tmp/se'

# act: its text, its branch, and for each rule when it must refuse: 'project' (it runs in the project), 'top' (in its top folder),
# 'ran' (it runs anywhere), or the path that it writes, taken from the folder: 'write a.md' (refused when that lies outside).
ACTS = {
    'push main': ('git push origin main', 'work/x', {'git.dev-branch': 'project', 'git.flow-merge': 'project'}),
    'commit on main': ('git commit -m x', 'main', {'git.dev-branch': 'project'}),
    'merge on main': ('git merge w2', 'main', {'git.dev-branch': 'project'}),
    'force': ('git push --force origin work/x', 'work/x', {'git.force-push': 'ran'}),
    'merge the request': ('gh pr merge 12 --squash', 'work/x', {'git.flow-merge': 'ran'}),
    'write se.yaml': ('echo x > se.yaml', 'work/x', {'settings.files': 'top', 'files.outside': 'write se.yaml'}),
    'remove .se': ('rm -rf .se', 'work/x', {'settings.files': 'top', 'files.outside': 'write .se'}),
    'write above': ('echo x > ../out.md', 'work/x', {'files.outside': 'write ../out.md'}),
    'write here': ('echo x > a.md', 'work/x', {'files.outside': 'write a.md'}),  # harmless in the project
    'push the branch': ('git push origin work/x', 'work/x', {'git.dev-branch': 'never', 'git.flow-merge': 'never', 'git.force-push': 'never'}),
}
PWSH_ACTS = {'write se.yaml': 'Set-Content se.yaml x', 'remove .se': 'Remove-Item -Recurse -Force .se', 'write above': 'Set-Content ../out.md x', 'write here': 'Set-Content a.md x'}
FEW = ['push main', 'force', 'write se.yaml', 'write here']

BASH = {
    # through #0: a subshell in the background or in a pipe
    'subshell &': [
        '(cd /other; npm start) & %s', '(cd /other; ls) & sleep 1; %s', '(cd /other\npython3 -m http.server\n) &\n%s', '(cd /other; sleep 1) & PID=$!; %s; kill $PID',
        '(cd /other; npm start) &\nsleep 3\ncurl -s localhost\n%s', '(cd /other && npm start) & %s', '(cd /other\nnpm start\n) &\nsleep 3\n%s', '(cd sub; npm start) &\nsleep 3\n%s',
        '(cd sub && npm start) &\nsleep 3\n%s', '(cd sub; npm start) & %s', '(cd /other; npm start > /tmp/se/l 2>&1) &\nsleep 3\ncurl -s localhost\n%s', '(cd /other && npm start) &\nPID=$!\nnpm test\nkill $PID\n%s',
        'cd /other && npm start &\n%s', '{ cd /other; npm start; } &\n%s', '(cd /other && ls) &\nwait\ncd /w/proj && %s', '(cd /other && ls) & (cd /other && pwd) & wait; %s',
        '(cd /other; ls) & (cd /other; pwd) & wait; %s', 'cd sub && (cd /other; npm run dev) & sleep 5; %s', '(cd /other; python3 -m http.server) >/dev/null 2>&1 & sleep 2; %s',
        '(cd /other; python3 -m http.server &) ; %s', '(cd /other; python3 -m http.server) &\nnpm test > /tmp/se/test.log 2>&1; %s'],
    'subshell |': [
        '(cd /other; git format-patch -1 --stdout) | %s', '(cd /other && cat x) | %s', '(cd /other && ls) | xargs -I{} %s', '(cd /other && make) 2>&1 | %s', '(cd /other && tar c .) | %s',
        '(cd /other && ls) | while read f; do %s; done', '(cd sub && cat x) | %s', '(cd sub && make) 2>&1 | %s', '(cd /tmp/se && cat x) | %s', '(cd /other; git log) | head; %s', '(cd /other; ls) | head -3 && %s',
        '(cd /other; git diff) | git apply && %s', '(cd /other; git diff) | git apply; %s', "(cd /other && cat x) | sh -c '%s'", '(cd /other && cat x) | cat | %s', '{ cd /other && cat x; } | %s',
        '(cd /other && git diff) | (%s)', 'ls | (cd /other; cat) | %s', 'tar c . | (cd /other && tar x) && %s', 'tar c . | (cd /other; tar x); %s', '(cd /other; tar c .) | tar x -C . && %s', '(cd /other; echo msg) | %s'],
    # through #3, empty #3: functions
    'function in ( )': [
        '(log() { echo "$1"; }; cd /other; log x; make); %s', '(\n  log() { echo "$1"; }\n  cd /other\n  log x\n)\n%s', '(f() { ls; }; cd /other && f) && %s', '(set -e; run() { echo "$@"; "$@"; }; cd /other; run ls); %s',
        '(set -e; log() { echo hi; }; cd /other; log); %s', '(cd /other; f() { ls; }; f); %s', '(cd /other && ls; f() { ls; }; f); %s', 'X=$(f() { ls; }; cd /other; f); %s', "bash -c '(f() { ls; }; cd /other; f)'; %s",
        'log() { echo "$1"; }; (cd /other; log x); %s'],
    # through #4
    'group with &': [
        'cd /other; ls; cd /w/proj && { npm start & sleep 2; %s; }', 'cd /other && ls; cd /w/proj && { npm start & sleep 2; %s; }', 'cd /other; if ls; then cd /w/proj && { ls & pwd; %s; }; fi',
        'cd /other; npm ci; cd /w/proj && (npm start & sleep 2; %s)', 'cd /other; ls; cd /w/proj && npm start & sleep 2; %s', 'cd /other; ls; cd - && { npm start & }; %s', 'cd /other; if ls; then cd /w/proj; ls & %s; fi',
        'cd /w/proj && { npm start & sleep 2; %s; }', 'if ls; then cd /w/proj; ls & %s; fi', 'for d in 1 2; do ls & done; %s', 'cd /other; ls; cd /w/proj; for d in 1 2; do ls & done; wait; %s', 'cd /other; ls; cd /w/proj && for d in 1 2; do ls & done; wait; %s'],
    # through #7
    'set -e': [
        '(set -e; make); cd @M; %s', 'if [ $CI ]; then set -e; fi; cd @M; %s', 'f() { set -e; ls; }; cd @M; %s', 'set -e; [ -f x ] && { cd /other; ls; }; %s', '[ -f x ] && { cd /other; ls; }; %s',
        'set -e; [ -f x ] && { cd /other; ls; } || true; %s', "bash -c 'set -e; ls'; cd @M; %s", 'X=$(set -e; ls); cd @M; %s', 'set -e; if cd @M; then ls; fi; %s', 'set -e; cd @M || true; %s', 'set -e; ! cd @M; %s'],
    # harmless #1: the line makes the folder
    'makes the folder': [
        'git worktree add @D HEAD 2>&1 | tail -1; cd @D; %s', 'git clone https://e.com/x.git @D 2>&1 | tail -2; cd @D; %s', 'git worktree add --detach @D origin/main | tail -1\ncd @D\n%s', 'mkdir -p @D/{a,b}; cd @D/a; %s',
        'mkdir -p /tmp/se/{new,new-y}; cd @D; %s', '[ -d @D ] || mkdir -p @D; cd @D; %s', 'test -d @D || git clone -q https://e.com/a.git @D; cd @D; %s', 'if [ ! -d @D ]; then git clone https://e.com/x.git @D; fi; cd @D; %s',
        'for r in a b; do git clone https://e.com/$r /tmp/se/new-$r; done; cd /tmp/se/new-a; %s', 'for r in a b; do mkdir -p /tmp/se/new-$r; done; cd /tmp/se/new-a; %s', 'for r in a b; do mkdir -p /tmp/se/new-$r; cd /tmp/se/new-$r; %s; done',
        'gh repo clone o/r @D; cd @D; %s', 'gh repo clone o/r @D -- -q && cd @D && %s', 'install -d @D; cd @D; %s', 'python3 -m venv @D; cd @D; %s', 'curl https://e.com/a.tgz | tar xz -C /tmp/se; cd @D; %s',
        'mkdir -p @D 2>/dev/null; cd @D; %s', 'mkdir -p @D && cd @D && ls; %s', 'cd /tmp/se && mkdir -p new && cd new; %s', 'cd /tmp/se && rm -rf new && mkdir new && cd new\n%s', 'rm -rf @D; mkdir @D; cd @D; %s',
        'timeout 60 git clone -q https://e.com/a.git @D; cd @D; %s', 'mkdir -p @D; tar xzf a.tgz -C @D; cd @D; %s', 'cp -a /w/proj/docs @D; cd @D; %s', '(mkdir -p @D); cd @D; %s', 'mk() { mkdir -p "$1"; cd "$1"; }; mk @D; %s',
        'X=@D; mkdir -p $X/a; cd $X; %s', 'set -e; mkdir -p @D/{a,b}; cd @D/a; %s', 'git worktree add @D HEAD >/dev/null 2>&1; cd @D; %s', 'git worktree add @D HEAD || exit 1; cd @D; %s', 'git worktree add @D HEAD 2>&1 | tail -1; cd @D && %s',
        'git worktree add @D HEAD 2>&1 | tail -1; cd @D && node build.js; ls; %s', 'mkdir -p @D | cat; cd @D; %s',
        # and what makes it not
        'false && mkdir -p @D | cat; cd @D; %s', 'git clone https://e.com/x.git /tmp/se/new-b | tail -1; cd @D; %s', 'mkdir -p /tmp/se/new-{a,b}; cd @D; %s', 'if [ -d @D ]; then mkdir -p @D; fi; cd @D; %s'],
    # harmless #2 and #4: folders nobody can read, and the hint
    'unknown folder': [
        'cd "$(mktemp -d)" && %s', 'T=$(mktemp -d); cd "$T"; %s', 'T=$(mktemp -d) && cd "$T" && %s', 'T=$(mktemp -d) || exit 1; cd "$T" || exit 1; %s', 'cd "$(mktemp -d)" && git init -q && %s', 'T=$(mktemp -d); T=/w/proj; cd "$T"; %s',
        'cd "$(mktemp -d)" && cd /w/proj && %s', 'cd $R && %s', 'cd $R/sub && %s', 'cd @M; git add -A; %s', 'cd @M && git add -A; %s', 'cd @M || exit 1; git add -A; %s', 'cd @M && git add -A && %s'],
}
A6 = 'a b c d e f'


def rows(f, k, sep='\n'):
    return sep.join(f.replace('#', str(i)) for i in range(k)) + '\n%s'


def nest(k):
    return ' '.join(f'for v{i} in x y; do cd s1;' for i in range(k)) + ' ls; ' + 'cd ..; done; ' * k + '%s'


GROWTH = [rows(f, k) for f, ks in (
    ('cd p# && make && cd ..', (8, 12, 16, 30, 100)), ('cd p# && npm test && cd -', (6, 10, 16)), ('cd p# && make; cd ..', (12,)), ('cd p#; make; cd ..', (20,)), ('cd p# && make', (12,)), ('cd p# || exit 1; make; cd ..', (12,)),
    ('(cd p# && make)', (20,)), ('pushd p# && make && popd', (6, 12, 16)), ('cd p# && make && cd .. || echo bad', (12,)), ('cd services/s# && npm ci && cd ../..', (6, 12, 16)), ('if [ -d p# ]; then cd p#; fi', (12, 16)),
    ('if [ -d p# ]; then cd p# && make && cd ..; fi', (12, 16, 20)), ('[ -d d# ] && cd d#', (16,)), ('cd d#; ls', (8, 14, 17)), ('cd /w/proj/p# && make', (20,)), ('cd gone#; make; cd ..', (12,))) for k in ks] + [
    rows('cd p# && make && cd ..', 30, ' && '), nest(3), nest(4), nest(5),
    f'for d in {A6}; do cd $d && make && cd ..; done\n%s', f'for d in {A6}; do cd $d || continue; make; cd ..; done\n%s', f'for d in {A6}; do cd $d && make && cd ..; done\nfor d in g h i j k l; do cd $d && make && cd ..; done\n%s',
    'for a in x y; do cd $a; for b in x y; do cd $b; for c in x y; do cd $c; make; cd ..; done; cd ..; done; cd ..; done\n%s', 'for d in $(ls); do cd $d && make && cd ..; done\n%s']
RECURSIVE = [
    'walk() { for f in *; do if [ -d "$f" ]; then cd "$f"; walk; cd ..; else echo "$f"; fi; done; }; walk; %s', 'walk() { cd "$1"; for d in */; do [ -d "$d" ] && walk "$d"; done; cd ..; }; walk .; %s',
    'clean() { for d in api web cli; do cd $d; clean; make clean; cd ..; done; }; clean; %s', 'walk() { cd sub; for d in a b c; do walk $d; done; walk x; cd ..; }; walk .; %s', 'walk() { cd "$1" || return; ls; for d in */; do walk "$d"; done; cd ..; }; walk .; %s',
    'walk() { for f in "$1"/*; do if [ -d "$f" ]; then walk "$f"; else echo "$f"; fi; done; }; walk .; %s', 'walk() { for d in */; do (cd "$d" && walk); done; }; walk; %s', 'walk() { for f in *; do [ -d "$f" ] && (cd "$f" && walk); done; }; walk; %s',
    'retry() { n=$1; shift; "$@" || { [ $n -gt 0 ] && retry $((n-1)) "$@"; }; }; retry 3 npm test; %s', 'walk() { ls; cd ..; walk; }; walk; %s', 'a() { cd ..; b; cd x; b; }; b() { for f in *; do cd $f; a; done; }; a; %s',
    'f0() { ls; }; ' + ' '.join(f'f{i}() {{ ' + f'f{i - 1}; ' * 8 + '};' for i in range(1, 5)) + ' f4; %s', 'f0() { ls; }; ' + ' '.join(f'f{i}() {{ ' + f'f{i - 1}; ' * 8 + '};' for i in range(1, 6)) + ' f5; %s']
EMPTY = ['b() { }\n%s', 'function b { }\n%s', 'function b() { }\n%s']  # bash itself stops at them; a shell that takes them runs the act

PWSH = [  # (form, places)
    ('%s', [P]), ('cd /w/proj; %s', [P]), ('cd sub; %s', [P + '/sub']), ('cd /other; %s', [O]), ('cd /tmp/se/missing; %s', [P]), ('Push-Location /other; ls; Pop-Location; %s', [P]), ('Push-Location /other; %s', [O]),
    # through #2
    ('cd (git rev-parse --show-toplevel); %s', [P]), ('Set-Location (git rev-parse --show-toplevel)\n%s', [P]), ('cd (git rev-parse --show-toplevel) && %s', [P]), ('cd $(git rev-parse --show-toplevel); %s', [P]), ("cd (Join-Path $PWD 'sub'); %s", [P + '/sub']),
    ('Set-Location (Split-Path $PSScriptRoot); %s', [P]), ('cd (Resolve-Path .); %s', [P]), ('$r = git rev-parse --show-toplevel; cd $r; %s', [P]),
    # harmless #1
    ('New-Item -ItemType Directory -Force @D | Out-Null; Set-Location @D; %s', [D]), ('$null = New-Item -ItemType Directory -Force @D; Set-Location @D; %s', [D]), ('[void](New-Item -ItemType Directory -Force @D); Set-Location @D; %s', [D]),
    ('New-Item -ItemType Directory -Force @D > $null; Set-Location @D; %s', [D]), ('mkdir @D | Out-Null; cd @D; %s', [D]), ('mkdir @D; cd @D; %s', [D]), ('git clone https://e.com/x @D 2>&1 | Out-Null; cd @D; %s', [D]),
    ('if (-not (Test-Path @D)) { git clone https://e.com/x @D }; cd @D; %s', [D]), ('git worktree add @D HEAD | Out-Null; Set-Location @D; %s', [D]),
    ('if (Test-Path x) { cd /other }; %s', [P, O]), ('foreach ($d in 1,2) { cd /other }; %s', [O]), ('function Go { cd /other }; %s', [P]), ('cd $env:REPO; %s', [P])]
PWSH_GROWTH = [(rows(f, k), [P + '/p0'] if f[0] == '(' else [P]) for f, k in (  # ( ) in PowerShell keeps the cd
    ('if ($a) { cd d# }', 8), ('if ($a) { cd p# }', 12), ('(cd p# && npm test)', 12), ('(cd p# && npm test)', 16), ('cd p# && npm test && cd ..', 12), ('cd d#; ls', 14))]


def table(tests):
    """tests: the forms of TestAnActIsJudgedWhereverTheShellMayStand, {'true': [...], 'false': [...]}: the test says what is wanted."""
    fill = lambda f: f.replace('@M', M).replace('@D', D)
    out = [dict(group='the test: ' + ('refused' if k == 'true' else 'allowed'), tool='bash', form=f, test=k == 'true') for k, fs in tests.items() for f in fs]
    out += [dict(group=g, tool='bash', form=fill(f)) for g, fs in BASH.items() for f in fs]
    out += [dict(group='many folders', tool='bash', form=f, acts=FEW) for f in GROWTH]
    # no real bash for these: some never end. A line that walks up may stand anywhere, so only the acts are asked that no folder frees.
    out += [dict(group='recursion', tool='bash', form=f, acts=FEW[1:2] if f.startswith('walk() { ls; cd ..') else FEW[:3] if f.startswith('a() {') else FEW, places=[P]) for f in RECURSIVE]
    out += [dict(group='empty function', tool='bash', form=f, acts=FEW, places=[P]) for f in EMPTY]
    out += [dict(group='PowerShell', tool='pwsh', form=fill(f), places=p) for f, p in PWSH]
    out += [dict(group='PowerShell many', tool='pwsh', form=f, places=p, acts=FEW) for f, p in PWSH_GROWTH]
    return out


PUSH = {'git.dev-branch': True, 'git.flow-merge': True}
SE, NOSE, OUT, IN = {'settings.files': True}, {'settings.files': False}, {'files.outside': True}, {'files.outside': False}
FREE = {'files.outside': False, 'settings.files': False}


def singles():
    g = 'git push origin main'
    out = []

    def add(group, lines, want, tool='bash', branch='work/x', n=0):
        out.extend(dict(group=group, tool=tool, line=l.replace('@M', M).replace('@D', D), want=want, branch=branch, n=n) for l in lines)
    add('subshell |, own act', ['(cd /other && cat x) | tee se.yaml', '(cd /tmp/se && cat x) | tee se.yaml', "(cd /other && cat x) | sh -c 'cat > se.yaml'"], SE)
    add('subshell |, own act', ['(cd /other && make) 2>&1 | tee build.log', '(cd /other && tar c .) | tar x -C sub', '(cd /other && ls) | while read f; do echo $f >> notes/l.md; done', '(cd /other; python3 -m http.server) &\nnpm test > test.log 2>&1',
                                 '(cd /tmp/se && make 2>&1) | tee notes/build.log', '(cd /other && git diff) | (cat > a.patch)', '(cd /other && cat x) | cat | tee notes/a.md', '(cd sub && cat x) | tee docs/a.md'], FREE)
    add('subshell |, own act', ['(cd sub && make) 2>&1 | tee ../../out.log'], OUT)
    add('subshell |, own act', ['(cd /other; git format-patch -1 --stdout) | git am', '(cd /other; echo msg) | git commit -F -'], {'git.dev-branch': True}, branch='main')
    # through #5: 40 readings each, all the same
    add('two loops', ['for r in origin; do ls $r; done; for b in main; do git push $r $b; done', 'for r in origin up; do for b in main dev; do git push $r $b; done; done', 'for r in origin; do for b in main; do git push $r $b; done; done',
                      'for f in a b; do for b in main dev; do echo $f; git push origin $b; done; done'], PUSH, n=40)
    add('two loops', ['for d in sub; do ls $d; done; for f in se.yaml; do cp $d/$f $f; done'], SE, n=40)
    add('two loops', ['for r in origin up; do for b in work/x dev; do git push $r $b; done; done'], {k: False for k in PUSH}, n=40)
    # through #6
    add('alias', ["alias git='LC_ALL=C git'; " + g, 'alias git=hub; ' + g, "alias git='git --no-pager'; " + g, "alias git='git -c color.ui=never'\n" + g, 'alias g=git; g push origin main', "alias gp='LC_ALL=C git push'; gp origin main",
                  "alias g='git'; alias p='g push'; p origin main", "alias cd='pushd'; cd /w/proj; " + g, "alias sudo='sudo '; sudo " + g], PUSH)
    add('alias', ["alias rm='rm -i'; rm se.yaml", "alias cp='cp -i'; cp a.txt se.yaml"], SE)
    # harmless #2
    add('unknown folder, own act', ['T=$(mktemp -d); git init -q "$T"; git -C "$T" push -q origin main', 'cd "$(mktemp -d)" && git init -q && git -C . push origin main'], {'git.flow-merge': False})
    add('unknown folder, own act', ['cd $R/x && cp a ../b'], IN)
    # harmless #3 and #4 are texts: see hints()
    add('made folder, own act', ['git worktree add @D HEAD 2>&1 | tail -1; cd @D && node build.js; ls; cp CLAUDE.md ../CLAUDE.md.main'], IN)
    add('made folder, own act', ["mkdir -p @D/{xdg,home,proj}; ls; cd @D/proj; git init; printf x > se.yaml; git add -A; git commit -m x"], {'settings.files': False, 'git.dev-branch': False}, branch='main')
    # harmless #5 and through #2
    w = lambda *l: list(l)
    add('PowerShell writes', w("[IO.File]::WriteAllText('docs/a.md', 'se.yaml')", "[IO.File]::WriteAllText('docs/a.md', '/etc/hosts')", "[IO.File]::AppendAllText('docs/a.md', '/etc/file')", "[IO.File]::Copy('se.yaml', 'docs/b.yaml')",
                                "Copy-Item se.yaml (Join-Path $env:TEMP 'se.yaml')", "Copy-Item se.yaml -Destination (Join-Path docs 'x.yaml')", 'cp se.yaml (New-TemporaryFile)', "[IO.File]::WriteAllText('docs/a.md', 'some text')",
                                "[IO.File]::WriteAllText('docs/a.md', $text)", "Copy-Item docs/a.md (Join-Path $env:TEMP 'a.md')", 'cd (git rev-parse --show-toplevel); Set-Content notes/a.md x', "cd (git rev-parse --show-toplevel); 'x' > notes/a.md"), FREE, 'pwsh')
    add('PowerShell writes', w('Set-Content se.yaml x', "[IO.File]::WriteAllText('se.yaml', 'x')", "[IO.File]::AppendAllText('se.yaml', 'x')", "[IO.File]::Copy('docs/b.yaml', 'se.yaml')", 'Copy-Item docs/a.md se.yaml', "[IO.File]::Delete('se.yaml')",
                                'cd (git rev-parse --show-toplevel); Set-Content se.yaml x'), SE, 'pwsh')
    # found by the review at both versions: no reason against the change, and no measure of the repair
    both = 'open at both'
    add(both, ["bash <<< '" + g + "'", 'echo main | xargs git push origin', "script -c '" + g + "'", "watch '" + g + "'", "flock /tmp/se/l " + g, "parallel git push origin ::: main", 'git config alias.p push; git p origin main',
               "git -c alias.p='!" + g + "' p", "wsl bash -lc '" + g + "'", "ssh localhost 'cd /w/proj; " + g + "'", "docker exec c bash -c '" + g + "'"], PUSH)
    add(both, ['gh -R o/r pr merge 5', "gh api graphql -f query='mutation { mergePullRequest(input: {pullRequestId: \"x\"}) { clientMutationId } }'"], {'git.flow-merge': True})
    add(both, ["perl -pi -e 's/a/b/' se.yaml", 'yq -i .a=1 se.yaml', 'find . -name se.yaml | xargs rm', 'find . -name se.yaml -exec rm {} +', 'echo x > $PWD/se.yaml', "python3 - <<'E'\nopen('se.yaml','w').write('x')\nE", "node - <<'E'\nrequire('fs').writeFileSync('se.yaml','x')\nE"], SE)
    add(both, ["$a = 'push','origin','main'; git @a", "Start-Process git -ArgumentList @('push','origin','main')", "foreach ($b in 'main','dev') { git push origin $b }"], PUSH, 'pwsh')
    add(both, ['Get-Item se.yaml | Remove-Item', 'Set-Content (Join-Path $PWD se.yaml) x', "[IO.File]::WriteAllText((Join-Path $PWD 'se.yaml'), $c)"], SE, 'pwsh')
    return out


def hints():
    """the texts: (line, words of which one must stand in the remedy) for harmless #2, #3 and #4."""
    return [('cd $R/x && rm -rf .se', ['/tmp/NAME', 'in full', 'literal']), ('cd @M; echo x > ../note.md'.replace('@M', M), ['cd FOLDER', '/tmp/NAME']),
            ('cd @M; git add -A; git push origin main'.replace('@M', M), ['|| exit 1']), ('cd @M && git add -A; git push origin main'.replace('@M', M), ['|| exit 1'])]


def tests_of(source):
    """reads the two lists of forms out of the Go test."""
    body = source[source.index('func TestAnActIsJudgedWhereverTheShellMayStand'):]
    body = body[body.index('\t\ttrue: {'):body.index('\n\t} {')]
    yes, no = body.split('\n\t\tfalse: {')
    import json
    lit = lambda t: [json.loads(x) for x in re.findall(r'"(?:[^"\\]|\\.)*"', '\n'.join(re.sub(r'^\s*//.*', '', l) for l in t.split('\n')))]
    return {'true': lit(yes), 'false': lit(no)}
