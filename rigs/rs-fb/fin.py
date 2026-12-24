from lib import *
r=Rig('new','fin'); r.start(); p=r.project()
def ag(l): o=r.sh(SE+l,p); print('$',l,'->',o[1],o[0].strip()[:330].replace('\n',' / '))
for l in ('raid add risk "The plug is wrong" --help','raid add "The plug is wrong"','raid','change add "count none"','change','change gates CR-1','benchmark -h','state','cfg renew','check --all','findings'): ag(l)
r.stop()
