# 6.4 Work packages

It was generated from `packages.yaml` once; the script is gone, and Git has it. Change both by hand. Draft: the cut prepares each work package; a worker writes its design input in the loop (DEC-U30). No time estimates (DEC-U26).

238 work packages in 86 groups; 64 in the enabler phase; 13 pages; 11 spikes; 22 trivial (F56.g). Card size: median 26 words. On 3 workers the schedule takes 80 rounds.

Checks: 0 errors, 2 warnings. Units of the 5.6 trace served: 253 of 253 (1 backlogged); decisions of 5.4 served: 47 of 47; standard names owned: 57 of 57.

## Warnings

- HUB1.4: process sentence of 24 words (about 10)
- HUB1.4: card of 68 words (about 40)

## Carried to 6.4

| Item | Where the cut put it |
|---|---|
| R63-4 cut the Work queue | WQ1 to WQ7, PL1, IS1: 40 work packages instead of one element-sized unit |
| R63-12 the release as its own package | yes: group CK5, six work packages |
| R63-13 notes-artifact spike (A28) | SP8, before AB7.1 and LN1.2 |
| R63-14 one or two Version control packages | two groups: VC1 (Git port) and VC3 (host port), plus VC2 checkpoints |
| R63-15 manifest enabler before RG1, EX1, ST1 | MF1, an enabler; RG1, EX1 and ST1 take it as input |
| R63-30 Clock and Programs as enablers | CL1 and PR1, enablers |
| owner of the filter language | Items (IT3); the shell, the session and the pages use items/query |
| A26 pages from a cloud session | SP9 sent back by the person; DEC-U43 answers it: the cockpit is a page on GitHub (CP1) |
| Q21 Git inside SE's process | SP10 probes it before VC1.1 |
| status bar, se status, filter, components, editable mode | AB5, WQ7.6, IT3, IN1.8 with ST1.6, ST1.7 |
| UN1, SP3, TL1, TL2 without a story | kept; Story 15 uses se tool call-listener and se tool undo |
| BM1 serves DEC-U12 | BM1.1 |
| se checkpoint in no story | no command: VC2.1 checkpoints at the end of every step |
| plan milestones become green points | 6.7: the green points are the only milestones; the order has no waves (DEC-U35) |
| the board's content into the repository | BD1 |

## Pages

| Page | Work package |
|---|---|
| cockpit frame | PG5 |
| cockpit queue view | WQ6 |
| cockpit plan view | PG6 |
| cockpit progress map | PG7 |
| cockpit process view | PG8 |
| cockpit trace view | PG9 |
| cockpit settings view | PG10 |
| work item page | PG11 |
| template form | PG2.3 |
| retro report | PG12 |
| benchmark ask | PG13 |
| release confirmation | PG14 |
| documentation | PG15 |

## Work packages

### SB1 Sandbox repository

Version control; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| SB1 | Sandbox repository | tool | Seed a private sandbox repository and reset it by one command. | sandbox and its reset | MSG1.2 | F57.d, IF6.b | 4 |

### WE1 Worker environment

Version control; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| WE1.1 | Worktree ready in one step | tool | Make a fresh worktree ready: dependencies, own hooks, identity, nothing inherited. | one-step worktree setup | SB1 | C1.a | 10 |
| WE1.2 | Readiness check | tool | Name each missing part of a worktree with cause and remedy. | readiness check | WE1.1 | F57.d | 21 |

### SH1 Shell-safe commands

Process steps; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| SH1.1 | Shell rules | tool | Refuse risky shell forms and name the file route as remedy. | shell guard rules | MSG1.2 | F51.a, Q3.a | 9 |
| SH1.2 | Shell rules in the build sessions | tool | Run the shell rules as a hook in today's build sessions until PS3. | interim shell hook | SH1.1 | F51.a | 21 |

### PC1 Private check

Learn; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PC1 | Private check | feature | Remove private data from anything before it leaves a session. | private check | MSG1.2 | F54.d, Q8, DEC-10c | 7 |

### DI1 Design input and output checks

Checks; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| DI1.1 | Design input check | tool | Find a design input missing a field, a section or a goal's test. | design input check | MSG1.2 | F44.d, F57.b | 8 |
| DI1.2 | Design output check | tool | Find a design output missing a section of its shape. | design output check | DI1.1 | F56.c | 12 |

### PL1 Plan tool

Work queue; review: person; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PL1.1 | Plan read and checked | tool | Read the plan from the issues and check it. | plan check | IS1.1 | F57.a | 12 |
| PL1.2 | Schedule by count | tool | Schedule the packages by count on N workers, enablers first. | schedule | PL1.1 | F58.a | 14 |
| PL1.3 | Card checks | tool | Warn on long cards and on two unordered packages owning one file. | card checks | PL1.1 | F57.h | 19 |
| PL1.4 | Projection | feature | Project each stream's end from packages left and measured times. | projection | PL1.2, IS1.4 | F58.b | 16 |

### IS1 Packages as issues and the worker skill

Work queue; review: person; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| IS1.1 | Issues from the cut | tool | Write one issue per package with label and blocked-by links. | plan as issues | SP4 | IF6.b, DEC-9d | 6 |
| IS1.2 | Worker skill | tool | Take issue N, work, write output and field report back once. | worker skill | IS1.1, PC1 | F57.d, C1.a | 8 |
| IS1.3 | The brief | tool | Give each worker its card, shell, worktree step and standing rules. | brief template | IS1.2, SH1.1, WE1.1 | F54.c | 11 |
| IS1.4 | Measured time (trivial) | tool | Log each worker's start and done in the local log. | measured times | IS1.2, LOG1.1 | F57.h | 13 |

### MF1 Element manifests

Process steps; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| MF1.1 | Manifest format | enabler | Define the manifest each element declares: commands, parameters, help, guards. | manifest schema and loader | MSG1.2 | Q17.a, DEC-6f | 4 |
| MF1.2 | Manifests of the elements | content | Write one manifest per element from the 6.3 ports. | 18 manifests | MF1.1 | Q17.c | 5 |

### CL1 Clock

Clock; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| CL1 | Clock | enabler | Publish the time cut to the minute, with a fake for tests. | clock module | HUB1.2, MSG1.2 | Q11.d | 15 |

### PR1 Programs

Programs; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PR1 | Programs | enabler | Run outside programs with an argument list, never a shell. | programs module | HUB1.2, MSG1.2 | Q11.d, Q11.e | 11 |

### SP1 Embedded NATS hub, one per machine

Hub; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| SP1 | Embedded NATS hub spike | spike | Measure start-up, round trip, accounts and tokens of an embedded hub. | spike note | - | Q2, Q18, Q14 | 1 |

### SP4 GitHub issues as the plan

Work queue; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| SP4 | GitHub issues spike | spike | Probe ETags, blocked-by links and body limits on sandbox issues. | spike note | SB1 | IF6.b | 5 |

### SP6 SE's status bar under the prompt

Agent binding; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| SP6 | Status bar spike | spike | Probe a status row under the prompt on each surface. | spike note | - | IF4.a | 2 |

### SP7 Typed commands caught before the model

Agent binding; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| SP7 | Typed commands spike | spike | Probe catching a typed /se command before the model sees it. | spike note | - | F11.d, Q20 | 16 |

### MSG1 The message types and their contract kit

Hub; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| MSG1.1 | Message types | enabler | Write the 6.3 types as versioned Go types. | Go message types | SP1 | Q11.c | 2 |
| MSG1.2 | Contract kit | enabler | Give every element suite one kit that checks what it sends and expects. | contract kit | MSG1.1 | Q11.b, Q11.c | 3 |
| MSG1.3 | Wiring loader | enabler | Bind ports to names from the wiring file and refuse bad wiring. | wiring loader | MSG1.1 | Q17.c, Q11.c | 3 |

### HUB1 The hub in the se daemon

Hub; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| HUB1.1 | Start or join the hub | enabler | Start the machine's hub in se, or join the running one. | hub start and join | SP1, MSG1.1 | Q2, Q17.b | 3 |
| HUB1.2 | Values and requests | enabler | Carry values with defaults and requests with one responder; stamp each message. | Subscribe and request | HUB1.1, MSG1.3 | Q11.c, Q14 | 4 |
| HUB1.3 | Hub off for the benchmark | enabler | Route messages inside the process when the hub is switched off. | hub-off switch | HUB1.2 | F55.e, Q18 | 16 |
| HUB1.4 | Elements in the hub on first use | enabler | Run the elements inside the hub process, each started per workspace on its first request; answer starting at once; save values on idle exit. | element activation in the hub | HUB1.3, MF1.1, LOG1.1, IT1.1, CL1 | DEC-U41 | 17 |

### LOG1 Log

Log; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| LOG1.1 | Append to the log | feature | Write each element's log lines to one file per session. | session log | HUB1.2, MSG1.2 | Q14, IF3.c, DEC-10d | 5 |
| LOG1.2 | Read a session's log | feature | Read a session's log lines back. | log reader | LOG1.1, MSG1.2 | F22.a | 9 |
| LOG1.3 | Local notes store | feature | Keep notes in the user's state folder when no artifact exists. | local notes store | LOG1.1, MSG1.2 | F54.b | 6 |

### RG1 The tool registry and the command line

Process steps; review: person; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| RG1.1 | Registry (trivial) | port | Register every tool once from the manifests, with its purpose. | registry | MF1.2 | C5, DEC-3a | 7 |
| RG1.2 | Command line | port | Generate the se commands from the registry, each with -h. | se command line | RG1.1 | IF4.b, Q20 | 9 |
| RG1.3 | MCP tools (trivial) | port | Generate the MCP tools from the registry. | MCP server | RG1.1 | IF1.a | 15 |
| RG1.4 | Corrected input | feature | Correct input without doubt and report the correction. | input correction | RG1.1 | F33 | 19 |
| RG1.5 | Progress | feature | Report progress for every operation over one second. | progress reports | RG1.1 | Q15 | 20 |
| RG1.6 | The shell's y/N prompt | feature | Ask y/N in the shell as one proof of a person. | confirmation prompt | RG1.2 | F64.b | 20 |
| RG1.7 | Long text from a file | feature | Let every command take long text from a file or standard input. | file and stdin input | RG1.2 | Q3.a | 20 |

### VC1 The Git port

Version control; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| VC1.1 | Git port | port | Narrow the git module to one lean port with a fake. | Git port and fake | MSG1.2, SP10 | IF6.a, DEC28 | 6 |
| VC1.2 | Push with lease | feature | Push with a lease and refuse a stale one. | push with lease | VC1.1 | IF6.a | 13 |
| VC1.3 | No Git outside the port | tool | Find every Git call outside the port. | boundary check | VC1.1 | Q11.f | 17 |
| VC1.4 | New project repository | feature | Create the Git repository and its GitHub remote for a new project. | repository creation | VC1.1, VC3.1 | F4.a, IF6.d | 24 |

### IT1 Items and the warm index

Items; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| IT1.1 | Warm index | feature | Index the project's items at start and keep it on disk. | warm index | HUB1.2, VC1.1 | Q21.a, Q21.c, IF3.a, IF3.b, DEC-4a | 7 |
| IT1.2 | Fresh within a second | feature | Watch files and publish each change within a second. | file watcher | IT1.1 | Q21.d, Q21.e | 18 |
| IT1.3 | Get and put an item | feature | Read and write an item; refuse a writer that is not its owner. | item get and put | IT1.1 | C10 | 8 |
| IT1.4 | Link index | feature | Answer the links to and from an item from the index. | link index | IT1.1 | Q21.b | 10 |
| IT1.5 | Item findings | feature | Report a link to a missing item as an error. | item findings | IT1.4 | F31.e | 18 |

### PG1 The base page

Pages; review: person; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PG1.1 | Page frame | port | Build one self-contained page frame on obs-html. | base page frame | MSG1.2 | IF4.c | 10 |
| PG1.2 | Server first | feature | Ask SE's server first, fall back to the page's own data. | data source switch | PG1.1, MSG1.2 | DEC-2a | 14 |
| PG1.3 | Save in place | feature | Save answers in place, or download where the browser cannot. | save in place | PG1.1, SP5 | DEC-2b, IF5.b | 19 |
| PG1.4 | One style | feature | Render any template as a view in the one style. | view rendering | PG1.1 | IF4.c, F44.c | 12 |
| PG1.5 | Page test kit | tool | Test a page in a real browser with screenshots and server refusals. | page test kit | PG1.1 | IF4.f | 14 |

### SP2 CUE for the process model and the templates

Process steps; review: agent

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| SP2 | CUE spike | spike | Probe CUE for steps with parameters, derived templates and errors. | spike note | - | F43, F44.a, DEC-6a, DEC-8a | 25 |

### SP3 jj beside Git for undo only

Undo; review: agent

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| SP3 | jj spike | spike | Probe jj undo of a commit, a merge and a checkout beside Git. | spike note | - | DEC-4d, Q19.b | 48 |

### SP5 Save in place from a self-contained page

Pages; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| SP5 | Save-in-place spike | spike | Probe File System Access save in place and the download fallback. | spike note | - | DEC-2b | 2 |

### SP8 Notes artifact through the agent

Agent binding; review: agent

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| SP8 | Notes artifact spike | spike | Probe writing, listing and deleting notes in a private artifact through the agent. | spike note | - | IF1.f | 22 |

### SP10 Git inside SE's process

Version control; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| SP10 | Git in process spike | spike | Compare a Go Git library with one kept Git process. | spike note | - | Q21.a, Q2 | 1 |

### SP12 ACP on the person's machine

Agent binding; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| SP12 | Local ACP spike | spike | Run ACP locally and in a project thread; check hooks under ACP. | spike note | - | DEC-3c, DEC-3e | 1 |

### SP11 Push time on a managed machine

Checks; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| SP11 | Push time spike | spike | Time go test and Vale on a managed machine and split the Q2 budgets. | spike note | - | Q21.a, Q2 | 21 |

### VC2 Checkpoints and records

Version control; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| VC2.1 | Checkpoint commit (trivial) | port | Commit a checkpoint with handover trailer and input hashes, own paths only. | checkpoints | VC1.1 | F4.b, DEC-4b, Q19.a | 29 |
| VC2.2 | Resume from the last checkpoint | port | Report the last checkpoint and what follows it at session start. | resume report | VC2.1 | F4.c, DEC-4c | 49 |
| VC2.3 | Push at every gate (trivial) | feature | Push the state at every gate. | gate push | VC2.1, VC1.2 | F4.b | 73 |
| VC2.4 | Decision and change request records | feature | Record decisions and change requests as files at once. | records | VC1.1, IT1.3 | F8.d, F37.a, F37.g | 49 |

### VC3 The host port

Version control; review: agent

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| VC3.1 | Issues through the host port | port | Read issues with ETags and write them once, behind one port. | issue port and fake | VC1.1, SP4 | IF6.b, DEC18 | 23 |
| VC3.2 | Pull requests and releases | port | Open pull requests and publish releases and pages through the port. | pull request and release calls | VC3.1 | IF6.d, F15.f | 50 |
| VC3.3 | Repository and issues kept apart | tool | Check that the repository reads without the issues. | reference check | VC3.1 | IF6.c, IF6.e | 74 |

### IT2 Named values

Items; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| IT2.1 | Name a value and use it | feature | Name a value in any item and show it at every linked use. | named values | IT1.4 | F63.a, F63.b, F63.e | 45 |
| IT2.2 | Changes and guesses | feature | Show a changed value everywhere and mark guesses at each use. | value updates | IT2.1 | F63.c, F63.d | 61 |
| IT2.3 | Derivations | feature | Compute derivations from named values; refuse flow; cache with its inputs. | derivations | IT2.1 | C11.a, C11.b, C11.c, C11.d | 62 |

### IT3 The filter language

Items; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| IT3.1 | Filter parser | feature | Parse words, name: value, and, or, not, brackets, wildcards, regex. | filter parser | - | IF4.e | 27 |
| IT3.2 | Queries over the index | feature | Answer a filter over the index. | item queries | IT3.1, IT1.4 | IF4.e, Q21.b | 32 |

### ST1 Settings

Settings; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| ST1.1 | Resolve with the source (trivial) | port | Resolve each parameter chat over project over default, with its source. | effective settings | MF1.2 | F11.e, DEC-7a, DEC-U13 | 23 |
| ST1.2 | cfg get and cfg set | feature | Get and set settings by key or query, with --batch. | cfg commands | ST1.1, IT3.2 | F11.a, F11.f, F11.g | 38 |
| ST1.3 | Chat overrides that hold | feature | Keep a chat setting after compaction, resume and restart. | chat overrides | ST1.2 | F11.b, F8.e | 72 |
| ST1.4 | Record and reserve changes | feature | Log every change; reserve project changes; require --why for guards. | change records | ST1.2, PS3.1 | F11.c, F11.d, F11.i, Q10 | 48 |
| ST1.5 | se.toml migrated (trivial) | port | Migrate se.toml to se.yaml once. | migration | ST1.1 | DEC-U13 | 72 |
| ST1.6 | Components in se.yaml | feature | Find components on the remotes and pin them in se.yaml. | component list | ST1.1, VC1.1 | F11.h | 48 |
| ST1.7 | Editable mode | feature | Install a component from a local path in editable mode, per clone. | editable installs | ST1.6 | F11.j | 72 |

### PS1 The process model in CUE

Process steps; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PS1.1 | Steps with parameters | feature | Model a step once in CUE and use it with parameters. | step model | SP2, IT1.3 | F43, DEC-6a | 28 |
| PS1.2 | Guidance per step | feature | Tag guidance per step, pinned per use; load only what a step needs. | resolved steps | PS1.1 | F8.a, DEC-6b, DEC-6e | 37 |
| PS1.3 | Chapters 1 to 4 in CUE | content | Port the board's step models of chapters 1 to 4 into CUE. | chapters 1 to 4 | PS1.1 | F43 | 67 |
| PS1.4 | Chapters 5 to 8 in CUE | content | Port the board's step models of chapters 5 to 8 into CUE. | chapters 5 to 8 | PS1.1 | F43 | 67 |

### PS2 Templates with inheritance

Process steps; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PS2.1 | Derived templates | feature | Derive and nest templates in CUE. | template model | SP2 | F44.a, DEC-8a | 28 |
| PS2.2 | Items checked against templates | feature | Check each item's fields and each step's outputs against templates. | template findings | PS2.1, IT1.3 | F44.d, F8.f | 37 |
| PS2.3 | Template versions frozen | feature | Freeze template and step versions when work on an item starts. | frozen versions | PS2.2 | F44.b | 68 |
| PS2.4 | One home per item | feature | Refuse a commit that adds a derived file. | one-home check | PS2.2, VC1.1 | F44.c | 68 |
| PS2.5 | One data language | tool | Find data files in any language other than YAML outside the list. | data language check | PS2.2 | C10 | 68 |
| PS2.6 | Work item template | content | Write the card, design input and design output shapes as templates. | work item template | PS2.1 | F56.b, F56.c | 32 |

### PS3 Guards and verdicts

Process steps; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PS3.1 | Verdict for any actor | feature | Answer a verdict for any actor's action from the block list. | guard verdicts | ST1.1, MSG1.3, LOG1.1 | F51.a, DEC-7f, Q3.a | 25 |
| PS3.2 | Guards as settings | feature | Switch a guard off only by a person, with a reason, logged. | guard switches | PS3.1, ST1.4 | F51.b, F51.c, F51.d, Q10, DEC-U6 | 69 |
| PS3.3 | Tracked pre-push hook | feature | Ask the checks' verdict in a tracked pre-push hook, also by hand. | pre-push hook | PS3.1, CK1.2 | F26.a, F26.d, DEC-7e | 69 |
| PS3.4 | Tools first | feature | Refuse a raw git push and warn when a tool exists. | tool-first rules | PS3.1, RG1.1 | F26.e, F8.b | 69 |
| PS3.5 | Reserved acts | feature | Refuse a reserved act from any actor below the top rung. | rung check | PS3.1 | F64.a, F64.b, F64.c, F64.d | 28 |

### PS4 Foreign projects

Process steps; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PS4.1 | House rules first | port | Read only a foreign project's house rules and follow them. | house rules reader | PS1.2 | F13.a, IF9 | 47 |
| PS4.2 | Advice only | port | Turn every guard into advice where the marker file is missing. | advisory mode | PS4.1, PS3.1 | F13.b, F13.c, F13.d, Q3.b | 70 |

### PS5 Gates

Process steps; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PS5.1 | Gate steps | feature | Model gate preparation, the fresh reviewer and the review rounds. | gate steps | PS1.1 | F61.a, F61.b, F61.c | 37 |
| PS5.2 | Gate verdict | feature | Record the gate verdict as a reserved act. | gate verdict | PS5.1, PS3.5 | F61.d, Q9.b | 47 |
| PS5.3 | Notes before a gate | feature | Refuse to open a gate while a note lacks a disposition. | gate notes check | PS5.1, LN1.4 | F61.e, F61.g, F53.d | 70 |
| PS5.4 | Delta reviews | feature | Give a late change a delta review at each gate it crosses. | delta reviews | PS5.1, CK2.5 | F61.f, F37.e | 70 |
| PS5.5 | Pruning and process followed | feature | Ask the pruning question and fail a gate with a missing output. | gate checks | PS5.1 | F61.h, F61.i | 71 |

### PS6 New project

Process steps; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PS6 | New project | feature | Start a project from a described problem. | project/new | VC1.4, PS1.1 | F4.a | 71 |

### PS7 Chat guidance

Process steps; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PS7 | Ask and lead with the point | content | Write the guidance to ask, not assume, and to lead with the point. | chat guidance | PS1.2 | F8.c, F8.h, Q13 | 71 |

### CK1 Findings and the push rule

Checks; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| CK1.1 | Finding shape | port | Give every check one finding shape with severity and four parts. | findings | MSG1.1, MSG1.2 | Q5.a, Q5.b, Q5.c, Q5.d | 24 |
| CK1.2 | Push verdict | feature | Give the verdict for a tree: dev and release rules. | tree verdict | CK1.1, MSG1.2 | F26.a, F15.e | 26 |
| CK1.3 | Monitors in the daemon | feature | Run monitors in the background and report within a minute. | monitors | CK1.1, IT1.1 | F10.a, DEC-8d | 30 |
| CK1.4 | SE's own machinery | feature | Check SE's machinery at start and before each push; critical first. | machinery check | CK1.3, IN1.6 | F10.b, F10.c | 56 |

### CK2 Trace derived from what exists

Checks; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| CK2.1 | Design branch | port | Trace elements to requirements and code regions to elements. | design trace | IT1.4 | F31.a, DEC-8e | 30 |
| CK2.2 | Test branch | feature | Trace each test to the requirement it verifies. | test trace | CK2.1 | F31.b | 34 |
| CK2.3 | Orphans and sole use | feature | Warn on orphans and list what serves only one requirement. | orphan findings | CK2.2 | F31.c, F31.d | 42 |
| CK2.4 | Backlog clip | feature | Clip a backlogged branch from the trace and the reviews. | clipped trace | CK2.1 | F53.b, F53.c | 42 |
| CK2.5 | Suspects and pruning | feature | Mark the items that trace to a change as suspect. | suspect list | CK2.1 | F37.c, F37.d, F37.f | 42 |
| CK2.6 | Late ideas into chapters | feature | Enter a change request in the earliest chapter it touches. | change request routing | CK2.5, VC2.4 | F37.b | 56 |

### CK3 Test selection on the Go test cache

Checks; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| CK3.1 | Affected tests only | port | Run only affected tests through the Go test cache. | test tool | CK1.1, PR1, MSG1.2 | F29.a, F29.b, DEC-8f, DEC-8g | 31 |
| CK3.2 | Contract shortcut | feature | Treat users as unaffected while contract results hold. | contract shortcut | CK3.1, MSG1.2 | F29.c | 57 |
| CK3.3 | Background runs | feature | Run open tests in the background where settings allow. | background runs | CK3.1, ST1.1 | F29.d | 57 |
| CK3.4 | Affected and flaky tests as errors | feature | Make unpassed affected tests and flaky tests error findings. | test findings | CK3.1, MSG1.2 | F26.b, F26.c | 57 |

### AT1 Acceptance runner and the red run

Checks; review: agent; enabler phase

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| AT1.1 | Case runner | port | Port the case runner of se/tests with its red and can-fail modes. | case runner | MSG1.2, SB1 | F57.b | 11 |
| AT1.2 | Cases from stories and integration tests | tool | Turn story usage blocks and integration tests into runner cases. | generated cases | AT1.1 | F57.b | 13 |
| AT1.3 | The red run | tool | Run every case red that no package has turned green yet. | red run report | AT1.2, AT1.4, PG1.5 | F57.b | 17 |
| AT1.4 | Contract test cases | port | Generate each element's contract tests from contracts.cue as runner cases. | contract test cases | AT1.2 | Q11.b, Q11.c | 15 |
| AT1.5 | Boundary import check | tool | Find each outside-world import beyond the boundary modules. | import check | AT1.2, VC1.3 | Q11.d | 18 |

### CK4 Prose checks

Checks; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| CK4.1 | Prose rules through Vale | feature | Run SE's prose rules a tool can decide through Vale. | prose findings | CK1.1, PR1 | F32.b, F32.d, F32.g, DEC-8c | 43 |
| CK4.2 | Prose review at the end | content | Add one review agent step that reads all prose outputs together. | prose review step | CK4.1, PS1.2 | F32.a, F32.c, F32.e, F32.f | 58 |

### CK5 Release

Checks; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| CK5.1 | Release branch in the background | feature | Merge dev into the release branch locally while work goes on. | release merge | CK1.2, VC1.1 | F15.a | 31 |
| CK5.2 | Release suite | feature | Run suite-only tests and tests without a passing result. | release suite run | CK5.1, CK3.1 | F15.b, C6 | 34 |
| CK5.3 | Full strictness | feature | Run every monitor at full strictness with project settings only. | strict findings | CK5.1, CK1.3 | F15.c, F15.d, Q9.a | 35 |
| CK5.4 | Confirm | feature | Push and tag after the person confirms a clean release. | release confirmation | CK5.2, CK5.3, PS3.5 | F15.e, F1.d | 43 |
| CK5.5 | Release notes | feature | Write release notes with git-cliff. | release notes | CK5.4, PR1 | DEC-9f | 58 |
| CK5.6 | Publish | feature | Publish artifacts and pages beside the development pages. | published release | CK5.4, VC3.2 | F15.f | 58 |

### CK6 Findings in the editor

Checks; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| CK6.1 | Language server | feature | Serve the daemon's findings to editors over the language server protocol. | language server | CK1.1, PS2.2 | F44.e, DEC-8b | 43 |
| CK6.2 | Completion per field | feature | Offer completion for each data field. | field completion | CK6.1 | F44.e | 59 |

### AB1 The harness plugin and the hook client

Agent binding; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| AB1.1 | Harness plugin (trivial) | port | Generate the harness plugin from the registry and register it. | harness plugin | RG1.3 | IF1.g, DEC-3a, DEC-3d | 40 |
| AB1.2 | Hook client (trivial) | port | Turn each hook event into a hub message and a verdict into the answer. | se-hook client | HUB1.2, MSG1.2 | IF1.b, DEC-3b | 22 |
| AB1.3 | Identify at start | feature | Name SE and its documentation in the first message where no status bar shows. | start identification | AB1.2 | F1.b | 52 |
| AB1.4 | Guidance to the agent | feature | Give the agent only the guidance its step needs. | guidance delivery | AB1.2, PS1.2 | IF1.c | 52 |

### AB2 The start port and its ACP adapter

Agent binding; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| AB2.1 | Start port | feature | Start a session for a package with its brief, through adapters best first. | start port and fake | HUB1.2, IS1.3 | C1.e, IF1.d, DEC28 | 30 |
| AB2.2 | ACP adapter | feature | Drive a session over ACP in default mode with its brief. | ACP adapter | AB2.1, SP12 | DEC-3c, DEC19, DEC23 | 40 |
| AB2.3 | Usage and notes from the stream (trivial) | feature | Take usage and notes out of the ACP stream into the log. | stream reader | AB2.2, LOG1.1 | DEC-3e, DEC-10a | 52 |
| AB2.4 | Transcript reader (trivial) | feature | Read times, commands and tokens from the harness transcript. | transcript reader | AB1.2, LOG1.1 | IF1.e | 24 |

### AB3 Fallback adapters

Agent binding; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| AB3.1 | Headless adapter (trivial) | feature | Start a session through the harness's print mode. | headless adapter | AB2.1 | C1.a | 53 |
| AB3.2 | Person adapter | feature | Turn a start into a ticket for a person when no harness runs. | person adapter | AB2.1 | IF5.c | 53 |
| AB3.3 | Second harness | feature | Drive a stand-in harness over ACP; Story 13's harness stays backlogged. | stand-in harness adapter | AB2.2 | Q13 | 53 |

### AB4 Verdicts at the agent's doors

Agent binding; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| AB4.1 | Pre-tool hook asks (trivial) | feature | Ask the hub for a verdict before each tool call. | hook door | AB1.2, PS3.1 | F51.a, DEC-7d | 54 |
| AB4.2 | Permission request asks (trivial) | feature | Ask the hub for a verdict on each ACP permission request. | ACP door | AB2.2, PS3.1 | DEC-7d | 54 |
| AB4.3 | State after a compaction | feature | Restate the session's state after a compaction. | restated state | AB1.2, VC2.2 | F4.c, DEC-7b | 54 |

### AB5 Status bar

Agent binding; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| AB5 | Status bar | feature | Show SE's status row under the prompt, else a start report. | status bar | SP6, WQ1.1 | IF4.a | 55 |

### AB6 Typed commands

Agent binding; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| AB6 | Typed commands | feature | Run a typed /se command before the model and show its result. | typed commands | SP7, RG1.1 | IF4.f, DEC22 | 55 |

### AB7 Notes artifact port

Agent binding; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| AB7 | Notes artifact port | feature | Write, list and delete notes in the project's private notes artifact. | notes artifact port | SP8, HUB1.2, MSG1.2 | IF1.f | 23 |

### PG2 Template forms

Pages; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PG2.1 | Widgets per field type | feature | Build one form widget per template field type. | form widgets | PG1.4, PS2.1 | DEC-2c | 36 |
| PG2.2 | Returned form checked | feature | Read a returned form back and check it against its template. | form reader | PG2.1, PS2.2 | IF5.b | 46 |
| PG2.3 | Template form page | page | Design and build the template form page. | template form page | PG2.2, PG1.5 | IF4.c, IF5.b | 65 |

### PG3 Share for review

Pages; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PG3.1 | Review copy | feature | Export a document as one offline HTML review copy. | review copy | PG1.1 | F59.a, IF5.a | 36 |
| PG3.2 | Comments in the file | feature | Let a colleague comment in the file with only a browser. | in-file comments | PG3.1 | F59.b, DEC-2d | 46 |
| PG3.3 | Comments brought back | feature | Put each returned comment at its place, from several copies. | comment import | PG3.2 | F59.c, F59.d | 65 |

### PG4 Reserved acts on a page

Pages; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PG4 | Confirm on a page | feature | Confirm a reserved act on a page as proof of a person. | page confirmation | PG1.2, PS3.5 | F56.e, DEC-7c, DEC-U15, Q9.b | 46 |

### PG5 Cockpit frame

Pages; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PG5 | Cockpit frame | page | Design and build the cockpit frame: views, navigation, filter box. | cockpit frame page | PG1.5, IT3.2 | IF4.c, IF4.e | 47 |

### WQ6 The cockpit's queue view

Work queue; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| WQ6 | Queue view | page | Design and build the queue view: your queue, buffer, work in progress. | queue view | PG5, WQ5.1 | F56.a, F57.c, DEC-2e | 78 |

### PG6 Cockpit plan view

Pages; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PG6 | Plan view | page | Design and build the plan view with its bless and backlogging. | plan view | PG5, WQ7.1 | F57.a, F57.b, F53.a | 66 |

### PG7 Cockpit progress map

Pages; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PG7 | Progress map | page | Design and build the progress map with streams and projections. | progress map | PG5, PL1.4 | F58.a, F58.b | 66 |

### PG8 Cockpit process view

Pages; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PG8 | Process view | page | Design and build the process view with step states and gates. | process view | PG5, PS5.2, WQ1.1 | F61.d, F7.b | 66 |

### PG9 Cockpit trace view

Pages; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PG9 | Trace view | page | Design and build the trace view. | trace view | PG5, CK2.3 | F31.a, F31.c | 67 |

### PG10 Cockpit settings view

Pages; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PG10 | Settings view | page | Design and build the settings view with project changes. | settings view | PG5, ST1.4 | F11.a, F11.f | 63 |

### PG11 Work item page

Pages; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PG11 | Work item page | page | Design and build the work item page in all its states. | work item page | PG1.5, PS2.6, WQ5.4 | F56.b, F56.c, F56.d, F57.i | 63 |

### PG12 Retro report page

Pages; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PG12 | Retro report page | page | Design and build the retro report page with Accept per proposal. | retro report page | PG1.5, LN2.4 | F22.b, F22.e | 64 |

### PG13 Benchmark ask page

Pages; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PG13 | Benchmark ask page | page | Design and build the benchmark ask with its recommendation. | benchmark ask page | PG1.5, BM1.2, MSG1.2 | F55.a | 64 |

### PG14 Release confirmation page

Pages; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PG14 | Release confirmation page | page | Design and build the release confirmation page. | release confirmation page | PG4, CK5.4 | F15.e | 64 |

### PG15 Documentation pages

Pages; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| PG15 | Documentation pages | page | Design and build the documentation pages on the base template. | documentation pages | PG1.4, EX1.1 | IF4.c, Q4.b | 65 |

### WQ1 Step states and what next

Work queue; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| WQ1.1 | Step states | port | Derive green, unknown and out of date from input hashes. | step states | PS1.1, VC2.1 | F7.b, F4.f, DEC-6c | 33 |
| WQ1.2 | What next | port | Answer the earliest out-of-date step, or done, without changing state. | next answer | WQ1.1 | F7.a, F7.f | 38 |
| WQ1.3 | By role and from the flow | feature | Answer per role, from the flow where one runs. | role answers | WQ1.2 | F7.c, F7.d, DEC-6d | 50 |
| WQ1.4 | The one thing | feature | End every answer with the one decision needed, or none. | one-thing line | WQ1.2 | F7.e | 74 |
| WQ1.5 | Recover | feature | Name what broke and go back on the person's yes. | recovery | WQ1.1, VC2.1 | F4.e | 74 |

### WQ2 The plan in GitHub issues

Work queue; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| WQ2.1 | Plan from the issues (trivial) | feature | Read the packages, links and assignees of an iteration. | plan reader | VC3.1, IS1.1 | IF6.b, DEC-9d | 26 |
| WQ2.2 | Output into the issue (trivial) | feature | Write design input and output into the issue body once. | issue body writer | WQ2.1, PS2.6 | IF6.b | 39 |
| WQ2.3 | Only SE closes (trivial) | feature | Close an issue only after its pull request merged. | close rule | WQ2.1, PS3.1 | IF6.b | 75 |

### WQ3 The dispatcher

Work queue; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| WQ3.1 | Start ready packages | feature | Send a start for each ready package, deterministically. | dispatcher | WQ2.1, AB2.1 | C1.a, DEC-9e | 39 |
| WQ3.2 | Buffer marks | feature | Start workers at the low mark; stop them above the high mark. | buffer control | WQ3.1, WQ5.1 | F57.c, C1.d | 50 |
| WQ3.3 | Front choice | feature | Send the next worker to the front with fewer items waiting. | front choice | WQ3.2 | F57.c | 75 |
| WQ3.4 | Cap outside the flow | feature | Keep the worker cap outside the flow. | cap | WQ3.1, ST1.1 | C1.d | 75 |
| WQ3.5 | One taker | feature | Let one taker own a package; refuse a second take. | take rule | WQ3.1 | F57.d, IF5.c | 76 |

### WQ4 Workers push their own package

Work queue; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| WQ4.1 | Claim by branch (trivial) | feature | Claim a package by pushing its branch. | claims | VC1.2 | DEC-9c | 39 |
| WQ4.2 | Merge | feature | Merge dev, gate the merged tree, push with lease or retry. | package push | WQ4.1, CK1.2, CK3.1 | C1.b, C13, DEC-9a, DEC26 | 51 |
| WQ4.3 | Pull request for the package (trivial) | feature | Open a pull request naming the issue without a closing keyword. | package pull request | WQ4.2, VC3.2 | C1.b | 76 |

### WQ5 Bless and the person's queue

Work queue; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| WQ5.1 | The person's queue | feature | List waiting items in plan order once their checks pass. | person's queue | WQ2.1, DI1.1 | F56.a, DEC21 | 29 |
| WQ5.2 | Input bless | feature | Freeze the design input on the person's bless. | input bless | WQ5.1, PS3.5 | F56.b | 33 |
| WQ5.3 | Output bless | feature | Bind the output bless to its content hash; refuse it while tests fail. | output bless | WQ5.2, DI1.2 | F56.c, DEC-9b | 40 |
| WQ5.4 | Send back | feature | Send a tab back with a note and count the round. | send back | WQ5.3 | F56.d | 51 |
| WQ5.5 | Bless through the merge | feature | Keep a bless through an unchanged merge; lapse it otherwise. | merge rule | WQ5.3, WQ4.2 | F56.f | 76 |
| WQ5.6 | Fix to a later package | feature | Attach a fix as an open point of a later package. | forwarded fix | WQ5.3 | F57.e | 77 |
| WQ5.7 | Change travels | feature | Send dependants back; align trivial changes; note broken designs. | change travel | WQ5.4 | F57.i | 77 |
| WQ5.8 | Trivial package | feature | Take a trivial package from the plan to the merge under the plan bless. | trivial package rule | WQ5.2, PL1.1 | F56.g | 77 |

### WQ7 The flow

Work queue; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| WQ7.1 | Red first | feature | Refuse a build start before plan and tests are blessed. | red-first rule | WQ2.1, PS3.5 | F57.b | 51 |
| WQ7.2 | Green points | feature | Check the build against the architecture at each green point. | green point check | WQ7.1, CK2.1 | F57.f | 78 |
| WQ7.3 | Offer per role | feature | Offer the flow's waiting actions per role through one interface. | flow offer | WQ1.3 | F57.g | 78 |
| WQ7.4 | Backlog and unbacklog | feature | Backlog an item as a reserved act; unbacklog it later. | backlog acts | PS3.5, CK2.4 | F53.a, F53.e | 79 |
| WQ7.5 | Streams and sync points | feature | Run streams inside chapter 7 and wait at sync points. | streams | PL1.2 | F58.a, F58.c | 79 |
| WQ7.6 | se status | feature | Show findings and work state in the shell without an agent. | se status | WQ1.1, CK1.3 | F10.a, F4.d | 79 |
| WQ7.7 | Escalate and stay free to talk | feature | Send what a worker cannot do to the SE agent; answer within a minute. | escalation | WQ3.1 | C1.c, C1.f | 80 |

### LN1 Notes and the field report

Learn; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| LN1.1 | Capture a note | feature | Record a note with its source and return to the work. | note capture | LOG1.3, MSG1.2 | F54.a, F8.e | 22 |
| LN1.2 | Notes artifact or local files | feature | Keep notes in the notes artifact, else in local files. | note store choice | LN1.1, AB7, MSG1.2 | F54.b, DEC20 | 25 |
| LN1.3 | Field report | feature | Map each note of a done worker to a finding or close it. | field report | LN1.2, PC1 | F54.c, DEC-10b | 35 |
| LN1.4 | Collectors | feature | Collect open notes at a gate and a retro; delete what was collected. | note collectors | LN1.2, MSG1.2 | F54.c, IF1.f | 27 |
| LN1.5 | Scripts committed | feature | Commit each ad hoc script with its output and name it. | script record | LN1.3 | F54.e | 45 |

### LN2 The retro

Learn; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| LN2.1 | Measure from the logs (trivial) | port | Extract each step's time, commands and tokens from the logs. | step measures | LOG1.2, AB2.4, MSG1.2 | F22.a, DEC-10e | 27 |
| LN2.2 | Retro report | feature | Report where time went, repeats, overrides and RAID that came true. | retro report | LN2.1, LN1.4, MSG1.2 | F22.b, F22.c, F22.h, F57.h | 32 |
| LN2.3 | Proposals | feature | Propose a tool or change for the costliest and repeated steps. | proposals | LN2.2 | F22.d | 36 |
| LN2.4 | Accept and build | feature | Turn an accepted proposal into a work item. | accepted proposals | LN2.3, WQ2.2 | F22.e, DEC-10f | 45 |
| LN2.5 | Tidy | feature | Remove leftover branches and pull requests of pushed or dropped work. | tidy | LN2.2, VC3.2 | F22.f | 62 |
| LN2.6 | Overhaul first | feature | Run a due overhaul first, with the sunset review. | overhaul | LN2.2, BM1.2 | F22.g | 62 |
| LN2.7 | Scripts at the retro | feature | List each ad hoc script for promotion, freezing or dropping. | script dispositions | LN2.2, LN1.5 | F22.i | 63 |

### IN1 Installation

Installation; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| IN1.1 | RUNME for every shell | port | Keep RUNME one file for cmd, PowerShell and sh. | RUNME | - | C14, F1.a, Q12 | 26 |
| IN1.2 | Dependencies from official sources | port | Install every dependency through winget or apt, PowerShell 7 included. | dependency install | IN1.1 | IF2.a, Q7, Q2, IF10 | 31 |
| IN1.3 | Later runs | feature | Skip installed dependencies silently; upgrade after confirmation. | later runs | IN1.2 | F1.c, IF2.b | 35 |
| IN1.4 | Untested systems | feature | Warn at start on a system the release was not tested on. | system warning | IN1.1 | F1.d | 60 |
| IN1.5 | Updates and downgrades | feature | Announce new versions; update only on setup upgrade; warn before a downgrade. | update rules | IN1.3 | F1.e | 60 |
| IN1.6 | Project version and replay | port | Record the project's SE version and replay template changes on yes. | version record and replay | IN1.3, PS2.1, MSG1.2 | Q6, DEC-4e, F4.d | 44 |
| IN1.7 | Uninstall | feature | Remove what no other program uses and name each leftover. | uninstall | IN1.2, AB1.1 | F17.a, F17.b, F17.c, IF2.c | 61 |
| IN1.8 | Components | feature | Install, remove, list, repair and upgrade components. | component setup | IN1.3, ST1.6 | Q17.a, Q17.b, Q17.c | 61 |

### TL1 Side tools callable as se tool

Installation; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| TL1.1 | se tool from any folder | tool | Build a side tool from source on first call, from any folder. | se tool | RG1.2 | F62.a, F62.c | 29 |
| TL1.2 | Standalone and declared systems | tool | Run a tool without a session and name its systems elsewhere. | tool rules | TL1.1 | F62.b, F62.d | 33 |

### TL2 Call listener

Call listener; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| TL2.1 | Call listener as a side tool | port | Move the call listener into tools, declared Windows only. | call listener tool | TL1.2 | F60.b, F60.d, IF8.a | 38 |
| TL2.2 | Call microphone | feature | Offer one device with both sides; restore every default. | call microphone | TL2.1 | F60.a, F60.c, IF8.b | 49 |
| TL2.3 | Control and work-in | feature | Start and stop from the editor; map what was said to open items. | call control | TL2.2 | F60.e, F60.f | 73 |

### UN1 Undo

Undo; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| UN1 | Undo as a side tool | tool | Go one step back through jj's operation log, locally. | se tool undo | SP3, TL1.1 | F4.e, Q19.b, DEC-4d | 73 |

### CP1 Cockpit

Work queue; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| CP1 | Cockpit as one HTML file on GitHub | tool | Show the person's three queues from GitHub issues and write their answers back. | cockpit page | SP4, SP5 | DEC-U43, DEC-U27, IF6.b, IF4.f | 59 |

### EX1 Help

Help; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| EX1.1 | One help | port | Answer from the manifests' help entries and name the command. | se help | MF1.2, RG1.2 | F8.g, DEC-6f, DEC-U1 | 44 |
| EX1.2 | Resolved values with source | feature | Show how a value resolves, with its source. | resolution answers | EX1.1, ST1.1 | F8.g | 60 |

### BM1 Benchmark

Benchmark; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| BM1.1 | Replay | tool | Replay recorded sessions through SE's hooks and checks. | replay | LOG1.2, AB1.2, MSG1.2 | DEC-10g, DEC-U12, Q1 | 34 |
| BM1.2 | Runs on a yes | tool | Run with and without SE on a yes; keep the history. | benchmark runs | BM1.1, MSG1.2 | F55.a, F55.b, F55.c, IF7.a, IF7.b, DEC19 | 41 |
| BM1.3 | Fault stop and hub off | tool | Stop after repeated harness faults; run with the hub off too. | run guards | BM1.2, HUB1.3 | F55.d, F55.e | 56 |

### DOC1 Documentation

Help; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| DOC1.1 | README | content | Keep the README on one A4 page with the install line. | README | IN1.1 | Q4.a, IF4.d | 44 |
| DOC1.2 | Learning path | content | Give a newcomer a path to a running session. | learning path | DOC1.1 | Q4.b | 59 |

### BD1 The board into the repository

Items; review: person

| ID | Title | Kind | Do | Out | In | Serves | Round |
|---|---|---|---|---|---|---|---|
| BD1.1 | Requirements as items (trivial) | content | Move the requirements table into requirement items. | requirement items | IT1.3 | F31.a | 41 |
| BD1.2 | RAID as items (trivial) | content | Move the RAID log into RAID items. | RAID items | IT1.3 | F22.c | 41 |
| BD1.3 | Board views covered | tool | Check that every board view has a page, then hand the board over. | board coverage list | BD1.1, BD1.2, PG5 | Q20 | 55 |

