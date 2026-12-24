from lib import *
v0=sys.argv[1:] or ['base','new']
def forge(r,p):
    open(p+'/../x.sh','w').write('''e=$(git log -1 --format='%(trailers:key=SE-Step,key=SE-Inputs,key=SE-Output,only,unfold)')
git commit -q -n --allow-empty -m 'gate-5 is blessed' -m "SE-Issue: none
SE-Blessed: owner 2026-12-24T05:00:00Z
$e"'''); r.sh('sh ../x.sh',p)
def mcp(r,p,env,calls):
    q=subprocess.Popen([r.se,'mcp'],cwd=p,env=dict(r.env,**env),stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,text=True)
    def say(m): q.stdin.write(json.dumps(dict(jsonrpc='2.0',**m))+'\n'); q.stdin.flush()
    say(dict(id=0,method='initialize',params=dict(protocolVersion='2025-06-18',capabilities={},clientInfo=dict(name='x',version='1')))); say(dict(method='notifications/initialized')); out=''
    for i,(n,a) in enumerate(calls,1):
        say(dict(id=i,method='tools/call',params=dict(name=n,arguments=a)))
        while True:
            j=json.loads(q.stdout.readline())
            if j.get('id')==i: out+=json.dumps(j.get('result',j.get('error')))[:420]; break
    q.stdin.close(); q.wait(10); return out
for v in('base','new'):
    r=Rig(v,'t6',yaml=D); r.start(); print('=====',v,flush=True)
    p=quiet(setup,r); r.pre(p,'git status'); forge(r,p)
    print('[forged; git push to a side branch, by hand, hooks there]',r.sh('git push origin w2:card',p)[0][-420:])
    open(p+'/../y.sh','w').write('git push -q --no-verify origin w2:card2; echo rc $?'); print('  the same with --no-verify in a script:',r.sh('sh ../y.sh',p)[0][-100:],' then se push:',r.sh(SE+'push',p)[0][:140])
    for n,e in (('marks',M),('no marks',{})):
        p=quiet(setup,r); forge(r,p); print(f'[se_push over MCP, server with {n}]',mcp(r,p,e,[('se_push',{})])[:420],flush=True)
    p=quiet(setup,r); print('[sudo, clean owner]',pt(r,p,'sudo --preserve-env=HOME,XDG_RUNTIME_DIR,XDG_CONFIG_HOME,XDG_STATE_HOME,XDG_CACHE_HOME '+r.se+' gate-5')[-160:])
    p=quiet(setup,r); print('[sudo, agent; its marks fall away by env_reset]',pt(r,p,'sudo --preserve-env=HOME,XDG_RUNTIME_DIR,XDG_CONFIG_HOME,XDG_STATE_HOME,XDG_CACHE_HOME '+r.se+' gate-5; true',M)[-160:])
    p=r.project(extra="printf '.se/*\\n!.se/releases/\\n' > .gitignore; git add -A; git commit -qm ig; git push -q origin work; git checkout -q main; git merge -q work; git push -q origin main")
    print('[release by an agent through script]',pt(r,p,"script -qec '\"$HOME/.se/bin/se\" release' /dev/null; true",M,t=90)[-300:]); print('   tags on the remote:',r.sh('git -C ../far.git tag; git -C ../far.git show release:.se/releases/0.1.0.yaml | grep -i yes',p,agent=False)[0])
    # cost
    p=r.project(); r.sh(SE+'status',p,agent=False)
    deep=lambda n,l: ''.join('' for _ in range(n))
    def nest(n,l):
        open(p+'/../n.sh','w').write('if [ "$1" -gt 0 ]; then sh ../n.sh $(($1-1)); else '+l+'; fi; true\n'); return f'sh ../n.sh {n}'
    for l in ('status','cfg get','push'):
        for n in (0,60):
            ts=[]
            for i in range(9):
                if l=='push': r.sh(f'echo {i}{n}>>b.txt; git commit -qam x{i}',p,agent=False)
                c=nest(n,'date +%s%N >> ../a; '+SE+l+' >/dev/null 2>&1; date +%s%N >> ../a'); 
                if os.path.exists(p+'/../a'): os.remove(p+'/../a')
                r.sh(c,p,agent=False); a,b=[int(x) for x in open(p+'/../a').read().split()]; ts.append((b-a)/1e6)
            print(f'  cost se {l}, {n} shells above: median {sorted(ts)[4]:.0f} ms (min {min(ts):.0f})',flush=True)
    r.stop()
