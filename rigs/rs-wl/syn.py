import subprocess,os,shutil,json,sys
S='/tmp/claude-0/s/696064399085/scratchpad/rs-wl'
env=dict(os.environ,HOME=S+'/home',XDG_RUNTIME_DIR=S+'/run',GIT_CONFIG_NOSYSTEM='1')
def git(d,*a,**k):
    r=subprocess.run(['git','-C',d,'-c','user.name=t','-c','user.email=t@example.com',*a],capture_output=True,text=True,env=env)
    if r.returncode and not k.get('ok'): raise SystemExit(f'{a} {r.stderr}')
    return r.stdout.strip()
def write(d,ch):
    for p,s in ch.items():
        f=os.path.join(d,p)
        if s is None: os.remove(f)
        else:
            os.makedirs(os.path.dirname(f),exist_ok=True); open(f,'w').write(s)
def world(name,base,steps):
    d=f'{S}/p/{name}'; shutil.rmtree(d,ignore_errors=True); os.makedirs(d)
    git(d,'init','-q','-b','main'); write(d,{'se.yaml':'project:\n  name: p\n',**base}); git(d,'add','-A'); git(d,'commit','-qm','base')
    git(d,'remote','add','origin','/nonexist'); git(d,'update-ref','refs/remotes/origin/main','HEAD'); git(d,'symbolic-ref','refs/remotes/origin/HEAD','refs/remotes/origin/main')
    b=git(d,'rev-parse','HEAD')
    for ch,msg in steps:
        write(d,ch); git(d,'add','-A'); git(d,'commit','-q','--allow-empty','-m',msg)
    return d,b
def lost(d,b,to='HEAD',how='main'):
    to=git(d,'rev-parse',to)
    r=subprocess.run([S+'/bin/lostrv',d],input=f'{b} {to} {how}\n',capture_output=True,text=True,env=env)
    if not r.stdout: return 'CRASH '+r.stderr[:1500]
    j=json.loads(r.stdout); 
    return ('ERR '+j['err'] if j['err'] else '')+'\n'.join('   '+f['severity']+' '+f['cause'][:330] for f in j['found'] or []) or '   (nothing)'
def show(name,base,steps,how='main'):
    d,b=world(name,base,steps); print('==',name); print(lost(d,b,how=how)); return d,b
