# Spike B: the outside door, NATS or not

Question: do we need NATS now, or can one door module with a simpler transport serve the outside processes?

## Bottom line

- **NATS is not needed now.** Each outside client of the hub needs request and answer. Only live pages and two planned
  processes need events, and a plain socket or HTTP stream carries them.
- **NATS is the largest part of `se`.** It adds 12.8 MB of 18.3 MB (stripped, Linux). Without NATS, `se` is 5.5 MB.
  `se-hook` goes from 7.7 MB to 3.3 MB.
- **Every door is fast enough.** A short-lived client like `se-hook` gets its first answer in 0.4 to 1.1 ms. The
  hook budget is 50 ms. Speed does not decide this question.
- **A browser cannot use the NATS door.** Live pages need an HTTP door in any case. With NATS, the hub would have
  two doors to the outside.
- **The numbers favour a unix socket door for processes, plus a small HTTP door for pages.** This is option B
  below. It is not a decision.

## What was measured, and how to run it

- Code: this folder, a Go module of its own (`door`). It can be thrown away. Run `./run.sh`. It builds stripped
  binaries into `bin/` and writes `results/sizes.txt` and `results/bench.txt`.
- `cmd/server` is the hub stand-in. It opens one door, writes a standing file `door.json`, and answers each envelope.
  For each request it decodes the JSON body and encodes it again, as the strict decode of HUB1.2 does.
- The three doors:
  - **nats**: the embedded NATS server and `nats.go`, the same versions as `se` (v2.11.9, v1.45.0). Token auth.
  - **unix**: a unix socket in the runtime folder. Each frame is a 4-byte length and one JSON envelope (`wire/`).
    A reader goroutine in the client matches answers to asks by id and passes events to the subscriber.
  - **http**: localhost TCP on a random port. One `POST /call/<name>` per ask on a kept-alive connection.
    Subscriptions are a server-sent event stream (`GET /sub/<name>`), the form a browser page reads.
- Each client is its own binary (`cmd/client-*`) and carries only its own transport. This gives a fair size and
  start time for a short-lived process.
- `cmd/bench` measures, per door:
  - server ready: from `exec` of the server to the standing file;
  - long-lived client: 10,000 round trips of a 2 KB body, three times per run; 2,000 round trips of 64 KB;
  - short-lived client, as `se-hook`: 300 processes one after the other. Each reads the standing file, connects,
    asks once (2 KB), and ends;
  - events: one subscriber, 2,000 events from the server, one each 200 µs. The latency is from the send stamp to
    the receipt;
  - server memory (RSS) after the runs.
- The cost of NATS in `se`: a copy of `se` in a scratch folder, with `daemon.go` and the NATS part of `real.go`
  replaced by stubs. Both builds stripped, for Linux and Windows. The copy is not in the repository.
- Machine: a managed Linux cloud container, 4 vCPU. **This is not the reference machine.** Windows numbers are not
  measured. Only Windows sizes are measured, by a cross build.
- Three full runs: `results/bench.txt`, `bench-run2.txt`, `bench-run3.txt`. The table gives the range over the runs.

## Numbers

Round trips and events, on this machine (range of three runs):

| Measure | nats | unix | http |
|---|---|---|---|
| Server ready (exec to standing file) | 7.0 to 8.4 ms | 4.3 to 4.7 ms | 4.0 to 6.0 ms |
| 2 KB round trip, long-lived client, p50 | 171 to 188 µs | 111 to 119 µs | 136 to 170 µs |
| 2 KB round trip, long-lived client, p99 | 328 to 417 µs | 206 to 253 µs | 292 to 397 µs |
| 64 KB round trip, p50 (see note 1) | 1.26 to 1.37 ms | 1.34 to 1.36 ms | 0.63 to 0.73 ms |
| Short-lived: start of process to connected, p50 | 0.62 to 0.77 ms | 0.17 to 0.21 ms | 0.07 to 0.09 ms (note 2) |
| Short-lived: start of process to first answer, p50 | 0.96 to 1.12 ms | 0.41 to 0.50 ms | 0.63 to 0.82 ms |
| Short-lived: start of process to first answer, p99 | 1.41 to 2.21 ms | 0.57 to 1.01 ms | 1.04 to 1.29 ms |
| Short-lived: exec to exit, seen by the parent, p50 | 3.76 to 4.06 ms | 2.48 to 2.99 ms | 3.01 to 3.71 ms |
| Event to one subscriber, p50 | 72 to 76 µs | 58 to 75 µs | 55 to 86 µs |
| Event to one subscriber, p99 | 188 to 217 µs | 180 to 205 µs | 174 to 458 µs |
| Server RSS (the bench server holds all three doors) | 20.5 to 21.0 MB | 17.2 to 17.6 MB | 18.7 to 19.2 MB |

Notes:

1. The 64 KB difference comes from the spike's frame, not from the transport. The nats and unix doors wrap the
   body in a JSON envelope; Go checks and compacts that body at each encode and decode. The http door sends the
   body raw. A real socket door should send a small header and the raw body, as HTTP does.
2. The HTTP client opens its connection at the first ask. So "connected" is near zero, and the connect cost is in
   "first answer".

Sizes, stripped (`-ldflags="-s -w"`), in MB:

| Binary | Linux | Windows |
|---|---|---|
| Base client: JSON and the standing file, no transport | 1.93 | 2.06 |
| Client with nats / unix / http | 6.15 / 2.53 / 5.96 | 6.25 / 2.65 / 6.06 |
| Server with nats / unix / http | 15.53 / 2.58 / 5.90 | 16.13 / 2.70 / 6.01 |
| `se` today / with NATS stubbed out | 18.28 / 5.51 | 18.95 / 5.68 |
| `se-hook` today / with NATS stubbed out | 7.66 / 3.33 | 7.88 / 3.45 |

Without NATS, `se` and `se-hook` import no `net` package at all. A unix door adds about 0.6 MB to each. An HTTP door
adds about 4 MB where it is used. `net/http` comes into `se` today only through NATS.

The current path for comparison: the door test `TestRealHookTime` (`SE_REAL=1`) counts one real `se-hook` PreToolUse
at 42.9 million instructions, against a budget of 471.7 million. The door's share of that is small on all three.

## Outside clients of the hub

Rates are estimates from the design records, not measured. "Events" means the client must get messages it did not
ask for.

| Client | Exists? | Life | Rate | Size | Needs | Windows |
|---|---|---|---|---|---|---|
| `se-hook`, per tool call | yes | short, one process per hook event | about 1 to 10 processes per second, with 5 parallel agents; 1 to 3 asks each | 0.2 to 2 KB | ask and answer; a value write | yes |
| `se` command line | yes | short | below 1 per second | 0.2 to 64 KB | ask and answer | yes |
| `se hub` start and register | yes | short | once per workspace and hub start | small | ask and answer | yes |
| MCP server (RG1.3), one per agent session | planned | long | tens per minute | 1 to 64 KB | ask and answer | yes |
| Live pages (PG1.2, obs-html serve) | planned | long | 1 value per second per page, at most | 1 to 64 KB | **HTTP only** (a browser cannot open a socket or speak NATS), CORS header (pages spike), events | yes, the browser |
| Provisional component in another language (DEC-U41) | planned | long | as its names are asked | 1 to 64 KB | **answers** names that the hub routes to it; events | yes |
| Separate index process (the person's idea) | idea | long | queries 10 to 100 per second; bursts at a build | 1 to 64 KB | answers names; publishes `items/changed` | yes |
| Programs that `se` starts (PR1) with the workspace token | planned | short | low | small | ask and answer | yes |
| Cockpit page | yes | - | - | - | none: it reads GitHub only (DEC-U43) | - |

Result: no client needs a broker. Two clients need the reverse direction: the hub routes a name to them, and they
answer. Pages and the two long-lived processes need events. No client is on another machine.

## NATS in `se` today

- **Files that import NATS:** 2. `se/internal/hub/daemon.go` (128 lines: `Serve`, `ready`, the `auth` type and its
  `Check`) and `se/internal/hub/real.go` (`Real.Dial` and the `natsConn` type with 5 methods, about 50 lines).
- **Files shaped by NATS, with no import:** `book.go` (62 lines; a token maps to an account name), `route.go`
  (`Subject` gives `se.<workspace>.<name>`; `ErrNoResponders` copies the NATS error text), `start.go` (comments).
  The `Conn` and `Machine` interfaces in `start.go` are not NATS-specific: they are Publish, Subscribe, Request,
  Flush and Close.
- **Modules in `go.mod`:** 2 direct (`nats-server/v2`, `nats.go`). They pull in `jwt`, `nkeys`, `nuid`,
  `klauspost/compress`, `minio/highwayhash`, `x/crypto`, `x/time`, `go-tpm` and others.
- **Tests that need the real NATS hub** (all behind `SE_REAL=1`): `TestReal` (7 cases of the contract suite),
  `TestBusReal`, `TestRealHubOutlivesItsStarter`, `TestRealIdleStop`, `TestRealDaemonLeadsItsOwnSession`,
  `TestRealFilesArePrivate` and `TestRealHookTime` in `cmd/se-hook`. `TestRealClaimIsExclusive` uses files only.
- **Tests that do not need NATS:** every test on the fake machine (`start_test.go`, the fake runs of the contract
  and bus suites, `static_test.go`, `fakehub`, the `se-hook` and `se` tests without `SE_REAL`). They use `Conn` and
  `Machine` only.

**What removing NATS costs:** replace two files (about 180 lines) with a door of the same `Conn` and `Machine`; change
the token book from accounts to workspaces; drop `Subject` or keep it as the envelope's name. The real tests above
keep their text and run against the new door, because they test through `Machine` and `Conn`. HUB1.4 must change
W10, W15 and M7, which name NATS. **What keeps working with no change:** the start and claim logic, the standing
file, the detached daemon, the idle stop, the hub-off switch, the fake hub, and all contract suites.

## The door as a module

The door cannot be a WebAssembly module of DEC-U44. A module has no socket (W5), and an export must not block
(W4). A door waits on a socket all the time. So the door is native Go in the host, with the same envelope
interface as a module. A door "module" is then a host part that the manifest names, not a `.wasm` file.

- **What the host gives it:** a `net.Listener`, made by the host in the runtime folder (mode 0700). The door does
  not know paths or ports. A test gives it an in-memory listener. The host also gives a small interface:
  - `Ask(workspace, envelope) envelope`: one request in, one answer or refusal out. This is the W2 envelope with
    `kind`, `name`, `chain` and `body`.
  - `Watch(workspace, name, fn) stop`: calls `fn` with each new value of a name the host holds (W13).
  - `Serve(workspace, names, fn) stop`: an outside process answers these names; the host routes calls to `fn`.
- **From outside request to envelope:** the first frame of a connection carries the workspace token. The door maps
  the token to a workspace (the book) and refuses an unknown one. Each later frame has an id, a kind, a name and
  a body. The door makes the W2 envelope, adds the workspace, and calls `Ask` on a goroutine of its own. So a slow
  module does not stop the connection's reader.
- **How answers go back:** the answer frame carries the request's id. One writer lock per connection keeps frames
  whole. A client can have many asks in flight and match them by id.
- **Subscriptions (live pages, the index):** a frame of kind `sub` calls `Watch`. Each value goes back as an `event`
  frame on the same connection. A value is "last write wins". So a slow reader can drop a middle value and read
  the latest one; the door keeps a bounded queue per connection and marks a drop. On HTTP the same events go out
  as server-sent events with the CORS header of the pages spike.
- **Outside responders (another language, the index process):** a frame of kind `serve` names the names it answers.
  The door calls the host's `Serve`. When a module calls such a name, the host gives the door a request; the door
  sends a `request` frame with a new id and waits for the `answer` frame. The envelope's `chain` crosses the door,
  so the cycle check of W11 still holds. If the connection closes, the waiting calls get a refusal with cause.
- **A work ticket:** an ask can get the answer "accepted, ticket N" at once. The finished work comes later as an
  event on `ticket/N`. This fits the same `sub` frame; the queue design itself is another spike.

## The door as a bridgehead

The integrator brought one more design from the person: a "bridgehead" per module. A native Go part wraps the wasm
core of a module. The Go part holds what wasm lacks: blocking I/O, sockets and goroutines. Only the wasm core is
reloaded. A variant runs the bridgehead as its own process. The door is the natural first bridgehead: it is all
socket and no logic.

Split the door in two parts:

- **Door bridgehead (Go):** the listener, the frame reader and writer, the token check, the per-connection queues.
  It holds no SE logic, so it changes rarely.
- **Door core (wasm, optional):** the rules that change: which names an outside client may ask, how a refusal reads,
  how a ticket is given. If these rules stay a table in the host, the door needs no wasm core at all.

Assessment of three door forms against the person's criteria. The numbers are from the table above.

| Criterion | Bridgehead in the hub (native Go) | Bridgehead as its own process | NATS in the hub (today) |
|---|---|---|---|
| Hot swap | Only the wasm core, if there is one. The Go part changes with a new hub build only. | Yes: stop and start the door process; clients reconnect. The hub holds the values. | No: NATS is part of the hub build. |
| Crash alone | No: a Go fatal error stops the hub. A `panic` per connection can be caught with `recover`; a fatal error (map race, out of memory) cannot. | Yes: the hub stays up; clients see the closed socket and connect again. | No: the same as the left column. |
| Per-module profile | Yes: the host times each envelope at the door, as W15. | Yes, and the OS gives its CPU and memory too. | Per subject only, through NATS statistics. |
| Windows | AF_UNIX not run on Windows here (Go builds it). HTTP door: no risk. | Same, plus a second detached process to start (the code of `detach_windows.go` exists). | SP1 measured the size only. |
| Speed | In memory to the host: no extra hop. A client pays one hop: 0.4 to 0.5 ms to the first answer (unix), short-lived. | Two hops for each outside ask: client to door process, door process to hub. Estimate: one more 2 KB round trip, 111 to 119 µs p50 (unix, measured above). Still far inside 50 ms. | One hop through NATS: 1.0 to 1.1 ms first answer, short-lived. |
| Add a module at run time | No: a fixed set per build. | Yes: any process that speaks the frame can attach and serve names. This is the same as an outside responder. | Yes: any NATS client can serve a subject. |

Findings:

1. **A bridgehead process and an outside responder are the same thing.** The `serve` frame of the door sketch
   already lets a process answer names. So the process variant costs no new mechanism: the index process, a Python
   component and a bridgehead process all attach through the one door.
2. **The door itself must stay in the hub, or the hub has no door.** A door as its own process still needs a way
   to reach the hub, so the hub needs an inner door of its own. That is two sockets for one door. The door's Go
   part is small and changes rarely; the crash risk is low. Keep it in the hub, and let a door fault be caught
   per connection with `recover`.
3. **The bridgehead pattern fits the modules behind the door better than the door itself.** Version control
   (blocking `git`) and the index (parallel file reads, Open item 2 of HUB1.4) need blocking work. A bridgehead
   process for them gives hot swap and crash isolation for one hop (about 0.1 ms). A bridgehead in the hub gives
   the speed but not the isolation.
4. **NATS gives "add at run time" too, but at 12.8 MB.** The socket door with `serve` frames gives the same for
   about 0.6 MB.

## Python on Windows for option B (not run)

This paragraph is from documentation and memory. Nothing in it was run.

- **AF_UNIX:** CPython on Windows has no `socket.AF_UNIX`. The request for it is an open item in the CPython tracker.
  So a Python component on Windows cannot open the unix socket door.
- **Named pipe, stdlib:** `multiprocessing.connection.Client(r'\\.\pipe\<name>')` opens a named pipe with the
  standard library. It uses a pipe in message mode: one write is one message, with no length prefix. The Go side
  would need a named pipe listener. Go's standard library has none, so this adds `github.com/Microsoft/go-winio`.
- **Named pipe, pywin32:** `win32pipe` and `win32file` give full control. This adds a package to each Python
  component.
- **Loopback TCP with the same frames:** Python's `socket` module with `AF_INET` reads and writes the 4-byte length
  frame in about 20 lines. The door gets a listener from the host (see the sketch), so the host can hand it a
  second listener on `127.0.0.1`. The frame code stays one. Any local user can reach a loopback port, so the
  workspace token is the only guard there.
- **Localhost HTTP:** `http.client` or `urllib` in the standard library. This works only if the hub has the HTTP door
  of pages, and an outside responder over HTTP is awkward (option C).

The simplest choice for option B: the same frame door on a loopback TCP listener, as the fallback for clients with
no AF_UNIX. It adds no dependency on either side. A named pipe adds `go-winio` and gives only file-like access
rules.

What this means for the options below: B and D hold. The door is the hub's one native bridgehead. Other
bridgeheads are processes that attach through it, when a module needs blocking work.

## Options

### A. Keep NATS as the outside door (HUB1.4 as written)

- **Cost:** none now. Pages still need an HTTP door later.
- **Risk:** `se` stays 18.3 MB, of which 12.8 MB is NATS. Two routing systems: the host routes in memory, and NATS
  routes by subject and account. A plain publish in flight can be lost with no error (SP1). Two doors when pages
  come.
- **For `se/`:** no change now. HUB1.4 keeps W10 and the subscriptions on NATS.

### B. A unix socket door for processes, and a small HTTP door for pages (no NATS)

- **Cost:** about 180 lines of NATS code replaced by a socket door and its client, about 300 to 400 lines. The book
  changes from accounts to workspaces. The HTTP door comes with PG1.2, about 150 lines.
- **Risk:** AF_UNIX on Windows 10 (build 17063 and newer) and Windows 11 is not tested here. Go builds the door for
  Windows, but no run was made. A socket path is limited to about 108 characters. As far as known, CPython on
  Windows has no AF_UNIX (not checked here): a Python component on Windows uses the HTTP door. The real tests need
  a new real `Machine`.
- **Gains:** `se` about 6 MB, `se-hook` about 3.9 MB. Fastest short-lived client (0.4 to 0.5 ms to the first
  answer). Only the user can open the socket (file mode), so the token guards against mistakes only, as today.
- **For `se/`:** replace `daemon.go` and the NATS part of `real.go`; change `book.go`; HUB1.4 changes W10, W15 and
  M7. The envelope of W2 becomes the frame's body, so one form goes from the outside to a module.

### C. HTTP for everything (no NATS)

- **Cost:** about the same code as B, in one transport. Outside responders need a held-open stream for the
  requests and a `POST` for each answer. This is more code and harder to test than a socket frame.
- **Risk:** each process that uses it carries `net/http`: `se-hook` stays near 7.3 MB. Every other language has an
  HTTP client, so it is the easiest door for a Python component. Any local user can reach a loopback port, so the
  token is the only guard.
- **For `se/`:** as B, with one door and no frame code. Short-lived clients get their first answer in 0.6 to 0.8 ms.

### D. B now, NATS later as an optional door

- **Cost:** B now. A NATS door later would be a second door behind the same host interface, in its own binary,
  only if a client needs it (for example a client on another machine, or many languages with a broker).
- **Risk:** low now. The same as A for the time when it is added.
- **For `se/`:** as B. The host's door interface must stay transport-free, so a later door is added beside it.

The numbers favour B or D. They do not separate B and C by speed: both are far inside the hook budget. The open
question for C against B is Windows and other languages, not speed.

## Open questions for the person

1. **Python on Windows.** If a provisional component in Python must run on Windows, it cannot use a unix socket
   (to be checked). Is the HTTP door then acceptable for it, or must the one door serve all languages (option C)?
2. **One door or two.** Pages need HTTP. Do you accept two doors (socket for processes, HTTP for pages), or do you
   want one door only (option C), at about 4 MB more per process?
3. **Windows test.** Who runs the door on the reference machine and on Windows 11? The round trips and the AF_UNIX
   path are not measured there.
4. **Outside responders.** Does the separate index process answer names (the hub routes to it), or does it only
   publish values that the hub holds? The second is simpler for the door and for the cycle check.
5. **Remove NATS now or with HUB1.4?** HUB1.4 is not blessed. Removing NATS first keeps HUB1.4 smaller; doing it
   inside HUB1.4 changes one package only.
