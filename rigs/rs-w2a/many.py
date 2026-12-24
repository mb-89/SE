from ev import *
import concurrent.futures as f, collections
for v in('new','old'):
    r=Rig(v,'n',yaml=Y); r.start(); ps=[r.project() for _ in range(4)]; up=[os.path.dirname(p) for p in ps]
    def one(i):
        p=ps[i%4]; s=f'c{i%9}'; k=i%8; c=p if i%3 else up[i%4]
        if k==0: a=raw(r,E('SessionStart',c,s,source='startup')); return 'start','ERR' if a[:3]=='ERR' else 'late' if 'did not finish' in a else 'ok'
        if k==1: a=raw(r,E('UserPromptSubmit',c,s,prompt='x')); return 'prompt','ERR' if a[:3]=='ERR' else 'late' if 'did not finish' in a else 'ok'
        if k==2: a=raw(r,T(p,'Write',{'file_path':p+f'/n{i}.md','content':'x'},'PostToolUse',s=s)); return 'post','ERR' if a[:3]=='ERR' else 'late' if 'not checked' in a else 'ok'
        l='cd proj && git push -f' if c!=p else 'git push -f'
        a=raw(r,T(c,'Bash',{'command':l if k<6 else 'se next'},s=s))
        ok='"deny"' in a if k<6 else f'--chat {s}' in a
        return ('push' if k<6 else 'se'),'ok' if ok and 'not checked' not in a else 'late' if 'not check' in a else 'WRONG '+a[:200]
    with f.ThreadPoolExecutor(12) as x: c=collections.Counter(x.map(one,range(480)))
    print(v,sorted(c.items()),flush=True)
    r.stop()
