---
id: HUB1.6
title: Modules as micro services
group: HUB1
kind: enabler
serves: [DEC-U57, Q17.b]
in: [HUB1.5]
do: "Register each module with nats.go/micro (name, version, protocol version; one endpoint per request in a queue group); read $SRV.INFO at the start handshake and $SRV.STATS for time per request; delete the answering map."
out: micro services
where: [se/internal/hub/]
test: "a second responder of one name in another process is refused; stats show each request"
estimate_min: 100
---
# HUB1.6 Modules as micro services

Outcome: an agent or the hub can ask which module answers each request, with its version, and how many requests it
answered and how long they took; a second answerer of one request is refused across processes, not only in one.

## For the person

1. Every answerer of requests becomes a NATS micro service: one service per element instance, one endpoint per
   request name. The hand-made `answering` map in `route.go` is deleted (DEC-U52).
2. A second answerer of one request name is refused, also from another process. Today only a second answerer in the
   same process is refused; one in another process silently shares the requests.
3. Main choice: the refusal comes from a `$SRV.INFO` lookup before the service starts. Rejected: a lock key per
   request. A small race stays: two answerers that start in the same millisecond can both pass. HUB1.7's `Create`
   lock closes it.
4. Counts and time per request come from the server's `$SRV.STATS`, not from own timers (DEC-U44 wanted them by
   hand). The status band and the benchmark can read them later. No page shows them in this package.
5. A module built against other contracts is refused at the start handshake: its protocol version (the hash of
   `contracts.json`) must equal the caller's.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| M1 | `Answer(name, fn)` adds an endpoint `<name>` to the micro service of the port's element instance. The service is made at the first `Answer` and stopped at the last stop. | DEC-U46 and DEC-U57 name micro; one service per instance matches `wiring.yaml`. | One service per request name: many services per module, and `$SRV.INFO` would not show a module's set. |
| M2 | The endpoint subject stays `se.<workspace>.<name>`; queue group `se`. `Call` is unchanged. | Callers and contracts keep their subject; micro takes a custom subject per endpoint. The queue group lets HUB1.4 run one process per module version. | Micro's default subject `<service>.<endpoint>`: every caller would change. |
| M3 | Service metadata: `protocol` = SHA-256 of `contracts.json` (as HUB1.5's seed hash), `instance` = the instance name. Version = SE's build version (`0.0.0` in tests). | DEC-U57: the start handshake carries a version. The seed hash already identifies the contracts. | A separate protocol number kept by hand: it drifts. |
| M4 | Before it adds an endpoint, the bus asks `$SRV.INFO` in the workspace account. When another service, also in another process, has an endpoint of that name, `Answer` gives a refusal. | The card's test. Micro itself never refuses a second responder; a queue group shares the load. | Rely on the queue group: two writers of an answer, against "one responder" (HUB1.2). A KV lock per name: HUB1.7 owns locks; it adds it there. |
| M5 | `Bus.Services()` reads `$SRV.INFO` and gives each service with name, version, `protocol` and endpoints. A service with another `protocol` gives a refusal "module built for other contracts". This is the start handshake. | The card: "read $SRV.INFO at the start handshake". HUB1.4's supervisor calls it after a module joins. | A hello request of SE's own: micro gives it already. |
| M6 | `Bus.Stats()` reads `$SRV.STATS` and gives per endpoint: requests, errors, total and average processing time. | The card. The server counts; no own counters (DEP1 point 4). | Timers in `respond`: a second count to keep right. |
| M7 | A reply with a refusal counts as an error in the stats: `respond` sets the micro error header besides the `#Reply` body. | Stats then show refusals per request. The body stays as it is, so `Call` does not change. | Body only: stats would show zero errors. |
| M8 | `Conn` gets `AddService(ServiceConfig) (Service, error)` and `Services(kind) ([][]byte, error)` (kind: `INFO` or `STATS`). Real: `nats.go/micro` and a request to `$SRV.<kind>` with a short gather. Fake and static: in memory, the same shapes. | One bus over three transports (HUB1.3 S2). `nats.go/micro` is in the `nats.go` module already; `go.mod` gets nothing new. | Micro directly in `route.go`: the fake and static router could not run it. |
| M9 | Gather of `$SRV.INFO` and `$SRV.STATS`: collect answers until 50 ms pass with no new answer. | Many services answer one request; NATS has no "all answered" signal. On the fake clock in tests. | A fixed count: the number of services is not known. |

## Interfaces

- **Element code → its port (signatures unchanged).** Who: an element instance in an `se` or module process.
  Through: `sio.HubPort`.
  - `Answer(name, fn)`: answer = a stop function, or a `*msg.Refusal` "`<instance>` answers `<name>`, but
    `<other>` answers it already" (new: also across processes).
  - `Call(name, ask)`: unchanged; request = the ask of the name's type, answer = the answer list or a refusal.
- **Bus → hub (new).** Who: the bus. Through: NATS micro in the workspace account.
  - Service: name = instance, version = SE version, metadata `{protocol, instance}`; endpoints named by request
    name, subject `se.<workspace>.<name>`, queue group `se`.
  - `$SRV.INFO`: answer per service `{name, id, version, metadata, endpoints: [{name, subject, queue_group}]}`.
  - `$SRV.STATS`: answer per service `{name, id, endpoints: [{name, num_requests, num_errors,
    processing_time, average_processing_time}]}`.
- **Hub or agent code → bus (new).** Who: HUB1.4's supervisor, the status band, the benchmark.
  - `Bus.Services() ([]Service, error)`: `Service{Name, Version, Protocol, Instance, Endpoints []string}`; refusal
    when a `Protocol` differs from the caller's.
  - `Bus.Stats() ([]EndpointStats, error)`: `EndpointStats{Service, Endpoint, Requests, Errors, Total, Average}`.
- **Removed.** The `answering` map and its refusal "answers `<name>` twice".
- **The person.** No new command, flag or file.

## Tests

On the fake machine and the static router always, on the real machine with `SE_REAL=1` (`busSuite`). Fake clock.

- S1 `a second responder of one name in another process is refused` (card): two buses, two connections, one
  workspace; the second `Answer` of `items/get` gives the refusal; the first still answers.
- S2 `a second responder in one process is refused`: the old test, now through `$SRV.INFO`.
- S3 `a stopped responder frees the name`: stop, then a new `Answer` of the same name passes.
- S4 `stats show each request` (card): three calls, one refused; `Stats()` gives 3 requests, 1 error, an average
  above zero (real) or the fake clock's step (fake).
- S5 `the handshake refuses other contracts`: a service with another `protocol`; `Services()` gives the refusal.
- S6 `services list each endpoint`: one instance answers two names; `Services()` gives one service, two endpoints.
- S7 `workspaces do not see each other's services`: an answerer in `ws-one` does not block `ws-two`.
- Changed: HUB1.2's B2 ("one responder") runs unchanged on the micro path.

## Open

1. **The race in M4.** Two `Answer` calls of one name in two processes at the same time can both pass. HUB1.7
   adds a `Create` lock per request name; until then the race is accepted.
2. **`ch7/i2/packages/DEP1.md` does not exist** on any branch. I used DEP1's output `ch5/i2/dependency-use.md`
   (branch `night-dep1`), NATS point 4. Finding for the integrator.
