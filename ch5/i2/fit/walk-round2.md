# 5.6 Walk, round 2: Q21 and Q2

Q21 was rewritten: slow disks, database queries, 50,000 items. This walk replaces the Q21 and Q2 rows of `walk.md`.
Inputs: `elements/blackboxes.md`, `records.md`, the RAID register in `board-export/work.md`, and `budgets.md`.
"Slow machine" below means the Q21.a case: every file read and every process start 100 times slower.
Numbers marked "estimate" are not measured.

## Summary

| Scenario | Imp | Diff | Verdict | Carrying decisions | Sensitivity point |
|---|---|---|---|---|---|
| Q21 Slow disks, queries, 50,000 items, fresh in 1 s, recompute on change | H | H | at risk | DEC29, DEC-8d, DEC-6c, DEC-6d, DEC13, DEC17, DEC28 | DEC29: a cold start rebuilds the index by reading every file |
| Q2 Install, "what next", push to dev; 5 min, 30 s, 5 min | H | H | at risk | DEC25, DEC-8g, DEC26, DEC21, DEC29, DEC-8d, DEC-7e, DEC-3b, DEC13, DEC17 | DEC25: the push runs Git and the Go toolchain as processes |

Both were walked before: Q21 as addressed (M, L), Q2 as at risk (H, M). Q21.a makes both harder.

## Q21 (at risk)

Path: Items (the warm index) with Checks, Work queue and Version control. The trace reaches Items only (c1).

### Q21.b Queries: addressed for search and point reads, at risk for links and state
- DEC29 keeps a warm in-memory index; the watcher keeps it in step (DEC-8d).
- A query reads memory, not disk, so slow file reads do not touch it.
- Back-check: quackitect's SQLite index answered a search at 50,000 files in about 1 ms, a point read in 17 µs.
- Link queries were not measured. Items' "Does" names no index of links to and from an item.
- State queries derive from checkpoint input hashes (DEC-6c). Row 4 probe 1 read them with one `git log` and one `git ls-tree`.
- On the slow machine, two process starts alone can exceed 100 ms (estimate). No decision keeps checkpoint data in memory.

### Q21.c Scale: at risk
- Warm reads hold at 50,000 items (DEC29 back-check).
- A cold start is the weak point. Quackitect's full rebuild at 50,000 files took 45 s on a fast disk.
- On the slow machine, a rebuild that reads every file can take far longer (estimate: minutes to an hour).
- The hash reconcile also reads every file, unless it compares size and modification time first. No decision says which.
- No decision says whether the index survives a restart.

### Q21.a Slow disks: at risk
- What runs in memory is safe: the hub (DEC17, embedded), the daemon's monitors (DEC-8d), the language server, MCP calls into SE.
- One Go binary (DEC13) keeps SE's own work in one process, so it starts few processes.
- The hook client (DEC-3b) is one process start per tool call: 7 to 10 ms today, about 1 s on the slow machine (estimate).
- ACP permission requests (DEC19) need no process start; they are the cheaper door on such a machine.
- Git and the Go toolchain are processes. Their cost falls on Q2.push (below).

### Q21.d Fresh within 1 s: addressed
- DEC-8d's watcher sees a change and Items reads one file. One slow read stays well under 1 s (estimate: about 10 ms).
- DEC29: the change ripples to every consumer, so no separate publishing waits in between.

### Q21.e Recompute on change: at risk
- DEC29 says "derived on read". DEC-6d caches "next" only "where it is expensive".
- No decision binds a memo for every derived result, such as the state, invalidated by the ripple.
- The ripple gives the signal a memo needs, so the gap is a rule, not a mechanism.

## Q2 (at risk)

Q21.a binds all three budgets. The budgets in `budgets.md` assume the reference machine.

### Q2.install (300 s): at risk
- Installation's 200 s covers package manager installs of Git, gh, jj, Vale, git-cliff and the Go toolchain.
- Installers start many processes and read many files. On the slow machine this can exceed 300 s (estimate).
- Downloads are network waits and not counted; the installers' own work is counted.
- Does Q21.a apply to outside installers? Q21 does not say.

### Q2.next (30 s): addressed warm, at risk cold
- Warm: an MCP call into the running SE (no process start), answers from the warm index (DEC29), next from DEC-6d's cache.
- The budget's Items share is 0.2 s warm, so the slow machine leaves the warm answer far inside 30 s.
- Cold: Items has 13 s for 2,000 items. At 50,000 items the rebuild took 45 s on a fast disk. That alone exceeds 30 s.
- Process steps loads the CUE model (5 s); a load per ask reads many files. It must stay loaded.

### Q2.push (300 s): at risk
- Carrying decisions that keep it short:
  - DEC25: SE's impact layer picks tests from the warm model, in memory; I/O tests do not run on every merge.
  - DEC-8g: contracts stop the ripple, so fewer packages are tested.
  - DEC29 with DEC-8d: the other checks (28 s) run on the warm model, in memory.
  - DEC26: a retest after main moved runs only affected tests; DEC21 keeps the bless valid across that merge.
- What runs as processes, each 100 times slower:
  - Git: fetch, merge, add, commit, push and the reads around them (Version control, 10 s). About ten starts (estimate).
  - The Go toolchain: one `go test` starts the go command, the compiler, the linker, vet and each test binary.
  - Go's cache check hashes every source file in the build graph, the standard library included (go command design; to be measured).
  - Vale: one start, plus reads of its style files.
  - The tracked pre-push hook (DEC-7e): Git starts the hook, which starts the se binary.
- Estimate for a one-file change: about 20 process starts and a few thousand file reads. On the slow machine this can take minutes.
- DEC-7e runs "the same checks" as the merge step. Run twice, they double the slow part. No decision makes the hook reuse the verdict for the same tree.
- A selector miss falls back to the whole suite (DEC25); the whole suite on the slow machine cannot fit 173 s (estimate).

## Sensitivity points and tradeoffs
- DEC29 cold start: every answer after a restart waits for the rebuild. It carries Q21.c and Q2.next.
- DEC25 Go adapter: test selection saves runs, but each run reads the build graph. It carries Q2.push and Q21.a.
- DEC-3b hook client: cheap on the reference machine, a process start per tool call on the slow one. It trades Q3 and Q10 against Q1 and Q21.a.
- DEC-7e tracked pre-push hook: a second door that rechecks. It helps guardrails and costs Q2.push twice on the slow machine.
- DEC28 ports: a Version control adapter that reads Git objects in-process (a Go Git library) would cut process starts. The port allows it without touching other elements.

## RAID changes proposed
- New risk (Q21.a, Q21.c): on the slow machine, a cold index rebuild or the push's Git and Go processes exceed Q2. P 3, I 4.
  Tripwire: the Q2 timed tests with the slow stand-in, or a timed run on a managed machine, exceed a limit.
  Fallback: keep the index across restarts and reconcile by size and modification time; read Git in-process behind the Version control port.
- R10 (Q2 timings): add the slow machine to its text; this risk then covers both.
- DEC29: add to Binds that every derived result is memoized and invalidated by the ripple (Q21.e).

## Fitness tests
- Q21.a to c as written: at 50,000 items with the slow stand-in, a search, a link query and a state query each take at most 100 ms.
- Add: the three Q2 timed tests with the same stand-in. Q21's verification today tests only the queries.
- Add: a cold start at 50,000 items with the stand-in, timed to the first "what next" answer.
- Add: count process starts and file reads per Q2.push through the stand-in. The count shows where the time goes before a managed machine is at hand.

## Send-backs
- To chapter 3: does Q21.a bind outside installers in Q2.install? Q2 says "dev branch"; DEC26 merges into main. One name is needed.
- To 5.5: Items' "Does" names the link index and the memo for derived results; Version control names whether reads run in-process.
- To 6: probe Go's cache check and a Git push under the slow stand-in. Then split the budgets for the slow machine.
