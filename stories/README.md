---
kind: learning-path
title: "SE learning path: your first two weeks"
---

# Chapter 2 · 2.1 User stories: the learning path

SE learning path: your first two weeks

This page is for a developer who is new to SE: first a running session, then two weeks of real work, day by day.

## Start here

1. **What you need.** Git, and Claude Code with an account that works. The setup installs what else SE needs.
2. **Install SE.** Copy the line under "Install" on [the front page](../README.md) into your shell. The first time takes some
   minutes. You see "installed for claude", and your agent opens with SE's line at the bottom of the screen. If it does not
   open, type `claude --agent se:se`.
3. **Say what you want to build,** in your own words. SE asks you something, or proposes a name and the next step. On your yes
   it makes the project in a folder of its own.
4. **Come back later.** Go into the folder of the project and type `claude`. From then on SE's line shows the step you are at.

You are there when your agent is open, SE's line is at the bottom, and SE has proposed or asked for the next step.

To look first, type `se/RUNME.cmd showcase` after step 2, in the folder where you typed the install line. It makes a small
project and opens your agent in it.

When something does not work, type `se/RUNME.cmd setup repair` in that folder. In a session, ask `/se:help` your question.

## The two weeks

As a developer who joins a team that uses SE, I want to learn SE and the method while I do real work. The goal is that I am productive from the first day. Week 1: you work on the team's project, which a colleague maintains. Week 2: you design and build your own project. Each step links to the story and the chapter where the facts live.

Week 1: the team's project

**Day 1**

**Story 1: install SE and start a session**
You join the team. A teammate installs SE for you. No teammate? Do it yourself: [Start here](#start-here).

Full story: [[story-01-first-run|Story 1: first run]]

**Story 3: continue a project**
You continue the team's project. A colleague maintains it; SE guides you through its steps. You notice that the agent gets to the point: simple technical English, a clear structure, and it says when it needs you.

Full story: [[story-03-continue-a-project|Story 3: continue a project]]

**Day 2**

**Story 3.1: change how SE behaves**
SE does something the team does not want. You change how it behaves, for the chat or the project. This works at any time.

Full story: [[story-03.1-change-how-se-behaves|Story 3.1: change how SE behaves]]

**New: recovery**
You do something, and it breaks. You recover with help from the team and SE.

Full story: [[story-09-develop-and-release-se|Story 9: develop and release SE]]

**Side story · Story 9: develop and release SE**
The story switches to the colleague who develops SE. They change it, release it and run the benchmark, while you work on.

**Side story · Story 16: use a tool with or without SE**

Back from the release, the colleague mentions that some of SE's tools run on their own or inside SE. The flow cockpit, for example, runs the work of any project that keeps its work in GitHub issues, also one that SE does not manage. You try it on a side project. How the work with issues goes stands on [its own front page](https://github.com/mb-89/se-flow).

Full story: [[story-16-use-a-tool-with-or-without-se|Story 16: use a tool with or without SE]]

**Day 3**

**New: ask why**
SE stops you, and you do not understand why. You ask; SE gives the reason and the book section.

**Day 4**

**Story 12: run the build in streams** (advanced)
A colleague shows you the build plan: three parallel streams with sync points. Not all fit before the deadline, so they backlog one feature. That clips one stream, and two run.

Full story: [[story-12-run-the-build-in-streams|Story 12: run the build in streams]]

**Day 5**

Week 2: your own project

**Day 6**

**Story 2: start a project · Chapter 1**

First, you see that the team's last release went out, with its documentation hosted as pages (Story 5). Then the team gives you your own project. You start it and write the vision.

Full story: [[story-02-start-a-project|Story 2: start a project]]

**Day 7**

**Chapters 2 to 5 · Story 3.2: feed forward a late idea**
You write usage, requirements, candidates and the architecture. A late idea belongs in an earlier chapter, and you feed it forward.

Full story: [[story-03.2-feed-forward-a-late-idea|Story 3.2: feed forward a late idea]]

**Day 8**

**Story 15: share for review and discuss in a call**
You export your design as HTML and send it to two colleagues. The next day they send it back with comments, and SE puts each comment at its place. Some comments are unclear, so you invite them to a video call. In the call you start `se tool call-listener`; the agent follows the call and works the answers in. One change by hand breaks the build, and the agent goes one step back with Git.

Full story: [[story-15-share-for-review-and-discuss-in-a-call|Story 15: share for review and discuss in a call]]

**Day 9**

**Story 11: build your product on two fronts · Chapters 6 to 8**
SE plans the build. Agents work the design front and the build front; a colleague takes a task on their machine. One evening you stay half an hour longer and bless the design input of five more packages; cloud workers build them overnight.

Full story: [[story-11-build-your-product-on-two-fronts|Story 11: build your product on two fronts]]

**Story 3.3: let the flow go on with one sentence**
You open a new session and say that you go on. The agents work, and you read what waits for you.

Full story: [[story-03.3-let-the-flow-go-on|Story 3.3: let the flow go on with one sentence]]

**Story 10: bless a work item**
Your review queue holds work items. You bless the design input of each, then its output.

Full story: [[story-10-bless-a-work-item|Story 10: bless a work item]]

**Day 10**

**Story 5: deliver your work**
You release.

Full story: [[story-05-deliver|Story 5: deliver]]

**Story 7: the retro**
At the end of your first own project, you hold a retro. SE collects the notes and what the sessions reported, and recommends what to change. Notes are cleaned of private information before they leave a session. A colleague mentions that every few retros there is a bigger overhaul.

Full story: [[story-07-se-learns-from-its-own-work|Story 7: SE learns from its own work]]

Off the path

Stories that do not branch from the learning path.

Full story: [[story-04-work-on-a-foreign-project|Story 4: work on a foreign project]]

Full story: [[story-06-remove-se|Story 6: remove SE]]

**Story 13: work with Copilot** (backlogged: Copilot support is not in this iteration)

As a teammate who uses GitHub Copilot, I want to work in an SE project with my own agent. The goal is that the team does not have to share one harness.

Full story: [[story-08-read-the-work-without-se|Story 8: read the work without SE]]

**Story 14: build a CAD design** (backlogged: a CAD showcase is not in this iteration)

As an engineer, I want to design a part in CAD with SE, so that SE shows that its process is not specific to software.

**Decisions and open points**
- You are a developer who uses SE. You join a team that uses SE; the team and SE teach you. SE is a tool, not a person.
- The path is the arc, and the stories branch from it. It is one part of chapter 2, not its centre.
- A side story switches the stakeholder: Story 9 follows the colleague who develops SE. Story 16 grows from it: a tool that runs with or without SE.
- Small ideas join a day; they do not get their own day. Their use cases: ask why (UC4) and recovery (UC2). Share for review and the video call (UC17) grew into Story 15, with undo as one step.
- Off the path: Stories 4, 6, 8 and 13 (backlogged), at the bottom. Story 7 (the retro and the overhaul) closes week 2.
- SE's own book is the template for the documentation SE writes for other projects, the learning path included.
- Open: day 5 (a five-day week; fill it later).
- Streams and backlogging (Story 12): streams exist only inside chapter 7, planned in step 6.7, with sync points between them. They never run across gates or iterations. Backlogged is an attribute with a reason on any trace item; it clips the item and everything below it.

## For authors of the stories

Each day links to its full story, one file per story in this folder. Each story's "Usage" section shows, per row, how a user would like to use SE. A row shows the command or page action and what it must show. These blocks are the acceptance tests (CR-19, 6.1). Each command declares what it does in each place. The places are: in the shell as `se <command>`, in a session as `/se:<command>`, and as a tool for the agent. A place it declares nothing for, it does not appear in. Usually the shell does the mechanical part, and the session form adds a skill, an agent's judgment. A person has no shell in a cloud session, so every act of a person is also reachable as `/se:<command>` or on a page. Where a page exists, the page is the person's place. The shell keeps what is local to the machine, such as opening a local tool. A reserved act (project setting, sentinel override, backlog, bless, gate verdict, release confirmation; F64.a) is refused when the agent runs it. Every command and subcommand prints its help with `-h`; a story shows it once, where the command first appears. Every question about SE goes to one help: `/se:help <question>` in a session, `se help <words>` in the shell. There is no separate explain or why command. Every list takes the same filter language, the one of quackitect's log viewer: words, `name: value`, `and`, `or`, `not`, brackets, wildcards and `/regular expressions/`. A command exists only where it has a mechanical part; for the rest, the person tells the agent in plain words. Help only shows help and never runs a command: when a command does what you ask, help names it and shows how to call it. Each code fence names where its lines run. It names `shell`, `session` for an agent session with SE on your machine, or `cloud` for an agent session in the cloud. Or it names `page` for an action on an SE page, written as the page, a colon and the action. A shell line is the same in every shell: what would differ between shells runs through `RUNME`. A story shows what a user does and sees in the main use. A warning or another small reaction is not a story row: the user sees it when it happens. A side story is told from another stakeholder. "New" marks a small idea with no story yet.
