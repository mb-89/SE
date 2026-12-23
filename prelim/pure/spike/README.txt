The spike behind ../proposal.md. Nothing here is for merging as it stands.

obs.patch          against obs 5203b8b: src/obs/pure.py (the decorator, its check, its measurement), the marks, the test changes. All 1539 tests pass, also with OBS_PURE=check.
python/pure.py     the decorator alone, to read
python/planted.py  14 impure functions and a caller that changes a kept answer against the check:   OBS_PURE=check <python with obs> planted.py <obs>/src
python/planted2.py 20 harder impure functions, 8 refused; called like planted.py
python/stale.py    wrong answers of a kept function, called like planted.py; without OBS_PURE=check they are given
python/report.py   what the mark should say, from the notes of a run with OBS_PURE=measure OBS_PURE_NOTES=<folder>
python/purity.py   the measure, from Git:   python3 -I purity.py <obs> src/obs output,commands,sources,components,diagram,adapter,lsp <revision>...   (a mark changes nothing in it)
python/closure.py  how often a commit changes the code that a kept answer rests on
run.sh             obs's tests in one process, with CPU (its paths are those of the spike)
se.patch           against SE 56b192204: se/internal/pure (Keep, KeepBy), two kept functions, the two writers it found. TestNoGlobalState fails on it: see the proposal.
go/pure.go.txt     the Go package alone, to read
go/breaks          15 impure functions for the analyzer, and tests that try to break Keep: copy pure.go.txt to breaks/pure/pure.go first.
                   TestPointerKeyIsStale, TestWriteBetweenLooks and TestRecursionSameKey name what stays open in Keep itself.
go/gopure          the analyzer with -declared:   gopure -dir <SE>/se -declared . ./internal/...
Switches of obs/pure.py: OBS_PURE=check | measure; OBS_PURE_KEPT=<folder> keeps answers over runs.
