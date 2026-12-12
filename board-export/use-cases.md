# Chapter 2 · 2.3 Use cases (use case board)

SE use cases

What a person does with SE, step by step: a main path, its variations and its failures. Each use case names the stories it comes from, on the learning path.

**UC1 Start SE**
Main path: start SE in a session; it installs what is missing, boots, and identifies itself.
Variations: the first run from the README line, or a later one. A newer version exists: SE tells you, and updates only on your yes, or moves to a version you name. Linux or Windows; Claude Code. On an operating system its release was not tested on, SE tests itself in the background and reports the result, without stopping you.
Failures: a dependency fails to install, or no supported agent is found: SE says which, and how to fix it.
From: stories 1, 2, 3.
Relies on: DEP1, DEP2, DEP3.
Touches: You, Agent, Package managers, Version control and its host, Operating system.

**UC2 Work on a project**
Main path: drop into a project, work, and drop out; SE runs its tools for routine steps and tracks the progress in the project's repository, so you can stop at any point.
Variations: start a new project from a problem; continue one, on any machine; stop without finishing. No agent, or no tokens left: go on from the command line, and SE still checks the work.
Failures: the repository cannot be created, or its state is incomplete or conflicting: SE says what is wrong, and how to recover. Something you did breaks the work: SE says what broke and how to go back to the last good state.
From: stories 2, 3; recovery (day 2).
Relies on: DEP1.
Touches: You, Agent, Version control and its host.

**UC3 Propose the next step**
Main path: ask "what do we do next?"; SE proposes a step from where the work stands. Each answer ends by saying whether SE needs you; if it does, it names the one thing.
Variations: nothing is open: SE says the work is done.
Failures: SE cannot tell where the work stands: it says so, and asks.
From: story 3.
Touches: You, Agent.

**UC4 Work through a step**
Main path: SE loads only what the step needs, does the work itself or through agents of its own while it stays free to talk to you, asks where it lacks something instead of assuming (for example, for concrete examples of what you expect), records your decisions, and produces outputs. It speaks simple technical English and gets to the point.
Variations: you overrule a proposal: SE records your decision and follows it. You ask how it works: SE explains its guidance. SE stops you and you ask why: it gives the reason and the book section. You meet a term you do not know: SE explains it and links the glossary. You correct SE: the correction holds in later sessions. Name a value once and use it everywhere; derive other values from it; change it, and every use follows. At a gate, the review writes review notes about later chapters; the next chapter's review reads them, and gate preparation lists each with its state.
Failures: an output breaks a guardrail while you work: SE warns, and keeps going. While an error is open, nothing reaches the default branch, also not a plain push by your agent: SE refuses, and names its command that checks the work first. You can override a guard through the settings (UC5). A value links to a name that does not exist: SE reports the broken link.
From: stories 2, 3; ask why (day 3); Gate 1.
Relies on: A1, A5, DEP4.
Touches: You, Agent.

**UC5 Change how SE behaves**
Main path: type a settings command in the chat (a finding's level, a rule, a value); SE changes it visibly.
Variations: for this chat, or for the project. Ask what is set, and where it comes from. Override a guard, or every guard at once: logged, and the retro reads it. Add a component, or switch one off: SE loads only the components the project chose; your own stay in your own repository.
Failures: it is unclear which setting you mean: SE asks. The agent wants a setting changed: it can only tell you the command. A forgotten project change: listed at each session start.
From: story 3.1.
Relies on: A13, A14.
Touches: You, Agent.

**UC6 Work in a foreign project**
Main path: start SE in a repository without its marker file; the house rules win and SE's guardrails stay off.
Variations: the project writes no house rules down: SE follows what its code and history already do. Remove the marker file from one of your SE projects: SE treats it as foreign too, and still recommends.
Failures: a house rule is unclear: SE asks.
From: story 4.
Touches: You, Agent, Foreign projects.

**UC7 Release the project**
Main path: say the work is ready; SE checks the repository and its artifacts with every guardrail at full strictness, and releases them once all pass. The release's documentation is hosted as pages, with the development version beside it.
Variations: rules are switched off: the release lists them.
Failures: a check fails: SE says which, and fixes it or asks.
From: story 5.
Relies on: DEP3.
Touches: You, Agent, Version control and its host.

**UC8 Remove SE**
Main path: run SE's uninstall command; SE removes what it installed and deregisters itself from your harnesses.
Variations: Linux or Windows.
Failures: something cannot be removed: SE says what, and how to remove it by hand.
From: story 6.
Touches: You, Agent, Package managers, Operating system.

**UC9 Improve SE from its own work**
Main path: SE logs each step's time and commands. Say "make a note of this" at any time: SE writes the note in your words, with where it came from. When a session ends, its notes become a field report; both pass the private check first. Every 3* iterations, or when you ask, a retro reads the logs, notes and field reports since the last retro, finds the costliest or most repeated steps and the overridden guards, and proposes tools and changes; on your yes it builds them.
Variations: every third* retro, the retro is an overhaul that proposes what to switch off. A session keeps its notes where its harness allows; elsewhere they stay local files.
Failures: a log is missing or unreadable: the retro says which, and works from the rest. A session ends without its field report (a crash, a timeout, an archive): the retro reads its notes where they are kept; otherwise they are lost. The private check finds private content: it is removed before the note leaves the session.
From: story 7.
Relies on: A16, A19, DEP4.
Touches: You, Agent, Version control and its host.

**UC10 Read the work without SE**
Main path: open the project's documents in another tool or agent; they read as Obsidian-compatible Markdown with wiki links.
Variations: Obsidian; another agent; another framework for design output.
Failures: a document links to one that is missing: the reader shows the link as broken.
From: story 8.
Touches: Other tools and agents.

**UC11 Feed forward a late idea**
Main path: name an idea that belongs to an earlier chapter; SE records it, enters it there, reworks only what its traces mark suspect, and gives each gate it crosses a delta review.
Variations: now, or at the next gate. The rework lists what no requirement needs any more, and removes it on your yes. Drop the idea, or keep it for later: the change request stays, closed or open. No requirement, interface, budget or decision touched: tools only.
Failures: the traces do not reach a chapter: SE names it, and you decide. The change overturns a gate decision: that gate gets a full review.
From: story 3.2.
Relies on: A5.
Touches: You, Agent.

**UC12 Develop and release SE**
Main path: in SE's own repository, describe new work; SE works on itself as on any SE project and lands the work on the default branch when its checks pass. Start a release: SE runs the release suite, then publishes the release and its pages.
Variations: an overhaul instead of a release.
Failures: the release suite fails: SE names the failing cases, and the release waits.
From: story 9.
Relies on: DEP3.
Touches: SE developer, Agent, Version control and its host.

**UC13 Benchmark a version**
Main path: a release or an overhaul asks whether to run the benchmark. The benchmark agent checks the last run and what changed since, and recommends to run or to skip, with its reasons. On a run, it uses the same setup in its own session and writes the result to the benchmark history.
Variations: start it by hand at any time. A new model starts a new baseline.
Failures: the change is too small to measure: it recommends to skip. The same harness fault hits more than two jobs: the run stops and reports the fault.
From: story 9.
Relies on: A2, A15.
Touches: SE developer, Agent, Benchmark suites.

**UC14 Bless a work item**
Main path: open the review queue: the work items that wait for you, in the plan's order. Open one, read its design input, set each decision or write what you want, and bless it: the design input is frozen. Later, read its output with the evidence from SE's own test run and the deviations, and bless it: SE lands the work.
Variations: send a tab back with a note: SE reworks it and counts a round. Bless several items in a row.
Failures: the mechanical checks fail: the item waits until they pass. SE's own test run fails: the output cannot be blessed, and SE says why. The work departs from its design input: the output lists each deviation.
From: story 10.
Touches: You, Agent, Version control and its host.

**UC15 Build on two fronts**
Main path: bless the architecture; SE cuts it into work packages and schedules them. Bless the plan and the acceptance tests, all red. SE keeps about five work items in your queue: design input of the next packages and output of finished ones. Workers build what you blessed, and the acceptance tests turn green. At a milestone, SE checks the whole against the architecture.
Variations: a colleague takes a package on their machine and works it with their agent, or by hand in the HTML form. Before you leave, you bless more design input; cloud workers build it overnight, and the output waits in your queue.
Failures: the queue is long: SE starts no more workers. A package finds something: it goes into the design input of a later package, not back into the plan. The milestone check fails: SE names where the build departs from the architecture.
From: story 11.
Relies on: A4, DEP4, DEP5.
Touches: You, Colleagues, Agent, Version control and its host.

**UC16 Run streams and backlog work**
Main path: SE groups the work packages into streams that run in parallel, with sync points between them, and shows each stream's estimate against a deadline you name, if any. You backlog an item with a reason; only you can, never the agent. SE clips it and everything below it from the trace and from the reviews. The streams run and sync at each sync point. At the gate, which you sign off, SE shows each backlogged item with its reason and asks: keep it backlogged, or work on it?
Variations: one stream only. Unbacklog an item in a later iteration, and backlog a part below it. At the top rung of autonomy, an agent may backlog and sign off a gate; the gate still shows what was backlogged.
Failures: the agent tries to backlog an item: SE refuses, and tells you. An item outside a clipped branch points into it: a missing-reference error, as for a deleted item. A link from inside the branch to the outside is ignored.
From: story 12.
Relies on: A4, A5.
Touches: You, Agent.

**UC17 Share work for review**
Main path: export a document as one HTML file and send copies to colleagues. Each returns a copy with comments; put the copies back, and SE brings each comment to its place.
Variations: several copies at once. Feedback is unclear: discuss it in a call, and the agent listens and works the answers in (a side tool).
Failures: a comment's place no longer exists: SE lists it with the nearest place.
From: share for review and the Teams call (day 8).
Relies on: A17, A18.
Touches: You, Colleagues, Teams calls.

**UC18 Work with Copilot**
Backlogged: Copilot support is not in this iteration.
Main path: start SE in a session of GitHub Copilot; it works as it does with Claude Code.
From: story 13.
Touches: You, Agent.

**UC19 Build a CAD design**
Backlogged: a CAD showcase is not in this iteration.
Main path: work a project whose output is a CAD design, with the same process as any other project.
From: story 14.
Touches: You, Agent.

