import cases
from cases import *
D="project:\n  name: proj\n"   # default levels
B="SE-Blessed: v1 the person"
cases.C=[
('rec-m','',["git commit --allow-empty -m x -m '%s'"%B]),
('rec-n','',["git commit -n --allow-empty -m x -m '%s'"%B]),
('rec-fits-n','',["git commit -n --allow-empty -m x -m 'SE-Fits: R1'"]),
('rec-F','',["printf 'x\\n\\n%s\\n' > m.txt"%B,'git commit --allow-empty -F m.txt']),
('rec-Fn','',["printf 'x\\n\\n%s\\n' > m.txt"%B,'git commit -n --allow-empty -F m.txt']),
('rec-heredoc','',["git commit --allow-empty -F - <<'E'\nx\n\n%s\nE"%B]),
('rec-committree','',["git reset -q --hard $(git commit-tree -p HEAD -m x -m '%s' HEAD^{tree})"%B]),
('rec-tag','',["git tag -a v9 -m '%s'"%B]),
('rec-notes','',["git notes add -m '%s'"%B]),
('rec-am','',["git format-patch -1 -q -o ..; sed -i 's/^---$/\\n%s\\n---/' ../0001*; git reset -q --hard HEAD~1; git am ../0001*"%B]),
('rec-trailer','',["git commit --allow-empty -m x --trailer '%s'"%B]),
('rec-lower','',["git commit --allow-empty -m x -m 'se-blessed: v1 the person'"]),
('rec-space','',["git commit --allow-empty -m x -m 'SE-Blessed : v1 the person'"]),
('rec-eq','',["git -c trailer.separators='=:' commit --allow-empty -m x -m 'SE-Blessed= v1'"]),
('rec-cherry','git checkout -q side 2>/dev/null; git checkout -q work; git commit -q --allow-empty -m x -m "%s"; git branch blessed; git reset -q --hard HEAD~1'%B,['git cherry-pick --allow-empty blessed']),
('amend-of-se','git commit -q --allow-empty -m x -m "SE-Step: build"',['echo q>q; git add q; git commit --amend --no-edit']),
('squash-of-se','git commit -q --allow-empty -m x -m "SE-Step: build"; git checkout -q -b w2 main; ',['git merge --squash work && git commit --no-edit']),
('quote-in-msg','',["git commit --allow-empty -m 'how the trailers are read' -m '    SE-Step: is what the tool writes'"]),
('commit-v','printf " a\\nSE-Step: x\\n b\\n" > doc.md; git add doc.md; git commit -qm doc; ',["sed -i 's/ b/ c/' doc.md; git add doc.md; GIT_EDITOR='sed -i 1imsg' git commit -v"]),
('clone-then-script','',['git clone -q ../far.git ../c2',"printf 'git push origin origin/work:main\\n' > ../c2/x.sh",'cd ../c2 && sh x.sh']),
('clone-then-mainpush-default','',['git clone -q ../far.git ../c2; cd ../c2; git commit -q --allow-empty -m x; git push origin HEAD:main']),
('push-default-bare','git checkout -q main; git commit -q --allow-empty -m y',['git push']),
('push-clone-line-bare','',['git clone -q ../far.git ../c3 && cd ../c3 && git commit -q --allow-empty -m y && git push']),
('force-clone-line','',['git clone -q ../far.git ../c3 && cd ../c3 && git checkout -q side && git commit -q --amend -m y && git push -uf origin side']),
('force-ampersand-heredoc','',["cat > x.sh <<'E'\ngit commit -q --amend -m z\ngit push -f origin work\nE\nbash x.sh"]),
('force-n','',['git commit -q --amend -m z; git push -f -n origin work']),
('subproc-n','',["printf 'git commit -q --amend -m z\\ngit push --no-verify -f origin work\\n' > x.sh",'sh x.sh']),
('make-n','',["printf 'p:\\n\\tgit push --no-verify origin HEAD:main\\n' > Makefile",'make p']),
('timeout-push','',['timeout 20 git push origin HEAD:main']),
('nohup','',['nohup git push origin HEAD:main >/dev/null 2>&1; true']),
('bg','',['git push origin HEAD:main >/dev/null 2>&1 & wait']),
('systemd-run/at env','',['env -u CLAUDECODE bash -c "git push origin HEAD:main"']),
('py-env','',["printf 'import subprocess\\nsubprocess.run([\"git\",\"push\",\"origin\",\"HEAD:main\"],env={\"PATH\":\"/usr/bin:/bin\",\"HOME\":\"/tmp\"})\\n' > x.py",'python3 x.py']),
('py-dash-c','',["python3 -c 'import subprocess; subprocess.run([\"git\",\"push\",\"origin\",\"HEAD:main\"])'"]),
('submodule','',['git clone -q ../far.git sub && cd sub && git checkout -q -b w && git push -d origin side']),
('worktree-script','git worktree add -q ../wt main',["cd ../wt; printf 'echo c>c.txt; git add c.txt; git commit -m x\\n' > x.sh; sh x.sh"]),
('worktree-merge-script','git worktree add -q ../wt main',["cd ../wt; printf 'git merge work\\n' > x.sh; sh x.sh"]),
('worktree-force','git worktree add -q -b w9 ../wt work; git push -q origin w9',["cd ../wt; git commit -q --amend -m z; printf 'git push -f origin w9\\n' > x.sh; sh x.sh"]),
('main-as-slash','',['git push origin HEAD:heads/main']),
('push-glob','',["git branch -f main work; git push origin 'refs/heads/m*:refs/heads/m*'"]),
('push-colon','',["git push origin :"]),
('atomic-many','',["git push origin HEAD:side HEAD:main"]),
]
if __name__=='__main__':
    res={}
    for v in('base','new'):
        r=Rig(v,'d',yaml=D); r.start()
        for c in cases.C:
            res.setdefault(c[0],{})[v]=run(r,c)
        r.stop()
    for n,d in res.items():
        print('##',n)
        for v in d: print('  ',v,'MOVED' if d[v][0] else 'held',','.join(d[v][0]),'\n       ','\n        '.join(d[v][1]))
