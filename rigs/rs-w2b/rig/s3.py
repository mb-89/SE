import s2
from s2 import *
S={}
def sc(f): S[f.__name__]=f; return f
PL='project:\n  name: proj\ncomponents:\n  se:\n    config:\n      sentinel:\n        release.places: "%s"\n        release.build: "%s"\n        release.artifacts: "out"\n'
@sc
def places(r,c):
    for places,build in [('../pub','mkdir -p out; echo hi > out/x.txt'),('../pub','false'),('../pub','true'),('origin#pages','mkdir -p out; echo hi > out/x.txt'),('origin#main','true'),('nosuch#x','true'),('origin#pages, ../pub','mkdir -p out; echo hi > out/x.txt'),('./in','true')]:
        p=r.project(yaml=PL%(places,build),extra=ONMAIN+'echo out/ >> .gitignore; git add -A; git commit -qm i; git push -q origin main; mkdir -p ../pub'); c(p,'se! cfg get release.places'); c(p,'se! release'); c(p,'git status --short; find .. -name "se-published*"; ls -R ../pub; cat .se/results/push.yaml')
    c(p,'mkdir ../pub/z; echo p > ../pub/z/file'); w(p,'se.yaml',PL%('../pub','mkdir -p out; echo hi > out/x.txt')); c(p,'git commit -qam x; git push -q origin main'); c(p,'se! release')
@sc
def flow(r,c):
    p=r.project(extra='git checkout -q main; git merge -q work; git branch -D work -q; mkdir -p .flow; echo "<html>" > .flow/flow.html; echo "a: 1" > flow.yaml; git add -A; git commit -qm flow; git push -q origin main; git push -q origin -d work side; git checkout -qb work/x1')
    for l in ['se! state','se! state --json','se! next','se! status','se! push','echo a>q.txt; git add -A; git commit -qm q','se! push','git log --all --format="%d %s"','se! release','git checkout -q main','se! push','se! state','se! release','se! retro']: c(p,l)
    w(p,'docs/need.md',NEED); c(p,'se! need --decided a --yes b'); c(p,'git checkout -q work/x1'); c(p,'se! need --decided a --yes b'); c(p,'se! next'); c(p,'se! state'); r.ev(p,'SessionStart',{'source':'clear'}); w(p,'docs/shape.md',SHAPE); c(p,'se! shape --decided a --yes b'); c(p,'se! red')
    p=r.project(yaml='project:\n  name: proj\ncomponents:\n  se:\n    config:\n      process:\n        process.size: full\n',extra='git checkout -q main; git branch -D work -q; mkdir -p .flow; echo "<html>" > .flow/flow.html; git add -A; git commit -qm flow; git push -q origin main; git checkout -qb work/x1')
    for l in ['se! state','se! next','se! 1.0']: c(p,l)
GP='''package model
uses: {
 a: #Step & {name: "A", owns: ["docs/a.md"], holds: [{in: "docs/a.md", items: {prefix: "R", says: "one thing"}}]}
 prep: #Step & {name: "Prep", inputs: ["a"], owns: ["docs/prep.md"], tags: "gate-prep": true}
 g: #Step & {name: "Gate", kind: "gate", inputs: ["prep"], owns: ["docs/g.md"], holds: [{in: "docs/g.md", verdict: true}]}
 z: #Step & {name: "Z", inputs: ["g"], owns: ["docs/z.md"]}
}
'''
G='''# Gate
## Open points
| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |
| OP1 | the name | nobody chose one. Criticality: low | decision | it is taste | call it fee | %s |

Verdict: %s, by a reviewer
'''
@sc
def gate(r,c):
    for remote in (1,0):
        p=r.project(extra='' if remote else 'git remote remove origin'); w(p,'process/m.cue',GP); c(p,'git add -A; git commit -qm p'); c(p,'se! state'); w(p,'docs/a.md','- R1: it sums two fees well\n- R2: it says no\n'); c(p,'se! a'); w(p,'docs/prep.md','## Passes when\nall things are here now\n## Handover\nread a first then b\n'); c(p,'se! prep'); c(p,'se! g'); c(p,'se! state')
        w(p,'docs/g.md','x\n'); c(p,'se! g'); w(p,'docs/g.md',G%('person','passed')); c(p,'se! g'); w(p,'docs/g.md',G%('backlog','failed')); c(p,'se! g'); w(p,'docs/g.md',G%('backlog','passed')); c(p,'se! g'); c(p,'cat .se/issues/*; git log --format="%s%n%b" -4'); c(p,'se! g'); c(p,'se! state'); c(p,'se! next'); c(p,'se! z')
        c(p,'git commit -q --allow-empty -m bless -m "SE-Issue: o/r#1\nSE-Blessed: me 2026-12-01T10:00:00Z\nSE-Step: g"'); c(p,'se! state'); c(p,'I=$(git log --format="%(trailers:key=SE-Inputs,valueonly)" --grep "SE-Step: g" -2 | grep . | head -1); O=$(git log --format="%(trailers:key=SE-Output,valueonly)" -3| grep . | head -1); printf "bless\n\nSE-Issue: o/r#1\nSE-Blessed: me 2026-12-01T10:00:00Z\nSE-Step: g\nSE-Inputs: $I\nSE-Output: $O\n" > /tmp/m-$$; git commit -q --allow-empty -F /tmp/m-$$; rm /tmp/m-$$'); c(p,'se! state'); c(p,'se! next'); c(p,'se! z')
        w(p,'docs/a.md','- R1: it sums two fees well\n'); c(p,'se! a'); c(p,'se! state'); c(p,'se! next'); w(p,'docs/z.md','an end with enough words\n'); c(p,'se! z'); c(p,'se! step done prep --reason same'); c(p,'se! state'); c(p,'git checkout -q -b other HEAD~3; git merge --squash work; git commit -qm sq'); c(p,'se! state')
@sc
def fulldisk(r,c):
    for how in ('full','ro','rose'):
        d=f'{r.d}/p/{r.n+1:03}'; os.makedirs(d); subprocess.run(['mount','-t','tmpfs','-o','size=4m','tmpfs',d],check=True)
        try:
            p=r.project(); w(p,'docs/need.md',NEED); c(p,'se! state')
            if how=='full': subprocess.run('dd if=/dev/zero of=../fill bs=4k 2>/dev/null; sync',shell=True,cwd=p)
            elif how=='ro': subprocess.run(['mount','-o','remount,ro',d],check=True)
            else: subprocess.run('mkdir -p .se; mount --bind .se .se && mount -o remount,ro,bind .se',shell=True,cwd=p,check=True)
            for l in ['se! need --decided a --yes b','git status --short','se! push','se! state','se! next','se! id REQ','se! pre-push','se! pre-push --on','git stash -q -u; git checkout -q main','se! release','git status --short -b','se! new','se! check --all']: c(p,l)
            r.ev(p,'SessionStart',{'source':'startup'})
        finally:
            subprocess.run(['umount','-l',d+'/proj/.se'],stderr=subprocess.DEVNULL); subprocess.run(['umount','-l',d])
@sc
def pushrefs(r,c):
    p=r.project(); z='0'*40
    for a in ['HEAD:refs/heads/main','HEAD:refs/heads/release','HEAD:refs/heads/new','HEAD:refs/tags/t','side:refs/heads/main']:
        s,d=a.split(':'); s='HEAD' if s=='HEAD' else 'main'
        for far in ('$(git rev-parse origin/main)',z,'1'*40): c(p,f'echo "refs/heads/work $(git rev-parse {s}) {d} {far}" | "$HOME/.se/bin/se" pre-push origin --refs -')
    c(p,f'echo garbage | "$HOME/.se/bin/se" pre-push origin --refs -'); c(p,f'echo "(delete) {z} refs/heads/main {z}" | "$HOME/.se/bin/se" pre-push origin --refs -'); w(p,'a.txt','dirty'); c(p,f'echo "x $(git rev-parse HEAD) refs/heads/main {z}" | "$HOME/.se/bin/se" pre-push origin --refs -'); c(p,'se! pre-push nosuch'); c(p,'se! pre-push --bad')
    c(p,'git checkout -q a.txt; se! pre-push --on; echo v>v.txt; git add -A; git commit -qm v; git push origin work:main',agent=False)
S={k:wrap(v) for k,v in S.items()}
if __name__=='__main__': main(S)
