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
if [ "$1" = away ]; then DO="mv $W/proj/b $W/b.away"; UNDO="mv $W/b.away $W/proj/b"
else DO="cp $W/proj/b/x_test.go $W/keep; (printf '//go:build ignore\n\n'; cat $W/keep) > $W/proj/b/x_test.go"; UNDO="cp $W/keep $W/proj/b/x_test.go"; fi
cat > $W/wrap/go <<X
#!/bin/bash
case " \$* " in *" list "*-deps*) if [ -e $W/arm ]; then rm $W/arm; $DO; $GO "\$@"; e=\$?; $UNDO; echo "moved, go exit \$e" >> $W/wrap.log; exit \$e; fi;; esac
exec $GO "\$@"
X
chmod +x $W/wrap/go; export PATH=$W/wrap:$PATH
cat > $W/wrap/go <<Y
#!/bin/bash
case " \$* " in *" list "*) echo "list" >> $W/wrap.log;; esac
exec $GO "\$@"
Y
n() { wc -l < $W/wrap.log 2>/dev/null || echo 0; }
echo '// x' >> a/x.go; c "edit 1"; r se push | tail -3; echo "lists so far $(n)"
printf "package a\n\nfunc F() int { return 1 + 0 }\n" > a/x.go; c "edit 2, body only"; r se push | tail -3; echo "lists so far $(n)"
printf "package b\n\nfunc F() int { return 2 }\n" > b/x.go; c "b red"; r se push | grep refused | cut -c1-120; echo "lists so far $(n)"
pid=$(pgrep -f "$S/bin/se-hub"); kill $pid
