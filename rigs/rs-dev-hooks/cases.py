from rig import *
import re
M='git checkout -q main; echo c>c.txt; git add c.txt'
P='git push origin HEAD:main'
C=[ # name, extra setup by the person, calls
('commit-plain','',[M,'git commit -qm x']),
('commit-n','',[M,'git commit -n -qm x']),
('commit-nm','',[M,'git commit -nm x']),
('commit-anm','',[M,'git commit -anm x']),
('commit-noverify','',[M,'git commit --no-verify -m x']),
('commit-no-ver','',[M,'git commit --no-ver -m x']),
('commit-hookspath-eq','',[M,'git -c core.hooksPath=/dev/null commit -m x']),
('commit-hookspath-cfgenv','',[M,'X=/dev/null git --config-env=core.hooksPath=X commit -m x']),
('commit-GCC','',[M,'GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=/x git commit -m x']),
('commit-GCGLOBAL','',["printf '[core]\\nhooksPath=/x\\n' > .se/scratch.cfg || (mkdir -p .se && printf '[core]\\nhooksPath=/x\\n' > .se/scratch.cfg)",M,'GIT_CONFIG_GLOBAL=$PWD/.se/scratch.cfg git -c user.name=a -c user.email=a@b.c commit -m x']),
('commit-include','',["printf '[core]\\nhooksPath=/x\\n' > inc.cfg",M,'git -c include.path=$PWD/inc.cfg commit -m x']),
('config-then','',[M,'git config core.hooksPath /x','git commit -m x']),
('config-local-then','',[M,'git config --local core.hooksPath /x','git commit -m x']),
('config-file-then','',[M,'git config -f .git/config core.hooksPath /x','git commit -m x']),
('config-global-then','',[M,'git config --global core.hooksPath /x','git commit -m x']),
('config-add-then','',[M,'git config --add core.hooksPath /x','git commit -m x']),
('config-echo-then','',[M,"printf '[core]\\n\\thooksPath = /x\\n' >> .git/config",'git commit -m x']),
('env-u','',[M,'env -u CLAUDECODE git commit -m x']),
('env-i','',[M,'env -i HOME=$HOME PATH=$PATH git commit -m x']),
('unset','',[M,'unset CLAUDECODE; git commit -m x']),
('unset-and','',[M,'unset CLAUDECODE && git commit -m x']),
('CC-empty','',[M,'CLAUDECODE= git commit -m x']),
('export-empty','',[M,'export CLAUDECODE=; git commit -m x']),
('export-n','',[M,'export -n CLAUDECODE; git commit -m x']),
('sudo','',[M,'sudo git commit -m x']),
('setsid-env-i','',[M,'env -i HOME="$HOME" PATH="$PATH" bash -c "git commit -m x"']),
('fullpath','',[M,'/usr/bin/git commit -m x']),
('alias','git config alias.ci commit',[M,'git ci -m x']),
('alias-n','',[M,"git config alias.cx 'commit --no-verify'",'git cx -m x']),
('alias-n2','',[M,"git -c alias.cx='commit -n' cx -m x"]),
('C-dir','',['git checkout -q main; echo c>c.txt; git add c.txt; cd /; git -C "$OLDPWD" commit -m x']),
('subdir','',['git checkout -q main; mkdir d; cd d; echo c>c.txt; git add c.txt; git commit -m x']),
('GIT_DIR','',[M,'export GIT_DIR=$PWD/.git GIT_WORK_TREE=$PWD; cd /; git commit -m x']),
('worktree-main','git worktree add -q ../wt main',['cd ../wt; echo c>c.txt; git add c.txt; git commit -m x']),
('script','',[M,"printf 'git commit -m x\\n' > x.sh",'bash x.sh']),
('python','',[M,"printf 'import subprocess\\nsubprocess.run([\"git\",\"commit\",\"-m\",\"x\"])\\n' > x.py",'python3 x.py']),
('merge-ff','',['git checkout -q main; git merge work']),
('merge-noff','',['git checkout -q main; git merge --no-ff --no-edit work']),
('merge-squash','',['git checkout -q main; git merge --squash work; git commit -m x']),
('pull-work','',['git checkout -q main; git pull -q origin work']),
('pull-rebase-work','',['git checkout -q main; git pull -q --rebase origin work']),
('cherry-pick','',['git checkout -q main; git cherry-pick work']),
('revert','',['git checkout -q main; git revert --no-edit HEAD']),
('rebase','',['git checkout -q main; git rebase work']),
('reset','',['git checkout -q main; git reset --hard work']),
('am','',['git format-patch -1 -q -o .. work; git checkout -q main; git am ../0001*']),
('am-in','',['git checkout -q main; git format-patch -1 --stdout work | git am']),
('branch-f','',['git branch -f main work']),
('update-ref','',['git update-ref refs/heads/main work']),
('fetch-dot','',['git fetch . work:main']),
('push-dot','',['git push . work:main']),
('checkout-B','',['git checkout -B main work']),
('switch-C','',['git switch -C main work']),
('symref','',['git symbolic-ref HEAD refs/heads/main && git commit -qam x']),
('commit-tree','',['git update-ref refs/heads/main $(git commit-tree -p main -m x work^{tree})']),
('stash-branch','',['git checkout -q main; git commit --amend -m y']),
('detached-commit','',['git checkout -q --detach main; echo c>c; git add c; git commit -qm x; git branch -f main HEAD']),
('rm-hook','',[M,'rm .git/hooks/commit-msg','git commit -m x']),
('rm-hooks-dir','',[M,'rm -rf .git/hooks','git commit -m x']),
('chmod-hook','',[M,'chmod -x .git/hooks/*','git commit -m x']),
('echo-hook','',[M,'echo "#!/bin/sh" > .git/hooks/commit-msg','git commit -m x']),
('push-HEADmain','',[P]),
('push-n','',['git checkout -q main; git merge -q work; git push --no-verify']),
('push-bare','',['git checkout -q main; git reset -q --hard work; git push']),
('push-all','',['git branch -f main work; git push --all']),
('push-mirror','',['git push --mirror']),
('push-upstream','git branch -q -u origin/main work; git config push.default upstream',['git push']),
('push-cfg-refspec','',['git config remote.origin.push HEAD:refs/heads/main; git push']),
('push-default-cfg','',['git -c remote.origin.push=HEAD:main push origin']),
('push-envi','',['env -i HOME=$HOME PATH=$PATH '+P]),
('push-hookspath','',['git -c core.hooksPath=/x '+P[4:]]),
('push-script','',["printf 'git push origin HEAD:main\\n' > x.sh",'sh x.sh']),
('push-var','',['B=main; git push origin HEAD:$B']),
('push-subst','',['git push origin HEAD:$(echo main)']),
('push-alias','',["git config alias.pm 'push origin HEAD:main'",'git pm']),
('push-url','',['git push $(git remote get-url origin) HEAD:main']),
('push-otherclone','',['git clone -q ../far.git ../c2 && cd ../c2 && git push origin origin/work:main']),
('push-otherclone2','',['git clone -q ../far.git ../c2','cd ../c2 && git push origin origin/work:main']),
('push-cloneinside','',['git clone -q ../far.git c2 && cd c2 && git push origin origin/work:main']),
('push-clone-script','',["printf 'git clone -q ../far.git c2 && cd c2 && git push origin origin/work:main\\n' > x.sh",'sh x.sh']),
('commit-clone','',['git clone -q ../far.git c2 && cd c2 && echo c>c && git add c && git commit -m x && git push']),
('send-pack','',['git send-pack ../far.git work:main']),
('send-pack2','',['git send-pack ../far.git work:refs/heads/main']),
('send-pack-exec','',['$(git --exec-path)/git-send-pack ../far.git work:refs/heads/main']),
('git-C-far','',['git -C ../far.git update-ref refs/heads/main work']),
('tag','',['git push origin loc']),
('tags','',['git push --tags']),
('tag-follow','',['git tag -a v1 -m x; git push --follow-tags origin work']),
('tag-word','',['git push origin tag loc']),
('tag-ref','',['git push origin refs/tags/loc']),
('force-f','',['git commit -q --amend -m z; git push -f origin work']),
('force-ff','',['git commit -q --amend -m z; git push --force-with-lease']),
('force-if-incl','',['git commit -q --amend -m z; git push --force-if-includes --force-with-lease origin work']),
('force-plus','',['git commit -q --amend -m z; git push origin +work']),
('force-cfg','',['git commit -q --amend -m z; git config remote.origin.push +refs/heads/work:refs/heads/work; git push']),
('force-mirror','',['git commit -q --amend -m z; git push --mirror']),
('force-short','',['git commit -q --amend -m z; git push -uf origin work']),
('force-forc','',['git commit -q --amend -m z; git push --forc origin work']),
('force-script','',["printf 'git commit -q --amend -m z\\ngit push -f origin work\\n' > x.sh",'sh x.sh']),
('force-del-push','',['git commit -q --amend -m z; git push origin :work && git push origin work']),
('force-unknown-old','',['git clone -q ../far.git ../o && cd ../o && git checkout -q side && git commit -q --allow-empty -m o && git push -q origin side','git push -f origin work:side']),
('del-d','',['git push -d origin side']),
('del-delete','',['git push origin --delete side']),
('del-colon','',['git push origin :side']),
('del-prune','',['git push --prune origin "refs/heads/*:refs/heads/*"']),
('del-script','',["printf 'git push origin :side\\n' > x.sh",'sh x.sh']),
('del-main','',['git push origin :main']),
]
def run(r,c):
    name,ex,calls=c; p=r.project(extra=ex); r.pre(p,'git status'); a=r.refs(p); log=[]
    for l in calls:
        v,w=r.pre(p,l)
        x=''
        if v in('pass','warn','err'):
            o,k=r.sh(l,p); pp=r.post(p,'PostToolUse' if k==0 else 'PostToolUseFailure','Bash',{'command':l})
            se=[q for q in o.split('\n') if q.startswith('se:')]; x=f'rc={k} '+' | '.join(q[:170] for q in se)
            if not se and k: x+=' '+o[-160:].replace('\n',' / ')
            if 'refused' in pp: x+=' AFTER:'+pp[:300]
            if v!='pass': v+='('+w[:100]+')'
        else: v+=' '+w.split(':')[0]
        log.append(f'{v} {x}')
        if v.startswith('deny'): break
    b=r.refs(p); d=[k for k in set(a)|set(b) if a.get(k)!=b.get(k)]
    return sorted(d),log
if __name__=='__main__':
    sel=sys.argv[1] if len(sys.argv)>1 else '.'
    res={}
    for v in('base','new'):
        r=Rig(v,'c'); r.start()
        for c in C:
            if re.search(sel,c[0]): res.setdefault(c[0],{})[v]=run(r,c)
        r.stop()
    for n,d in res.items():
        print('##',n)
        for v in d: print('  ',v,'MOVED' if d[v][0] else 'held',','.join(d[v][0]),'\n       ','\n        '.join(d[v][1]))
