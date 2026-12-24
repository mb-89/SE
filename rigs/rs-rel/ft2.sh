cd /tmp/claude-0/s/696064399085/scratchpad/r-rel
S=/tmp/claude-0/s/696064399085/scratchpad/rs-rel
t() { echo "=== $1"; SE_REAL=1 timeout 250 se test se/cmd/se/acts_real_test.go::TestRealAnAgentReleasesOnlyWhatIsGreen 2>&1 | cut -c1-400 | head -7; git checkout -q -- se; }
f() { python3 -I $S/fx.py "$1" "$2" "$3"; }
t clean
f se/internal/testsel/golang.go '"a file it builds from or reads changed while it ran", append(out.unknown, t.id())' '"a file it builds from or reads changed while it ran", out.unknown'; t "changed while it ran is not kept"
f se/internal/testsel/golang.go 'out.skipped[t.id()], out.unknown = "go gave no result for it", append(out.unknown, t.id())' 'out.skipped[t.id()] = "go gave no result for it"'; t "no result is not kept"
git status --short
