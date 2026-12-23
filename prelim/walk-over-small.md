# The small ones

These 749 decisions are not in [the walk-over](walk-over.md): nobody will notice them, or a word changes them later at no cost. 58 more belong to a question there. 20 fell out, for later work took them over: no web server (4); se config is gone (4); looks at designs and packages, prepared looks (3); the old item templates (2); numbers that a later commit made anew (6); the owner decided it since (1).

`prelim/walk-over.py` writes this file from the commit messages.

## In provisional/dev

**showcase -h shows its help and installs nothing** (bbbc2c95f)

- A help word anywhere after showcase skips the install; instead of only as the word next to it; the help itself is found the same way; if no, one condition in Run changes.
- A wrong word after showcase still installs SE first; instead of a refusal before it; the design leaves this as it is; if no, Run must read the words of showcase itself.

**PG2.2 The returned form, ready for the review (#2559)** (43b01ae15)

- The build stands on the fields of #2558, from work/PG2.1 e110c0d0b; instead of waiting for its bless. If no: this branch waits for it.
- A wrong answer is named in words, such as "one of test, inspection"; instead of the raw rule of the template. A person cannot read that rule. If no: one function in kinds.go goes.
- A field with a fixed form and no help text shows no raw pattern; instead of the pattern that the design of #2558 (W11) shows. If no: one line in shape.go.
- The person gives the file in the chat and the agent runs the tool; instead of a command /se:form as well. If no: one line in the manifest.
- The five refusals and the wrong answer have numbers pag-007 to pag-012; instead of the names form/... of the design. The register of errors is newer than the design. If no: nothing else has a number.

**The last JSON files that people edit are YAML (PS2.14)** (f28bdd17c)

- The JSON inputs of chapters 4 and 5 become YAML too. Instead of: leaving them for #2739, which removes their scripts. Why: "one data format", and #2739 waits for other issues. With a no: those 16 files and 7 scripts go back.
- The table of the contract cases, cases.json, becomes YAML although a program writes it. Instead of: keeping it as JSON. Why: the same generator writes all tables of cases, so one format needs no second writer. With a no: a second writer.
- A run and an event inside a case are still given to SE as JSON. Instead of: YAML there too. Why: Claude Code sends JSON. With a no: nothing to change, it is their protocol.

**BD1.1: what the owner sees, and the provisional decisions** (1e7c8251f)

- The files have the form of the requirement template on work/PS2.7, which you have not blessed; instead of the headings that #2635 describes; why: the design says that the template wins; if no: the 74 files are written again in the other form.
- The template got two things: a part can name its own sources, and a requirement or a part can be marked as backlogged; instead of losing this; why: 10 requirements and F47 and F64.d need it; if no: that information needs another place.
- Where one sentence verifies all parts of a requirement, each part has that sentence; instead of one sentence for all; why: the template wants one for each part; if no: the template gets a field for the whole.
- The files are in requirements/ at the top; instead of docs/requirements/; why: stories/ and use-cases/ are there too; if no: the folder moves, and three scripts follow.
- F33 names use case 4 as well; instead of only the two value propositions; why: SE warns about a requirement that no item leads to; if no: the warning needs an exception.
- Three parts of Q2 and one of F32 got a short name; instead of none; why: the template wants a name for each part; if no: change the names in the files.
- The conversion was checked with the cockpit's trace file, which came out the same; instead of a converter in Go that is committed and deleted again; why: it proves more with less; if no: nothing changes in the files.
- 69 notes say that the moved requirements mean what they did; instead of 302 open looks; why: only the place changed; if no: se check opens these looks again.

**Remove the request that nobody answers** (ec8d5e8c3)

- The rule chk-002 (a link names an item) stays in the register; instead of removing it too; it is in help, examples and settings, and its number may not be used again; if no: it moves to gone, in an issue of its own.
- contracts.md of chapter 6 is corrected by hand; instead of running its script; the script lags behind the stories and would undo newer lines; if no: the script is repaired first.
- DEC-U24 gets one line that says what the push asks now; instead of a new record; the decision itself stands; if no: a new record replaces it.

**Provisional PS7 #2521** (c0976660b)

- The rules stand in se.md, the one text for how the agent talks; instead of two notes in se/process/guidance/chat/ as #2521 says; why: no step reads such notes yet (its open point 1), and #2914 chose se.md too; if no: the lines move into notes, and each step gets the tag chat.

**Provisional VC2.8 #2911** (e2c4ce42e)

- The build goes in before the owner blessed the design of #2911; instead of waiting; why: the cleanup runs only from main, so nothing changes for real yet; if no: this merge goes out alone.

**The status bar shows a new project at once** (ad0295bed)

- Claude Code now tells SE also when a shell call or the tool se_new ends; instead of only when a file edit ends; the design counted on that message, and it never came for se new or git clone; if no, the bar sees the project only at the next file edit.
- Each shell call costs one more short message to SE on this machine; instead of a list of the commands that can make a project; a list would miss some; if no, the second row of the hook table names fewer tools.
- A second project shows at once only when the shell goes into it and it is a project of SE; instead of a look after every call; it keeps a tool call as cheap as before; if no, the look runs at every shell call.

**An agent looks at what rests on a changed text, and the person sees only the misfits (#2996)** (543bccc6b)

- An agent may say that a place still fits, with a reason for each place; instead of only you; because one change asked you 47 times; if no: the agent asks you again, one sentence in se.md goes back and se fits refuses an agent.
- The agent changes a text that is yours only when your words already say how, else it goes into the issue; instead of always changing it as before; because you decide your texts; if no: one sentence in se.md.
- A test that waits in an issue closes only its own look, and its code is not opened; instead of counting as "the test follows"; because nothing followed yet; if no: one line in ripple.go.
- The check on GitHub also sets the default branch (git remote set-head); instead of the full clone alone; because the full clone alone found 14 old looks that main settled already; if no: these 14 make each pull request red.
- The remedy in a finding names only the reason, not the issue; instead of both; because the agent's text explains the issue; if no: one more half sentence per finding.

**BD1.2: what the owner sees, and the provisional decisions** (bbafbb668)

- The files use the entry template of PS2.8, which you have not blessed; instead of waiting; why: you asked for work now; if no: the files follow the form that you bless. The rule for docs/raid.md did not come with it.
- The board's table goes now; instead of a table that stays and a test that compares; why: the newer rule is one source, as for the requirements; if no: the table comes back from Git.
- tools/raid.py goes, and a Go test has its rules; instead of a Go function that only a test calls; why: its table is gone, and SE counts functions that nothing calls; if no: the script comes back and reads the files.
- The heat map is not kept; instead of a table made by hand; why: probability and impact are fields, so a page can draw it; if no: a small tool writes it.
- Each file has its ID as a field too; instead of only in the name; why: SE knows an item by this field, and the requirements have it; if no: SE must learn IDs from file names.
- R1 and R2 have a tripwire that I wrote; instead of none; why: the template wants one for a high risk; if no: write your own words into the two files.
- An entry without a link to a requirement gives no warning; instead of 86 warnings; why: a risk serves nothing; if no: each entry needs a link.

**MOD1.9: the command line imports no code of Work and Settings for a folder above projects** (7764c786c)

- MOD1.12 waits for the module host only; instead of the whole group MOD1.9 (OP1); it needs nothing of the commands. If no: nothing changes, both are built.
- The group card gets no code of its own but this fix; instead of a program of its own for the command line; the design says so, and MOD2 step 4 moves the last commands. If no: the module cli gets its own program then.
- sio.Below holds the list of folders; instead of a longer list of exceptions for the command line; the list may only shrink. If no: one line in pending.yaml.
- The refusal of the guard has the number hub-080; instead of its old ID hub.module.other; main gave each error a number. If no: another free number.

**MSG2.1 No example of a finding that no writer writes** (dfd91fd5b)

- A test now refuses an example whose writer is gone; instead of only the removal of this one; the same can happen again; if no, one condition in the test of the examples goes.
- ch6/i2/contracts.md stays as it is; instead of a page written anew; on main it is still the written record, and only the branch of MSG2 writes it from the contracts; if no, the merge of MSG2 brings the new page.

**A gate gives the agent the brief for the fresh reviewer, and the gates stand in steps/gates (PS5.1)** (d62cef44c)

- steps/gates holds no state; instead of a state in two places; because the Work queue derives it; on a no, Process writes a state there again.
- The brief names files and gives no file texts; instead of texts cut by the backlog (#2526); because that cut is not in main; on a no, the brief waits for #2526.
- SE starts no reviewer by itself, the agent does; instead of a session that SE starts; because SE starts no session today; on a no, this waits for the start of an agent.

**A list of the board's views and where each one is now (BD1.3)** (20594eebf)

- The list was made from the board's export in this repository; instead of the board itself; why: the published board has no data that an agent can read any more; if no: save the elements file and run the tool once with it. Do this before you retire the board, for the list cannot show a view that the export left out.
- The step models have the process files of SE as their home; instead of the export; why: SE works with those files; if no: change one row of the table in the tool.
- The chapters and the cards of the methods page stay in board-export/; instead of pages; why: no page for them exists; if no: they need a home first.
- The reviews of the gates are open; instead of the cockpit's records; why: these records are not in the working tree; if no: name the place, and the tool checks it.

**The bless of a gate's issue passes the gate, and nothing else does (PS5.2)** (e29854fc2)

- The bless of an issue is the verdict; instead of a verdict of its own with a request and buttons; because you said that a gate is just an issue; on a no, the request gate/verdict comes back.
- You see a gate only when its reviewer says "passed"; instead of each review; because agents repair the rest first; on a no, a failed gate is handed in too.
- Without the flow tool you type y in your own terminal; instead of no gate without GitHub; because such a project would stop at its first gate; on a no, the question goes and those projects pass no gate.
- "Passed with fixes" is a bless with "forward to #12: the fix"; instead of a list of fixes on the gate; because the flow tool has that way for every issue; on a no, a gate keeps fixes of its own.
- A gate that passed by its line before asks once for your bless; instead of taking the old line; because an agent may have written it; on a no, old lines count.

**Provisional DOC1.2 #2634** (78d60bb4b)

- In a folder above several projects SE still points to those projects first; instead of always to se new; why: main got that line after the branch; if no: one call in config.go goes.

**A full test run passes on an empty Go module cache** (725e7e99c)

- The cloud setup fetches the modules, and a test that still lacks one is not run and says why; instead of a skip only, or a failure; a skip alone leaves a warning in each new session; if no, one block of tools/cloud-setup.sh goes.
- A fetch that fails is one line, and SE stays installed; instead of a failed setup; the session matters more than one test; if no, the setup must stop there.

**PG2.2 The returned form, ready for the review (#2559)** (6d3426d3b)

- The daemon may now write the items under docs/, and SE reads a form from the home or the temp folder; instead of leaving that to another issue. The real program refused both. If no: a form cannot come back.

**The preparation of a gate settles the open notes and the points of earlier gates, and the issue asks for the backlog (PS5.3)** (b0009d014)

- The end of the preparation settles the notes; instead of a call that opens a gate; because the state of a gate is derived; on a no, the check moves into the review.
- An agent sees only the names of the notes, you see the texts in your own terminal; instead of giving the agent the texts; because a note is private; on a no, `se 6.9` shows the agent the texts.
- The gate reads the notes as the retro does; instead of starting the collector notes/collect; because one reader is enough; on a no, the collector starts and the gate asks it.
- "Into the work" for a backlogged item is a line "forward to #12: ..." with your bless; instead of a file with your answers; because a bless has that way already; on a no, SE keeps a file docs/review/<gate>.md.

**The documentation of SE is one page: se snapshot docs (PG15, #2575)** (ecbf33f3d)

- SE draws the page itself, in the look of the cockpit; instead of obs-html; obs is not installed with SE, so no session could make the page; if no: docs.Content gives its rows to the frame of obs.
- The learning path is stories/README.md; instead of a new file book/learning-path.md; the text stands there already; if no: one constant changes.
- Rules and errors are a chapter of their own; instead of part of the glossary; they are 417 entries; if no: one line changes.
- No chapter for the concept book; instead of a link; the repository has no such book now; if no: one more part.
- / and /dev/ show the same page of main; instead of a page for each release; SE has no release yet; if no: the workflow gets a second step.
- The site is built after each merge (after_merge in flow.yaml); instead of by hand; the page would grow old; if no: that word goes.
- docs.Resolve is not built; instead of a call that finds the nearest topic; nothing uses it; if no: help.Answer gives it.

**S counts what traces to nothing; Q and N have their writers already (AB5.6)** (64ac1871c)

- Only S is built; instead of new writers for Q, N and S in se mcp; why: newer work gave each count its writer in SE's background program, and a live try in a new project showed N 1 after a note and Q 2 for two waiting cards; if no: nothing to undo here.
- Q stays "?" where se-flow never read the cards on this machine; instead of a question to GitHub; why: SE asks GitHub nothing, se-flow is the one reader; if no: SE needs a token and a reader of its own.
- S counts the open findings of the rule chk-028, so such an item is in W and in S; instead of in W alone; why: story 3 says that S has the trace errors, and the test on the issue asks for S 1; if no: this one commit goes back.

**The README of the cases says that the trace reads them (#2993)** (4c585ba10)

- A case whose run still calls "pending" is no test; instead of counting it as "not run"; because no run can ever pass it; if no, 13 requirements show pending cases too.
- The missing tests are written in this build; instead of leaving 19 open as the design says; because the order asked for it; if no, take out the new tests of C12, Q7 and Q13.
- 31 other requirements got a serves line above a Go test that already checked them; instead of a second test; because the test was there; if no, that line goes and the requirement is a gap again.
- A requirement counts as tested when a test names one part of it; instead of asking for each part; because the trace works so today; if no, the trace must read parts.
- The table that compares options, titles of decisions and rows that begin with "Backlogged:" are no requirements; taken word for word from work/CK2.2, instead of joining that branch; because it conflicts with main in 13 files; if no, 31 false gaps come back.
- For a case that did not run, the remedy is se test --all; instead of the file of the case; because se test takes no JSON file; if no, se test must learn these files.
- TestTheTraceOfSE fails when a requirement has no test and no reason in its list; instead of only showing it; because the list then stays true; if no, take the list out.
- C12 is broken in one place, se/internal/testsel/canrun.go, which asks whether the project is SE; the test names it, instead of a repair here; because the repair changes se.yaml, which is yours; if no, the setting guard.tests.direct replaces it.
- When work/CK2.2 comes, its new warning can name tests in files that got a serves line here; not handled here, because that rule is not in main; if no, the rule needs an exception for modules.

**SE has no web server** (5e196a489)

- The comments of a returned copy still reach no command; instead of connecting them here; no issue holds that part yet, and it comes with the pages of #2560; if no: an issue for it comes first.

**Provisional CK6.1 #2542** (87042e304)

- This join holds #2762 (MOD1.14) as well; instead of a merge of its own; why: the branch of #2542 has all of it, on its larger server; if no: both go out together.
- A file of another tool with broken front matter gets no finding in the editor; instead of one; why: main decided that for se check; if no: one condition in findings.go goes.

**A late change gets a review as big as what it touches, at each gate that it reaches (PS5.4)** (f22203655)

- The base is the last review, also one that you have not blessed yet; instead of the last blessed text; because a repair then needs only a small review; on a no, each repair before your bless is read as a whole.
- "Checks only" keeps your bless with no question; instead of a new issue; because there is nothing to judge; on a no, each late change brings an issue.
- A file of no known form counts as touched; instead of being ignored; because a review must never be too small; on a no, such a file needs the checks only.

**Merge branch 'provisional/2993' into provisional/2990: a pass of the test command counts for the trace (#2990)** (5a0cdcfa4)

- The branch stands on provisional/2993; instead of on main alone; because both change how results are kept; if no to 2993, take the one commit of 2990 out and apply it to main.
- A pass that holds stays when se test runs later on the same files; instead of going away with that run, as a test showed; because nothing changed in between; if no, a plain se test brings "not run" back.
- A test that se test saw fail stays failed for the same code, also when only a page changed since; instead of for the same files only; because se build commits and the name of the state changes; if no, the pass of the command wins.
- The pass counts for every test that serves a requirement, also for one that the command leaves out; as in the design; if no, SE must read what each test tool prints.

**Merge branch 'provisional/2990' into provisional/2979: a new file selects the tests that walk its folder (#2979)** (60c71db5c)

- SE reads from the code of a test which folder it walks: a call that walks, and a path that climbs out of its folder; instead of a mark that people write above the test; because nobody has to remember it; if no, a comment line like "se: suite-only" says it.
- Only a file that came or went counts; instead of each changed file too; because each edit would then run about 20 more test files; if no, one condition goes.
- Only the test file that walks runs; instead of its whole package; because some packages take minutes; if no, the choice is per package.
- A test that opens the tree through files.Real is not chosen, such as the case runner; instead of running it for 3 minutes at each new file; if no, one word goes back into the pattern. se test --all runs it.
- Only Go tests; instead of Python and JavaScript too; because the find was one of Go; if no, those runners need a list of their own.
- The hook after an edit and the background runs do not ask for these tests; instead of an error finding at each new file; because se test and se push run them; if no, both must read the tree.
- The branch stands on provisional/2990; instead of on main alone; because the tests of all three ran once together; if no, its two commits apply alone.

**A gate preparation ends only when each step gave its output, and asks for what no requirement needs (PS5.5)** (a5c79ba15)

- The section "Pruning" of the preparation holds the answer; instead of one line "Pruning: none" in the chapter; because F61.h asks of every item; on a no, the one line comes back and the section goes.
- A step is left out with its own line "Skipped: <why>"; instead of a list of pruned steps in the chapter; because the steps have that line already; on a no, the chapter names the steps that it leaves out.
- When SE cannot read the trace it warns and goes on; instead of a refusal; because the missing steps are checked anyway; on a no, a gate waits for SE's daemon.

**Every open point has a criticality and a place to go (PS2.12)** (7fd6dfac8)

- This branch holds the builds of the gate steps too (#2515, #2516, #2517). Instead of: the open points alone. Why: the check of a point is a part of the verdict, and that is built there. With a no: the check moves to the line "Verdict:".
- An open point may go to the backlog. Instead of: only an issue, a later chapter or you. Why: #2517 has that place for a point already. With a no: one word leaves the shape, and each such point needs an issue.
- The old word "decision" in a notes report is refused, with "write open point". Instead of: taking both for a while. Why: one word for one thing; no report here has it. With a no: one more row in the table of the dispositions.
- A review that has its verdict is not checked again. Instead of: every old gate out of date once. Why: you gave that verdict on the text as it was. With a no: old reviews need the new section.
- The findings of a retro keep their own shape. Instead of: the same table there. Why: each has one action and nothing open; the design says so too. With a no: the retro's text writes its open ones with the same function.

**PS3.8: the sentinel is the only guard of a tool call, and a live test shows each of its duties** (a859d0b14)

- Almost all of this issue stood on main already: the shell hook, the old guard and its lists were gone, and their duties are rules of the sentinel; instead of building them once more; so this branch adds the join with work/PS3.4, the proofs and one text; a no changes nothing.
- The working folder reaches the sentinel as the field cwd, as main has it; that is the contract change of the design; a no would take the rules on files outside the repository away.
- A real test asks a live daemon for each duty at once (R1); instead of a session with a model; it costs no model call; a no puts a test with a real agent in its place.
- The rule tests.direct says which setting makes it strict now (guard.tests.direct); its text named a setting that is gone; a no brings the old text back.

**CK5.8 The release case Q2.vb asks for the step that SE proposes now** (6ce669864)

- The case was wrong, not the answer: the first step of a new project is now need, and was kickoff before; instead of a change to the agent; the agent names need and docs/need.md within 10 seconds; if no, the first step of the small process gets its old name.
- The case takes any of eight wordings that name the step; instead of one exact text; an agent never says it twice the same way; if no, the list in the case gets shorter.
- F19.v and S3.r3 asked for kickoff too and are repaired with it; instead of cards of their own; it is the same word; if no, both go back.

**One template for each requirement, its facets inside it (PS2.7)** (6c5809e54)

- SE knows a facet such as F31.a from the front matter, and checks its letters, name and text: the open point OP1 is built. Instead of: an issue of its own. Why: without it each "serves: F31.a" names nothing. With a no: the file facets.go and its rule go.
- A requirement of one sentence has one facet with no letter. Instead of: the verification on the requirement itself. Why: each unit then has its verification in the same place. With a no: the form cannot say which field is required.
- No requirement moves into the new form here. Instead of: turning today's table into files. Why: that is the work of #2635. With a no: that work starts now.

**CK5.6: se release sends the files and the pages of a release to the places that the project names** (9b33a5f4f)

- This branch joins work/WQ4.4 (the private check before a send) with the newest main; instead of a stand-in for it; what a release sends is public; a no to WQ4.4 takes out one function.
- The private check reads every file and page before the question; instead of at the push; so nothing stops half way after the tag; a no moves the check.
- A folder inside the project is refused as a place, also when Git ignores it; instead of asking Git; simpler, and nothing of a release can reach a commit; a no needs one more question to Git.
- The files of a release are held in memory between the build and the send; instead of a copy in the temp folder; simple; a release of several gigabytes needs the copy.
- One step of the target puts a folder, for files and pages alike; instead of two; a no changes no behaviour.
- With places set, an agent's se release builds nothing; the build comes just before the question, which only a person gets; a no moves it up.

**The process view is one page: se snapshot process (PG8, #2568)** (65a1eaa48)

- SE makes this page as a file; instead of no page at all; the cockpit cannot see a change that is not on GitHub; if no: the folder se/process/pages/process and one word in the app go.
- The bless of the whole plan and the list of the backlog are not on it; instead of both; each comes to the owner as an issue; if no: one more part on the page.
- Only the chapter with the next step is open; instead of each chapter that is not green; on a phone a new project would be 60 rows long; if no: one condition changes.
- A project that the flow leads says "The issues lead this project"; instead of a next step; se next does not name one there either; if no: one line goes.
- The case S12.u7.e1 stays pending; instead of green; its story still says "cockpit: open the process view", and the new words belong to #2962; if no: the story changes here.

**PG5 One filter for every list, ready for the review (#2564)** (07b7e1180)

- One table of 51 cases runs through both filters, and both pass it; instead of a copy of SE's filter in the browser. If no: the table and two tests go.
- An item on a page shows its own values only; instead of the help texts of its template and "(empty)" beside each field. These texts made the word "waiting" find every item, and you want no explaining texts. If no: the page finds too much, and an issue for obs-html is needed.
- The table is YAML and lies with its reader in internal/testkit/filtertable; instead of JSON in the folder of the filter. Main wants data as YAML now, and two packages read it. If no: one file moves.
- The filter is that of the item list ("Filter table"); instead of the filter bar of the page, which picks chapters. If no: the test opens the other field.

**The gate preparation has a template, and the end of the step takes a document of it (TPL1.34)** (8578862a2)

- The form covers all seven gate preparations; instead of 5.7, 6.9 and 7.5 alone; because they ask for the same; on a no, its field "step" gets shorter.
- A plain Markdown page with the same headings is still taken; instead of the template only; because older work has pages; on a no, the step refuses a page without the template.

**Each agent gets the standing rules at its start, and a handover has a form** (632e79c65)

- CLAUDE.md loads the two files; instead of one note per rule with a generated RULES.md; the newest text of the issue wants no second copy, and a rule is changed in one place; if no: the notes and their generator are built.
- The rules hold for this repository only; instead of going to each project that installs SE; some of them are only about SE, such as "One language"; if no: the general ones go into the agent file of SE.
- The check of Auto mode also reads CLAUDE.md as the word of the owner, so RULES.md counts there now; instead of a file that this check does not read; it holds only the owner's rules; if no: the text goes into the start text of se-flow.
- RULES.md got one rule for workers, from the closed issue #2447; instead of a setting of se-flow for it; if no: the rule goes.
- A handover with a missing line is still given to the agent, with a warning; instead of a refusal; a part of it helps more than nothing; if no: SE refuses it.

**The version number stands in one place, and a push raises it** (772793e76)

- The count starts before the first raise that the branch made, else where it left main; instead of always where it left main; so a merge of main in between raises nothing twice; if no, versionStart gets shorter.
- A raise never lowers a number; instead of a new count after a conflict was solved by hand; the higher number stays; if no, one condition goes.
- On the default branch --bump is refused; instead of a commit there; no agent commits on main; if no, PushWork raises there too.
- A push that a check stops keeps the commit of the raise, and the answer says so; instead of taking it back; the next push does not raise again; if no, the push must undo a commit.
- A made-up older version in the tests stays 7.1.0, and a newer one is 99.0.0; instead of 0.1.0 for the older; it is older for ever; if no, only test tables change.
- The contracts get the word bump, and no new example; instead of an example of it; the list of the contracts must equal the written record in ch6 until MSG2 is in; if no, the example comes with MSG2.

**The documentation page, on the form pages of #2560, ready for the review (PG15, #2575)** (4c708ae78)

- This branch holds the form pages of provisional/PG2.3 and what they need; instead of a second se snapshot; one command and one list make every page; if no: the first commit of this branch has a command of its own.

**Provisional WQ4.4 #2902** (148eb2e3a)

- The build goes in before the owner blessed the design of #2902; instead of waiting; why: it only refuses what F54.d already forbids; if no: this merge and that of #2510 go out, as the second stands on it.

**CK3.5: what the rules cost is measured, a budget advises, and passed tests travel with the history** (17fe9d1cd)

- The measurement comes first, and only what it proves is taken out; instead of the six cards of the design; the rules must cost less, and a new gate adds cost; a no brings back the six cards.
- The retro judges a guard by its refusals: it costs more than it saves when half of the refused calls, three or more, ran later in the same words; instead of a count of refusals; only this shows that a refusal kept nothing away; a no changes one function, Worth.Costs.
- A guard that costs too much is named with the advice to narrow it, never switched off; instead of a switch; the order was to switch no guard off; a no changes the advice.
- The passed tests travel as Git notes, refs/notes/se-results; instead of files in the tree or a server; it won the comparison of the design; a no removes one file and two calls.
- The notes are off by default (tests.baseline: "on" switches them on), and this repository does not have them on yet; instead of on; they write a new ref on the remote of each project; a yes is one line in se.yaml.
- The toolchain stands in the note, not in the hash of each test; instead of a changed hash; no kept result is lost, and go is asked once for each new main; a no makes every machine run its tests once more.
- A release is due when the last one is a week old and a breaking change waits; the status bar says so beside "retro due"; instead of waiting for the one thing of se next; it needs no other branch; a no removes one word of the bar.
- A research report is a document with template: research, and rule chk-101 is a warning; instead of all reports; no other document can break it; a no takes the rule out.

**Retros stay out of version control** (055b5499a)

- A retro is kept on this machine only; instead of a private page too; nothing leaves the machine unasked, and a run in the cloud keeps its own artifact; if no: se retro also publishes a private page.
- The history keeps the old retro; instead of a new history without it; a forced push breaks every branch, and that is hard to undo; if no: the owner orders the rewrite.
- Issue numbers in commit messages stay allowed; instead of a new check; the rule for documents already asks for a full statement beside a number; if no: the check reads commit messages too.
- An old retro that a project already holds is a warning; instead of an error; a new rule stops no push for old files; if no: it stops the push.
- SE does not move reports that an old SE wrote into docs/retros/; no known project has one; if no: the next retro moves them.

**The process view, ready for the review (PG8, #2568)** (30a137ba4)

- The state of a gate comes from work/state alone; instead of steps/gates too; the Work queue owns it (#2515), and nobody writes the other; if no: Read gets a second source.
- It stands on provisional/PG15; instead of alone; both have the same look and the same command; if no: the sheet and the command come here.

**MOD1.12: the hook door, the band and the sentinel run in the module host** (ea9e503bf)

- The hub holds the socket of the door; instead of the door opening it itself; else each restart of the module host loses the hooks of that moment. If no: a restart lets hooks through unchecked.
- With no module host for a second the hub closes the port; instead of leaving it open; else each tool call waits 2 seconds for nobody. If no: remove the timer in held.go.
- The door opens after all parts and closes before them (Host.Last), and the hub that ends waits for that; instead of the order of the names; else the first hook meets no sentinel. If no: hooks at a start may pass unchecked.
- The sentinel asks cfg/get for a look at the settings; instead of sharing memory with their owner; the two run in two programs now. If no: the owner of the settings moves to the module host first.
- The command line has a part in the module host (answers of se new); instead of the daemon; the door runs its commands, and they ask in its name. If no: each such call needs another module's name.
- The steps moved along with the sentinel; instead of staying in the daemon; the code named this card for them. If no: one more part of the daemon.
- The hub makes a finding when a part asks as a module that does not run there; instead of only refusing; one such refusal hid every finding of an edit. If no: remove four lines in forward.go.
- A hook takes about 1 ms more, and 6 ms more where a rule refuses; accepted instead of a shorter way; the limit is 2 seconds. If no: the sentinel is asked inside the process.

**TL2.1: the call listener is a side tool, and its check names the ways to hear a call** (4d792269d)

- The tool reads the devices from the sound interface of Windows (Core Audio); instead of PowerShell; no other program starts, which is slow on some machines, and the call microphone needs it anyway; a no brings one PowerShell call back.
- The tool is written new, with Go's own packages alone; instead of waiting for call-listener.zip or taking a library; the zip is in no branch; a no puts the zip's code below the same few functions of the file devices_windows.go.
- The error IDs have a dot, call-listener.unsupported-system; instead of the hyphen in the design; SE's own test of this line has the dot; a no changes four constants.
- RUNME setup puts the source of the side tools into the installation, and Go builds a tool at its first call; instead of only from a clone of SE; else an installed SE says that the tool is not built; a no means that the tool runs from the clone alone.
- IF8.a, a test call that people understand, is shown with #2627; instead of here; this part makes no sound; a no changes nothing in the code.

**HUB1.8: every test of the hub runs on the real NATS server, in process and with no port** (576996711)

- Each test has a server of its own; instead of one server for each test program; a start takes about 1 ms, and tests cannot disturb each other; if no: hubkit keeps one machine and gives each test its own workspace name.
- The kit runs the whole daemon; instead of a server with a copy of its account setup (hub.ServerConfig); there is then nothing to keep equal; if no: the setup moves out of daemon.go into a function of its own.
- The static router stays, cut down to what "hub off" needs; instead of deleting it too; the benchmark uses it; if no: hub off needs another way first.
- A test waits for the watchers with Bus.Settle; instead of watchers that answer inside the write; the real hub tells them later; if no: each test polls by itself.

**Six requirements of SE are left without a test, and no list of modules is asked for (#2993)** (b890bcb04)

- A project whose modules have a module.yaml each needs no modules.yaml; instead of writing that list for SE; because each module states the facts of itself, and a second list would differ from them one day; if no, SE gets the list, and somebody keeps it.
- The rules chk-033 and chk-036 find nothing in such a project; instead of reading block lists from the manifests; because the tests of SE hold that border already; if no, the manifest gets both fields.
- The flow tool counts as the tool file of F65 and F67, though it is written in its own repository; instead of waiting for the modules of #2936; because it is the file that you use; if no, both are gaps again.

**Join the newest main: 2985 is ready for your look** (9ab0e8bbb)

- Your words stand in docs/gates/decided-<step>.md; instead of a file in the folder of the output; because SE writes no file of an output; on a no, SE owns a file in each output folder.
- After chapter 4 only gates, kickoffs and the five steps with a real choice are issues; instead of one issue for each step; because the flow tool cannot let an issue in without a bless yet; on a no, the other 13 steps get issues with "bless: no".
- When you type `se 1.1` in your own terminal, that is your yes; instead of a second question; because you typed it; on a no, SE asks y or N there.

**Provisional PS3.3 #2510** (4db925cb2)

- .flow/flow.html stays the newest tool of main; instead of the older one of the branch; why: the flow runs on it today; if no: nothing changes for SE.
- This merge also gives the refusals of #2902 their numbers (vc-036 to vc-038), and git push --all in an SE project is refused by git.push-dev first; instead of a commit of its own; why: this work stands on it; if no: both go out together.

**IN1.6: a project names the SE that it is on, and se new brings it to the one that is here** (bae2b9bc0)

- Settings at an old place are part of the one question; instead of moving with no question, as the design says; since then main lets only a person renew settings; a no moves them without asking.
- se new uses the code of se cfg renew for them; instead of a second way to move a key; a no changes nothing for the owner.
- A document that a newer SE wrote stays as it is while its template version lies in .se/frozen; instead of moving back; it works there already; a no moves such documents back too.
- A template that changed with no new version counts only for a document that nobody edited since; instead of for each document that fails; a wrong value by hand is a finding, and must not hold the version line; a no takes one condition out.
- A document that cannot move keeps the project on its old version line, with a warning at each se new; a no writes the line all the same.
- After a no to the question nothing is written, the missing lines of .gitignore included; a no writes those at once.
- The request doc/move takes paths and write; instead of two forms by name; a no renames it.
- A project with no line gets the word at each session start until se new ran once; so this repository says it too; a no keeps silent when the line is missing.

**TL2.2: the call listener plays both sides of a call into one recording device** (9b2394661)

- The sound part is written new on the Core Audio interface of Windows, with Go's own packages alone; instead of call-listener.zip or the library go-wca; the zip is in no branch, and nothing must be fetched at the first start; a no replaces the files tee_windows.go and com_windows.go.
- The tool makes no device the default one; instead of the plan that says "restore every default"; nothing changes, so nothing must come back after a crash; a no needs a guard process and a journal.
- A side that gets ahead of the other plays a hundredth faster or slower; instead of dropping a part of the sound; two devices have two clocks, and a dropped part loses a word; a no removes six lines.
- What waits for more than 200 ms goes, and 60 ms wait in the device; instead of less; a dictation app does not mind a short delay, and a late turn makes no gap; a no changes two numbers.
- A call on the card of Stereo Mix works with a warning that you hear your own voice; instead of a refusal; many laptops have only this way; a no makes it a refusal.
- The story says that start and stop exist, so SE's list of missing commands lost its line for the call listener; instead of keeping it; the commands answer now; a no brings the line back.

**1823: a raw issue or pull request is refused where se-flow manages the project** (2c3d82b1b)

- The rule blocks; instead of a warning; why: the issue asks for a refusal, and a warning was passed by before; if no: set guard.git.flow-new to warn.
- It holds only where se-flow manages the project; instead of everywhere; why: elsewhere SE has no tool that files an issue; if no: the rule needs another remedy there.
- A pull request that you ask for by hand is stopped too; instead of an exception; why: SE cannot see who asked; if no: switch the rule off for the chat.
- Only the GitHub tools with the server name github are read; instead of every server; why: the guard matches whole names; if no: add the names.

**TL2.3: the call listener starts from the editor, and map ties what was said to the open items** (8edd2fd07)

- map and tasks run on every system; instead of on Windows only; they read text alone, and an agent in the cloud can use them; a no moves two lines below the system check.
- The word tasks prints the tasks; instead of a path that you must find in the installation; a no removes one word.
- The draft of an answer is the last passage of the item that is no question and has three words or more; instead of the very last one; a talk often ends with "Good. Are we done?"; a no removes one function.
- An ID counts as a name only with a letter and a digit, or with four letters; instead of any ID; an item called A would take each sentence with the word "a"; a no removes one line.
- The agent's steps after the call stand in the help of map; instead of a skill of its own; there is no place for a skill of a side tool yet; a yes to a skill adds one file.

**Provisional MSG2 #2862** (91a16c58b)

- ch6/i2/contracts/ goes, as its text about RUNME update was the last change there; instead of keeping both; why: one source; if no: the file comes back from Git.

**CK5.6: se release sends the files and the pages of a release to the places that the project names** (6d66a3d33)

- The default branch and the release branch of the project's own remote are refused as a place; the design does not name this; else the files of a release go past the checks and the merge of the flow; a no takes one condition out.
- The commit at a Git place has the identity that Git has in the project; instead of the one of the machine alone; a no needs a global identity.

**MOD1.15: a module plugs in from its folder; the test module echo proves it, and Q17 means what it did** (49760b5a8)

- The echo folder brings its own contract.cue; instead of a catalog of the test; the newer design MOD2 says so. If no: echo/say goes into a catalog that only the test uses.
- The folder of installed modules is the only record of them; instead of the file components.json; one truth, and MOD1.11 asks for it. If no: the installer writes the record again.
- A project names a module as components: {echo: {}}, and its settings stay under components.se.config.<module>; instead of components.echo.config; MOD1.13 decided that place. If no: the reader of the settings gets a second place.
- When a module comes, goes or changes, the hub starts again with a handover, as after an install of SE; instead of changing one program inside a running hub; it is the way that is tested. If no: a second way to change contracts while the bus runs.
- Each program knows the contracts of every installed module, and a project sees only the ones it names; instead of other contracts per project; two programs with other contracts would reset each other's values. If no: the hub needs a catalog per project.
- shows: in a module.yaml lets the command line and the agent ask the request of any command; instead of a line per command there; else a new module changes two others. If no: each new command needs two more ports.

**2369, 2373, 2382, 2383, 2384: five words of yours are rules for every agent now** (2c68e7ca0)

- One branch for five issues; instead of five; why: they change the same few texts; if no: take one rule out by its lines.
- The rules on input, remarks and claims hold in every project; instead of only in SE's own; why: you said that the rules of SE hold for all that SE writes; if no: they move to the part for SE projects.
- A remark waits until you say to act on it, but a plain task is still done at once; instead of a question each time; why: the retro found work that you did not order; if no: take the line out.
- The preparation of a gate has one fresh review and no second one; instead of rounds until nothing is found; why: this is the rule of your design retro; if no: point 6 of gate-prep.md goes.
- The new principle has no measure yet, and the overhaul says so; instead of a count; why: whether a repair needs a judgment is no count; if no: it needs a design. No check was changed to repair by itself.

**The progress map of the streams, the part in SE (PG7, #2567)** (e9a7f6fb1)

- Only the stories are green points; instead of the 37 integration tests too; an ID such as IT28 says nothing to you; if no: more lines in streams.yaml.
- No deadline is set; instead of a guess; only you know the day; if no: deadline in flow.yaml.
- This branch holds work/PL1.4, whose result still waits for you; instead of waiting for it; the map draws its numbers; if no: the map waits for that yes.

**Provisional PG2.1 #2558** (825d279cd)

- They stand here before the bless of #2558; instead of waiting for it, for the forms need them. If no: PG2.2 and PG2.3 go too.
- The document of their test is YAML; instead of JSON, for main wants data as YAML now. If no: nothing you see changes.

**1668: the suggestion of a decision matrix names the choice alone** (cf07bb71f)

- The sum of the marks goes from the line too; instead of "(+2)"; why: the matrix above shows it in the row Total; if no: the number comes back alone.
- "Keep Car: nothing beats it" stays; instead of a new sentence; why: it names only the choice; if no: change the words in html.go.

**2960: an installed module brings its settings and its help with no new build of SE** (098e3a33a)

- Only settings and help; instead of everything in the issue; why: these two read one value that nobody wrote until now, and nothing can run a command of a module yet; if no: the branch waits for an installer.
- The folder is ~/.se/modules/<name>/; instead of ~/.se/components/; why: the clean-up of 22 December recommends it; if no: change one line in se/cmd/se/process.go.
- A module with a broken manifest, or with something that SE has already, adds nothing and gives an error; instead of a stop of SE; why: one bad module must not stop the others; if no: the start must refuse.
- A name under components with no such folder says nothing; instead of a warning; why: a component can be a program that is no module; if no: SE needs a mark that tells them apart.

**2359: se test shows what it would run, and which tests are slow** (a184b2958)

- Above 50 tests the preview counts them by folder; instead of a list of hundreds; why: the run itself does the same; if no: raise the number in testsel.go.
- Only Go tests are previewed; instead of every language; why: the tools of the other languages tell their selection only when they run; if no: each needs its own reader.
- Failed tests alone need no option; why: se test runs the tests with an open finding by itself; if no: add --failed-only.

**2031: a real test run that leaves files in the checkout fails** (99f8b2ef5)

- A red step on Windows holds up no merge, as today; instead of a rule for both; why: the setting runner_check_jobs says so; if no: change that setting.
- The rest of the issue is done: the old scripts are gone, and .gitattributes fixes the line ends; if no: name what is missing.

**2356: a text file has one form, and se check says when it does not** (51bdb34c2)

- A file with CRLF in every line passes; instead of LF only; why: a checkout on Windows can have it so by the settings of Git; if no: the rule must read what Git stores.
- C#, PowerShell and CSV files may have the mark; instead of a rule for all; why: their own tools want it; if no: take them off the list in form.go.
- It is an error, but what stood there at the last push is only a warning; instead of an error at once; why: a new rule must not stop a push for old files; if no: take the word places out.
- se check names the repair and does not do it; instead of a rewrite of the file; why: no check of SE writes files today; if no: this is the first case for the principle "a check that knows its fix applies it" (#2373).
- The count "checked N files" is higher, for yaml, json and other texts are read now; if no: the count needs a rule of its own.

**2368: a new language in a project is an error until a person adds it** (7574a2105)

- The setting is empty at first, so nothing is checked; instead of a list that SE guesses; why: SE cannot know what you decided; if no: se new writes the language of a new project there.
- The remedy asks for a recorded decision, and SE does not look for the record; why: no rule says how a record names a language; if no: it needs a form.

**Join provisional/dev: the joins of today's sessions and those of the work built ahead, with the repairs** (820d04d36)

- The words "replaces" of a command may be plain words, such as "edit se.yaml by hand"; instead of real commands only, as #2511 wanted; why: #2993 shows them to the person in the help; if no: the plain words go again.
- The looks at what rests on R1 and R2 are closed; instead of 8 open looks; why: the two risks only moved into raid/, their words are the same; if no: se check opens them again after the two commits are taken back.
- The page and the test table of the contracts are made new from se/internal/msg/contracts.cue; instead of the changes in ch6/i2/contracts/; why: #2862 made that the one source; if no: the folder comes back from Git.

**Provisional PS3.8 #2730** (8a8caa7a8)

- A step in the manifests that begins with no program of a guard is plain help text and passes; instead of the rule of #2511 that each step is a command; the help of a command says now which work by hand it takes off you; a no takes those texts out.

**A running SE and a new one take the same size of the process** (5b6ecac2a)

- A size at the wrong place does not count; instead of counting it everywhere; that is SE's rule for every other setting; if no: the settings take the old place too.
- components.se.connect stays as it is: the daemon never reads it, so a project that uses it has no status; instead of a repair here; it needs a second start of each part, and no project uses it; if no: an issue of its own repairs or removes it.

**The retro proposes what becomes of each one-off script (#2617)** (3cb94de78)

- Promote a script that two pieces of work ran, freeze one with its output beside it, drop one with no output; instead of "drop what did not run since the last retro"; because F22.i lists only scripts that came since then, so all of them ran; if no: three lines in retro/scripts.go.
- "Two pieces of work" means that two folders of docs/scripts have a script of the same name; instead of the logs of the sessions; because the logs of other machines are missing; if no: the reader in learn/scripts.go counts something else.
- Your yes or no goes into the issue of the class, as for every other finding; instead of a list of decisions in the code; because the page for that is another branch (LN2.4, LN2.11); if no: that branch gets the class.
- Each script stands in one retro only; instead of a kept "frozen" mark; because F22.i asks for the scripts since the last retro; if no: a new file that keeps the answers.
- Built on work/LN1.5, which still waits for your bless; instead of waiting; because it joins main with two small conflicts; if you send LN1.5 back: this waits with it.

**The benchmark runs with the hub off too, and compares (BM1.3, #2632)** (fe4dbc707)

- Both parts are built, each in a commit and a file of its own; instead of the fault stop only, as #2986 (OP7) recommends; your requirement F55.e still asks for both; if no: this commit goes, and the fault stop stays.
- The program gives the benchmark the start of its sessions; instead of the request session/start on the hub; nobody answers it; if no: Options.Start asks the hub.
- The request session/start stays, without its field for the benchmark; instead of taking it out; two other parts still name it; if no: an issue of its own.
- A stopped run writes no record; instead of a record with the word "stopped"; half a run compares with nothing, and the message names the fault and its jobs; if no: the issue that starts the benchmark writes one.
- A fault below three jobs is a row that did not pass, with the name of the fault; instead of trying the job again; a second try costs money and hides the fault; if no: the loop in run.go tries once more.

**1833: the answer to a write of a draft names the next field to fill** (de9638fdd)

- The answers of doc create and doc patch carry it; instead of a separate guided mode; why: each write goes through them, and the state stays in the file; if no: a command "next" can use the same function.
- The rules come from the check itself; instead of a text beside it; why: then the guide and the check cannot differ; if no: nothing.
- The fields come in the order of the template; why: one can rest on the one before it, as the marks of a matrix rest on its criteria; if no: another order needs a mark in the template.
- Issues are not filled this way; why: se-flow has its own template and check for them; if no: that is work in se-flow.

**A document of SE is in the trace again: its ID, state and template stand below the key se: (#2636)** (3c82b02d5)

- Only the keys below se: count beside those with no indent; instead of each indented key, as before BD1.2; because a facet has a state of its own; if no, a backlogged part takes its whole requirement out of the trace.

**2024: the overhaul measures the principles of SE in each project that names none of its own** (0c4cd076d)

- SE brings the names of its five measured principles; instead of a new file in each project that se new makes; why: a small project stays small, and old projects have them too; if no: se new writes a PRINCIPLES.md.
- A project with a PRINCIPLES.md keeps its own list; why: its owner decided it; if no: both lists count.
- The measures read Go code alone, and a table says so where a project has none; why: no reader for another language exists; if no: each language needs a reader.

**2637: the list of the board's views is made from the board itself** (6357cfa08)

- The board was read and not changed, and none of its texts went into this repository; instead of an export of the nine; why: this repository is public, and a handover is private; if no: tell which of the nine may go in, and an agent writes them.
- A file or a folder of an older commit counts as a home; instead of the working tree alone; why: the records of chapter 4 and of the gates went out on purpose, and Git keeps them; if no: they need a place again.
- The heat map counts as covered by raid/; why: each file has its two numbers; if no: a tool must draw it.
- The tripwires of R1 and R2 stay as I proposed them; why: a machine cannot say when you call a risk true; if no: write your own.

**The person confirms a release, and a benchmark run, by the bless of an issue (#2574, #2573)** (8d0542e4a)

- The bless counts for the content that was checked: a file that changed since brings a new issue; instead of a bless for the version; because you would release what you did not see; if no, one line goes, and later work slips in.
- In a terminal of your own you can still answer y; instead of the issue only; because a project without the flow tool has no issues; if no, those projects cannot release.
- After the bless an agent runs se release; instead of a job that does it by itself; because nothing starts by itself in SE; if no, the merge of the flow has to start it.
- A benchmark is asked for in an issue of its own; instead of a line in the release issue; because a no to the costs must not hold up the release; if no, it becomes an open point there.

**Every overhaul runs two live tests, and se bench --live runs them at any time (#2906)** (8ddbe91db)

- The recorded streams come from real headless runs of Claude Code with SE's plugin, with a small stand-in on the machine in place of the model; instead of paid runs; because you said to start none; if no: record them again with a real model.
- The variable CLAUDE_CODE_ENTRYPOINT goes too, beside the two of the design; instead of only those; because with it the new agent passed for the outer session and the start did not name SE; if no: test 1 fails inside a session.
- The agent may also use ToolSearch in test 1; instead of se_help alone; because Claude Code loads the tools of a server only when they are asked for; if no: the tool never answers.
- A hook that ends with an error fails the test; instead of only a missing or slow answer; because the harness reports a dead hook so; if no: one case in live.go.
- "Nothing old" means the words "retro due" and "SE does not answer yet"; instead of a list of all old states; because a new project shows no other; if no: more words in liveAsk().
- With no temp folder the tests do not run; instead of a project inside yours; because it would load your rules; if no: one condition in liveAsk().

**#1990 The rule: what can be derived is never stored by hand** (4e0e9de34)

- The rule stands in the rules of this repository only; instead of the principles for all projects; why: your word was about SE's own files; if no: it moves to PRINCIPLES.md.

**Provisional 2637 #2637** (1ffd210eb)

- The heat map counts as covered by raid/; why: each file has its two numbers; if no: a tool must draw it.

**HUB1.6: each module is a micro service of the hub, and se services lists them** (b68e10c64)

- Only the hub's own connections answer, from now on; instead of waiting for MOD1.9; on main no command answers a request any more, and the tests with real processes pass; if no: take the permission out of auth.Check until MOD1.9 is in.
- A client's bus knows by itself that it may not answer; instead of asking the server and waiting for its refusal; it costs nothing; if no: one round trip at each answer.
- SE counts the asks itself and gives the counts to micro as its data; instead of micro's counts alone; most asks come from parts inside the hub and never pass the server; if no: the list shows only the asks from outside.
- The list comes from the hub's own bus with no gathering; instead of asking every service and waiting up to 200 ms; all modules of a project answer there; if no: Services() gathers over $SRV.STATS.
- An endpoint whose module stopped stays and says that nobody answers; micro cannot take one endpoint away; if no: a service for each request.
- The new command se services; instead of functions that nobody calls; if no: take commands: out of the hub's module.yaml, and the request stays for the agent.
- No refusal for a module built for other contracts; every module comes from the same program today; if no: compare the hash when modules of others come.

**Provisional S3.r3: the person agrees in a second message** (b17b4ef3c)

- The case was wrong, not the skill: SE asks one round of questions before a new project and then waits, as its text says; instead of a skill that goes on without an answer; the case gave the agent no way to get one; if no, the round of questions must go when the first message says "go ahead".
- The case has a second message, "Yes to all, go ahead.", in the same session, by the new key goes_on; instead of a longer first message with every answer; it is what the story says, the person agrees; if no, the key and the second message go.

**The reason why a test counts no instructions names the way that works (#2993)** (47dde5593)

- Only the message changes; instead of giving valgrind to the sealed runs; because a sealed run reaches no other program on purpose; if no, the seal gets an exception.

**Provisional RG1.8 #2864** (1c3011392)

- se version and se mode stay and are listed; instead of going, as the newest design says; why: main made se version better since, and nothing gets worse with them; if no: two rows and two functions go.
- se update and se pre-push are declared with their usage; se lsp counts as an internal start, as the editor starts it; if no: it gets a row like the others.
- The numbers prc-014 and prc-015 stand in gone:, as their commands went; if no: nothing.

**Provisional PS2.12 #2816** (385bca4e4)

- The newer builds of the gates (PS5.1 to PS5.5) hold this build already, so the join takes their state of every file. Instead of: this branch's verdict in a terminal. Why: a gate is blessed as an issue now. With a no: nothing here.

**#2636 The RAID register is one: SE reads the files in raid/ too** (15504db6d)

- se raid add still writes a row in docs/raid.md; instead of a file in raid/; why: other projects have that register; if no: add writes a file from the template.
- se raid close on a file names the line to write; instead of writing it; why: the file has one owner, the person; if no: close writes the state.

**#2637 The list of the board keeps your line, and the export proves nothing about itself** (e2965935d)

- A run without the board marks what only the export shows as "not checked"; instead of covered; why: the view and its home come from the same file; if no: the mark goes.
- The list is made from the real board; instead of from its export; why: the export left out 17 tables and two pages; if no: nothing, both ways still work.

**MOD2: se-hub runs the hub and no module, each module starts once and stays, and what rests on Q17 still fits** (c0d78f29b)

- The kit stays where it is (module, msg and io in se/internal); instead of a new folder se/sdk with a go.mod and a go.work; moving it changes nearly every file and clashes with all open work. If no: that move is a step of its own, best when no other branch is open.
- SE's own modules stay in one process se modules; instead of a process for each now; 93 imports between them keep them from building alone. testdata/between.yaml lists them for each module, and a test lets the list only get shorter. If no: nothing to undo.
- A copy of SE with no se-hub beside se runs the hub in se; instead of refusing; an update from the old build goes over with no lost hook, and a build of se alone still works. If no: remove the command se hub once every machine has the new build.
- The log asks the hub for its records on disk; instead of staying in the hub; the files on disk stay the same, so no note is lost. If no: the log is a part of the core.
- The first own program was measured with echo: 10 MB while idle, below your limit of 20 MB; instead of moving the clock first; the clock needs the kit. If no: measure the clock.

**ST1.7: one project uses a component from a folder on this machine, and its own RUNME.cmd builds it** (00898fd7d)

- SE calls the component's RUNME.cmd install, as se update already does; instead of the words --runme setup of the design; the RUNME.cmd of today has only install and update; a no changes one line.
- SE starts RUNME.cmd through the sh that Git brings, also on Windows; instead of a new call for batch files; this way exists and is in use; a no adds a second way to start a program.
- The hub finds the project's own record by itself, below the folder that each project names; instead of a new field from each program; no program must change; a no moves one line.
- Only the editable components are looked up, and no remote is asked; instead of the whole plan of components; SE fetches no released component yet (the installer issue does that), and says so with the name of the part that is missing; a no waits for that issue.
- The record is .se/modules/components.json, as the hub reads it today; instead of the folders that the installer issue plans; that work is not in main; when it comes, two small functions change (readRecord and writeRecord).
- RUNME setup install in an older folder of SE asks first and does nothing without a yes; instead of going back silently, as it did; a no removes four lines.
- git stays when apt says that another program needs it now, and SE names both; winget keeps no such list, so there it is as before; a no removes the question to apt.
- An entry named se in the components of se.yaml is SE's own part, and the fields of template modules are allowed there; instead of an error; projects have both today; a no brings the error back.
- The story now says that SE builds at the setup, never in a session, and how to go back to a release; instead of "rebuilds when its source changes"; the design says so. The agent closed the looks at what rests on this story; a no opens them again.

**Provisional TPL1 #2718: the new rules and templates are in the lists of the tests** (8d9f19b26)

- 1.1 A kickoff holds only the goals; instead of inputs, outputs, steps and risks; so stand your chapters 1 to 7; on a no the form kickoff gets four more fields.
- 2.1 Vision, bet and today are one page; instead of three; each part is a few lines; on a no the form vision becomes three.
- 2.2 The bet is a fixed part; instead of optional; it says what proves us wrong; on a no its field becomes optional.
- 3.1 Prior art says where we looked; instead of only what we found; a short list then shows its reason; on a no the field goes.
- 4.1 A value says for whom it is; instead of leaving it to the need; SE asks for it in this step; on a no the column goes.
- 4.2 A value names no proof; instead of a second table; what is not proven is an assumption in the register; on a no the table comes.
- 5.1, 17.1 Risks and decisions get no form here; instead of pages of their own; the register (se-std/item/raid) has a place for both; on a no two forms are to write.
- 6.1 "Later" is a list of its own; instead of a line of a non-goal; the first version must leave room for it; on a no it moves to the non-goals.
- 7.1 The pitch and its hard questions are one page; instead of two; the questions attack the pitch; on a no the form splits.
- 7.2 The writer picks the questions; instead of eight fixed ones; each product has its own weak place; on a no the template lists the eight.
- 8.1 The usage stands in the story; instead of a page of its own; your stories have it there; on a no the field becomes a form.
- 8.2 A story has no list of acceptance criteria; instead of a second table; its rows are the checks; on a no the table comes.
- 9.1 SE draws the picture of the context from the table; instead of the agent by hand; the two cannot differ; on a no the drawing goes and the table stays.
- 9.2 The context lists no limits; instead of a list with sources; a limit is a requirement; on a no the list comes.
- 10.2 No rows for actor, start and end; instead of three more rows; the main path says it; on a no the three fields come.
- 11.1 The applicability matrix has your nine phases, and a project strikes some; instead of all nine always; not each product has all; on a no the field left_out goes.
- 12.1 A quality gets no form of its own; instead of a scenario with six parts; one form serves each requirement; on a no a form is to write.
- 14.1 The options and the box are one page; instead of two; the box is the same list in another order; on a no the form splits.
- 14.2 Where we searched is one line; instead of a table of functions and ways to search; it is quick to read; on a no the table comes.
- 15.1 "Judged by" and a combination stand in the Pugh matrix; instead of forms for steps 4.2 and 5.3; it is one decision; on a no the fields go and two forms come.
- 15.2 The reasons stand below the matrix; instead of only under the mouse; a phone has no mouse; on a no the table below goes.
- 18.1 The modules and the walk are one page; instead of two; the walk names the modules; on a no the form splits.
- 19.1 A contract in the code is a link; instead of a copy on the page; nothing stands twice; on a no the rule of the form goes.
- 20.1 One table holds the tests and why each is red; instead of a page for each red test; the reason is one line; on a no a second form comes.
- 21.1 No form for the consistency check, the package verification, the work plan, being stuck and the gate preparation; instead of five forms; issues hold them; on a no the named one is to write.
- New: options are numbered O1, O2; instead of 1a, 1b of the page; step 4.3 asks for O and a number; on a no the pattern and that step change.
- New: the 13 merged designs change no step; instead of steps that share a file; SE marks a step as out of date when a later one writes its file; on a no the engine learns shared files.
- New (#2714): a change request has five parts and no table of questions or versions; instead of the draft; Git and the gate keep both; on a no the tables come back.
- New (#2698): the Pugh matrix keeps its weights; instead of the draft without them; you said yes to that matrix; on a no the weights go.
- New (#2717): the check of release records is a rule of its own, chk-101; instead of a line in the rule of #2644, which is not built; on the build of #2644 it moves there.

**Only the person closes a look; the word of an agent prepares it (se fits)** (580924a58)

- A push straight to the dev branch stops until your yes; instead of a warning; because nobody blesses it, and after the push SE forgets the look; if no, one condition goes.
- What rests on a prepared use case opens at once; instead of after your yes; because the agent then prepares all in one go and you answer once; if no, you are asked again after each yes.
- Your word counts before the one of an agent, whichever is newer; because no agent may take your yes back; if no, the newest word counts.
- A call inside a session of an agent counts as the agent's, as before; so you say yes in a terminal of your own, or with the bless; if no, a typed command in the session needs a proof.

**CK6.2: an editor offers the values that the template lists for a field of an item** (9dce4aeb6)

- Lists over several lines ("- value") and fields below another field get offers too; instead of only "key: value" and "[a, b]"; the design says each data field; a no takes out one function.
- An offer replaces the whole value at the cursor; instead of only the text before the cursor, as the design says; with that, "fe|ature" became "featureature"; a no changes one range.
- The first value of a list that nobody began comes in brackets, "[work agent]"; instead of a bare value, which the check would refuse; a no drops the brackets.
- A value that YAML would read as a number or a yes/no comes in quotes; instead of always without quotes; the value stays a text; a no drops the quotes.
- Typing "[" asks for offers as well as a space; without it a list shows nothing until the next key; a no takes out one character.

**Repairs from the review of #2991, #2988, #2819, #2903 and the live settings** (da7c3b50c)

- The text by hand is kept for one clear only; instead of for ever; old notes would pile up; if no: it stays until somebody deletes it.
- A committed retro still stops se release, as each open warning does; instead of a rule of its own; if no: the rule gets the level info for old files.

**The documentation page, made by obs-html, ready for the review (PG15, #2575)** (b16dcb031)

- obs, obs-html and the style are not installed with SE; where they are missing, se snapshot says the two commands that get them; instead of installing them with each SE; they need Python, and only these pages use them; if no: the setup runs the two commands.

**The process view, ready for the review (PG8, #2568)** (c4ca0ca37)

- The first tab has the title, the chapter of the next step and how far each chapter is, and each chapter has a tab; instead of one long list; on a phone a new project would be 60 rows long; if no: one loop in Content.
- A table has two columns, the step and its state with what it waits for; instead of three; obs-html cuts a long row to one line, and a tap opens it; if no: one more column.

**A fault of the agent in three jobs stops the benchmark, ready for the review (BM1.3, #2632)** (7abf6f702)

- Only the fault stop is built; instead of the run with the hub off too (F55.e); every command goes through the hub; if no: the commit "The benchmark runs with the hub off too" of this branch has it.

**PS3.8: the sentinel is the only guard of a tool call, and a live test shows each of its duties** (27a9af078)

- Each rule reads a PowerShell line as it reads one of bash, with the cmdlets that write files; instead of a reader of its own for PowerShell; one reader has the findings of years; a no leaves those lines unread, as before.
- git.push-dev takes the level of git.dev-branch where the project set that one alone (part-of in the manifest); instead of a new setting that each project must learn; a no refuses the push there until the new setting is set.

**The progress map of the streams, the part in SE (PG7, #2567)** (db9a1eff3)

- No deadline is set; instead of a guess; only you know the day; if no: deadline in flow.yaml.

**Join provisional/dev: the gate preparation is one more form of se-std/form (#2712)** (6d54199a6)

- The gate preparation is a form beside the 17 others; instead of a base of its own; because one way is enough; on a no, the form goes and the headings of the step stay.

**Provisional CK2.2 #2524** (f4b4e117a)

- The build goes in before the owner blessed the design of #2524; instead of waiting; why: #2526 and #2527 stand on it; if no: the three go out together.

**PG2.2 The returned form, ready for the review (#2559)** (071332eab)

- A corrected form comes back as it is, also one for something new; instead of a new form each time. SE takes it when the file holds only what the form showed or answered. If no: one function in back.go goes.
- Where a wrong answer lies in a list and its row is not certain, the whole old list stays; instead of a guess. If no: one function in back.go.
- A write names the file as it was read, and a file that somebody else wrote since then is refused; instead of a lock. If no: one input of items/put goes.
- A form brings at most 1000 new answers and 4 MB, and an answer names at most 50 problems; instead of no limit. If no: three numbers.
- A manifest marks an input that names a file, and a command takes it from its folder; instead of a rule for se form alone. If no: one mark goes.

**The progress map of the streams, the part in SE (PG7, #2567)** (1ce3d43ae)

- No deadline is set; instead of a guess; only you know the day; if no: deadline in flow.yaml.

**Provisional PG7 #2567** (375f06123)

- No deadline is set; instead of a guess; only you know the day; if no: deadline in flow.yaml.

**CK5.6: a release deletes nothing at a place that SE did not write** (0cfdb6bdd)

- Nothing that SE did not write is deleted or written over at a place; the list se-published.yaml there names the files of SE with their hashes; instead of making the folder equal to the pages, which deleted a person's ~/dev; a no loses files of people.
- A folder dev/ or of a version that holds files and none of SE stops the release before the question, and so does a new page over a file of a person; a page of SE that a person changed stays; instead of a question for each file; a no needs that question.
- A folder that holds the project itself is refused as a place, so ~/ is refused when the project is in it; name a folder of its own, such as ~/downloads; a no takes one condition out.
- A file that a .gitignore or a .gitattributes of the branch leaves out or changes stops the release before the question, and SE names it; instead of adding it by force; the file of the branch is a decision of its people; a no adds with force.
- A version is published again only when the remote has its tag, and only by a person in a terminal; an agent is told so; a no would publish files of a tag that nobody can fetch.

**The tests with a git of their own run on Windows too** (5da567481)

- The git of a test is a copy of the test program; instead of a second script for Windows; one text serves each system; if no, Windows skips them again.

**CK2.1: one maker of the trace on the hub** (12dcbff7e)

- The owner of the findings (checks/owner.go) is the only maker of trace/current; instead of a second one in checks/trace, which no program called; two makers with other orphans (paths and IDs) would disagree; a no brings the second back.
- The rest of checks/trace stays for the card CK2.2, which is to use it; instead of removing the package; a no removes it with the card.

**Provisional block-lists: what a module does, no agent does by hand** (9c4fffcde)

- Two rules of the push moved into the modules that push and release; instead of the process module; each module states its own; a project that set guard.git.push-release gets a warning with the way, se cfg renew; if no, they move back.
- An act is free while the command cannot do it: no part of SE answers it, the push goes to a remote that se push does not serve, or se doc patch cannot read the document; instead of a refusal with no way; the log says why; if no, HandWay gets shorter.
- A step that a command replaces is refused, not warned (tools.replaced); instead of a warning; no built-in command names such a step today, so it counts for the tools of a project; if no, one word in the manifest changes.
- A document may still be moved or deleted by hand, and so may a retro and a release record; instead of a refusal; no command of SE does that; if no, three patterns change.
- Commit, merge and others on the default branch keep their warning; instead of a refusal; se push does not do them; if no, the level of git.dev-branch changes.
- Twelve commands and more refuse nothing, each with its reason: they only read, or the guard cannot tell the act from other work, such as a note in a file; if no, name the act that must stop.

**Provisional CK2.5 #2527** (4d5cc04db)

- The trace has two lists: orphans, what nothing needs any more, and bare, the files that trace to nothing (#2734); instead of one list for both; why: SE would else tell the agent to delete code that only lacks its line; if no: S counts one of the two alone.
- The part on how a change request spreads is the one of #2528, which is in already; instead of a second one; if no: nothing changes.

**The push names the module to repair when it cannot compare, and tests that pass close their findings (WQ7.2)** (107d57e13)

- SE takes over the steps of chapters 5 to 7 (open point OP1): yes; instead of closing the issue; without step 5.5 there is no plan to compare with; on a no, this branch goes away as a whole.
- An element whose Files name nothing that exists is named only when some code belongs to no element; instead of always; else each part that is not built yet stops the push; on a no, one condition in green.go goes.
- For other languages SE says once per version, on each machine, that only Go is compared for its uses; instead of at each push; it is no fault to repair; on a no, one small file less.
- A departure is told at the push and not kept as an open finding; instead of a finding in se findings; it belongs to the moment of the green point; on a no, the push keeps it as it keeps the findings of the tests.

**HUB1.6: a slow responder no longer stops its service, and se services lists the module programs** (4cd285cbe)

- The error handler of micro is not used; instead of making a stopped service again; so no service stops and nothing must be repaired; if no: a stopped service is made again.

**What a new user met in the stories: a release without the work, a push without its tests** (893319151)

- A release from a work branch whose commits are not on the default branch is refused. Instead of: a line in the report. Why: the first release of a player held no code. With a no: the refusal becomes a warning.
- `se push` and `se test` run the line "Test command:" of the step, once there is code. Instead of: only the setting tests.command. Why: the player had written the command where SE asked for it. With a no: broken code can reach main again.
- A reason of several words with no quotes is refused. Instead of: guessing where it ends. Why: "use npm" became a part of the test command. With a no: the words after --why all belong to it.
- `se new` with no name makes the project in an empty folder. Instead of: a refusal. Why: its help says so. With a no: the help changes.

**Provisional CK2.4 #2526** (70d57e1b3)

- This merge holds #2525 (CK2.3) too: se check --trace lists what serves only one requirement; instead of a merge of its own; why: the branch has it inside; if no: one part of the answer goes.

**The status bar shows a new project at once: a tool call looks at the new names only** (9df2fdfbf)

- A project made from above in a folder that had files already shows at the next message, or when the shell goes into it; instead of a look into every folder at every call; the look must stay cheap; if no, New gives every name.

**The version number stands in one place, and a push raises it: a typed number is not lost** (e32f8c91a)

- A typed change stops the raise; instead of a raise on top of it; nobody knows which number the person wants; if no, the raise counts from the typed number.

**The tests of the join: no test holds the version of a shipped template or of SE** (c5ec18899)

- The tests of the project version (IN1.6) read the version of the template pugh, and the live tests have a made-up version; instead of the numbers of today, which each new version breaks; a no brings the numbers back.

**Join origin/main: MOD1.9.3, the commands send requests (#2785)** (7c1aa8799)

- hub.module.other keeps the number hub-080 of main; instead of hub.name.client of #2651, which gets hub-081; why: main is real; if no: nothing changes for you.
- The new test sentences of Q17.d stand in requirements/Q17.md; instead of the table of the board; why: #2635 moved the requirements; if no: they go back with #2635.

**What a new user met in the stories: a release without the work, a push without its tests** (9fa7c932e)

- `se step done build` runs the tests first. Instead of: taking the word. Why: a red build became green by a word. With a no: the word counts alone again.
- An untracked draft is named in the report of a release and stops nothing. Why: a case of SE promises it. With a no: it stops the release.

**Two red tests: the number of SE in a recording, and the wall clock in a normal test** (96dde76c5)

- The recording names SE 9.8.7; instead of releases.This() put in at the test; the text is a fixture and asks nothing of the release; if no: the two tests replace the number before they read.
- The limit is 20 ms in instructions; instead of 20 s of the clock; the dearer refusal takes 7 ms, and without the limit the test did not end in 100 s; if no: another number in the test.

**The hub hears the first word of a module that starts fast** (68f8c1fcc)

- The hub waits one round trip before it starts a module; instead of a hello that the module repeats; it is the smaller change; if no, the module repeats its hello.

**Only the yes in a terminal releases: no commit stands for it (#2574, #2573)** (8f8e056b0)

- The issue way of a release is off until SE reads the bless at GitHub itself; instead of a check of who wrote the commit; because an agent can write each word of a commit; if no: nothing else is safe today.
- A benchmark run that an agent starts is refused while nothing can say who blessed it; instead of running; because it costs model calls; if no: one condition goes.
- se names the remote of the project in the push of a gate; instead of always origin.

**#2635 The trace reads the facets of a requirement from its fields, and shows the requirement itself** (186952cfc)

- 12 false looks are gone, and about ten on Q2, Q5 and C10 are new; instead of hiding them; why: the wrong line had hidden that these texts changed; if no: nothing, only your word closes them.
- The state "backlogged" of one facet has still no effect; instead of a new rule; why: no failure asked for it; if no: the trace leaves such a facet out.

**The hub hears each module that says hello: a start under load no longer loses it** (a8b16828a)

- The hub waits for the server before each start; instead of a module that repeats its hello; why: one short wait, and no new message; if no: the module says hello until the hub answers.

**Provisional fast-counts** (d5055d316)

- The count is by strace, on Linux only; instead of a counter in SE's own doors; because it sees git and go too; if no: SE counts only itself, and git's cost is not seen.
- The limits stand in a test that runs with SE_REAL=1; instead of in each test run; because one day takes 90 seconds; if no: each run is 90 seconds longer.

**Provisional fast-reads** (106ac46c0)

- One piece of work sees the files as they were at its first look; instead of looking again for each rule and package; because each look costs; if no: SE asks for each file up to 49 times again.

**Provisional fast-band** (254783dd7)

- The bar asks SE's door every 2 seconds whether something changed; instead of reading the files; because a virus scanner looks at each read; if no: about 60 file reads a minute for each session come back.
- Once a minute the bar reads its files all the same; instead of never; because a person can change them by hand; if no: such a change waits for the next news of SE.
- With no hub the bar reads every 10 seconds; instead of 2; because nobody writes then; if no: 5 times more reads in that time.

**A writer of SE changes only its fields, and the text of a person stays byte for byte** (6a7bd60c2)

- One package, se/internal/keep, writes a changed value over the old text; instead of a repair in each writer; because eleven writers had the same loss; if no: each writer needs its own repair.
- A comment inside a value that goes stays on its line; instead of a refusal; because a comment is no field; if no: such a change is refused.
- Where the text cannot stay (an anchor that another field uses, two YAML documents in one file), the command refuses and names the lines; if no: these texts are lost again.
- A setting in a file that is no YAML map is refused; instead of a new file in its place; if no: the file is written over.
- The list of the documents keeps a line of a gone document when the person wrote words on it; if no: the line goes as before.
- se raid close puts its line at the end of the list of closed entries; instead of the end of the file; if no: it lands under the last heading.

**Provisional fast-git** (c0380462f)

- What git says of the place, the settings and the history of an SE project stands in SE's state folder, for a day (the history for two weeks); instead of asking git in each program; because each start of git costs; if no: one to eight more starts of git per command and per new hub.
- Settings that can hold a password are not kept; instead of keeping all; because SE makes no copy of a secret; if no: such a project saves one more start.
- The git process that reads the objects stays for 1 minute without work; instead of 5 seconds; because each new one costs; if no: more starts. On Windows the project folder cannot be renamed for up to that minute after SE's last work.
- Git tidies the repository only after git commands of the person or the agent; instead of after SE's too; because it starts up to two programs each time; if no: they come back at each fetch and merge.
- Within 0.1 seconds SE does not look again whether the folder is still the same repository; instead of at each question; because one act asks tens of times; if no: about 80 more asks per check.

**IN1.6: se new never takes away what a person wrote beside the answers of a document** (024db6b53)

- A document that holds more than its template keeps (a key of your own, a comment, a text beside the block) stays as it is, and SE names what it holds; instead of carrying the text over; SE cannot know whether that text still fits the new form; a no carries it over.

**A handover written by hand stays under the one that SE writes** (300a9e3a2)

- A note of an SE before this one has no mark, so it counts as written by hand, once; if no: such a note is written over.

**IN1.6: se new moves a document and leaves the text of a person byte for byte (with provisional/doc-patch-text)** (e39058c99)

- se new writes documents through the one way of se doc patch (Template.Over, package keep); instead of a check of its own that left such a document as it is; two ways to write one file would differ; a no brings the check back.
- Where a text cannot stay, such as an anchor that another field uses, the document stays as it is, and SE names the lines; instead of a move without that text; a no loses the text.
- se change enter and se change drop write their lines over the file; instead of the whole file anew; the file keeps the order that it had; a no writes it anew.

**A key below a key of the person is no key of SE in a change request** (1970a360b)

- Only a key at the start of a line counts in the front matter of a change request and in the traces; instead of a key at any depth; because a deeper one belongs to the key above it; if no: a deeper key is read as SE's again.

**Repairs from the review of #2993, #2990 and #2979: a pass counts only for what ran** (2182240ae)

- A test reads a table when the table lies in its folder or below it, or its code names it; instead of a line in the table that names its test; because no project has to change its tables; if no: the table gets that line.
- Two tests of one package that both can read the table still share a name like "empty"; instead of reading what each function calls; because it needs a full reading of the code; if no: the line in the table settles it.
- TestCases is left out when a file comes or goes, on purpose; because it runs for minutes and reads only its own tables; if no: one word goes into the pattern.
- A test command that writes a new file into the project gives a warning and no pass the first time; because SE cannot tell it from an edit; if no: only files that Git knows count.

**The one-off scripts: no link is followed, an ignored file stays, and the scripts that go wait for the person (#2610, #2617, #2918)** (682a612f5)

- One decision for all scripts of a retro; instead of one for each. It is one answer. If no: one function in decisions.go.

**IN1.6: every writer that the review named keeps the text of a person, byte for byte** (6398809c0)

- A new note adds its empty entry and its name in the front matter of the report; instead of the whole report written anew; the table of the open points is no longer renewed in that moment; a no writes it anew and loses the text.
- A new decision stands behind the last row of its table; instead of at the end of the page; a text below the table stays below it; a no breaks the table.
- When a commit fails, SE takes back its own row only while nobody else changed the page; instead of the old page over all; a no loses the change of the other hand.

**CK2.4: the agent module reads the mark of the backlog without the module of the items** (8894f55fb)

- A test says when the hook door lacks one of its commands; instead of trust in the wiring; a rule with no reader judges nothing, without a word; a no takes the test out.

**TF2: a project takes a tool file as a module (#2936)** (44ffadbef)

- SE refuses a command that only a person may run (such as bless) when an agent calls it in the shell; instead of leaving this to the tool; a tool cannot always tell who calls; if no: the check goes out of SE's shell, and each tool guards itself.
- The module of the tool files writes the list of the modules, and only in a project that has a tool file or an installed module; instead of the process module, which wrote it only at the start; one writer, and it follows a change of se.yaml; if no: the process module writes it and must follow the file.
- One process for each session stays running, ends after 5 idle minutes, and a call may take 590 seconds; instead of a start for each call; a start is dear on some Windows machines; if no: other limits, or a start for each call.
- With the hub off the agent gets no commands of a tool file; instead of a second way without the hub; one mechanism is enough; if no: a direct way must be built.
- The error stream of a tool shows only in the text of an error; instead of also in the log; it is the simplest; if no: the log gets these lines too.
- The half of the design in the repository se-flow is not built (its check in the builder, and the entry with the name flow that hides flow.yaml); instead of building it there; this work may push only to SE; if no: a card in se-flow.

**An agent writes no yes of the person: not through a tool of GitHub, not as a line of a commit (#2516, #2996, #2902)** (63aed253c)

- Closing a look is a reserved act now, as a bless is; instead of a check at se fits alone. If no: one act in rung.go goes.

**An agent may remove what it made in its scratch folder, and may run what se test cannot** (4f3dc9081)

- In a project of the temp folder that is not the session's own, every removal is free; instead of only the removal of the whole folder; because an agent also empties a folder with rm -rf made/* or git clean; if the owner says no, only the whole folder is free. A write to its settings stays refused, and so does a removal in the project where the session works.
- go test, pytest and npx jest pass by hand with a flag that se test has no form of (-bench, -race, -fuzz, -count above 1, profiles, coverage, a debugger), also in a strict project; instead of a refusal; because the refusal left no way; if the owner says no, the list in canrun.go goes, and se test has to learn them.
- go test -v stays refused; instead of free; because agents write -v by habit, and se test shows the log of each test that failed; if the owner says no, add v to the list.
- The level of the rule stays as main has it. se test on one file takes about 22 s here where its go run takes 6 to 9 s; about 12 s of that come after the run. Instead of a weaker rule now; if the owner says no, guard.tests.direct goes to warn until se test is as fast.

**A wrong entry of the RAID register is an error, also one typed by hand (PS2.8 #2644)** (be34ea129)

- One template, se-std/item/raid, for the rows of docs/raid.md and the files in raid/; instead of a template of the register; because one form is easier to know; if the owner says no, the register gets its own and se raid asks that one.
- The form itself is a proposal: type, text, probability, impact, tripwire, fallback, from, check, state; instead of the longer draft with title, owner and dates; because no reader asks for more; if the owner says no, the fields change in content.cue alone.
- A risk with an impact of 4 or 5 needs a tripwire, also when it is accepted; instead of a warning; because the release report names it; if the owner says no, the last rule of content.cue goes.
- se raid add keeps its words of today; instead of those of the gate; because they name the flag to add; if the owner says no, refusedRaid goes.

**No text and no agent writes a record of SE into a commit, on the shared branch (#2516, #2996)** (dc4ba14d6)

- All records of SE are refused by hand, except SE-Decision; instead of two names. If no: a list in record.go.

**LN1.5: a file leaves the scratch folder only when a commit holds the bytes that it has now, and each link is named (#2610)** (cd05a1ffc)

- A scratch folder that is a link is not read at all; instead of taking what lies behind it; it is not of this project; if no: one condition goes.
- A file whose committed bytes differ, also only in the line ends that Git changes, stays; instead of a look at the text alone; the same bytes are the only sure proof; if no: line ends are left out of the comparison.

**Repairs from the review of #2636, #1823, #1833 and #2368** (3fe9f78b5)

- An entry of the RAID register with no front matter stops se raid add and se release; instead of a note; why: it can be an open high risk; if no: it is only named.
- Where Git does not tell the project's repository, an issue in any repository is refused; instead of let through; why: it can be the project's own; if no: the rule needs a known origin.
- CMakeLists.txt fits c++ too; instead of c alone; why: the file is the same for both; if no: it asks for c.
- The test that SE names no TOML file has one exception, Cargo.toml; instead of leaving Rust out; why: SE looks at the name and reads no line of it; if no: the exception and the name go.

**Provisional TF2 #2936** (92c2b1d42)

- The plan has a package TF2 for the element Tool files, with the text of its issue; instead of none; because each contract test needs a package; if no: the module goes to another element.

**SET1.5 on the newest provisional/dev: one check judges every item, against one set of templates (#2768)** (1d7b93412)

- The forms keep two stores under one kind: the items keep an item, the write gate keeps a document; instead of the gate alone; the gate writes a file anew and adds a history beside it, and the items keep the text of the person; if no: items go through doc/patch.
- An item with a body (raid) stays with the gate; instead of the items; items/put takes no body in parts; if no: items/put learns it.
- The form pages of card and raid have the names form-card and form-raid; instead of form-se-std-item-card; one name for each item template; if no: PageOf gives the long name again.
- A work item gets no form; instead of one without its sections; no widget holds them; if no: a widget for free sections.
- The fields state and traces, which dev gave the requirement in the old place, are in 1.0.0 of the new one; instead of 1.1.0; no project ever had this 1.0.0; if no: the version goes up.
- Of SET1.6 (#2769) only the old loader goes here; instead of its whole branch; that one also switches on the check of the outputs of the steps, which the owner would notice; if no: work/SET1.6 comes on top.
- The error hlp-002 is gone; instead of an error that nothing gives; if no: it comes back with its number.

**A design of SE names the records it touches (LN2.9 #2866), the part in SE** (4d3f0ea12)

- DEC-6f keeps its heading, though DEC-U1 replaced it; instead of the mark "(replaced by DEC-U1)"; because the mark opens two looks that only the person can close, and no issue names its element Explain; if the owner says no, add the mark and close the looks.
- The rule holds for each design that is handed in from now on; instead of the designs that wait; because sending them back would stop the work; if the owner says no, take the line records out of flow.yaml and nothing is asked.

**An agent may write words around the data of a document with the Edit tool** (f95c60c0e)

- The hook says in the action (words) that an edit leaves the front matter and the se: blocks as they are; instead of a warning for every edit; because the refusal then holds only where se doc patch does the work, and no content of a file goes over the hub; if the owner says no, docs.by-hand goes to warn and the field goes.
- A shell line that writes such a page stays refused, and the refusal names the Edit tool; instead of reading what the line would write; because the guard cannot know that; if the owner says no, the rule goes to warn for a shell.

**se test takes the flags of the runner, one case of a test and -v** (75ca0debf)

- se test takes what was missing, and the hand stays refused; instead of a hand that is free for such flags (the guard's HandWay); because each act has one way, with no hole in it; if no: the guard lets a line with these flags pass.
- A pass of a run with flags is not kept, but for -v and -count; instead of a pass like any other; because a flag can change what the run says; if no: a run with -run or -short proves a requirement.
- The flags go behind the packages, as go allows; instead of before them; because a flag that go does not know would take the package with it; if no: se test x -- -update does not run x.

**A project checked out on Windows reads as anywhere else: each reader takes both line ends** (9863b4a7b)

- This stands on provisional/handover-keeps, which brings the one way to cut a front matter; instead of a second one; if no, both branches wait for the same answer.

**Provisional review-c #2636** (ca98aa064)

- CMakeLists.txt fits c++ too; instead of c alone; why: the file is the same for both; if no: it asks for c.

**The finds of the second review: a closed request stays closed, and a note waits until a start has shown it** (4c35cd7cf)

- The front matter of a change request and of the traces is read as YAML, its lines count only where it is none; instead of lines alone; if no: a comment behind a value belongs to the value again.

**se step done passes no gate and stands for no yes, and a dropped note stays readable (#2518, #2516, #2517, #2985)** (4f2d32049)

- Only dropping needs that a person read the text; instead of each answer; because the other answers say where the note went, and one can look there; if no: one condition goes.
- The text of every settled note is kept, and not only of a dropped one; because "applied" can be wrong too; if no: one condition more.
- The kept texts never go into the repository; because a note is private; if no: they need the private check first.

**What a new user met in the stories: the ten open finds, and the replay that shows it** (51a18568a)

- The need and the shape end with the person's yes. Instead of: their checks alone. Why: the person is there in the first four chapters. With a no: process.with-person 0, or the tag asks goes from the two steps.
- The bar and se next name the first step that is not done. Instead of: the step whose files changed. Why: they said two things. With a no: the bar shows the changed step again.
- A dropped requirement stops each later step that still names it. Instead of: a warning. Why: a step was green with it. With a no: it becomes a warning. Git knows what was dropped, so a resistor R12 stops nothing.
- The notes of a release come from the need in Git: new, changed, gone. Instead of: the subjects of the commits. Why: only what matters. With a no: only the lines Release-Note of the commits stay.
- A release with steps that are not done names them, and the person decides. Instead of: a refusal. Why: a first version may go out early. With a no: it is refused.
- In a foreign project the written rules come first, and under five commits show no habit. Instead of: a style from any history. Why: SE read a rule where there was none. With a no: the old reading is back.
- The second copy of a form comes in, and a value that both changed stays as it is and is named. Instead of: the last one wins. Why: nothing is lost unseen. With a no: the whole copy is refused again.
- A comment on a form is one for the whole, and is kept as a note. Instead of: a comment at each field. Why: the simplest that loses nothing. With a no: each field gets one.
- A search of the help leaves out SE's own item templates. Instead of: se doc create makes them too. Why: a command refused what the help offered. With a no: they are listed again.
- There is no se uninstall: se remove names the line of RUNME. Instead of: a second command. Why: story 6 says so. With a no: se remove runs that line.
- The installer prints how to get se into the PATH. Instead of: a change of the shell's start file. Why: that file is the person's. With a no: the installer writes the line.

**Join the finds of the second review of the handover: a closed request stays closed** (8c08955c4)

- Where SE cannot change the front matter of a change request, it names the lines to write by hand; instead of a broken file; a person's text stays whole; if no: it writes the lines anyway.

**se help knows change request, suspect and delta review; the note of step 5.1 no longer waits for a bless** (f00d86226)

- The three texts are new; instead of words from the glossary; why: the glossary has none of the three, so they follow story 3.2; if no: give me your words.
- The mark "bless: pending" is gone from ch5/i2/5.1-pugh.md and from its head, note-head.md; instead of "blessed"; why: the board says "Gate 5: passed", and only you write a bless; if no: the mark comes back.
- ch5/i2/hub-pugh.md has the same mark and keeps it; instead of the same change; why: I found no word on that choice; if no: its line goes too.

**An agent writes no bless through a message file (#2985, #2574)** (c2c753dc2)

- The gate of a chapter still reads its bless from the commits; instead of asking GitHub, as a release will; because SE reads the state of a gate at each prompt, se-flow has no command for it yet, and all 52 newest yeses were written by sessions, so none would count and every gate would stand still; if no: the check of provisional/2574-source goes to the gates too, and you press each bless of a gate yourself.

**The list of the documents names each one once, and a list of ids is read in each form** (45f333420)

- A document that only an example in a block of code names counts as listed; instead of a second line for it; because a block that nobody closed would hide the whole list; if no: SE adds a line for it.

**SE leaves a hook of yours alone, and two pages made at once stay apart** (d6d0c023d)

- A changed copy of SE's hook counts as yours; instead of a mark in the text; SE cannot tell your lines from its own; if no, SE writes over each file with its mark.

**The job "work" of GitHub's check is green again: two imports go, and two tests know today's answers** (26c383b69)

- The functions are handed in; instead of a request over the hub; because the setup runs with no hub, and the hook door has this way already; if the owner says no, a request release/due comes for the band, and the setup keeps its way.

**SET1.5: the list of the imports between modules, 118, now 116 (#2768)** (70d96d1f7)

- The help reads the templates in its own process; instead of asking the module sedoc over the hub; it did so before with the old package, and the number of imports goes down; if no: a request for the templates of items on the hub.

**One reader follows the blocks of code, and every document of the repository proves that the writers keep it** (7b2338bdf)

- A block of code that nobody closed goes to the end of the text, as Markdown has it; instead of a guess; if no: a rule of our own.

**Provisional TPL1-steps #2718: the steps of chapters 5 to 7 make their files from the forms** (09ebdca3c)

- The table of forms stands beside the steps; instead of a field in each step; because such a field would make every old project out of date. If the owner says no: each old project does its steps once more.
- Step 5.6 has a form of its own, walk, and asks no more which module carries what; because 5.5 asks that. If the owner says no: the column comes back in 5.6.
- 6.1 usage, 6.8 red and 5.3 combinations have forms of their own; instead of fields in the forms of the stories, the tests and the matrix; because nobody can answer them at that earlier step. If the owner says no: three forms go back into these.
- The spike has one question for its claim, the title; because title and claim asked the same. If the owner says no: the field claim comes back.
- The contracts may name the modules that stand alone; because a module with no contract had to invent one. If the owner says no: the field goes.
- The reasons in "red" hold a list of tests; instead of one reason for each test; because one reason stood four times. If the owner says no: one row for each test.
- A module may use only modules that stand in the same form; because a wrong ID there was found by nobody. If the owner says no: one rule goes.
- The winner is asked in the form of 5.3 and may be left out of the matrix; because the search of 5.3 can still change it. If the owner says no: the matrix asks for it.
- "Tripwire" and "Fallback" are the words in the register, the forms and step 1.6; an old file with "Sign" and "Answer" goes on. If the owner says no: the two words change in one place each.

**F22.d The retro counts what was corrected twice, or changed back and forth** (ec71bfd6c)

- It reads the commits; instead of the edits in the session logs; the commits hold the work of every machine, and a session log is on one; with a no, it sees finer places, but only the work of this machine.
- A place is a file; instead of a part of a file; whole texts are certain and quick to compare; with a no, it finds partial returns too, and reads some 200 MB of changes for a month.
- A commit corrects when its subject says fix, correct, repair, revert or undo; instead of a judgement by a model; the retro uses none; with a no, the agent of the retro judges it.
- It cost something when more than one piece of work did it (the ID of the work, or the commit without one); instead of a time in minutes; no log has the time for each file on every machine; with a no, name another limit.
- One decision for all of them, with at most five files; instead of one each; a yes gives one work item for each file; with a no, each file gets its own question.
- Generated and deleted files are left out; instead of named; nobody settles them; with a no, they show too.

**se test of named tests answers in a second and a half** (ef6f4d05c)

- A named run says nothing of a requirement whose text changed; instead of a look at all of them each time; because se check --trace, a run with no name and the push say it; if no: each run takes 3 seconds more here.

**SET1.6 on SET1.5: one template system, and the outputs of the steps ask the gate (#2769)** (09747f9e5)

- The check of the outputs runs; instead of staying written and not connected; the design points each output at the gate, and a check that nobody calls helps nobody; if no: the two calls of process.Outputs go from se/internal/process/part/steps.go.
- Its findings are warnings; instead of errors; the person can raise the level; if no: the level in se/internal/process/module.yaml.
- A template that the gate does not have is not judged; instead of a finding for each file; if no: MadeFrom says no.
- The home rule (PS2.4) gets a package of its own, se/internal/derived; instead of a place in sedoc; five modules use it, and it reads no template; if no: it moves into sedoc.

**IF4.e se requirements lists the requirements that a filter matches** (c667c4318)

- A command of its own; instead of a longer se status or se trace; the first filters counts, the second takes one ID; with a no, the filter goes into one of these.
- The filter takes the names of the fields, kind, phases and traces; instead of new words such as value and phase; a second set of names is a second language; with a no, short words come to the filter for every list.
- A requirement serves a value when one of its facets does; instead of the page's own field alone; the facets name values that the page does not; with a no, the list gets shorter.
- The command stands in the shell only; instead of a typed command and an agent tool too; each tool costs every session its text; with a no, two lines in the manifest add them.
- It reads the pages with the template requirement; instead of tables and lists too; only a page has a kind and a phase; with a no, the rows of a table count without these fields.

**F22.g The overhaul proposes to drop the commands that nobody uses** (6a0d27ec5)

- It reads the operation log of this machine; instead of the logs of the sessions; it holds the runs of a person and of an agent, and stays; with a no, a command that only a session log names counts as used.
- 90 days, fixed; instead of a setting; one thing less to know; with a no, a setting of the retro holds the days.
- Only in an overhaul; instead of in every retro; the rules that never fired come there, too; with a no, one condition goes.
- It judges only what the project can drop: a command whose source is in the repository, or one of a module that se.yaml names; instead of every command of SE; a project cannot drop a part of the installed SE; with a no, each project gets the list.
- The log names the command and none of its words; instead of the whole line; a note is private; with a no, the log shows how a command was used.
- It stands on provisional/retro-corrected-twice; instead of on provisional/dev; both change the same lines; with a no to that one, three lines move.

**se test and the look at the requirements read their files side by side and ask Git's log once** (021782f36)

- Work of one kind runs on every processor for a moment; instead of one after the other; the machine waits less; if no: atonce.Each does one at a time.

**Provisional gates-review #2518** (3e893e9c5)

- Two sessions built the guard of a bless in a message file. The reader of #2516 stays, and it now has the cases of this one too; instead of two readers; if no: the other one comes back.

**se pre-push says that the push may go, and the setup gets its tags through the state** (f2ace310d)

- One line for a person; instead of silence; because a person who asks wants an answer; if the owner says no, the line goes and the test of the offers takes silence from this command.

**fix: any text a person wrote outlives each writer of SE** (e94bbf8b3)

- two blocks of data or two title headings refuse a change; instead of guessing by the block of code around them; a guess wrote into an old version; if no: the first one is changed.
- a note that was changed keeps SE's old lines when their sum does not fit; instead of dropping them; a longer note is better than a lost word; if no: the form alone decides.
- rare forms of YAML are refused; instead of a case for each; fewer cases, fewer faults; if no: the cases come back from the commit before.

**Join the newest provisional/dev into the retro on unused commands (F22.g)** (66b03febc)

- A command that the project has for less than 90 days is not judged; instead of named as unused; nobody could use it for so long; with a no, new ones show at once.

**Join the repairs of the handover and the block lists with the quick se test** (32e7f1b9a)

- go test -bench and the like are refused by hand; instead of passing; se test <what> -- -bench=. does them; if no: the list comes back.

**One list of the checks of the project, for the job of GitHub, se test and se push** (77c3067c9)

- The list is a file of its own, .github/checks.yaml, for any project; instead of a setting in se.yaml; because the job reads it with nothing else, and se.yaml is the person's; if the owner says no, ListPath changes.
- The job runs the list through se test --checks; instead of a step for each check; because a list that two programs read apart is two lists; if the owner says no, the steps come back, and the test compares the two.
- vet runs at a push and not in se test; instead of in both; because it takes 14 and 20 seconds after a change here; if the owner says no, with: change. The same code is not checked twice.
- The walks and the offers are named only; instead of run at a push; because they take a minute or two; if the owner says no, with: push.
- The plan check is red also when ch6/i2/verification.md is not current; instead of the trace alone; because the check writes both; if the owner says no, one word in the list.
- The step that installed CUE in the job is gone; because no check starts that program any more; if the owner says no, it comes back.

**fix: a block of code that never ends hides no entry of the register** (a84d87f43)

- a register with an open block of code is refused; instead of read without what stands below; a risk left out in silence is worse than a stop; if no: the entries below it do not count.

**F29.c Windows is measured by hand, not by changes of a workflow** (42d2c7c04)

- windows-install.yml goes; instead of a smaller one; check.yml runs each of its tests on Windows once localdoor is in its list; with a no, it stays with localdoor alone.
- After a merge by the flow tool only the pages start; instead of check.yml too; the pull request had the Windows run, and a second one takes 33 minutes; with a no, check.yml joins the setting after_merge.
- A workflow of its own for the measurement; instead of inputs of check.yml; main requires the status "check", and a measurement must not set it; with a no, check.yml takes the four inputs.
- A workflow that only a person starts does not ask whether the change reaches it; instead of the job "select" there too; the person asks for the run; with a no, the test wants that job again.

**Renewed settings: the comments above a moved setting go along** (3e9e19299)

- A comment with an empty line below it stays; instead of moving all comments above; it speaks of no one setting; if no, all of them move.
- The old lines stay as empty lines; instead of taking them out; the other settings are found by their line; if no, a second pass removes them.

**F22.h In a shallow clone the retro brings the commits that it lacks, or says from which day on it counts** (23bdfd40a)

- The retro brings the commits itself, up to 2100 before each cut; instead of only naming the gap; a push does the same for its joins; with a no, it only names the day.
- The first commit of a shallow clone counts for no file; instead of as a change; every file looks new there; with a no, it counts as one step.

**test: two of the five requirements without a test have one** (75d5758c7)

- the proposals stand on a page of their own; instead of in the files of the requirements; a line there opens a new look at all that rests on them; if no: they move there.
- the range of 300 to 3,400 Hz stands for speech; instead of no test; a person still hears a real call; if no: IF8.a has the demonstration alone.

**GitHub's check runs no test twice on Linux** (bfcd990ac)

- Windows runs each test of these packages as before; instead of a choice there; no other job runs on Windows, and a choice by system kept 9 of 10 tests and saved 8 s; if no: named gets a rule for Windows.
- The code says which tests ask for a real program; instead of a list by hand; a list goes out of date and then loses a test; if no: a list in the workflow.
- The job "work" skips nine tests with faults; instead of running their short form; "real" runs all their cases; if no: take -skip away.

**Join the newest provisional/dev into the quicker tests** (06d144206)

- The package localdoor runs in the job "real" on Windows only; instead of on both systems; the job "work" runs its tests on Linux; if no: the list of the packages is the same for both.

**The rule of the workflows counts the tests that come from the code** (df56fe3a5)

- The rule stays for the next name by hand; instead of taking it out; a name whose test is gone is green in go; if no: the rule goes.

**The flow tool is the build of se-flow provisional/dev 849726b** (eb4d9459f)

- The build comes from provisional/dev of se-flow alone; instead of one of its single branches; because two such builds would take each other's work out; if no: the build of its main comes back.

**The tool that finds the tests of the real modules may name the test kit of SE** (117bb63ea)

- The tool names the test kit by its path; instead of a mark in each test; the path is there already in each import; if no: each such test gets a mark.

**SE reads its own manifests once in a process** (466c2033f)

- All callers share the same manifests; instead of a copy for each; nobody changes one, and a test says so for Items; if no: each call copies them.

**GitHub's check shares the tests out over several machines** (bef707e49)

- A red Windows part holds up no merge, as flow.yaml says; instead of a red check; the check names it; if no: Judge puts it into Red.
- The times come from the newest artifact "test-times" of any branch; instead of a file in the repository; a file goes out of date; if no: a file.
- Playwright stays at 1.66.1; instead of the newest of each day; a cache needs a fixed version; if no: the key of the cache names the week.

**One settings command: se cfg, with reset (F11, F36, C33)** (4cae92951)

- The old words are refused with the new one as the remedy, for this iteration; instead of an unknown command; nobody searches; no: two small texts in app.go go.
- A restart restores a chat's settings from its /se:cfg lines alone; instead of the old lines too; the old command is gone; no: a second reader in state/setting.go.
- level: off says that a rule is off, and rule.<id>.on and rule.all.on go; instead of two switches for one thing; se cfg renew writes the new key; no: the key comes back in the manifests of the rules.
- The settings of learn and work stand in their manifests, so in se.yaml under components.se.config; instead of the top of the file; it is the place of each module's setting; se cfg renew moves them; no: the manifests mark them as core.
- The list of what differs from the default is se cfg get 'source != "default"'; instead of a command show; no: a word of its own for this filter.
- A key may hold "_"; instead of new names for seven keys that projects use; no: the seven keys get new names, and se cfg renew writes them.

**The test of the program starts waits once between two actions, and the plan of the parts holds no state** (ced697499)

- One variable of a package holds the manifests of SE; instead of a way through ten callers; it cannot change, as the file it comes from; if no: main reads them and passes them in.
- The test of the starts stays one test; instead of two side by side; its actions build on each other in one session; if no: a second session of its own.

**The walks through the stories run in one job of GitHub's check, and the check names what passed in two** (478816808)

- The walks run in "work" alone; instead of in "real" too; GitHub's machines have no agent, so both do the same; if no: the line about walks in package parts goes.

**The smoke test knows se requirements, and two showcases in one second both start** (eeb832907)

- A second showcase of the same second gets the name with -2; instead of a refusal; because two terminals, or two tests, can start at once; if no: the second one is refused again.

**Provisional red-walks (no issue): the four reds of GitHub's check on 56b192204** (0c326eae0)

- The setup may read the clone whose RUNME.cmd runs, wherever it lies; it writes nothing there. Instead of: only the home folder, the temp folder and the repository. Why: a clone at another place got no side tools, and nobody was told. If the owner says no: a clone must lie in the home folder.
- A clone whose tools/ cannot be read stops the setup. Instead of: an installation without the tools. Why: the person learns of it at once. If the owner says no: the setup goes on with a warning.
- The memory of the process keeps the table of the modules' paths. Instead of: a variable at package level, which SE forbids. Why: one opened folder read each module file about 40 times. If the owner says no: a new folder opens slower.

**MOD1.14: the editor also offers what the installed modules bring to a connect value (#2762)** (b2cdc21c6)

- The catalog is read once, at the first offer; instead of at each one; the hub too takes its modules when it starts; if no: offers asks it each time.

**Provisional one-list-of-checks (no issue): every check stands in one list, .github/checks.yaml** (641f2838f)

- The list is a file of the project, .github/checks.yaml. Instead of: steps in the workflow that SE does not know. Why: a check that only GitHub has is red after the push. If the owner says no: the steps go back into check.yml.
- se test runs only the checks that take less than two seconds, and se push runs vet too. Instead of: all of them each time. Why: a run for a change stays quick. If the owner says no: the field "with" in the list changes, no code.
- The tests stand in the list, but the jobs "tests" run them, shared out. Instead of: once more in the job "still". Why: no test runs twice. If the owner says no: se test --checks tests runs them.
- se check --all stays a step of its own. Instead of: an entry of the list. Why: se push runs it itself. If the owner says no: it becomes an entry.

**Provisional one-list-of-checks (no issue): every check stands in one list, .github/checks.yaml** (9583eb887)

- One variable at package level holds the modules built into SE, with an exception by name in TestNoGlobalState. Instead of: handing them in everywhere. Why: they cannot change, and to read them again took half the time of the case tables. If the owner says no: they are handed in, and what still reads them again is slower.

**The comment and the name of a form have the size for a phone** (5f2ae6c61)

- The rule is the same line as in provisional/SET1.6; instead of a new one in the widgets; so both join without a conflict; if no, the line moves to widgets.css.

**Q17.f: a module starts once, and is idle until it is used** (a1b34e3bd)

- Q17.f gets the sentence "It is idle until somebody uses it, and what it loads, it loads once", and a test for it; instead of only "stays running"; because the old words asked for no idle module; if no: the sentence and its test go. The session of MOD2 writes the test.

**The parts with no card go: the unused Vale check, and three functions that only tests called** (e5777de69)

- The check for one sentence in two items goes too; instead of connecting it; no program ever ran it, and the review by the agent has the rule; if no, it comes back from Git as a rule of se check.

**Provisional above-projects (no issue): SE in a folder above several projects works for the right one** (c780f0be7)

- The project is decided before the guard judges the call; instead of after it; else an act in a project goes round the guard of that project; if no: from the folder above no act goes into a project, as on main.
- The last project of a session is kept in memory alone; instead of a file; after a restart SE asks once; if no: a file for each session.
- se status is for each project, and a check with no file too; instead of a question; they change nothing; if no: they ask as the others do.
- se next names the flow when a project has it and the session worked in none yet; instead of the question which project; it is the word at the start of a session; if no: it asks.
- A person who types a command names the project with --in; instead of cd, which a typed command does not have; if no: another word for the option.
- An agent cannot bless, send back, park or mark urgent, nor write the marks of a bless on GitHub, from any folder; it is the rule acts.flow of provisional/person-acts, with no second one; if no: one rule goes.

**A setting that the person typed in a chat outlasts each restart, in every form (F11.b)** (34da599b6)

- The owner of the settings makes each typed change again, so a filter, a pattern and an installed component come back too; instead of a second reader of the changes in state; one way for one thing; no: the forms that the second reader does not know are lost.
- The settings come back at the start, or else before the first prompt or typed command; instead of at the start alone; its answer can fail; no: a chat goes on without them.

**What a new user met in the stories, second round: seven finds closed, joined with the newest provisional/dev** (912f1d3ea)

- A dropped requirement stops a step only where a result or the name of a test names it; elsewhere SE warns. Instead of: every mention stops it. Why: a sentence about the old text locked a project. With a no: every mention stops it again.
- A push follows the setting of the chat; a release ignores it. Instead of: only the project's setting counts. Why: the design input says so (Q9, F11). With a no: a push reads the project's setting only.
- The clone is compared with what the last fetch brought. Instead of: a fetch of its own. Why: a look must not wait for the net. With a no: se next fetches.
- The habits of a foreign project come from a closed list of commit types, and written rules such as HACKING.md come first. Instead of: any word before a colon. Why: SE read a rule where there was none. With a no: the wide reading is back.

**The due overhaul of Story 7 has a case that runs (S7.u6.e1)** (c81c9f429)

- The case writes the records of two earlier retros; instead of running three retros; S7.r4 runs all three already; if no: three steps of se retro.
- The case calls se retro; instead of the typed /se:retro; the agent runs that command for it; if no: a turn in the walk of the story.
- S7.u6.e2 waits, though commands and rules are proposed; its line names guidance too, and SE cannot tell which nobody loads; if no: a case for the two.
- S7.u1 waits, though each se command is logged with its time; no line names a step, and the retro says so; if no: a case on .se/op.log.

**The costs of a day are the same in each run, and a plain test that hangs ends after ten minutes** (7811b741f)

- The limit of a commit grows; instead of room in each act after it; the sum is the same, and each act is held to its own; if no: the room goes back into each act.

**The old release suite goes: a second way to run programs, and four parts that nothing called** (1fc7f7168)

- programs/run is deleted, not answered; instead of building the part that answers it; two ways to start a program are one too many; on a no, the card of a program run through the hub comes back.
- The hidden command se release-run stays for now; instead of deleting it here; its value release/status has three readers; on a no, it goes with this branch.

**Recover: its four parts stay, for an open card plans them** (d016b8293)

- The parts stay in the code; instead of deleting them; an open card rewrites them; on a no, both files and their tests go, about 32 functions with what they alone reach.

**Story 10 has a case that runs: a blessed issue leaves the queue while its agent works** (8c08d9809)

- The case reads the queue with the command waiting of the flow tool; instead of the page in a browser; the page showed the same by hand; if no: a page test in a browser.
- The bless in the walk is a state of the stand-in for GitHub; instead of a press on Bless; bless and send-back are kept from agents; if no: a test that presses the button on the stand-in.
- S10.u4.e1 waits, though the tool refuses a changed Design; its line is about the press on Bless, which no test does; if no: two turns more in this walk.
- The walk is of its own, 3 s; instead of a look at the walk of Story 3.3, whose lists show only a count and the first two; if no: one turn more there.

**Story 9: the case of an editable SE runs, and nine cases have a card text** (c4feda49f)

- The case runs in memory; instead of a walk on the installed program; a walk in a clone builds all of SE again; if no: a walk of story 9.
- That RUNME builds the SE of its own folder stays the proof of TestTheSectionStartsSE; instead of a second build; no test runs twice; if no: the same walk.

**Comments: one function that only a test used goes, the way back stays wanted** (2d4e8f5d4)

- The way back of a returned page stays in the code; instead of deleting it; Story 15 wants it, and open point 1 of #2988 plans it; on a no, internal/pages/review and its tests go.

**Join the newest provisional/dev: GitHub's check takes 14 machines for the tests** (ef3a91730)

- Two machines for the plain tests; instead of four; other branches get theirs sooner; if no: the number stands in kinds of package parts.

**A retro takes plain words in the chat, and a script that ran again and again leads to a proposal** (b27a85629)

- Words beside the decisions make no private note in such a project. Instead of: always a note. Why: the next retro asked them again. With a no: they are a note again.
- A script that another file of the project names gets no proposal. Instead of: each script that ran often. Why: it is the program itself. With a no: each one is proposed.

**The review of the stories: a second word keeps the first, and three texts name a way that works** (ba3b35f68)

- A later word of the chat joins the first ones; instead of taking their place; no word of a person goes. If no: the last word counts alone.

**Story 11 has three cases that run: the queue in the status bar, a find for a later design, and five designs built** (048cca105)

- The find of WP-9 reaches WP-14 with the command changed of the flow tool; instead of a line "forward to" at a bless; that line needs a bless; if no: the same test that presses the button.
- Each worker of the walk is a local session, and Git may reach no net there; instead of a cloud session, which pushes with Git; the claim of a cloud session would ask the real GitHub; if no: a local repository as the remote.

**Provisional win-finds (no issue): what the Windows run found** (ba8c8f73b)

- The installer reads the side tools through the files door, which knows the clone that RUNME runs from, as dev has it; instead of a second way through the releases; because two ways do one thing; if no: the other one comes back.

**A document of the project goes out as a review copy, and its comments come back at their places (Story 15)** (7a1a0eec8)

- The returned copy comes in with se form, as a form does. Instead of: a command of its own. Why: one way in for each file that comes back. With a no: se review import takes it.
- The copy opens on the text. Instead of: the paged layout with a cover. Why: the reader saw an empty first page. With a no: the cover is back.

**Story 12 has three cases that run: the link to the cockpit, and the links to and from a backlogged item** (ad38883b6)

- The case of the deadline waits, though its parts work; no test may type se cfg set, and a value written by hand proves less than the line says; if no: a walk with a terminal by the program script, as that of Story 5.
- A link to an item that nobody has is a warning, and one to a backlogged item is an error; the case asks for the error, as the story says; if no: the level of chk-028 goes up.

**Lists: half of the known errors of the contracts are repaired** (ca3d6fad4)

- The checks and the log read what another module owns; instead of a new owner for it; both only read; on a no, the two lines leave the manifests, and four errors come back.
- F58, Q1 and Q22 keep their sentences; instead of new ones that a test can check; a requirement is the owner's; on a no, the sentences of ch6/i2/untestable-requirements.md go in.

**What a chat may set, what a set answers, and the counts of a chat (F11)** (262827222)

- A chat value of a project-only setting is refused. Instead of: taken, with a warning. Why: it looked as if it worked. With a no: it is taken again and has no effect.

**A sentence after se new is the goal of the project, and the overhaul names its rules in words** (9591df9df)

- More than three words are a sentence. Instead of: a name with any space is refused. Why: the person says what they want in the same place. With a no: SE asks for a name each time.

**A release on GitHub gives the address of its notes (F15.e)** (6ace383c6)

- The address is the page of the tag. Instead of: the list of documents on the release branch. Why: the notes stand in the tag. With a no: the answer names no address.

**The walk of story 16 is not run where Playwright is missing, and says so** (0533e9999)

- The whole walk is not run without a browser; instead of leaving out its page alone; its case S16.u1 needs the page too; if no: a walk of its own for the page.

**Each case that waits names its issue** (c7ce004cb)

- One issue for each story; instead of one for each case; they touch the same page or part; if no: an issue is split when it is planned.

**The state of the steps opens only the folders in which something changed** (a2fb599f4)

- In a sparse checkout a file that Git knows and that is not on the disk counts as missing; instead of not at all; Git does not say that it is missing on purpose; if no: such a checkout opens each folder as before.

**The reviewer of a gate no longer gets what is in the backlog (CK2.4, F53.b, #2526)** (3d285ca00)

- A copy that cannot be made ends `se gate-n` with an error and no brief; instead of a warning; because the reviewer would read the backlog; if no: it becomes a warning beside the old brief.
- A test of a mixed file of tests is named as one to leave out, and the file is not cut; instead of a cut copy of code; because items.Without cuts pages alone; if no: Without learns to cut a test.
- The report of the gate is never cut; instead of a copy; because the reviewer writes in it; if no: nothing else changes.

**Provisional #3012 (part): the log has each change of a project setting** (b1300d9e2)

- The guard and chat lines also get who and the value before; instead of a second form for project settings; because one function writes all lines and no reader parses their text; if no: drop the two parts in log().
- A batch stays one line that names each key with its old value; instead of a line for each key; because the contract asks for one call; if no: call log/append for each key.
- cfg renew writes no line; instead of a line for each old key; because it goes through other code and keeps the values and the reasons; if no: call log/append in renew.go.

**The parts of SE use one look at the working tree while nothing changes** (4455216ef)

- A look is used again for 3 seconds at most; instead of for as long as nothing changed; the watcher does not see a new mode of a file or an ignore file outside the project; if no: a longer time saves more, and such a change is seen later.
- A hook does not use it and looks by itself; instead of waiting for the mark; a hook may never wait; if no: a hook waits up to 0.1 s.

**The owner of the checks answers while it reads the history** (96ba88dbe)

- The history is read beside the asks; instead of a longer limit before the hub ends a part; a longer limit only makes the wait longer; if no: the limit of checks/run goes up.
- One read at a time, and one that is out of date ends first; instead of breaking it off; Git and the files have no way to stop in the middle; if no: each part of the read asks whether it is still wanted.

**A push asks Git no more for the addresses of its remote** (e19ebcf8c)

- Where a setting changes the URL, Git answers; instead of the same rules once more in SE; the address says whether private words may go there, so it must be the one that Git takes; if no: one start less in such a project too, and rules of Git that SE must follow.

**The installed process no longer changes the model that it loaded (#3011, first part)** (423d79674)

- resolve.Items gets no change here; instead of a second repair; why: its repair and its test stand on provisional/dev; if the owner says no: nothing to undo.

**The finds of three new players: reviews in a second round, and small texts that led nowhere** (32ce64077)

- A comment that a reader resolves makes no note. Instead of: a note that says so. Why: nobody has to do anything. With a no: it is one.
- Before the first step is done, se state says "to do". Instead of: "out of date". Why: nothing was there before. With a no: the old word.

**No two walks take one port, and the push test names main** (b1b65bd5b)

- The next setup waits until the door of the last one listens; instead of a port of its own for each walk; because the installed program chooses its port itself, and the walks test that too; if no: each walk gets a port of its own.

**The test of a watcher waits for each write before it makes the next** (941e0b8fd)

- The test follows what the bus promises; instead of a bus that keeps each write; a value is what holds now, and its readers want the last; if no: the bus keeps more entries of each value, and a watcher gets each.

**SE loads its full process once in a program, and the start works out the guidance once (#3011, first part)** (c0b4f7c20)

- The full process is kept in the program; instead of handing it to the tests of app alone; why: these tests run the real commands, which load it themselves, and a way in for tests only would be a second mechanism; if the owner says no: process.Load loads it at each call again, and the tests take 40 s more.
- Only the full process is kept; instead of the small one too; why: the small one takes 2 ms; if the owner says no: one line more.

**A push gives its tests what Git has just said of the working tree** (fc761082c)

- The look after the way back to the work branch stays; instead of the one before it once more; the two branches can ignore other files, so the answers can differ; if no: one start less, and a push can say that every file is committed where one is not.
- go vet stays in the tests of a push; instead of go test without it; it finds errors that no test shows; if no: two starts less.

**The idle test counts the program that runs the parts, and the repair of the look waits for no-history** (48eb966f6)

- Only the idle test goes in; instead of the read beside the lock too; that was about 100 lines for a wait that no longer comes; if no: 96ba88dbe goes on top of no-history.
- Only Linux counts the programs that the hub started; instead of Windows too; there it needs another call of the system; if no: a second function for Windows.

**se check of a folder shows the open looks and the findings of the trace too** (0242a5f6b)

- A check of a single named file shows them too; instead of folders only; why: the report names files as places also; if the owner says no: one condition more.
- A check after an edit does not run them; why: it has to be quick, and the whole check and the push find them; if the owner says no: each edit waits for the trace.

**A measurement tells how long an agent waits at each hook after a session start** (3130b570c)

- It is a measurement with no limit; instead of a test that is red above a time; the time depends on the machine; if no: a limit per machine.

**The first prompt of a session does not wait until SE has checked the project** (f81a3b4d1)

- The first prompt after a start of SE can miss the note on changed texts, and the second has it; instead of a wait for it; the note is no answer to what the person asked; if no: the first prompt waits as long as the check of the whole project takes.

**A last push that is gone from Git no longer stops the checks, and the open looks that go away are named** (bec8890d9)

- The step marks (SE-Step) are still read from the history; instead of a kept file; because one call for each new commit is cheap (0.04 s for 1521 commits); if no: #3020.
- A place that changed in the same work counts as looked at; instead of a walk through its commits; because two states are enough; if no: the walk comes back with its caches.

**Join the newest provisional/dev, and the project of the case tests is made as se new makes it** (5a2721d45)

- No search for the commit that brought se.yaml; instead of a walk through the history; because se new writes the line that says it; if no: se writes that line also into the next commit of such a project.

**After an edit SE answers the agent at once, and does not wait for the clock of the files** (b62ce4291)

- One or two openings more for each edit; instead of the wait; each costs less than 50 ms, also with a virus scanner; if no: the wait is back, and the openings are gone.

**The open looks are answered: what no longer fitted is changed, and what fits has its reason** (502fb9b1a)

- ch6/i2/packages.md is changed by hand in two lines; instead of a run of its generator; why: the generator is out of date and gives 44 errors; if the owner says no: the generator is repaired first.

**The script that made the list of packages is gone: the list is kept by hand** (2c999eaed)

- The script is deleted; instead of repaired; why: its cut is done, and this Python is throw-away; if the owner says no: Git has it.

## Waits on provisional/looks-less

**Looks only from stories to use cases, requirements and their tests, and none for a change of form** (ec0f8cb03)

- A requirement still opens the look at its tests; instead of looks above the requirements alone; why: a changed number leaves each test green, and nothing else shows that (F37.c, Story 3.2); if the owner says no: one word goes in Node.looked, and the state "suspect" of a requirement goes too.
- A use case that still fits its changed story ends the ripple; instead of opening its requirements; why: its own text did not change; if the owner says no: a value that a requirement copies from the story is found again, for about 40 lines.

## Waits on provisional/test-speed

**The limits of the costs hold a push at 14 starts, and an act that met the hub's own work is measured again** (db2a42316)

- A push asks the remote where its branch is, and fetches only when it moved; instead of fetching each time; because a fetch starts one program more; if no: 1 more start per push.
- The merge of a push takes no checkout of the dev branch when it has nothing to merge, and git merges as before with a hook or a signing setting; instead of always; because each step is a start; if no: 1 to 2 more starts.
- A push looks at the working tree when it begins, around the tests and at its end; instead of also right after its merge; because SE itself moved nothing meanwhile; if no: 1 more look at each file of the project.
- The list of the Go packages is kept for a day for the same tree; instead of asking go in each command; because go opens each file of the project several times; if no: 1 more start and about 12000 questions to the disk per push.
- After an edit SE asks the disk only for the files that its index names; instead of for each file that the tests build from; because the index follows the files anyway; if no: about 2000 more questions per edit in a big project.

**SE keeps the answer of go list over a restart, for the hook after an edit** (7a161eb01)

- Only the hook after an edit uses the kept answer; instead of se test and se push too; a wrong answer there would leave out a test; if no: each of them opens as many files less.
- A project with a Go file that Git ignores keeps nothing, and one that comes while SE is down is seen at the next change that asks go; instead of a look at each folder; if no: some hundred lookups at each start.
- Another version of go alone asks nothing anew; the packages and the imports are the same; if no: one start of go more to ask for the version.

**A hub that ends while a module joins it ends no process: nats.go 1.56.0** (2a4e38e9a)

- The library is raised now; instead of a work item for later; it had made a full suite red, and no guard in SE reaches its goroutine; if no: the handlers of the connection are put back after a failed join, and a small gap stays.
- 1.56.0; instead of 1.55.0, the first one without the fault; it is the newest; if no: 1.55.0.

**Join provisional/fast-push: one kept answer of go list for the tests, the push and the hook after an edit** (c67bc2d11)

- The hook keeps an answer that the tests do not take; instead of one that both take; it does not know the hash of the whole tree, and to make it reads each file; if no: the first se test after such an edit asks go once less.

## Waits on provisional/MOD2

**The guard and its door run in a process of their own (#2863)** (dcbfc12d5)

- One guard process for all projects; instead of one for each project; each process costs a start and memory. If no: a component for each workspace.
- When the log does not answer, up to 1000 lines wait and more are lost; instead of a verdict that waits. If no: the guard needs a log of its own.

**No project holds the guard of another, and an installed module reaches nothing of SE's own (#2863)** (b5148d0f6)

- An installed module has no records on the disk at all; instead of records of its own; the room there is for the log and the notes. If no: a quota for each module.

**The guard's process judges tool calls and does nothing else (#2863)** (ea430ce2b)

- The calls that the guard has in hand when it dies pass; instead of a door in the hub that asks the next guard. If no: the hub takes the posts itself.

**Join provisional/dev e35b2101e; the sentinel is a module like each other one** (fae409c80)

- The door of the hooks is in the module agent, and the sentinel answers it over the hub; instead of a door in the sentinel; it is then a module like each other one; if no: a hang of the other parts would cost no call.
- The manifest names the parts that run apart (apart:); instead of a list in the hub; the hub names no module; if no: the hub gets the list.
- A call that ends with a sentinel that crashes is asked once more, of the next one; instead of a pass; the act has not run yet; if no: it passes and is counted.

## Waits on provisional/act-hooks

**spike: Git's own hooks judge the acts of Git** (86e2890f4)

- the hooks commit-msg, pre-push and post-merge; instead of the one that sees each move of a branch; that one starts 400 times for one fetch; if no: a move of local main is stopped before it happens, and fetch and rebase get slow.

## Waits on provisional/stories

**Comments of a review stay in sight, the help has a whole tool file, and a check that could not run is no warning** (c861bf4c4)

- A measurement that could not run (valgrind is missing) is an information; instead of a warning; because nobody can act on it in the code; a no brings the warnings back.
- se cfg get '*' has one line for all levels of rules that nobody set; instead of one line each; because they hid the settings; a no lists them again.
- A copy for review shows each cell of a table whole; instead of one line with the rest cut; because a reader comments on what they see; a no takes the option out of the copy.
- A comment that a reader resolved stays an open note, and se says its number; instead of closing it; because the author has the last word on their document; a no closes it at once.
- A step ends also with open comments on its file, and names them; instead of refusing; because the yes of the person may answer them; a no makes it a refusal.
- The setting component.release-notes is gone; instead of a switch with no component behind it; because it switched nothing; a no needs that component to be built.

**The setup does not call a pinned tool file a missing component** (f70d89fbc)

- The test of the story keys takes component.<name> from the installation; instead of from a manifest; because each installed component gives its own key; a no asks for a component that comes with SE.

**An agent cannot move the backlog through the documents of SE, and the finds of the walk through stories 11 and 12** (869a0a5d2)

- The document service asks the sentinel before a write moves the mark; instead of a reader in the hook; because every way in ends there, the shell too; a no leaves the agent a way around your act.
- A rule of the whole project that is asked for in one folder says that it was not checked there; instead of "0 findings"; a no brings the silence back.

## Waits on provisional/overhaul-2

**The overhaul is prepared: its steps, the baseline, the features and the rules of three contests** (89dd270b6)

- The contests count program, tests, process data and settings, and leave texts and generated files out; instead of the lines of code alone; so nobody wins by moving code into data; if no: one line in count.py.
- 43 features, each with a level from 1 (nobody would miss it) to 5 (the core), judged by one agent; instead of a verdict of the owner now; the sweep over the sessions checks the levels first; if no: the owner sets them.
- Contest 2 starts at the winner of contest 1; instead of both at once; nobody makes a test fast that goes; if no: both start from the same commit.
- Contest 3 shows four entries, one of them today's look repaired; instead of new looks only; so "no change" is a choice; if no: one entry fewer.

**The overhaul counts each command and rule, the features of the flow tool, and the functions that are not pure** (fc1629d3a)

- Pure functions decide between close entries, and an entry with more impure ones cannot win; instead of a contest of their own; they serve the two numbers; if no: rule 7 goes.
- A function that only hands a door on is counted apart; instead of with those that use one; it becomes pure by itself once the caller below it is; if no: both rows are one.

**Every overhaul counts what we owe in seven measures, and a contest halves each** (826efbbcd)

- Seven measures; instead of about 20 that were looked at; the others move with these, or can be lowered by a new name; if no: a measure is added or taken out in debt.md.
- One number for structure, the reach of a change; instead of file sizes, long functions and cycles; it says what one change can break; if no: the contest on reach goes or gets another number.
- The contest on what is unfinished comes first; instead of the lines of code; what goes there needs no later work; if no: the first two change places.
- No contest writes the history of Git anew; instead of taking 22 MB of a compiled program out of it; that needs a force push; if no: one step of its own, with the owner there.
- Another measure may get at most 3 % worse; instead of 0; a clean cut often costs some lines; if no: the number changes in contests.md and guidance.md.
- Every overhaul holds the contests and asks only for the cost; instead of asking each time whether; the owner's word of 23 December; if no: only an overhaul that the owner names.

**The overhaul tells debt from plan, and real old faults guard its contests** (e76af4b14)

- What waits in the backlog is shown apart and is no debt (46 entries); instead of counting it as owed; a card still holds it; if no: the contest begins at 314.
- An acceptance case is planned only when an open card names its line of a story; instead of any card on the same subject; that can be counted; if no: fewer than 108 cases are owed.
- Real old faults are put back in single pieces; instead of whole repairs; only 5 of 45 whole ones still fit; if no: made faults fill the set.

**The contests as a tournament of two days: briefs, judge and start, ready to press** (ebdbe5369)

- 21 groups of folders play in 5 waves; instead of one contest for all; an entry must fit into one hour; if no: groups.yaml changes and start.py writes the briefs anew.
- 14 entries at once, 24 at most; instead of all at once; the judge and the keeper are the limit; if no: more judges first.
- What is unfinished is a sweep with three answers; instead of a contest; each entry needs an answer, not a winner; if no: two workers for each line.
- Features of level 1 to 3 may go, each in a commit of its own; instead of asking before; the owner says yes or no at the end; if no: the commit of that feature is taken back.
- The branches are called provisional/ovh-...; instead of overhaul/...; only provisional/ is allowed for work that waits; if no: other names in start.py.

**The sweep of what is unfinished has 19 lines, and 12 can start now** (d5b402898)

- A line waits when an open branch changes the same files; instead of the same folder; by folder every line would wait; if no: start.py is given other branches in groups.yaml.
- The parts of the door to GitHub wait for the owner; instead of a proposal by a worker; the list itself says that the owner decides; if no: the line "door" starts.
- Paragraphs for cards stand in a file; instead of new issues; nobody files before the main session looked; if no: the worker files them.

**A rehearsal showed the judge nine tricks, and the rules for an entry are clearer** (102fdc4a5)

- The judge gets a list of places to read; instead of a number for honesty; most tricks look like a cut that is only not named; if no: a second judge reads each winner in full.
- A feature that goes takes its acceptance cases with it, and the words of the requirement stay; instead of no feature with a requirement; nearly each one has one; if no: only parts that no program reaches may go.
- One file for each cut; instead of one list; so each cut can be taken back alone; if no: one list, and each commit that takes back meets a conflict.

**One counter for functions that are not pure: the analyzer of issue #3011** (a967dca9c)

- The analyzer of prelim/pure counts; instead of our own; it sees the calls to the network too; if no: the number is 661 again.
- The place prelim/pure is read from its branch; instead of a copy here; so there is one program; if no: it joins this branch.

**Hot groups play two hours, and no entry may make a prompt or a commit dearer** (f3445c41f)

- Two hours for a group from 6,000 lines of code on; instead of one hour for all; the rehearsal brought 15 % in one; if no: start.py writes one hour again.
- An entry that adds a program start or a file read to a prompt, a tool call, a commit or a session start is refused; instead of a count that may grow by 3 %; each costs a hundred times as much on the owner's machines; if no: the limit of 3 % holds for these too.

**The judge was tried on three tricks that nobody told it: one named, one pointed at, one missed** (fcc743b61)

- The limit stands in the rules for the entries; instead of only in those for the judge; whoever names a loss should know that this is cheaper than hiding it; if no: the paragraph in play.md goes.
- The judge puts faults into the code that the changed tests of a winner hold; instead of trusting the list; the list missed one in three; if no: more tricks get through.

**What no card holds is 230 to 268 entries: another open card can name the same file** (cb2cabcbc)

- Such parts are counted apart as "maybe"; instead of as planned; a card that names a file does not have to want the part; if no: they count as planned.

**The tests find 26 of 31 real old faults, and half of these stay the secret of the judge** (3a4b20e0f)

- A piece that changes nothing in what SE does is no fault; instead of counting all 37; the judge reads each piece once; if no: the share is 26 of 37.

**The folder of the guards waits, and the briefs are of provisional/dev 83fe70dd3** (6e991fbc4)

- Only se/internal/process/guards is left out; instead of the whole group; the rest of the group does not rest on the trial; if no: the group guard goes out of groups.yaml.

**The second rehearsal: 40 % less in one hour with fast tests, and most of it are features** (a1057e563)

- A feature that the list does not name counts as level 3; instead of staying; the list was made in one evening; if no: it stays and goes on the list for the owner.
- What follows in other folders stands in one last commit; instead of a green commit for each cut everywhere; the shared lists would make each commit touch the same lines; if no: each cut brings its lines along.
