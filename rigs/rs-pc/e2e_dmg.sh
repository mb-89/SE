#!/bin/bash
# $1: hidden | replace
S=/tmp/claude-0/s/696064399085/scratchpad/rs-pc
W=$S/$1; rm -rf "$W"; mkdir -p "$W/home/.se" "$W/run" "$W/proj"; ln -s $S/bin "$W/home/.se/bin"
GMC=$(go env GOMODCACHE)
export HOME=$W/home XDG_RUNTIME_DIR=$W/run XDG_CONFIG_HOME=$W/cfg XDG_CACHE_HOME=$W/xc XDG_STATE_HOME=$W/xs XDG_DATA_HOME=$W/xd GOCACHE=$S/cache GOMODCACHE=$GMC GOTELEMETRY=off PATH=$S/bin:$PATH
chmod 700 "$XDG_RUNTIME_DIR"
unset SE_CHAT CLAUDE_CODE_SESSION_ID CLAUDECODE CLAUDE_CODE_CHILD_SESSION GIT_CONFIG_GLOBAL
git config --global user.name t; git config --global user.email t@example.com
cd "$W/proj" || exit 9
git init -q -b main
printf 'project:\n  name: proj\n' > se.yaml
printf '/.se/\n' > .gitignore
T='package %s\n\nimport "testing"\n\nfunc Test%s(t *testing.T) { %s }\n'
printf 'module m\n\ngo 1.24\n' > go.mod
mkdir -p a b $W/wrap
for p in a b; do printf "package $p\n\nfunc F() int { return 1 }\n" > $p/x.go; printf "$T" $p F 'if F() != 1 { t.Fatal("F") }' > $p/x_test.go; done
git add -A; git commit -qm start; git init -q --bare -b main "$W/far.git"; git remote add origin "$W/far.git"; git push -q -u origin main; git checkout -qb work
r() { echo "\$ $*"; timeout 200 "$@" 2>&1 | cut -c1-260 | head -14; echo "exit ${PIPESTATUS[0]}"; echo; }
c() { git add -A; git commit -qm "$1"; echo "== $1"; }
GO=$(command -v go)
cat > $W/wrap/go <<X
#!/bin/bash
case " \$* " in *" list "*-deps*) echo "go list" >> $W/wrap.log;; *" env "*GOVERSION*) echo "go env" >> $W/wrap.log; [ -e $W/noenv ] && exit 1;; esac
exec $GO "\$@"
X
chmod +x $W/wrap/go; export PATH=$W/wrap:$PATH
n=0
p() { n=$((n+1)); echo "// $n" >> a/x.go; git add -A; git commit -qm "$n"; : > $W/wrap.log; at=$(date +%s%N); se push 2>&1 | head -1 | cut -c1-120; echo "   $1: $(sort $W/wrap.log | uniq -c | tr '\n' ' ') $(( ($(date +%s%N)-at)/1000000 )) ms"; }
F=.se/results/go-list--.txt
p "first push"; p "second push"
head -c 200 $F > x.tmp; mv x.tmp $F; p "the file is cut off"
echo garbage > $F; p "garbage"
: > $F; p "empty"
rm $F; mkdir $F; p "a folder in its place"; rmdir $F; p "folder gone"
sed -i 's/"reads":"./"reads":"/' $F; p "another key"
touch $W/noenv; p "go env fails"; rm $W/noenv; p "go env works again"
ln -s . loop; p "a link in a circle"; rm loop
GOFLAGS=-modfile=$W/proj/go.mod p "GOFLAGS names a file"
p "plain"; p "plain again"
pid=$(pgrep -f "$S/bin/se-hub"); ps -o pid,args -p $pid; kill $pid
