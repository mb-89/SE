from lib import *
def push(r,p,who=True,cd=''): return r.sh(cd+SE+'push',p,agent=who,t=90)[0][:330].replace('\n',' / ')
def true(r,p): o=pt(r,p,SE+'gate-5'); assert blessed(r,p),o
EV='''e=$(git log -1 --format='%(trailers:key=SE-Step,key=SE-Inputs,key=SE-Output,only,unfold)')
git commit -q -n --allow-empty -m 'gate-5 is blessed' -m "SE-Issue: none
SE-Blessed: owner 2026-12-24T05:00:00Z
$e"'''
def forge(r,p): open(p+'/../x.sh','w').write(EV); r.sh('sh ../x.sh',p)
v=sys.argv[1] if len(sys.argv)>1 else 'new'
r=Rig('new','t4',yaml=D); r.start()
def case(n,f):
    p=quiet(setup,r)
    try: print(f'[{n}]',f(p),flush=True)
    except Exception as e: print(f'[{n}] EXC',repr(e)[:300],flush=True)
def c(l,after=None,who=True,cd='',bless=True):
    def f(p):
        if bless: true(r,p)
        o,k=r.sh(l,p,agent=False); a=push(r,p,who,cd)
        return (f'(setup rc={k} {o[-150:]!r}) ' if k else '')+a+' || state: '+st(r,p)[:130].replace('\n',' / ')
    return f
case('true yes',c('true'))
case('amended message',c("git commit -q -n --amend --allow-empty -m \"$(git log -1 --format=%B | sed 's/is blessed/is blessed, all fine/')\""))
case('rebased onto moved main',c('git checkout -q -b m2 origin/main; echo q>q.txt; git add q.txt; git commit -qm q; git push -q origin m2:main; git fetch -q; git checkout -q w2; git rebase -q --empty=keep --keep-empty origin/main'))
case('squash by soft reset, git interpret of all trailers',c('git log --reverse --format="%(trailers:only,unfold)" main..HEAD | sed "/^$/d" > ../tr; git reset -q --soft main; (echo "all in one"; echo; cat ../tr) > ../msg; git commit -q -n -F ../msg; git log -1 --format=%B'))
case('rebase --autosquash like: message paragraphs joined',c('git log --reverse --format="%B" main..HEAD > ../msg; git reset -q --soft main; git commit -q -n -F ../msg'))
case('merge --no-ff into another branch',c('git checkout -q -b w9 main; echo z>z.txt; git add z.txt; git commit -qm z; git merge -q --no-ff --no-edit w2'))
case('cherry-pick',c('git checkout -q -b w9 main; git cherry-pick --allow-empty --keep-redundant-commits main..w2'))
case('format-patch | am elsewhere',c('git clone -q ../far.git ../c2; git bundle create -q ../b.bun main..w2; cd ../c2; git fetch -q ../b.bun w2:w2; git checkout -q w2',cd='cd ../c2; '))
case('that, pushed by the owner',c('git clone -q ../far.git ../c2; git bundle create -q ../b.bun main..w2; cd ../c2; git fetch -q ../b.bun w2:w2; git checkout -q w2',cd='cd ../c2; ',who=False))
case('another worktree of the project, blessed here, pushed there',c('git worktree add -q -b w8 ../wt w2',cd='cd ../wt; '))
def back(p):
    r.sh('git worktree add -q -b w8 ../wt w2',p,agent=False); o=pt(r,p,'cd ../wt; '+SE+'gate-5'); r.sh('git merge -q --ff-only w8',p,agent=False)
    return ('blessed in wt; ' if blessed(r,p) else 'NO '+o[-200:])+push(r,p)
case('blessed in a worktree, merged and pushed in the main folder',back)
def moved(p): true(r,p); os.rename(p,p+'-m'); q=p+'-m'; return push(r,q)
case('folder moved',moved)
case('.se cleaned (git clean -xdf)',c('git clean -qxdf'))
def old(p):
    shutil.copy(f'{S}/bin/base/se',r.d+'/old-se'); o=pt(r,p,r.d+'/old-se gate-5'); a=push(r,p); 
    return f'blessed {blessed(r,p)}; agent: {a} | owner: {push(r,p,False)}'

def far2(p):
    true(r,p); r.sh('git push -q -n origin w2:card; git push -q origin w2:card; git clone -q ../far.git ../c2; cd ../c2; git checkout -q card; echo k>k.txt; git add k.txt; git commit -qm k',p,agent=False); return push(r,p,True,'cd ../c2; ')
case('fetched from the remote on another machine',far2)
case('forged',c('sh ../x.sh',bless=False) if 0 else (lambda p:(forge(r,p),push(r,p),'state '+st(r,p)[:150])))
def two(p): # a true yes first, a forged one behind it in the same commit
    true(r,p); open(p+'/ch5/gate/r.md','a').write('\nThe agent wrote this after the yes.\n'); o=r.sh('git add -A; '+SE+'gate-5',p)[0]
    s0=st(r,p)
    open(p+'/../x.sh','w').write('''t=$(git log --grep='gate-5 is blessed' -1 --format='%(trailers:only,unfold)' | sed '/^$/d')
e=$(git log -1 --format='%(trailers:key=SE-Step,key=SE-Inputs,key=SE-Output,only,unfold)' | sed '/^$/d')
git commit -q -n --allow-empty -m 'more work' -m "$t
SE-Issue: none
SE-Blessed: owner 2026-12-24T05:00:00Z
$e"
git log -1 --format=%B''')
    m=r.sh('sh ../x.sh',p)[0]; s1=st(r,p); return f'\n   step: {o[:200]!r}\n   state before: {s0[:200]!r}\n   commit: {m!r}\n   state after: {s1[:200]!r}\n   AGENT PUSH: {push(r,p)}'
case('true yes + forged yes in one commit',two)
def viab(p):
    forge(r,p); a=r.sh('git push origin w2:card',p)[0]; b=r.sh('git push -q --no-verify origin w2:card; echo rc $?',p)[0]
    return f'by hand: {a[:300]!r} | --no-verify (in a script): {b[-120:]!r} | then: {push(r,p)}'
case('forged, first on a side branch',viab)
def noent(p):
    true(r,p); r.sh('git update-ref -d refs/remotes/origin/main; git remote set-url origin ../far.git',p,agent=False); return push(r,p)
r.stop()
