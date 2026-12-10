# Git as SE's substrate: research for the next iteration (10 Dec 2026)

The question (the person, 10 Dec): a Git remote already stood in for an outside database, and push and pull solved a synchronization problem. Git is a hard dependency anyway. Which of SE's problems could Git solve, so that SE does not build them itself? What does the outside world do? Which other hard dependencies could serve the same way?

## Bottom line
- Git can carry most of SE's shared state and coordination. The pattern: a namespace of refs (`refs/se/...`), Git notes and annotated tags, on a shared remote that can be a local bare repository.
- Four Git mechanisms do most of the work. I tested each in a scratch folder with Git 2.43 (section "Tested here").
  - A create-only push is a lock or a claim: of two workers, exactly one wins.
  - An atomic push changes several refs together or none.
  - Notes keyed by a tree ID keep a test result valid across a rebase or a reworded commit.
  - A hook on the shared remote is a local merge gate that needs no hosted CI.
- Seven places in SE would gain, best first:
  1. The release source.
  2. The installer's lockfile and repair.
  3. Worker claims and landing (instead of `ch8/board8.py` and `ch8/build.py`).
  4. The test-result cache.
  5. The release and push records.
  6. The agent-session record.
  7. One fake instead of several in the tests.
- The remote need not be files. Git starts a program named `git-remote-<scheme>` for a URL `<scheme>::<address>`, so SE itself can be the remote. I built two such remotes that keep everything in memory (section "A remote that is code"). The faithful one keeps real Git objects in memory and cost 18 ms a push.
- The hub of CR-15 is NATS, as in kern: an embedded NATS bus, one subject per name, one writer per subject. Git does not apply there (correction by the person, 10 Dec).
- NATS also covers live coordination between sessions. Its key-value store keeps a revision per key, so a claim is a create with a revision check.
- The split: NATS for what is live (messages, claims, heartbeats). Git for what belongs with the repository (versions, records, results, history).
- The other hard dependencies offer the same kind of gift.
  - Claude Code plugins and marketplaces could replace most of the installer's harness part.
  - Lefthook remotes could distribute SE's hook configuration.
  - Vale packages could distribute SE's prose style.
  - git-cliff is not needed: Git's log and trailers give the version bump. Gate 8 warning 7 goes away with it.

## What the outside world does
| Project | What it keeps in Git | How | Lesson for SE |
|---|---|---|---|
| Gerrit NoteDb | All code-review data (Gerrit 3.0 and later has no other database) | A commit chain per change under `refs/changes/../meta` | A production system replaced its SQL database with refs. History, backup and federation come free. |
| git-bug | Issues and comments | Git objects under its own refs; `git bug push` and `pull` sync them | Offline-first data rides on the remote the project already has. |
| Beads (Steve Yegge) | An issue tracker for coding agents | A JSONL file committed to Git, a SQLite cache, a merge driver for the JSONL | Built for agents. A merge driver turns concurrent edits into clean merges. |
| Git AI, Agent Note, git-memento, Origin | Which agent, model and session wrote a line or a commit | Notes under `refs/notes/<tool>`, a short trailer on the commit | Notes keep the record out of the diff; the trailer links them. SE already writes trailers. |
| Entire | The agent's session (prompt, transcript, tool calls, tokens) per checkpoint | A separate branch, or one ref per checkpoint, linked by an `Entire-Checkpoint` trailer | The working branch stays clean. Caveat: in a public repository, anyone can read the transcripts. |
| git test (Michael Haggerty) | Test results per commit range | Notes under `refs/notes/test/<name>`, keyed by tree, not commit | Results survive amends and rebases. Jeff King's caveat: the tree is not the only input (tool versions, configuration). |
| git-annex | Where each file's content lives, on which remote | A `git-annex` branch of log files, merged by union (lines from all sides) | Append-only logs merge without conflicts. |
| Claude Code plugin marketplaces, Lefthook remotes, Homebrew taps, Go modules, vcpkg | Packages and configuration to distribute | A Git repository, pinned by tag or commit | Distribution by `git clone` and a tag is normal practice. |
| crates.io index, CocoaPods specs (counterpoint) | A package index | One big Git repository | Both outgrew Git. Every client fetched the whole index, so crates.io moved to a sparse HTTP protocol (Rust 1.68). Git stays its source of truth. |
| Cursor (counterpoint) | Tried Git objects as a distributed key-value store | Object lookups over the network | They dropped it: the object walk is sequential, and each step costs a round trip. |

The limits the sources agree on:
- Git suits low write rates, shared data, and history.
- One write-up says thousands of writes a minute need careful work, and tens of thousands do not work.
- Git locks with lock files, so many local writers on one repository wait for each other.

## Git's toolbox (what SE would use)
- Refs in an own namespace (`refs/se/claims/<item>`, `refs/se/status/<item>`). They are not checked out and do not show as branches. They travel only with an explicit refspec.
- Compare-and-swap:
  - `git update-ref <ref> <new> <old>` writes only if the ref still holds the old value.
  - On a remote, `git push --force-with-lease=<ref>:<old>` does the same; an empty old value means create-only.
  - `git update-ref --stdin` and `git push --atomic` apply several changes together or none.
- Notes (`refs/notes/<name>`): data attached to any object (a commit, a tree, a blob) without changing it. They need their own refspec to travel.
- Trailers (`git interpret-trailers`, `%(trailers)`): SE uses them already (`SE-Push-Dev`, `SE-Chat-Setting`).
- Annotated tags: a message plus a pointer, optionally signed. `git ls-remote --tags --sort=-v:refname` lists the versions of a remote without a clone.
- Tree IDs as content hashes:
  - `git rev-parse <commit>:<folder>` gives the ID of a folder's content.
  - For an uncommitted tree, run `git add -A` and `git write-tree` with a temporary `GIT_INDEX_FILE`; this leaves the person's index alone.
- Hooks on a bare remote (`pre-receive`, `update`): they run where the push lands, and their exit refuses or accepts it.
- Worktrees: one checkout per worker or background run, sharing one object store.
- Merge drivers and `merge=union` in `.gitattributes`, for append-only files.
- Transport:
  - `git daemon` or `git http-backend` serve a repository on a network.
  - `git bundle` moves refs as one file, offline.
  - A local path is a remote too.
- Others worth knowing:
  - `git bisect run` finds the commit that broke a test.
  - `git rerere` replays a conflict resolution it saw before.
  - `git range-diff` compares two versions of a series.
  - `git config` has layers (system, global, local, worktree) and `--show-origin`.

## SE's problems, one by one
"Today" is SE at the gate 8 state (`21e14388`). The design rule stays: only the git module (C37) calls Git, so each idea below is a new operation of that module.

| # | Problem | Today | With Git | Gain | Cost or risk | Verdict |
|---|---|---|---|---|---|---|
| 1 | Release source (C22): which SE versions exist, and fetch one | `releases.Real` knows only the release in the binary. A GitHub listing is not built. Q11.v and Q4.vb fail for want of a release branch. | SE's repository is the release source. `git ls-remote --tags` lists the versions; `git clone --branch vX` or `git fetch` plus `git checkout vX` installs or upgrades. Signed tags give trust. | No GitHub API and no new code path. It works with any Git host, a mirror, or a local bare repository. In tests, a bare repository with tags is the release source, so Q11.v and Q4.vb become testable. | The install line already clones, so almost none | Do |
| 2 | Installer lockfile and repair (C21, `apm.lock`, "installed SE differs from its lockfile", `RUNME setup repair`) | SE hashes each installed file and compares the hashes with the lockfile | `~/.se` is a clone of a tag. `git status --porcelain` names a changed file; `git restore` and `git clean` repair it; `git describe` names the version. | Less code. The repair is exact. | The harness files in `~/.claude` are outside the clone. They keep their hashes, or move to a plugin (see "Other hard dependencies"). | Do, for the SE part |
| 3 | Worker claims, status and landing (the board, `ch8/board8.py`, `ch8/build.py land`, `work.max_workers`, "one background run at a time", which is not built) | Throwaway Python in the book, files on disk, the integrator's hand | Claims are create-only pushes of `refs/se/claims/<item>` to a shared remote; a release is a delete with the lease. Status is `refs/se/status/<item>`. Landing is a push to the shared remote, whose `pre-receive` hook runs SE's checks, the "not rocket science" rule. | Races are decided by Git and not by SE. A worker in another cloud session or on another machine sees the same state. The history of claims is free. It is in Go plus Git, not Python. | Claims need a shared remote; for one machine, a local bare repository is enough. The hook runs where the remote lives. | Do in the next iteration; it is the first thing CR-15's flow needs |
| 3b | (the same, live) | | Claims as NATS key-value entries, created with a revision check | No Git round trip; watchers see a claim at once | A claim leaves no trace in the repository | Choose NATS for live claims, Git when the claim should be in the history |
| 4 | Test-result cache (E7: `.se/results/`, sha256 of the input files, "passed on the same inputs", the release suite reuses results, F15) | SE hashes the files itself, and the cache is local | The key is the tree ID of the inputs plus the tool versions (Jeff King's caveat). Results are notes under `refs/notes/se-results`, keyed by that tree. | Git computes the hashes. Results survive a rebase. A push shares them, so the release suite reuses a worker's runs from another machine. | Notes need their refspec. The key must name the tool versions, or a stale pass is reused. | Try: measure against today's hash code first |
| 5 | Release and push records (`.se/releases/<v>.toml`; the push records under `.se` that made F15.v, F15.vb, F40.vd and F26.vc list `.se` as changed, CR-13 #804 and #821) | Files written into the work tree, then committed | The release report is the annotated tag's message. A push record is a note on the merge commit, or a trailer (as `SE-Push-Dev` already is). | No dirty tree and no `unchanged` exceptions in the cases. The record sits on the object it describes. | `se retro` and the release read notes and tags, not files: C41's table of stored formats changes. | Do, with a change request against C41 and C32 |
| 6 | The agent-session record: step costs and the chat per commit (E9), the retro reading transcripts, which chat made which change | Transcripts are read from the harness folder; the op log is local | A note per commit with the chat ID, model, tokens and cost, linked by a trailer, as Git AI and Entire do. Transcripts stay out unless the person asks for them. | The retro works from the repository alone, on any machine. It is a known pattern. | Privacy: notes are pushed with the repository. Keep transcripts out by default; that is the person's choice. | Try |
| 7 | Test fakes for outside parts (CR-3: a write to a remote is tested against a local bare repository) | A releases fake, a harness fake, and others | Everything shared (releases, claims, results, records) goes through the git module. A local bare repository is its far side in every test, as in C7. | Fewer fakes. The real Git runs in the work tests, cheaply. | None beyond the above | Follows from 1 to 6 |
| 8 | Machine-local logs (`.se/op.log`, `step.log`, `findings.json`, `bench/`, `load-ledger`) | Local, ignored by Git, read by the retro on the same machine | If the retro must cover several machines: a `se-log` branch of append-only files, merged by union (git-annex). | A shared retro | A write per event is too many commits; batch them at the checkpoint. | Not now; only when a retro needs more than one machine |
| 9 | Settings layers (default, `se.toml`, chat) | SE's own reader of three layers | `git config` layers with `--show-origin` | Little: `se.toml` is TOML and a contract, and the chat layer is not a Git scope | A second settings format | No |
| 10 | The hub of CR-15: messages between modules in one process | Designed in CR-15 | Refs or notes as a bus | None: about 26 ms a message, and Git has no push notification | Latency, and polling | No: the hub is NATS (kern). Messages between sessions go over NATS too. |
| 11 | Change suspects and trace (CR-13 #10: only Markdown front matter is read; F31 is not set up) | A front-matter reader | `git log --follow`, `git diff --name-only <base>`, and trailers that name the requirement a commit serves | A trace from the history, not only from the files | Trailers depend on discipline at every commit. SE writes the commits itself, so it can add them. | Try, small |

## Tested here (scratch folder, Git 2.43, a local bare repository as the shared remote)
1. Claims:
   - Workers a and b each pushed `refs/se/claims/i7` create-only (`--force-with-lease=<ref>:`).
   - a won and b was refused; the remote names a.
   - b could not delete a's claim; a could delete its own with its lease.
2. Atomic push: b pushed a status ref together with the claim it had lost. Both were refused, and neither landed.
3. Results by tree:
   - A note on a commit's tree survived `git commit --amend` with a new message: the commit ID changed, the tree did not.
   - Pushed, the note reached the other clone. It needed an explicit refspec.
4. Release source:
   - `git ls-remote --tags --refs --sort=-v:refname` listed v0.2.0, then v0.1.0, with no clone.
   - `git clone --depth 1 --branch v0.2.0` installed it.
   - A file added by hand showed in `git status --porcelain`, and `git clean` removed it.
5. Gate on the remote: a `pre-receive` hook refused a push to `main` whose tree failed a check, with the remedy as its message. The fixed push landed.
6. Speed, on this machine: a claim (create and push) took 26 ms, and reading all claims (`git ls-remote`) took 5 ms.

These are shell checks for research. The product would make each one an operation of the git module in Go, with a contract-suite case against the fake and the real module.

## A remote that is code (the person's follow-up, 10 Dec)
The idea: the remote may be a piece of code that only talks like a remote, with its state in memory and no files. Git supports this by design.
- For a URL `<scheme>::<address>`, Git starts the program `git-remote-<scheme>` from `PATH` (gitremote-helpers(7)). The program answers on stdin and stdout.
- Known helpers of this kind: git-remote-hg (Mercurial), git-remote-gcrypt (encrypted remotes), and helpers for S3, IPFS and AWS CodeCommit.
- The helper declares what it can do:
  - `import` and `export` move text streams in fast-import format, so the helper needs no pack code.
  - `connect` pipes Git's own protocol to a server.
  - `list` names the refs, which the helper may compute.
  - A push is answered per ref with `ok` or `error <ref> <cause>`. Git shows the cause as "remote rejected (cause)".

I built two such remotes in Go ([spikes/git-remote/](spikes/git-remote/README.md)). Each is one binary: a hub process that holds the state, and the helper, which is the same binary under the name `git-remote-...`. They talk over a Unix socket. On disk there is only the socket; when the hub stops, the remote is gone.

| | Snapshot remote | Faithful remote |
|---|---|---|
| State in the hub | Files per ref | Real Git objects and refs (go-git, `storage/memory`) |
| Helper speaks | `import` and `export` (fast-import streams) | `connect` (Git's pack protocol, served by go-git's `transport/server`) |
| Code | About 350 lines, no library | About 200 lines, with go-git |
| Clone, push, pull between two clones | Works | Works |
| Same commit IDs in every clone | No: each clone builds its own commits | Yes |
| A gate refuses a push with SE's cause and remedy | Works | Works: after go-git stores the push, the hub resets the ref and answers with the cause |
| Two workers claim the same item | Refused by a rule in the hub | Refused by Git's own rule ("fetch first"), with no claim code in the hub |
| A ref computed when it is read | Works: `refs/heads/findings` lists the refused pushes | Possible, not built |
| Notes travel | Not tried | Works |
| One push of a claim | Not measured | 18 ms (a bare repository on disk: 26 ms); reading all refs: 10 ms |

What I found on the way:
- Git's push negotiation (`push.negotiate`, set to true on this machine) runs a fetch before each push, which hung against the helper. With it off, every push worked. A product helper must handle it, or SE sets it off for its remote.
- go-git speaks only protocol version 0 and 1, and its fetch negotiation said "no common commits", so a fetch sends everything again. That is fine for small namespaces of refs, and slow for big histories.
- go-git's server has no hooks. The gate checks after the push is stored and puts the ref back. The refused objects stay in memory; real Git would quarantine them.
- The faithful hub serves one session at a time; a lock is enough for this load.

What it opens for SE:
1. Not the hub, and not an outside door. The hub is NATS. SE's outside interfaces are `se <command>` in the shell and `se mcp` for a harness whose hook cannot rewrite (C29 use 11, CR-13 #814). A door through `git push` would add a third (the person, 10 Dec).
2. Tests get a real far side with no files. A Go test runs the in-memory store in its own process and points the real `git` at it. The contract suite of the git module (C37) runs against it unchanged.
3. Any outside service can be mocked this way, as the person did for a database. The real adapter maps refs to the service, and the test adapter keeps them in memory. One contract suite runs against both, as C10 has I/O modules do.
4. Persistence becomes a choice: in memory, written out as a bundle at the end, or forwarded to a real remote.

Limits:
- A helper must be on `PATH`. The installer would link `git-remote-se` to the `se` binary, the way the spike picks its role by its name.
- Across machines, the helper needs a network transport (SSH or HTTP) instead of a local socket. go-git has the pieces; this is not tested here.
- The shell door's git block list must let the agent push to `se::`, and Claude Code's permission rules must allow it.
- Two of the tests needed a workaround (push negotiation off, HEAD set to main in the hub). Both are small, but they show that Git's client has corners a home-made remote must meet.

## Every Git tool, and a use for SE (10 Dec)
Git 2.43 lists 167 entries (`git help -a`): commands, guides, GUIs, and bridges to other systems. Below are all commands that could serve SE, each with one use. Verdicts: **already** (SE uses it), **use**, **maybe**, **no**. Elements: E1 installer, E2 session and state, E3 guidance, E4 registry and CLI, E5 workers, E6 checks. Also E7 test selection, E8 push and release, E9 learning.

The ten best, beyond what SE does today:
1. `merge-tree --write-tree`: test a merge in memory, with no worktree. The landing and a claim's "will this merge?" check.
2. `merge-file`: a three-way merge of one file. An upgrade keeps the person's edits to files SE wrote, such as the Vale style.
3. The `reference-transaction` hook: Git reports every ref change, also from hand commands. The op log sees them without wrapping Git.
4. `.git/info/exclude`: SE's local files are ignored without touching the person's `.gitignore`. That fits foreign projects (CR-9).
5. `.gitattributes` with `check-attr`: SE's per-path marks (owner, generated, which checks) live in Git's own format.
6. `notes` and `write-tree` with a temporary index: test results keyed by content (tested, section "Tested here").
7. `range-diff`: the delta between two rounds of a worker's series. That is the "delta review" i7 needed.
8. `bisect run`: finds the push that broke a test, for the retro's "missed by the impact check".
9. `sparse-checkout` in a worker's worktree: the agent sees only its item's paths, which means less context and fewer stray edits.
10. Signed tags with `verify-tag`: the installer trusts a release by its signature.

### Everyday commands
| Command | What it does | Use for SE | Verdict |
|---|---|---|---|
| `init`, `clone` | Make or copy a repository | `se new`; the install line clones SE | already |
| `add`, `commit` | Stage and record | E2's checkpoint commits exactly the step's owned paths | already |
| `status` | Changed and untracked files | E2's "files stay uncommitted" answer; use `--porcelain=v2 -z`, the stable machine form | already |
| `restore` | Put a file back from a ref | E1 repairs the installation; a check's remedy restores a generated file | use |
| `reset` | Move a branch | Drop a landing that a check refused | maybe |
| `rm`, `mv` | Remove, rename with Git's knowledge | `se` renames a decision or doc with `git mv`, so `log --follow` and the trace keep the history | use |
| `switch`, `checkout`, `branch` | Branches | Work branches, cleanup of leftover branches (F22) | already |
| `merge` | Join histories | `se push dev` | already |
| `rebase` | Replay commits | `--autosquash` tidies a worker's branch before landing. `--exec "se test"` tests each commit of a series. | use |
| `cherry-pick` | Copy one commit | Carry a fix from dev to the release branch | maybe |
| `revert` | Undo with a new commit | The remedy for a bad push to dev: undo without rewriting history | use |
| `stash` | Park changes | `se push dev` with uncommitted changes | already |
| `worktree` | More checkouts, one object store | One per worker and per background test run | already |
| `tag` | Name a commit | Releases. Also gate states in the book (`gate8-r2`) instead of "the commit that holds this file". | already, extend |
| `describe` | Name a commit by the nearest tag | `se version` answers "7.2.0-3-gabc123" for a build between releases | use |
| `log`, `show`, `diff` | History, content, changes | Retro, impact check, release report | already |
| `shortlog` | Commits per author | The retro counts per agent and per chat, together with `.mailmap` | maybe |
| `range-diff` | Compare two versions of a series | The delta review of a reworked item: only what changed since the last review | use |
| `grep` | Search, also at a ref with no checkout | A check reads the merged tree of a landing without a worktree | use |
| `bisect run` | Find the commit where a test starts failing | The retro names the push that broke a test that the impact check missed | use |
| `blame`, `annotate` | Which commit wrote each line | With the chat in a trailer or note, `se explain` answers "which step and chat wrote this line" | use |
| `notes` | Data on an object | Test results by tree; session records per commit | use |
| `archive` | A zip or tar of a tree | The Vale package and the release zip; `export-ignore` leaves tests out | use |
| `bundle` | Refs and objects as one file | Move work between machines with no shared remote; persist the in-memory remote | use |
| `fetch`, `pull`, `push`, `remote` | Exchange with remotes | Push to dev and release; refspecs for notes and claims | already |
| `clean` | Remove untracked files | Installer repair; clearing a test worktree | use |
| `sparse-checkout` | Check out part of a tree | A worker's worktree holds only its item's paths | use |
| `submodule` | A repository inside one | Vendoring SE parts into a project. Submodules confuse people and agents alike. | no |
| `config` | Settings in layers | SE writes its refspecs, merge drivers and `push.negotiate` through an include file it owns | use |
| `maintenance`, `gc`, `repack`, `prune`, `pack-refs`, `commit-graph`, `multi-pack-index` | Housekeeping | `git maintenance register` for projects with many claims and notes | use |
| `reflog` | Where each ref was before | Undo after an agent's hard reset; the retro spots forced moves | use |
| `fsck` | Integrity check | A health check, such as a future `se doctor` | maybe |
| `rerere` | Replay conflict resolutions | Workers who rebase the same conflict twice resolve it once | use |
| `merge-tree --write-tree` | Merge in memory, report conflicts | Landing and claims: will the item merge cleanly, without a worktree? | use |
| `verify-commit`, `verify-tag` | Check signatures | The installer trusts a release tag only with a valid signature | use |
| `scalar` | Set up a big repository | For a person's very large repositories; SE's own are small | maybe |
| `help`, `version`, `bugreport`, `diagnose` | Information | The OS door reads `git --version` today. `bugreport` output goes into an SE problem report. | already, maybe |
| `replace`, `filter-branch` | Rewrite or graft history | History rewriting has no place in SE's flow; for a leaked secret, the person uses git-filter-repo | no |
| `show-branch`, `whatchanged`, `mergetool`, `difftool`, `gitk`, `gui`, `citool` | Views and tools for people | Person-facing; SE does not drive them | no |
| `instaweb`, `gitweb` | A web view of a repository | A local browser view of the book for the person | maybe |

### Plumbing: building blocks for code
| Command | What it does | Use for SE | Verdict |
|---|---|---|---|
| `hash-object` | The ID of content | Content keys instead of SE's own sha256 code | use |
| `read-tree`, `write-tree` (with `GIT_INDEX_FILE`) | A tree from a temporary index | The tree ID of the work tree with uncommitted changes, as a test-result key (tested) | use |
| `checkout-index --prefix` | Copy the index into a folder | A background test run tests a frozen copy, while the agent keeps editing | use |
| `commit-tree`, `mktree`, `mktag` | Make objects with no checkout | Claims and records as commits; release tags built directly | use |
| `update-ref` (`--stdin`) | Change refs, compare-and-swap, in transactions | A local lock: one background run at a time | use |
| `symbolic-ref` | Where a symbolic ref points | Which branch is the default branch | already |
| `for-each-ref`, `show-ref` | List refs with a format | The board's view: all claims and states in one call | use |
| `ls-remote` | Refs of a remote, no clone | Which SE releases exist (tested) | use |
| `rev-parse` | Resolve names and paths | `--show-toplevel` decides which repository a call belongs to (review-cr9 finding 2) | use |
| `rev-list` | List and count commits | "12 pushes to dev since the last tag" in the release report | already |
| `merge-base` | The common ancestor | The base of the impact check | already |
| `name-rev` | A readable name for a commit | Answers say "main~3" instead of a hash | maybe |
| `cherry`, `patch-id` | Is the same change already upstream? | Cleanup finds work that landed under another ID (F22) | already |
| `cat-file --batch` | Read many objects through one process | Checks over a whole tree, fast: one process instead of hundreds of `git show` | use |
| `ls-tree`, `ls-files` | Files of a tree or of the index | The owner check and the trace check over a tree | already |
| `diff-tree`, `diff-index`, `diff-files` | Machine-readable diffs | The impact check's changed files, in a stable format | already |
| `merge-file` | A three-way merge of one file | Upgrade: the old default, the new default and the person's version of a file SE wrote | use |
| `check-ignore` | Is a path ignored? | The door uses Git's rules for "machine-local" instead of SE's own list | use |
| `check-attr` | A path's attributes | Per-path marks in `.gitattributes`: owner, generated, which checks run | use |
| `check-ref-format` | Is a name a valid ref? | Branch names SE makes from item titles | use |
| `check-mailmap` | Map identities | One name per agent in the retro, whatever the commit's author line says | maybe |
| `interpret-trailers` | Read and write trailers | `SE-Push-Dev`, `SE-Chat-Setting` today. `SE-Chat`, `SE-Step` and `Traces` would come next. | already, extend |
| `stripspace` | Clean a message | Normalize commit messages an agent wrote | maybe |
| `credential` (`-cache`, `-store`) | Git's secret helpers | SE asks Git for a host's token and keeps no secret of its own | use |
| `fast-export`, `fast-import` | History as a text stream | The snapshot remote (tested); bulk import of a foreign project's history | use |
| `daemon`, `http-backend`, `update-server-info` | Serve a repository | A read-only release mirror for an offline team | maybe |
| `for-each-repo` | Run a command in each listed repository | `git maintenance` over all of the person's SE projects | maybe |
| `hook run` | Run a configured hook | Lefthook does it today | no |
| `update-index`, `index-pack`, `unpack-objects`, `pack-objects`, `prune-packed`, `verify-pack`, `show-index`, `unpack-file`, `merge-index`, `merge-one-file`, `fmt-merge-msg`, `fetch-pack`, `send-pack`, `column`, `var`, `get-tar-commit-id`, `pack-redundant`, `sh-setup`, `sh-i18n` | Git's internal parts | Other commands use them; SE has no use of its own. `update-index --skip-worktree` would hide changes from the person. | no |

### Configuration features (no command of their own)
| Feature | What it does | Use for SE | Verdict |
|---|---|---|---|
| `.gitattributes`: merge drivers | Merge a file type a custom way | `merge=union` for append-only logs. A driver `se merge-json` for findings and results, so two workers' records merge. | use |
| `.gitattributes`: diff drivers (`textconv`) | Show a file type readably | Reviews see JSON and TOML diffs as text lines | maybe |
| `.gitattributes`: filters (clean and smudge) | Change content on its way in and out | Strip machine-local values (paths, times) from generated files | maybe |
| `.gitattributes`: `export-ignore`, `linguist-generated` | Leave out of archives; mark generated files | Release zips; generated files folded away in reviews | use |
| `.git/info/exclude` | A local ignore list, not committed | SE's local files in a foreign project, where SE must not touch `.gitignore` (CR-9) | use |
| Client hooks | `pre-commit`, `commit-msg`, `pre-push`, `post-checkout`, `post-merge` | The checks through Lefthook. `post-checkout` and `post-merge` refresh SE's caches. | already, extend |
| The `reference-transaction` hook | Sees every ref change, atomically, also from hand commands | The op log records branch moves and hand pushes without a wrapper around Git | use |
| Server hooks | `pre-receive`, `update`, `post-receive` on a remote | The landing gate on a shared remote (tested) | use |
| `include.path`, `includeIf` | Config files that pull in others | One SE-owned config file in `.git/config`; the person's own config stays untouched | use |
| `core.hooksPath` | Where hooks live | Point to SE's installed hooks, if Lefthook is ever dropped | maybe |
| `trailer.<token>.*` | Trailer rules | A fixed form for SE's trailers | use |
| Signing (SSH or GPG, `gpg.ssh.allowedSignersFile`) | Sign commits and tags | The person signs release tags with an SSH key; the installer verifies them | use |
| `GIT_NAMESPACE` | Several logical repositories in one | One shared coordination remote for many projects | maybe |
| Partial and shallow clone (`--filter=blob:none`, `--depth`) | Clone less | A fast install and upgrade; cheap worker clones of big repositories | use |
| Alternates (`clone --reference`) | Share an object store | Worker clones that share objects, where a worktree does not fit | maybe |
| `core.fsmonitor`, untracked cache | A fast `status` in big trees | Keeps the door's 0.2 s budget in large repositories | use, for big repositories |
| `.mailmap` | Map author identities | One identity per agent in the retro and in `shortlog` | maybe |

### Not for SE
- Email workflow: `am`, `format-patch`, `send-email`, `imap-send`, `request-pull`, `mailinfo`, `mailsplit`. One exception, maybe: `format-patch` and `am` move a worker's commits as plain text. That works through any text channel, such as a message between cloud sessions with no shared remote.
- Bridges to other systems: `svn`, `p4`, `cvsimport`, `cvsexportcommit`, `cvsserver`, `archimport`, `quiltimport`. SE works on Git repositories only.
- `git lfs` is installed on this machine but is not part of Git: large files are not SE's concern.

## Bridges as remotes (the other machine's model, 10 Dec)
The model on the person's other machine:
- Every document is a Git vault: a repository, with one branch per document, a manifest and its files.
- Every place the document goes is a remote: HTML, Polarion, Word.
- The remote is code. It speaks Git and hides the bridge.
- A push publishes the document there. A pull brings back what happened there: comments, status, edits.

### What the outside world does
| Project | Remote | Push does | Pull brings back | Lesson |
|---|---|---|---|---|
| git-remote-mediawiki (in Git's `contrib/`) | `mediawiki::<url>` | Each commit becomes a wiki edit | Wiki edits become commits | It keeps a map of commit to wiki revision in `refs/notes/mediawiki`. Partial clones by page or category. |
| Overleaf git bridge | A project URL | Commits appear in the online editor | A pull makes a commit of the online state | A push is refused until online edits are pulled; the person merges. Only one branch is accepted. Polling hits rate limits. |
| Heroku, Dokku, piku | `git push heroku main` | Builds and deploys; the build log streams into the push | Nothing | A push can be an action, not a store; its output is the report. |
| Gerrit | `refs/for/main` | Opens a review | Review comments and votes, stored as Git data (NoteDb) | A magic ref turns a push into a request, and the answers come back as refs. |
| git-appraise (Google) | Any remote | Review requests as notes | Comments under `refs/notes/devtools/discuss`; CI results under `refs/notes/devtools/ci`; robot findings under `.../analyses` | Comments, CI and analysis results as three streams of notes. |
| b4 and lore.kernel.org | A mailing list, archived in Git (public-inbox) | `b4 send` mails a series | `b4 trailers` collects "Reviewed-by" replies and writes them into the commits | Feedback from a non-Git channel comes back as trailers, matched by patch ID. |
| git-bug bridges | GitHub, GitLab, Jira | Local issues go out | Issues and comments come in as Git objects | One local model, many outside systems. |
| git-remote-hg, git-cinnabar, git-p4, git-svn | Other version control systems | Commits become their changes | Their history becomes commits | The oldest use of remote helpers. |
| git-annex special remotes | S3, rsync, the web, any program `git-annex-remote-<name>` | File contents go there | Contents come back on demand | A small line protocol makes any storage a remote. |
| Hypothesis, W3C Web Annotation | (no Git) | | Comments on web pages, anchored by the quoted text with its prefix and suffix | Comments that survive edits: anchor by quote, find it again by fuzzy match. |
| Polarion (no bridge found) | Its own Subversion repository | | | Polarion stores projects and work items in Subversion and links commits by work item IDs in their messages. A Git bridge would map fields, not files. |

The common lessons:
- Map identities. The bridge keeps a map from commit to the other side's revision, as notes.
- Each field has one owner. Git owns the text; the other side owns status, votes and comments. A pull may change only the fields the other side owns.
- Refuse a push while the other side has news, as Overleaf does. The person pulls and merges.
- Accept that round trips lose what one side cannot hold. The manifest says which parts travel.
- Use Git's credential helpers for the other side's login. Poll gently, or let the other side call back.

### Where comments live (the person's open question)
Proposal: comments are files in the vault, on the remote's tracking branch.
- A pull from `html` updates `refs/remotes/html/<doc>`. Its tree is the document as published, plus `comments/<id>.json`.
- Each comment is a W3C Web Annotation: author, time, body and the commit it was made on. Its anchor is the quoted text with its prefix and suffix.
- A merge of the tracking branch brings new comments into the work. SE's checks see them as files, and an open comment can be a finding.
- A reply or a resolve is a commit that changes the comment file. A push sends it back.
- The other choice is notes on the commit the comment was made on, as git-appraise does. It keeps the tree clean, but notes need their own refspecs and merge rules. Files are simpler for agents and people alike.

### Where SE could use bridges
Ordered by value for SE. Each is a remote with code behind it and an in-memory fake for tests.

| # | Remote | Push | Pull | Why it helps SE |
|---|---|---|---|---|
| 1 | `html::` for the book and any SE document | Publish the chapter or document as HTML (`ch6/pages` exists) | Reviewers' comments, as annotation files | Gate reviews become comments on the real page, not separate Markdown files. Open comments become findings. |
| 2 | `person::`, the person as a remote | A branch of questions or decisions to confirm (CR-13's provisional rows today) | The answers, as commits | The build parks a question and goes on (8.4). The answer arrives by pull, whenever the person answers, and it stays in the history. |
| 3 | `polarion::`, `jira::` for a person's project | Requirements, designs, tests and trace links as work items | Approvals, status and comments | The organization's tool of record stays Polarion. SE stays Git-native, and the trace (F31) gets a viewer for free. |
| 4 | `word::` for outside reviewers | A `.docx` (pandoc) | Its comments and tracked changes, as annotation files and a branch of proposed edits | Customers and auditors review in Word. Their edits come back as a diff to accept or not. |
| 5 | `session::`, a cloud worker as a remote | A task branch: the item, its base, its brief | The worker's commits; its report as a note | Tonight's orchestration (create, message, archive) hides behind `git push` and `git fetch`. The board is `git branch -r`. |
| 6 | `os-windows::`, `os-macos::`, a test machine as a remote | A commit to test | Results as notes by tree | Pays down the test debt for Windows and macOS (a hosted runner or a VM) without the person's machine. The push answer carries the result. |
| 7 | `release::`, push to publish | A release tag | Installs and problems reported against it | One push publishes the release, the Vale package and the plugin marketplace entry. The output reports each step, as Heroku does. |
| 8 | `se::` as the process upstream of a project | (nothing) | SE's newest process model and templates | A project pulls SE's updates and merges them with its own edits (`merge-file`), as cruft and copier update projects from a template. |
| 9 | `judge::` for judged tests | A case's output | The verdict as a note | The grader can change without changing the runner: a model, or a person through `person::`. |
| 10 | `harness::`, the harness's records as a remote | (nothing) | Session records as notes | E9 reads Claude Code's JSONL and Copilot's OpenTelemetry through the same Git shape: one bridge per harness. |

Where it does not fit: outside parts with no state and no history. Running a program, reading the clock and the shell door are calls, not documents. They stay I/O modules with calls. A rule of thumb: if the outside thing has versions that people comment on or approve, it is a remote. If it answers a call, it is an I/O module.

### How it fits the design
- Each bridge is an I/O module (H2) with two faces: the real helper and the in-memory fake. One contract suite runs against both (C10's pattern).
- The bridge's state and the map of identities live in Git. The hub (NATS) only learns that a pull brought news.
- The faithful spike shows the transport. The snapshot spike shows how a bridge builds commits from the other side's state; it needs the identity map that git-remote-mediawiki keeps.

## Other hard dependencies
SE installs `git`, `vale` and `lefthook` (`se/internal/install/install.go:39`). It needs a harness (Claude Code; Copilot is paused), `sh` (for the RAID register's checks) and the OS package manager (apt or winget). It calls `git-cliff`, but never installs it.

| Dependency | What it already does that SE builds itself | Where SE would use it | Verdict |
|---|---|---|---|
| Claude Code | Plugins bundle agents, skills, hooks, commands and MCP servers. A marketplace is a Git repository with `.claude-plugin/marketplace.json`; Claude Code clones it and installs `plugin@marketplace`, pinned. | E1 writes the agent file, hooks and settings into `~/.claude` itself, and keeps hashes for them. A plugin does that, with updates through the marketplace, which is item 1's Git repository. | Do: research the plugin form of SE's harness part first |
| Claude Code | Headless runs (`claude -p`), transcripts as JSONL, settings layers, permission rules, scheduled tasks | Already used: the release suite and the retro | Keep |
| Lefthook | `remotes` loads shared hook configuration from a Git repository, pinned by `ref`, and merges it with the local one. It also runs jobs in parallel and filters by globs over staged or pushed files. | SE writes `lefthook.yml` from its own component. A remote pointing at SE's tag would keep each project's hooks current without a rewrite. | Try |
| Vale | Packages: `Packages = <name or zip URL or folder>` in `.vale.ini`, installed by `vale sync`. Vocabularies hold accept and reject word lists. | SE writes `.vale/styles/SE/` from Go (CR-13 #808). Publish it as a Vale package next to the release (a zip, or a folder in `~/.se`), and point `.vale.ini` at it. The word list becomes a vocabulary. | Do: small, and the person tunes the style as before |
| git-cliff | Reads Conventional Commits and proposes the next version | `nextVersion` calls it, and it is never installed (gate 8 warning 7) | Drop it. `git log` with the commit subjects and trailers gives the bump in a few lines of Go. That is not reinventing: SE needs only the bump, not git-cliff's changelog. |
| sh, apt, winget | A shell; installing packages | RAID checks; the installer | Keep as they are |

## Risks and rules
- Write rate: Git fits tens of writes a minute, not thousands. Batch events at the checkpoint.
- Custom refs and notes do not travel by default. Each needs a refspec, which SE writes into the repository's configuration.
- Hosts: GitHub and GitLab accept custom refs, but their web pages do not show them. A host may refuse refs outside `refs/heads` and `refs/tags`; check each host SE supports before relying on it.
- Privacy: whatever SE pushes, the remote's readers see. Transcripts and the person's chats stay local unless the person asks.
- Growth: many refs and notes slow a repository down. Delete finished claims, prune old notes, let `git maintenance` run.
- Scale: one shared index for everyone is the crates.io lesson. Keep SE's data per project, never one repository for all users.
- Design: CR-15's rule holds. Only the git I/O module touches Git, and everything above stays testable with the fake.

## Proposal
- First, if the person agrees: a spike of `person::` or `html::` as a bridge, with the identity map and comment files. Both are small, and SE has a use for each right now.
0. A spike early in the next iteration: `se` as its own remote (`git-remote-se`, the faithful form). Its use: the far side of the git module in tests, and the mock of an outside service. The hub stays NATS.
1. A change request for the next iteration, with items 1, 2, 3 and 5 of the table, plus dropping git-cliff and adopting the Vale package.
2. A spike on the Claude Code plugin form of SE's harness part before chapter 6 of the next iteration designs E1 again.
3. Measure item 4 (results by tree) against today's hash code before deciding.
4. Not doing: settings in `git config`, and Git as the in-process hub.

## Sources
- Gerrit NoteDb: https://gerrit-review.googlesource.com/Documentation/note-db.html
- git-bug: https://github.com/MichaelMure/git-bug
- Beads: https://github.com/steveyegge/beads
- Git AI: https://github.com/git-ai-project/git-ai ; Agent Note: https://github.com/wasabeef/AgentNote ; git-memento: https://con.github.io/serve/tools/ai-sessions/git-memento
- Entire checkpoints: https://docs.entire.io/guides/checkpoints/overview
- git test: https://github.com/mhagger/git-test ; Jeff King's caveat: https://lore.kernel.org/all/20170107071832.2rucap3rskzmkgq4@sigill.intra.peff.net/
- git-annex union merge: https://sources.debian.org/src/git-annex/5.20141125/doc/git-union-merge.mdwn
- crates.io sparse index: https://blog.rust-lang.org/inside-rust/2023/01/30/cargo-sparse-protocol/ ; RFC 2789: https://rust-lang.github.io/rfcs/2789-sparse-index.html
- Package managers and Git as a database: https://nesbitt.io/2025/12/24/package-managers-keep-using-git-as-a-database.html
- Cursor, Git at any scale: https://cursor.com/blog/git-at-any-scale
- git update-ref: https://git-scm.com/docs/git-update-ref ; githooks: https://git-scm.com/docs/githooks
- Claude Code plugin marketplaces: https://code.claude.com/docs/en/plugin-marketplaces
- Remote helpers: https://git-scm.com/docs/gitremote-helpers ; go-git: https://github.com/go-git/go-git
- git-remote-mediawiki: https://github.com/moy/Git-Mediawiki/wiki/User-manual
- Overleaf Git integration: https://www.overleaf.com/learn/how-to/Git_integration
- Heroku deploy with Git: https://devcenter.heroku.com/articles/git ; piku: https://github.com/piku/piku
- b4 trailers: https://b4.docs.kernel.org/en/latest/contributor/trailers.html
- git-appraise: https://github.com/google/git-appraise
- git-annex external special remotes: https://git-annex.branchable.com/design/external_special_remote_protocol
- Polarion and Git: https://blogs.sw.siemens.com/polarion/get-going-with-git/
- Hypothesis fuzzy anchoring: https://web.hypothes.is/blog/fuzzy-anchoring/
- Lefthook remotes: https://lefthook.dev/configuration/remotes/
- Vale packages: https://vale.sh/docs/topics/packages
