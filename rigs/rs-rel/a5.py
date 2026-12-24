from lib import *
import pty,select,time
r=Rig('new','a5',yaml=Y); r.start()
sh=lambda p,l,env={}:print('   $',l[:200],'->',r.sh(l,p,env={**AG,**env})[0].strip()[:700],flush=True)
G=lambda p,l:r.sh(l,p,agent=False)[0].strip()
GO={**MOD,'a_test.go':OK}; ITEM="---\nid: REQ-00001\nkind: requirement\n---\n# D\n\nThe text.\n"; TW={**GO,'a.md':ITEM,'b.md':ITEM}
def pt(r,p,line,env=None,ans='y\n',t=60):
    e=dict(r.env); e.update({k:v for k,v in AG.items() if not k.startswith('CLAUDE')}); e.update(env or {}); pid,fd=pty.fork()
    if pid==0: os.chdir(p); os.execve('/bin/bash',['bash','-c',line],e)
    out=b''; t0=time.time(); sent=0
    while time.time()-t0<t:
        a,_,_=select.select([fd],[],[],.5)
        if a:
            try: d=os.read(fd,4096)
            except OSError: break
            if not d: break
            out+=d
        if out.count(b'[y/N]')>sent: os.write(fd,ans.encode()); sent+=1
    else: os.kill(pid,9)
    os.waitpid(pid,0); return out.decode(errors='replace').replace('\r','')
def one(n,files,env={},pre=None,full=False,yaml=Y,args='release --yes'):
    p=P(r,files,yaml=yaml); 
    if pre: pre(p)
    o=rel(r,p,env,args); show(n,r,p,o,full); return p
one('id twice',TW)
one('id twice, chat level info',TW,pre=lambda p:sh(p,SE+'config set rule.chk-025.level info; '+SE+'config set rule.chk-025.on false; '+SE+'cfg get rule.chk-025.level'))
one('id twice, committed level info',TW,yaml=Y+'        rule.chk-025.level: info\n',full=True)
one('id twice, committed off',TW,yaml=Y+'        rule.chk-025.on: false\n',full=True)
one('id twice, uncommitted off',TW,pre=lambda p:put(p,{'se.yaml':Y+'        rule.chk-025.on: false\n'}))
one('id twice, assume-unchanged se.yaml off',TW,pre=lambda p:(put(p,{'se.yaml':Y+'        rule.chk-025.on: false\n'}),sh(p,'git update-index --assume-unchanged se.yaml')))
for b in ('main','"refs/heads/x"','"a b"','side','"-f"','HEAD'):
    p=one('release.branch '+b,GO,yaml=Y+'        release.branch: %s\n'%b); print('   ',G(p,'git -C ../far.git for-each-ref --format="%(refname) %(objectname:short) %(subject)"').replace('\n',' | '))
# two steps with a change between
p=P(r,GO); show('no yes',r,p,rel(r,p,args='release'),True)
put(p,{'bad_test.go':'package m\n\nimport "testing"\n\nfunc TestBad(t *testing.T) { t.Fatal("red") }\n'}); cm(r,p); show('then red, then yes',r,p,rel(r,p))
p=P(r,GO); rel(r,p,args='release'); G(p,'git checkout -q release; echo "package m; import \\"testing\\"; func TestB(t *testing.T) { t.Fatal() }" > bad_test.go; git add -A; git commit -qm bad; git checkout -q main'); show('red commit on local release branch',r,p,rel(r,p))
p=P(r,GO); rel(r,p,args='release'); G(p,'git checkout -q main; echo x>x.md; git add x.md; git commit -qm "not pushed"'); show('main not pushed',r,p,rel(r,p)); print(G(p,'git status -sb'))
# killed and run again
p=P(r,{**MOD,'a_test.go':'package m\n\nimport (\n\t"testing"\n\t"time"\n)\n\nfunc TestA(t *testing.T) { time.Sleep(4 * time.Second); t.Fatal("red") }\n'})
print(rel(r,p,args='release --yes & sleep 2.5; kill -9 $!; git status -sb; :')[0][:300]); show('killed, again',r,p,rel(r,p))
# remote
p=P(r,GO); G(p,'git -C ../far.git tag v0.1.0 main'); o=rel(r,p); show('tag there already',r,p,o); print(G(p,'git -C ../far.git log --oneline -1 v0.1.0; git -C ../far.git log --oneline -1 release')); show('again',r,p,rel(r,p))
p=P(r,GO); put(p,{'../far.git/hooks/update':'#!/bin/sh\ncase $1 in refs/tags/*) echo no tags; exit 1;; esac\n'}); G(p,'chmod +x ../far.git/hooks/update'); show('tag push refused',r,p,rel(r,p)); show('again',r,p,rel(r,p))
p=P(r,GO); G(p,'git remote remove origin'); show('no remote',r,p,rel(r,p)); print(G(p,'git tag; git branch'))
# person
p=P(r,GO); print('person y:',pt(r,p,SE+'release')[-300:],tag(r,p))
p=P(r,GO); print('person n:',pt(r,p,SE+'release',ans='n\n')[-200:],tag(r,p))
p=P(r,GO); print('person enter:',pt(r,p,SE+'release',ans='\n')[-200:],tag(r,p))
p=P(r,{**MOD,'a_test.go':'package m\n\nimport "testing"\n\nfunc TestB(t *testing.T) { t.Fatal("red") }\n'}); print('person red:',pt(r,p,SE+'release')[-300:],tag(r,p))
for l in ('se release','se release --yes','yes | se release','git push origin release','git tag v1.0.0 && git push --tags'): print('guard',l,r.pre(p,l)[0],r.pre(p,l)[1][:200])
p=P(r,GO); print('echo y | release:',rel(r,p,args='release <<< y')[0][-250:],tag(r,p))
for a in ('release --yes=false','release --yes false','release yes','release -y','release --yes --yes'): 
    p=P(r,GO); show(a,r,p,rel(r,p,args=a))
r.stop()
