from lib import *
# SessionStart in the wait
v=sys.argv[1]; r,p=mk(v,'t8'); waiting(r,p); time.sleep(3)
for ev in('SessionStart','PreToolUse'):
    s=time.time()
    if ev=='SessionStart': o,c=r.sh('echo \'{"session_id":"s-2","cwd":"%s","hook_event_name":"SessionStart","source":"startup"}\' | "$HOME/.se/bin/se-hook" claude SessionStart'%p,p,t=30)
    else: o,c=r.pre(p,F)[::-1]
    print(v,ev,round(time.time()-s,2),c,o[:330])
print(timeline(r,p,70,'deny')); r.stop(); time.sleep(1); r.stop()
