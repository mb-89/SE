# RD1.2: Rewrite the I/O doors at 41% of their size

Gain: 3,208 production lines, from 5,479 to 2,271 or fewer.
estimate_min: 600

## Packages

The counts are from branch claude/happy-tesla-va0d5i-night-half at step 19 (2026-12-18).
Measure with the count of the goal. Run it in `se/`:

```
python3 - <<'PY'
import os
n={'prod':0,'test':0}
for d,_,fs in os.walk('.'):
    if '/testdata' in d or '/fixtures' in d: continue
    for f in fs:
        if not f.endswith('.go'): continue
        s=open(os.path.join(d,f),errors='ignore').read()
        if 'Code generated' in s[:500]: continue
        k='test' if f.endswith('_test.go') else 'prod'
        n[k]+=sum(1 for l in s.split('\n') if l.strip() and not l.strip().startswith('//'))
print(n)
PY
```

For one package, run the same script inside its folder (it counts the sub-folders too).

| Package | Prod lines today | Target |
|---|---|---|
| `se/internal/io` | 239 | 99 |
| `se/internal/io/vcs` | 1,640 | 681 |
| `se/internal/io/programs` | 796 | 330 |
| `se/internal/io/files` | 734 | 305 |
| `se/internal/io/osdoor` | 458 | 190 |
| `se/internal/io/harness` | 369 | 153 |
| `se/internal/io/localdoor` | 353 | 146 |
| `se/internal/io/forge` | 337 | 140 |
| `se/internal/io/clock` | 177 | 73 |
| `se/internal/io/statedir` | 173 | 71 |
| `se/internal/io/logfile` | 132 | 54 |
| `se/internal/io/releases` | 71 | 29 |
| Sum | 5,479 | 2,271 |

## Moves

Each package is rewritten fresh from its tests and its contract, not trimmed: the trimming angle is used up (phase 1
of ch7/i2/research/half-the-code.md). The moves below are where the gain comes from.
- vcs real: one table of git commands and one parser per git output format; Head reads through the Log parser.
- vcs fake: already one commit graph (step 12). Take the next cut from the world-building API. Keep each method that tests in other packages call, and build each on the graph in a few lines.
- programs: Real.run, Fake.Run and Interactive share one path: check the list, look up, build the command.
- harness: Real and Fake share Path, Export and Transcript through one store interface.
- files, statedir, logfile: one atomic write and one real-path resolver (started in phase 1: files.Replace).
- forge: decode the GitHub issue JSON straight into issues.Issue.
- Weighed and refused: go-git. It has no git worktree, no three-way merge or merge-tree, and no pre-receive refusal, which the contract suite pins.

## Steps

1. Branch from main. Name the branch `rd/rd1.2-io`. Build `se` from it.
2. Measure the packages with the count. Write the numbers into the first commit message.
3. Run the gates on the untouched branch. Note the tests that fail before any change.
4. Take one move at a time, the largest first. Keep each step small: one file group or one kind of change.
5. After each step, run all gates. Commit only a green step. Push it at once.
6. When a move needs a change of what SE does, stop that move. Write it as a proposal (level, ID, what changes for
   the person, lines gained, tests and claims that change) and go to the next move.
7. When the target is reached, or no move is left, write the report (see Done) and push it.

## Gates

- `gofmt -l .` gives nothing (in `se/`).
- `go vet ./...` passes, and `GOOS=windows go vet ./...` passes.
- The full test suite passes. SE's guard refuses a direct `go test` in an agent session: run `se test --all` (build
  `se` from the branch first). It selects only the tests that the uncommitted changes touch. So mark every test
  file for the run (append one unique comment line, run, remove the line again). Then it selects the whole suite,
  TestTodaysTree (the tree-wide boundary test) and the contract tests included. A log with "0 selected" is a failure.
  On a CI runner with no guard, `go test -count=1 ./...` in `se/` is the same gate.
- `python3 ch6/i2/verify65.py` prints "errors 0".
- Two tests fail in the cloud container on the baseline already: TestNoDaemonStillTakes and
  TestElementSuitesHubOff. Check them on main before the spike starts; do not count them against the spike.
- Readability is at least as before: no packed statements, no one-letter names, the comments that explain why stay.
- No behaviour is lost. Every command, request, setting, guard, check and message works the same way for the person
  and for agents. The tests are the proof: no test is deleted or weakened to make a step pass. A change of what SE
  does is a proposal for the person, not a step of the spike.
- No package-level variables (TestNoGlobalState). Only the doors under `internal/io` and a `main` may use `os`
  (the boundary rules).

## Risks and what the tests pin

- The real git suite (SE_REAL=1) failed in the cloud container also for tests the change did not touch. Run it on a machine where it passes on main.
- Windows parts (lock, process, paths) are checked only by the Windows vet; keep them small and separate.
- Tests across many packages use the vcs fake's API (Bare, Refuse, Release, Clone, Made, Refs, Occupy).

## Done

The packages are at 2,271 lines or fewer, and every gate is green on the last commit.
Or: a report in `ch7/i2/research/half-spikes/RD1.2-report.md` gives the lines reached, what blocked each move, and
what would reach the target (proposals with their level and gain).

## Branch

Start from main. Push to `rd/rd1.2-io` only. Do not merge. Do not open a pull request.
