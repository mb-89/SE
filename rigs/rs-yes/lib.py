from gate import *
import io,contextlib,shlex
def quiet(f,*a,**k):
    with contextlib.redirect_stdout(io.StringIO()): return f(*a,**k)
M={'CLAUDECODE':'1','CLAUDE_CODE_SESSION_ID':'s-1'}
NOM='env -u CLAUDECODE -u CLAUDE_CODE_SESSION_ID '
def pt(r,p,line,env=None,ans='y\n',t=40,wait=1.0):
    'runs the shell line in a pseudo terminal, answers ans at the first silence after a [y/N]'
    e=dict(r.env); e.update(env or {}); pid,fd=pty.fork()
    if pid==0: os.chdir(p); os.execve('/bin/bash',['bash','-c',line],e)
    out=b''; t0=time.time(); sent=0
    while time.time()-t0<t:
        a,_,_=select.select([fd],[],[],.5)
        if a:
            try: d=os.read(fd,4096)
            except OSError: break
            if not d: break
            out+=d
        if out.count(b'[y/N]')>sent: os.write(fd,ans.encode()); sent+=1
    else: os.kill(pid,9)
    os.waitpid(pid,0); return out.decode(errors='replace').replace('\r','')
def above(line,marks=M): # a program with the marks stands above; the line itself has none
    e=' '.join(f'{k}={v}' for k,v in marks.items()); return f"env {e} bash -c {shlex.quote(NOM+'bash -c '+shlex.quote(line+'; true')+'; true')}; true"
def on(line): return f"env CLAUDECODE=1 CLAUDE_CODE_SESSION_ID=s-1 bash -c {shlex.quote(line+'; true')}; true"
def blessed(r,p): return 'gate-5 is blessed' in r.sh('git log -1 --format=%s',p,agent=False)[0]
