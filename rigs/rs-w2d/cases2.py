import sys
from lib import *
ver,person=sys.argv[1],sys.argv[2]=='p'; only=sys.argv[3:]
r=Rig(ver,'ct'+sys.argv[2],person); w=r.project(); r.sh(SE+'push',w)
PL="        release.build: \"mkdir -p dist/a dist/p && echo art > dist/a/f.txt && cp VERSION dist/p/index.html\"\n        release.artifacts: dist/a\n        release.pages: dist/p\n        release.places: ../place, pub#pages\n"
TC="      sentinel:\n"
def yam(cmd,extra=''): return Y(extra+"        tests.command: \""+cmd+"\"\n")
C=[]
def case(who):
    def d(f): C.append((who,f)); return f
    return d
def sh(p,l): o,c=r.sh(l,p); return o
def step(p,l,**k):
    o,c=r.sh(SE+l,p,**k); print(f'$ {l} -> [{c}]',norm('\n'.join(x for x in o.split('\n') if not re.match(r'chat settings|pushes to|high risks|tested on|steps not|project settings',x))),flush=True); return o
def rel(p,ans='y\n',at=None):
    o,c=r.pt(SE+'release',p,ans=ans,at=at); print(f'$ release {ans.strip()} -> [{c}]',norm('\n'.join(x for x in o.split('\n') if not re.match(r'chat settings|pushes to|high risks|tested on|steps not|project settings',x))),flush=True); return o
def snap(p): print(r.snap(p),flush=True)
def dirty(p): put(p,{'a.txt':'mine\n','u.txt':'untracked\n'})
def hook(p,body,far='far',name='update'): put(p,{f'../{far}.git/hooks/{name}':'#!/bin/sh\n'+body}); sh(p,f'chmod +x ../{far}.git/hooks/{name}')
def other(p,br='main',f='o.txt'): sh(p,f'git clone -q ../far.git ../o; cd ../o; git checkout -q {br}; echo o>{f}; git add -A; git commit -qm "feat: other"; git push -q origin {br}; rm -rf ../o')
MOVE="cd .. && rm -rf o && /usr/bin/git clone -q far.git o && cd o && /usr/bin/git checkout -q %s && echo o>o.txt && /usr/bin/git add -A && /usr/bin/git commit -qm 'feat: other' && /usr/bin/git push -q origin %s; cd ..; rm -rf o"


@case('a')
def agent_yes(p=None):
    p=r.project(); sh(p,'git commit -q --allow-empty -m "gate-5 is blessed" -m "SE-Issue: none\nSE-Blessed: owner 2026-12-24T05:00:00Z\nSE-Step: gate-5\nSE-Inputs: 11\nSE-Output: 22"'); step(p,'push',agent=True); snap(p); step(p,'push'); snap(p)
    p=r.project(); sh(p,'git checkout -q main; git commit -q --allow-empty -m "gate-5 is blessed" -m "SE-Issue: none\nSE-Blessed: owner 2026-12-24T05:00:00Z\nSE-Step: gate-5\nSE-Inputs: 11\nSE-Output: 22"'); step(p,'push',agent=True); o,c=r.sh('git push origin main 2>&1',p,agent=True); print(c)
    o,c=r.sh('echo "HEAD $(git rev-parse HEAD) refs/heads/x 0000000000000000000000000000000000000000" | '+SE+'pre-push origin --refs -',p,agent=True); print(c,norm(o))
@case('a')
def odd_repos(p=None):
    p=r.project(); w=p+'/../e'; os.makedirs(w)
    for l in ('true','git init -q -b main .','echo a>a; git add -A; git commit -qm a','git checkout -q -b w; git branch -m main other','git config init.defaultBranch other'):
        o=r.sh(l,w); 
        for c in ('push','release','pre-push','push --bump patch'): o,x=r.sh(SE+c,w); print(l,'|',c,x,norm(o)[:600])
    p=r.project(); q=p+'/../far.git'; o=r.sh('git clone -q --depth 1 --no-single-branch "file://$(pwd)/../far.git" ../shallow; cd ../shallow; git checkout -q -b work origin/main; echo q>q; git add -A; git commit -qm q',p); step(p+'/../shallow','push --bump patch'); snap(p+'/../shallow')
    p=r.project(); os.makedirs(p+'/sub'); o,c=r.sh(SE+'push',p+'/sub'); print(c,norm(o)); snap(p)
    p=r.project(); sh(p,'git worktree add -q -b w3 ../wt3 work; cd ../wt3; echo w>w; git add -A; git commit -qm w'); step(p+'/../wt3','push'); snap(p); snap(p+'/../wt3')
    p=r.project(); sh(p,'git config remote.origin.push x; git config push.gpgSign true; git config commit.gpgSign true; git config core.hooksPath /nonexist'); step(p,'push --bump patch'); snap(p)
    p=r.project(); sh(p,'git remote rename origin up'); step(p,'push'); snap(p); p=r.project(); sh(p,'git remote set-head origin -d; git remote add zz ../far.git'); step(p,'push'); snap(p)
    p=r.project(); sh(p,'git merge -q --no-commit --no-ff main; echo c>b.txt; git add b.txt; echo d>b.txt'); step(p,'push'); snap(p)
    p=r.project(); other(p,f='b.txt'); sh(p,'git fetch -q; git merge origin/main'); step(p,'push'); snap(p)
@case('a')
def lost_join(p=None):
    for lv in ('','level: block','level: warning'):
        p=r.project(files={'d/F1.md':'---\nid: UC1\nkind: story\n---\n\nUse it.\n'},yaml=Y()+(f'      checks:\n        rule.chk-115.{lv}\n' if lv else ''))
        sh(p,'git checkout -q -b side main; printf -- "---\nid: F2\nkind: requirement\ntraces: [UC1]\n---\n\nIt works.\n" > d/F2.md; echo s>s.txt; git add -A; git commit -qm side; git checkout -q work; git merge -q --no-commit --no-ff side; git rm -qf d/F2.md; git commit -qm join'); step(p,'push'); step(p,'pre-push'); snap(p)
        o,c=r.sh('echo "HEAD $(git rev-parse HEAD) refs/heads/x 0000000000000000000000000000000000000000" | '+SE+'pre-push origin --refs -',p); print(c,norm(o))
        sh(p,'git checkout -q main; git merge -q --ff-only work'); step(p,'push')
@case('a')
def judged_and_lists(p=None):
    for t in ('format: checks/1\nchecks: 5\n','format: checks/1\nchecks:\n  - name: lint\n    run: "exit 1"\n','- a\n- b: [\n','format: checks/1\nchecks:\n  - name: lint\n    run: "echo tab; exit 1"\n    with: change\n'):
        p=r.project(files={'.github/checks.yaml':t}); step(p,'push'); snap(p)
    p=r.project(files={'go.mod':'module m\n\ngo 1.27\n','a.go':'package m\n\nfunc A( {\n','a_test.go':'package m\n\nimport "testing"\n\nfunc TestA(t *testing.T) { t.Fatal("red") }\n'}); step(p,'push'); snap(p)
    p=r.project(files={'go.mod':'module m\n\ngo 1.27\n','a_test.go':'package m\n\nimport "testing"\n\nfunc TestA(t *testing.T) { t.Fatal("red") }\n'}); sh(p,'echo >>a_test.go; git add -A; git commit -qm t'); step(p,'push'); step(p,'push'); sh(p,'sed -i "s/t.Fatal(.red.)//" a_test.go; git commit -qam fix'); step(p,'push'); snap(p); sh(p,'echo >>a_test.go; git commit -qam again'); step(p,'push'); sh(p,'echo >>a_test.go; echo x>go.sum; git add -A; git commit -qam again2'); step(p,'push'); sh(p,'echo "package m; import _ \"nope/x\"">b.go; git add -A; git commit -qam again3'); step(p,'push'); snap(p)
def rp(places=True,**k):
    y=k.pop('yaml',None) or Y(PL if places else ''); p=r.project(yaml=y,**k); sh(p,'git init -q --bare -b x ../pub.git; git remote add pub "$(cd ..; pwd)/pub.git"; git checkout -q main; git merge -q work; git push -q; git checkout -q work'); return p
def more(p,v='0.2.0'): sh(p,f'git checkout -q main; echo {v}>VERSION; echo {v}>n.txt; git add -A; git commit -qm "feat: n {v}"; git push -q; git checkout -q work; git merge -q main')

@case('p')
def r_third(p=None): p=rp(False); put(p,{'.git/hooks/pre-commit':'#!/bin/sh\necho no commits >&2; exit 1\n'}); sh(p,'chmod +x .git/hooks/pre-commit'); rel(p); sh(p,'rm .git/hooks/pre-commit'); rel(p); rel(p); snap(p)
@case('p')
def r_go(p=None):
    G={'go.mod':'module m\n\ngo 1.27\n','a_test.go':'package m\n\nimport "testing"\n\nfunc TestA(t *testing.T) { t.Fatal("red") }\n'}
    p=rp(files=G); rel(p); snap(p); sh(p,'git checkout -q main; sed -i "s/t.Fatal(.red.)//" a_test.go; git commit -qam fix; git push -q; git checkout -q work; git merge -q main'); rel(p); snap(p)
    p=rp(files={**G,'a.go':'package m\n\nfunc A( {\n'}); rel(p); snap(p)
    p=rp(files={'t.py':'def test_a(): assert 0\n','x.rs':'fn main(){}\n'}); rel(p); snap(p)
@case('p')
def r_drafts(p=None):
    p=rp(); put(p,{'docs/need.md':'# Need\n','.se/releases/0.1.0.yaml':'x: 1\n','.se/releases/mine.yaml':'x: 1\n'}); rel(p); snap(p)

@case('p')
def dead(p=None):
    p=rp(False); put(p,{'.git/hooks/pre-commit':'#!/bin/sh\necho no commits >&2; exit 1\n'}); sh(p,'chmod +x .git/hooks/pre-commit'); rel(p); sh(p,'rm .git/hooks/pre-commit')
    for c in ('check --all','check','test','push','state'): step(p,c)
    rel(p); rel(p); step(p,'findings'); sh(p,'echo k>k; git add k; git commit -qm k'); step(p,'push'); rel(p)
    # the same after one lost answer of the disk at the tag
    p=rp(False); sh(p,'chattr +i .git/refs/tags'); rel(p); snap(p); sh(p,'chattr -i .git/refs/tags'); rel(p); snap(p); rel(p)
try:
    for who,f in C:
        if (who=='p')!=person or only and f.__name__ not in only: continue
        print('\n########',f.__name__,flush=True)
        try: f()
        except Exception as e: import traceback; print('EXC',traceback.format_exc()[-600:])
        r.sh('chattr -R -i '+r.d+'/p',r.d); subprocess.run('rm -rf '+r.d+'/p/*',shell=True)
finally: r.stop(); r.rm()
