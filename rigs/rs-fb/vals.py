from lib import *
r=Rig('new','val',yaml=D); r.start(); p=r.project(yaml=D)
def me(a,cwd=p,**k):
    q=subprocess.run([r.se]+a,cwd=cwd,env=dict(r.env,**k),stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.STDOUT); return q.returncode,q.stdout.decode(errors='replace').strip()
def w(f,t):
    os.makedirs(os.path.dirname(p+'/'+f),exist_ok=True); open(p+'/'+f,'w',newline='').write(t)
w('requirements/F1.md','---\nid: F1\ntitle: Pump\ntemplate: requirement\nstatus: open\nstatement: "SE shall pump."\nkind: functional\nvalues:\n  max-load: 300 bar\n  loop-a: {derive: "[[#loop-b]] * 2"}\n  loop-b: {derive: "[[#loop-a]] * 2"}\n  twice: {derive: "[[#max-load]] * 2", unit: bar}\n  Bad Name: 3\n  body: 4\n---\n\n## Body\n\nThe load is [[#max-load]].\n')
T='---\nid: F2\ntitle: Tank\ntemplate: requirement\nstatus: open\nstatement: "x"\nkind: functional\n---\n\nIt holds [[F1#max-load]] and [[F1#max-load|the load]] and [[F1#twice]], [[F1#none]], [[F1#Body]].\n\n```\n[[F1#max-load]] [[F1#nocode]]\n```\n`[[F1#max-load]]`\n'
w('requirements/F2.md',T); w('requirements/F3.md',T.replace('F2','F3').replace('\n','\r\n'))
r.sh('git add -A; git commit -qm x',p); 
import hashlib
h=lambda:r.sh('git status --short; cat requirements/* | sha256sum',p)[0]
print(h())
print(me(['check','requirements/F1.md','requirements/F2.md','requirements/F3.md'])[1][:5000]); print(me(['status','E'])[1][:3000])
print(me(['requirements'])[1][:500]); print(me(['services'])[1][:3000]); print(me(['-h'])[1][:4000])
for a in (['call','items/get'],['doc','get','requirements/F2.md']): print(me(a)[1][:1500])
w('requirements/F1.md',open(p+'/requirements/F1.md').read().replace('300 bar','400 bar')); time.sleep(1.5); print(me(['status','E'])[1][:300]); print(me(['status','W'])[1][:3000]);print(h())
print('HUB', [f for f in glob.glob(r.d+'/**/*',recursive=True) if f.endswith('.log')][:10])
print(r.sh('grep -rhoE "hub-083.{0,200}|does not name.{0,200}" "$HOME/.." 2>/dev/null | sort | uniq -c | head',p)[0])
r.stop()
