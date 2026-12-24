from syn3 import *
# others' deletion, on default already, merged into a work branch
d,b=world('others',B,[]); 
git(d,'checkout','-qb','wk'); write(d,{'w.md':'x'}); git(d,'add','-A'); git(d,'commit','-qm','w'); far=git(d,'rev-parse','HEAD')
git(d,'checkout','-q','main'); write(d,{'src/save/save.go':None,'src/save/s_test.go':None}); git(d,'add','-A'); git(d,'commit','-qm','Tidy'); git(d,'commit','--allow-empty','-qm','later'); git(d,'update-ref','refs/remotes/origin/main','HEAD')
git(d,'checkout','-q','wk'); git(d,'merge','-q','-m','Merge main','main')
print('work branch that merged the default branch:',hook(d,b,far=far,branch='wk'))
print('same into main:',hook(d,b,far=git(d,'rev-parse','origin/main')))
# work branch pushed to main when far is ahead of it
git(d,'checkout','-q','-B','old',b); write(d,{'o.md':'x'}); git(d,'add','-A'); git(d,'commit','-qm','o')
print('lagging:',hook(d,b,far=git(d,'rev-parse','origin/main')))
# release branch
git(d,'checkout','-q','main'); print('release:',hook(d,b,branch='release'))
# shallow
gone={'src/save/save.go':None,'src/save/s_test.go':None}
d,b=world('deep',B,[({'a.md':'1'},'one'),(gone,'Tidy'),({'a.md':'2'},'two')])
shutil.rmtree(S+'/p/sh',ignore_errors=True); subprocess.run(['git','clone','-q','--depth','1','file://'+d,S+'/p/sh'],env=env)
s=S+'/p/sh'; open(s+'/z.md','w').write('z'); git(s,'add','-A'); git(s,'commit','-qm','z')
print('shallow, far is boundary:',hook(s,git(s,'rev-parse','HEAD~1')))
print('shallow, far is the lacking base:',hook(s,b))
git(s,'checkout','-q','--orphan','other'); git(s,'commit','-qm','orphan'); print('no common commit:',hook(s,git(s,'rev-parse','main')))
