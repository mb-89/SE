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

N=40; G=[f'docs/d{i}.md' for i in range(N)]
p=old(N); [down(p,i,hand) for i in range(N)]; r.sh('git add -A; git commit -qm docs',p)
for k in range(8):
    r.sh('git checkout -q -f; git clean -fdq docs',p); me(['services'],p)
    q=subprocess.Popen([r.se,'new','--yes'],cwd=p,env=r.env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT); at=p+'/'+G[5+k*3]; t=time.time()
    while '1.1.0' not in open(at).read() and time.time()-t<20: pass
    for d in glob.glob('/proc/[0-9]*'):
        try: x=os.readlink(d+'/exe')
        except OSError: continue
        if x==r.d+'/home/.se/bin/se-hub' or x==r.se and k%2: os.kill(int(d[6:]),9)
    said=q.communicate()[0].decode()
    mid=sum('1.1.0' in rd(p,f) for f in G); on=re.findall(r'  se: (\S+)',rd(p,'se.yaml')); bad=[f for f in G if not all(w in rd(p,f) for w in W)]
    o=me(['new','--yes'],p); end=sum('1.1.0' in rd(p,f) for f in G); bad2=[f for f in G if not all(w in rd(p,f) for w in W)]
    print('kill',k,'| moved',mid,'on',on,'lost',bad,'said',said[-300:].replace('\n',' / '),'| after',o[0],end,re.findall(r'  se: (\S+)',rd(p,'se.yaml')),'lost',bad2,r.sh('git status --short | grep -v docs/d; ls docs | grep -v ^d',p)[0].strip())
# the old register beside the new command, and new on it
p=r.project(yaml=OLD); wr(p,'docs/raid.md','---\nformat: raid/1\n---\n\n# RAID register\n\n| id | type | entry | p | i | tripwire | fallback | source | check |\n|---|---|---|---|---|---|---|---|---|\n| R1 | risk | old risk | 3 | 5 | smoke | | person | |\n'); r.sh('git add -A; git commit -qm x',p)
print('NEW',me(['new','--yes'],p)[1]); print('ADD',me(['raid','add','risk','new risk','--p','1','--i','1'],p)); print('CLOSE',me(['raid','close','R1','--reason','x'],p)); print(me(['status','E'],p)[1][:500])
# a file of the old change-request form
wr(p,'docs/changes/CR-3.md','---\ntemplate: change-request\ntitle: old idea\nstate: open\n---\n\nold\n'); print(me(['change','add','n','--enters','need'],p)); print(me(['next'],p)[1][:600]); print(me(['change','drop','CR-3','--reason','x'],p))
# odd se.yaml forms
for n,y in {'crlf':'project:\r\n  name: a\r\n  se: 7.1.0\r\nx: 1\r\n','flow':'project: {name: a, se: 7.1.0} # mine\nx: 1\n','quoted':'project:\n  name: a\n  se: "7.1.0"   # q\n','nover':'# top\nproject:\n  # in\n  name: a\nx: 1\n','deep':'project:\n  name: a\n  sub:\n    se: 1\n','99':'project:\n  name: a\n  se: 99.0.0\n','bad':'project:\n  name: a\n  se: [\n','block':'project:\n  about: |\n    se: 1.0.0 is old\n  name: a\n'}.items():
    p=r.project(yaml=y); o=me(['new'],p); print('YAML',n,repr(rd(p,'se.yaml')),o[1][:260].replace('\n',' / '))
r.stop()
