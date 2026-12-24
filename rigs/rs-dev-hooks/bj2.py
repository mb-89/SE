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
    print('   far:',r.sh("git -C ../far.git for-each-ref --format='%(refname:short)'",p,agent=False)[0].split(),'| notes:',r.sh('grep -rh "An agent deleted" .se | cut -c1-420',p,agent=False)[0].strip()); return p
ODD="a;touch${IFS}pwned"
open('/tmp/claude-0/s/696064399085/scratchpad/rs-dev-hooks/odd.sh','w').write("git checkout -q -b 'a;touch${IFS}pwned' main && echo t>t.txt && git add t.txt && git commit -qm theirs && git push -q origin 'a;touch${IFS}pwned' && git checkout -q work")
p=go('odd name','sh /tmp/claude-0/s/696064399085/scratchpad/rs-dev-hooks/odd.sh',["git push origin --delete 'a;touch${IFS}pwned'","git -c se.why=\"old\" push origin --delete 'a;touch${IFS}pwned'"])
go('saved reason',U,['git config se.why saved; git push origin --delete theirs'])
go('by address with a secret',U,['git -c se.why="old" push "https://u:s3cret@example.invalid/x.git" --delete theirs','git -c se.why="old" push "$(git remote get-url origin)" --delete theirs'])
go('delete, then other history',U,[W+'theirs','git push origin work:theirs'])
go('delete, then the same back',U,[W+'theirs','git push origin theirs'])
go('hub off',U,['SE_HUB_OFF=1 git push origin --delete theirs'])
go('go test by hand',"printf 'module m\\n\\ngo 1.24\\n' > go.mod; printf 'package m\\n' > m.go; git add -A; git commit -qm g",['go test ./...'])
r.stop()
