from lib import *
r=Rig('new','day',yaml=D); r.start()
def me(a,p,inp=None,agent=False,**k):
    e=dict(r.env,**k); 
    if agent: e.update(CLAUDECODE='1',CLAUDE_CODE_SESSION_ID='s-1')
    q=subprocess.run([r.se]+a,cwd=p,env=e,input=inp,stdout=subprocess.PIPE,stderr=subprocess.STDOUT); return q.returncode,q.stdout.decode(errors='replace').strip()
def wr(p,f,t): os.makedirs(os.path.dirname(p+'/'+f),exist_ok=True); open(p+'/'+f,'w',newline='').write(t)
p=r.project(yaml=D)
wr(p,'go.mod','module x\n'); wr(p,'main.go','package main\n\nfunc main() {\n\tfor _, s := range []string{"a"} {\n\t\tprintln(s)\n\t}\n}\n')
wr(p,'docs/need.md','# Need\n\n## Who and why\n\nA cook who counts. Today by hand.\n\n## Not in it\n\nNo app.\n\n- R1: It prints a. Check: run it and see a.\n')
r.sh('git add -A; git commit -qm start',p)
acts=[['next'],['status'],['state'],['need'],['need','--decided','It prints a','--yes','yes do it'],['raid','add','risk','late','--p','2','--i','5','--tripwire','no parts'],['change','add','print b','--enters','need'],['change','enter','CR-1','now'],['next'],['change','suspects','CR-1'],['change','gates','CR-1'],['note','a small note'],['note','list'],['check'],['check','--all'],['check','--trace'],['findings'],['trace','R1'],['fits'],['requirements'],['retro'],['raid','close','R1','--reason','over'],['change','drop','CR-1','--reason','in'],['snapshot'],['bench'],['cfg','get','*'],['cfg','renew'],['new'],['release'],['push'],['services'],['note','done','x'],['doc','create','pugh','docs/p.md','--draft','--instance','{"title":"x"}'],['doc','render','docs/p.md'],['help','retro'],['step','done','build','--reason','x'],['test'],['mode'],['id','REQ']]
for ag in(False,True):
    for a in acts:
        n,o=me(a,p,inp='',agent=ag) if a[0]!='bench' else (0,'')
        flag=' <<<<<' if re.search(r'hub-083|does not name|CLAUDECODE|panic|\b(guard|checks)\.[a-z]+\.[a-z]|tst-0|config set',o) or n==1 else ''
        print('A' if ag else 'P',a,n,o[:700 if a[0] in('retro','change','raid','next') or flag else 160].replace('\n',' / '),flag,flush=True)
print(r.sh('git status --short; ls -R docs raid; cat docs/retro* .se/reports/* 2>/dev/null | head -150',p)[0][:6000])
print(r.sh('grep -rhoE ".{80}(hub-083|does not name).{0,200}" .se "$HOME" "$XDG_STATE_HOME" "$XDG_CACHE_HOME" --include=* -a 2>/dev/null | grep -v "id: hub" | cut -c1-300 | sort | uniq -c | head',p)[0])
r.stop()
