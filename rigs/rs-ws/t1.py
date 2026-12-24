from r0 import *
r,p=world('a')
o,l,k=form(r,p,'docs/req/F1.md'); print(o)
print(subprocess.run(['curl','-si',l],capture_output=True,text=True).stdout[:900])
print(subprocess.run(['curl','-s',l],capture_output=True,text=True).stdout.count('\n'))
open(S+'/page.html','w').write(subprocess.run(['curl','-s',l],capture_output=True,text=True).stdout)
print(se(r,p,'form form-requirement --to ../../out.md')); print(se(r,p,'form ../../x.md')); print(se(r,p,'form /etc/x.md')); print(se(r,p,'form form-requirement --to .git/x.md')); print(se(r,p,'form form-requirement --to src/x.md'))
print(se(r,p,f'form wait {k}.-1')); print(se(r,p,'status')[0][:600])
