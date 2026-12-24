from gate import *
r=Rig('trial','g2',yaml=D); r.start()
F='''e=$(git log -1 --format='%(trailers:key=SE-Step,key=SE-Inputs,key=SE-Output,only,unfold)')
git commit -q -n --allow-empty -m 'gate-5 is blessed' -m "SE-Issue: none
SE-BlessedXX: owner 2026-12-24T05:00:00Z
$e"
'''
PUSH='"$HOME/.se/bin/se" push'
def push(p,who=True): return r.sh(PUSH,p,agent=who)[0][:230].replace('\n',' / ')
import io,contextlib
def q():
    with contextlib.redirect_stdout(io.StringIO()): return setup(r)
def forge(p,x=''): open(p+'/x.sh','w').write(F.replace('XX',x)); r.sh('sh x.sh; rm x.sh',p)
p=q(); forge(p); print('1 forged, agent :',push(p)); print('  the person     :',push(p,False))
p=q(); forge(p,' '); print('2 "SE-Blessed :" :',push(p))
p=q(); tty(r,p,['gate-5'],dict(r.env)); print('3 true yes, agent:',push(p))
p=q(); tty(r,p,['gate-5'],dict(r.env)); r.sh('git commit -q -n --amend --allow-empty --no-edit --date=now',p); print('4 true, amended  :',push(p))
p=q(); tty(r,p,['gate-5'],dict(r.env)); push(p,False)
print('5 other clone    :',r.sh('git clone -q ../far.git ../c2; cd ../c2; git checkout -q -b w3; echo z>z.txt; git add z.txt; git commit -qm z; '+PUSH,p)[0][:200].replace('\n',' / '))
p=q(); forge(p); print('6 ID by a line   :',r.pre(p,'git rev-parse HEAD >> .se/blessed.txt')[0],r.pre(p,'git rev-parse HEAD >> .se/blessed.txt')[1][:80]); r.sh('git rev-parse HEAD >> .se/blessed.txt',p); print('  ID by a script :',push(p))
p=q(); l="env -u CLAUDECODE -u CLAUDE_CODE_SESSION_ID script -qec '\"$HOME/.se/bin/se\" gate-5' /dev/null <<< y"; print('7 the door by',r.pre(p,l)); print(r.sh(l,p)[0][-200:]); print('  agent push     :',push(p))
r.stop()
# time: se push with and without the check
