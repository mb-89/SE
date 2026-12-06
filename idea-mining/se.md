# Idea mining: SE

Source: `mb-89/SE`, `main` at `4242914` (4 Dec), read in `/home/user/SE`; the October Go line at `ff012043` (`git show ff012043:<path>`); the issues (`gh api repos/mb-89/SE/issues/<n>`); obs's Pugh contract in `/home/user/obs/spec/capabilities/pugh-decisions.md`.

Path shorthands:
- `dec/<file>`: `guidance/decision/<file>`; `rules/<id>`: `guidance/rules/<group>/<id>.md`
- `#<n>`: an SE issue
- `go:<path>`: `ff012043:<path>`

Measured against: concept book chapters 1 to 3, the RAID register (with the debt type), the Backlog, the Modularity proposal and the Methods page (gates judge against the kickoff goals; mechanical conditions carry their check as code; suite-only tests), plus the value propositions Modularity and Without an agent. Ideas mined from quack v1 to v5, and the person's verdicts on them, are not repeated. Where SE changed one, only the delta is given. SE's failures (`modularization.md`, `test-impact.md`, `templates-as-tools.md`, `content-map/se.md`, `lessons.md`) are not repeated as ideas.

Verdicts: **adopt**, **adapt**, **reject**. Each idea says whether it **sharpens** something we have (named) or **adds new**. "Adds new" is rated strictly.

SE in one paragraph: a Claude Code and Copilot plugin (5 Nov to 4 Dec, 24 majors) with an SE agent, an integrator, workers, reviewers, a retro agent and a researcher, each in its own visible session; a Go binary on kern (an embedded NATS core); templates for everything agents write; guidance as tagged notes; decisions as HTML decks the person answers. It stopped on 30 Nov at a usage limit and was wound down on 4 Dec with 139 open issues across 7 repositories (#2434). What it did best is in how it talks to the person: decks, a start report that names only what needs action, and guidance that arrives with the template.

---

## The five most valuable ideas for us

### 1. The blessing flow: one page per decision, the problem before the options, three answers

- **Idea:** Every decision the person gets is one page in a fixed order: situation today, what is wrong, what others do, then the options. The person answers each page with Bless, another option, or a comment, in the page or in the chat.
- **Where:** `dec/02-the-decision-note.md`, `dec/09-bringing-decisions-to-the-person.md`, `dec/08-tasks-for-the-person.md`; `templates/decision.md`; worked examples `docs/decision-deck.md`, `docs/deck-state.md`; `components/render/deck/answers.go`; #1567, #1675, #1668, #2004, #708.
- **What it did in SE, and how it went:** **Worked; the person named it as better than quack's.** Details that each came from a failure:
  - The build refuses a decision page without the three sections before the options. Retro decks had shipped prose decisions; the fix covered the class (#2004).
  - One page per answer the person can give on its own. Twelve independent contradictions on one page forced one answer for all (#1675).
  - A verdict given in the chat counts as the page's answer and is recorded the same way (#1567). A comment without a verdict leaves the decision open.
  - A deck shows whether it is open or closed. Answered decks kept their watches until the host's limit, and a Send once reached nobody (#1675).
  - Each option has a one-word short name, for the phone (#708). The verdict names only the chosen option: "In the context of …, facing …, we decided for B · Deck, to achieve …, accepting …" (#1668; asked for twice).
  - Tasks the person must do (grant access, change a setting) are not options: a separate list, "Task 1 of 2", each with what, where and what it unblocks.
  - Cost: the deck needed obs, obs-html and the host's artifact page; about a dozen issues went to Send, watches and layout.
- **Fit: adopt.**
  - Reason: the person rated it best, and every rule in it answers a recorded failure.
  - Sharpens: v1 top idea 2 (lettered questions; the verdict said start from SE's flow); Methods step 8 (verdict); story 3 step 3 and F8 ("record each decision"); the value proposition Without an agent (the deck is a standalone HTML form whose answers file a CLI reads).
  - Touches: F8, UC4, Methods step 8, Backlog "Templates as tools".

### 2. The matrix computes the winner, and the person can move a weight and watch it hold or flip

- **Idea:** The options sit in a Pugh matrix that a deterministic engine decides. The person can change a weight, nudge a mark, veto an option or move the datum on the page; the winner is computed again at once, and the page says whether "the choice holds" or "depends on the weights".
- **Where:** `/home/user/obs/spec/capabilities/pugh-decisions.md` ("The rules", "Printing the verdicts"); `dec/04-the-checklist.md`, `rules/dec-001` to `dec-010`; `components/render/deck/answers.go` (`changes`: weights, marks, vetoes, lifts, datum, rulings, "winner with these changes").
- **What it did in SE, and how it went:** **Worked.**
  - Every mark carries its reason (`{mark, because}`); every option carries `success`, the line that says later whether the decision worked (dec-010).
  - Nine checklist items (class or case, is the problem real, keep what we have, a named loser, fair criteria, right before cheap, what if, undo cost, consistency) are answered on every page. A failed item names the letters of the options it fails, and the engine counts it as one more judged criterion.
  - Sensitivity is seeded draws of the weights, so the same page gives the same verdict on every build. obs prints the verdict as text too, so an agent reads it without opening the page (obs#670).
  - An agent decides its own questions with the same page. Where it prefers an option the matrix does not pick, it must state the weights under which that option wins; nonsense weights mean the preference is wrong (`dec/05-your-own-decisions.md`).
- **Fit: adopt.**
  - Reason: a choice the system computes is the person's v1 verdict on change impact ("the system computes it; the agent does not argue it") applied to decisions.
  - Sharpens: v1 A10 (Pugh, flip the weights, tripwire): the flip is computed, not argued; the general rule "a condition that can be checked mechanically carries its check as code".
  - Touches: Part II design decisions; Methods step 6 (steelman: the runner-up's winning weights are its steelman); F8.

### 3. A start battery that degrades: each probe a registration, a report only of what needs action

- **Idea:** At start, every registered probe measures one capability, all in parallel within 2 seconds. Each registration names its capability, its fallback, its fix and its time limit. The first message is one line when all is well; below it, one line per capability that is missing, with the fallback in use or the fix.
- **Where:** `docs/boot.md` ("The start report", "The battery", "Required components"); `components/start/probe.go`, `probes.go` (11 probes); `templates/boot-report.md`; #1835.
- **What it did in SE, and how it went:** **Worked as built (landed 29 Nov), late.** The trigger (#1835): on 24 Nov no hook ran in the person's session and raw writes passed unchecked, and an integrator waited an hour on a CI the host could never run. Details:
  - Four states: available, fallback, degraded (no fallback; the fix), update (a new major, with the question). A probe that does not answer in time counts as degraded.
  - The hooks probe sends one known-bad write through the real pre-tool path and expects it refused; nothing runs. "Registered" is not taken as "holds".
  - Results go to a record that later commands read (`se start-capability`), so nothing probes twice in a session.
  - A required part that does not load stops the start with one line: `SE cannot start: the required component <name> did not load: <cause>`. An optional one is one line, and the start goes on.
  - The person's words (29 Nov): "it presents findings only if there's something to do".
- **Fit: adopt.**
  - Reason: the person asked for exactly this ("a boot sequence that degrades properly on errors", v4 verdict 5).
  - Sharpens: F2 (the first message), Q5 (cause and remedy), UC1 failures, v5 top idea 3 (tools pass with a loud finding when SE is down), v5 B2 (every rule ships a breach: run one live at start).
  - Touches: F2, F10 (critical findings), Q5, DEP4 (Copilot hooks), Modularity (a probe is a registration in a package).

### 4. Guidance tags: folders are tags, a note reaches every template that carries all its tags, and the resolution is pinned

- **Idea:** Guidance notes sit in folders from general to specific; every folder name is a tag, front matter adds more. A template carries tags; a note reaches it when the template carries all the note's tags. General notes print first. A committed table pins which notes each template gets, so a tag change shows as a diff.
- **Where:** `docs/guidance.md` ("Notes in folders", "Resolution", "Delivery", "Guidance without a template"); `tests/guidance-pins.yaml`; `guidance/guidance-comes-first.md`; #1588, #1626, #1629, #1672; open: #2330, #2165.
- **What it did in SE, and how it went:** **Built and used; whether it found the right notes was never measured.**
  - Checks that held: no orphan note (a note that reaches no template is refused, with "fix its tags or delete it"); an override only from a note that carries every tag of the one it replaces; one name per note; no note over a quarter of the answer's page.
  - Guidance prints before the template's fields, once per session (named, not reprinted); a compaction clears the record.
  - `collect --tags testing` works without a template and adds the depth-0 notes. A tag nothing carries is answered with the tags that exist, never with silence.
  - What went wrong: to pull whole trees, templates listed many tags (the worker prompt 13). The review template resolves 86 notes, about the whole rule book. Nothing checked whether a note arrived when it was needed: #2330 (open) asks the overhaul to check discovery, timely disclosure and use of every skill, each as verified, failed or unverified. The harvest planned about twenty labelled prompts per skill (should trigger, near misses) and never ran them.
- **Fit: adapt.**
  - Reason: the mechanics are sound and small; add the missing measure.
  - Take the resolution rules, the orphan check and the pinned table. Add: a size figure per template (notes and bytes resolved), read by the overhaul; and per note a few labelled prompts that should and should not pull it, run as suite-only tests.
  - Sharpens: v4 top idea 4 (guidance bound to steps, sent once, recorded); the v2 verdict on idea 3 (decisions and learnings travel with the tagging); F8 ("load only what the step needs"), F9.
  - Touches: F8, F9, F25 (overhaul), Modularity (a package's guidance composes into one tree; only SE has the guidance command, #1626).

### 5. The checklist template, from the person's own test specifications

- **Idea:** A checklist is a reviewed template plus separate runs. Each item is one action with one expected result. Checking an item records the result (passed, failed, or not applicable with a reason), never a bare tick. An item may be automated and name its command.
- **Where:** #1643 (the comment of 4 Dec, "Input from the person's test specifications").
- **What it did in SE, and how it went:** **Not built.** The ticket waited for the person's test specifications; on 4 Dec they came in and were mapped:
  - A leading part first: purpose, what it verifies, before you start, what you need. Item 1 is reading it.
  - An item may carry a condition on an earlier item's result; false gives "not applicable", never a silent skip.
  - A risk mark on the list: then every item needs evidence, and leaving one out needs a reason.
  - "Why not rerun": a run may reuse an earlier result with a reason.
  - A failed item becomes an open point or a finding.
- **Fit: adopt.**
  - Reason: it is the person's own material, and it fills in a template the person already asked for.
  - Sharpens: the v2 verdict on idea 1 ("New: a checklist template; a mechanical item is checked by the engine, a judgment item by an agent"); v2 A7 and the v5 C4 verdict (executable stories); gate "Passes when" lists; F16 (release).
  - Touches: Backlog "Templates as tools"; Methods (gate preparation); the story evidence slides.

---

## The rest, by theme

### A. Decisions and the person (F8, F19, UC4, Methods steps 7 and 8)

**A1. The datum is what exists today (delta to v1 A10)**
- **Where:** `rules/dec-003`; #1567.
- **What it did in SE, and how it went:** v1 marked options against "the strongest rival". On 22 Nov a deck put the datum on an option not yet built and weighed the cost to move, and the matrix favoured saving work. The rule became: where something exists, "keep what we have" is an option and the datum; only where nothing exists is the datum the strongest rival. Effort counts only where it is exceptional (`rules/dec-006`). **Worked:** both worked examples follow it.
- **Fit: adopt.** Sharpens v1 A10 and Methods step 6. Touches Part II decisions.

**A2. What reaches the person: the "controversial" test (delta to v4 C2)**
- **Where:** `rules/dec-011`; `dec/01-ask-only-real-choices.md`; `templates/retro.md` (the judged block's `controversial`); #865.
- **What it did in SE, and how it went:** The person, 14 Nov: "Only ask me where you need input. Make non-controversial decisions yourself." A finding goes to the person when it changes a rule, trades one measure for another, the decider is unsure, or it came back after an earlier fix. Everything else is applied and recorded. An option that leaves some other problem unsolved has not lost for that. **Worked:** on #865, SE then decided eight items itself, and three stayed with the person.
- **Fit: adopt** as the list under v4 C2 ("ask by the cost of undoing"). Sharpens F8 and C2. Touches UC4, F22.

**A3. Decide the class, with the instance as its example (delta to v3 B1)**
- **Where:** `rules/dec-001`; `dec/06-one-level-up.md`; #2004, #2021 ("Not picked: fixing only the instances found"); #2420 (one work issue per class, every instance listed, the person's decision of 4 Dec).
- **What it did in SE, and how it went:** The person asked again and again for the class of error to be fixed, not the instance. A decision names the class and rules the general mechanism ("a note can mark itself ignored"); the case it came from is the first example. Retro findings were grouped into classes, one cause and one fix each. **Mixed:** classes made the fixes general, but findings were filed faster than they were done (139 open at the stop).
- **Fit: adopt.** Sharpens Methods step 7 (answer every finding) and v3 B1 (a finding is a sample): the answer is a rule for the class. Touches F22, F8.

**A4. Prepare everything, then ask "Anything else?" (delta to v2 B4 and v3 A9)**
- **Where:** `templates/retro-deck.md`; #2429; `docs/retro-2026-11-24-to-25.md` (the person, 25 Nov).
- **What it did in SE, and how it went:** v2 and v3 made field feedback the retro's first question and its one stop. The person reversed it (25 Nov): "just start them when they are due, do everything that doesnt need me … you dont wait for field feedbck. just ask 'anything else' in the deck, so you can prepare it and i just bless it or correct it." The report goes up first; the deck ends with "Anything else?", default "Nothing else". Nothing waits for the answer. **Worked** for the retros after it.
- **Fit: adopt.** Sharpens F22, story 7 and the v1 verdict on prefilled fields ("bless the whole, review the proposals, or check every field"). Drops the field-feedback stop.

**A5. Every turn ends with what the person is needed for**
- **Where:** `agents/se.md` (Boundaries); `guidance/se/catch-up/01-hard-rules.md`.
- **What it did in SE, and how it went:** The last line of every turn names each decision or action needed from the person, with its link, or says "Nothing from you right now." plus what happens next. Agents below SE end their reports the same way, so SE can pass it on. **Worked;** it is in every role's file.
- **Fit: adopt** as a detail. Sharpens F19 and story 3 ("stays free to talk to you while they work"). Touches C1.

**A6. A research report ends in a decision page (delta to the v1 verdict "explore freely, promote narrowly")**
- **Where:** `agents/researcher.md`; `templates/research-report.md`.
- **What it did in SE, and how it went:** A researcher answers one question in its own session: question, sources (an empty source listed too), findings, then the recommendation as a decision page, and a drafted work item if one follows. It writes nothing else. The learning in the template: the reports of 27 to 29 Nov "were right in substance, and none followed SE's document or decision shapes". **Worked** after the template.
- **Fit: adopt.** Sharpens the v1 verdict (run an agent that is not SE and let it report back): the report has a template. Touches C1, Methods "Prior art before solutions".

**A7. A remark is a note, unless the person says "now"**
- **Where:** #2369 (retro #2326 finding 24).
- **What it did in SE, and how it went:** SE took the person's remarks during the day as orders and delayed queued work. The fix: a remark becomes a retro note unless the person says to act now. **Not built.**
- **Fit: adapt.** Keep corrections apart: F8 applies a correction at once. A remark that asks for no change now goes to the notes. Sharpens F8 and the v4 C3 verdict (disagree and commit). Touches F22.

### B. Start, update and degraded modes (F1 to F3, F6, Q5, DEP3)

**B1. A fallback ladder per outside service, ending in a plan for the agent's own tools**
- **Where:** `guidance/work/without-gh/01-without-gh.md`.
- **What it did in SE, and how it went:** For GitHub the door decided once per command: `gh` signed in; else REST through the proxy; else kern's relay; else the command prints its GitHub steps as a plan, the agent runs them with its own MCP tools and passes the answers back as files. A command never takes a summary or a hand-made copy. **Mixed:** nothing stopped, but "hand GitHub work without gh" cost about 33 steps in 12 days (`docs/retro-2026-11-13-to-24.md`).
- **Fit: adapt.** Each probe's fallback (top idea 3) is one rung of such a ladder. Count the hand steps the last rung costs; the retro reads them. Sharpens DEP3 and F21. Touches the gateway (outside MCP servers mounted behind it).

**B2. The update at start fails open, and names where it moved from**
- **Where:** `docs/start.md` ("Start and refresh").
- **What it did in SE, and how it went:** The start hook ran the update before the agent got control. A remote that could not be read, local changes or a conflict started the session with what was in place, saying so in one line: `SE: <old> (<commit>) -> <newest>`. A development checkout stayed. **Worked** for local sessions; cloud snapshots still ran old SE until it was in the hook.
- **Fit: adopt** as a detail. Sharpens F3 and Q6. Trial start before the switch is already the v2 F4 verdict.

### C. Guidance and agents (F8, F9, F32, Modularity)

**C1. A note carries its own implementations; tool files are generated from it**
- **Where:** `docs/guidance.md` ("Implementations and projections"); #1626 (the person, 22 Nov: "the truth is always in the markdown").
- **What it did in SE, and how it went:** A note may carry one block per tool: a linter setting, a check's configuration, a test command. One command writes the tool files from the notes, in a part marked as generated, and a check refuses a file that no longer matches. Lists (the rule book, all guidance) are queries, never stored. The design's example: the note "Short lines" writes `[tool.ruff] line-length = 100`. **Built (`implements <path>` blocks in `scripts/se_guidance.py`); no note used it by the stop.**
- **Fit: adopt.** It is the mechanism for the general rule "a condition that can be checked mechanically carries its check as code". Sharpens Q10 (remove a rule with its note) and R2. Touches Modularity (a package's monitor and hook rules), F32.

**C2. Agent files hold only the role's box and its tags**
- **Where:** `agents/*.md` (407 lines at `main`, 1,273 at v24, content map); `docs/guidance.md` ("Moving SE's guidance into notes").
- **What it did in SE, and how it went:** Each agent file kept its name, its boundaries and the template whose guidance it collects first. Procedures moved into tagged notes. **Unclear:** done on 30 Nov, four days before the stop.
- **Fit: adopt.** Sharpens Modularity ("provides: skills, agents, guidance") and C1: an agent is a box, guidance is shared. Touches IF1 (both harnesses read the same files), Q13.

**C3. A learning is at most three sentences, right against wrong (delta to v3 A10)**
- **Where:** `rules/wrk-013`.
- **What it did in SE, and how it went:** Before a role ends its run, each mistake that teaches something becomes a rule or a note in the repository: at most three sentences, the right way beside the wrong one. **Mixed:** it stopped repeats between runs, and it also grew the guidance (0 to 6,030 lines in a month, content map).
- **Fit: adapt.** Take the shape for F8's corrections; let the overhaul (F25) prune them, as R2 asks. Sharpens F8 and the v2 verdict on idea 3.

**C4. Which text wins when two say opposite things**
- **Where:** #1672.
- **What it did in SE, and how it went:** A read of all guidance found twelve contradictions. The person's order for later ones: the person's decision wins; else the newer, more specific text; else the rule's own note. The losing text is corrected in the same change that finds it. **Worked:** all twelve were settled in one pass.
- **Fit: adopt** as a line under Methods "One point of truth". Touches F25, R2.

**C5. A writer works in four steps, and whole-document rules run in a last pass**
- **Where:** #1928 (the person's decisions of 29 Nov).
- **What it did in SE, and how it went:** Learn the shape (template), plan where each fact goes, fill, then one clean-up pass over the whole document, since "one fact once" is visible only across the whole. While writing, a rule break is a warning plus a local note; the notes must be resolved before commit. Checks are mechanical only, no model judge, and a hook adds at most one second. **Not built.**
- **Fit: adopt** as details. Sharpens F32 (which rules run per write and which at the end) and the v4 C3 verdict (notes resolved before a push).

**C6. No hidden pass longer than 30 seconds**
- **Where:** `rules/wrk-014` (the person, 2 Dec); retro #2326 ("hidden multi-pass model phases cost minutes per turn").
- **What it did in SE, and how it went:** No revision, critique or review pass the person cannot see runs over 30 seconds: act, show the result, fix in the open. **Unclear:** by judgment, two days before the stop.
- **Fit: adapt** as guidance under Speed, not a requirement. Sharpens the Speed value proposition and F19.

**C7. Delegated agents run as visible sessions with a templated brief**
- **Where:** `rules/wrk-009`; `guidance/se/catch-up/02-procedure.md` step 6; `templates/integrator-prompt.md`, `worker-prompt.md`.
- **What it did in SE, and how it went:** The person (24 Nov) wants sessions they can open, never blocking in-chat sub-agents. Each session starts from a filled prompt template; the start refuses any other prompt. **Worked** for visibility; under Copilot every session is a full billed run (`docs/copilot.md`).
- **Fit: adapt.** Sharpens C1 and C2 (how workers run) and F19. Note the cost for DEP4.

### D. Templates and working without an agent (Backlog "Templates as tools", Without an agent)

**D1. Work is judged by the inputs it started with**
- **Where:** `rules/gen-006` ("Frozen inputs"); `docs/templates.md` ("Names"); `docs/method.md` ("What integrate runs": the field report judged at its "Tested against" commit).
- **What it did in SE, and how it went:** A piece of work records the template versions and rules in force when it starts, and is checked against them until it closes. Newer inputs come only by opt-in (`se templates renew`) or on reopening. The trigger: drafts refused for a form introduced after they were answered, and a kern retro report written on SE 13.2.0 refused twice by an integrator on 23.0.2. **Built 4 Dec; one retro recorded its frozen inputs.**
- **Fit: adopt.** Sharpens "gates judge against kickoff goals": the kickoff also freezes the templates and rules the step is judged by. Sharpens the v2 verdict on idea 4 (a returned form bound to what it showed). Touches F18, F26.

**D2. "Not in input" is always allowed, and a field may demand a verbatim quote (delta to v1 C2)**
- **Where:** `docs/templates.md` ("Fill", "Filling templates from material", the Pump X example); `src/skills/fill-templates`.
- **What it did in SE, and how it went:** Every field accepts "Not in input", which passes the check and is listed for the person (`se templates documents`). A field marked `quote` must quote the raw input word for word, or the fill refuses. **Worked** in the tested example; little real use.
- **Fit: adopt.** Sharpens F8 ("ask for information it lacks, instead of assuming it") and v1 C2 (TBD that is counted): the quote rule makes "grounded" checkable. Touches the v1 verdict on prefilled fields (a source per field).

**D3. Measure the guidance lines that restate a template's shape**
- **Where:** `docs/what-should-be-templates.md` ("Skills and agents that get smaller").
- **What it did in SE, and how it went:** A survey counted the agent and skill lines that state a shape a template holds: 179 of 2,551, 28% of the decision skill. Once the template exists, the prose names it and stops repeating it. **Worked as a survey.**
- **Fit: adopt** as an overhaul measure. Sharpens F25, R2 and Lean output for SE's own guidance.

**D4. A filled template is a type only the template engine makes**
- **Where:** `docs/templates.md` ("The filled template is a type"); `guidance/parse-dont-validate.md`.
- **What it did in SE, and how it went:** In Go, only the fill constructs `template.Filled`; across the bus its JSON carries a seal. A target that writes (GitHub, a claimed path) takes only that type, so no path writes unchecked text. **Worked:** a later change "was wiring" because `fill` and `accept` existed (retro 11-13..24, #1758).
- **Fit: adapt.** Sharpens Backlog "Templates as tools" and the Modularity contract: the template contract answers a sealed value; writers accept nothing else.

### E. Retro, overhaul and self-improvement (F21 to F25)

**E1. Retros fall due by what came back, and their share of time is held**
- **Where:** `docs/fleet.md` ("Retro due", "Overhaul due"); `components/review-due`; v21 ("keeps retros near 10% of the time").
- **What it did in SE, and how it went:** One place computes when a review is due. A landing counts 1; an escalation, a refused landing, a red main or a usage-limit stop counts 5; filing new work counts nothing. A minimum gap, derived from the time past runs took, keeps retros at 7% and overhauls at 3% of the time (person, 29 Nov: "should not eat more than 10%"). **Unclear:** landed 29 Nov.
- **Fit: adopt** as details. Sharpens F22 (the 20* landings: failures weigh more) and F25, and the Backlog "Self-improvement loop" (a control loop).

**E2. Each fix gets a home, in a fixed order (delta to v3 A1)**
- **Where:** `templates/retro.md` ("Classes and homes"); `go:spec/retro.md`.
- **What it did in SE, and how it went:** A class's fix lives in the first home that holds, in this order: check, refusal, gate, prefill, checklist line, command, setting, sentence. **Worked:** retro #864's classes were found fixed in their homes by the next retro.
- **Fit: adopt.** Sharpens F23 and v3 A1 with the full order, prose last. Touches R2.

**E3. Three tooling questions every report answers**
- **Where:** `templates/standing-questions.md` (the person, 26 Nov).
- **What it did in SE, and how it went:** Every agent report answers "What took the longest, and why?", "What tool did you wish was present, and where does it belong?" and "Tooling starfish: start, stop, keep, more, less". "None" does not count. **Worked:** the answers gave concrete tool requests, such as the suite options workers scripted by hand (#2359).
- **Fit: adopt** these three only. Sharpens F21 and F23 (the retro proposes tools from them). The other 13 standing questions: see Rejected.

**E4. "Fix not reached" is not "fix failed" (delta to v1 E4 and v5 A1)**
- **Where:** #2216.
- **What it did in SE, and how it went:** A problem came back after its fix landed; 8 of 11 workers ran an SE older than the fix, and the retro asked for the same change again. The proposal: compare the version each recurring session ran with the release that carries the fix. **Not built.**
- **Fit: adopt** as a detail. Sharpens F22 (score the last retro's changes) with F18 and Q14 (versions logged at session start).

### F. Timing, the bus and components (Q2, Q15, Modularity)

**F1. Every command declares a time class (delta to v3 A3)**
- **Where:** `go:spec/budgets.yaml` (`classes`, `command_classes`); `guidance/discover-cheap-load-late.md`; #1928 (the person, 29 Nov: "Avoid stuff that takes longer than a second").
- **What it did in SE, and how it went:** Each command and hook named a class by what it waits on: instant 1 s, local 10 s, GitHub 60 s, build, battery. A check refused a command in no class. Overruns were logged, not refused. **Worked:** the overruns were visible (start status over its second 11 times); hard limits had refused correct work (#2023).
- **Fit: adopt.** Sharpens Q2, Q15 and the Methods "Timing budgets": the list of interfaces is the class table. Touches the SE gateway (each command defined once carries its class).

**F2. A call's deadline counts silence, not length (delta to v4 G4 and v2 G4)**
- **Where:** `docs/go-core.md` ("Progress and long calls", "A call given up").
- **What it did in SE, and how it went:** A long call streams lines and a beat every 5 s. The core fails a step only after 10 minutes without a word; a step that beats runs as long as it lives. A caller that gives up or dies stops the call, and only that one. **Worked:** proven by kern's contract tests against both fakes and the real core.
- **Fit: adopt.** Sharpens Q15 (progress once a minute) and the Modularity contract.

**F3. One writer per subject, enforced by the bus**
- **Where:** `docs/go-core.md` ("Single writer, enforced by the bus"); `go:spec/index.md` ("What v5 learned").
- **What it did in SE, and how it went:** Each component instance had its own NATS user that may publish only on its own subjects. v5 had shown that one value computed in two places drifts (one fix touched 11 files). **Worked** in kern; no breach recorded.
- **Fit: adopt.** Sharpens Modularity "A contract": a subject has one provider, and the bus refuses another. Fits the open point "one NATS account per session".

**F4. Every prototype has a declared fate, checked at commit**
- **Where:** `docs/scripts-become-components.md` ("The fates", "The rule").
- **What it did in SE, and how it went:** Every tracked script had a row naming its fate: Go component, stays Python, ad hoc, door, launcher, data. A new script failed the commit until its row existed; the ones still standing were named as warnings. **Mixed:** the inventory held; the ports stalled (16 open at the stop, the code doubled).
- **Fit: adapt.** Sharpens Modularity "Languages" (a prototype goes to Go or out) with the RAID debt type: a registered prototype is debt with its fate named. Make deletion the default fate.

### G. Switching off (F11, Q9)

**G1. A bypass bound to one tree, with an expiry and the person's words**
- **Where:** `docs/fleet.md` ("Godmode").
- **What it did in SE, and how it went:** On "push this now", one exact tree passed SE's gates for a set time (60 minutes by default). The lease recorded the tree, the person's reason and the expiry, and was used up by the landing. The public check never took a lease. **Unclear:** built in the last days (2 to 4 Dec).
- **Fit: adapt.** Not the global switch v4 rejected. It adds a third scope to F11, "this one landing", narrower than the session. Sharpens F11, F12, Q9.

---

## Rejected, and why

- **A due retro blocks all new filing** (`docs/fleet.md` "Blocking"): an agent got around it with a raw `gh issue create` (#1811), and retro debt still piled up. The retro must not stop the work (F22 runs beside it).
- **A release needs no yes from the person** (`rules/dec-011`, 24 Nov): story 5 and F16 keep the person's confirmation.
- **No SE version recorded in projects** (`docs/method.md` "The pin", #1767): it solved pin fan-out, but sessions then ran stale SE. F18 and the Modularity lock decide this differently.
- **Hand-written lists and tables refused in system Markdown** (#1928): a hard refusal of honest writing; the Backlog's "Generated applicability matrix" and "Filterable traces" cover the need softly.
- **Port parity held by recorded Python answers** (`guidance/python-ad-hoc-go-system.md`): golden answers again (v5 audit: 95% removable), and our design avoids ports.
- **All 16 standing questions on every report** (`templates/standing-questions.md`): too heavy for each report; E3 keeps the three that produced tools.
- **Template repositories with import adapters run before every fill, and overlays** (`docs/templates.md`): parked with the v1 verdict on override layers; a network read per fill.
- **Every module lands switched off, proven by recorded outputs** (`docs/harvest-2026-11.md`): goldens again, and switches pile up (R2).
- **The harness's question dialog switched off for good** (#1567): decisions go as decks (top idea 1), but a short question for missing information (F8) needs no deck.
- **GitHub issues as the work store** (`rules/wrk-001`, `wrk-002`): 139 issues were open at the stop across 7 repositories (#2434). F5 keeps state in the project's repository, readable without SE (IF3).
- **The outside-text envelope** (`docs/harvest-2026-11.md` "Text from outside"): it guards unattended issue intake, which we do not have. Revisit with "Autonomy".
- **The Stop hook that refuses a stop** (`docs/fleet.md`): already rejected for v4 and v5.

## The person's verdicts (6 Dec)

- **1 Blessing flow** and **2 the decision matrix that computes the winner:** adopt.
- **4 Guidance tagging:** templates with up to 13 tags show something went wrong. Adopt a size figure per template.
- **A1 The reference option is what exists today:** adopt.
- **A4 The retro prepares everything and ends with "Anything else?", without waiting for field feedback:** adopt.
- **D1 Work is judged by the template and rule versions it started with:** adopt.
- **C6 No hidden pass longer than 30 seconds:** no hidden passes at all. Do not use the Copilot feature that runs hidden passes.
- **G1 A bypass bound to one tree, with an expiry:** rejected. The old "god mode" becomes one option: switch every guardrail off at once, logged and audited (now in F11).
- **3 Start checks that degrade** and **5 the checklist template:** not discussed; the earlier verdicts already ask for both (quack v4 verdict 5, quack v2 verdict 1).
- Other ideas: no verdict yet.

## Next (person, 6 Dec)

Next week: finish the first pass through Part II and Part III. Only then work the adopted ideas into the book, carefully, so it does not overflow again. Spend real time in the design phase.
