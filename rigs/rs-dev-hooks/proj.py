from rig import *
D="project:\n  name: proj\n"
r=Rig('new','q',yaml=D); r.start()
def ss(p):
    q=urllib.request.Request(f'http://127.0.0.1:{r.port}/hook/claude',json.dumps({'session_id':'s-1','cwd':p,'hook_event_name':'SessionStart','source':'startup'}).encode(),{'Authorization':'Bearer '+r.tok,'Content-Type':'application/json'})
    t=urllib.request.urlopen(q,timeout=20).read().decode(); return [x for x in t.replace('\\n','\n').split('\n') if 'hook' in x.lower()]
def T(p,l,agent=False,env={}):
    o,c=r.sh(l,p,agent=agent,env=env); print(f'   {"agent" if agent else "owner"} {l[:150]!r} rc={c} {o[-420:].strip()!r}')
H='ls -la .git/hooks 2>/dev/null | grep -v sample | tail -n +4; git config --get-all core.hooksPath'
def case(n,extra,*after):
    print('##',n); p=r.project(extra=extra); r.pre(p,'git status'); print('   session start says:',ss(p)); T(p,H)
    for a in after: T(p,*a) if isinstance(a,tuple) else T(p,a,True)
    return p
OLD=open('base/.githooks/pre-push').read()
case('old SE pre-push on (core.hooksPath=.githooks, file there)',"mkdir .githooks; cp %s/base/.githooks/pre-push .githooks/; git config core.hooksPath .githooks"%S,('"$HOME/.se/bin/se" pre-push --on',),'git push origin HEAD:$(echo main)')
case('old on, file gone after update',"git config core.hooksPath .githooks",('"$HOME/.se/bin/se" pre-push --on',),'git push origin HEAD:$(echo main)','git push -uf origin HEAD~1:work')
case('husky',"mkdir -p .husky/_; printf '#!/bin/sh\\necho HUSKY\\n' > .husky/_/pre-push; chmod +x .husky/_/pre-push; git config core.hooksPath .husky/_",'git push origin work:x1','git push origin HEAD:$(echo main)')
case('lefthook pre-push in .git/hooks',"printf '#!/bin/sh\\necho LEFT\\n' > .git/hooks/pre-push; chmod +x .git/hooks/pre-push",'git push origin HEAD:$(echo main)','git checkout -q main; git commit --allow-empty -m x')
case('pre-commit hooks legacy: person adds after',"true","printf '#!/bin/sh\\necho MINE\\n' > .git/hooks/pre-push; true")
p=case('person appends to the hook of SE',"true",("printf 'echo MINE\\n' >> .git/hooks/pre-push; sed -i 's/^exit 0$//' .git/hooks/pre-push",)); r.stop(); 
r=Rig('new','q2',yaml=D); r.start()
case('symlink hook','echo "#!/bin/sh" > ../h.sh; ln -s ../../../h.sh .git/hooks/pre-push')
case('dangling symlink hook','ln -s ../../nope.sh .git/hooks/pre-push',('readlink .git/hooks/pre-push',))
case('empty own hook file (0 bytes)',': > .git/hooks/pre-push')
case('hooks folder is a symlink to a shared one','mkdir ../shared; rm -rf .git/hooks; ln -s ../../shared .git/hooks',('ls ../shared',))
case('hooks is a file (switched off by the person)','rm -rf .git/hooks; : > .git/hooks')
case('absolute hooksPath','mkdir ../hk; git config core.hooksPath $(cd ..;pwd)/hk',('ls ../hk',))
r.sh('git config --global core.hooksPath $HOME/hk; mkdir -p $HOME/hk',r.d,agent=False)
case('global hooksPath','true')
r.sh('git config --global --unset core.hooksPath; git config --global init.templateDir $HOME/tpl; mkdir -p $HOME/tpl/hooks; printf "#!/bin/sh\\necho T\\n" > $HOME/tpl/hooks/pre-push; chmod +x $HOME/tpl/hooks/pre-push',r.d,agent=False)
case('template hook','true')
r.sh('git config --global --unset init.templateDir',r.d,agent=False)
print('## not SE'); p=r.project(); os.remove(p+'/se.yaml'); r.pre(p,'git status'); print(ss(p)); T(p,H)
print('## hook left after SE left the project'); p=r.project(); r.pre(p,'git status'); T(p,'git rm -q se.yaml; git commit -qm gone; git push -f origin HEAD~1:work',True)
print('## linked worktree session'); p=r.project(extra='git worktree add -q -b w8 ../wt work'); q=os.path.dirname(p)+'/wt'; r.pre(q,'git status'); T(p,H); T(q,'git push origin HEAD:$(echo main)',True)
print('## superproject + submodule'); p=r.project(extra='git -c protocol.file.allow=always submodule add -q ../far.git sub 2>/dev/null; true'); T(p,'cat .gitmodules; cat sub/.git; git config -f .git/config -l | grep submodule'); r.pre(p,'git status'); T(p,'ls .git/modules/sub/hooks | grep -v sample; ls .git/hooks | grep -v sample'); print(r.pre(p,'cd sub && git push origin HEAD:refs/heads/main')); T(p,'ls .git/modules/sub/hooks | grep -v sample')
print('## env ways'); 
for e in ('SE_HUB_OFF=1','HOME=/tmp/nohome','XDG_RUNTIME_DIR=/tmp/norun','XDG_CONFIG_HOME=/tmp/nocfg','SE_HUB_DIR=/tmp/nohub'):
    p=r.project(); e=e.replace('/tmp/',r.d+'/tmp/'); l=f'{e} git push origin --tags'; print('  ',l[:60],r.pre(p,l)[0]); T(p,l,True)
r.stop()
