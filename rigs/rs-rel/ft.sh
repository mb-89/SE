cd /tmp/claude-0/s/696064399085/scratchpad/r-rel
t() { echo "=== $1"; git diff --stat | tail -1; timeout 280 se test se/internal/land/release_test.go se/internal/testsel 2>&1 | grep -vE ': pass$' | cut -c1-300 | head -${2:-8}; git checkout -q -- se; }
f() { python3 -I $S/fx.py "$1" "$2" "$3"; }
S=/tmp/claude-0/s/696064399085/scratchpad/rs-rel
t clean
f se/internal/land/release.go 'if a := refuseRelease(open, suite); a.Kind != cli.Done {' 'if a := refuseRelease(open, suite); a.Kind != cli.Done \&\& !yes {'; t "yes goes past the refusal"
f se/internal/testsel/golang.go 'out.skipped[t.id()], out.unknown = "go gave no result for it", append(out.unknown, t.id())' 'out.skipped[t.id()] = "go gave no result for it"'; t "no result is not kept"
f se/internal/testsel/golang.go '"a file it builds from or reads changed while it ran", append(out.unknown, t.id())' '"a file it builds from or reads changed while it ran", out.unknown'; t "changed while it ran is not kept"
f se/internal/testsel/testsel.go 'append(r.overTime, o.overTime...), append(r.unknown, o.unknown...)' 'append(r.overTime, o.overTime...), r.unknown'; t "add loses unknown"
f se/internal/testsel/golang.go 'if s.reuse { // the suite' 'if false \&\& s.reuse { // the suite'; t "no -short=false"
git status --short
