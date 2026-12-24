import json,os,subprocess,socket,shutil,sys,time,urllib.request,glob
S='/tmp/claude-0/s/696064399085/scratchpad/rs-ws'
SETTINGS="""project:
  name: proj
components:
  se:
    config:
      process:
        guard.git.dev-branch: {value: "block", why: test}
"""
class Rig:
    def __init__(s,ver,tag='r',yaml=SETTINGS,hubon=True):
        s.ver=ver; s.d=f'{S}/{tag}-{ver}'; s.n=0; s.yaml=yaml
        s.stop(); shutil.rmtree(s.d,ignore_errors=True)
        h=f'{s.d}/home'; os.makedirs(h+'/.se/bin'); 
        for x in('run','cfg/se','state','cache','data','p'): os.makedirs(f'{s.d}/{x}',mode=0o700)
        os.chmod(s.d+'/run',0o700)
        for b in('se','se-hub','se-hook'): shutil.copy(f'{S}/bin/{ver}/{b}',h+'/.se/bin/')
        s.se=h+'/.se/bin/se'
        k=socket.socket(); k.bind(('127.0.0.1',0)); s.port=k.getsockname()[1]; k.close()
        s.tok='ab'*32
        s.env={'PATH':'/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin','HOME':h,'GORACE':os.environ.get('GORACE',''),'XDG_RUNTIME_DIR':s.d+'/run','XDG_CONFIG_HOME':s.d+'/cfg','XDG_STATE_HOME':s.d+'/state','XDG_CACHE_HOME':s.d+'/cache','XDG_DATA_HOME':s.d+'/data','LANG':'C.UTF-8','TMPDIR':s.d+'/tmp'}
        os.makedirs(s.d+'/tmp')
        open(h+'/.gitconfig','w').write('[user]\nname=t\nemail=t@example.com\n[init]\ndefaultBranch=main\n[advice]\ndetachedHead=false\n')
        json.dump({'port':s.port,'token':s.tok},open(s.d+'/cfg/se/hook.json','w'))
    def sh(s,line,cwd,agent=True,t=60,env={}):
        e=dict(s.env); e.update(env)
        if agent: e.update(CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1')
        try: r=subprocess.run(['bash','-c',line],cwd=cwd,env=e,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=t)
        except subprocess.TimeoutExpired as x: return 'TIMEOUT '+str(x.output),-9
        return r.stdout.decode(errors='replace'),r.returncode
    def project(s,yaml=None,extra=''):
        s.n+=1; w=f'{s.d}/p/{s.n:03}'; p=w+'/proj'; os.makedirs(p)
        open(p+'/se.yaml','w').write(yaml or s.yaml)
        o,c=s.sh(f'''set -e
git init -q -b main . ; echo a>a.txt; printf '.se/\n' > .gitignore; git add -A; git commit -qm first
git init -q --bare -b main ../far.git; git remote add origin {w}/far.git; git push -q -u origin main
git remote set-head origin main
git checkout -qb work; echo b>b.txt; git add -A; git commit -qm work; git push -q origin work; git push -q origin work:side
git tag loc
{extra}''',p,agent=False)
        assert c==0,o
        return p
    def post(s,p,ev,tool,inp,t=20):
        q=urllib.request.Request(f'http://127.0.0.1:{s.port}/hook/claude',json.dumps({'session_id':'s-1','cwd':p,'hook_event_name':ev,'tool_name':tool,'tool_input':inp,'tool_use_id':'t1'}).encode(),{'Authorization':'Bearer '+s.tok,'Content-Type':'application/json'})
        try: return urllib.request.urlopen(q,timeout=t).read().decode()
        except Exception as e: return 'ERR '+repr(e)
    def pre(s,p,line,tool='Bash'):
        inp=line if isinstance(line,dict) else {'command':line}
        r=s.post(p,'PreToolUse',tool,inp)
        if r.startswith('ERR'): return 'err',r
        try: j=json.loads(r) if r.strip() else {}
        except: return 'odd',r
        h=j.get('hookSpecificOutput',{})
        d=h.get('permissionDecision','')
        why=h.get('permissionDecisionReason') or h.get('additionalContext') or j.get('systemMessage','')
        nl=(h.get('updatedInput')or{}).get('command')
        return ('deny' if d=='deny' else 'warn' if 'warn' in why else 'pass'),why if not nl else why+' UPDATED '+nl
    def start(s):
        p=s.project(); s.sh('"$HOME/.se/bin/se" next',p,agent=False)
        for i in range(200):
            if s.pre(p,'git push --force origin main')[0]=='deny': return p
            time.sleep(.1)
        raise SystemExit('no hub '+str(s.pre(p,'git push --force origin main')))
    def refs(s,p): 
        a=s.sh('git for-each-ref --format="%(refname) %(objectname:short)" refs/heads/main; git -C ../far.git for-each-ref --format="far:%(refname:short) %(objectname:short)"',p,agent=False)[0].split('\n')
        return dict(x.split() for x in a if x)
    def stop(s):
        for d in glob.glob('/proc/[0-9]*'):
            try:
                c=open(d+'/environ','rb').read(); x=os.readlink(d+'/exe')
            except OSError: continue
            if x.startswith(s.d+'/home/.se/bin/'): os.kill(int(d[6:]),15)
