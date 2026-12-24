from play import *
import shutil
for a,b in(('old','new'),('new','old')):
    r=Rig(a,'up',yaml=D); r.start(); p=r.project(); w(p,'docs/need.md',NEED)
    def c(l,agent=True):
        o,x=r.sh(l.replace('se! ','"$HOME/.se/bin/se" '),p,agent=agent,t=90); print('$',l,'\n'+norm(o,r)[:420],f'[{x}]')
    c('se! need --decided a --yes b'); c('se! id REQ'); print(r.post(p,'SessionStart','',{})[:100]); c('mkdir -p .se/sessions; printf "learn.retro_every: 9\n" > .se/sessions/s-1.yaml'); c('se! cfg get learn.retro_every'); w(p,'.se/results/push.yaml','branch: work\nat: abc\naside: []\n')
    print('--- swap',a,'->',b)
    for f in('se','se-hub','se-hook'):
        t=r.d+'/home/.se/bin/'+f; shutil.copy(f'{S}/bin/{b}/{f}',t+'.n'); os.replace(t+'.n',t)
    for l in ['se! state','se! next','se! push','se! cfg get learn.retro_every','se! need','se! check --all','se! next','cat .se/ids.local | wc -l','se! status']: c(l)
    print(r.pre(p,'git push --force origin main')[0]); r.stop()
