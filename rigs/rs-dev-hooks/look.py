from rig import *
D="project:\n  name: proj\n"
if __name__!="__main__": raise SystemExit
r=Rig('new','l',yaml=D); r.start()
def cat(p,f):
    try: return open(p+'/'+f).read()
    except Exception as e: return repr(e)
def call(p,line,during=None,run=True):
    v=r.pre(p,line); 
    if during: during()
    o=r.sh(line,p) if run and v[0]!='deny' else ''
    a=r.post(p,'PostToolUse','Bash',{'command':line}); print(' $',line.replace('\n','\\n')[:150],'|',v[0],v[1][:120],'| rc',o[1] if o else '-', '| AFTER:',a[:420])
print('1 person edits in the middle of a run of a script of the scratch folder')
p=r.project(); r.pre(p,'git status'); os.makedirs(p+'/.se/scratch',exist_ok=True); open(p+'/.se/scratch/x.py','w').write('print(1)\n')
o=r.sh('"$HOME/.se/bin/se" cfg get "*" | head -5',p,agent=False); print(o[0][:300])
def person(): 
    o=r.sh('"$HOME/.se/bin/se" cfg set guard.git.dev-branch block --chat s-1 --why x; ls -R .se/sessions .se/*.yaml; cat .se/sessions/*.yaml .se/*.yaml',p,agent=False); print('  person:',o[0][-600:])
call(p,'python3 -I .se/scratch/x.py',person)
print(r.sh('ls -R .se/sessions .se/refused .se/*.yaml; cat .se/sessions/*.yaml',p,agent=False)[0])
print('2 se.yaml named in a build command, person edits se.yaml')
p=r.project(); 
call(p,'python3 -c1 se.yaml; sleep 0; docker build --config se.yaml .',lambda: open(p+'/se.yaml','a').write('# person one\n'),run=False); print(repr(cat(p,'se.yaml')),'| kept',repr(cat(p,'.se/refused/se.yaml')))
call(p,'docker build --config se.yaml .',lambda: open(p+'/se.yaml','a').write('# person two\n'),run=False); print(repr(cat(p,'se.yaml')),'| kept',repr(cat(p,'.se/refused/se.yaml')))
print('3 git changes se.yaml through a branch change')
p=r.project(extra='echo "# on work" >> se.yaml; git commit -qam y')
call(p,'git add se.yaml a.txt; git checkout -q main'); print(r.sh('git status --short; git branch --show-current',p,agent=False)[0])
p=r.project(extra='echo "# on work" >> se.yaml; git commit -qam y; git checkout -q main; git checkout -qb w3')
call(p,'git merge -q work && git log -1 --stat | cat && tar cf x.tar se.yaml'); print(r.sh('git status --short; git log -1 --format=%s',p,agent=False)[0])
r.stop()
