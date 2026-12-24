from ev import *
LS=['git add big.bin && git commit -m x','git add -A && git commit -m x','git commit -am x','git add docs && git commit -m x','git add docs/handover.md && git commit -m x','git add -f ig/big2.bin; git commit -m x','git add x.zip && git commit -m x','git add sub && git commit -m x','git commit -m x','git add HANDOVER.md; git commit -m x','git add prog && git commit -m x','git add -u && git commit -m x','git add bins && git commit -m x','git add retro && git commit -m x','git stash','go test ./...','go test ./sub','npm test','npx vitest run','pytest -q','cd sub && go test .','git push origin main','git push far main','git push origin HEAD:main','git merge main','git push','git push -f']
def run(v):
    r=Rig(v,'u',yaml=Y); r.start(); out=[]
    for ex in('mkdir -p .husky; echo exit>.husky/pre-commit; git config core.hooksPath .husky','git remote add far ../far2.git','true','git config --unset remote.origin.url; git config --unset branch.main.remote'):
        p=r.project(extra=ex); r.pre(p,'git status')
        r.sh('''mkdir -p sub docs ig bins retro; dd if=/dev/urandom of=big.bin bs=1M count=3; cp big.bin ig/big2.bin; echo ig/ >> .gitignore; echo '# H' > docs/handover.md; echo h > HANDOVER.md; echo PK>x.zip; printf '\\177ELF\\2' > prog
for i in $(seq 40); do head -c 60000 /dev/urandom > bins/$i.dat; done; echo c >> b.txt; printf 'module x\\n' > go.mod; printf 'package x\\n\\nimport "testing"\\n\\nfunc TestA(t *testing.T) {}\\n' > sub/a_test.go; echo '{"scripts":{"test":"vitest"}}' > package.json; printf 'retro: 1\\n' > retro/retro.yaml''',p,agent=False)
        for h in({},{'X-SE-Path':'/usr/local/go/bin:/usr/bin:/bin'}):
            raw(r,E('SessionStart',p,source='startup'),h=h)
            for l in LS: out.append((ex[:12]+' '+l,norm(raw(r,T(p,'Bash',{'command':l})),r)))
        r.sh('git add docs/handover.md',p,agent=False)
        for l in LS[:9]: out.append((ex[:12]+' staged '+l,norm(raw(r,T(p,'Bash',{'command':l})),r)))
        for f in glob.glob(p+'/docs/*'): pass
    json.dump(out,open(f'u.{v}.json','w'),indent=0); r.stop()
for v in('old','new'): run(v)
cmp('u')
