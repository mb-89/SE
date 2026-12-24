from lib import *
import time
r=Rig('new','a4',yaml=Y); r.start()
sh=lambda p,l,env={}:print('   $',l[:150],'->',r.sh(l,p,env={**AG,**env})[0].strip()[:500],flush=True)
G=lambda p,l:r.sh(l,p,agent=False)[0].strip()
def one(n,files,env={},pre=None,full=False,yaml=Y,args='release --yes'):
    p=P(r,files,yaml=yaml); 
    if pre: pre(p)
    o=rel(r,p,env,args); show(n,r,p,o,full); return p
SLOW='package m\n\nimport (\n\t"testing"\n\t"time"\n)\n\nfunc TestA(t *testing.T) { time.Sleep(6 * time.Second) }\n'
RB='package s\n\nimport "testing"\n\nfunc TestS(t *testing.T) { t.Fatal("red") }\n'
# red file repaired in the tree while an earlier module runs
p=P(r,{'a/go.mod':'module m\n\ngo 1.27\n','a/a_test.go':SLOW,'b/go.mod':'module s\n\ngo 1.27\n','b/b_test.go':RB})
res=[]; th=threading.Thread(target=lambda:res.append(rel(r,p))); th.start()
while not r.sh('pgrep -f "[m]\\.test"',p,agent=False)[0]: time.sleep(.1)
put(p,{'b/b_test.go':RB.replace('t.Fatal("red")','')}); th.join(); show('red file repaired, not committed, while the first module runs',r,p,res[0])
print(G(p,'git show v0.1.0:b/b_test.go; git status -sb'))
PY={'conftest.py':'','tests/test_a.py':'def test_ok():\n    pass\n\ndef test_red():\n    assert 0\n'}
one('py red',PY)
for a in ('-k ok','--deselect tests/test_a.py::test_red','--lf','--co','--ignore=tests','-m x','-x','--no-summary','-p no:terminal','--maxfail=0 -q -q'):
    one('PYTEST_ADDOPTS='+a,PY,{'PYTEST_ADDOPTS':a})
one('py pytest.ini addopts -k ok',{**PY,'pytest.ini':'[pytest]\naddopts = -k ok\n'})
one('py testpaths',{**PY,'pytest.ini':'[pytest]\ntestpaths = other\n','other/test_b.py':'def test_b(): pass\n'})
one('py tests.py only (unittest)',{'app/tests.py':'import unittest\nclass T(unittest.TestCase):\n  def test_a(self): self.fail()\n'})
one('py os._exit(0)',{'test_a.py':'import os\ndef test_a():\n    os._exit(0)\n'})
one('py collection error in one',{**PY,'tests/test_a.py':'def test_ok(): pass\n','tests/test_b.py':'import nonexist_x\n'})
r.stop()
