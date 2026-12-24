from lib import *
# real window. a command (or the guard of se mcp) brings a hub in the wait: do the hooks of the open session come back?
v,how,wait=sys.argv[1],sys.argv[2],float(sys.argv[3])
r,p=mk(v,'t5'+how+sys.argv[3]); m=None
if how=='mcp':
    e=dict(r.env); e.update(CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1'); m=subprocess.Popen([r.se,'mcp'],cwd=p,env=e,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL); time.sleep(1)
waiting(r,p); T0=time.time(); print(v,how,'port',port(r),flush=True)
if how=='status':
    time.sleep(wait); o,c=r.sh('"$HOME/.se/bin/se" status',p,agent=False); print('status rc',c,'after',wait,'s, took',round(time.time()-T0-wait,1))
print(timeline(r,p,75,'deny' if v!='A' else None)); print('door port of the open session',r.port,'hook.json now',port(r)); print(ps(r))
print(r.sh('"$HOME/.se/bin/se" status warnings',p,agent=False)[0][:900])
if m: m.kill()
r.stop(); time.sleep(1.5); r.stop()
