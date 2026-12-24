from r0 import *
from t2h import *
import signal
r,p=world('c')
NP="await c.addInitScript(()=>{window.showSaveFilePicker=undefined});g.on('download',async d=>{await d.saveAs('%s/dl.html');console.log('FILE has words',require('fs').readFileSync('%s/dl.html','utf8').includes('precious words'))});await g.reload();"%(S,S)
def hub():
    return [int(d[6:]) for d in glob.glob('/proc/[0-9]*') if os.path.exists(d+'/exe') and os.readlink(d+'/exe').startswith(r.d) and 'se-hub' in os.readlink(d+'/exe')]
def bgwait(k,out):
    e=dict(r.env); e.update(CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1')
    return subprocess.Popen([r.se,'form','wait',k],cwd=p,env=e,stdin=subprocess.DEVNULL,stdout=open(out,'w'),stderr=subprocess.STDOUT)
