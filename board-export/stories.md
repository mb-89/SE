# Chapter 2 · 2.1 User stories (learning path board)

SE learning path: your first two weeks

As a developer who joins a team that uses SE, I want to learn SE and the method while I do real work, so that I am productive from the first day. Week 1: you work on the team's project, which a colleague maintains. Week 2: you design and build your own project. Each step links to the story and the chapter where the facts live.

Blue: a day. Gray: a story. Pink: a small new idea, no story yet. Each day card links to its full story to the right. Left of the days: a side story, told from another stakeholder. Hollow: not filled yet.

Week 1: the team's project

**Day 1**

**Story 1: install SE and start a session**
You join the team. A teammate installs SE for you.

## Story 1: first run

**Want**
As someone curious about SE, I want to try it with one line and no setup, so that I see it work.

| You do | SE does |
|---|---|
| Copy the line for your system from SE's README on GitHub |  |
| Run it; it needs only the system's shell and package manager | Fetches itself, installs what is missing, and starts a session with your agent. The agent identifies itself as an SE agent, shows where the documentation is, and asks what to do next |
| Later: run the same line again, or name a version | Skips what is installed and starts the session. A newer version exists: tells you, and updates only on your yes, or moves to the version you named |
| Start SE on an operating system its release was not tested on | Tests itself there in the background and reports the result, without stopping you |

Assumes: PowerShell and winget on Windows; bash and a package manager on Linux.

**Story 3: continue a project**
You continue the team's project. A colleague maintains it; SE guides you through its steps. You notice that the agent gets to the point: simple technical English, a clear structure, and it says when it needs you.

## Story 3: continue a project

**Want**
As a user, I want to pick up a project where I left it, on any machine, and be guided step by step, so that the work can span many sessions and I never need to know the process.

| You do | SE does |
|---|---|
| Open the project's repository, or clone it on another machine, and start a session with SE | Boots, identifies itself, and reads the project's state from the repository |
| Meet a term or an abbreviation you do not know | Explains it in one line, and links its entry in the glossary |
| Ask "what do we do next?", as often as you like | Knows where the work stands in the process, and proposes a good next step |
| Agree, or say what to do instead | Does it, through agents of its own if the work is long, and stays free to talk to you while they work |
| Write the requirements with SE | Asks where it lacks something, instead of assuming. One way: it asks for concrete examples of what you expect, input and output |
| Correct SE when it gets something wrong | Takes the correction, and keeps it in later sessions |
| Your agent pushes straight to the default branch with git | Refuses while an error is open, and names SE's command that checks the work before it pushes |
| Read what SE says | Speaks simple technical English, gets to the point, and gives it a structure. When it needs you, it says so and names the one thing |
| Your agent's tokens run out for the day | Its commands still work from the command line: you go on by hand, and SE still checks the work |

**Day 2**

**Story 3.1: change how SE behaves**
SE does something the team does not want. You change how it behaves, for the chat or the project. This works at any time.

## Story 3.1: change how SE behaves

**Want**
As a user, I want to change how SE behaves while I work, for this chat or for the project, so that a half-finished or wrong part never blocks me.

| You do | SE does |
|---|---|
| Type a settings command in the chat for this chat: the level of a monitor's finding, a rule, or a value | Changes it at once, logs it, and keeps it until this chat ends |
| Type the same command for the project | Writes it into the project's marker file, records who changed it, when and why, and lists it at each session start |
| Ask what is set | Shows each setting that differs from SE's default, and where it comes from |
| Change any setting, also to override a guard, or every guard at once | Does it. Only your command changes a setting, never the agent. The defaults are SE's advice; a change is your call. Each override is logged, and the retro reads it |
| Add a component for the project, or switch one off that it does not use | Loads only the components the project chose. Your own components stay in your own repository |

**New: recovery**
You do something, and it breaks. You recover with help from the team and SE.

## Story 9: develop and release SE

**Want**
As the developer of SE, I want to change SE, release it and measure each release against a plain agent, so that I know SE gets better, not only bigger.

| You do | SE does |
|---|---|
| Open SE's own repository and describe new work | Works on itself as on any SE project: its guidance loads, and the work goes through the steps |
| Land the work | Lands it on the default branch when its checks pass |
| Start a release | Runs the release suite, then asks: run the benchmark on this version? |
| Answer, or start the benchmark by hand at any time | The benchmark agent checks the last run and what changed since, then recommends to run or to skip, with its reasons |
| Let it run in its own session, and read its report | Runs the same setup every time, and writes the result to the benchmark history: SE version, released or not, model, exact cost |
| Read the overhaul | Asks the same question for the overhauled version, released or not |

**Side story · Story 9: develop and release SE**
The story switches to the colleague who develops SE. They change it, release it and run the benchmark, while you work on.

**Day 3**

**New: ask why**
SE stops you, and you do not understand why. You ask; SE gives the reason and the book section.

**Day 4**

**Story 12: run the build in streams** (advanced)
A colleague shows you the build plan: three parallel streams with sync points. Not all fit before the deadline, so they backlog one feature. That clips one stream, and two run.

## Story 12: run the build in streams

**Want**
As a user, I want to run the implementation in parallel streams with sync points, and to backlog what does not fit, so that the build meets its deadline and the trace stays clean.

On the path, a colleague shows you this on day 4.

| You do | SE does |
|---|---|
| Open the implementation plan | Shows the work packages in streams that run in parallel, each with its own agents, and the sync points between the streams |
| See that three streams do not fit before the deadline | Shows the estimate of each stream against the deadline |
| Backlog one feature, with a short reason | Marks the item backlogged. Clips it and everything below it from the trace and from the reviews. Only you can backlog; SE refuses the agent |
| Look at the plan again | Shows two streams. The clipped stream waits in the backlog |
| Run the build | Runs the streams in parallel and syncs them at each sync point, so the deltas stay small |
| Point at a backlogged item from outside its branch | Reports a missing reference, as for a deleted item. A link from inside the clipped branch to the outside is ignored |
| Sign off the gate | Shows each backlogged item with its reason and asks: keep it backlogged, or work on it? |

**Day 5**

Week 2: your own project

**Day 6**

**Story 2: start a project · Chapter 1**
First, you see that the team's last release landed, with its documentation hosted as pages (Story 5). Then the team gives you your own project. You start it and write the vision.

## Story 2: start a project

**Want**
As a user, I want to hand SE an engineering problem in my own words, so that it leads me to good design input and output.

| You do | SE does |
|---|---|
| Start a new session in your harness and pick SE as the agent | Boots and identifies itself, so you see it is running |
| Describe your problem freely | Loads only the guidance and tools the work needs, so the session is not filled with the rest. For something new, it creates a Git repository for the project |
| Answer its questions and make the decisions it asks for | Guides you with its guidance and produces outputs, kept lean: no code or prose that no requirement needs. While you work, it warns where an output breaks a guardrail, but does not stop; work reaches the default branch only while no error is open |
| Ask how SE works, at any point | Explains the guidance it is following |
| Stop whenever you like | Has everything that must persist in the project's repository |

Assumes: your harness can load SE as an agent; today Claude Code.

**Day 7**

**Chapters 2 to 5 · Story 3.2: feed forward a late idea**
You write usage, requirements, candidates and the architecture. A late idea belongs in an earlier chapter, and you feed it forward.

## Story 3.2: feed forward a late idea

**Want**
As a user, I want to bring in an idea that belongs to an earlier chapter while I work on a later one, so that it reaches the work without a new iteration.

| You do | SE does |
|---|---|
| Name an idea that belongs to an earlier chapter | Records it as a change request at once; the current work goes on |
| Agree to feed it forward, now or at the next gate | Writes the change in the earliest chapter it touches |
| Wait, or go on with other work | Marks what the change makes suspect in the later chapters, from the traces, and reworks only those |
| Read the rework | Lists what no requirement needs any more, code or prose, and removes it on your yes |
| Read what changed at each gate it crosses | Gives each such gate a delta review. A change that touches no requirement, interface, budget or decision gets the tools only |
| Go on with the current chapter | Goes on with the change in |

**Day 8**

**New: share for review**
You export your design as HTML and send it to colleagues. They comment, and you pull the comments back in.

**New: discuss in a Teams call**
Some feedback is unclear. You discuss it in a Teams call; the agent listens and works the answers in. A side tool.

**Day 9**

**Story 11: build your product on two fronts · Chapters 6 to 8**
SE plans the build. Agents work the design front and the build front; a colleague takes a task on their machine. One evening you stay half an hour longer and bless the design input of five more packages; cloud workers build them overnight.

## Story 11: build your product on two fronts

**Want**
As a user, I want SE to plan the build of my product and run it on two fronts, design ahead and build behind, so that agents work in parallel and I only review.

| You do | SE does |
|---|---|
| Bless the architecture | Cuts it into work packages: inputs, outputs, files, tests, an estimate and a reviewer each. Schedules them, risky packages and the longest chain first |
| Bless the plan and the stories' acceptance tests | Shows the plan's baseline and the acceptance tests, all red |
| Work through your review queue | Keeps about 5 work items in it: the design input of the next packages (design front) and the output of finished ones (build front) |
| Bless each work item, or send it back (Story 10) | Starts workers while the queue is short, up to the worker cap, and no more while it is long. Never builds faster than you review |
| Go on while a package finds something | Feeds the finding into the design input of a later package, not back into the plan |
| Watch the progress | Shows the stories' acceptance tests turning green |
| At a milestone, look at the new feature | Runs a check of the whole against the architecture |
| Before you leave, bless the design input of five more packages | Queues them. Cloud workers build them in the evening; their output waits in your review queue the next morning |

**Story 10: bless a work item**
Your review queue holds work items. You bless the design input of each, then its output.

## Story 10: bless a work item

**Want**
As a user, I want each piece of work as one page that SE proposes and I bless twice, first the design input and then the output, so that I steer the work without writing it.

| You do | SE does |
|---|---|
| Open the review queue | Shows the work items that wait for you, in the plan's order, each with its age |
| Open a work item | Shows one page: its state and its review rounds, the bottom line first |
| Read the design input: the change, its tests and its plan | Has run the mechanical checks first. Marks open points. Proposes an answer for each decision |
| Take each proposal or write what you want instead, then bless the design input or send it back | Records your answers. On a change, reworks the design input and counts a round. On a blessing, freezes it |
| Go on with other work | Its agent does the work. SE runs the tests itself |
| Later the same day, open the output | Shows the agent's checklist, the evidence from SE's own test run, and the deviations |
| Bless the output, or send it back with a note | Lands the work, or reopens it with your note |

**Day 10**

**Story 5: deliver your work**
You release.

## Story 5: deliver

**Want**
As a user, I want to release my project, so that I can rely on it being right.

| You do | SE does |
|---|---|
| Say that the project is ready to release | Checks it with every guardrail at full strictness, and shows what passes and what does not |
| Fix what failed, or ask SE to fix it | Checks again, until everything passes |
| Confirm the delivery | Pushes it to the release branch and tags the release there |
| A day later, open the project's pages | Has published the documentation of the release, and of the development version beside it |

**Story 7: the retro**
At the end of your first own project, you hold a retro. SE collects the notes and what the sessions reported, and recommends what to change. Notes are cleaned of private information before they leave a session. A colleague mentions that every few retros there is a bigger overhaul.

## Story 7: SE learns from its own work

**Want**
As a user, I want SE to learn from its own work, so that steps we repeat become tools and the work gets faster.

| You do | SE does |
|---|---|
| Work as usual | Logs every step with its time and the commands it ran |
| Say "make a note of this", at any time | Writes the note in your words, with where it came from, and goes on |
| Let a session end | Wraps its notes into a field report. Both pass the private check first, so nothing private leaves the session |
| Read the retro, which comes every few iterations, or when you ask for it | Shows where the time went, what repeated, which guards were overridden, and the notes and field reports since the last retro. Proposes tools and changes for the costliest steps |
| Accept a proposal | Builds the tool and runs that step through it from then on |
| Read the overhaul, which comes every few retros | Proposes guidance, tools or guardrails to switch off |

Off the path

Stories that do not branch from the learning path.

## Story 4: work on a foreign project

**Want**
As a user, I want SE's help in a project that SE does not manage, so that I can work there under that project's own house rules.

| You do | SE does |
|---|---|
| Start SE in a repository without SE's marker file | Treats it as foreign: works as usual, but the project's house rules win over its own, and its guardrails do not fire |
| Remove the marker file from one of your SE projects | Treats that project as foreign too: it still recommends, but its guardrails stop firing |

## Story 6: remove SE

**Want**
As a user, I want to remove SE completely with one command, so that nothing of it is left on my machine. My projects keep their files.

| You do | SE does |
|---|---|
| Run SE's uninstall command, the counterpart of the line that installed it | Removes everything it installed, and deregisters itself from your harnesses |

**Story 13: work with Copilot** (backlogged: Copilot support is not in this iteration)
As a teammate who uses GitHub Copilot, I want to work in an SE project with my own agent, so that the team does not have to share one harness.

## Story 8: read the work without SE

**Want**
As a user, I want to read and pass on my work with any tool, so that it never depends on SE.

| You do | SE does |
|---|---|
| Open the project in Obsidian, or hand it to another agent or framework | Has written every document as Obsidian-compatible Markdown, linked, so nothing of SE is needed to read it |

**Story 14: build a CAD design** (backlogged: a CAD showcase is not in this iteration)
As an engineer, I want to design a part in CAD with SE, so that SE shows that its process is not specific to software.

**Decisions and open points**
- You are a developer who uses SE. You join a team that uses SE; the team and SE teach you. SE is a tool, not a person.
- The path is the arc, and the stories branch from it. It is one part of chapter 2, not its centre.
- A side story switches the stakeholder: Story 9 follows the colleague who develops SE.
- Small ideas join a day; they do not get their own day. Their use cases: ask why (UC4), recovery (UC2), share for review and the Teams call (UC17).
- Off the path: Stories 4, 6, 8 and 13 (backlogged), at the bottom. Story 7 (the retro and the overhaul) closes week 2.
- SE's own book is the template for the documentation SE writes for other projects, the learning path included.
- Open: day 5 (a five-day week; fill it later).
- Streams and backlogging (Story 12): streams exist only inside chapter 8, planned in chapter 7, with sync points between them; never across gates or iterations. Backlogged is an attribute with a reason on any trace item; it clips the item and everything below it.

