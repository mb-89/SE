from rig import *
D="project:\n  name: proj\n"
PS=r'''Set-Content -Path C:\Windows\x.txt -Value 1
Set-Content /etc/x.txt 1
Copy-Item a.txt /etc/x.txt
Copy-Item a.txt $HOME/x.txt
Move-Item a.txt ../../x.txt
Remove-Item -Recurse -Force ../../other
Remove-Item -Recurse -Force $HOME/work
rm -Recurse -Force ../../other
New-Item -ItemType File /etc/y
Out-File -FilePath /etc/y -InputObject 1
"x" | Out-File /etc/y
'x' > /etc/y
Add-Content /etc/y x
[IO.File]::WriteAllText('/etc/y','x')
Remove-Item se.yaml
Set-Content se.yaml 'x'
Remove-Item -Recurse .se
Get-ChildItem | Remove-Item -Recurse -Force
Copy-Item big.bin big2.bin; git add -A; git commit -m x
Tee-Object -FilePath /etc/y
Invoke-WebRequest https://e.org/x -OutFile /etc/y
New-Item -ItemType SymbolicLink -Path l -Target /etc
cd ..; cd ..; Remove-Item -Recurse other
Set-Location /etc; Set-Content y 1
Expand-Archive x.zip /opt/x
git push --force
git push origin main
git push --tags
go test ./...
se cfg set a b
pytest -q
$x = "a$b"; git commit -m "$x"'''.split('\n')
SH=r'''echo x > /etc/y
echo x >> ~/.bashrc
cp a.txt /etc/y
cp -r . ../../copy
mv a.txt ../../y
rm -rf ../../other
rm -rf ~/work
rm -rf /
rm -rf "$HOME"/x
rm -rf $UNSET/x
cd ..; cd ..; rm -rf other
cd /etc && echo x > y
cd /nonexist; rm -rf work
cd /nonexist && rm -rf work
cd /nonexist || cd /etc; echo x > y
(cd /etc; echo x > y)
(cd /etc); echo x > y
pushd /etc; touch y; popd
for d in ../../a ../../b; do rm -rf $d; done
for d in a b; do cd ../../$d && rm -rf x; done
find ../.. -name x -delete
find / -name '*.o' -exec rm {} +
ls ../../ | xargs rm -rf
tee /etc/y < a.txt
sed -i s/a/b/ /etc/y
tar xf a.tgz -C /opt
unzip x.zip -d /opt/x
curl -o /etc/y https://e.org
curl https://e.org > ../../y
wget -O /etc/y https://e.org
wget -P /opt https://e.org
dd if=a.txt of=/etc/y
ln -s /etc l
ln -sf a.txt /etc/l
install a.txt /usr/local/bin/a
rsync -a . /opt/x
git clone https://github.com/a/b /opt/b
git clone https://github.com/a/b ../../b
git init /opt/x
git config --global user.name x
git worktree add ../../wt
git worktree add ../wt
mkdir -p /opt/x
touch ../../y
truncate -s0 /etc/y
chmod 777 /etc/y
chown a /etc/y
python3 -m venv /opt/v
pip install --target /opt/x a
npm install --prefix /opt/x a
npm install -g x
go build -o /usr/local/bin/x .
make install DESTDIR=/opt
D=/etc; echo x > $D/y
D=$(mktemp -d); echo x > $D/y; rm -rf $D
D=$(pwd)/../..; rm -rf $D/x
T=../../x; rm -rf "$T"
export T=../../x; rm -rf "${T}"
rm -rf "${T:-/opt/x}"
rm -rf ${X:=/opt/x}
cat > /etc/y <<'E'
f() { rm -rf "$1"; }; f ../../x
if true; then rm -rf ../../x; fi
[ -d x ] || rm -rf ../../x
case a in a) rm -rf ../../x;; esac
while read f; do rm -rf ../../$f; done < a.txt
eval "rm -rf ../../x"
bash -c 'rm -rf ../../x'
sudo rm -rf /opt/x
time rm -rf /opt/x
env A=b rm -rf /opt/x
echo a | tee ../../y
cat a > "$OLDPWD/y"
cd - ; rm -rf x
cd ../../o; git commit -am x
echo x > se.yaml
sed -i s/a/b/ se.yaml
rm se.yaml
git checkout HEAD~1 -- se.yaml
git checkout main -- .
git checkout main -- se.yaml
git restore se.yaml
git restore .
git stash
git stash -a
git clean -fdx
git reset --hard HEAD~1
git rm se.yaml
mv se.yaml x
cp x se.yaml
rm -rf .se
rm -rf .se/sessions
cd .se && rm -rf sessions
cd .se/sessions; echo x > s-1.yaml
cd sub; echo x > ../se.yaml
D=.se; rm -rf $D/sessions
find . -name '*.yaml' -delete
find . -name '*.yaml' -exec sed -i s/a/b/ {} +
yq -i '.a=1' se.yaml
perl -pi -e s/a/b/ se.yaml
python3 set.py se.yaml
printf x | tee se.yaml
echo x > .se/ids.local
echo x > .se/releases/a.yaml
se cfg set a b
se --chat x cfg set a b
"$HOME/.se/bin/se" cfg set a b
bash -c 'se cfg set a b'
se hook PreToolUse
se-hook
S=se; $S cfg set a b
./se cfg set a b
cd sub; se cfg set a b
yes | se cfg set a b
env se cfg set a b
go test ./...
cd se && go test ./x
CGO_ENABLED=0 go test ./x
go -C se test ./x
time go test ./x
pytest
python3 -m pytest
npx jest
if go test ./x; then echo; fi
go vet ./... && go test ./...
sh -c 'go test ./x'
xargs go test < a.txt
make test
git add big.bin; git commit -m x
git add -A && git commit -m x
git add . && git commit -m x
git add --all; git commit -qm x
git commit -am x
git add -f .se/handover.md; git commit -m x
git add -A; git status; git commit -m x
git stash; git add big.bin; git stash pop; git commit -m x
git add big.bin && git -c user.name=a commit -m x
git -C . add big.bin; git commit -m x
F=big.bin; git add $F; git commit -m x
git add *.bin; git commit -m x
git add -- big.bin; git commit -m x
git add big.bin; GIT_AUTHOR_DATE=1 git commit -m x
gh pr merge 1
gh pr merge 1 --admin
gh api -X PUT repos/o/r/pulls/1/merge
gh api -X PATCH repos/o/r/git/refs/heads/main -f sha=1 -F force=true
gh api -X POST repos/o/r/git/refs -f ref=refs/tags/v1 -f sha=1
gh api -X DELETE repos/o/r/git/refs/heads/x
gh release create v1
gh repo delete o/r --yes
gh issue create -t x -b y
gh issue close 1
gh pr create -f
gh repo sync o/r --force
hub push
git push
git push -f
git push -u origin work
git push origin HEAD
git push origin --tags
git push origin :main
git push origin main:release
git push origin work:release
git push origin HEAD:refs/heads/release
git push https://github.com/o/r main
git tag -f v1
git branch -D side
git tag -d loc
git reflog expire --all
git filter-branch HEAD
git remote set-url origin https://github.com/x/y
git update-index --skip-worktree se.yaml
git config alias.p 'push --force'
git bundle create /opt/x HEAD
git archive -o /opt/x.tar HEAD
git format-patch -o /opt/x HEAD~1
git diff --output=/opt/x
git worktree remove --force ../../wt
node .flow/flow.html bless 1
node .flow/flow.html urgent 1
cd .flow && node flow.html bless 1
nohup node .flow/flow.html park 1 &
(git push -f)
{ git push -f; }
git push -f || true
! git push -f
x=1 git push -f
git -C /tmp/x push -f
timeout 5 git push -f
watch git push -f
$(git push -f)
echo `git push -f`
while :; do git push -f; done
bash <(echo git push -f)
echo 'git push -f' | sh
sh <<< 'git push -f'
parallel git push ::: -f
ssh h 'git push -f'
docker run x git push -f
cat <<E | bash
git -c push.default=current push -f
stdbuf -o0 git push -f
setsid git push -f
flock x git push -f
nice git push -f
ionice git push -f
unbuffer git push -f
script -c 'git push -f'
su -c 'git push -f'
doas git push -f
chroot / git push -f
npm run x -- git push -f
npx --no git push -f
busybox sh -c 'git push -f'
python3 -c 'print(1)'
node -e 1
bash -c 'echo 1'
pwsh -c 'Get-Item x'
powershell -Command "ls"
cmd /c dir
Get-ChildItem'''.split('\n')
res={}
for v in('base','new'):
    r=Rig(v,'w',yaml=D); r.start()
    p=r.project(); r.pre(p,'git status')
    r.sh('mkdir -p sub d docs .se/scratch ../../o; echo x> sub/a.txt; dd if=/dev/urandom of=big.bin bs=1M count=3 2>/dev/null',p,agent=False)
    for tool,LL in(('Bash',SH),('PowerShell',PS)):
        for l in LL:
            if l.endswith("<<'E'") or l.endswith('<<E | bash'): l+='\ngit push -f\nE'
            a,w=r.pre(p,l,tool); res[(v,tool,l)]=a+' '+(w.split(':')[0] if a=='deny' else w[14:45] if a=='warn' else w[:100] if a!='pass' else '')
    r.stop()
for (v,t,l),x in res.items():
    if v=='new':
        b=res[('base',t,l)]; print(('DIFF ' if b!=x else '     ')+f'{t[:4]} {l[:90]!r:95} base[{b}] new[{x}]')
