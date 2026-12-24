import sys
R='/tmp/claude-0/s/696064399085/scratchpad/rs-race'
sys.path.insert(0,'/tmp/claude-0/s/696064399085/scratchpad/rs-cn1')
import rig; rig.S=R
from a import *
r=mk('race','m'); p=r.project()
# is GORACE handed on?
r.sh('"$HOME/.se/bin/se" next',p); 
for q,c in procs(r): print(c[-30:],b'GORACE' in open(f'/proc/{q}/environ','rb').read())
e=dict(r.env); e.update(CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1')
for kill in (0,'se-hub','se modules ',0):
  for wait in (0,2):
    m=subprocess.Popen([r.se,'mcp'],cwd=p,env=e,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
    def say(d): m.stdin.write((json.dumps(d)+'\n').encode()); m.stdin.flush()
    say({'jsonrpc':'2.0','id':1,'method':'initialize','params':{'protocolVersion':'2025-06-18','capabilities':{},'clientInfo':{'name':'x','version':'1'}}}); m.stdout.readline()
    say({'jsonrpc':'2.0','method':'notifications/initialized'})
    for k in range(12): say({'jsonrpc':'2.0','id':10+k,'method':'tools/call','params':{'name':['se_next','se_cfg_get','se_help'][k%3],'arguments':{}}})
    if kill:
        for q,c in procs(r,kill): os.kill(q,9)
    time.sleep(wait); t=time.time(); m.stdin.close()
    try: m.wait(60); x=m.returncode
    except subprocess.TimeoutExpired: x='no end'; m.kill()
    print(kill,wait,x,round(time.time()-t,1),'answers',m.stdout.read().count(b'"id":'),flush=True)
r.stop(); time.sleep(3); print(procs(r),len(glob.glob(r.d+'/race/*')))
