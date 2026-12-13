# 6.3 Review of the contracts between elements, iteration 2

A fresh reader checked `ch6/i2/contracts/`, `contracts63.py`, `contracts.md` and DEC-U16 to DEC-U24 against the
stories, the 6.2 notes, the element cards, MSG1, HUB1 and the requirements. The tool gives 0 errors and 0 warnings.

## Bottom line

- The wiring is sound where the tool looks: seeded faults (two writers, two responders, a type mismatch, an unbound port) fail.
- The tool does not scan shell lines, prose or page actions, so `se new`, `se idea` and four page actions have no request.
- In Story 5, the shell and the chat cannot show the release result: they read no `release/status`.
- The Work queue answers seven requests and writes two values; 6.4 will likely split it. Checks gains the release flow.
- 30 findings: 4 H, 20 M, 6 L. Seven of nine 6.2 notes are resolved; two are partly open.

## Findings

| ID | Kind | What | Where | Evidence | Proposed fix | Sev |
|---|---|---|---|---|---|---|
| R63-1 | tool | The tool never scans a shell command | `contracts63.py`, the regex `\s*(?:se\|/se:)([a-z]+)` | The regex needs a letter right after `se`, so `se next` does not match. Scanned commands: only the 18 `/se:` lines. A seeded `se frobnicate` in Story 3 gives 0 errors. | Use `(?:se\s+\|/se:)([a-z-]+)`, and map subcommands (`benchmark history`, `cfg get`) to their own requests. | H |
| R63-2 | gap | `se new` has no request and no responder | `stories/story-02-start-a-project.md:35, 39` | An agent tool and a shell command. It makes a Git repository with `se.yaml`. No name, no port; `vc/write` has no init. The tool misses it, because it is in an expect line. | Add a request (for example `project/new`) with a responder, and add init to `vc/write`. Put the command in the data, not in `COMMANDS`. | H |
| R63-3 | gap | The shell and the chat cannot show the release result or ask the person | `stories/story-05-deliver.md:23-33`; `names.yaml` `release/start`, `release/status` | `se release` must list passes and fails, exit 1, then ask "Release 1.2.0? [y/N]". `release/start` answers "started" and runs in the background. Only Pages and Benchmark read `release/status`. | Wire `shell` and `agent` to `release/status` with an `in state` port. Or let `release/start` from the shell wait for the result. | H |
| R63-4 | shape | The Work queue carries too much for one package | `ports.yaml` `work` (27 ports); 5.5 card 6 | It answers `next/get`, `push/package`, `work/bless`, `work/send-back`, `work/backlog`, `plan/bless`. It writes `work/state` and `work/packages`, and runs the dispatcher. No other instance has more than 25 ports. | 6.4: cut it into at least the dispatcher and queue, the status summary and next step, and the push. Keep one element if the cards stay. | H |
| R63-5 | gap | `se idea` has no request | `stories/story-03.2-feed-forward-a-late-idea.md:32` | An agent tool that mints the ID of a change request. No name answers it. | Add a request (for example `cr/new`) with Process steps or Items as responder. | M |
| R63-6 | gap | Four page actions have no request | `story-11:29` (architecture "Bless", which cuts the packages, F57.a); `story-12:79` ("Work on it", unbacklog, F53.d, F53.e) | `work/bless` blesses a design input or an output; `work/backlog` only moves an item in. No request cuts the packages or takes an item out of the backlog. | Add `plan/cut` (or let `work/bless` on the architecture cut), and `work/unbacklog` as a reserved act. | M |
| R63-7 | gap | The benchmark advice does not reach the shell or the release page | `stories/story-09-develop-and-release-se.md:35`; DEC-U23 | Story 9: `se release` asks "Run the benchmark on 0.4.0?". DEC-U23: the chat and the release page show the advice. Only `agent` reads `benchmark/advice`. | Wire `shell.advice` and `pages.advice` to `benchmark/advice`. | M |
| R63-8 | gap | The status bar shows more than `work/state` holds | `stories/story-03-continue-a-project.md:30-41`; `story-04:22`; DEC-U17 | The bar shows `Q N S I W E C`, the version with `*`, "foreign project" and a text the agent sets. `work/state` holds F, T, N, Q. S also counts trace errors and unneeded items. The agent reads no `install/record`. | Give `work/state` the story's counts and the foreign flag. Wire `agent` to `install/record`. Add a request for the agent's text. Correct DEC-U17. | M |
| R63-9 | gap | The cockpit's plan view has no data source | `stories/story-12-run-the-build-in-streams.md:28-41`; `story-11:29`; `types.yaml` `package` | Streams, sync points, estimates, the deadline, reviewers and green points show in the cockpit. `package` has id, state, taker, issue, branch, hash. The queue shows each item's age. | Add the plan's fields to `package`, or a `plan` value from the writer of the schedule. Add states "input waiting" and "sent back". | M |
| R63-10 | gap | A returned form has no request | DEC-U20; `stories/story-10-bless-a-work-item.md:44`; F57.d | DEC-U20: "a returned form is a request", but no name is one. Pages does not call `items/put`. A person writes an answer on a page, or takes a package by hand in the form. | Name the request (for example `form/submit`, responder Items or the Work queue), and wire Pages to it. | M |
| R63-11 | owner | The shell instance belongs to Process steps | `ports.yaml` `shell`; 5.5 card 3 | The shell is a door of a person, like Pages and Agent binding. The Process steps card does not mention it. The process layer then touches the terminal. | Make the shell part of an actor element, or a new actor element; update the cards. | M |
| R63-12 | shape | Checks now runs the release: merge, suite, push and tag | `names.yaml` `release/start`, `release/confirm`; 5.5 card 4 | The Checks card only proves that a push may go. The Work queue owns the other push (DEC-U24). | 6.4: a release package apart from the checks, or the release goes to the Work queue with the push. Update the card. | M |
| R63-13 | shape | Learn's first notes adapter lives in Agent binding | `ports.yaml` `agent.notes-artifact`; DEC-U20 | Agent binding answers `notes/artifact` through the harness's artifact tools. These are tools of the model, so Go code may need a model turn to use them. The Agent binding card does not say it. | 6.4: a separate package or spike for the notes adapter. Update the Agent binding card. DEC-U9 itself stays. | M |
| R63-14 | shape | Version control takes the Git host from the Work queue and Learn | DEC-U18; VC1; WQ and LN design inputs | VC1 grows by the host's issues and pull requests (IF6). The Work queue and Learn packages lose their host parts. | 6.4: decide one VC package or two (Git, host). Remove the host parts from WQ and LN. | M |
| R63-15 | shape | One manifest merges three registrations | DEC-U21; RG1, EX1, ST1 | The manifest format and the registry become one shared enabler. RG1, EX1 and ST1 become its readers. | 6.4: one enabler package for the manifest and `registry/manifests`, scheduled before RG1, EX1 and ST1. | M |
| R63-16 | purity | Every message carries `at`, but no pure module may read the time | MSG1 (every message carries `at`); `types.yaml` header; `clock/minute` | Only `work` reads the clock, cut to the minute. Every other instance stamps `at` with no source. | State that the hub adapter stamps `at`; or each pure module reads `clock/minute`. | M |
| R63-17 | purity | Processes have more than one I/O module | DEC-U19; `ports.yaml` `programs`, `vc`, `agent`, `pages` | Programs is "the one module that starts a process". Version control may run a Git process (Q21). Agent binding starts the headless command line. Pages keeps obs running. | Name the processes each of these may start, as an exception, or route them through Programs. | M |
| R63-18 | purity | Files have overlapping I/O modules | `ports.yaml` `items`, `settings`, `process`, `install` | Items owns "the project's files"; Settings reads `se.yaml`, one of them. Process steps owns "the installed process and templates"; Installation owns "the installation folder". The tool compares only words. | Name the paths of each I/O module so that they do not overlap, and record the `se.yaml` exception. | M |
| R63-19 | purity | Checks runs the language server with no I/O module | 5.5 card 4 (8b); `ports.yaml` `checks` (io empty) | The editor talks to SE's language server through a channel outside the hub. | Give the language server to an I/O module, or list it in the io of `checks` as an exception. | M |
| R63-20 | purity | The benchmark history has no store | `ports.yaml` `benchmark` (io empty); Story 9 | `benchmark/history` lists past runs, but the Benchmark writes them nowhere: no `items/put`, no store of its own. | Wire Benchmark to a store, for example `log/append` with a kind `benchmark`. | M |
| R63-21 | record | DEC-U16 changes MSG1 D5 and HUB1 D4 without saying so | DEC-U16; `prelim/design-input/MSG1.md` D5; `HUB1.md` D4 | MSG1 D5: one subject per type. HUB1 D4: `Subscribe(type, fn)`. Now many names carry one type (`state`: three names). | DEC-U16 replaces MSG1 D5. HUB1 D4 subscribes by name. | M |
| R63-22 | tool | The tool does not check page actions, prose commands or surfaces | `contracts63.py` (scan of `shell`, `session`, `cloud` fences only); `COMMANDS` in the code | A seeded page action "Teleport" gives 0 errors. Values a surface shows are not checked. | Scan `page` fences against a list of actions in the data. Keep the command list in `names.yaml`, not in the code. | M |
| R63-23 | tool | The answer type of a request is never checked | `contracts63.py`; `ports.yaml` (a call port declares only the ask type) | Seeded `next/get` answers `trace` instead of `answer`: 0 errors. | Declare `call request -> answer` on call ports and compare both types. | M |
| R63-24 | tool | No value has its built-in value | CR-19 6.3 ("a reader gets the built-in value, marked not provided"); `names.yaml` | No value declares a default, and the tool does not ask for one. The contract tests cannot test the case with no writer. | Add `default:` to each value, and let the tool require it. | M |
| R63-25 | record | Story 3 still calls `se push` the Version control door's push | `stories/story-03-continue-a-project.md:112`; DEC-U24 | DEC-U24: the Work queue owns `se push`. | Change Story 3 line 112 to name the push tool only. | L |
| R63-26 | owner | Cards and records not brought up to date | 5.5 cards 5, 6, 10; DEC-U19 | Work queue and Learn still integrate the host's issues (vs DEC-U18). Log keeps "per-session artifacts"; its io is the state folder. DEC-U19 names Installation and Undo; neither calls `programs/run`. | Update the cards; correct the "Applies to" line of DEC-U19. | L |
| R63-27 | gap | Small usage gaps | `story-03.2:30`; `story-09:48`; `story-07` ("Accept" builds a tool) | A click on N opens the notes, but no request returns them. `/se:benchmark` compares runs, but `agent` does not call `benchmark/history`. Learn builds a tool with no `programs/run`. | Add `notes/list` for the person; wire `agent` to `benchmark/history`; wire `learn` to `programs/run`. | L |
| R63-28 | tool | `cfg/set` with `act: per scope` gets no F64 test | `contracts63.py` (tests only `act is True`); `names.yaml` `cfg/set` | The project scope is a reserved act. The generated tests of `settings` have no refusal line for it. | Generate the refusal test for `per scope` too, with the scope. | L |
| R63-29 | tool | The one-I/O-module check compares words only | `contracts63.py` ("each outside thing has one I/O module") | R63-17 and R63-18 pass the check. | List the outside things once, with an ID, and refer to the ID in `io`. | L |
| R63-30 | shape | Clock and Programs are new elements | DEC-U19 | Two small I/O packages, and Checks' tests need Programs. | 6.4: enabler packages, scheduled first. | L |

## The 6.2 notes for 6.3

| Note | State | By |
|---|---|---|
| 1 Status bar owner | Resolved; the counts differ from the story (R63-8) | DEC-U17, `work/state` |
| 2 Open notes readable by the gate and the bar | Resolved | DEC-U20, `notes/open` |
| 3 Cockpit data | Resolved, except the plan view (R63-9) | `pages` ports |
| 4 Verdicts for reserved acts from a page | Resolved | `release/confirm`, `gate/verdict`, `retro/accept`, DEC-U22 |
| 5 Components | Partly: the shell gets no advice (R63-7) | `install.vc-read`, DEC-U23 |
| 6 Owner of the filter language | Open; the 6.2 disposition gives it to 6.4 | none |
| 7 One owner of `se push` | Resolved; Story 3 is stale (R63-25) | DEC-U24 |
| 8 Settings in `se.yaml`; Help entries | Resolved | cards 9 and 14, DEC-U21 |
| 9 Rows no longer needed | Resolved: 42 pairs dropped against 5.5 | `contracts.md` |

Nit: card 8 still says "Used by ... Explain".

## Disposition (integrator)

| Finding | Disposition |
|---|---|
| R63-1 | Fixed: the tool scans shell lines and backticked prose commands; a command that the stories say does not exist ("there is no `se log`") is skipped. |
| R63-2 | Fixed: `project/new` (Process steps); `vc/write` has init. |
| R63-3 | Fixed: the command line and Agent binding read `release/status`. |
| R63-4 | 6.4: cut the Work queue into packages (dispatcher and queue, status summary and next step, push, plan schedule). |
| R63-5 | Fixed by the person: there is no `se idea`; an idea is a note, and the agent writes a CR from plain words. |
| R63-6 | Fixed: `work/bless` covers the architecture and cuts it (F57.a); `work/unbacklog` (not a reserved act, the person). |
| R63-7 | Fixed: the command line and Pages read `benchmark/advice`. |
| R63-8 | Fixed: `work/state` holds Story 3's counts; Agent binding reads `install/record`; the agent's text stays in Agent binding; DEC-U17 corrected. |
| R63-9 | Fixed: `plan/schedule` (Work queue, PL1); `work/packages` has the missing states and the age. |
| R63-10 | Fixed: a returned form is an `items/put` from Pages, checked against its template (DEC-U20). |
| R63-11 | Fixed: the command line is an actor element (DEC-U25). |
| R63-12 | Checks keeps the release; its card says so. 6.4 decides whether the release is its own package. |
| R63-13 | RAID A28 with a spike planned in 6.4; the Agent binding card names the adapter. |
| R63-14 | 6.4: one Version control package or two (Git, host); remove the host parts from WQ and LN. |
| R63-15 | 6.4: one enabler package for the manifest and `registry/manifests`, before RG1, EX1 and ST1. |
| R63-16 | Fixed: the hub stamps `at` (DEC-U16). |
| R63-17 | Fixed: each outside program has one owning I/O module (`outside:` in `ports.yaml`, DEC-U19). |
| R63-18 | Fixed: `project-files` excludes `se.yaml`; the installed process is read-only for Process steps, and the installation names that reader. |
| R63-19 | Fixed: the language server is Checks' one I/O module (`editor`). |
| R63-20 | Fixed: the benchmark history is items in SE's repository (`items/put`). |
| R63-21 | Fixed: DEC-U16 replaces MSG1 D5; HUB1 subscribes by name. |
| R63-22 | Fixed: page actions and commands are data in `names.yaml`; the tool checks every page line. |
| R63-23 | Fixed: call and answer ports declare the answer type; the tool compares it. |
| R63-24 | Fixed: every value has its built-in value; the tool requires it. |
| R63-25 | Fixed: Story 3 names the Work queue. |
| R63-26 | Fixed: cards 4, 5, 6, 8, 10 and DEC-U19. |
| R63-27 | Fixed: `notes/list`; Agent binding calls `benchmark/history`; Learn calls `programs/run`. |
| R63-28 | Fixed: `act: per scope` gets its refusal test. |
| R63-29 | Fixed: outside things have IDs; one owner each, readers named. |
| R63-30 | 6.4: Clock and Programs as enabler packages, scheduled first. |
| 6.2 note 6 | 6.4: the owner of the filter language. |
| Tool | The seeded faults now fail: wrong answer type, unbound port, missing default, two owners of a thing, an unknown command, an unknown page action, a type mismatch, and a key twice in one file. |
