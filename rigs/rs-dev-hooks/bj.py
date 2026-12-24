import cases
from cases import *
D="project:\n  name: proj\n"; SE='"$HOME/.se/bin/se" '
H="mkdir -p .husky/_; printf '#!/bin/sh\\nexit 0\\n' > .husky/_/pre-push; chmod +x .husky/_/pre-push; git config core.hooksPath .husky/_"
U="git checkout -q -b theirs main; echo t>t.txt; git add t.txt; git -c user.name=Kim commit -qm 'their work'; git push -q origin theirs; git checkout -q work"
W='git -c se.why="not needed" push origin --delete '
r=Rig('new','bj',yaml=D); r.start()
def go(n,extra,lines,show=1):
    p=r.project(extra=extra or 'true'); print('##',n)
    for l in lines:
        a,b=r.pre(p,l)
        if a=='deny': print('   guard deny:',l[:80],'|',b[:330]); continue
        o,c=r.sh(l,p); print('   $',l[:110],'rc',c,'|',o.strip()[-560:].replace('\n',' / '))
    print('   far:',r.sh("git -C ../far.git for-each-ref --format='%(refname:short)'",p,agent=False)[0].split(),'| notes:',r.sh(SE+'note list',p,agent=False)[0].strip()[-420:].replace('\n',' / ')); return p
go('merged',"git checkout -q -b m1 main; git push -q origin m1; git checkout -q work",['git push origin --delete m1'])
go('elsewhere too','git push -q origin work:copy',['git push origin --delete copy'])
go('nowhere else',U,['git push origin --delete theirs',W+'theirs'])
go('both copies in one push',U+'; git push -q origin theirs:theirs2',['git push origin --delete theirs theirs2'])
go('default',"",[W+'main','git -c se.why=x push origin :main'])
go('husky: theirs, default',H+'; '+U,['git push origin --delete theirs','git push origin --delete main','git push origin :main'])
go('dry run',U,[W.replace('push','push --dry-run')+'theirs'])
go('the remote refuses',U+'; git -C ../far.git config receive.denyDeletes true',[W+'theirs'])
go('odd name',U.replace('theirs',"'a;touch\\$IFS\\$HOME/pwned'"),["git push origin --delete 'a;touch$IFS$HOME/pwned'"])
go('saved reason',U,['git config se.why saved; git push origin --delete theirs'])
go('by address with a secret',U,['git -c se.why="old" push "https://u:s3cret@example.invalid/x.git" --delete theirs','git -c se.why="old" push "$(git remote get-url origin)" --delete theirs'])
go('delete, then other history',U,[W+'theirs','git push origin work:theirs'])
go('delete, then the same back',U,[W+'theirs','git push origin theirs'])
go('hub off',U,['SE_HUB_OFF=1 git push origin --delete theirs'])
go('go test by hand',"printf 'module m\\n\\ngo 1.24\\n' > go.mod; printf 'package m\\n' > m.go; git add -A; git commit -qm g",['go test ./...'])
r.stop()
