import sys,re,json,os,shutil,difflib
from rig import *
D="project:\n  name: proj\n"
def norm(t,r):
    t=t.replace(r.d,'@').replace('-'+r.ver,'-V')
    t=re.sub(r'\b[0-9a-f]{40}\b','<sha>',t); t=re.sub(r'\b(?=[0-9a-f]*\d)(?=[0-9a-f]*[a-f])[0-9a-f]{6,12}\b','<sh>',t)
    t=re.sub(r'\b\d{6,7}\b(?= to|:)','<sh>',t); t=re.sub(r'\d+(\.\d+)? ?m?s\b','T',t); t=re.sub(r'20\d\d-\d\d-\d\d[T ]\d\d:\d\d(:\d\d)?(\.\d+)?Z?','<time>',t); t=re.sub(r'PID \d+','PID',t)
    return t
NEED="""# Need
## Who and why
The clerk needs a fee sum, today done by hand, and gets it at once.
## Not in it
The first version leaves out any discount.
- R1: it sums two fees. Check: run `fee 2 3` and see 5.
"""
SHAPE="""# Shape
## Shape
A command `fee a b` that prints the sum; not a web page, as it is for one person.
## Parts
src/fee.sh sums, tests/fee_test.sh tests it, both serve R1.
Test command: sh tests/fee_test.sh
"""
TEST="#!/bin/sh\n# R1\ntest_r1() { [ \"$(sh src/fee.sh 2 3)\" = 5 ] || { echo '1 failed'; exit 1; }; echo '1 passed'; }\ntest_r1\n"
CLEAN='''rm -rf ../far.git; git remote remove origin'''
def w(p,f,t):
    f=os.path.join(p,f); os.makedirs(os.path.dirname(f),exist_ok=True); open(f,'w').write(t)
def run(v,scen,only):
    out={}
    r=Rig(v,os.environ.get('TAG','q'),yaml=D); r.start()
    for name,fn in scen.items():
        if only and not any(o in name for o in only): continue
        log=[]
        def c(p,line,agent=True,env={},t=90):
            o,x=r.sh(line.replace('se! ','"$HOME/.se/bin/se" ').replace('se!!','"$HOME/.se/bin/se"'),p,agent=agent,env=env,t=t); log.append(f'$ {line[:150]}\n{norm(o,r)}[{x}]')
            return o
        try: fn(r,c)
        except Exception as e: log.append('EXC '+repr(e))
        out[name]='\n'.join(log)
    r.stop()
    return out
def main(scen):
    a=run('old',scen,sys.argv[1:]); b=run('new',scen,sys.argv[1:])
    json.dump([a,b],open(os.environ.get('TAG','last')+'.json','w'))
    n=0
    for k in a:
        if a[k]!=b[k]:
            n+=1; print('=====',k); print('\n'.join(list(difflib.unified_diff(a[k].split('\n'),b[k].split('\n'),'old','new',lineterm='',n=1))[:60]))
    print('scenarios',len(a),'differ',n)
