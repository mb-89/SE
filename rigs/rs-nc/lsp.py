from lib import *
# variants of find 1: MCP session open in the worktree, SessionStart in it, and a sibling cwd
v=sys.argv[1]; r,p=mk(v,'ls'); r.sh('git worktree add -q ../wt -b wtb',p,agent=False); w=os.path.dirname(p)+'/wt'; print(word(r,w))
r.sh('git worktree remove --force ../wt',p,agent=False); time.sleep(36); r.sh('git worktree add -q ../wt wtb',p,agent=False); time.sleep(3)
print('hook',key(*r.pre(w,F)))
print('SessionStart',r.post(w,'SessionStart','',{})[:300]); print('hook',key(*r.pre(w,F)))
q=r.post(w,'UserPromptSubmit','',{}); print('prompt',q[:200]); print('hook',key(*r.pre(w,F)))
r2=r.sh('git push --force origin wtb 2>&1',w); print('push',r2)
t=time.time(); print('after 45 s more'); time.sleep(45); print('hook',key(*r.pre(w,F)))
print(r.sh('"$HOME/.se/bin/se" status warnings',p,agent=False)[0][:600])
r.stop(); time.sleep(2); r.stop(); time.sleep(1); shutil.rmtree(r.d,ignore_errors=True)
