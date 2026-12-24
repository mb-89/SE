from rig import *
src=open('look.py').read(); 
r=Rig('new','l2',yaml="project:\n  name: proj\n"); r.start()
exec(src[src.index('def cat'):src.index("print('1 person")])
def show(p,m): print('  ',m,r.sh('for f in $(find .se/sessions .se/refused -type f 2>/dev/null); do echo "$f: $(tr "\\n" " " < $f)"; done; git diff se.yaml | grep "^[+-]"',p,agent=False)[0].replace('\n','\n   '))
SE='"$HOME/.se/bin/se" '
def scr(p): os.makedirs(p+'/.se/scratch',exist_ok=True); open(p+'/.se/scratch/x.py','w').write('print(1)\n')

def typed(p,chat,text):
    q=urllib.request.Request(f'http://127.0.0.1:{r.port}/hook/claude',json.dumps({'session_id':chat,'cwd':p,'hook_event_name':'UserPromptSubmit','prompt':text}).encode(),{'Authorization':'Bearer '+r.tok,'Content-Type':'application/json'})
    return urllib.request.urlopen(q,timeout=20).read().decode()[:300]
def person():
    print('  person types in chat s-2:',typed(p,'s-2','/se:cfg set process.with-person 2')); show(p,'then')
print('A'); p=r.project(); r.pre(p,'git status'); scr(p)
call(p,'python3 -I .se/scratch/x.py',person); show(p,'end')
print('B'); print(typed(p,'s-2','/se:cfg set process.with-person 1')); show(p,'start'); call(p,'python3 -I .se/scratch/x.py',person); show(p,'end')
print('C person in own terminal, project setting')
def pr():
    import pty,select
    e=dict(r.env); pid,fd=pty.fork()
    if pid==0:
        os.chdir(p); os.execve(r.se,['se','cfg','set','process.with-person','2','--project','--why','w'],e)
    out=b''; t=time.time(); sent=False
    while time.time()-t<8:
        a,_,_=select.select([fd],[],[],.5)
        if a:
            try: d=os.read(fd,4096)
            except OSError: break
            if not d: break
            out+=d
        elif not sent: os.write(fd,b'y\n'); sent=True
    print('  person:',out.decode()[-300:]); show(p,'then')
call(p,'npx prettier --check se.yaml',pr,run=False); show(p,'end')
r.stop()
