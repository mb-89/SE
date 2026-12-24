import sys
from lib import *
ver,person=sys.argv[1],sys.argv[2]=='p'; only=sys.argv[3:]
r=Rig(ver,'cl'+sys.argv[2],person); w=r.project(); r.sh(SE+'push',w)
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
def snap(p): print(re.sub(r'[0-9]{4}-[0-9-]+T[0-9:.]+Z?','TS',norm(sh(p,'cat .se/op.log; ls .se/results | sed s,^,R:,; for f in .se/results/*.txt; do cat $f 2>/dev/null; done'))),flush=True)
def dirty(p): put(p,{'a.txt':'mine\n','u.txt':'untracked\n'})
def hook(p,body,far='far',name='update'): put(p,{f'../{far}.git/hooks/{name}':'#!/bin/sh\n'+body}); sh(p,f'chmod +x ../{far}.git/hooks/{name}')
def other(p,br='main',f='o.txt'): sh(p,f'git clone -q ../far.git ../o; cd ../o; git checkout -q {br}; echo o>{f}; git add -A; git commit -qm "feat: other"; git push -q origin {br}; rm -rf ../o')
MOVE="cd .. && rm -rf o && /usr/bin/git clone -q far.git o && cd o && /usr/bin/git checkout -q %s && echo o>o.txt && /usr/bin/git add -A && /usr/bin/git commit -qm 'feat: other' && /usr/bin/git push -q origin %s; cd ..; rm -rf o"

@case('a')
def remote_gone(p=None): p=r.project(); dirty(p); sh(p,'mv ../far.git ../x.git'); step(p,'push --bump patch'); snap(p); sh(p,'mv ../x.git ../far.git'); step(p,'push --bump patch'); snap(p)
@case('a')
def refuses(p=None): p=r.project(); dirty(p); hook(p,'echo "policy: no" >&2; exit 1\n'); step(p,'push'); snap(p); sh(p,'rm ../far.git/hooks/update'); step(p,'push'); snap(p)
@case('a')
def refuses_earlier_commits(p=None): p=r.project(); hook(p,'exit 1\n'); sh(p,'git checkout -q main; echo m>m.txt; git add -A; git commit -qm m; git checkout -q work'); step(p,'push'); snap(p)
@case('a')
def moved_between(p=None):
    p=r.project(yaml=yam('sh ../mv.sh')); put(p,{'../mv.sh':MOVE%('main','main')}); dirty(p); step(p,'push'); snap(p); put(p,{'../mv.sh':'true\n'}); step(p,'push'); snap(p)
@case('a')
def moved_before(p=None): p=r.project(); dirty(p); other(p); step(p,'push'); snap(p)
@case('a')
def apart(p=None): p=r.project(); other(p); sh(p,'git checkout -q main; echo q>q.txt; git add -A; git commit -qm q; git checkout -q work'); dirty(p); step(p,'push'); snap(p); sh(p,'git merge -q origin/main -m j'); step(p,'push'); snap(p)
@case('a')
def conflict(p=None): p=r.project(); other(p,f='b.txt'); dirty(p); step(p,'push --bump minor'); snap(p); sh(p,'git stash; git merge origin/main; echo z>b.txt; git add b.txt; git commit -qm j; git stash pop'); step(p,'push --bump minor'); snap(p)
@case('a')
def red_check(p=None): p=r.project(); I='---\nid: REQ-00001\nkind: requirement\n---\n# D\n\nThe text.\n'; put(p,{'x.md':I,'y.md':I}); sh(p,'git add -A; git commit -qm docs'); dirty(p); step(p,'push'); snap(p); sh(p,'git rm -qf y.md; git commit -qm fix'); step(p,'push'); snap(p)
@case('a')
def red_test(p=None): p=r.project(yaml=yam('sh t.sh'),files={'t.sh':'echo boom; exit 1\n'}); dirty(p); step(p,'push --bump patch'); snap(p); sh(p,'echo true>t.sh; git add t.sh; git commit -qm fix'); step(p,'push --bump patch'); snap(p); sh(p,'echo c>c.txt; git add c.txt; git commit -qm c'); step(p,'push')
@case('a')
def red_both(p=None): p=r.project(yaml=yam('sh t.sh'),files={'t.sh':'echo boom; exit 1\n','.github/checks.yaml':'checks:\n  - name: lint\n   bad: [\n'}); dirty(p); step(p,'push'); snap(p)
@case('a')
def test_changes_files(p=None): p=r.project(yaml=yam('echo t > a.txt; echo t > b.txt; echo new > n.txt')); dirty(p); step(p,'push'); snap(p); print(sh(p,'git status --porcelain; git stash list')); step(p,'push'); snap(p)
@case('a')
def killed_then_commit(p=None):
    p=r.project(yaml=yam('sleep 6')); dirty(p); r.sh('( '+SE+'push & sleep 3; kill -9 $!; wait) >/dev/null 2>&1',p); snap(p); sh(p,'echo k>k.txt; git add k.txt; git commit -qm "on the detached head"'); sh(p,'sed -i s/sleep/#sleep/ se.yaml; git stash list'); step(p,'push'); snap(p)
@case('a')
def killed_then_other_branch(p=None):
    p=r.project(yaml=yam('sleep 6')); dirty(p); r.sh('( '+SE+'push & sleep 3; kill -9 $!; wait) >/dev/null 2>&1',p); sh(p,'git checkout -q -b w2 main; echo k>k.txt; git add k.txt; git commit -qm k2'); step(p,'push',t=60); snap(p)
@case('a')
def two_at_once(p=None):
    p=r.project(yaml=yam('sleep 5')); r.sh(SE+'push > ../one.out 2>&1 & sleep 2.5; '+SE+'push > ../two.out 2>&1; wait',p); print(norm(sh(p,'cat ../one.out; echo; cat ../two.out'))); snap(p)
@case('a')
def broken_record(p=None): p=r.project(); sh(p,'mkdir -p .se/results; printf "branch: [\\n  x: y\\n: :" > .se/results/push.yaml'); step(p,'push'); snap(p)
@case('a')
def record_is_folder(p=None): p=r.project(); dirty(p); sh(p,'mkdir -p .se/results/push.yaml/x'); step(p,'push --bump patch'); snap(p)
@case('a')
def readonly_results(p=None): p=r.project(); dirty(p); step(p,'state >/dev/null'); sh(p,'mkdir -p .se/results; chattr +i .se/results'); step(p,'push --bump patch'); snap(p); sh(p,'chattr -i .se/results'); step(p,'push --bump patch'); snap(p)
@case('a')
def readonly_git(p=None): p=r.project(); dirty(p); print(sh(p,'chattr +i .git/refs/heads .git/refs/heads/* 2>&1')); step(p,'push'); snap(p); sh(p,'chattr -i .git/refs/heads .git/refs/heads/*'); step(p,'push'); snap(p)
@case('a')
def readonly_objects(p=None): p=r.project(); dirty(p); sh(p,'chattr +i .git/objects'); step(p,'push --bump patch'); snap(p); sh(p,'chattr -i .git/objects'); step(p,'push --bump patch'); snap(p)
@case('a')
def version_bad(p=None):
    for t in ('one\ntwo\n','','1.2\n','1.2.3-rc1\n'):
        p=r.project(files={'VERSION':t}); step(p,'push --bump patch')
    p=r.project(); sh(p,'git rm -q VERSION; git commit -qm gone'); step(p,'push --bump patch'); snap(p); step(p,'push')
    p=r.project(); put(p,{'VERSION':'9.9.9\n'}); step(p,'push --bump patch'); snap(p); step(p,'push --bump huge'); 
    p=r.project(yaml=Y(v=False)); step(p,'push --bump patch'); p=r.project(yaml=Y(v=False)+"        release.version-file: .se/x\n"); step(p,'push --bump patch'); p=r.project(yaml=Y(v=False)+"        release.version-file: ../x\n"); step(p,'push --bump patch'); snap(p)
@case('a')
def version_conflict(p=None): p=r.project(); sh(p,'git checkout -q -b w2 main; echo c>c.txt; git add -A; git commit -qm c'); step(p,'push --bump minor'); sh(p,'git checkout -q work'); step(p,'push --bump patch'); snap(p)
@case('a')
def settings_broken(p=None):
    p=r.project(); put(p,{'se.yaml':'project:\n  name: proj\n a: [\n'}); step(p,'push --bump patch'); step(p,'release'); step(p,'pre-push'); snap(p)
    p=r.project(yaml=Y()+'        release.branch: 5\n'); step(p,'push'); step(p,'release'); step(p,'pre-push'); snap(p)
    p=r.project(); put(p,{'se.local.yaml':'a: [\nb: : c\n'}); step(p,'push'); step(p,'release'); step(p,'pre-push'); snap(p)
@case('a')
def pre_push(p=None):
    p=r.project(); sh(p,'git checkout -q main; git merge -q work'); step(p,'pre-push'); step(p,'pre-push origin'); step(p,'pre-push nowhere'); step(p,'pre-push --x'); step(p,'pre-push a b')
    L='h=$(git rev-parse HEAD); f=$(git rev-parse origin/main); z=0000000000000000000000000000000000000000; '
    for x in ('echo "refs/heads/main $h refs/heads/main $f"','echo "refs/heads/main $h refs/heads/main"','echo "x $z refs/heads/main $f"','echo "refs/heads/main $h refs/heads/main $z"','echo "refs/heads/main $h refs/heads/main 1111111111111111111111111111111111111111"','echo "refs/heads/work $f refs/heads/main $h"','echo "HEAD $h refs/heads/release $z"','echo "HEAD $h refs/heads/side $z"','(echo "HEAD $h refs/heads/side $z"; echo "HEAD $f refs/heads/main $z")','true'):
        o,c=r.sh(L+x+' | '+SE+'pre-push origin --refs -',p); print('$',x,f'[{c}]',norm(o))
    I='---\nid: REQ-00001\nkind: requirement\n---\n# D\n\nThe text.\n'; put(p,{'x.md':I,'y.md':I}); sh(p,'git add -A; git commit -qm docs'); step(p,'pre-push'); o,c=r.sh(L+'echo "HEAD $h refs/heads/release $z" | '+SE+'pre-push origin --refs -',p); print(c,norm(o)); put(p,{'x.md':'other\n'}); step(p,'pre-push'); step(p,'pre-push --on'); print(norm(sh(p,'git push origin main 2>&1'))); snap(p)
@case('a')
def on_main(p=None):
    p=r.project(); sh(p,'git checkout -q main; echo z>z.txt; git add -A; git commit -qm z'); dirty(p); step(p,'push --bump patch'); hook(p,'exit 1\n'); step(p,'push'); snap(p); sh(p,'rm ../far.git/hooks/update'); step(p,'push'); step(p,'push'); snap(p)
    p=r.project(); other(p); sh(p,'git checkout -q main; echo z>z.txt; git add -A; git commit -qm z'); step(p,'push'); snap(p)
    p=r.project(remote=False); sh(p,'git checkout -q main'); step(p,'push'); step(p,'push --bump patch')
@case('a')
def nothing(p=None):
    p=r.project(); step(p,'push'); step(p,'push'); step(p,'push --bump patch'); sh(p,'git checkout -q --detach'); step(p,'push'); step(p,'release'); snap(p)
@case('a')
def held_branch(p=None): p=r.project(); sh(p,'git worktree add -q ../wt main; echo d>>../wt/a.txt'); step(p,'push'); snap(p); other(p); step(p,'push'); snap(p)
@case('a')
def untracked_in_way(p=None): p=r.project(); other(p); put(p,{'o.txt':'my own\n'}); step(p,'push'); snap(p)
@case('a')
def card(p=None):
    F={'.flow/flow.html':'x\n'}
    p=r.project(files=F); step(p,'push'); 
    p=r.project(files=F,branch='work/12',remote=False); step(p,'push')
    p=r.project(files=F,branch='work/12'); dirty(p); other(p); step(p,'push'); snap(p); step(p,'push'); sh(p,'echo c>c.txt; git add c.txt; git commit -qm c'); hook(p,'exit 1\n'); step(p,'push --bump patch'); snap(p); sh(p,'rm ../far.git/hooks/update; git clone -q ../far.git ../o; cd ../o; git checkout -q work/12; echo x>x.txt; git add -A; git commit -qm x; git push -q'); step(p,'push'); snap(p); sh(p,'git merge -q origin/work/12 -m j'); step(p,'push'); snap(p)
    p=r.project(files=F,branch='work/12'); other(p,f='b.txt'); step(p,'push'); snap(p)
@case('a')
def silent(p=None):
    k=socket.socket(); k.bind(('127.0.0.1',0)); k.listen(5); p=r.project(); dirty(p); sh(p,f'git remote set-url origin git://127.0.0.1:{k.getsockname()[1]}/x.git'); t=time.time(); step(p,'push',t=240); snap(p); print('seconds',round((time.time()-t)/15)*15); k.close()
@case('a')
def rel_agent(p=None):
    p=r.project(); sh(p,'git checkout -q main; git merge -q work; git push -q; git checkout -q work'); step(p,'release',agent=True); snap(p); dirty(p); step(p,'release'); snap(p)

def rp(places=True,**k):
    y=k.pop('yaml',None) or Y(PL if places else ''); p=r.project(yaml=y,**k); sh(p,'git init -q --bare -b x ../pub.git; git remote add pub "$(cd ..; pwd)/pub.git"; git checkout -q main; git merge -q work; git push -q; git checkout -q work'); return p
def more(p,v='0.2.0'): sh(p,f'git checkout -q main; echo {v}>VERSION; echo {v}>n.txt; git add -A; git commit -qm "feat: n {v}"; git push -q; git checkout -q work; git merge -q main')
@case('p')
def r_no_then_yes(p=None): p=rp(); rel(p,'n\n'); snap(p); rel(p); snap(p); rel(p); more(p); rel(p,'\n'); more(p,'0.3.0'); rel(p); snap(p)
@case('p')
def r_branch_refused(p=None): p=rp(); hook(p,'case $1 in refs/heads/release) echo "no release" >&2; exit 1;; esac\n'); rel(p); snap(p); sh(p,'rm ../far.git/hooks/update'); rel(p); snap(p)
@case('p')
def r_tag_refused(p=None): p=rp(); hook(p,'case $1 in refs/tags/*) echo "no tags" >&2; exit 1;; esac\n'); rel(p); snap(p); rel(p); sh(p,'rm ../far.git/hooks/update; git push -q origin v0.1.0'); rel(p,'n\n'); rel(p); snap(p); rel(p)
@case('p')
def r_tag_refused_no_places(p=None): p=rp(False); hook(p,'case $1 in refs/tags/*) echo "no tags" >&2; exit 1;; esac\n'); rel(p); snap(p); rel(p)
@case('p')
def r_moved_at_question(p=None):
    p=rp(); more(p,'0.1.5'); rel(p); more(p); rel(p,at=lambda:other(p,'release')); snap(p); rel(p); snap(p)
@case('p')
def r_gone_at_question(p=None): p=rp(); rel(p,at=lambda:sh(p,'mv ../far.git ../x.git')); snap(p); sh(p,'mv ../x.git ../far.git'); rel(p); snap(p)
@case('p')
def r_place_gone(p=None): p=rp(); rel(p,at=lambda:sh(p,'mv ../pub.git ../x.git')); snap(p); rel(p); sh(p,'mv ../x.git ../pub.git'); rel(p); snap(p)
@case('p')
def r_place_foreign(p=None): p=rp(); sh(p,'mkdir ../place; echo mine>../place/mine.txt'); rel(p); snap(p); sh(p,'rm -r ../place'); rel(p); sh(p,'echo changed>../place/dev/index.html; echo x>../place/dev/mine.txt'); more(p); rel(p); snap(p)
@case('p')
def r_place_readonly(p=None): p=rp(); sh(p,'mkdir ../place; chattr +i ../place'); rel(p); snap(p); sh(p,'chattr -i ../place'); rel(p); snap(p)
@case('p')
def r_tag_exists(p=None):
    p=rp(); sh(p,'git tag v0.1.0 main~1'); rel(p); snap(p); p=rp(); sh(p,'git -C ../far.git tag v0.1.0 main'); rel(p); snap(p); rel(p)
    p=rp(False,yaml=Y(v=False)); sh(p,'git tag v0.1.0 main~1; git tag 0.1.1 main~1; git tag nope main'); rel(p); snap(p)
@case('p')
def r_version_bad(p=None): p=rp(files={'VERSION':'one\ntwo\n'}); rel(p); snap(p); p=rp(yaml=Y(PL,v=False)+'        release.version-file: gone.txt\n'); rel(p); snap(p)
@case('p')
def r_no_file(p=None): p=rp(False,yaml=Y(v=False)); rel(p); snap(p); sh(p,'git checkout -q main; echo n>n; git add -A; git commit -qm "fix!: n"; git push -q; git checkout -q work'); rel(p); snap(p)
@case('p')
def r_dirty(p=None): p=rp(); put(p,{'a.txt':'mine\n'}); rel(p); snap(p); sh(p,'git checkout a.txt; echo m>m.txt; git add m.txt; git commit -qm m; echo m>m2.txt; git add m2.txt'); rel(p); sh(p,'git commit -qm m2'); rel(p); snap(p)
@case('p')
def r_conflict(p=None): p=rp(); rel(p); sh(p,'git checkout -q release; echo r>a.txt; git commit -qam r; git push -q origin release; git checkout -q main; echo m>a.txt; git commit -qam m; git push -q; git checkout -q work; git merge -q main'); rel(p); snap(p)
@case('p')
def r_apart(p=None): p=rp(); rel(p); other(p,'release'); sh(p,'git checkout -q release; echo r>r.txt; git add -A; git commit -qm r; git checkout -q main'); rel(p); snap(p)
@case('p')
def r_red(p=None):
    I='---\nid: REQ-00001\nkind: requirement\n---\n# D\n\nThe text.\n'
    p=rp(files={'x.md':I,'y.md':I}); rel(p); snap(p)
    p=rp(yaml=yam('echo boom; exit 1',PL)); rel(p); snap(p)
@case('p')
def r_build(p=None):
    for b in ('echo oops; exit 3','echo x > made.txt','true','mkdir -p dist/a dist/p','mkdir -p dist/a; echo > dist/a/x'):
        p=rp(yaml=Y(PL.replace(PL.split('"')[1],b))); rel(p); snap(p)
@case('p')
def r_places_bad(p=None):
    for b in ('dist','.','/','..','nope#x','origin#main','origin#release','pub#','~/place2',"../proj/../place"):
        p=rp(yaml=Y(PL.replace('../place, pub#pages','"'+b+'"'))); print('--',b); rel(p,'n\n')
    snap(p)
@case('p')
def r_killed_at_question(p=None):
    p=rp(); put(p,{'u.md':'u\n'}); sh(p,'echo u.md>>.git/info/exclude'); 
    def k(): 
        for d in glob.glob('/proc/[0-9]*'):
            try:
                if os.readlink(d+'/exe')==r.d+'/home/.se/bin/se': os.kill(int(d[6:]),9)
            except OSError: pass
    rel(p,at=k); snap(p); rel(p); snap(p)
@case('p')
def r_record_blocked(p=None): p=rp(False); sh(p,'mkdir -p .se/releases; chattr +i .se/releases'); rel(p); snap(p); sh(p,'chattr -i .se/releases'); rel(p); snap(p)
@case('p')
def r_no_remote(p=None): p=r.project(remote=False); sh(p,'git checkout -q main; git merge -q work'); rel(p); snap(p); rel(p)
@case('p')
def r_commit_hook(p=None): p=rp(False); put(p,{'.git/hooks/pre-commit':'#!/bin/sh\necho no commits >&2; exit 1\n'}); sh(p,'chmod +x .git/hooks/pre-commit'); rel(p); snap(p); sh(p,'rm .git/hooks/pre-commit'); rel(p); snap(p)
@case('p')
def r_private(p=None): p=rp(False); sh(p,'git checkout -q main; git commit -q --allow-empty -m "feat: x" -m "Release-Note: a line (12)"; git push -q; git checkout -q work; git merge -q main'); rel(p); print(sh(p,'git tag -l --format="%(contents)"')); snap(p)
try:
    for who,f in C:
        if (who=='p')!=person or only and f.__name__ not in only: continue
        print('\n########',f.__name__,flush=True)
        try: f()
        except Exception as e: import traceback; print('EXC',traceback.format_exc()[-600:])
        r.sh('chattr -R -i '+r.d+'/p',r.d); subprocess.run('rm -rf '+r.d+'/p/*',shell=True)
finally: r.stop(); r.rm()
