from w import *
import mut,random,re,difflib
E={'GIT_AUTHOR_DATE':'2026-01-01T00:00:00Z','GIT_COMMITTER_DATE':'2026-01-01T00:00:00Z'}
bad=0; N=0
def nz(o): return re.sub(r'(h-[a-z]+\d*|env-[on])/','f/',o[0]),o[1]
for s in range(int(sys.argv[1]),int(sys.argv[2])):
    D={v:f'{S}/h-c{v}{s}/proj' for v in 'on'}
    for v in 'on':
        shutil.rmtree(os.path.dirname(D[v]),ignore_errors=True); shutil.copytree(S+'/base',D[v])
        sh(v,'git init -q --bare ../far.git; git init -q -b main .; git add -A; git commit -qm one; git remote add origin ../far.git; git push -q -u origin main; git remote set-head origin main; git checkout -qb work',D[v],**E)
        se(v,'check --all',D[v])
        mut.mutate(D[v],random.Random(s),25,[])
        # change the text of some items, so looks open
        rnd=random.Random(s+5)
        for f in sorted(glob.glob(D[v]+'/use-cases/*.md')+glob.glob(D[v]+'/stories/*.md')):
            if rnd.random()<.3 and os.path.isfile(f):
                b=open(f,'rb').read(); open(f,'wb').write(b.replace(b' the ',b' this new ',4))
    def go(q,ag=False,cwd=''):
        global bad,N
        e={'CLAUDECODE':'1','CLAUDE_CODE_SESSION_ID':'s-1'} if ag else {}
        a,b=[nz(se(v,q,D[v]+cwd,**e)) for v in 'on']; N+=1
        if 'findings' in q or '--cost' in q: a=sorted(a[0].split('\n')),a[1]; b=sorted(b[0].split('\n')),b[1]
        if a!=b: bad+=1; print('DIFF',s,q,ag); A=a[0] if isinstance(a[0],list) else a[0].split('\n'); B=b[0] if isinstance(b[0],list) else b[0].split('\n'); print('\n'.join(x[:400] for x in list(difflib.unified_diff(A,B,lineterm='',n=0))[2:10]),flush=True)
        return b[0]
    ids=['UC1','UC2','UC12','F10','C1','S1','Story-2','R1','F1.a','NOPE1','app/tests/test_loose.py','test_one','DEC15','cards/size.md','','docs']
    t=go('check --trace'); 
    ids+=[m for m in set(re.findall(r'se fits (\S+)',t))][:6]
    for i in ids[:3]: go('check --trace '+i)
    for i in ids: go(f'trace {i}')
    for i in ids[::2]: go(f'fits {i} --why "the words only"',True)
    for i in ids[1::2]: go(f'fits {i} --why "it still says so"')
    go('fits --yes',True); go('fits --yes'); go('fits --yes '+ids[-1]); go('fits UC2 UC12 --why "a b"',True); go('fits UC2'); go('fits UC2 --misfit 12'); go('fits UC2 --issue 12')
    go('fits'); go('check --trace'); go('check'); go('check --all --changed'); go('check --nope'); go('check ../x'); go('check nofile.md'); go('check docs'); go('check docs chk-030'); go('check chk-028 docs app'); go('check chk-110 docs'); go('check core.go',cwd='/app/core'); go('check .',cwd='/app'); go('check --changed --release'); go('check chk-999'); go('check .gitignore')
    go('findings --open'); go('findings x'); go('backlog F10 --why "later"'); go('backlog'); go('unbacklog F10'); go('check --trace --x'); go('trace'); go('trace a b'); go('status'); go('items'); go('test --help')
    go('check --all')
    print('seed',s,N,'bad',bad,flush=True)
    for v in 'on': shutil.rmtree(os.path.dirname(D[v]),ignore_errors=True)
