import json,os,subprocess,socket,shutil,sys,time,glob,re,pty,select,hashlib,threading
S='/tmp/claude-0/s/696064399085/scratchpad/rs-w2d'
SE='"$HOME/.se/bin/se" '
SEP='"$HOME/.se/bin/se" '
def Y(extra='',v=True): return "project:\n  name: proj\ncomponents:\n  se:\n    config:\n      sentinel:\n        release.branch: release\n"+("        release.version-file: VERSION\n" if v else '')+extra
class Rig:
    def __init__(s,ver,tag='r',person=False):
        s.ver=ver; s.d=f'{S}/{tag}-{ver}'; s.n=0
        s.stop(); s.rm()
        h=f'{s.d}/home'; os.makedirs(h+'/.se/bin')
        for x in('run','cfg/se','state','cache','data','p','tmp'): os.makedirs(f'{s.d}/{x}',mode=0o700)
        for b in('se','se-hub','se-hook'): os.link(f'{S}/bin/{ver}/'+('sep' if person and b=='se' else b),h+'/.se/bin/'+b)
        k=socket.socket(); k.bind(('127.0.0.1',0)); port=k.getsockname()[1]; k.close()
        s.env={'PATH':S+'/gw:/usr/local/go/bin:/usr/local/bin:/usr/bin:/bin','HOME':h,'XDG_RUNTIME_DIR':s.d+'/run','XDG_CONFIG_HOME':s.d+'/cfg','XDG_STATE_HOME':s.d+'/state','XDG_CACHE_HOME':s.d+'/cache','XDG_DATA_HOME':s.d+'/data','LANG':'C.UTF-8','TMPDIR':s.d+'/tmp','GOCACHE':S+'/gocache','GOTOOLCHAIN':'local','GOPROXY':'off'}
        open(h+'/.gitconfig','w').write('[user]\nname=t\nemail=t@example.com\n[init]\ndefaultBranch=main\n[advice]\ndetachedHead=false\n')
        json.dump({'port':port,'token':'ab'*32},open(s.d+'/cfg/se/hook.json','w'))
    def rm(s): subprocess.run(['chmod','-R','u+w',s.d],stderr=subprocess.DEVNULL); shutil.rmtree(s.d,ignore_errors=True)
    def sh(s,line,cwd,agent=False,t=120,env={}):
        e={**s.env,**env}
        if agent: e.update(CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1')
        try: r=subprocess.run(['bash','-c',line],cwd=cwd,env=e,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=t)
        except subprocess.TimeoutExpired as x: return 'TIMEOUT '+str(x.output)[-500:],-9
        return r.stdout.decode(errors='replace').strip(),r.returncode
    def pt(s,line,cwd,ans='y\n',env={},t=120,at=None):
        e={**s.env,**env}; pid,fd=pty.fork()
        if pid==0: os.chdir(cwd); os.execve('/bin/bash',['bash','-c',line],e)
        out=b''; t0=time.time(); sent=0
        while time.time()-t0<t:
            a,_,_=select.select([fd],[],[],.3)
            if a:
                try: d=os.read(fd,4096)
                except OSError: break
                if not d: break
                out+=d
            if out.count(b'[y/N]')>sent:
                if at: at()
                os.write(fd,ans.encode()); sent+=1
        else: os.kill(pid,9); out+=b'TIMEOUT'
        _,st=os.waitpid(pid,0); return out.decode(errors='replace').replace('\r','').strip(),os.waitstatus_to_exitcode(st)
    def project(s,files={},yaml=None,remote=True,extra='',flow=False,branch='work'):
        s.n+=1; w=f'{s.d}/p/{s.n:03}'; p=w+'/proj'; os.makedirs(p)
        put(p,{'se.yaml':Y() if yaml is None else yaml,'.gitignore':'.se/*\n!.se/releases/\ndist/\n','VERSION':'0.1.0\n','a.txt':'a\n',**files})
        o,c=s.sh(f'''set -e
git init -q -b main .; git add -A; git commit -qm "feat: first"
{f"git init -q --bare -b main ../far.git; git remote add origin {w}/far.git; git push -q -u origin main; git remote set-head origin main" if remote else ''}
git checkout -qb {branch}; echo b>b.txt; git add -A; git commit -qm "feat: work b"
{extra}''',p); assert c==0,o
        return p
    def snap(s,p):
        o,_=s.sh('''echo HEAD $(git symbolic-ref -q --short HEAD || echo detached) "$(git log -1 --format=%s)"
for r in $(git for-each-ref --format='%(refname)'); do echo "$r: $(git log -9 --first-parent --format=%s $r | tr '\\n' '|')"; done
[ -d ../far.git ] && for r in $(git -C ../far.git for-each-ref --format='%(refname)'); do echo "FAR $r: $(git -C ../far.git log -9 --first-parent --format=%s $r | tr '\\n' '|')"; done
echo STATUS; git status --porcelain; echo STASH; git stash list; echo OP; ls .git | grep -E '^MERGE|^REBASE|lock' ; echo SE; ls .se/ .se/releases 2>/dev/null | tr '\\n' ' '; cat .se/results/push.yaml 2>/dev/null
echo; [ -d ../place ] && (cd ../place; find . -type f | sort | tr '\\n' ' '); for f in $(ls); do [ -f $f ] && echo "$f=$(head -c 60 $f | tr '\\n' '~')"; done; true''',p,env={'PATH':'/usr/bin:/bin'}); return norm(o)
    def stop(s):
        for d in glob.glob('/proc/[0-9]*'):
            try: x=os.readlink(d+'/exe')
            except OSError: continue
            if x.startswith(s.d+'/home/.se/bin/'): os.kill(int(d[6:]),15)
def norm(o):
    o=re.sub(r'/[\w/.-]*?rs-w2d/\w+-(old|new)','ROOT',o); o=re.sub(r'\b(?=[0-9a-f]*\d)[0-9a-f]{6,40}\b','<h>',o); o=re.sub(r'\b[a-f]{7}\b','<h>',o)
    o=re.sub(r'p/\d{3}/','p/N/',o); o=re.sub(r'\d+(\.\d+)? ?(ms|s)\b','T',o); return re.sub(r'publish-\w+','publish-X',o)
def put(p,files):
    for f,t in files.items():
        os.makedirs(os.path.dirname(p+'/'+f),exist_ok=True); open(p+'/'+f,'w').write(t)
