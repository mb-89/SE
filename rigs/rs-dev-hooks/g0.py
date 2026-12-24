from rig import *
r=Rig('new','g',yaml="project:\n  name: proj\n"); p=r.start()
SE='"$HOME/.se/bin/se" '
for l in ('state','state -h','next','-h | head -60'): print('$',l,r.sh(SE+l,p,agent=False)[0][:2500])
r.stop()
