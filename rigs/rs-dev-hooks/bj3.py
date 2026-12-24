exec(open('bj2.py').read().split("ODD=")[0])
p=go('dry run',U,[W.replace('push','push --dry-run')+'theirs'])
print(r.sh('grep -rl "An agent deleted" '+r.d+' --exclude-dir=bin | head; grep -rhao "An agent deleted.\\{0,300\\}" '+r.d+' --exclude-dir=bin | head -3',p,agent=False)[0]); print(r.sh(SE+'status; git for-each-ref refs/se',p,agent=False)[0][-400:])
r.stop()
