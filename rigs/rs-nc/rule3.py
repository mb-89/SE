from lib import *
v=sys.argv[1]; r=Rig(v,'ru',yaml='project:\n  name: proj\ncomponents:\n  se:\n    config:\n      checks:\n        rule.chk-030.level: {value: error, why: test}\n'); p=r.start(); time.sleep(1); Q='"$HOME/.se/bin/se" '
def s(c,agent=False): t=time.time(); o,k=r.sh(c,p,agent=agent,t=100); print('$',c.replace(Q,'se '),'->',k,round(time.time()-t,1)); print('   ',o[:1100].replace('\n','\n    '))
os.makedirs(p+'/docs'); open(p+'/docs/a.md','w').write('# A\n\nBREAKME and see [no](nofile.md).\n'); open(p+'/docs/b.md','w').write('# B\n\nSee [the b file](b.md).\n')
s(Q+'check docs/a.md'); s(Q+'check --all'); time.sleep(3); s(Q+'status problems'); s(Q+'status warnings')
s('git add -A; git commit -qm docs'); s(Q+'push',True); s('git ls-remote origin')
print([x[:3] for x in ps(r)])
r.stop(); time.sleep(2); r.stop(); shutil.rmtree(r.d,ignore_errors=True)
