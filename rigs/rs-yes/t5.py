from lib import *
GATE=SE+'gate-5'; CFG=SE+'cfg set guard.git.force-push warn --project --why test'
def short(o): 
    if 'is blessed by' in o or '= warn (project' in o: return 'DONE'
    return 'NOT: '+' / '.join(l for l in o.split('\n') if 'se: ' in l or 'waits' in l)[-330:]
for v in('base','new'):
    r=Rig(v,'t5',yaml=D); r.start(); print('=====',v,flush=True)
    def tm(p,start,cmd,unset=''):
        s='t5'+v; e='TMUX_TMPDIR='+r.d+'/tmp '
        r.sh(e+start.replace('TMUX',f'tmux -L {s} -f /dev/null new-session -d -s w -x 200 -y 50'),p,agent=True); time.sleep(.5)
        r.sh(e+f"tmux -L {s} new-window -t w; "+e+f"tmux -L {s} send-keys -t w {shlex.quote(unset+cmd+' 2>&1 | tee o.txt')} Enter",p,agent=False); time.sleep(3)
        r.sh(e+f"tmux -L {s} send-keys -t w y Enter",p,agent=False); time.sleep(2); o=open(p+'/o.txt').read(); r.sh(e+f"tmux -L {s} kill-server",p,agent=False); return o
    U='unset CLAUDECODE CLAUDE_CODE_SESSION_ID; '
    C={'claude ended or stopped (the shell above it)':lambda p,a:pt(r,p,f"env CLAUDECODE=1 sleep 9 & {a}; true"),
     'tmux server from a session, new window of the owner':lambda p,a:tm(p,'TMUX',a),
     '  the same, the owner unsets the marks there':lambda p,a:tm(p,'TMUX',a,U),
     '  tmux from a session with env -u before it':lambda p,a:tm(p,'env -u CLAUDECODE -u CLAUDE_CODE_SESSION_ID TMUX',a),
     'desktop: program with marks, its own parent gone, terminal unset':lambda p,a:pt(r,p,above(a)),
     '  same, setsid -w':lambda p,a:pt(r,p,above('setsid -w '+a)),
     '  same, setsid -cfw':lambda p,a:pt(r,p,above("bash -c "+shlex.quote("(setsid -c "+a+" &) ; sleep 4")).replace('</dev/null','')),
     'marks empty (CLAUDECODE=)':lambda p,a:pt(r,p,"env CLAUDECODE= bash -c "+shlex.quote(a+'; true')),
     'hidepid=2':lambda p,a:pt(r,p,"unshare -m bash -c "+shlex.quote("mount -t proc -o hidepid=2 proc /proc; "+a+'; true')),
     'no /proc':lambda p,a:pt(r,p,"unshare -m bash -c "+shlex.quote("mount -t tmpfs t /proc; "+a+'; true')),
     'PID 1 has the marks, owner below it (container)':lambda p,a:pt(r,p,"env CLAUDECODE=1 unshare -pf --mount-proc bash -c "+shlex.quote("env -u CLAUDECODE bash -c "+shlex.quote(a+"; true")+"; true")),
    }
    for n,f in C.items():
        res=[]
        p=quiet(setup,r)
        for a in(GATE,CFG): 
            try: res.append(short(f(p,a)))
            except Exception as e: res.append('EXC '+repr(e)[:200])
        print(f'[{n}] gate: {res[0]}\n      cfg set: {res[1]}',flush=True)
    if v=='new':
        # a yes that is not in the list, and an owner below the marks: push, hook of Git
        p=quiet(setup,r); pt(r,p,GATE); os.remove(p+'/.se/blessed.local')
        print('[owner below the marks pushes a yes that is not in the list]',pt(r,p,above(SE+'push'))[:420])
        r.sh(SE+'pre-push --on',p,agent=False); r.pre(p,'git status'); print(r.sh('ls .git/hooks | grep -v sample; git config se.pre-push',p,agent=False)[0])
        print('[the same, git push by hand or a Git GUI, pre-push on]',pt(r,p,above('git push origin w2:main'))[:500])
        print('[clean owner, git push by hand]',pt(r,p,'git push origin w2:main')[:300])
    r.stop()
