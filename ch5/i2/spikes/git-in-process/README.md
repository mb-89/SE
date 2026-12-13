# SP10 Git inside SE's process

Spike for Q21.a and Q2, before VC1.1 (Git port). It compares a Go Git library with one kept Git process, for the
calls of the Version control port (`prelim/design-input/VC1.md`, D1).

## Bottom line

**Provisional pick: keep one `git cat-file --batch-command` process for object reads, and start a Git process for
each other call, as today.** go-git is not the pick. Claim "a Go library is faster in process" failed at 50,000 files.

- The kept process reads one file at a ref in 0.05 ms, against 1.8 ms for a process per call. It reads all 50,000
  files in 3.1 s, against about 101 s with a process per call and 8.9 s with go-git.
- go-git is fast for refs (0.02 ms), but slow for every call that walks a tree or the index. At 50,000 files: Files
  1.25 s, status 0.41 s, commit 0.6 s, checkout 1.7 s, push 3.8 s, peak memory 631 MB.
- go-git cannot do three calls the port needs: a three-way merge, a commit of the named paths only, and the
  repository's hooks.

This holds on the managed machine (this container). The reference machine is open (below).

## What was compared

| Option | What it is |
|---|---|
| Process per call | Today's `se/internal/io/git` Real: one `git` process for each call. The baseline. |
| One kept process | One `git cat-file --batch-command` process for the life of SE. It answers a ref to an id, Show, Files and Log. All other calls start a process, as the baseline does. Git has no kept process for the working tree, the refs list or writes. |
| go-git | go-git v5.18.0 in SE's process, for every call it can do. |

go-git v5.18.0 is the newest version that builds with SE's Go 1.24. Version 5.19.0 needs Go 1.25, and 5.19.4 needs
Go 1.26.

## Setup

- Managed machine: this cloud container. Linux, 4 cores (Xeon, 2.3 GHz), 15 GB memory, ext4 on a virtual disk,
  Git 2.43.0, Go 1.24.7.
- Repositories made with `git fast-import`, local only, with a local bare remote. No network.
  - small: 500 files, 300 commits, 2 branches.
  - large: 50,000 files of about 900 bytes, 2,000 commits of 25 changed files each. `.git` is 24 MB packed.
- Each option runs in its own process, on its own copy of the repository and the remote.
- Each call runs 10 times (large) or 20 times (small); the tables give the median. go-git's status on the large
  repository runs 3 times.
- The large repository ran twice. The medians of the two runs differ by less than 20 %, with two exceptions: the
  single open of the process per call (2.6 ms and 1.9 ms) and the kept process's status with changes (39 and 54 ms).
- The container's global Git config signs each commit (about 40 ms). go-git never signs, so the bench turns signing
  off for Git.

## Results: large (50,000 files)

Median in ms. Procs: Git processes started by SE per call.

| Call | Process per call | One kept process | go-git |
|---|---|---|---|
| Open and first answer | 2.6 | 2.6 | 29.6 |
| Branch (current) | 1.5 | 1.6 (process) | 0.01 |
| Ref to id | 1.5 | 0.04 | 0.02 |
| Show one file | 1.8 | 0.05 | 0.22 |
| Branches | 1.5 | 1.5 (process) | 0.05 |
| Log, all 2,000 commits | 20 | 70 | 20 |
| Files (50,000 paths) | 63 | 34 | 1,266 |
| Changed, clean tree | 42 | 38 (process) | 423 |
| Changed, 6 changes | 37 | 39 (process) | 406 |
| Show every file at HEAD | about 101,000 (scaled from 1,000 files) | 3,197 | 8,880 |
| Commit one file | 103 | 106 (process) | 607 |
| Checkout to a branch and back | 90 | 90 (process) | 1,700 |
| Fast-forward | 44 | 44 (process) | 857 |
| Merge, not a fast-forward | 104 | 104 (process) | not possible |
| Push with lease, local remote | 74 | 72 (process) | 3,833 |
| Fetch, nothing new | 13 | 11 (process) | 2 |
| Peak memory | SE 24 MB | SE 21 MB, kept Git 132 MB | SE 631 MB |

## Results: small (500 files)

| Call | Process per call | One kept process | go-git |
|---|---|---|---|
| Open and first answer | 1.5 | 1.5 | 2.0 |
| Ref to id | 1.6 | 0.04 | 0.02 |
| Show one file | 1.8 | 0.05 | 0.09 |
| Log, all 300 commits | 4.1 | 8.8 | 2.8 |
| Files | 2.2 | 0.3 | 3.7 |
| Changed, 6 changes | 2.5 | 2.7 (process) | 4.3 |
| Show every file at HEAD | 863 | 26 | 38 |
| Commit one file | 9.2 | 9.2 (process) | 7.1 |
| Checkout to a branch and back | 7.1 | 7.1 (process) | 21 |
| Push with lease, local remote | 21 | 25 (process) | 104 |

At the small size all three options are fast enough for every budget. The choice matters at the Q21 size.

## Checks

`go test` in `bench/` runs the checks on a tiny repository (60 files). All pass. The go-git gaps are checks that
pass while the gap stays, and fail when go-git closes it.

| Check | Process per call | One kept process | go-git |
|---|---|---|---|
| Parity: Branch, Head, Log, Show, Files, Changed, Branches give the same answer | baseline | same | same |
| Freshness: a commit by another process is seen at once | yes | yes | yes |
| Lease: a stale lease is refused, the remote stays; fetch, merge and a fresh lease push | yes | yes | yes |
| Commit takes the named paths only; other staged paths stay staged | yes | yes | **no**: commits the whole index |
| A refusing `commit-msg` hook stops the commit | yes | yes | **no**: go-git runs no hooks |
| Merge that is not a fast-forward | yes | yes | **no**: "unsupported merge strategy" |
| Fast-forward moves the branch and the working tree | yes | yes | yes, with a reset: go-git's merge moves the ref only |

## Answers

1. **Which option for VC1.1?** The kept process for reads, a process per call for the rest (bottom line). go-git is
   rejected: slow on large trees, 631 MB, three port calls it cannot do.
2. **Does a kept process see changes made by others?** Yes. After a commit by another process, the kept process
   gives the new head and the new file at once (check "Freshness").
3. **Where does the kept process lose?** Log. It reads each commit in one round trip, so all 2,000 commits take
   70 ms, against 20 ms for `git log`. VC1.1 keeps `git log` as a process for Log.
4. **What does the pick give Q21.a?** The warm index (IT1.1) starts by reading every item. With the kept process
   that is 3.1 s for 50,000 items. With a process per call it is about 101 s. A single read is 0.05 ms, well in
   the 100 ms budget.
5. **What does the pick give Q2?** Writes and exchange stay processes. Their cost does not change from today: a
   commit at 50,000 files is about 0.1 s, a push to a local remote about 0.07 s.
6. **Does go-git remove Git from the bare host?** No. For a local remote, go-git itself starts `git-receive-pack`
   and `git-upload-pack`. The bare-host rule installs Git in any case.
7. **Binary size.** A small program that uses go-git is 8.5 MB (stripped); the same with `os/exec` is 1.7 MB. go-git
   adds about 6.8 MB to SE's 4.7 MB binary.

## Findings for later packages

- **VC1.1.** Put the kept process behind the port as an adapter detail: the port does not change. Start it on the
  first read; restart it once if its pipe breaks. Keep `git log`, `git status`, branch calls and all writes as
  processes.
- **VC1.1.** A kept process needs a clean end: close its input when SE stops. A crash leaves no lock, because
  `cat-file` takes none.
- **VC1.2.** `--force-with-lease` is a force push. With a lease that matches, it overwrites the other worker's
  commit when the caller has not merged. A plain push is already refused when the remote has a commit that the
  local branch does not hold. VC1.2 must merge before a lease push, or use a plain push and read the refusal.
- **VC1.2.** git's refusal says "stale info"; go-git's says "non-fast-forward update". Neither is typed, so the
  adapter maps the text to `Moved`.
- **Environment.** A person's global Git config can sign commits and add hooks. A Git process obeys it; go-git
  ignores it. On this container signing adds about 40 ms per commit.

## Open

- **The reference machine was not available.** The card asks for numbers on it too. Question for the person: run
  `bench/` on the reference machine (commands below) before VC1.1 merges? On Windows a process start costs more
  than on Linux. This makes the kept process gain more, so the pick should hold. This is not measured.
- **SP11 did not run with this spike.** The managed-machine half is this container alone.

## How to run

From `bench/` (its own Go module, not part of `se/`):

- `go test .` runs the checks.
- `go build -o gitbench .`, then `./gitbench -make large -dir D` makes the repository once.
- `./gitbench -size large -dir D -adapter exec|kept|gogit -iters 10` prints one JSON line per call.

The raw results of the runs above are in `results/`.
