from lib import *
import random,signal
r=Rig('new','mv',yaml=D); r.start()
OLD="project:\n  name: proj\n  se: 7.1.0 # mine\nother:\n  x:  1   # keep\n"
EX=open('/tmp/claude-0/s/696064399085/scratchpad/r-fb/se/std/pugh/examples/valid/transport.json').read()
def me(a,p,inp=None,**k):
    q=subprocess.run([r.se]+a,cwd=p,env=dict(r.env,**k),input=inp,stdout=subprocess.PIPE,stderr=subprocess.STDOUT); return q.returncode,q.stdout.decode(errors='replace').strip()
def rd(p,f): return open(p+'/'+f,newline='').read()
def wr(p,f,t): os.makedirs(os.path.dirname(p+'/'+f),exist_ok=True); open(p+'/'+f,'w',newline='').write(t)
def old(n=6):
    p=r.project(yaml=OLD); os.makedirs(p+'/docs',exist_ok=True)
    print(me(['doc','create','-h'],p)[1][:900]) if n==-1 else None
    for i in range(abs(n)):
        c,o=me(['doc','create','pugh',f'docs/d{i}.md','--state','complete','--instance',EX],p)
        if c: print('create',c,o[:500]); return p
    return p

def down(p,i,f=lambda t:t):
    n=f'docs/d{i}.md'; t=rd(p,n).replace('pugh@1.1.0','pugh@1.0.0'); wr(p,n,f(t)); 
def fin(n,p,o,files,words=()):
    tx=' '.join(rd(p,f) for f in files if os.path.exists(p+'/'+f))
    print('##',n,'|',o[1][:900].replace('\n','\n     ')); print('     on',re.findall(r'  se: .*',rd(p,'se.yaml')),'| versions',[re.findall(r'pugh@[\d.]+',rd(p,f)) for f in files if os.path.exists(p+'/'+f)],'| words lost:',[w for w in words if w not in tx],flush=True)
W=['MYINTRO "x": y','%%mine%%','<!-- hand -->']
def hand(t): return t.replace('\n```se:pugh','\nMYINTRO "x": y  \n%%mine%%\n\n```se:pugh')+'\n<!-- hand -->\n\n## My notes\n\n- a\n'
p=old(5)
down(p,0,hand); down(p,1,lambda t:hand(t).replace('\n','\r\n')); down(p,2,lambda t:hand(t).replace('weight: 3','weight: 3 # why three'))
down(p,3,lambda t:hand(t).replace('datum: car','datum: [car')); down(p,4,lambda t:hand(t).replace('complete\n---','complete\n--'))
b=[rd(p,f'docs/d{i}.md') for i in range(5)]
print(r.sh('git add -A; git commit -qm docs; echo uncommitted >> a.txt; echo st >> b.txt; git add b.txt',p)[0])
F=[f'docs/d{i}.md' for i in range(5)]
fin('list as agent',p,me(['new'],p,CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1'),F,W)
o=me(['new','--yes'],p); fin('yes',p,o,F,W)
import difflib
for i in range(5):
    a=rd(p,F[i]); print('  diff',i,'same' if a==b[i] else [l for l in difflib.unified_diff(b[i].splitlines(1),a.splitlines(1),n=0)][2:][:14])
print(r.sh('git status --short; cat a.txt b.txt',p)[0]); fin('again',p,me(['new'],p),F,W); print(me(['next'],p)[1][:400]); print(me(['status','E'],p)[1][:900])
# only broken documents: is the project said to be up to date?
p=old(1); down(p,0,lambda t:t.replace('datum: car','datum: [car')); r.sh('git add -A; git commit -qm d',p); fin('only a broken one',p,me(['new','--yes'],p),F[:1]); print(me(['check','docs/d0.md'],p)[1][:500])
# kill in the middle, 12 times
N=25; G=[f'docs/d{i}.md' for i in range(N)]
p=old(N); [down(p,i,hand) for i in range(N)]; r.sh('git add -A; git commit -qm docs',p); 
for k in range(14):
    r.sh('git checkout -q -f; git clean -fdq docs',p); q=subprocess.Popen([r.se,'new','--yes'],cwd=p,env=r.env,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL); time.sleep(.02+k*.02)
    hub=k%2
    if hub:
        for d in glob.glob('/proc/[0-9]*'):
            try: x=os.readlink(d+'/exe')
            except OSError: continue
            if x==r.d+'/home/.se/bin/se-hub': os.kill(int(d[6:]),9)
    else: q.kill()
    q.wait(); 
    mid=sum('1.1.0' in rd(p,f) for f in G); on=re.findall(r'  se: (\S+)',rd(p,'se.yaml')); bad=[f for f in G if not all(w in rd(p,f) for w in W)]
    o=me(['new','--yes'],p); o2=me(['new','--yes'],p)
    end=sum('1.1.0' in rd(p,f) for f in G); bad2=[f for f in G if not all(w in rd(p,f) for w in W)]
    h=[len(rd(p,f.replace('.md','.history.jsonl')).splitlines()) for f in G]
    print('kill','hub' if hub else 'se',k,'| moved',mid,'on',on,'lost',bad,'| after',o[0],o[1][:60].replace('\n',' / ') if o[0] else '',end,re.findall(r'  se: (\S+)',rd(p,'se.yaml')),'lost',bad2,'history lines',set(h),r.sh('git status --short | grep -v docs/d; ls docs | grep -v ^d',p)[0].strip())
r.stop()
