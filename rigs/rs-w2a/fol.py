from mcp import *
import threading,queue
def sess(r,p):
    e=dict(r.env,CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1')
    s=subprocess.Popen([r.se,'mcp'],cwd=p,env=e,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=open(r.d+'/err','ab')); got=[]
    def rd():
        for l in s.stdout: got.append((time.time(),l.decode()))
    threading.Thread(target=rd,daemon=True).start(); return s,got
def swap(r,src):
    t=r.se+'.n'; os.link(src,t); os.replace(t,r.se)
def go(first,seq):
    r=Rig(first,'f',yaml=Y); r.start(); p=r.project(); r.pre(p,'git status'); s,got=sess(r,p)
    def w(b): s.stdin.write(b+b'\n'); s.stdin.flush()
    w(INIT); w(RDY); i=100; t0=time.time(); log=[]
    for src,secs in seq:
        if src: swap(r,src); log.append((round(time.time()-t0,1),'swap '+src[-14:]))
        e=time.time()+secs
        while time.time()<e:
            i+=1; w(q(i,'ping') if i%3 else call(i,'se_next',{})); 
            if i%40==0: w(q(i*1000,'ping',{'x':'y'*(17<<20 if (len(seq)!=3 or 'old' not in seq[1][0]) and i%80==0 else 1<<18)}))
            time.sleep(.05)
    w(q(7,'tools/list')); time.sleep(2); s.stdin.close()
    try: c=s.wait(20)
    except Exception: c='HANG'; s.kill()
    ids={}; ch=0; err=0
    for t,l in got:
        j=json.loads(l)
        if 'id' in j: ids[j['id']]=ids.get(j['id'],0)+1
        elif 'error' in j: err+=1
        else: ch+=1; log.append((round(t-t0,1),j.get('method')))
    miss=[k for k in [0,7,*range(101,i+1)] if ids.get(k)!=1]
    print(first,'code',c,'sent',i-100,'missing/dup',[(k,ids.get(k)) for k in miss][:20],'noid errors',err,sorted(log),open(r.d+'/err').read()[-300:],flush=True); r.stop()
S=os.getcwd()+'/'
open(S+'bad.sh','w').write('#!/bin/sh\nexit 1\n'); open(S+'hang.sh','w').write('#!/bin/sh\nexec sleep 60\n'); open(S+'junk.sh','w').write('#!/bin/sh\nread a; echo garbage; sleep 1; exit 0\n')
if __name__=='__main__':
    go('new',[(None,1),(S+'bin/old/se',12),(S+'bin/new/se',5)])
    go('new',[(None,1),(S+'bad.sh',6),(S+'bin/new/se',10)])
    go('new',[(None,1),(S+'hang.sh',25),(S+'bin/new/se',8)])
    go('new',[(None,1),(S+'junk.sh',9),(S+'bin/new/se',10)])
