import cases
from cases import *
SE='"$HOME/.se/bin/se" '
r=Rig('new','fr',yaml="project:\n  name: proj\n"); r.start()
X="mkdir tests; printf 'def f():\\n    return 1\\n' > m.py; printf 'from m import f\\ndef test_f():\\n    assert f()==1\\n' > tests/test_m.py; printf 'module q\\n\\ngo 1.24\\n' > go.mod; mkdir g; printf 'package g\\n' > g/g.go; git add -A; git commit -qm py"
p=r.project(extra=X)
def ev(e,**k):
    q=urllib.request.Request(f'http://127.0.0.1:{r.port}/hook/claude',json.dumps(dict(session_id='s-1',cwd=p,hook_event_name=e,**k)).encode(),{'Authorization':'Bearer '+r.tok,'Content-Type':'application/json'})
    return urllib.request.urlopen(q,timeout=30).read().decode()[:200]
import urllib.request,json,time
print(ev('SessionStart',source='startup'))
for f in('m.py','g/g.go'):
    open(p+'/'+f,'a').write('\n'); print(f,ev('PostToolUse',tool_name='Edit',tool_input={'file_path':p+'/'+f},tool_response={}))
print(ev('Stop')); time.sleep(6); print(ev('UserPromptSubmit',prompt='x'))
for c in('status','findings --open','test','release'): print('--',c,r.sh(SE+c,p,agent=True)[0][-500:])
r.stop()
