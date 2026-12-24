from play import *
S={}
def sc(f): S[f.__name__]=f; return f
STATE=['se! state','se! state --json','se! next','se! status','se! mode','se! version']
@sc
def basics(r,c):
    p=r.project()
    for l in STATE+['se! state x','se! step','se! step done need','se! step done need --reason x','se! need','se! shape','se! nosuch','se! need x y','se! cfg','se! cfg get','se! cfg get process.size','se! id REQ','se! id QQ','se! id QQ 1 --for "x y"','se! id toolong','se! id REQ 0','se! id REQ 101','se! help next','se! trace','se! findings','se! check --all']: c(p,l)
    c(p,'git status --short; cat se.yaml')
@sc
def small(r,c):
    p=r.project()
    w(p,'docs/need.md','# Need\nhi\n'); c(p,'se! need'); c(p,'se! state')
    w(p,'docs/need.md',NEED); c(p,'se! need'); c(p,'se! need --decided "sum of fees" --yes "yes go on"'); c(p,'git log --format=%B -1'); c(p,'git status --short; cat docs/gates/*; ls docs')
    w(p,'docs/shape.md',SHAPE); w(p,'other.txt','x'); c(p,'se! shape --decided "shape a" --yes "ok"'); c(p,'se! state'); c(p,'se! next')
    c(p,'se! red'); w(p,'tests/fee_test.sh','if x\n'); c(p,'se! red')
    w(p,'tests/fee_test.sh','# R1\necho ran 0 tests\n'); c(p,'se! red')
    w(p,'tests/fee_test.sh','# R1\necho 1 passed\n'); c(p,'se! red')
    w(p,'tests/fee_test.sh',TEST); c(p,'se! red'); c(p,'git log --format=%B -1')
    c(p,'se! build'); w(p,'src/fee.sh','echo 4\n'); c(p,'se! build'); w(p,'src/fee.sh','echo $(($1+$2))\n'); c(p,'se! build')
    w(p,'docs/acceptance.md','- R1: Seen: x\n'); c(p,'se! acceptance')
    w(p,'docs/acceptance.md','- R1: Seen: ran `fee 2 3` and it said 5. Result: open\n'); c(p,'se! acceptance')
    w(p,'docs/acceptance.md','- R1: Seen: ran `fee 2 3` and it said 5. Result: fail\n'); c(p,'se! acceptance')
    w(p,'docs/acceptance.md','- R1: Seen: ran `fee 2 3` and it said 5. Result: pass\n'); c(p,'se! acceptance')
    for l in STATE: c(p,l)
    c(p,'git log --format=%s%n%b')
    c(p,'se! push',agent=False); c(p,'git log --all --oneline --format=%s | head -20'); c(p,'se! state')
    w(p,'docs/need.md',NEED+'- R2: it multiplies. Check: run `fee x 2 3` and see 6.\n'); c(p,'se! state'); c(p,'se! next'); c(p,'se! need --decided "R2 too" --yes "yes"'); c(p,'se! state'); c(p,'se! step done shape --reason "same shape"'); c(p,'se! step done red --reason "same"'); c(p,'se! state')
    w(p,'docs/need.md',NEED); c(p,'se! need --decided "no R2" --yes "yes"')
    c(p,'se! release'); c(p,'se! retro'); c(p,'ls .se .se/*')
@sc
def onmain(r,c):
    p=r.project(); c(p,'git checkout -q main'); w(p,'docs/need.md',NEED); c(p,'se! need --decided a --yes b'); c(p,'se! state'); c(p,'se! push'); c(p,'git checkout -q --detach'); c(p,'se! need --decided a --yes b'); c(p,'se! push'); c(p,'se! state'); c(p,'se! release')
@sc
def noremote(r,c):
    p=r.project(extra='git remote remove origin'); 
    for l in ['se! push','se! release','se! state','se! pre-push','git checkout -q main','se! push','se! release','se! next']: c(p,l); 
@sc
def push(r,c):
    p=r.project(); c(p,'se! push'); c(p,'git log --all --format="%d %s %b"'); c(p,'se! push'); w(p,'dirt.txt','x'); w(p,'a.txt','changed'); c(p,'se! push'); c(p,'git status --short'); c(p,'se! push --bump minor'); c(p,'se! push --bump nonsense'); c(p,'se! push x'); c(p,'se! pre-push'); c(p,'se! pre-push --on'); c(p,'ls .git/hooks | grep -v sample')
@sc
def badref(r,c):
    p=r.project(); 
    c(p,'echo zzzz > .git/refs/remotes/origin/main; rm -f .git/packed-refs')
    for l in ['se! state','se! push','se! release','se! pre-push','se! next','se! state --json']: c(p,l)
@sc
def badhead(r,c):
    p=r.project(); c(p,'git symbolic-ref refs/remotes/origin/HEAD refs/remotes/origin/nothere')
    for l in ['se! state','se! push','se! release','se! pre-push']: c(p,l)
@sc
def missingobj(r,c):
    p=r.project(); c(p,'echo 1111111111111111111111111111111111111111 > .git/refs/remotes/origin/main; sed -i /origin.main/d .git/packed-refs 2>/dev/null')
    for l in ['se! state','se! push','se! release','se! pre-push','se! next']: c(p,l)
@sc
def goneremote(r,c):
    p=r.project(extra='mv ../far.git ../gone.git')
    for l in ['se! state','se! push','se! release','se! pre-push','git status -sb']: c(p,l)
@sc
def brokenyaml(r,c):
    p=r.project(); 
    for y in ['project:\n  name: proj\n  : [\n','project: 5\n','project:\n  name: proj\ncomponents:\n  se:\n    config:\n      process:\n        process.size: huge\n','project:\n  name: proj\nrelease.branch: {value: 7}\n','project:\n  name: proj\nrelease.branch: rel\nids.prefixes.ZZ: my thing\n']:
        w(p,'se.yaml',y); c(p,'git commit -qam y')
        for l in ['se! state','se! next','se! push','se! release','se! pre-push','se! cfg get release.branch','se! cfg','se! id ZZ','se! check --all']: c(p,l)
@sc
def brokense(r,c):
    p=r.project(); w(p,'docs/need.md',NEED); c(p,'se! need --decided a --yes b')
    for f,t in [('.se/results/push.yaml','branch: [\n'),('.se/results/push.yaml','branch: work\nat: abc\naside: [a.txt]\n'),('.se/results/push.yaml',''),('.se/handover.md','---\nhead: \nno end'),('.se/handover.md','---\nformat: 99.0\nhead: "x"\n---\nhi'),('.se/ids.local','\x00\xff'if 0 else 'garbage\n'),('.se/corrections.yaml',': ['),('.se/findings.yaml',': [')]:
        w(p,f,t)
        for l in ['se! state','se! next','se! push','se! release','se! need','se! id REQ | wc -l']: c(p,l)
        c(p,f'rm -rf {f}')
@sc
def process(r,c):
    p=r.project()
    for t in ['package model\nuses: {\n','package model\nuses: {}\n','package model\nuses: {a: #Step & {name: "A", owns: ["docs/a.md"]}, b: #Step & {name: "B", inputs: ["a"], owns: ["docs/b.md"]}}\n','package model\nuses: {a: #Step & {name: "A", inputs: ["b"], owns: ["docs/a.md"]}, b: #Step & {name: "B", inputs: ["a"], owns: ["docs/b.md"]}}\n']:
        w(p,'process/m.cue',t); w(p,'docs/a.md','an output with enough words in it\n'); 
        for l in ['se! state','se! next','se! a','se! b','se! need','git add -A; git commit -qm m','se! next','se! push','se! release']: c(p,l)
@sc
def trailers(r,c):
    p=r.project(); c(p,'git commit -q --allow-empty -m x -m "SE-Step: nosuch"'); c(p,'se! state'); c(p,'se! next'); c(p,'git commit -q --allow-empty -m x -m "SE-Step: need"'); c(p,'se! state'); w(p,'docs/need.md',NEED); c(p,'git add -A; git commit -qm x -m "SE-Step: kickoff"'); c(p,'se! state'); c(p,'se! next'); c(p,'se! step done need --reason r'); c(p,'se! step done need')
@sc
def conflict(r,c):
    p=r.project(); w(p,'docs/need.md',NEED); c(p,'se! need --decided a --yes b'); w(p,'docs/need.md',NEED+'<<<<<<< a\nx\n=======\ny\n>>>>>>> b\n'); c(p,'se! next'); c(p,'se! state'); c(p,'se! need --decided a --yes b'); c(p,'se! next')
@sc
def crlf(r,c):
    p=r.project(); w(p,'docs/need.md',NEED.replace('\n','\r\n')); c(p,'se! need --decided a --yes b'); c(p,'se! state'); w(p,'docs/need.md',NEED); c(p,'se! state')
if __name__=='__main__': main(S)
