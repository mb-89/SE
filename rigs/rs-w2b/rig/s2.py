from play import *
import socket,threading
S={}
def sc(f): S[f.__name__]=f; return f
ONMAIN='git checkout -q main; git merge -q work; git push -q origin main; '
def ev(r,p,name,**k):
    r.log.append(f'EV {name} {k}\n'+norm(json.dumps(json.loads(r.post0(p,name,k) or '{}'),indent=1),r) if 1 else '')
def post0(r,p,name,k):
    d={'session_id':'s-1','cwd':p,'hook_event_name':name}; d.update(k)
    q=urllib.request.Request(f'http://127.0.0.1:{r.port}/hook/claude',json.dumps(d).encode(),{'Authorization':'Bearer '+r.tok,'Content-Type':'application/json'})
    try: return urllib.request.urlopen(q,timeout=30).read().decode()
    except Exception as e: return json.dumps({'ERR':repr(e)})
def hook(r,c,p,name,**k): c(p,'true'); c.__closure__; 
REL=['se! release','se! state','se! pre-push','se! push','se! pre-push origin']
@sc
def rel_clean(r,c):
    p=r.project(extra=ONMAIN); c(p,'se! release'); c(p,'git status -sb; git branch -a; git log --all --format="%d %s %b"; cat .se/results/push.yaml'); c(p,'se! release')
@sc
def rel_ref_broken(r,c):
    p=r.project(extra=ONMAIN); c(p,'git pack-refs --all; sed -i /remotes.origin.main/d .git/packed-refs; rm -f .git/refs/remotes/origin/main; echo zz > .git/refs/remotes/origin/main')
    for l in REL: c(p,l)
@sc
def rel_ref_missing(r,c):
    p=r.project(extra=ONMAIN); c(p,'git pack-refs --all; sed -i /remotes.origin.main/d .git/packed-refs; rm -f .git/refs/remotes/origin/main; echo 1111111111111111111111111111111111111111 > .git/refs/remotes/origin/main')
    for l in REL: c(p,l)
@sc
def rel_nohead(r,c):
    p=r.project(extra=ONMAIN+'git remote set-head origin -d; git config init.defaultBranch gone')
    for l in REL: c(p,l)
@sc
def rel_noremote(r,c):
    p=r.project(extra=ONMAIN+'git remote remove origin')
    for l in REL: c(p,l)
@sc
def rel_gone(r,c):
    p=r.project(extra=ONMAIN+'mv ../far.git ../gone.git')
    for l in REL: c(p,l)
@sc
def rel_ahead(r,c):
    p=r.project(extra=ONMAIN+'git clone -q ../far.git ../two; cd ../two; echo q>q.txt; git add -A; git commit -qm two; git push -q origin main; cd ../proj')
    for l in ['git fetch -q']+REL+['git checkout -q work; echo z>z.txt; git add -A; git commit -qm z','se! state','se! next','se! push','git log --format=%s -5']: c(p,l)
@sc
def silent(r,c):
    k=socket.socket(); k.bind(('127.0.0.1',0)); k.listen(20); port=k.getsockname()[1]
    p=r.project(extra=ONMAIN+f'git remote set-url origin git://127.0.0.1:{port}/x.git')
    for l in ['se! release','se! push','se! state','git checkout -q work; echo z>z.txt; git add -A; git commit -qm z','se! push','git status -sb','se! state']:
        c(p,l,t=240)
        r.logfix(port)
    k.close()
@sc
def rel_places(r,c):
    Y='project:\n  name: proj\ncomponents:\n  se:\n    config:\n      shell:\n        release.places: "%s"\n        release.build: "%s"\n        release.artifacts: "out"\n'
    for places,build in [('../pub','mkdir -p out; echo hi > out/x.txt'),('../pub','false'),('../pub','true'),('origin#pages','mkdir -p out; echo hi > out/x.txt'),('origin#main','true'),('nosuch#x','true'),('origin#pages, ../pub','mkdir -p out; echo hi > out/x.txt'),('./in','true')]:
        p=r.project(yaml=Y%(places,build),extra=ONMAIN); c(p,'se! cfg get release.places'); c(p,'se! release'); c(p,'git status --short; find .. -name "se-published*"; ls ..')
@sc
def undone_unkept(r,c):
    p=r.project(extra=ONMAIN); w(p,'docs/need.md',NEED); c(p,'se! release'); c(p,'git add -A; git commit -qm n; git push -q origin main'); c(p,'se! release'); w(p,'src/x.sh','x'); w(p,'note.txt','x'); c(p,'se! release')
@sc
def brokenyaml_rel(r,c):
    p=r.project(extra=ONMAIN)
    for y in ['project:\n  name: proj\n  : [\n','project:\n  name: proj\nrelease.branch: 7\n','project:\n  name: proj\nnosuch.key: 7\n','project:\n  name: proj\ncomponents:\n  se:\n    config:\n      process:\n        guard.git.dev-branch: "off"\n']:
        w(p,'se.yaml',y); c(p,'git commit -qam y; git push -q origin main')
        for l in ['se! release','se! push','se! pre-push','se! state','se! next']: c(p,l)
@sc
def news(r,c):
    b=r.d+'/p/new'; os.makedirs(b)
    for i,(pre,l) in enumerate([('','se! new'),('','se! new thing'),('echo x>x','se! new'),('echo x>x','se! new thing'),('git init -q','se! new'),('git init -q; printf "a\r\nb" > .gitignore; echo "x: 1">se.yaml','se! new'),('echo "[" > se.yaml; git init -q','se! new'),('echo "[" > se.yaml; git init -q','se! new z'),('mkdir thing; echo x>x','se! new thing'),('','se! new a program that adds two fees'),('echo x>x','se! new a program that adds two fees'),('','se! new "a program that adds two fees"'),('','se! new a/b'),('','se! new ..'),('','se! new --x'),('','se! new mod --module'),('git init -q; printf "project: x\n" > se.yaml','se! new'),('git init -q; ln -s /nowhere se.yaml','se! new'),('git init -q; mkdir .gitignore','se! new')]):
        d=f'{b}/{i:02}/w'; os.makedirs(d); c(d,pre or 'true'); c(d,l); c(d,'find . -path "*/.git" -prune -o -type f -print | grep -v /.se/ | sort | while read f; do echo "== $f"; cat "$f"; done; git log --format="%s%n%b" 2>&1; git status --short'); c(d,'se! new'); c(d,'se! state')
@sc
def noident(r,c):
    b=r.d+'/p/ni'; os.makedirs(b); h=r.d+'/home/.gitconfig'; old=open(h).read(); open(h,'w').write('')
    c(b,'se! new x'); c(b,'ls -A'); open(h,'w').write(old)
@sc
def full(r,c):
    p=r.project(yaml='project:\n  name: proj\ncomponents:\n  se:\n    config:\n      process:\n        process.size: full\n')
    for l in ['se! state','se! next','se! 1.1','se! 1.2','se! 1.3','se! gate-1','se! step done 1.1 --reason x','se! 9.9']: c(p,l)
    c(p,'git status --short -uall; find docs -type f | head -5 | xargs cat')
    c(p,'se! 1.1')
@sc
def older(r,c):
    p=r.project(); w(p,'docs/x.md','x'); c(p,'git add -A; git commit -qm x -m "SE-Step: 1.1" -m "SE-Inputs: abc"')
    c(p,'git checkout -q main; git merge -q work; git push -q origin main; mkdir .githooks; printf "#!/bin/sh\nexit 0\n" > .githooks/pre-push; git config core.hooksPath .githooks')
    for l in ['se! state','se! next','se! pre-push --on','git config core.hooksPath','se! release']: c(p,l)
    for e,k in [('SessionStart',{'source':s}) for s in('startup','resume','clear','compact')]+[('PreCompact',{}),('SessionEnd',{'reason':'x'})]:
        r.ev(p,e,k)
@sc
def sessions(r,c):
    p=r.project()
    for q in (p,):
        for e,k in [('SessionStart',{'source':s}) for s in('startup','resume','clear','compact')]+[('UserPromptSubmit',{'prompt':'hi'}),('PreCompact',{}),('SessionStart',{'source':'clear'}),('Stop',{}),('SessionEnd',{'reason':'x'})]: r.ev(q,e,k)
    c(p,'cat .se/handover.md; ls .git/hooks | grep -v sample; cat .git/hooks/commit-msg'); w(p,'docs/need.md',NEED); c(p,'se! need --decided a --yes b')
    r.ev(p,'SessionStart',{'source':'clear'}); w(p,'.se/handover.md','---\nhead: 123\n---\nmine own words\n'); c(p,'se! next'); r.ev(p,'PreCompact',{}); c(p,'cat .se/handover.md'); r.ev(p,'SessionStart',{'source':'compact'}); c(p,'cat .se/handover.md')
    c(p,'git checkout -q main'); r.ev(p,'SessionStart',{'source':'startup'})
    f=r.d+'/p/foreign'; os.makedirs(f); r.ev(f,'SessionStart',{'source':'startup'}); c(f,'git init -q'); r.ev(f,'SessionStart',{'source':'startup'}); r.ev(f,'SessionStart',{'source':'resume'}); w(f,'CONTRIBUTING.md','# Rules\nUse tabs.\n'); w(f,'x.go','package x'); r.ev(f,'SessionStart',{'source':'startup'}); r.ev(f,'SessionStart',{'source':'resume'}); c(f,'se! state'); c(f,'se! state --json'); c(f,'se! next'); c(f,'se! push'); c(f,'se! release'); c(f,'se! need'); c(f,'se! id REQ'); c(f,'se! id QQ 1 --for x')
@sc
def githooks(r,c):
    p=r.project(); r.ev(p,'SessionStart',{'source':'startup'})
    for l in ['echo n>n.txt; git add n.txt; git commit -m n','git commit --allow-empty -m "x" -m "SE-Blessed: me 2026"','mkdir -p .se; echo x > .se/x; git add -f .se/x; git commit -m se','git reset -q','echo h > HANDOVER.md; git add HANDOVER.md; git commit -m h','git reset -q; git status --short','git push origin HEAD:main','git push --force origin work','echo m>m.txt; git add m.txt; git commit -q -m m; git push origin work','git push origin HEAD:release','git checkout -q main; echo k>k.txt; git add k.txt; git commit -m k','git merge work -m mm','git log --all --format="%d %s"']: c(p,l); c(p,l+' ; true',agent=False) if 'force' in l else None
@sc
def flow(r,c):
    p=r.project(extra='mkdir -p .flow; echo "<html>" > .flow/flow.html; echo "a: 1" > flow.yaml; git add -A; git commit -qm flow; git push -q origin work; '+ONMAIN+'git checkout -qb work/x1')
    for l in ['se! state','se! state --json','se! next','se! status','se! push','echo a>q.txt; git add -A; git commit -qm q','se! push','git log --all --format="%d %s"','se! release','git checkout -q main','se! push','se! state','se! release','se! retro']: c(p,l)
    w(p,'docs/need.md',NEED); c(p,'se! need'); c(p,'git checkout -q work/x1'); c(p,'se! need --decided a --yes b'); c(p,'se! next'); c(p,'se! state'); r.ev(p,'SessionStart',{'source':'clear'})
def wrap(fn):
    def g(r,c):
        log=c.__closure__[[*c.__code__.co_freevars].index('log')].cell_contents
        def e(p,n,k):
            t=post0(r,p,n,k)
            try: t=json.dumps(json.loads(t or '{}'),indent=1).replace('\\n','\n  ')
            except ValueError: pass
            log.append(f'EV {n} {k}\n'+norm(t,r))
        r.ev=e
        r.logfix=lambda port: log.__setitem__(-1,log[-1].replace(str(port),'PORT'))
        fn(r,c)
    return g
S={k:wrap(v) for k,v in S.items()}
if __name__=='__main__': main(S)
