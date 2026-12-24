from w import *
import re,mut,random,difflib,itertools
seed0,rounds,n=map(int,sys.argv[1:4]); cmds=sys.argv[4:]
bad=0
mut.PLANT['.yaml']+=['project:','components:\n  se:\n    config:\n      rule:\n        chk-009.level: {value: error, why: t}']
def cmp(tag,a,b,log):
    global bad
    nz=lambda t: (re.sub(r'\d+ms|\d+\.\d+ s|\d+ ms','T',re.sub(r'checked \d+ files' if 'fresh' in tag else 'zzzz','checked',re.sub(r'(g-[a-z]+\d+|env-[on])/','f/',t[0]))),t[1])
    a,b=nz(a),nz(b)
    if 'findings' in tag: a=(sorted(a[0].split('\n')),a[1]); b=(sorted(b[0].split('\n')),b[1])
    if a==b: return
    if 'findings' in tag: a=('\n'.join(a[0]),a[1]); b=('\n'.join(b[0]),b[1])
    bad+=1; print('DIFF',tag,a[1],b[1]); A,B=a[0].split('\n'),b[0].split('\n')
    if sorted(A)==sorted(B): print('  order only')
    for l in list(difflib.unified_diff(A,B,lineterm='',n=0))[2:12]: print('   ',l[:330])
    print('   muts',log[-n:][:12],flush=True)
E={'GIT_AUTHOR_DATE':'2026-01-01T00:00:00Z','GIT_COMMITTER_DATE':'2026-01-01T00:00:00Z'}
for s in range(seed0,seed0+rounds//10+1):
    D={v:f'{S}/g-{v}{s}/proj' for v in 'on'}
    for v in 'on':
        shutil.rmtree(f'{S}/g-{v}{s}',ignore_errors=True); shutil.copytree(S+'/base',D[v])
        sh(v,'git init -q --bare ../far.git; git init -q -b main .; git add -A; git commit -qm one; git remote add origin ../far.git; git push -q -u origin main; git remote set-head origin main; git checkout -qb work',D[v],**E)
        r=se(v,'check --all',D[v]); 
    print(s,r[0][:60],flush=True)
    log=[]
    for r in range(10):
        sd=s*1000+r
        for v in 'on': log1=[]; mut.mutate(D[v],random.Random(sd),n,log1)
        log+=log1
        if r%4==1:
            for v in 'on': sh(v,'git add -A; git commit -qm x --no-verify',D[v],**E)
        if r==6:
            for v in 'on': sh(v,'git push -q --no-verify origin HEAD:main',D[v],**E)
        for q in cmds:
            a=se('o',q,D['o']); b=se('n',q,D['n']); cmp(f'{sd} old/new {q}',a,b,log)
        shutil.rmtree(f'{S}/g-fx{sd-1}',ignore_errors=True); F=f'{S}/g-fx{sd}'; os.makedirs(F)
        subprocess.run(['cp','-a',D['n'],F+'/proj']); subprocess.run(['cp','-a',D['n']+'/../far.git',F+'/far.git'])
        f=se('n','check --all',F+'/proj'); i=se('n','check --all',D['n']); cmp(f'{sd} fresh/incr',f,i,log)
    print('  end',i[0].split('\n')[0][:90],flush=True)
    for x in glob.glob(f'{S}/g-*'): shutil.rmtree(x,ignore_errors=True)
print('done bad',bad)
