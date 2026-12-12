**K1 Install and life cycle**

| Id | Function | In | Out | Requirements |
|---|---|---|---|---|
| f01 | Install dependencies | install-cmd, package, release-pkg, yes | installation, upgrade-list, install-report | F1.a, F1.c, IF2, C14, Q7, Q12 |
| f02 | Move version | release-pkg, installation, repo, yes | update-offer, installation, repo | F1.e, Q6 |
| f03 | Self-test system | os-facts, installation | selftest-finding | F1.d, IF10 |
| f05 | Remove installation | uninstall-cmd, installation | leftovers | F17 |
| f47 | Build side tool | tool-call, installation, os-facts | tool-binary | F62 |

**K2 Session binding**

| Id | Function | In | Out | Requirements |
|---|---|---|---|---|
| f04 | Identify agent | session-event, installation | identity | F1.b, IF1 |
| f48 | Serve command line | cli, installation | action, ask-next, question, settings-cmd | IF4.b, Q20 |
| f25 | Correct tool input | raw-input | correction | F33 |

**K3 Project state**

| Id | Function | In | Out | Requirements |
|---|---|---|---|---|
| f08 | Create project | problem | repo | F4.a, IF6 |
| f09 | Derive state | repo, session-event, handover, suspects | state | F4.c, F4.d, F4.f, F7.b |
| f10 | Record work | session-event, change, repo | repo, handover, pushed | F4.b, F8.d, F8.e, IF6 |
| f11 | Recover work | state, repo, yes | broken, repo | F4.e, Q19 |

**K4 Step resolution**

| Id | Function | In | Out | Requirements |
|---|---|---|---|---|
| f06 | Detect mode | repo, foreign-repo | mode | F13 |
| f07 | Read house rules | foreign-repo, mode | house-rules | F13.a, F13.c, IF9 |
| f12 | Propose next action | ask-next, state, plan, settings | next | F7 |
| f13 | Resolve step | repo, installation, settings, state, house-rules | step-ctx | F8.a, F8.b, F43, F44.b |

**K5 Settings and explain**

| Id | Function | In | Out | Requirements |
|---|---|---|---|---|
| f14 | Change settings | settings-cmd, verdict | repo, op-log | F11.a, F11.c, F11.d, F11.g |
| f15 | Resolve settings | repo, installation, session-event | settings, settings-shown | F11.b, F11.e, F11.f, F11.h |
| f16 | Explain | question, installation, settings, repo | explanation | F8.g |

**K6 Item model**

| Id | Function | In | Out | Requirements |
|---|---|---|---|---|
| f17 | Check items | change, repo, installation | findings | F8.f, F44.a, F44.c, F44.d, F44.e, F31.e, F63.e |
| f18 | Resolve named values | repo, value-def | value-view, suspects, repo | F63 |
| f41 | Render pages | repo, installation | pages, form-out | IF4.c, IF5.b, F44.c |
| f42 | Read form answers | form-back, repo | repo, findings | IF5.b, F44.d |

**K7 Checks and guards**

| Id | Function | In | Out | Requirements |
|---|---|---|---|---|
| f19 | Report findings | findings, settings, selftest-finding | findings-out, op-log | F10.a, F10.c, Q5, Q14 |
| f20 | Check machinery | installation, repo, session-event | findings | F10.b |
| f21 | Guard actions | action, findings, settings, override, mode, house-rules | verdict, op-log | F8.b, F26.a, F26.d, F51, F64, Q3 |
| f24 | Check prose | prose, settings | findings | F32 |

**K8 Trace and tests**

| Id | Function | In | Out | Requirements |
|---|---|---|---|---|
| f22 | Trace items | repo | trace, findings | F31 |
| f23 | Select and run tests | test-ask, change, trace, settings | test-results, findings | F26.b, F26.c, F29 |
| f26 | Enter late idea | idea, trace, repo | suspects, repo | F37 |
| f27 | Backlog items | backlog-mark, verdict, trace | trace, repo | F53 |

**K9 Inner loop**

| Id | Function | In | Out | Requirements |
|---|---|---|---|---|
| f33 | Queue work items | plan, state, test-results | queue | F56.a |
| f34 | Take bless | bless, output, verdict | frozen-input, repo | F56.b, F56.c, F56.d, F56.e |
| f37 | Land packages | package-branch, frozen-input, test-results, verdict | landed, output, repo | F56.c, F56.f, F57.e, F57.f |

**K10 Flow**

| Id | Function | In | Out | Requirements |
|---|---|---|---|---|
| f35 | Cut work packages | architecture, repo | plan | F57.a, F57.b, F58.a, F58.b |
| f36 | Dispatch packages | plan, queue, settings | assignment | F57.c, F57.d, F57.g, F58.c, C1 |

**K11 Release**

| Id | Function | In | Out | Requirements |
|---|---|---|---|---|
| f38 | Release | release-ask, landed, test-results, findings | release | F15 |

**K12 Learning**

| Id | Function | In | Out | Requirements |
|---|---|---|---|---|
| f28 | Keep notes | note, session-event | notes | F54.a, F54.b |
| f29 | Write field report | notes, session-event | field-report | F54.c, F54.d |
| f30 | Run retro | retro-ask, op-log, notes, field-report, repo | retro-report, proposals, bench-ask | F22 |
| f31 | Build accepted tool | yes, proposals | installation | F22.e, C5 |
| f32 | Benchmark version | bench-run, yes, installation, bench-history | bench-history, bench-ask | F55, IF7, Q1 |

**K13 Exchange with colleagues**

| Id | Function | In | Out | Requirements |
|---|---|---|---|---|
| f39 | Export for review | repo | review-out | F59.a, IF5.a |
| f40 | Bring back comments | review-file, repo | comments, repo | F59.c, F59.d |

**K14 Gates**

| Id | Function | In | Out | Requirements |
|---|---|---|---|---|
| f45 | Review gate | chapter-export, gate-verdict | gate-report, repo | F61 |
| f46 | Export chapter | repo | chapter-export | F61.b |

**K15 Call listener**

| Id | Function | In | Out | Requirements |
|---|---|---|---|---|
| f43 | Route call audio | audio | call-device | F60.a, F60.b, F60.c, F60.d, IF8 |
| f44 | Map call to items | call-text, repo | call-proposals | F60.f |

**Flows**

| Flow | Kind | Type | Outside end |
|---|---|---|---|
| install-cmd | S | install line, optional version | from person |
| uninstall-cmd | S | uninstall command | from person |
| package | A | package from an official source | from packages |
| release-pkg | A | SE release, tagged, with its version | from host |
| yes | S | the person's yes or no on a named list | from person |
| install-report | S | message: done, or cause and remedy | to person |
| installation | T | installed SE: binary, components, versioned |  |
| upgrade-list | S | list of dependencies to upgrade | to person |
| update-offer | S | message: newer version, what changes | to person |
| leftovers | S | list: what could not be removed, how to remove it | to person |
| os-facts | S | system name, version, architecture, shell | from os |
| selftest-finding | S | finding: info on pass, warning per failed test |  |
| session-event | S | session start, resume, compaction, end | from agent |
| identity | S | message: SE agent, where the documentation is | to agent |
| repo | T | project repository: items, templates, process, settings, event log, history |  |
| foreign-repo | A | a repository without SE's marker file | from foreign |
| mode | S | project mode: SE or foreign |  |
| house-rules | A | house rules read from agent files, guides, code and history |  |
| problem | S | the person's words describing a new problem | from person |
| state | S | project state, derived in memory: steps green, unknown or out of date; open work; version |  |
| handover | A | handover note |  |
| broken | S | what broke and the last good state | to person |
| ask-next | S | question: what next, with the caller's role | from person |
| next | S | answer: the one action, item, what is missing, tool; whether the person is needed | to person |
| step-ctx | A | the resolved step: guidance, tools, parameters, template versions | to agent |
| settings-cmd | S | settings command with scope and reason | from person |
| settings | S | effective settings: value and source per setting |  |
| settings-shown | S | settings that differ from their default, with scope | to person |
| question | S | question: what, why, which term, where from | from person |
| explanation | S | answer with its source and a link | to person |
| action | S | an agent's or a person's intended action: command, file write, push | from agent |
| verdict | S | allow, warn, or refuse with cause, expectation, remedy |  |
| override | S | a person's override of one guard or all | from person |
| op-log | T | operation log: operations, findings, overrides, with timestamps |  |
| change | S | a changed set of files | from agent |
| findings | S | findings with severity, cause, expectation, remedy, link |  |
| findings-out | S | findings delivered to the agent, or to the command line | to agent |
| trace | S | trace graph: requirement to design, code and tests; orphans; sole use |  |
| test-ask | S | tests an agent asks to run | from agent |
| test-results | A | test results for their inputs |  |
| prose | A | prose outputs of a step | from agent |
| raw-input | S | tool input with a fault that has one sure correction | from agent |
| correction | S | the correction made, reported with the next answer | to agent |
| idea | S | a late idea and the chapter it belongs to | from person |
| suspects | S | later items marked suspect |  |
| backlog-mark | S | backlog mark with a reason | from person |
| note | S | an observation to keep | from person |
| notes | T | session notes, private |  |
| field-report | A | field report: findings, each note mapped or closed, after the private check |  |
| retro-ask | S | the person's ask for a retro, or the retro interval | from person |
| retro-report | A | retro report: time per step, repeats, misses, overrides, RAID entries that came true | to person |
| proposals | S | proposed tools, guidance changes, switch-offs | to person |
| bench-run | S | benchmark tasks, harness and settings | from suite |
| bench-history | T | benchmark history, the one owner of its numbers |  |
| bench-ask | S | message: run or skip the benchmark, with reasons | to person |
| queue | S | items waiting for the person, in the plan's order | to person |
| bless | S | the person's bless or send-back with a note | from person |
| frozen-input | A | frozen design input of a work item |  |
| output | A | a work item's output with its test evidence and deviations |  |
| architecture | A | the blessed architecture | from person |
| plan | A | plan: work packages, streams, sync points, acceptance tests, estimates |  |
| assignment | S | a package taken by one taker | to agent |
| package-branch | A | a package's branch from a taker | from agent |
| landed | A | work on the dev branch |  |
| release-ask | S | the person's release start and confirmation | from person |
| release | A | release branch pushed and tagged; published artifacts and pages | to host |
| review-file | A | self-contained HTML file with the document, and comments when it returns | from colleague |
| review-out | A | self-contained HTML file for review | to colleague |
| form-out | A | HTML form of a template, offline | to colleague |
| form-back | A | the saved HTML form with answers | from colleague |
| comments | S | comments whose place is lost, with the nearest place | to person |
| audio | S | call audio: microphone and playback | from call |
| call-device | S | one recording device carrying both sides | to person |
| call-text | A | call transcript from a dictation app | from person |
| call-proposals | S | proposed answers mapped to open items | to person |
| chapter-export | A | a chapter exported with its method |  |
| gate-report | A | gate report: findings and notes for later chapters | to person |
| gate-verdict | S | the person's verdict | from person |
| tool-call | S | a call of se or se tool <name> | from person |
| tool-binary | A | a side tool built from its source | to person |
| value-def | S | a named value: value, unit, guess mark | from person |
| value-view | S | a document shown with current values and their links | to person |
| pages | A | HTML pages on one base template: views and forms | to person |
| cli | S | a command of the command line | from person |
| pushed | A | the project pushed to its remote | to host |
