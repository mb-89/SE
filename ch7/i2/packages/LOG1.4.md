---
id: LOG1.4
title: Log and notes on JetStream
group: LOG1
kind: feature
serves: [DEC-U57, IF3.c, DEC-10d]
in: [HUB1.5, LOG1.2, LOG1.3]
do: "One JetStream stream per workspace with a subject per session; se log reads it; local notes in a KV bucket; port, then delete the session files and io/logfile."
out: log on JetStream
where: [se/internal/log/]
test: "lines in order per session; replay after a restart; no log file is written"
estimate_min: 150
---
# LOG1.4 Log and notes on JetStream

Outcome: the person or an agent reads any session's log and the local notes through `se log` and the notes tools,
also after a hub stop or a reboot, and every element appends to one hub log instead of SE's own text files.

## For the person

1. The log becomes one JetStream stream per workspace, one subject per session. Local notes become one key-value
   bucket per workspace, one key per note. The session files, the note files and `io/logfile` are deleted.
2. **Main choice: the log and the notes are kept on disk**, in the hub's store folder in your state folder. They
   are records, not values: DEC-U73 (values reset at a hub stop) does not cover them, and LOG1.3 promises that a
   note survives a restart. Rejected: memory storage, which would lose the log and every local note at each idle
   stop.
3. This changes HUB1.5: the hub's store folder moves from the runtime folder (emptied at each start) to
   `<state>/se/hub/jetstream`, and a workspace may store up to 1 GB on disk. Values stay in memory; a test keeps
   it so.
4. You can no longer open a session log in a text editor. `se log` is the reader; it prints the same lines as
   today. Old log and note files are left where they are and not read (DEC-U66).
5. **Risks you accept:** the oldest lines go when a workspace's log passes 1 GB. A crash of the whole machine can
   lose the last lines written in up to two minutes (the server's disk sync); a crash of SE alone loses none.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| L1 | Stream `LOG_<workspace>`, subjects `log.<session>`, file storage, limit 1 GB, discard old, no age limit. | The card; DEP1 point 3. One stream per workspace keeps workspaces apart; a subject per session gives the read by session. | A stream per session: thousands of streams. An age limit: an old session's log is still evidence. |
| L2 | An entry body is the log line as today (`Line`, format `se-log/1`). `log/append` publishes it and waits for the stream's ack. | `se log` and `Parse` stay as they are; the ack keeps LOG1.1's "lines in order" and "a crash loses at most one line" for a crash of SE. | JSON entries: `se log` would format them back to the same line. |
| L3 | `log/read` and `se log` read with an ordered consumer filtered on `log.<session>`, from the first entry to the last at the time of the ask. | Replay by subject is what streams are for. | Fetch by sequence numbers kept by SE: own book-keeping. |
| L4 | Bucket `notes_<workspace>`, file storage, history 1; key = note id; entry = the note as JSON. `notes/local` keeps its ops. | LOG1.3's promise (For the person 2). Note ids are valid keys (`noteID`). | One file per note, as today: the card deletes it. |
| L5 | The hub's store folder becomes `<state>/se/hub/jetstream` and is no longer emptied at start. The workspace account limit becomes `MaxStore: 1 GB`. Value buckets still use memory (HUB1.5 V1); K8 still checks that no value reaches the disk. | One server has one store folder. Emptying it would lose the log. | A second server for the log: two hubs. |
| L6 | `Conn` gets `Stream(name, subjects, limits) (Stream, error)` with `Append(subject, data) (seq, error)` and `Read(subject, fn) error`, and `Bucket` gets a storage choice. Real: `nats.go/jetstream`. Fake and static: in memory, kept across a fake hub stop only for file storage. | One port over three transports (HUB1.3 S2). The fake must show "replay after a restart". | Streams only on the real hub: the contract kit runs on the fake. |
| L7 | Deleted: `io/logfile`, `log.Store`, `log.NoteStore`, `StateDir`, `NotesDir`. The benchmark replay uses the fake stream. | DEC-U52. | |

## Interfaces

- **Every element → Log (unchanged).** Who: any element instance. Through: `HubPort.Call("log/append", Log)`.
  Request `Log{session, kind, text, …}`; answer `[]` or a refusal.
- **Agent or person → Log (unchanged).** Through: `HubPort.Call("log/read", …)` and the command `se log <session>
  [filter]`; answer: the lines in order.
- **Agent → notes (unchanged).** Through: `notes/local` with ops `keep`, `get`, `list`; request and answer `Note`.
- **Log → hub (new).** Who: the Log element. Through: JetStream in the workspace account.
  - Append: publish on `log.<session>` to stream `LOG_<workspace>`, wait for the ack `{stream, seq}`.
  - Read: ordered consumer, filter `log.<session>`, deliver all, stop at the last sequence at the ask.
  - Notes: bucket `notes_<workspace>` (`$KV.notes_<workspace>.<id>`), put and get.
- **Hub (changed, HUB1.5).** Store folder `<state>/se/hub/jetstream`; account limit `MaxStore` 1 GB per workspace.
- **Removed.** The files `<state>/se/<workspace>/sessions/<session>.log` and `<state>/se/<workspace>/notes/<id>.json`.

## Tests

On the fake hub always; on the real hub with `SE_REAL=1`. Fake clock.

- G1 `lines in order per session` (card): two sessions append in turn; each read gives only its lines, in order.
- G2 `replay after a restart` (card): append, stop and start the hub; `log/read` gives every line.
- G3 `no log file is written` (card): after appends and notes, no file under the old `sessions/` and `notes/`
  folders; on the real hub, only the store folder changes.
- G4 `a note survives a restart` (LOG1.3, now on the bucket).
- G5 `values still reset at a hub stop`: HUB1.5's K8 passes with the new store folder.
- G6 `the oldest lines go past the limit`: a small limit in the test; the first lines are gone, the last are kept.
- G7 `se log prints the same lines`: the output of LOG1.2's tests is unchanged.

## Open

1. **DEC-U73 and records (For the person 2).** I read DEC-U73 as covering values only. If the person meant every
   hub store, the log and notes would reset at each hub stop; then LOG1.3's test fails by design.
2. **The 1 GB limit** is my guess; no measurement of log sizes exists.
3. **`ch7/i2/packages/DEP1.md` does not exist.** I used `ch5/i2/dependency-use.md`, point 3 and the JetStream
   streams row.
