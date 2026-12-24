src=open('bj2.py').read(); exec(src.split("ODD=")[0])
r2=r
def notes(p): return r.sh('grep -rhao "An agent [a-z]* .\\{0,260\\}" '+r.d+'/state --include=*.blk | tail -1',p,agent=False)[0].strip()[-300:]
PR=lambda n,b,m: f"git -C ../far.git update-ref refs/pull/{n}/head refs/heads/{b}"+(f"; git -C ../far.git update-ref refs/pull/{n}/merge refs/heads/{b}" if m else '')
P='git push origin --delete theirs'
def step(n,extra,ls):
    p=go(n,extra,ls); print('   note:',notes(p),flush=True); return p
S0='/tmp/claude-0/s/696064399085/scratchpad/rs-dev-hooks/'
step('pull request of an older state of the branch',U+'; '+PR(9,'theirs',True)+"; git checkout -q theirs; echo more >> t.txt; git commit -qam more; git push -q origin theirs; git checkout -q work",[P,W+'theirs'])
step('no pull request, nowhere else',U,[P,W+'theirs'])
step('merged, with an open one',"git checkout -q -b m1 main; git push -q origin m1; git checkout -q work; "+PR(5,'m1',True),['git push origin --delete m1'])
step('dry run',U,[W.replace('push','push --dry-run')+'theirs','git push -f origin work:theirs2','git push origin theirs'])
step('husky, nowhere else',H+'; '+U,[P,'git push origin :theirs',W+'theirs'])
step('husky, merged',H+"; git checkout -q -b m1 main; git push -q origin m1; git checkout -q work",['git push origin --delete m1'])
step('default, by address',"",['git -c se.why=x push "$(git remote get-url origin)" --delete main'])
step('two at once, one open',U+"; git push -q origin theirs:t2; "+PR(3,'t2',True),['git -c se.why=x push origin --delete theirs t2'])
r.stop()
