cd /tmp/claude-0/s/696064399085/scratchpad/r-fb
m(){ # file, sed, tests
 sed -i "$2" $1; echo "== $1: $(git diff --shortstat)"; rm -rf .se/results
 se test $3 > ../rs-fb/m.out 2>&1 & PID=$!
 for i in $(seq 100); do sleep 2; kill -0 $PID 2>/dev/null || break; ls .se/results/*.json >/dev/null 2>&1 && sleep 3 && break; done
 kill $PID 2>/dev/null; grep -hE '^--- FAIL|::Test' .se/results/*.failed.txt | head -6 || tail -2 ../rs-fb/m.out; git checkout -- $1; }
m se/internal/learn/raidcmd.go 's/if errors.Is(err, keep.ErrChanged) {/if false \&\& errors.Is(err, keep.ErrChanged) {/' se/internal/learn
m se/internal/sedoc/move.go 's/if edited { \/\/ the history/if false \&\& edited { \/\/ the history/' "se/internal/sedoc se/internal/state"
m se/internal/state/review.go 's/func same(a, b string) bool {.*/func same(a, b string) bool { return a == b || strings.ReplaceAll(a, "\\r\\n", "\\n") == strings.ReplaceAll(b, "\\r\\n", "\\n") }/' "se/internal/state se/internal/app"
git status --short
