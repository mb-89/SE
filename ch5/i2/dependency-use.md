---
title: How SE uses its big dependencies, and how to use them fully
estimate_min: 75
chapter: 7, iteration 2
kind: review (analysis and proposal; no production code changed)
---
# How SE uses its big dependencies

Outcome: the person can decide two things, card by card:

- which hand-rolled parts of SE give way to NATS, CUE, Git and GitHub as those tools are meant to be used;
- which dependencies SE drops.

## For the person

1. **NATS is 70 % of the binary and two files use it.** The NATS server adds about 12.8 MB of the 18.3 MB stripped
   `se` (measured on this branch; SP1). Only `se/internal/hub/daemon.go` and `se/internal/hub/real.go` import it,
   and they use core publish, subscribe and request/reply. JetStream, the key-value store, the micro service
   framework, WebSocket and the monitoring calls are already compiled in and unused. Proposal: turn on JetStream
   in the hub (about 1.1 ms more start, SP1) and use it as below. Risk: a store folder on disk per machine.
2. **Values in a NATS key-value bucket, not in the writer's memory.** Today a value lives in a map in the writer's
   process, which answers each read with a request on `<subject>.read`. When the writer is gone the hub falls back
   to the contract default (`hub/route.go`, `Write`, `Read`, `fallback`). DEC-U41 then adds "save values on idle
   stop and load them at start". DEC-U46 adds "the process model per workspace" and "a sidecar per module and
   workspace in the hub's memory". One KV bucket per workspace does all four: a value outlives its writer, a read
   is a get, and `Watch` is a KV watch. A module's state set is a key range. Goes away: the held map, the `.read`
   responders, the save and load on idle stop, and the planned hand-made state sets. Risk: low; KV is NATS's own
   "last value" store with history and compare-and-set.
3. **The Log, notes, findings and the index store move onto JetStream.** The Log writes one text file per session
   (`log/append.go`, `log/read.go`, `io/logfile`, about 630 lines) and is DEC-10d's "hub log" by name. A stream
   per workspace gives append, read back by session, limits and replay. Local notes (`log/notes.go`), findings
   (`checks/findings.go`, `.se/findings.json`) and the saved warm index (`items/index.go`, Store) become KV
   buckets. The editor's language server (CK6.1) and the status bar (AB5) watch them instead of polling.
   Goes away: `io/logfile`, the file half of `io/statedir`, own file formats and their parsers. Risk: medium;
   people read log files with a text editor today, so `se log` must stay the reader. Settings and branch claims
   stay in Git: DEC-7a and DEC-9c rejected the hub KV for state that a second machine must see.
4. **Modules as NATS micro services, liveness from the server.** DEC-U46 already names NATS micro; no card says
   so and the code hand-rolls it (`route.go` `answering` map refuses a second responder only inside one process).
   Micro gives the start handshake (version in metadata), discovery (`$SRV.PING`, `$SRV.INFO`), per-endpoint
   counts and processing time (which DEC-U44 wanted to measure by hand), and queue groups. Claims that "die with
   their claimer" (DEC-U46) come from the server's own disconnect events (`$SYS.ACCOUNT.*.DISCONNECT`) plus a KV
   key per claim, not from a hand-made lease. Risk: low.
5. **Pages talk to the hub over NATS WebSocket.** DEC-U54 says every page is served first; DEC-U55 says a comment
   on a served page reaches the server at once and an agent is told. No HTTP server exists yet. The embedded
   server can open a loopback WebSocket port. The page then reads values, watches them and calls requests
   with the same contracts as every other client. Goes away: a planned own HTTP data API and push channel
   (PG1.2 `pages/data/`). A small static file server stays for the page itself. Risk: medium; the workspace token
   reaches the browser (loopback only), and the page carries the NATS JavaScript client (about 50 KB).
6. **CUE is planned but not in `go.mod`, and its rules are copied into Go by hand.** `contracts63.py` runs the
   `cue` command to write `hub/contracts/contracts.json`; `msg/types.go` and `msg/check.go` (about 450 lines)
   restate each CUE type and rule in Go, kept equal by a test. `msg/wiring.go` (357 lines) and
   `registry/manifest.go` (461 lines) check YAML with hand-written strict rules. Proposal: take
   `cuelang.org/go` v0.15.4 (SP2: +8.9 MB stripped). Let the hub and the modules check messages, wiring,
   manifests, `se.yaml` and front matter against CUE definitions. Generate the Go types with
   `cue exp gengotypes`. Goes away: `msg/check.go`, the hand-written types, the strict-reading code of the
   wiring and manifest loaders, and the JSON export step. Risk: medium; compile of `contracts.cue` is 58 ms, so
   it runs in the long-lived hub and modules, never in the 50 ms hook process.
7. **Template inheritance: CUE narrows, it does not replace.** The person blessed PS2.1 with "a child can widen
   or replace a parent field, like normal inheritance". CUE cannot do that (SP2, correction 3). CUE's intended
   way: a parent leaves out, or gives only a default for (`*"open" | string`), any field a child may change; a
   child embeds the parent. Where a real replace is needed, SE resolves the chain itself before CUE sees it.
   The child names its parent, and SE copies the parent's fields and lets the child's fields win. Then CUE closes
   and checks the result. Proposal: both, with the narrowing form as the default and a marked override as the
   exception. Risk: medium; the person should confirm the rule.
8. **Drop what does not pull its weight.** jj (planned for undo only, SP3 not run) does what Git's reflog already
   does for a commit, a merge and a checkout. Drop SP3 and build UN1 on the reflog. `BurntSushi/toml` serves three
   old readers (`state/setting.go`, `learn/retro.go`, `checks/blocklist.go`) that DEC-U13 and PS2.5 retire: drop
   it with ST1.5. `gopkg.in/yaml.v3` goes once CUE reads the YAML. CUE brings its own copy, `go.yaml.in/yaml/v3`.
   Keep only that one where a comment-keeping edit of `se.yaml` needs a node API. Git, GitHub, Vale, git-cliff
   and obs-html are used as intended.

## How big each dependency is

Measured on this branch: `go build ./cmd/se` gives 26.4 MB, 18.3 MB stripped. Cold build 22 s on 4 cores.

| Dependency | Kind | Size | Where used today | Use |
|---|---|---|---|---|
| `nats-io/nats-server/v2` v2.11.9 | Go, direct | about 12.8 MB stripped (SP1); about 9 of the 14 indirect modules come with it | `hub/daemon.go` | embedded server, accounts per workspace by `CustomClientAuthentication` |
| `nats-io/nats.go` v1.45.0 | Go, direct | small | `hub/daemon.go`, `hub/real.go` | `Connect`, `Publish`, `Subscribe`, `Request`, `Respond`, `Flush` |
| `cuelang.org/go` v0.15.4 | Go, planned (PS1, PS2) | +8.9 MB stripped, +10 indirect modules, +1.8 ms start (SP2) | none in Go; `cue` command in `ch6/i2/contracts63.py` | contracts exported to `hub/contracts/contracts.json` |
| `gopkg.in/yaml.v3` | Go, direct | small | 10 files: `registry/manifest.go`, `msg/wiring.go`, `msg/kit/load.go`, `settings/resolve.go`, `items/index.go`, `items/item.go`, `checks/designinput`, `pages/frame`, `registry/oldtools.go`, `tests/cases/casegen` | front matter, manifests, wiring, `se.yaml` |
| `BurntSushi/toml` | Go, direct | small | `state/setting.go`, `learn/retro.go`, `checks/blocklist.go`, `state/model.toml` | old settings, retro rules, block list |
| `fsnotify` | Go, used directly but marked indirect | small | `io/watch/watch.go` | file watcher (IT1.2); `go mod tidy` should mark it direct |
| Git | program | system package | `io/git/real.go`, `io/git/kept.go` (kept `cat-file --batch-command`) | all version control (DEC-U18) |
| GitHub REST | web API | none in `se` | cockpit page, `gh api` (planned VC3 in `se/internal/io/github/`) | issues as the plan, labels, comments, ETag polling, blocked-by links (SP4) |
| obs-document, obs-html | own programs | separate install | `pages/frame/frame.go` via `io/programs` | page frame and style |
| Vale | program | separate install | `io/programs/run.go` run list | prose checks (DEC-8c) |
| git-cliff | program | separate install | `io/programs/run.go` run list | release notes (DEC-9f) |
| jj | program, planned | separate install | `io/programs/run.go` run list only | undo (DEC-4d) |
| valgrind (Cachegrind) | dev tool | Linux only | `testkit/cost/cost.go` | instruction counts (DEC-U38) |
| Claude Code plugin and hooks | harness | none | `cmd/se-hook`, `io/harness`, `mcp/server.go` (own JSON-RPC, no SDK) | hooks, typed commands, MCP tools |
| wazero | Go, spikes only | none in `se` | `ch5/i2/spikes/wasm*`, `nonblock`, `index-proc` | replaced by DEC-U46; nothing to drop |

## NATS

The hub uses a small part of what it ships. The table lists each feature with what SE does by hand today or plans
to do by hand.

| Feature | Used | Planned | Proposal | Packages affected | Effort |
|---|---|---|---|---|---|
| Core publish and subscribe | yes: `route.go` `Write` publishes, `Watch` subscribes | | keep | | none |
| Request and reply | yes: `Call`, `Answer`, value reads on `<subject>.read`, `hub.register` | | keep for requests; value reads move to KV | HUB1.2 | small |
| Headers | no; `type`, `v`, refusals ride in the body | `Nats-Request-Info` for the asking workspace (hub-options bench2) | carry `type` and `v` and the refusal as headers, as SP1's probe did; read the asker from `Nats-Request-Info`, which the server writes and a client cannot forge | MSG1, HUB1.6 | small |
| Queue groups | no | implied by "one process per module version, shared" (DEC-U46) | through micro (below) | HUB1.6 | none extra |
| Accounts, exports and imports | yes: one account per workspace, admin account | module accounts that export `se.<module>.>`, workspaces import with `share: true` (hub-options bench2) | build as measured; keep `CustomClientAuthentication` (the embedded server's own hook) | HUB1.4 | as planned |
| Config reload | no | swap of a module version (DEC-U46, bench2: two reloads, about 1 ms each) | as planned | HUB1.4 | as planned |
| JetStream, streams | no (SP1: "later") | none | turn on in the hub (`JetStream: true`, store in the runtime or state folder). One stream per workspace for the Log: `log.<workspace>.<session>`, read back by subject filter, limits by age and size. Replaces `log/append.go`, `log/read.go`, `io/logfile/logfile.go`. The step log and the op log (`learn/steplog.go`, `learn/oplog.go`) become subjects of the same stream | LOG1.1, LOG1.2, LN, HUB1.1 | medium |
| JetStream, key-value | no | DEC-U41 "save values on idle stop"; DEC-U46 state sets, sidecars, the process model `pm.<workspace>` answered "from memory" | one bucket per workspace for values (`Write` puts, `Read` gets, `Watch` watches; the contract default is written once when the bucket is made, so `fallback` goes). One bucket per workspace for module state sets (keys `<module>.<key>`). Buckets for local notes, findings and the index snapshot | HUB1.2, HUB1.4, LOG1.3, IT1.1, CK1, CL1 | medium |
| KV compare-and-set and per-key TTL | no | DEC-U46 claims ("free at zero claims, die with their claimer"); "a second copy must never start" | a claim is a KV key made with `Create` (fails if it exists). The hub deletes the keys of a connection when the server reports its disconnect. Module "one copy" lock: `Create` of `module.<name>.<version>`, freed on disconnect. The hub itself keeps its OS lock, since no server runs before it | HUB1.7, HUB1.4 | small |
| Object store | no | none | no fit found. Snapshots and review copies are files for people (DEC-U55); module binaries come from the remotes (DEC-U47). Do not use | | none |
| Micro service framework (`nats.go/micro`) | no | named in DEC-U46, no card | every module is a micro service. It has name, version and protocol version in metadata (the start handshake). It has endpoints per request name, a queue group, `$SRV.PING` and `$SRV.INFO` for discovery, and `$SRV.STATS` for counts, errors and processing time. Replaces the `answering` map in `route.go`, the planned own handshake and the per-request timing of DEC-U44 | HUB1.6 (new), HUB1.4, EX1 (help can list services) | medium |
| System events (`$SYS`) | no | none | connect and disconnect events drive claims, module crash detection and restart limits (DEC-U46), and the idle check in `daemon.go` (now a ticker over `NumClients`) | HUB1.7 | small |
| Monitoring (`Varz`, `Connz`, `Accountz`, `Jsz`, in process, no HTTP port) | no | none | the status bar (AB5) and the machinery check (CK1.4) read connections, modules, slow consumers and store use from the server object; no own counters | AB5, CK1.4 | small |
| WebSocket listener | no | pages are served first (DEC-U54), comments reach the server at once (DEC-U55) | open a loopback WebSocket port; pages use the NATS JavaScript client with the workspace token, under the same contracts as every other client. No own HTTP data API, no own push channel | PG1.2, PG3.1, CP1 later | medium |
| Client reconnect with a custom dialer | no: `NoReconnect`, and `route.go` `lost` tells the caller to run again | | `nats.SetCustomDialer` that reads `hub.json` on each dial, so a long-lived client follows a restarted hub to its new port by itself. Hooks keep `NoReconnect` | HUB1.1 | small |
| In-process server with no port (`DontListen`, `InProcessServer`) | `InProcessServer` for the hub's own connection | | tests run a real in-process server (SP1: 1.2 to 1.6 ms start) instead of `hub/fake.go` and `hub/fakehub/fakehub.go` (about 660 lines). The contract kit then meets real NATS semantics (no responders, max payload, account isolation) | HUB1.8 (new), MSG1.2 | medium |
| Leaf nodes, clustering, gateways | no | none | no: GitHub is the only shared state between machines (DEC-U43) and a cloud session cannot be reached | | none |
| Auth callout, JWT, nkeys | no (compiled in as indirect deps) | none | no: per-workspace tokens against mistakes are enough (SP1 threat model) | | none |

What stays SE's own, on purpose:

- the standing file `hub.json` (a client must find the hub before NATS can help);
- the start claim `hub.starting`;
- the hub's OS lock;
- the token book `workspaces.json` (it is read before the first client is checked; moving it into KV gains little).

## CUE

CUE today is a design-time tool behind a Python script. SE's Go code restates its rules by hand.

| Feature | Used | Planned | Proposal | Packages affected | Effort |
|---|---|---|---|---|---|
| Schemas and validation | `cue export` in `contracts63.py`; Go restates the rules in `msg/check.go` and `msg/types.go`, kept equal by `TestFieldsMatchContracts` | PS2.2 items against templates | embed `contracts.cue` (`go:embed`) and compile it once in the hub and in each module. Check every message that crosses the hub against its definition with SP2's field walk (all errors, each with field and line). Delete `msg/check.go`. Hooks do not compile CUE: their messages are checked by the hub on arrival | MSG1.4 (new), HUB1.2 | medium |
| Go types from CUE (`cue exp gengotypes`, CUE v0.12 and later) | no; types are hand-written | none | generate `msg/types.go` from `contracts.cue` with `go generate`; the field test goes. The command is marked experimental: pin it with the library version | MSG1.4 | small |
| Defaults | `contracts.json` carries a default per value; `route.go` `fallback` decodes it by hand | settings defaults per manifest | defaults are CUE defaults (`*x \| T`); the value bucket is seeded from them; `se.yaml` defaults come from the same definitions | HUB1.2, ST1.1 | small |
| Unification for wiring and manifests | no: `msg/wiring.go` and `registry/manifest.go` read YAML strictly by hand | MF1.1 "manifest schema and loader" | `#Manifest` and `#Wiring` definitions in CUE; a wiring entry unifies with the name it binds. So a type mismatch or an unknown name is a CUE error at the line. The files stay YAML (DEC-6a); CUE reads YAML. The Go loaders keep only the binding | MF1.1, MSG1.3 | medium |
| Config merge (`se.yaml` layers) | `settings/resolve.go` walks layers by hand (session over project over default) | ST1.1 to ST1.4 | CUE checks each layer and fills defaults. CUE does not do "later layer wins"; two concrete values conflict. So SE keeps the precedence walk and the source of each value (CUE does not record where a value came from; DEC-6b, SP2). The type checks and the default table in `resolve.go` go | ST1.1 | small |
| Templates and derivation | none built | PS2.1 to PS2.6, blessed with "a child can widen or replace a parent field" | CUE derives by embedding and only narrows (SP2). CUE's way to allow change: the parent gives a default or leaves the field out. For a true replace, SE resolves the chain first: the child names its parent with an `@extends()` attribute. SE builds the child from the parent's fields with the child's fields winning (about 100 lines over `cue.Value`). Then CUE closes and checks it. Propose the narrowing form as the rule and `@override` on a field as the marked exception | PS2.1 | medium |
| Nested and parameterised steps | none built | PS1.1, PS1.2 | as SP2: steps close their parameters, tags as a set, two hashes per use | PS1 | as planned |
| Computed fields and derivations | none | IT2.3 computes derivations from named values, refuses flow, caches with inputs | write a derivation as a CUE expression over named values; CUE computes it and refuses a cycle. SE keeps the cache key (the input hashes) and the flow rule | IT2.3 | medium |
| Policy data | block list in TOML (`checks/blocklist.go`), guard rules in Go (`checks/guard.go`) | PS3 guards as settings | the block list becomes CUE data with a schema, checked at load. The shell parsing in `guard.go` stays Go: CUE is not a parser | PS3.1, PS3.2 | small |
| JSON Schema export | none | MCP tool inputs (RG1.3), forms (PG2.1) | SE's own walker from SP2 (about 110 lines); CUE's `jsonschema.Generate` is wrong for derived templates and drops descriptions (SP2). Re-test at each CUE upgrade and drop the walker once CUE's export is right | RG1.3, PG2.1 | as planned |
| JSON Schema import | no | none | no need found | | none |
| OpenAPI | no | none | no: `openapi.Generate` refuses `!=""` (SP2), and SE has no HTTP API | | none |
| `cue` command and `cue cmd` | `cue export` in `contracts63.py` | none | the export to `contracts.json` goes (the hub reads the CUE source). `contracts63.py` keeps its story checks, or they move into a Go test. No `cue cmd` workflows: SE's tools are Go | MSG1.4 | small |
| CUE modules and registry | no | none | no: one number for all templates is too coarse (SP2); template versions are content hashes | | none |
| Attributes (`@link()`) | no | PS2 (quack5's `x-link`) | as planned | PS2.2 | as planned |
| Markdown bodies | no | PS2 body checks | CUE has no form for a document body; port quack5's body checker beside CUE (SP2) | PS2.2 | as planned |

Where CUE costs too much: compiling `contracts.cue` takes 58 ms and package start adds 1.8 ms (SP2). The hook
process has a 50 ms budget, so it must not compile CUE. With item 4 (modules as long-lived micro services) this
is natural: CUE lives in the hub and the modules, which compile once.

## Git

Git is used as intended:

- commits with trailers for checkpoints (DEC-4b);
- one kept `cat-file --batch-command` process for reads and a process per other call (SP10, `io/git/kept.go`,
  `io/git/real.go`);
- tags, merges and fast-forward;
- a tracked pre-push hook (DEC-7e);
- worktrees for workers (WE1).

Remotes are the person's special case and are left as they are.

| Feature | Used | Planned | Proposal | Packages affected | Effort |
|---|---|---|---|---|---|
| Commits, trailers, tags, merge | yes | VC2 | keep | | none |
| Kept object reader (`cat-file --batch-command`) | yes | | keep | | none |
| Worktrees | no | WE1.1 | as planned | WE1 | as planned |
| Reflog (`HEAD@{n}`, `ORIG_HEAD`) | no | undo through jj (DEC-4d, SP3, UN1) | undo of a commit, a merge and a checkout is a reset to the reflog entry before it, local only, with no second tool. Drop jj | SP3 (drop), UN1 | small |
| Notes (`refs/notes/*`) | no | none | no: checkpoint data already rides in trailers; notes are not pushed by default and would add a second home | | none |
| Refs as storage | no | none | no: machine state goes to NATS KV (above); project state is files | | none |
| `git log --format` with trailers for release notes | no | git-cliff (DEC-9f) | keep git-cliff: it is the intended tool and costs one program in the run list | | none |

## GitHub

Used enough, and as intended:

- issues as the plan;
- labels for states;
- comments for answers;
- ETag polling with the head probe;
- blocked-by issue dependencies read from `issue_dependencies_summary` (SP4).

| Feature | Used | Planned | Proposal | Packages affected | Effort |
|---|---|---|---|---|---|
| Issues, labels, comments, ETags | yes (cockpit, `gh api`) | VC3.1, WQ2 | keep | | none |
| Issue dependencies (blocked by) | probed in SP4 | WQ2.1 reads links | make the card's `in:` list the blocked-by links; "ready" then needs no read of its own (SP4) | WQ2.1 | as planned |
| Sub-issues | no | none | a group of `packages.yaml` (for example HUB1) as a parent issue with its packages as sub-issues. The cockpit gets the grouping and a progress count from GitHub | WQ2.1, IS1 | small |
| Projects, issue types | no | none | no: the cockpit is the view (DEC-U43) | | none |
| Actions | no | none | no: checks run before push on the worker's machine (DEC-7e); a second run on GitHub would be a second gate | | none |
| Releases and Pages | no | VC3.2, CK5.6 | as planned | | as planned |

## Other dependencies

| Dependency | Pulls its weight? | Proposal | Packages affected | Effort |
|---|---|---|---|---|
| `gopkg.in/yaml.v3` | yes today; double once CUE comes, which brings `go.yaml.in/yaml/v3` | read YAML through CUE's `encoding/yaml` (it keeps line positions, which SP2 used for findings); where SE must edit `se.yaml` and keep its comments, use `go.yaml.in/yaml/v3` directly. Drop `gopkg.in/yaml.v3` | MSG1.4, MF1.1, ST1.1, IT1.3, DI1 | small |
| `BurntSushi/toml` | no: three readers of old formats | port `state/model.toml`, the block list and the retro rules to YAML or CUE with ST1.5 and PS2.5; drop the module (DEC-U52) | ST1.5, PS2.5, PS3.1, LN2 | small |
| jj | no: not built, one use, a second version control program on every machine | drop; UN1 on Git's reflog | SP3, UN1, PR1 run list | small |
| fsnotify | yes | keep; mark it direct in `go.mod` | IT1.2 | none |
| Vale | yes, with an install risk on Windows (DEC-8c) | keep | | none |
| git-cliff | yes, small | keep | | none |
| obs-html, obs-document | yes; they are SE's page tools | keep | | none |
| valgrind | yes, as a dev tool on Linux | keep; it never ships | | none |
| Claude Code hooks and plugin | yes, as intended | keep | | none |
| MCP server (own JSON-RPC, `mcp/server.go`, 363 lines) | yes | keep own: the official Go SDK would add a dependency to save a few hundred lines | | none |
| Python scripts (`contracts63.py`, `cut64.py`, ...) | design-time only, not SE's runtime | the CUE export step of `contracts63.py` goes with MSG1.4; the rest stays as design tooling | MSG1.4 | none |

## Proposed changes to `ch6/i2/packages.yaml`

A proposal only. Nothing is applied.

New packages:

- **HUB1.5 Values in KV.** Turn on JetStream in the hub. One KV bucket per workspace holds every value; the bucket
  is seeded with the contract defaults; `Read` gets, `Watch` watches. Remove the held map, the `.read`
  responders and `fallback` in `route.go`. Test: a value outlives its writer; a read without a writer gives the
  default; a watch sees each write once.
- **HUB1.6 Modules as micro services.** Each module registers with `nats.go/micro`: name, version and protocol
  version in metadata; one endpoint per request name in a queue group. The hub reads `$SRV.INFO` for the start
  handshake and `$SRV.STATS` for time per request. Remove the `answering` map. Test: a second responder of one
  name in another process is refused; stats show each request.
- **HUB1.7 Claims and liveness from the server.** Claims are KV keys made with `Create`; the hub drops a
  connection's claims on its disconnect event. A module's one-copy lock is a KV key. Test: a killed claimer frees
  its claim; a second module copy is refused.
- **HUB1.8 Real NATS in tests.** Replace `hub/fake.go` and `hub/fakehub/` with an in-process server
  (`DontListen`). Test: the contract kit and the route tests pass on the real server within the cost budget.
- **MSG1.4 Contracts checked by CUE.** Take `cuelang.org/go` v0.15.4. The hub and the modules compile the embedded
  `contracts.cue` once and check each message with the field walk; `msg/types.go` is generated with
  `cue exp gengotypes`. Remove `msg/check.go`, the field test and the `contracts.json` export. Test: every seeded
  bad message gives the same refusal as today; a hook process does not load CUE.
- **DEP1 Dependency hygiene.** Drop `BurntSushi/toml` and `gopkg.in/yaml.v3`, mark `fsnotify` direct, remove `jj`
  from the run list. In: ST1.5, MSG1.4. Test: `go mod tidy` leaves no change; no file imports the dropped modules.

Changed packages:

- **SP1 answer 3** ("JetStream: later") is closed by HUB1.5: JetStream now.
- **HUB1.1** adds the custom dialer that follows the hub to its new port.
- **HUB1.4** follows DEC-U46 (its card still says "on first use"), and builds on HUB1.5 to HUB1.7. State sets are KV
  key ranges, not hub memory; no save and load on idle stop.
- **MSG1.3** (wiring) and **MF1.1** (manifests): the schema is a CUE definition; the loader keeps only the binding.
- **LOG1.1 and LOG1.2**: a JetStream stream per workspace, subject per session; `se log` reads it. **LOG1.3**:
  local notes in a KV bucket.
- **IT1.1**: the saved index is a KV bucket (one key per item), not one JSON file; other modules watch it.
- **CK1.1 to CK1.3**: findings in a KV bucket; **CK6.1** and **AB5** watch it.
- **CL1**: `clock/minute` is a KV key like any value (no special writer state).
- **ST1.1**: types and defaults from CUE; SE keeps precedence and source.
- **PS2.1**: state the rule: narrowing by embedding is the default; a field marked `@override` replaces the parent's,
  resolved by SE before CUE checks. The person confirms this reading of "widen or replace".
- **PS3.1**: the block list is CUE data, not TOML.
- **IT2.3**: derivations are CUE expressions over named values.
- **PG1.2**: "Ask SE's server first" becomes "talk to the hub over its loopback WebSocket"; no own data API.
- **AB5, CK1.4**: read the server's monitoring calls in process.
- **WQ2.1**: groups as parent issues with sub-issues; `in:` as blocked-by links.
- **UN1**: undo through Git's reflog; `in:` loses SP3.

Dropped packages:

- **SP3** jj spike: not needed once UN1 uses the reflog.

## Sources read

`se/go.mod`; `se/internal/hub/daemon.go`, `real.go`, `route.go`, `start.go`; `se/internal/msg/`; `se/internal/log/`;
`se/internal/items/index.go`, `watch.go`; `se/internal/checks/findings.go`; `se/internal/settings/resolve.go`;
`se/internal/registry/manifest.go`; `se/internal/io/` (git, watch, statedir, clock, programs);
`ch5/i2/records.md` (DEC-6a, DEC-7a, DEC-8a, DEC-9c, DEC-4d, DEC-U41 to DEC-U56); `ch5/i2/hub-pugh.md`;
`ch5/i2/spikes/nats/README.md` (SP1), `cue/note.md` (SP2), `hub-options/README.md`, `git-in-process/README.md`
(SP10), `github-issues/README.md` (SP4); `ch6/i2/packages.yaml`. Binary sizes from a build of `se/cmd/se` on this
branch.
