from mcp import *
for v in('old','new'):
    r=Rig(v,'l',yaml=Y); r.start(); p=r.project(); r.pre(p,'git status'); bad=0; tl=q(2,'tools/list')
    for i in range(120):
        c,o,e=run(r,p,[INIT,RDY,q(1,'ping'),tl if i%2 else q(2,'ping')]); 
        if c or len(o)!=4: bad+=1
    print(v,'lost last answer',bad,'of 120')
    e=dict(r.env,CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1')
    s=subprocess.Popen([r.se,'mcp'],cwd=p,env=e,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE); s.stdin.write(INIT+b'\n'); s.stdin.flush(); s.stdout.readline(); s.stdout.close()
    t=time.time()
    try:
        for i in range(30): s.stdin.write(q(i,'ping')+b'\n'); s.stdin.flush(); time.sleep(.1)
    except OSError as x: print('pipe',x)
    try: s.stdin.close()
    except OSError: pass
    try: print(v,'stdout closed: code',s.wait(20),round(time.time()-t,1),s.stderr.read()[:300])
    except Exception: print(v,'HANG'); s.kill()
    s=subprocess.Popen([r.se,'mcp'],cwd=p,env=e,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE); s.stdin.write(INIT+b'\n'); s.stdin.flush(); s.stdout.readline()
    r.stop(); time.sleep(.5); s.stdin.write(call(5,'se_next',{})+b'\n'+q(6,'ping')+b'\n'); s.stdin.flush(); s.stdin.close(); 
    try: print(v,'hub gone',s.wait(60),s.stdout.read()[:700],s.stderr.read()[:300])
    except Exception: print(v,'HANG'); s.kill()
    r.stop()
