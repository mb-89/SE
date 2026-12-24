import os,sys,shutil,subprocess,glob,time
S=os.path.dirname(os.path.abspath(__file__))
def env(v):
    d=f'{S}/env-{v}'; h=d+'/home'
    if not os.path.isdir(d):
        os.makedirs(h+'/.se/bin')
        for x in('run','cfg/se','state','cache','data','tmp'): os.makedirs(f'{d}/{x}',mode=0o700)
        os.chmod(d+'/run',0o700)
        for b in('se','se-hub','se-hook'): os.symlink(f'{S}/b{v}/{b}',h+'/.se/bin/'+b)
        open(h+'/.gitconfig','w').write('[user]\nname=t\nemail=t@example.com\n[init]\ndefaultBranch=main\n[safe]\ndirectory=*\n')
    return {'PATH':'/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin','HOME':h,'XDG_RUNTIME_DIR':d+'/run','XDG_CONFIG_HOME':d+'/cfg','XDG_STATE_HOME':d+'/state','XDG_CACHE_HOME':d+'/cache','XDG_DATA_HOME':d+'/data','LANG':'C.UTF-8','TMPDIR':d+'/tmp'}
def sh(v,line,cwd,t=300,**e):
    x=env(v); x.update(e)
    try: r=subprocess.run(['bash','-c',line],cwd=cwd,env=x,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=t)
    except subprocess.TimeoutExpired as q: return 'TIMEOUT '+(q.output or b'').decode(),-9
    return r.stdout.decode(errors='replace'),r.returncode
def se(v,args,cwd,**e): return sh(v,f'"$HOME/.se/bin/se" {args}',cwd,**e)
def stop():
    for d in glob.glob('/proc/[0-9]*'):
        try: x=os.readlink(d+'/exe')
        except OSError: continue
        if x.startswith((S+'/bo/',S+'/bn/')): os.kill(int(d[6:]),15)

def clone(d,c):
    shutil.rmtree(d,ignore_errors=True); os.makedirs(d)
    g=lambda *a: subprocess.run(['git','-C',d,*a],check=True,stdout=subprocess.PIPE).stdout.decode()
    g('init','-q','-b','main'); g('config','gc.auto','0')
    open(d+'/.git/objects/info/alternates','w').write('/home/user/SE/.git/objects\n')
    if os.path.exists('/home/user/SE/.git/shallow'): shutil.copy('/home/user/SE/.git/shallow',d+'/.git/shallow')
    h=subprocess.run(['git','-C','/home/user/SE','rev-parse',c],stdout=subprocess.PIPE).stdout.decode().strip()
    g('reset','-q','--hard',h)
