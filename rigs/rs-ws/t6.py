from t4h import *
print('=== evil file name')
n='docs/req/<img src=x onerror=window.X=1>.md'
open(p+'/'+n,'w').write(REQ%'F40'); time.sleep(1)
o,l,k=form(r,p,"'"+n+"'"); print(o[:200])
print(node(head(l)+f"require('fs').unlinkSync({json.dumps(p+'/'+n)});await g.waitForTimeout(1000);await g.goto('{l}');await g.waitForTimeout(800);console.log('X =',await g.evaluate('window.X'),await g.evaluate(()=>document.body.innerHTML.slice(0,300)))"))
print('=== hosts and origins')
o,l,k=form(r,p,'docs/req/F1.md'); P=r.port
def cu(*a): return subprocess.run(['curl','-s','-o','/dev/stdout','-w',' [%{http_code}]','--path-as-is','-m','5',*a],capture_output=True,text=True).stdout[-70:].replace('\n',' ')
B=['-H','Content-Type: application/json','--data','{"page":"x"}']
for what,a in {'localhost':[f'http://localhost:{P}/form/{k}'],'::1':[f'http://[::1]:{P}/form/{k}'],'Host evil':['-H','Host: evil:%d'%P,l],'Host noport':['-H','Host: 127.0.0.1',l],'null':['-H','Origin: null',*B,l],'none':[*B,l],'localhost origin':['-H',f'Origin: http://localhost:{P}',*B,l],'other port':['-H','Origin: http://127.0.0.1:1',*B,l],'OPTIONS':['-X','OPTIONS',l],'HEAD':['-I',l],'dots':[f'http://127.0.0.1:{P}/form/../hook/claude'],'slash':[l+'/'],'query':[l+'?a=1'],'empty':[f'http://127.0.0.1:{P}/form/'],'ok origin':['-H',f'Origin: http://127.0.0.1:{P}',*B,l]}.items(): print(what,'->',cu(*a))
print('=== other project, moved project')
p2=r.project(extra='mkdir -p docs/req'); open(p2+'/docs/req/F1.md','w').write(REQ%'F1')
e=dict(CLAUDE_CODE_SESSION_ID='s-2')
o2,l2,k2=form(r,p2,'docs/req/F1.md')
print(node(head(l)+f"await g.fill('{T}','for one');await save(g);await g.goto('{l2}');await g.fill('{T}','for two');await save(g);"))
print([[x for x in open(q+'/docs/req/F1.md') if 'title' in x] for q in(p,p2)])
o2,l2,k2=form(r,p2,'docs/req/F1.md'); w=bgwait(k,S+'/w5')
os.rename(p2,p2+'-moved')
print(node(head(l2)+NP+f"await g.fill('{T}','moved precious words');await save(g);await g.waitForTimeout(500)"),os.path.exists(p2))
print(subprocess.run(f'grep -n title {p2}*/docs/req/F1.md',shell=True,capture_output=True,text=True).stdout)
