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
- Git is the wrong tool for the in-process hub of CR-15. A claim round trip costs about 26 ms against a local remote; a Go call costs nanoseconds. Git fits the traffic between processes, sessions and machines: low write rates, where history and offline work matter.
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
| 4 | Test-result cache (E7: `.se/results/`, sha256 of the input files, "passed on the same inputs", the release suite reuses results, F15) | SE hashes the files itself, and the cache is local | The key is the tree ID of the inputs plus the tool versions (Jeff King's caveat). Results are notes under `refs/notes/se-results`, keyed by that tree. | Git computes the hashes. Results survive a rebase. A push shares them, so the release suite reuses a worker's runs from another machine. | Notes need their refspec. The key must name the tool versions, or a stale pass is reused. | Try: measure against today's hash code first |
| 5 | Release and push records (`.se/releases/<v>.toml`; the push records under `.se` that made F15.v, F15.vb, F40.vd and F26.vc list `.se` as changed, CR-13 #804 and #821) | Files written into the work tree, then committed | The release report is the annotated tag's message. A push record is a note on the merge commit, or a trailer (as `SE-Push-Dev` already is). | No dirty tree and no `unchanged` exceptions in the cases. The record sits on the object it describes. | `se retro` and the release read notes and tags, not files: C41's table of stored formats changes. | Do, with a change request against C41 and C32 |
| 6 | The agent-session record: step costs and the chat per commit (E9), the retro reading transcripts, which chat made which change | Transcripts are read from the harness folder; the op log is local | A note per commit with the chat ID, model, tokens and cost, linked by a trailer, as Git AI and Entire do. Transcripts stay out unless the person asks for them. | The retro works from the repository alone, on any machine. It is a known pattern. | Privacy: notes are pushed with the repository. Keep transcripts out by default; that is the person's choice. | Try |
| 7 | Test fakes for outside parts (CR-3: a write to a remote is tested against a local bare repository) | A releases fake, a harness fake, and others | Everything shared (releases, claims, results, records) goes through the git module. A local bare repository is its far side in every test, as in C7. | Fewer fakes. The real Git runs in the work tests, cheaply. | None beyond the above | Follows from 1 to 6 |
| 8 | Machine-local logs (`.se/op.log`, `step.log`, `findings.json`, `bench/`, `load-ledger`) | Local, ignored by Git, read by the retro on the same machine | If the retro must cover several machines: a `se-log` branch of append-only files, merged by union (git-annex). | A shared retro | A write per event is too many commits; batch them at the checkpoint. | Not now; only when a retro needs more than one machine |
| 9 | Settings layers (default, `se.toml`, chat) | SE's own reader of three layers | `git config` layers with `--show-origin` | Little: `se.toml` is TOML and a contract, and the chat layer is not a Git scope | A second settings format | No |
| 10 | The hub of CR-15: messages between modules in one process | Designed in CR-15 | Refs or notes as a bus | None: about 26 ms a message, and Git has no push notification | Latency, and polling | No. Only messages between sessions (the cloud workers' reports, the integrator's orders) could use a mailbox ref, if `send_message` is not there. |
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
1. The hub of CR-15 gets a door to the outside. Inside the process, modules call each other through the hub as designed. Outside, workers in other sessions or worktrees, the person and the agent reach SE through `se::` with `git push` and `git fetch`. Every agent already knows those commands.
   - A fetch reads a view: findings, the step state, the next step, computed when it is read.
   - A push is a request. SE answers each ref with ok or with its cause and remedy, the form C43 already uses.
2. Tests get a real far side with no files. A Go test runs the in-memory store in its own process and points the real `git` at it. The contract suite of the git module (C37) runs against it unchanged.
3. Any outside service can be mocked this way, as the person did for a database. The real adapter maps refs to the service, and the test adapter keeps them in memory. One contract suite runs against both, as C10 has I/O modules do.
4. Persistence becomes a choice: in memory, written out as a bundle at the end, or forwarded to a real remote.

Limits:
- A helper must be on `PATH`. The installer would link `git-remote-se` to the `se` binary, the way the spike picks its role by its name.
- Across machines, the helper needs a network transport (SSH or HTTP) instead of a local socket. go-git has the pieces; this is not tested here.
- The shell door's git block list must let the agent push to `se::`, and Claude Code's permission rules must allow it.
- Two of the tests needed a workaround (push negotiation off, HEAD set to main in the hub). Both are small, but they show that Git's client has corners a home-made remote must meet.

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
0. A spike early in the next iteration: `se` as its own remote (`git-remote-se`, the faithful form). It carries the claims of item 3 and one computed view, the findings. CR-15's outside door is decided after it.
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
- Lefthook remotes: https://lefthook.dev/configuration/remotes/
- Vale packages: https://vale.sh/docs/topics/packages
