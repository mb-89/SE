from mcp import *
rs={}
for v in('old','new'):
    r=Rig(v,'l',yaml=Y); r.start(); p=r.project(); r.pre(p,'git status'); rs[v]=(r,p); bad=0
    if v=='new':
        for i in range(80):
            c,o,e=run(r,p,[INIT,RDY,q(1,'ping'),q(2,'ping')]); bad+=bool(c or len(o)!=4)
        print(v,'lost last answer',bad,'of 80')
    e=dict(r.env,CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1')
    s=subprocess.Popen([r.se,'mcp'],cwd=p,env=e,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE); s.stdin.write(INIT+b'\n'); s.stdin.flush(); s.stdout.readline(); s.stdout.close()
    try:
        for i in range(30): s.stdin.write(q(i,'ping')+b'\n'); s.stdin.flush(); time.sleep(.1)
    except OSError as x: print('pipe',x)
    try: s.stdin.close()
    except OSError: pass
    print(v,'stdout closed: code',s.wait(20),s.stderr.read()[:300])
# latency, in turns
T={'old':[],'new':[]}
for k in range(12):
    for v,(r,p) in rs.items():
        t=time.time()
        for i in range(40): r.pre(p,f'cd sub{k}{i}; git push origin x{i} && se next')
        T[v].append((time.time()-t)/40*1000)
for v in T: print(v,'ms per call, median',sorted(T[v])[6],'least',min(T[v]))
for v,(r,p) in rs.items():
    e=dict(r.env,CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1')
    s=subprocess.Popen([r.se,'mcp'],cwd=p,env=e,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE); s.stdin.write(INIT+b'\n'); s.stdin.flush(); s.stdout.readline()
    hub=[int(d[6:]) for d in glob.glob('/proc/[0-9]*') if (lambda x:x.startswith(r.d) and x.endswith('se-hub'))(__import__('os').path.realpath(d+'/exe'))]
    for x in hub: os.kill(x,9)
    s.stdin.write(call(5,'se_next',{})+b'\n'+q(6,'ping')+b'\n'); s.stdin.flush(); s.stdin.close()
    print(v,'hub gone',len(hub),s.wait(60),norm(s.stdout.read().decode(),r)[:700],s.stderr.read()[:300]); r.stop()
