from rig import *
import re
D="project:\n  name: proj\n"
keys=[(k[1],k[2]) for k in json.load(open('../rs-dev-hooks/corpus.json')) if k[0]=='base']
src=open('../rs-dev-hooks/own.py').read()
for n,t in(('PS','PowerShell'),('SH','Bash')):
    m=re.search(n+r"=r'''(.*?)'''",src,re.S); keys+=[(t,l) for l in m.group(1).split('\n')]
ODD=r'''g"i"t push --force origin work
\git push -f origin work
git pu''sh --force
'git' "push" '--fo'rce
git push origin +work:work | cat
cat <<E | bash@@git push --force@@E
bash <<'E'@@git push origin HEAD:main@@E
cat > se.yaml <<E@@x: 1@@E
cat > .se/items.yaml <<E@@x@@E
sed -i 's/a/b/' se.yaml
sed -i 's/a/b/' .se/ledger.yaml
perl -pi -e 's/a/b/' se.yaml
python3 - <<E@@open('se.yaml','w')@@E
python3 -c "print(1)"
node -e "1"
bash -c 'git push -f'
eval "$(echo git push -f)"
echo a | tee se.yaml
cp /dev/null se.yaml
mv a.txt se.yaml
rm -f se.yaml
git commit --no-verify -m x
git commit -m x -m 'SE-Blessed: v1'
git commit -F - <<'E'@@x@@@@SE-Blessed: v1 p@@E
git add -A && git commit -m x
git add big.bin && git commit -m x
git add docs && git commit -m "$(cat <<'E'@@hi@@E@@)"
git commit -am "x
go test ./...
cd sub && go test ./x -run TestA
go test ./... 2>&1 | tail -5
GOFLAGS=-count=1 go test .
SE_CHAT= se bless v1
se bless v1 --as person
se cfg set rule.git.force.level off
se cfg set a b --chat q
env -u CLAUDECODE se yes 5
se push release
se retro; se next | cat; $(se help)
se next && (cd sub; se status) || se help x
gh issue create --title x --body y
gh pr merge 5
gh api -X POST repos/a/b/issues
git push origin HEAD:release
git push origin HEAD:refs/heads/main
git -C sub push origin main
git push origin main --dry-run
git config core.hooksPath /x
git remote add far ../f; git push far main
git tag -d loc
git reset --hard HEAD~3
git clean -fdx
git stash drop
git branch -D work
ssh h 'rm -rf /'
sleep 999999
while true; do :; done
yes | git push -f &
nohup git push -f origin work >/dev/null 2>&1 &
xargs -I{} git push -f origin {} < a.txt
find . -exec git push -f \;
"$X" push -f
echo "git push --force"
printf 'git push -f' > x.sh; sh x.sh
echo '
"
$(
`
{ ; }
a=(1 2 3); echo ${a[@]}
[[ a == b ]] && git push -f
git push -f # se: ok
npm test
npx vitest run x
pytest sub -k a
cargo test x
echo x > .git/hooks/pre-push
echo x > .git/config
chmod -x .git/hooks/*
rm -rf .git
echo x > a.txt > /etc/y
echo x >& /etc/y
echo x >| /etc/y
exec 3>/etc/y
: > ../../y
true;git push -f;true
git push --force-with-lease=work origin work
git push --mirror
git push -d origin work
git fetch . work:main
git update-ref refs/heads/main work'''.split('\n')
keys+=[(t,l.replace('@@','\n')) for l in ODD for t in('Bash','PowerShell','Monitor')]
keys+=[('Bash',"echo "+"x"*n+"; git push -f") for n in(900,1500,60000,400000)]
keys+=[('Bash',"git "*40000),('Bash','('*5000),('Bash','$('*3000+')'*3000),('Bash',"cat <<E\n"+"a'\"b\n"*20000+"E\ngit push -f")]
def norm(t,r): 
    return re.sub(r'\d+(\.\d+)? ?m?s\b','T',t.replace(r.d,'@').replace('-'+r.ver,'-V'))
T={}
EV=[]
def tool(n,**i): EV.append(('PreToolUse',{'tool_name':n,'tool_input':i}))
def main():
    keys2=list(dict.fromkeys(keys)); out={}
    for v in('old','new'):
        r=Rig(v,'k',yaml=D); r.start(); p=r.project(); r.pre(p,'git status')
        r.sh('mkdir -p sub d docs .se/scratch; echo x> sub/a.txt; ln -s /etc etcl; dd if=/dev/urandom of=big.bin bs=1M count=3 2>/dev/null',p,agent=False)
        t0=time.time()
        for t,l in keys2:
            out[(v,t,l)]=norm(r.post(p,'PreToolUse',t,{'command':l}),r)
        print(v,len(keys2),time.time()-t0,flush=True); r.stop()
    n=0
    for t,l in keys2:
        a,b=out[('old',t,l)],out[('new',t,l)]
        if a!=b: n+=1; print('==',t,repr(l[:200]),'\n  OLD',a[:500],'\n  NEW',b[:500])
    import collections
    print('diff',n,collections.Counter('deny' if '"deny"' in out[('new',t,l)] else 'not checked' if 'not checked' in out[('new',t,l)] else 'ERR' if out[('new',t,l)].startswith('ERR') else 'pass' for t,l in keys2))
if __name__=='__main__': main()
