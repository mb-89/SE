#!/bin/bash
# $1: hidden | replace
S=/tmp/claude-0/s/696064399085/scratchpad/rs-pc
W=$S/cf; rm -rf "$W"; mkdir -p "$W/home/.se" "$W/run" "$W/proj"; ln -s $S/bin "$W/home/.se/bin"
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
mkdir -p a b
printf 'package b\n\nfunc B() int { return 1 }\n' > b/b.go
if [ "$1" = hidden ]; then
  printf 'module m\n\ngo 1.24\n' > go.mod
  printf 'package a\n\nfunc A() int { return 1 }\n' > a/a.go
  printf "$T" a A 'if A() != 1 { t.Fatal("A") }' > a/a_test.go
  mkdir .tools; printf 'module tools\n\ngo 1.24\n' > .tools/go.mod; printf 'package tools\n\nfunc X() int { return 1 }\n' > .tools/x.go
  printf "$T" tools X 'if X() != 1 { t.Fatal("X") }' > .tools/x_test.go
else
  printf 'module m\n\ngo 1.24\n\nrequire l v0.0.0\n\nreplace l => ./.local\n' > go.mod
  mkdir .local; printf 'module l\n\ngo 1.24\n' > .local/go.mod; printf 'package l\n\nfunc L() int { return 1 }\n' > .local/l.go
  printf 'package a\n\nimport "l"\n\nfunc A() int { return l.L() }\n' > a/a.go
  printf "$T" a A 'if A() != 1 { t.Fatal("A") }' > a/a_test.go
fi
git add -A; git commit -qm start; git init -q --bare -b main "$W/far.git"; git remote add origin "$W/far.git"; git push -q -u origin main; git checkout -qb work
r() { echo "\$ $*"; timeout 200 "$@" 2>&1 | cut -c1-260 | head -14; echo "exit ${PIPESTATUS[0]}"; echo; }
c() { git add -A; git commit -qm "$1"; echo "== $1"; }
if [ "$1" = hidden ]; then
  printf 'package tools\n\nfunc X() int { return 1 + 0 }\n' > .tools/x.go; c "an edit of .tools/x.go"; r se push
  printf "$T" tools New 't.Fatal("red")' > .tools/new_test.go; c "a new red test .tools/new_test.go"; rm .se/results/go-list*; echo "(kept list removed)"; r se push
  echo "remote has:"; git --git-dir="$W/far.git" ls-tree -r work --name-only | grep tools
  (cd .tools; go vet ./... ; go list -f '{{.TestGoFiles}}' ./...)
else
  printf 'package l\n\nfunc L() int { return 1 + 0 }\n' > .local/l.go; c "an edit of .local/l.go"; r se push
  printf 'package l\n\nimport "m/b"\n\nfunc L() int { return b.B() }\n' > .local/l.go; c "l takes m/b"; r se push
  printf 'package b\n\nfunc B() int { return 2 }\n' > b/b.go; c "B gives 2: TestA is red"; r se push
  echo "remote b.go:"; git --git-dir="$W/far.git" show work:b/b.go
fi
echo "== the kept list goes away, nothing else changes"; ls .se/results | grep go-list; rm .se/results/go-list*; 
r se test --all
pid=$(pgrep -f "$W/home/.se/bin|$S/bin/se-hub"); echo "own processes: $pid"; ps -o pid,args -p $pid 2>/dev/null
