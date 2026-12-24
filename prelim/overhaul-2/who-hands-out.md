# Who hands out the work: the words say what you get

**Bottom line.** The requirements, stories and use cases no longer say that SE itself hands out the work and keeps the plan. A tool of its own, the flow,
does that today. The new sentences say what you get, and not which part does it. No facet goes, and each keeps its letter. What you can do:
answer the question about the ten integration tests below. Without an answer they stay as they are.

This is the work of the open issue #2962, "The requirements of the flow name what se-flow does". It says that se-flow plans, starts, checks and
merges the issues now, and that the requirements of SE still describe the older way. So a check against them gives the wrong answer. It asks for
the rule of se-flow in each requirement. You decided otherwise: "We don't have to be too specific." So the new sentences name no rule of se-flow.

## What stays a promise

| Place | Promise |
|---|---|
| C1.b | What goes into the dev branch was merged and tested first. No agent closes an issue |
| C1.f | You get an answer within 1 minute while others work |
| F56.e | Only you bless |
| F57.b | The tests are red before a build starts |
| F57.h | Measured times stay in the local log, never in the repository or an issue |

That the flow can also be used alone stands in one place: the usage of story 11, which points to story 16.

## What is no longer promised, in short

- The marks of 5 and 10 items, and the number of workers that follows them. Now: while too much waits for you, no new design starts.
- One bless for the whole plan, with every acceptance test red. Now: each design has its bless, with its tests, or goes by your rule.
- The mark "trivial" in the plan. Now: boilerplate goes in by a rule that you set.
- That an architecture is cut and scheduled by SE, with the risky packages first.

## Question: the ten integration tests that promise more

`ch6/i2/integration.yaml` has ten tests that still name a dispatcher, the marks or a bless of the plan. None of them is built, and none is changed here.

| Test | Facet | What it promises beyond the new words |
|---|---|---|
| IT1 | C1.a | A dispatcher asks for one session for each ready package, with the same asks in each run and no call of a model |
| IT2 | C1.d | Workers stop one by one above 10 waiting items, until none runs |
| IT13 | F57.c | The marks 5 and 10, a worker more or less at each, and the front that a new worker goes to |
| IT14 | F57.a | One act cuts the architecture. The packages serve every requirement and have no time estimate |
| IT15 | F57.b | A bless of the whole plan opens the build, with every acceptance and integration test red |
| IT16 | F57.d | A message of SE names the taker. A cloud worker and a local session are two kinds of taker |
| IT18 | F57.i | Nothing: the facet still says it. The flow would have to pass it, and not SE |
| IT19 | F58.a | A plan of step 6.7 that refuses a stream past its gate. The facet still says it |
| IT25 | IF5.c | Nothing: the facet still says it. The flow would have to pass it, and not SE |
| IT26 | IF6.b | The dispatcher reads the plan, and the cockpit draws the issue as HTML |

**Do these ten go to the flow tool, with the words of the facets, or do they go?** My proposal: IT16, IT18, IT19, IT25 and IT26 move to the tests of the flow,
with the new words. IT1, IT2, IT13, IT14 and IT15 go. A no to that keeps them on the list of what is not built.

The plan of the build (`ch6/i2/packages.yaml`) and the records keep their words: they say what was decided then.

## Each place, now and new

### requirements/C1.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| statement | SE shall run its work through the SE agent the person talks to and the workers, reviewers and researchers SE starts. Each runs at its default rung of autonomy (F64). Dispatching and merging are mechanical: | SE shall give the person one agent to talk to, while other agents do the work in sessions of their own. Each runs at its default rung of autonomy (F64): | That SE starts the agents, and the three kinds of them |
| a | the dispatcher, a deterministic part of SE and no agent, starts a fresh worker for each ready package. | each ready package gets a fresh agent. The person does not hand it out. | That a part of SE does it, and no agent |
| b | when a worker thinks its package is done, it opens a pull request into the dev branch. The pull request names the package's issue without a closing keyword. Its SE program merges the package onto the dev branch, runs the local quality gate on the merged result and pushes that tested commit. Git refuses the push when the dev branch has moved; the program then merges and tests again. GitHub marks the pull request merged, and SE closes the issue. Merging needs no central SE running. | a finished package goes into the dev branch by a pull request, which names its issue without a closing keyword. The package is merged with the dev branch first, and the tests run on the merged result. Only a tested result goes in. When the dev branch has moved, the package is merged and tested again. The issue closes after the merge, and no agent closes one. | That a program of SE merges, on the worker's machine |
| b, pass | two workers merge at once; one merge is refused and that worker merges after a fresh merge and a retest. | two packages merge at once; one merge is refused, and that package goes in after a fresh merge and a retest. | - |
| c | what a worker cannot do goes to the SE agent, by field report or message. Where it needs one repository's whole context, SE starts a fresh session scoped to that repository. | what an agent cannot do comes back with its reason, and the person hears of it where they must decide. Work that needs the context of one whole repository gets a session of its own there. | That it goes to the agent of the person, by field report or message |
| d | outside the flow, at most as many workers at a time as a setting allows (default 1). Inside the flow (F57), there is no fixed number: the buffer (F57.c) sets it, so the person's pace is the throttle. With nothing to do, no worker starts; when the person stops reviewing, the workers finish their work and stop. | outside the flow (F57), at most as many workers at a time as a setting allows (default 1). Inside the flow, the pace of the person sets how much new work starts (F57.c). With nothing to do, no worker starts. | That the flow has no fixed number of workers, and that all of them stop when the person stops |
| d, pass | Inside the flow, the number of workers follows F57.c and falls to none while the person reviews nothing | Inside the flow, no new design starts while too much waits for the person (F57.c). With nothing to do, no worker starts | - |
| e | delegated work runs in sessions SE starts and the person can watch, never as sub-agents. | delegated work runs in sessions that the person can watch, never as sub-agents. | That SE starts the sessions |
| why | One agent to talk to; mechanical parts dispatch and merge; each session holds only its own scope | One agent to talk to; nobody hands out work by hand; each session holds only its own scope | - |
| adds | One agent to talk to, mechanical dispatch, workers merge their own packages, child sessions only. The person's pace sets the number of workers in the flow. An answer within 1 minute* | One agent to talk to, a fresh agent for each ready package, a tested merge, sessions that the person can watch. The person's pace sets how much new work starts. An answer within 1 minute* | - |

### requirements/F56.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| statement | SE shall bring each work item to the person twice, through one queue that waits for the person: | SE shall let the person steer each work item at two points, in one queue that waits for the person: | - |
| a | SE lists the items that wait for the person. The list has the items of most value first (the open work that waits on them), the plan's order after. | one list shows the items that wait for the person. The items of most value come first (the open work that waits on them), the plan's order after. | - |
| b | and blesses. SE freezes the design input. | and blesses. The design input is then frozen. | - |
| c | SE shows the output with the evidence of its own test run and each deviation from the frozen input. While that test run fails, SE refuses the bless and says why. On the bless, SE merges the work into the dev branch (C1.b). | the person sees the output with the evidence of a separate test run and each deviation from the frozen input. While that test run fails, the bless is refused, and the person sees why. After the bless, the work goes into the dev branch (C1.b). | That the test run and the merge are SE's own |
| d | the person sends a tab back with a note. SE reworks it and counts a round (Q1). | the person sends a tab back with a note. The tab is reworked, and the round is counted (Q1). | - |
| e | blessing is a reserved act (F64). A trivial work package (g) gets no bless of its own: the person's bless of the plan covers it, so no agent blesses. | blessing is a reserved act (F64): only the person blesses. A trivial work package (g) gets no bless of its own: it goes by the rule of the person, so no agent blesses. | That a bless of the plan covers trivial packages |
| g | the plan may mark a work package as trivial. A trivial package is boilerplate: it meets the person nowhere (no page, no command, no message) and uses only fixed contracts. The person's bless of the plan (F57.b) covers both its tabs. Its agent freezes the design input and builds the output, and SE merges it when SE's own test run passes. When the work needs a decision or changes an interface, the mark lapses and the item joins the queue. The person may open any trivial package and send it back (d). | a trivial package is boilerplate: it meets the person nowhere (no page, no command, no message) and uses only fixed contracts. It goes in without a bless of its own, by a rule that the person sets, once a separate test run passes. When the work needs a decision or changes an interface, the item joins the queue. The person may open any trivial package and send it back (d). | The mark in the plan, and the bless of the plan over both tabs |
| g, pass | a trivial package merges without the queue once SE's test run passes. One that needs a decision loses the mark and joins the queue. A mark on a page package is refused | a trivial package goes in without the queue once its separate test run passes. One that needs a decision joins the queue. One that changes a page is not trivial | - |
| why | only boilerplate that the plan marks trivial merges without a bless of its own | only boilerplate goes in without a bless of its own, by the person's rule | - |
| adds | Trivial packages are under the plan bless | Trivial packages go by the person's rule | - |

### requirements/F57.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| statement | SE shall build what the person blessed while the person designs what comes next: | SE shall let the person design what comes next while agents build what the person blessed: | - |
| a | after the architecture is blessed, SE cuts it into work packages and schedules them in the plan. | a blessed architecture becomes work packages, each with its place in the plan. | That SE cuts and schedules |
| b | the person blesses the plan and the acceptance tests before any build starts; the tests start red. | no build starts before its design is blessed or goes by the rule of the person (F56.g). The design names its tests, and they are red before the build starts. | One bless for the whole plan, with every acceptance test red |
| b, pass | a build start before the plan bless, which covers the acceptance tests, is refused; after it, every acceptance test is red | a build start while its design waits for the person is refused. After the bless, each test that the design names is red before the build starts | - |
| c | the person is the only bottleneck. SE counts the items that wait for the person (F56), design inputs and outputs together. Between a low mark of 5* and a high mark of 10*, SE keeps the number of workers. When the count falls to the low mark, SE starts more workers. Above the high mark, SE lets workers finish their current work and then stops them, until the count is back under the high mark. Each new worker goes to the front with fewer items waiting, so design inputs and outputs wait about one to one. Both marks are settings. | the person sets the pace. The items that wait for the person (F56) count together, design inputs and outputs. When too many wait, no new design starts, and what the person blessed is still built. How many are too many is a setting. | The marks of 5 and 10, the number of workers that follows them, and the balance of one to one |
| c, pass | with 7 items waiting, the number of workers stays. At 5, SE starts a worker. At 11, a worker finishes its current work and stops. The new worker goes to the front with fewer items waiting | with more items waiting than the setting allows, no new design starts, and a blessed one is still built. When the person has reviewed enough of them, designs start again | - |
| d | one taker owns a package at a time. The taker is a cloud worker, a local session, a colleague's agent on their machine, or a person by hand in the HTML form. The output waits in the queue. | one taker owns a package at a time. The taker is an agent, a colleague's agent on their machine, or a person by hand in the HTML form. The output waits in the queue. | The difference between a cloud worker and a local session |
| f | SE checks the whole build against the architecture. SE names each departure. | the whole build is checked against the architecture. Each departure is named. | - |
| g | the flow offers its waiting actions per role through one interface. Each action | each role sees what waits for it in one place. Each action | - |
| g, pass | the interface lists the waiting actions per role; each system runs alone | each role sees its waiting actions; each system runs alone | - |
| h | Each work package gets its own worker. SE measures its design input and its design output from start to done and never estimates them. | Each work package gets its own worker. The time of its design input and its design output is measured from start to done, never estimated. | - |
| i | does SE put an align note on it for the person. | does the design get an align note for the person. | - |
| adds | Red tests first, a buffer between 5* and 10* waiting items, one taker per package, findings go forward. | Red tests first, a pace that the person sets, one taker per package, findings go forward. | - |

### requirements/F58.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| statement | SE shall run the work packages of chapter 7 in parallel streams: | SE shall let the work packages of chapter 7 run in parallel streams: | - |
| a | step 6.7 groups the packages into streams with sync points. | the packages are in streams with sync points, from step 6.7 on. | - |
| b | SE shows each stream's projection, against a deadline the person names, if any: its work packages left, times the measured time per work package. SE computes it on the person's machine; no time goes into the repository. | the person sees each stream's projection, against a deadline they name, if any: its work packages left, times the measured time per work package. It is computed on the person's machine; no time goes into the repository. | - |

### requirements/F4.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| statement | SE shall keep each project's state in its repository and its GitHub issues, so a person can stop at any point: | SE shall keep each project's state in its repository, beside the plan in its GitHub issues, so a person can stop at any point: | That SE keeps the plan |
| f | SE derives the project state from the repository and the plan's issues at each read and may cache it in memory. | SE derives the project state from the repository at each read and may cache it in memory. | That SE reads the issues at each read |
| f | the plan comes only from the issues. | the plan comes only from the issues, as they were last read on this machine. | - |
| adds | the state always derived from the repository and the issues | the state always derived from the repository, the plan only from the issues | - |

### requirements/F7.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| d | where a flow runs (F57), SE reads its waiting actions for that role through the flow's interface. Without a flow, SE reads them from the steps alone. | where a flow runs (F57), the answer leads to what waits for that role there. Without a flow, the answer comes from the steps alone. | That SE reads the actions of the flow itself |

### requirements/F22.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| e | With issues, SE writes one for each proposal that the person blesses, and builds it when the person blesses that issue. From then on, SE runs that step through the tool. | With issues, each proposal that the person blesses gets one, and it is built once the person blesses that issue. From then on, the step runs through the tool. | That SE writes the issue and builds it |

### requirements/F44.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| c | A work package's design input and output are in its issue body (IF6.b). | A work package has its home in its issue, with its design input and output (IF6.b). | - |

### requirements/IF1.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| d | SE starts delegated work as child sessions with a brief, and takes back their DONE and field report. | delegated work runs in child sessions. Each gets a brief, and gives back its result and a field report. | That SE starts them |

### requirements/IF4.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| c | The cockpit holds the plan and its bless, backlogging, the progress map and the queue. The cockpit also holds the process view with the gates and their bless, the trace, the settings (F11). | In the cockpit, the person sees the plan, its progress and the queue, and blesses or backlogs there. The cockpit also has the process view with the gates and their bless, the trace, the settings (F11). | A bless of the plan as a whole |

### requirements/IF5.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| c | a taken package comes back as a branch of the project's repository (F57.d). | a colleague hands in a package that they took as a branch of the project's repository (F57.d). It joins the queue. | - |

### requirements/IF6.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| b | GitHub issues hold the plan and its progress. There is one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body. Their shape there is one that agents read and the cockpit renders as HTML. The dispatcher reads its queue with conditional requests. Only SE closes an issue, after its package's pull request is merged; agents cannot close issues. A pull request names its issue without a closing keyword. | GitHub issues hold the plan and its progress. There is one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each issue holds the design input and output of its package, with their blesses. Agents read them there, and the person reads them as a page. A repeated read of GitHub is conditional. An issue closes only after its package's pull request is merged, and no agent closes one. A pull request names its issue without a closing keyword. | That SE has a dispatcher, and that SE closes the issue |
| a to e, pass | the dispatcher's repeated reads are conditional (ETag) | repeated reads of GitHub are conditional (ETag) | - |

### stories/story-07-se-learns-from-its-own-work.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| row 5 | Writes one issue for each decision that you bless, and that waits for your bless. Then it builds the tool and runs that step through it from then on | Each decision that you bless gets an issue, which waits for your bless. Then the tool is built, and the step runs through it from then on | That SE writes the issues |

### stories/story-10-bless-a-work-item.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| want | I want each piece of work as one page that SE proposes and I bless twice. | I want each piece of work as one page that I bless twice. | - |
| row 1, usage | in the plan's order, each with its age | those of most value first, each with its age | The order of the plan. F56.a has the order by value already |
| row 1, usage | the items that wait for you, in plan order, each with its age | the items that wait for you, those of most value first, each with its age | The same |
| row 3 | Has run the mechanical checks first. Marks open points. Proposes an answer for each decision | The mechanical checks have passed. Open points are marked, and each decision has a proposal | - |
| row 4 | Records your answers. On a change, reworks the design input and counts a round. On a blessing, freezes it | Your answers are recorded. A design input that you send back is reworked, and the round counts. A blessed one is frozen | - |
| row 5 | Its agent does the work. SE runs the tests itself | Its agent does the work. A separate test run checks it | That the test run is SE's own |
| row 6 | the evidence from SE's own test run, and the deviations | the evidence from the separate test run, and the deviations | The same |
| row 7 | Merges the work into `main`, or reopens it with your note | The work goes into `main`, or opens again with your note | That SE merges |
| row 6, usage | SE's own test run as evidence | the separate test run as evidence | The same as in row 6 |
| row 7, usage | merges the work into `main` | the work goes into `main` | The same as in row 7 |
| row 7, usage | reopens WP-12 with the note | WP-12 opens again with the note | - |

### stories/story-11-build-your-product-on-two-fronts.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| want | I want SE to plan the build of my product and run it on two fronts, design ahead and build behind. | I want my product built on two fronts, design ahead and build behind. | That SE plans the build |
| row 1 | Cuts it into work packages that each do one thing: inputs, outputs, files, tests and a reviewer each. Schedules them, risky packages and the longest chain first | It becomes work packages that each do one thing, with their inputs, outputs, files and tests. What the most work waits for comes first | A reviewer for each, and risky packages first |
| row 2 | Bless the plan and the stories' acceptance tests | Bless the design of the first packages, with their tests | One bless for the whole plan |
| row 2 | Shows the plan's baseline and the acceptance tests, all red | No build starts before your bless. The tests are red first | The baseline of the plan |
| row 3 | Keeps about 5 work items in it: the design input of the next packages (design front) and the output of finished ones (build front) | It holds both fronts: the design input of the next packages, and the output of finished ones | About 5 items at any time |
| row 4 | Starts workers when 5 or fewer items wait for you, and lets them stop above 10. Never builds faster than you review | You set the pace. While too much waits for you, no new design starts | The marks of 5 and 10 |
| row 5 | Feeds the finding into the design input of a later package, not back into the plan | The finding goes into the design input of a later package, not back into the plan | - |
| row 7 | Runs a check of the whole against the architecture | The whole is checked against the architecture | - |
| row 8 | Queues them. Cloud workers build them in the evening; their output waits in your review queue the next morning | Agents build them in the evening. Their output waits in your review queue the next morning | - |
| usage, start | Planning and running the build happen in the cockpit; there are no commands in this story. | You steer the build in the cockpit; there are no commands in this story. The flow behind it is a tool that you can also use alone (Story 16). | - |
| row 1, usage | the work packages appear, each with inputs, outputs, files, tests and a reviewer, and no time estimate. scheduled with risky packages and the longest chain first | the work packages appear, each with inputs, outputs, files and tests, and no time estimate. the package that the most work waits for comes first | The same as in row 1 |
| row 2, usage | Bless the plan and the stories' acceptance tests. cockpit: on the plan, press "Bless". the baseline is fixed; every acceptance test is listed red | Bless the design of the first packages, with their tests. cockpit: on the design of a package, press "Bless". the build starts after the bless, and each test that the design names is red first | The same as in row 2 |
| row 4, usage | SE starts workers when 5 or fewer items wait for you, and lets them stop above 10 (F57.c); there is no fixed cap | while too much waits for you, no new design starts, and what you blessed is still built (F57.c) | The marks, and that there is no fixed cap |

### stories/story-12-run-the-build-in-streams.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| row 5 | Runs the streams in parallel and syncs them at each sync point, so the deltas stay small | The streams run in parallel and meet at each sync point, so the deltas stay small | - |

### stories/story-03.3-let-the-flow-go-on.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| row 1 | Looks what agents can do now, and starts or wakes the integrator. It asks you nothing | The agents go on with what they can do now. Nobody asks you a question first | The name of the agent that starts. The usage below still has it |

### stories/README.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| day 9 | SE plans the build. Agents work the design front and the build front; a colleague takes a task on their machine. One evening you stay half an hour longer and bless the design input of five more packages; cloud workers build them overnight. | The build is planned. Agents work the design front and the build front; a colleague takes a task on their machine. One evening you stay half an hour longer and bless the design input of five more packages; agents build them overnight. | That SE plans the build |

### use-cases/UC09-improve-se-from-its-own-work.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| main path | With issues, SE writes one for each decision that you bless, and builds it when you bless that issue. | With issues, each decision that you bless gets one, and it is built once you bless that issue. | That SE writes the issue and builds it |

### use-cases/UC14-bless-a-work-item.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| main path | the work items that wait for you, in the plan's order. | the work items that wait for you, those of most value first. | The order of the plan. F56.a has the order by value already |
| main path | read its output with the evidence from SE's own test run and the deviations, and bless it: SE merges the work. | read its output with the evidence from a separate test run and the deviations, and bless it: the work goes into the default branch. | That the test run and the merge are SE's own |
| variations | send a tab back with a note: SE reworks it and counts a round. | send a tab back with a note: it is reworked, and the round counts. | - |
| failures | SE's own test run fails: the output cannot be blessed, and SE says why. | The separate test run fails: the output cannot be blessed, and you see why. | The same as in the main path |

### use-cases/UC15-build-on-two-fronts.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| main path | bless the architecture; SE cuts it into work packages and schedules them. Bless the plan and the acceptance tests, all red. SE keeps about five work items in your queue: design input of the next packages and output of finished ones. Workers build what you blessed, and the acceptance tests turn green. At a milestone, SE checks the whole against the architecture. | bless the architecture; it becomes work packages, each with its place in the plan. Bless the design of the first ones; their tests are red first. Your queue holds the design input of the next packages and the output of finished ones. Agents build what you blessed, and the acceptance tests turn green. At a milestone, the whole is checked against the architecture. | That SE cuts, schedules and checks; one bless for the plan; about five items |
| variations | you bless more design input; cloud workers build it overnight, | you bless more design input; agents build it overnight, | - |
| failures | the queue is long: SE starts no more workers. | the queue is long: no new design starts until you have reviewed some. | That builds stop too |
| failures | The milestone check fails: SE names where the build departs from the architecture. | The milestone check fails: you see where the build departs from the architecture. | - |

### use-cases/UC16-run-streams-and-backlog-work.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| main path | SE groups the work packages into streams that run in parallel, with sync points between them. It shows each stream's estimate against a deadline you name, if any. | the work packages run in parallel streams, with sync points between them. You see each stream's estimate against a deadline you name, if any. | That SE makes the groups |

### use-cases/UC03-propose-the-next-step.md

| Place | Now | New | No longer promised |
|---|---|---|---|
| variations | SE starts what agents can do now, and names what waits for you. | The agents go on with what they can do now, and SE names what waits for you. | - |
