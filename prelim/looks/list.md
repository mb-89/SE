# The places to look at again

State: commit d84a604b9 (provisional/home-items). 189 places, not 215: the check gives this number at this commit. A 119, B 35, C 30, D 5. Nothing is closed. The branch moved one commit on (4af29575d) while this was written; that commit was not looked at.

**28 December, evening: on provisional/home-looks 39d843f90, with the simple gate in it, 97 of the 189 are settled and 92 are open.** No place is new.

- 87 are closed as an agent's word, each with its own reason in its own commit, and Git says that an agent said it. Before each word the code or the whole document behind the place was read. Three of them had a cause before, which the simple gate took away: 45 (the small review), 95 and 96 (a note left for the next retro).
- 10 went by themselves, 155 to 161 and 163 to 165: these tests of the old gate are gone, and new ones on the same requirement prove the simple gate.
- 21 of the open ones are read and still fit, and no word can say so yet: the tests of the call listener (166 to 169, 171 to 187). SE counts a word for one test of a requirement for all its tests. It would then hide 170, 188 and 189, which do not fit.
- 8 of the open ones fit and stand on an item that has another open place, and a word names the whole item: 74, 118, 120, 121, 123, 124, 131, 151.
- The other 63 wait for the person: causes.md.

In group A the reason below still says how much was read before; what was read since stands in the commit.

A: only wording. B: only an agent's sentence, or missing. C: a word of the person on record. D: cannot tell. "Later" is the wording of agents, "person" the wording that stands now.

The reason says how much was read. Where it names a cause, causes.md has it for the person.

## 1. B: use-cases/UC11-feed-forward-a-late-idea.md:8 (UC11)

- Requirement: Story 3.2
- Differs: older: "changed at each gate it crosses Parked: whether a change gets a delta review at each gate it crosses. What changed is read through the"; newer, by agents: "changed at each gate it crosses At each gate that the change crosses, the reviewer reads only what changed since the last review there. What changed is read through the"
- Cause: a review that was parked
- Reason: Read (the use case, both texts of the story): SE gives a late idea a review at each gate. The older story says that this is parked; the use case and F37.e ask for it. The story was changed in c92611d95, 24 December, and its commit says: on a no, the word comes back.

## 2. B: use-cases/UC16-run-streams-and-backlog-work.md:8 (UC16)

- Requirement: Story 12
- Differs: older: "is a reserved act (F61, F64), blessed in the cockpit's process view; there is no se gate."; newer, by agents: "is a reserved act (F61, F64): you bless the issue of the gate in the cockpit. There is no se gate."
- Cause: the backlog at a gate
- Reason: Read (the use case, both texts of the story, se/internal/app/backlog.go, gatepage.go): a plain yes to a gate leaves every backlogged thing in the backlog, and the yes is given on an issue. The older story: the yes is refused while an item has no answer, and it is given in the cockpit's process view. The use case still says that SE asks for each item. Since 3be78ce14 and 0b042471f, 24 December.

## 3. A: requirements/C14.md:10 (C14)

- Requirement: Q17
- Differs: later, by agents: "each request name on the hub. The hub lists which module answers"; person: "each request name on the hub, and the hub lists which module answers"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The whole entry was read.

## 4. A: ch6/i2/packages.md:60 (SB1)

- Requirement: F57.d
- Differs: later, by agents: "owns a package at a time. The taker is a cloud worker, a local session,"; person: "owns a package at a time: a cloud worker, a local session,"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Only the plan line was read, not the code behind it.

## 5. A: ch6/i2/packages.md:60 (SB1)

- Requirement: IF6.b
- Differs: later, by agents: "hold the plan and its progress. There is one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body. Their shape there is one that agents read and the cockpit renders"; person: "hold the plan and its progress: one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body in a shape agents read and the cockpit renders"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Only the plan line was read, not the code behind it.

## 6. D: ch6/i2/packages.md:68 (WE1.1)

- Requirement: C1.a
- Differs: later, by agents: "reviewers and researchers SE starts. Each runs at its default rung of autonomy"; person: "reviewers and researchers SE starts, each at its default rung of autonomy"
- Cause: pages about code that is gone
- Reason: The plan line asks for a worktree that SE makes ready. The code was taken out in 540ef0079, 22 December, for nothing called it. C1.a asks for a fresh worker and names no worktree, so I cannot tell whether the line still has a purpose.

## 7. B: ch6/i2/packages.md:77 (SH1.1)

- Requirement: Q3.a
- Differs: later, by agents: "Machine: nothing outside SE's own installation, its own state, cache and temporary folders, and the project's repository."; person: "Machine: nothing outside SE's own installation and the project's repository."
- Cause: SE writes outside the project
- Reason: The later text allows "its own state, cache and temporary folders"; the person's text allows only the installation and the project. The whole texts of the two dates were compared; until 28 December, 17:00, this place stood in group A. Only the plan line was read, not the code behind it.

## 8. C: ch6/i2/packages.md:114 (IS1.1)

- Requirement: IF6.b
- Differs: later, by agents: "hold the plan and its progress. There is one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body. Their shape there is one that agents read and the cockpit renders"; person: "hold the plan and its progress: one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body in a shape agents read and the cockpit renders"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 9. C: ch6/i2/packages.md:115 (IS1.2)

- Requirement: C1.a
- Differs: later, by agents: "reviewers and researchers SE starts. Each runs at its default rung of autonomy"; person: "reviewers and researchers SE starts, each at its default rung of autonomy"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 10. C: ch6/i2/packages.md:115 (IS1.2)

- Requirement: F57.d
- Differs: later, by agents: "owns a package at a time. The taker is a cloud worker, a local session,"; person: "owns a package at a time: a cloud worker, a local session,"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 11. A: ch6/i2/packages.md:116 (IS1.3)

- Requirement: F54.c
- Differs: later, by agents: "gives it a disposition (F61.g). A collector is a worker's field report when its work is done, a gate, or a retro. A retro collects the notes of the local sessions on its machine. Duplicates merge. Two gaps are accepted, only for notes in local files. One gap is a worker that stops before its field report. The [...]"; person: "gives it a disposition (F61.g): a worker's field report when its work is done, a gate, or a retro, which collects the notes of the local sessions on its machine. Duplicates merge. Accepted gaps, only for notes in local files: a worker that stops before its field report; a session on a machine where"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The plan line asks for what the text asks; the file it names is not in SE, so this is not built, or not found.

## 12. A: ch6/i2/packages.md:158 (SP4)

- Requirement: IF6.b
- Differs: later, by agents: "hold the plan and its progress. There is one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body. Their shape there is one that agents read and the cockpit renders"; person: "hold the plan and its progress: one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body in a shape agents read and the cockpit renders"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Only the plan line was read, not the code behind it.

## 13. A: ch6/i2/packages.md:192 (HUB1.1)

- Requirement: Q2
- Differs: later, by agents: "On the reference machine, SE shall: a. finish the install line on a clean machine within 5 minutes. b. answer \"what do we do next?\" within 30 seconds. c. push a one-file change whose tests"; person: "On the reference machine, SE shall: - finish the install line on a clean machine within 5 minutes - answer \"what do we do next?\" within 30 seconds - push a one-file change whose tests"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 14. A: ch6/i2/packages.md:204 (LOG1.2)

- Requirement: F22.a
- Differs: later, by agents: "log the time of each step and the commands it ran. SE also extracts the tokens of each step where"; person: "log the time of each step, the commands it ran, and the tokens of each step where"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 15. A: ch6/i2/packages.md:205 (LOG1.3)

- Requirement: F54.b
- Differs: later, by agents: "stay private and out of Git. They are in one private notes artifact per"; person: "stay private and out of Git: in one private notes artifact per"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 16. A: ch6/i2/packages.md:216 (RG1.4)

- Requirement: F33
- Differs: later, by agents: "without doubt, SE shall correct it and go on. SE shall also report the correction with its next"; person: "without doubt, SE shall correct it, go on, and report the correction with its next"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The main code behind the line was read in part.

## 17. B: ch6/i2/packages.md:219 (RG1.7)

- Requirement: Q3.a
- Differs: later, by agents: "Machine: nothing outside SE's own installation, its own state, cache and temporary folders, and the project's repository."; person: "Machine: nothing outside SE's own installation and the project's repository."
- Cause: SE writes outside the project
- Reason: The later text allows "its own state, cache and temporary folders"; the person's text allows only the installation and the project. The whole texts of the two dates were compared; until 28 December, 17:00, this place stood in group A. Of the code behind the line only the head comments were read.

## 18. A: ch6/i2/packages.md:238 (IT1.1)

- Requirement: Q21.a, Q21.c
- Differs: later, by agents: "file read and every process start. Such software can make both 100 times slower"; person: "file read and every process start, which can make both 100 times slower"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 19. A: ch6/i2/packages.md:241 (IT1.4)

- Requirement: Q21.b
- Differs: later, by agents: "state queries over the whole project. It answers them as a database answers them from"; person: "state queries over the whole project, as a database answers them from"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 20. A: ch6/i2/packages.md:250 (PG1.1)

- Requirement: IF4.c
- Differs: later, by agents: "pages on one base page template. They have one style everywhere, each template rendered as a view and a form, usable offline, saved with its data. The pages: cockpit, work item page, template form, retro report, benchmark ask, release confirmation, documentation. The cockpit holds the plan and its bless, back [...]"; person: "pages on one base page template: one style everywhere, each template rendered as a view and a form, usable offline, saved with its data. The pages: cockpit (the plan and its bless, backlogging, the progress map, the queue, the process view with the gates and their bless, the trace, the settings (F11)), work i [...]"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Only the plan line was read, not the code behind it.

## 21. A: ch6/i2/packages.md:253 (PG1.4)

- Requirement: F44.c
- Differs: later, by agents: "work package's design input and output are in its issue body (IF6.b). Every lasting item is one file in the repository. SE"; person: "work package's design input and output in its issue body (IF6.b), every lasting item as one file in the repository. SE"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 22. A: ch6/i2/packages.md:253 (PG1.4)

- Requirement: IF4.c
- Differs: later, by agents: "pages on one base page template. They have one style everywhere, each template rendered as a view and a form, usable offline, saved with its data. The pages: cockpit, work item page, template form, retro report, benchmark ask, release confirmation, documentation. The cockpit holds the plan and its bless, back [...]"; person: "pages on one base page template: one style everywhere, each template rendered as a view and a form, usable offline, saved with its data. The pages: cockpit (the plan and its bless, backlogging, the progress map, the queue, the process view with the gates and their bless, the trace, the settings (F11)), work i [...]"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 23. A: ch6/i2/packages.md:294 (SP10)

- Requirement: Q2
- Differs: later, by agents: "On the reference machine, SE shall: a. finish the install line on a clean machine within 5 minutes. b. answer \"what do we do next?\" within 30 seconds. c. push a one-file change whose tests"; person: "On the reference machine, SE shall: - finish the install line on a clean machine within 5 minutes - answer \"what do we do next?\" within 30 seconds - push a one-file change whose tests"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Only the plan line was read, not the code behind it.

## 24. A: ch6/i2/packages.md:294 (SP10)

- Requirement: Q21.a
- Differs: later, by agents: "file read and every process start. Such software can make both 100 times slower"; person: "file read and every process start, which can make both 100 times slower"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Only the plan line was read, not the code behind it.

## 25. A: ch6/i2/packages.md:310 (SP11)

- Requirement: Q2
- Differs: later, by agents: "On the reference machine, SE shall: a. finish the install line on a clean machine within 5 minutes. b. answer \"what do we do next?\" within 30 seconds. c. push a one-file change whose tests"; person: "On the reference machine, SE shall: - finish the install line on a clean machine within 5 minutes - answer \"what do we do next?\" within 30 seconds - push a one-file change whose tests"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Only the plan line was read, not the code behind it.

## 26. A: ch6/i2/packages.md:310 (SP11)

- Requirement: Q21.a
- Differs: later, by agents: "file read and every process start. Such software can make both 100 times slower"; person: "file read and every process start, which can make both 100 times slower"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Only the plan line was read, not the code behind it.

## 27. A: ch6/i2/packages.md:318 (VC2.1)

- Requirement: F4.b
- Differs: later, by agents: "handover before every compaction or clear. SE also pushes at every gate."; person: "handover before every compaction or clear, and pushes at every gate."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 28. B: ch6/i2/packages.md:319 (VC2.2)

- Requirement: F4.c
- Differs: later, by agents: "the state and the last handover. It reports what is done and where"; person: "the state and the last handover, and reports what is done and where"
- Cause: nothing is pushed at a gate
- Reason: Code read (se/internal/vc/gatepush.go, resume.go; state/handover.go): PushGate and Resume are built, and no program calls them (searched all Go files). So SE pushes nothing by itself at a gate and does not look for a newer checkpoint on the remote at a start. The handover note stays on the one machine. The person's text asks for the push at every gate and for the last handover on any machine (F4.b, F4.c). The local handover is noted in the code as the person's decision of 20 December (HND1): only an agent's comment has it. For the missing push no sentence asks; the person's word in DEC-U82 says that gates push.

## 29. B: ch6/i2/packages.md:320 (VC2.3)

- Requirement: F4.b
- Differs: later, by agents: "handover before every compaction or clear. SE also pushes at every gate."; person: "handover before every compaction or clear, and pushes at every gate."
- Cause: nothing is pushed at a gate
- Reason: Code read (se/internal/vc/gatepush.go, resume.go; state/handover.go): PushGate and Resume are built, and no program calls them (searched all Go files). So SE pushes nothing by itself at a gate and does not look for a newer checkpoint on the remote at a start. The handover note stays on the one machine. The person's text asks for the push at every gate and for the last handover on any machine (F4.b, F4.c). The local handover is noted in the code as the person's decision of 20 December (HND1): only an agent's comment has it. For the missing push no sentence asks; the person's word in DEC-U82 says that gates push.

## 30. C: ch6/i2/packages.md:329 (VC3.1)

- Requirement: IF6.b
- Differs: later, by agents: "hold the plan and its progress. There is one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body. Their shape there is one that agents read and the cockpit renders"; person: "hold the plan and its progress: one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body in a shape agents read and the cockpit renders"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 31. C: ch6/i2/packages.md:329 (VC3.1)

- Requirement: DEC18
- Differs: later, by agents: "own. Issues may refer to it. The repository refers to issues only with good reason, and a decision taken in an issue is written down as a decision. The dispatcher reads its queue with conditional requests (ETag) and starts an agent per ready package up to the cap. Git and GitHub are required; no offline work, [...]"; person: "own: issues may refer to it, it refers to issues only with good reason, and a decision taken in an issue is written down as a decision. The dispatcher reads its queue with conditional requests (ETag) and starts an agent per ready package up to the cap. Git and GitHub are required; no offline work, no other ho [...]"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 32. B: ch6/i2/packages.md:330 (VC3.2)

- Requirement: F15.f
- Differs: later, by agents: "the places the project settings name. The pages of the development version go beside them."; person: "the places the project settings name, with the pages of the development version beside them."
- Cause: a closing line in a pull request
- Reason: Code read (heads of se/internal/io/forge/pulls.go): the call that opens a pull request writes a closing line (Closes #) into it, and no program calls it. The person's text forbids the closing keyword (C1.b, IF6.b). In Git since 0b4e67880, 22 December. The look itself (F15.f) differs in punctuation only; the publishing of pages is not wired up.

## 33. A: ch6/i2/packages.md:331 (VC3.3)

- Requirement: IF6.c, IF6.e
- Differs: later, by agents: "an issue only with good reason. A decision taken in an issue"; person: "an issue only with good reason, and a decision taken in an issue"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 34. A: ch6/i2/packages.md:341 (IT2.3)

- Requirement: C11.a, C11.b, C11.c, C11.d
- Differs: later, by agents: "only where it cannot be derived. Examples of such a value are a decision, a measurement or a"; person: "only where it cannot be derived, such as a decision, a measurement or a"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 35. A: ch6/i2/packages.md:350 (IT3.2)

- Requirement: Q21.b
- Differs: later, by agents: "state queries over the whole project. It answers them as a database answers them from"; person: "state queries over the whole project, as a database answers them from"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 36. C: ch6/i2/packages.md:358 (ST1.1)

- Requirement: F11.e
- Differs: later, by agents: "project setting over the default. Each one counts as it is on disk at"; person: "project setting over the default, each as it is on disk at"
- Cause: agents change settings
- Reason: Code read (se/internal/settings/walls.go, cfg.go, module.yaml): an agent changes a chat or project setting by itself; only 14 settings need the person to be made weaker, and a weaker value of those written by hand waits. The person's text says that only the person changes a project setting (F11.d, F64.a) and that a value on disk holds at the next read (F11.e). Follows the word of 28 December. In this branch Git has only an agent's note of it (4d758f9bf). The quote stands in prelim/warn-not-wall/change-request.md on origin/provisional/warn-not-wall-text (a6557c85e, 7d773ccc0), as the integrator passed it on.

## 37. C: ch6/i2/packages.md:359 (ST1.2)

- Requirement: F11.a, F11.f, F11.g
- Differs: later, by agents: "command, cfg get and cfg set, changes a setting at once for this chat (a session override). The person types it in the chat, or an agent the person asked does. A project setting is changed on"; person: "command, cfg get and cfg set, typed in the chat by the person or by an agent the person asked, changes a setting at once for this chat (a session override). A project setting is changed on"
- Cause: agents change settings
- Reason: Code read (se/internal/settings/walls.go, cfg.go, module.yaml): an agent changes a chat or project setting by itself; only 14 settings need the person to be made weaker, and a weaker value of those written by hand waits. The person's text says that only the person changes a project setting (F11.d, F64.a) and that a value on disk holds at the next read (F11.e). Follows the word of 28 December. In this branch Git has only an agent's note of it (4d758f9bf). The quote stands in prelim/warn-not-wall/change-request.md on origin/provisional/warn-not-wall-text (a6557c85e, 7d773ccc0), as the integrator passed it on.

## 38. A: ch6/i2/packages.md:385 (PS2.3)

- Requirement: F44.b
- Differs: later, by agents: "each template and step it uses. It checks the item against those until the work ends,"; person: "each template and step it uses, and checks it against those until the work ends,"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The main code behind the line was read in part.

## 39. A: ch6/i2/packages.md:386 (PS2.4)

- Requirement: F44.c
- Differs: later, by agents: "work package's design input and output are in its issue body (IF6.b). Every lasting item is one file in the repository. SE"; person: "work package's design input and output in its issue body (IF6.b), every lasting item as one file in the repository. SE"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 40. B: ch6/i2/packages.md:396 (PS3.1)

- Requirement: Q3.a
- Differs: later, by agents: "Machine: nothing outside SE's own installation, its own state, cache and temporary folders, and the project's repository."; person: "Machine: nothing outside SE's own installation and the project's repository."
- Cause: files outside the project
- Reason: Read (se/internal/guard/place.go, checks/module.yaml rule files.outside, io/statedir): SE keeps its log, notes and index in a folder of the user, and lets an agent write into the temp folder, the folders of its harness, folders opened for the session, and other repositories. The person's text: nothing outside SE's installation and the project's repository (Q3.a). The sentence for SE's own folders came with 1d87bca82, 23 December; no sentence names the agent's folders.

## 41. B: ch6/i2/packages.md:398 (PS3.3)

- Requirement: F26.a, F26.d
- Differs: later, by agents: "in the project with SE installed. The guard also runs on a push or a merge"; person: "in the project with SE installed, also on a push or a merge"
- Cause: an error stops the own branch too
- Reason: Code read (se/internal/land/dev.go, work.go): an open error also stops a push of the own work branch, and the checks look at the merge with main. The person's text names the dev branch only (F26). Since 14245fe69, 28 December, provisional decision OP1 of an agent.

## 42. B: ch6/i2/packages.md:399 (PS3.4)

- Requirement: F8.b
- Differs: later, by agents: "name, or refuses before it runs. The project settings set for that step which of the two SE does."; person: "name, or refuses before it runs, as the project settings set for that step."
- Cause: a raw push of an agent passes
- Reason: Read (se/internal/process/module.yaml, rule git.push-dev): the raw git push of an agent passes for a work branch and is refused for the main branch only; where se-flow manages, another rule judges it. The person's text refuses each raw git push of an agent (F26.e, on the same line of the plan). Since 9dd39d119, 22 December. F8.b itself differs in punctuation only.

## 43. C: ch6/i2/packages.md:400 (PS3.5)

- Requirement: F64.a, F64.b, F64.c, F64.d
- Differs: later, by agents: "overriding a guard (F51), backlogging (F53) and blessing (F56). Two more reserved acts are the gate verdict (F61) and confirming"; person: "overriding a guard (F51), backlogging (F53), blessing (F56), the gate verdict (F61) and confirming"
- Cause: agents change settings
- Reason: Code read (se/internal/settings/walls.go, cfg.go, module.yaml): an agent changes a chat or project setting by itself; only 14 settings need the person to be made weaker, and a weaker value of those written by hand waits. The person's text says that only the person changes a project setting (F11.d, F64.a) and that a value on disk holds at the next read (F11.e). Follows the word of 28 December. In this branch Git has only an agent's note of it (4d758f9bf). The quote stands in prelim/warn-not-wall/change-request.md on origin/provisional/warn-not-wall-text (a6557c85e, 7d773ccc0), as the integrator passed it on.

## 44. A: ch6/i2/packages.md:408 (PS4.1)

- Requirement: IF9
- Differs: later, by agents: "foreign project only its house rules. These are its agent files, its contribution guides,"; person: "foreign project only its house rules: its agent files, its contribution guides,"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 45. B: ch6/i2/packages.md:420 (PS5.4)

- Requirement: F37.e
- Differs: later, by agents: "no requirement, interface, budget or decision. Give the gate a full review when the change overturns that gate's decision."; person: "no requirement, interface, budget or decision; a full review when it overturns that gate's decision."
- Cause: the whole chapter is read more often
- Reason: Code and test read (se/internal/state/review.go sizeOf, Base): SE asks for a review of the whole chapter as soon as any decision of the chapter changed, after a failed review, and when a squash hides the reviewed text. The person's text asks for a full review when the change overturns that gate's decision, else for a review of the change (F37.e). Since c92611d95, 24 December. No requirement text asks for it, only the code and its commit.

## 46. A: ch6/i2/packages.md:421 (PS5.5)

- Requirement: F61.h, F61.i
- Differs: later, by agents: "every output its step model names. The review also checks that each finder, check or round"; person: "every output its step model names, and that each finder, check or round"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The main code behind the line was read in part.

## 47. A: ch6/i2/packages.md:437 (PS7)

- Requirement: F8.c, F8.h
- Differs: later, by agents: "the point, in simple technical English. It ends each answer by saying whether"; person: "the point, in simple technical English, and ends each answer by saying whether"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Only the plan line was read, not the code behind it.

## 48. A: ch6/i2/packages.md:447 (CK1.3)

- Requirement: F10.a
- Differs: later, by agents: "reaches the agent within 1 minute. Each finding comes with its severity (info, warning, error, or critical). Critical is the severity when SE's own machinery is not in force. The finding also comes with the action it belongs to, and"; person: "reaches the agent within 1 minute, with its severity (info, warning, error, or critical when SE's own machinery is not in force), the action it belongs to, and"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Only the plan line was read, not the code behind it.

## 49. B: ch6/i2/packages.md:448 (CK1.4)

- Requirement: F10.b, F10.c
- Differs: later, by agents: "installed SE differs from its lockfile. The same holds when SE's guard of the agent's shell calls or its Git hooks are not registered or do not answer. It also holds when a module's block list is missing"; person: "installed SE differs from its lockfile, its guard of the agent's shell calls or its Git hooks are not registered or do not answer, or a module's block list is missing"
- Cause: SE checks itself at the start only
- Reason: Code read (se/internal/state/config.go machinery, install.Verify): SE compares the installed files and hooks with the lockfile at the start of a session only; install.Verify has this one caller. The person's text asks for it also before each push, merge and release, within 1 second (F10.b). No sentence of an agent asks to leave that out; since when is not established.

## 50. A: ch6/i2/packages.md:492 (CK4.1)

- Requirement: F32.b, F32.d, F32.g
- Differs: later, by agents: "tool where a tool can decide. SE shall also check them by one review agent that reads all prose outputs together. The review agent does this at the end of the implementation step. SE shall report each break at the severity set for that rule (default: warning). These are the rules: b. Once: each fact is written"; person: "tool where a tool can decide, and by one review agent that reads all prose outputs together at the end of the implementation step, and report each break at the severity set for that rule (default: warning): b. Once: each fact is written"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Only the plan line was read, not the code behind it.

## 51. A: ch6/i2/packages.md:493 (CK4.2)

- Requirement: F32.a, F32.c, F32.e, F32.f
- Differs: later, by agents: "tool where a tool can decide. SE shall also check them by one review agent that reads all prose outputs together. The review agent does this at the end of the implementation step. SE shall report each break at the severity set for that rule (default: warning). These are the rules: a. Bottom line up front: the"; person: "tool where a tool can decide, and by one review agent that reads all prose outputs together at the end of the implementation step, and report each break at the severity set for that rule (default: warning): a. Bottom line up front: the"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The main code behind the line was read in part.

## 52. A: ch6/i2/packages.md:502 (CK5.2)

- Requirement: C6
- Differs: later, by agents: "model and reads no wall clock. This holds also for documents, CAD and other outputs. A test that cannot meet this shall be marked suite-only. Examples of such a test are an end-to-end test, a timed test or a judged test (a model judges the result). A suite-only test runs in the release suite (F15)."; person: "model and reads no wall clock, also for documents, CAD and other outputs. A test that cannot meet this, such as an end-to-end test, a timed test or a judged test (a model judges the result), shall be marked suite-only; it runs in the release suite (F15)."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The main code behind the line was read in part.

## 53. A: ch6/i2/packages.md:503 (CK5.3)

- Requirement: Q9.a
- Differs: later, by agents: "and the defaults, not chat settings. SE shall then also list in the release every project"; person: "and the defaults, not chat settings, and list in the release every project"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The main code behind the line was read in part.

## 54. A: ch6/i2/packages.md:506 (CK5.6)

- Requirement: F15.f
- Differs: later, by agents: "the places the project settings name. The pages of the development version go beside them."; person: "the places the project settings name, with the pages of the development version beside them."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The plan line asks for what the text asks; the file it names is not in SE, so this is not built, or not found.

## 55. C: ch6/i2/packages.md:525 (AB1.3)

- Requirement: F1.b
- Differs: later, by agents: "b. Identify: when a session starts, the status bar shows that SE is there and links the help. Where no status bar shows, the agent says it once."; person: "b. Identify: when a session starts, SE identifies itself as an SE agent and names where its documentation is."
- Cause: the status bar as the sign of SE
- Reason: Code read (se/internal/agent/start/identify.go): where the status bar shows, SE says nothing at the start; else the first message names SE, its help and its documentation. The person's text: SE identifies itself as an SE agent and names its documentation (F1.b). Follows the word of 22 December, quoted in 21603c309: that's the indication that SE is there.

## 56. A: ch6/i2/packages.md:534 (AB2.1)

- Requirement: C1.e
- Differs: later, by agents: "reviewers and researchers SE starts. Each runs at its default rung of autonomy"; person: "reviewers and researchers SE starts, each at its default rung of autonomy"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The plan line asks for what the text asks; the file it names is not in SE, so this is not built, or not found.

## 57. A: ch6/i2/packages.md:535 (AB2.2)

- Requirement: DEC19
- Differs: later, by agents: "0 against 10 for the choice). Also rejected: R3.14 SE drives the SDK (Version moves -1: Two SDKs (Copilot SDK in preview) become outside tools an update must keep compatible.). Also rejected: R3.15 SE launches the harness (Version moves -1: SE must track each harness's command-line arguments across harness ve [...]"; person: "0 against 10 for the choice); R3.14 SE drives the SDK (Version moves -1: Two SDKs (Copilot SDK in preview) become outside tools an update must keep compatible.); R3.15 SE launches the harness (Version moves -1: SE must track each harness's command-line arguments across harness versions.). Back-check: Zed and  [...]"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The plan line asks for what the text asks; the file it names is not in SE, so this is not built, or not found.

## 58. A: ch6/i2/packages.md:535 (AB2.2)

- Requirement: DEC23
- Differs: later, by agents: "calls, usage) is the one source. There is no proxy, no OTel receiver, no transcript reader. The log module writes a format outside tools can read (OTel). Found in the walk: a combination of 3c with 3e, recorded for 5.3. Sessions the platform starts (the one the person talks to in the cloud) have no ACP stream [...]"; person: "calls, usage) is the one source; no proxy, no OTel receiver, no transcript reader. The log module writes a format outside tools can read (OTel). Found in the walk: a combination of 3c with 3e, recorded for 5.3. Sessions the platform starts (the one the person talks to in the cloud) have no ACP stream; their h [...]"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The plan line asks for what the text asks; the file it names is not in SE, so this is not built, or not found.

## 59. A: ch6/i2/packages.md:545 (AB3.1)

- Requirement: C1.a
- Differs: later, by agents: "reviewers and researchers SE starts. Each runs at its default rung of autonomy"; person: "reviewers and researchers SE starts, each at its default rung of autonomy"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The plan line asks for what the text asks; the file it names is not in SE, so this is not built, or not found.

## 60. A: ch6/i2/packages.md:557 (AB4.3)

- Requirement: F4.c
- Differs: later, by agents: "the state and the last handover. It reports what is done and where"; person: "the state and the last handover, and reports what is done and where"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The main code behind the line was read in part.

## 61. A: ch6/i2/packages.md:565 (AB5)

- Requirement: IF4.a
- Differs: later, by agents: "a. Chat: the agent's chat. The chat has the status bar (spike SP6; until it holds, a start report) and the next step. The chat also has refusals with cause and remedy (Q5),"; person: "a. Chat: the agent's chat: the status bar (spike SP6; until it holds, a start report), the next step, refusals with cause and remedy (Q5),"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The main code behind the line was read in part.

## 62. B: ch6/i2/packages.md:573 (AB6)

- Requirement: DEC22
- Differs: later, by agents: "where C3 is a plain command.). Also rejected: C3 Terminal command (scored 0 against 9 for the choice). Also rejected: C7 Harness ask (Two fronts -1: The yes needs the person at that agent's chat. So a background worker waits while the person designs elsewhere; Copilot's cloud agent treats ask as deny (Copilot [...]"; person: "where C3 is a plain command.); C3 Terminal command (scored 0 against 9 for the choice); C7 Harness ask (Two fronts -1: The yes needs the person at that agent's chat, so a background worker waits while the person designs elsewhere; Copilot's cloud agent treats ask as deny (Copilot CLI hooks reference, row 7 C7 [...]"
- Cause: a yes in the chat
- Reason: Code read (se/internal/app/chatyes.go; the text of settings/words.go): the person passes a gate, or a change of a listed setting, by typing yes and a number in the chat. The entry of the person says that a chat message never counts as a person (DEC22), and Q20 names a page or the shell. Since a245347be, 28 December; proposed in cdcb6fb24, 28 December. No word of the person for this door is on record.

## 63. A: ch6/i2/packages.md:591 (PG2.3)

- Requirement: IF4.c
- Differs: later, by agents: "pages on one base page template. They have one style everywhere, each template rendered as a view and a form, usable offline, saved with its data. The pages: cockpit, work item page, template form, retro report, benchmark ask, release confirmation, documentation. The cockpit holds the plan and its bless, back [...]"; person: "pages on one base page template: one style everywhere, each template rendered as a view and a form, usable offline, saved with its data. The pages: cockpit (the plan and its bless, backlogging, the progress map, the queue, the process view with the gates and their bless, the trace, the settings (F11)), work i [...]"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The plan line asks for what the text asks; the file it names is not in SE, so this is not built, or not found.

## 64. A: ch6/i2/packages.md:600 (PG3.2)

- Requirement: F59.b
- Differs: later, by agents: "file with the comments in it. The colleague then sends it back."; person: "file with the comments in it, and sends it back."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Only the plan line was read, not the code behind it.

## 65. A: ch6/i2/packages.md:601 (PG3.3)

- Requirement: F59.c, F59.d
- Differs: later, by agents: "the returned copies, several at once. It puts each comment at its place"; person: "the returned copies, several at once, and puts each comment at its place"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 66. C: ch6/i2/packages.md:617 (PG5)

- Requirement: IF4.c, IF4.e
- Differs: later, by agents: "pages on one base page template. They have one style everywhere, each template rendered as a view and a form, usable offline, saved with its data. The pages: cockpit, work item page, template form, retro report, benchmark ask, release confirmation, documentation. The cockpit holds the plan and its bless, back [...]"; person: "pages on one base page template: one style everywhere, each template rendered as a view and a form, usable offline, saved with its data. The pages: cockpit (the plan and its bless, backlogging, the progress map, the queue, the process view with the gates and their bless, the trace, the settings (F11)), work i [...]"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 67. C: ch6/i2/packages.md:625 (WQ6)

- Requirement: F56.a
- Differs: later, by agents: "that wait for the person. The list has the items of most value first (the"; person: "that wait for the person, the items of most value first (the"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 68. C: ch6/i2/packages.md:649 (PG8)

- Requirement: F7.b
- Differs: later, by agents: "step it reads from is green. A step is unknown when its inputs are unchanged but a step it reads from is not green. A step is out of date when its inputs"; person: "step it reads from is green; unknown when its inputs are unchanged but a step it reads from is not green; out of date when its inputs"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 69. C: ch6/i2/packages.md:665 (PG10)

- Requirement: F11.a, F11.f
- Differs: later, by agents: "command, cfg get and cfg set, changes a setting at once for this chat (a session override). The person types it in the chat, or an agent the person asked does. A project setting is changed on"; person: "command, cfg get and cfg set, typed in the chat by the person or by an agent the person asked, changes a setting at once for this chat (a session override). A project setting is changed on"
- Cause: agents change settings
- Reason: Code read (se/internal/settings/walls.go, cfg.go, module.yaml): an agent changes a chat or project setting by itself; only 14 settings need the person to be made weaker, and a weaker value of those written by hand waits. The person's text says that only the person changes a project setting (F11.d, F64.a) and that a value on disk holds at the next read (F11.e). Follows the word of 28 December. In this branch Git has only an agent's note of it (4d758f9bf). The quote stands in prelim/warn-not-wall/change-request.md on origin/provisional/warn-not-wall-text (a6557c85e, 7d773ccc0), as the integrator passed it on.

## 70. C: ch6/i2/packages.md:673 (PG11)

- Requirement: F57.i
- Differs: later, by agents: "no decision, goal or test changes. Then the bless stands, and the version"; person: "no decision, goal or test changes; the bless stands, and the version"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 71. A: ch6/i2/packages.md:681 (PG12)

- Requirement: F22.b, F22.e
- Differs: later, by agents: "shall run a retro: b. Report: the retro makes a retro report page from the logs, notes, field reports and findings since the last retro. There it reports where the time went, which steps repeated, which release failures the impact check missed, and which guards were overridden (F51.d). e. Build: when a person [...]"; person: "shall run a retro: b. Report: as a retro report page, from the logs, notes, field reports and findings since the last retro, the retro reports where the time went, which steps repeated, which release failures the impact check missed, and which guards were overridden (F51.d). e. Build: when a person blesses a  [...]"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 72. A: ch6/i2/packages.md:705 (PG15)

- Requirement: IF4.c
- Differs: later, by agents: "pages on one base page template. They have one style everywhere, each template rendered as a view and a form, usable offline, saved with its data. The pages: cockpit, work item page, template form, retro report, benchmark ask, release confirmation, documentation. The cockpit holds the plan and its bless, back [...]"; person: "pages on one base page template: one style everywhere, each template rendered as a view and a form, usable offline, saved with its data. The pages: cockpit (the plan and its bless, backlogging, the progress map, the queue, the process view with the gates and their bless, the trace, the settings (F11)), work i [...]"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The plan line asks for what the text asks; the file it names is not in SE, so this is not built, or not found.

## 73. B: ch6/i2/packages.md:713 (WQ1.1)

- Requirement: F4.f
- Differs: later, by agents: "cache it in memory. It never derives the state from a stored copy. The one copy on disk is the feed of the status bar: the counts and the step in work, outside of what Git tracks. For results and \"done\", the repository"; person: "cache it in memory; it never stores the state on disk. For results and \"done\", the repository"
- Cause: the state on disk
- Reason: Code read (se/internal/agent/statusbar/statusbar.go, work/state): SE derives the state from Git, and it writes the counts and the step in work to .se/status.json for the status bar; the item index lies on disk too, as the entry DEC29 asks. The person's text: SE never stores the state on disk (F4.f). The sentence that allows the file came with 1d87bca82, 23 December.

## 74. A: ch6/i2/packages.md:713 (WQ1.1)

- Requirement: F7.b
- Differs: later, by agents: "step it reads from is green. A step is unknown when its inputs are unchanged but a step it reads from is not green. A step is out of date when its inputs"; person: "step it reads from is green; unknown when its inputs are unchanged but a step it reads from is not green; out of date when its inputs"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 75. C: ch6/i2/packages.md:715 (WQ1.3)

- Requirement: F7.c, F7.d
- Differs: later, by agents: "the flow's interface. Without a flow, SE reads them from the steps alone."; person: "the flow's interface; without a flow, from the steps alone."
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 76. C: ch6/i2/packages.md:725 (WQ2.1)

- Requirement: IF6.b
- Differs: later, by agents: "hold the plan and its progress. There is one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body. Their shape there is one that agents read and the cockpit renders"; person: "hold the plan and its progress: one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body in a shape agents read and the cockpit renders"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 77. C: ch6/i2/packages.md:726 (WQ2.2)

- Requirement: IF6.b
- Differs: later, by agents: "hold the plan and its progress. There is one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body. Their shape there is one that agents read and the cockpit renders"; person: "hold the plan and its progress: one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body in a shape agents read and the cockpit renders"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 78. C: ch6/i2/packages.md:727 (WQ2.3)

- Requirement: IF6.b
- Differs: later, by agents: "hold the plan and its progress. There is one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body. Their shape there is one that agents read and the cockpit renders"; person: "hold the plan and its progress: one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body in a shape agents read and the cockpit renders"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 79. C: ch6/i2/packages.md:735 (WQ3.1)

- Requirement: C1.a
- Differs: later, by agents: "reviewers and researchers SE starts. Each runs at its default rung of autonomy"; person: "reviewers and researchers SE starts, each at its default rung of autonomy"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 80. C: ch6/i2/packages.md:736 (WQ3.2)

- Requirement: C1.d
- Differs: later, by agents: "reviewers and researchers SE starts. Each runs at its default rung of autonomy"; person: "reviewers and researchers SE starts, each at its default rung of autonomy"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 81. C: ch6/i2/packages.md:738 (WQ3.4)

- Requirement: C1.d
- Differs: later, by agents: "reviewers and researchers SE starts. Each runs at its default rung of autonomy"; person: "reviewers and researchers SE starts, each at its default rung of autonomy"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 82. C: ch6/i2/packages.md:739 (WQ3.5)

- Requirement: F57.d
- Differs: later, by agents: "owns a package at a time. The taker is a cloud worker, a local session,"; person: "owns a package at a time: a cloud worker, a local session,"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 83. B: ch6/i2/packages.md:748 (WQ4.2)

- Requirement: C1.b
- Differs: later, by agents: "reviewers and researchers SE starts. Each runs at its default rung of autonomy (F64). Dispatching and merging are mechanical: b. Merge: when a worker thinks its package is done, it opens a pull request into the dev branch. The pull request names the package's issue without a"; person: "reviewers and researchers SE starts, each at its default rung of autonomy (F64); dispatching and merging are mechanical: b. Merge: when a worker thinks its package is done, it opens a pull request into the dev branch that names the package's issue without a"
- Cause: the merge goes through GitHub
- Reason: Read: flow.yaml, .github/workflows/flow-merge.yml and check.yml, se/internal/land/dev.go. In this project the work goes into the main branch by a job on GitHub, which waits for a green check that runs no test. flow.yaml says that nothing tests the join when main moved on, before a release. An integrator agent starts it. The person's text: the worker's own SE program merges, tests the merged result and pushes that commit; no CI and no integrator (C1.b, C13, DEC11, DEC15, DEC26). Job since bd236d0c4 and be6517f8f, 22 December; the check without tests since 253f7fed8, 27 December, which says that the person decided on no CI that day (an agent's note).

## 84. B: ch6/i2/packages.md:748 (WQ4.2)

- Requirement: C13
- Differs: later, by agents: "cloud and in local sessions, SE itself runs every check that gates a push to the dev branch or the release branch. SE runs each such check before the push. CI is a"; person: "cloud and in local sessions, SE runs every check that gates a push to the dev branch or the release branch itself, before the push. CI is a"
- Cause: the merge goes through GitHub
- Reason: Read: flow.yaml, .github/workflows/flow-merge.yml and check.yml, se/internal/land/dev.go. In this project the work goes into the main branch by a job on GitHub, which waits for a green check that runs no test. flow.yaml says that nothing tests the join when main moved on, before a release. An integrator agent starts it. The person's text: the worker's own SE program merges, tests the merged result and pushes that commit; no CI and no integrator (C1.b, C13, DEC11, DEC15, DEC26). Job since bd236d0c4 and be6517f8f, 22 December; the check without tests since 253f7fed8, 27 December, which says that the person decided on no CI that day (an agent's note).

## 85. B: ch6/i2/packages.md:748 (WQ4.2)

- Requirement: DEC26
- Differs: later, by agents: "opens a pull request into main. The pull request names the package's issue without a closing keyword. Its se binary fetches main, merges the package onto it, runs the checks on the merged result and pushes that tested commit to main. Git refuses the push when main has moved, and GitHub then marks the pull req [...]"; person: "opens a pull request into main that names the package's issue without a closing keyword. Its se binary fetches main, merges the package onto it, runs the checks on the merged result and pushes that tested commit to main. Git refuses the push when main has moved, and GitHub then marks the pull request merged.  [...]"
- Cause: the merge goes through GitHub
- Reason: Read: flow.yaml, .github/workflows/flow-merge.yml and check.yml, se/internal/land/dev.go. In this project the work goes into the main branch by a job on GitHub, which waits for a green check that runs no test. flow.yaml says that nothing tests the join when main moved on, before a release. An integrator agent starts it. The person's text: the worker's own SE program merges, tests the merged result and pushes that commit; no CI and no integrator (C1.b, C13, DEC11, DEC15, DEC26). Job since bd236d0c4 and be6517f8f, 22 December; the check without tests since 253f7fed8, 27 December, which says that the person decided on no CI that day (an agent's note).

## 86. B: ch6/i2/packages.md:749 (WQ4.3)

- Requirement: C1.b
- Differs: later, by agents: "reviewers and researchers SE starts. Each runs at its default rung of autonomy (F64). Dispatching and merging are mechanical: b. Merge: when a worker thinks its package is done, it opens a pull request into the dev branch. The pull request names the package's issue without a"; person: "reviewers and researchers SE starts, each at its default rung of autonomy (F64); dispatching and merging are mechanical: b. Merge: when a worker thinks its package is done, it opens a pull request into the dev branch that names the package's issue without a"
- Cause: the merge goes through GitHub
- Reason: Read: flow.yaml, .github/workflows/flow-merge.yml and check.yml, se/internal/land/dev.go. In this project the work goes into the main branch by a job on GitHub, which waits for a green check that runs no test. flow.yaml says that nothing tests the join when main moved on, before a release. An integrator agent starts it. The person's text: the worker's own SE program merges, tests the merged result and pushes that commit; no CI and no integrator (C1.b, C13, DEC11, DEC15, DEC26). Job since bd236d0c4 and be6517f8f, 22 December; the check without tests since 253f7fed8, 27 December, which says that the person decided on no CI that day (an agent's note).

## 87. C: ch6/i2/packages.md:757 (WQ5.1)

- Requirement: F56.a
- Differs: later, by agents: "that wait for the person. The list has the items of most value first (the"; person: "that wait for the person, the items of most value first (the"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 88. C: ch6/i2/packages.md:757 (WQ5.1)

- Requirement: DEC21
- Differs: later, by agents: "0 against 6 for the choice). Tripwire: A blessed package changes behaviour although its output hash is unchanged (a dependency outside the hashed output). Fallback: Exact tree, fast-forward (runner-up of 9b)."; person: "0 against 6 for the choice)."
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 89. C: ch6/i2/packages.md:763 (WQ5.7)

- Requirement: F57.i
- Differs: later, by agents: "no decision, goal or test changes. Then the bless stands, and the version"; person: "no decision, goal or test changes; the bless stands, and the version"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 90. A: ch6/i2/packages.md:773 (WQ7.2)

- Requirement: F57.f
- Differs: later, by agents: "the whole build against the architecture. SE names each departure."; person: "the whole build against the architecture and names each departure."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The plan line asks for what the text asks; the file it names is not in SE, so this is not built, or not found.

## 91. A: ch6/i2/packages.md:777 (WQ7.6)

- Requirement: F10.a
- Differs: later, by agents: "reaches the agent within 1 minute. Each finding comes with its severity (info, warning, error, or critical). Critical is the severity when SE's own machinery is not in force. The finding also comes with the action it belongs to, and"; person: "reaches the agent within 1 minute, with its severity (info, warning, error, or critical when SE's own machinery is not in force), the action it belongs to, and"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Only the plan line was read, not the code behind it.

## 92. A: ch6/i2/packages.md:778 (WQ7.7)

- Requirement: C1.c, C1.f
- Differs: later, by agents: "reviewers and researchers SE starts. Each runs at its default rung of autonomy"; person: "reviewers and researchers SE starts, each at its default rung of autonomy"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The plan line asks for what the text asks; the file it names is not in SE, so this is not built, or not found.

## 93. A: ch6/i2/packages.md:787 (LN1.2)

- Requirement: F54.b
- Differs: later, by agents: "stay private and out of Git. They are in one private notes artifact per"; person: "stay private and out of Git: in one private notes artifact per"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 94. A: ch6/i2/packages.md:787 (LN1.2)

- Requirement: DEC20
- Differs: later, by agents: "asked once more per closed session.). Also rejected: R6 gitleaks (Version moves -1: RUNME installs an outside binary and its rule set. Every update must keep them in step (row 10 R6).). Back-check: Secret scanners (gitleaks) learned that patterns miss what they do not know; they add allow lists and entropy ch [...]"; person: "asked once more per closed session.); R6 gitleaks (Version moves -1: An outside binary and its rule set that RUNME installs and every update must keep in step (row 10 R6).). Back-check: Secret scanners (gitleaks) learned that patterns miss what they do not know; they add allow lists and entropy checks."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 95. B: ch6/i2/packages.md:788 (LN1.3)

- Requirement: F54.c
- Differs: later, by agents: "gives it a disposition (F61.g). A collector is a worker's field report when its work is done, a gate, or a retro. A retro collects the notes of the local sessions on its machine. Duplicates merge. Two gaps are accepted, only for notes in local files. One gap is a worker that stops before its field report. The [...]"; person: "gives it a disposition (F61.g): a worker's field report when its work is done, a gate, or a retro, which collects the notes of the local sessions on its machine. Duplicates merge. Accepted gaps, only for notes in local files: a worker that stops before its field report; a session on a machine where"
- Cause: notes left for the retro
- Reason: Read (se/internal/learn/notes/report.go, gate-prep.md): an agent can leave a note open for the next retro, and a note on a form goes there with no question. The person's text: a gate gives each note one of four answers, and the retro is none of them (F54.c, F61.g). Since ede552455, 28 December; proposed in cdcb6fb24.

## 96. B: ch6/i2/packages.md:789 (LN1.4)

- Requirement: F54.c
- Differs: later, by agents: "gives it a disposition (F61.g). A collector is a worker's field report when its work is done, a gate, or a retro. A retro collects the notes of the local sessions on its machine. Duplicates merge. Two gaps are accepted, only for notes in local files. One gap is a worker that stops before its field report. The [...]"; person: "gives it a disposition (F61.g): a worker's field report when its work is done, a gate, or a retro, which collects the notes of the local sessions on its machine. Duplicates merge. Accepted gaps, only for notes in local files: a worker that stops before its field report; a session on a machine where"
- Cause: notes left for the retro
- Reason: Read (se/internal/learn/notes/report.go, gate-prep.md): an agent can leave a note open for the next retro, and a note on a form goes there with no question. The person's text: a gate gives each note one of four answers, and the retro is none of them (F54.c, F61.g). Since ede552455, 28 December; proposed in cdcb6fb24.

## 97. A: ch6/i2/packages.md:798 (LN2.1)

- Requirement: F22.a
- Differs: later, by agents: "log the time of each step and the commands it ran. SE also extracts the tokens of each step where"; person: "log the time of each step, the commands it ran, and the tokens of each step where"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 98. A: ch6/i2/packages.md:799 (LN2.2)

- Requirement: F22.b, F22.c, F22.h
- Differs: later, by agents: "shall run a retro: b. Report: the retro makes a retro report page from the logs, notes, field reports and findings since the last retro. There it reports where the time went, which"; person: "shall run a retro: b. Report: as a retro report page, from the logs, notes, field reports and findings since the last retro, the retro reports where the time went, which"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 99. A: ch6/i2/packages.md:800 (LN2.3)

- Requirement: F22.d
- Differs: later, by agents: "shall run a retro: d. Propose: it proposes a tool or a change to the guidance. It does so for each of the 3 costliest steps by time, and for each step repeated 3 times or more. For each correction noted in a"; person: "shall run a retro: d. Propose: for each of the 3 costliest steps by time, and for each step repeated 3 times or more, it proposes a tool or a change to the guidance. For each correction noted in a"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 100. A: ch6/i2/packages.md:801 (LN2.4)

- Requirement: F22.e
- Differs: later, by agents: "in the chat, SE builds it. From then on, SE runs that step through the tool."; person: "in the chat, SE builds it and runs that step through it from then on."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The plan line asks for what the text asks; the file it names is not in SE, so this is not built, or not found.

## 101. A: ch6/i2/packages.md:812 (IN1.1)

- Requirement: F1.a
- Differs: later, by agents: "RUNME script installs every missing dependency. It also starts a session with the person's"; person: "RUNME script installs every missing dependency and starts a session with the person's"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The main code behind the line was read in part.

## 102. A: ch6/i2/packages.md:814 (IN1.3)

- Requirement: F1.c
- Differs: later, by agents: "RUNME skips installed dependencies without output and installs missing ones. It upgrades older ones after the person"; person: "RUNME skips installed dependencies without output, installs missing ones, and upgrades older ones after the person"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Only the plan line was read, not the code behind it.

## 103. A: ch6/i2/packages.md:862 (EX1.1)

- Requirement: F8.g
- Differs: later, by agents: "a setting, help names the command. It shows how to call it."; person: "a setting, help names the command and shows how to call it."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 104. A: ch6/i2/packages.md:863 (EX1.2)

- Requirement: F8.g
- Differs: later, by agents: "a setting, help names the command. It shows how to call it."; person: "a setting, help names the command and shows how to call it."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Of the code behind the line only the head comments were read.

## 105. A: ch6/i2/packages.yaml:30 (ch6/i2/packages.yaml)

- Requirement: C6
- Differs: later, by agents: "model and reads no wall clock. This holds also for documents, CAD and other outputs. A test that cannot meet this shall be marked suite-only. Examples of such a test are an end-to-end test, a timed test or a judged test (a model judges the result). A suite-only test runs in the release suite (F15)."; person: "model and reads no wall clock, also for documents, CAD and other outputs. A test that cannot meet this, such as an end-to-end test, a timed test or a judged test (a model judges the result), shall be marked suite-only; it runs in the release suite (F15)."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The line lists what every package keeps; the sentence is unchanged in meaning.

## 106. A: ch6/i2/packages.yaml:30 (ch6/i2/packages.yaml)

- Requirement: Q17
- Differs: later, by agents: "each request name on the hub. The hub lists which module answers"; person: "each request name on the hub, and the hub lists which module answers"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The line lists what every package keeps; the sentence is unchanged in meaning.

## 107. A: ch7/i2/packages/BM1.1.md:9 (BM1.1)

- Requirement: Q1
- Differs: later, by agents: "agent, at a lower total effort. Effort means the tokens, and the person's answers,"; person: "agent, at a lower total effort: the tokens, and the person's answers,"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 108. A: ch7/i2/packages/BM1.2.md:15 (BM1.2)

- Requirement: IF7.a, IF7.b
- Differs: later, by agents: "one record in the benchmark history. The record has SE's version, the model, the harness"; person: "one record in the benchmark history, with SE's version, the model, the harness"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 109. A: ch7/i2/packages/BM1.2.md:15 (BM1.2)

- Requirement: DEC19
- Differs: later, by agents: "0 against 10 for the choice). Also rejected: R3.14 SE drives the SDK (Version moves -1: Two SDKs (Copilot SDK in preview) become outside tools an update must keep compatible.). Also rejected: R3.15 SE launches the harness (Version moves -1: SE must track each harness's command-line arguments across harness ve [...]"; person: "0 against 10 for the choice); R3.14 SE drives the SDK (Version moves -1: Two SDKs (Copilot SDK in preview) become outside tools an update must keep compatible.); R3.15 SE launches the harness (Version moves -1: SE must track each harness's command-line arguments across harness versions.). Back-check: Zed and  [...]"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 110. A: ch7/i2/packages/CK3.4.md:11 (CK3.4)

- Requirement: F10.a
- Differs: later, by agents: "reaches the agent within 1 minute. Each finding comes with its severity (info, warning, error, or critical). Critical is the severity when SE's own machinery is not in force. The finding also comes with the action it belongs to, and"; person: "reaches the agent within 1 minute, with its severity (info, warning, error, or critical when SE's own machinery is not in force), the action it belongs to, and"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 111. B: ch7/i2/packages/CK5.1.md:15 (CK5.1)

- Requirement: F15.a
- Differs: later, by agents: "branch on the local machine. The release branch is the branch release, or the branch the"; person: "branch on the local machine: the branch release, or the branch the"
- Cause: the release does not run in the background
- Reason: Code read (se/internal/app/release.go, app.go line 92, land/release.go, tree.go): se release runs in front of the person in their own folder: it refuses uncommitted changes, checks out the release tree there and puts it back at the end. The background merge that this page describes is built as release-run, and nothing starts it. The person's text: in the background while work goes on (F15). No sentence of an agent asks for this; since when is not established.

## 112. C: ch7/i2/packages/CP1.md:10 (CP1)

- Requirement: IF6.b
- Differs: later, by agents: "hold the plan and its progress. There is one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body. Their shape there is one that agents read and the cockpit renders"; person: "hold the plan and its progress: one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body in a shape agents read and the cockpit renders"
- Cause: the flow tool does it
- Reason: SE does not do this itself: the named code is not in SE, and the job is one of the flow tool se-flow (the cards, the queue, the cockpit, who takes a card). SE reads one small file with the count of what waits (se/internal/work/queue.go, 8529a2021, 22 December). The person's text names SE as the one that does it. Follows a word of 21 December, that SE switches to se-flow and drops what se-flow replaces: d29a748cd and pages.yml name the person, with no quote. Not checked: whether se-flow does each part as the text says.

## 113. C: ch7/i2/packages/ST1.8.md:11 (ST1.8)

- Requirement: F11.e
- Differs: later, by agents: "project setting over the default. Each one counts as it is on disk at"; person: "project setting over the default, each as it is on disk at"
- Cause: agents change settings
- Reason: Code read (se/internal/settings/walls.go, cfg.go, module.yaml): an agent changes a chat or project setting by itself; only 14 settings need the person to be made weaker, and a weaker value of those written by hand waits. The person's text says that only the person changes a project setting (F11.d, F64.a) and that a value on disk holds at the next read (F11.e). Follows the word of 28 December. In this branch Git has only an agent's note of it (4d758f9bf). The quote stands in prelim/warn-not-wall/change-request.md on origin/provisional/warn-not-wall-text (a6557c85e, 7d773ccc0), as the integrator passed it on.

## 114. D: ch7/i2/packages/WE1.2.md:10 (WE1.2)

- Requirement: F57.d
- Differs: later, by agents: "owns a package at a time. The taker is a cloud worker, a local session,"; person: "owns a package at a time: a cloud worker, a local session,"
- Cause: pages about code that is gone
- Reason: Opened its first 70 lines: the page describes a check of a worker's folder. Its code was taken out with the worktree code (540ef0079, 22 December). F57.d speaks of who takes a package, not of this check.

## 115. D: ch7/i2/packages/WQ5.2.md:11 (WQ5.2)

- Requirement: F10.a
- Differs: later, by agents: "reaches the agent within 1 minute. Each finding comes with its severity (info, warning, error, or critical). Critical is the severity when SE's own machinery is not in force. The finding also comes with the action it belongs to, and"; person: "reaches the agent within 1 minute, with its severity (info, warning, error, or critical when SE's own machinery is not in force), the action it belongs to, and"
- Cause: pages about code that is gone
- Reason: Opened its first 70 lines: the page describes two findings of the queue. 8529a2021, 22 December, took both out. F10.a asks for findings in general, so I cannot tell whether these two are missed.

## 116. A: ch7/i2/research/half-design-input.md:8 (RD1)

- Requirement: Q22
- Differs: later, by agents: "the lines its rewrite target names. The lines are counted by the count script (no blank, comment or generated lines). No behaviour shall be lost: every test that passed before"; person: "the lines its rewrite target names, counted by the count script (no blank, comment or generated lines), with no behaviour lost: every test that passed before"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 117. D: prelim/design-input/AB4.md:10 (AB4)

- Requirement: F10.a
- Differs: later, by agents: "reaches the agent within 1 minute. Each finding comes with its severity (info, warning, error, or critical). Critical is the severity when SE's own machinery is not in force. The finding also comes with the action it belongs to, and"; person: "reaches the agent within 1 minute, with its severity (info, warning, error, or critical when SE's own machinery is not in force), the action it belongs to, and"
- Cause: findings within a minute
- Reason: Read: the page brings findings at the next tool call or message of the agent, at most 5 at a time. The person's text says within 1 minute. When the agent runs one long command or waits, that is later; the page calls it the same. I did not time it.

## 118. A: prelim/design-input/AB4.md:10 (AB4)

- Requirement: F4.c
- Differs: later, by agents: "the state and the last handover. It reports what is done and where"; person: "the state and the last handover, and reports what is done and where"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 119. B: prelim/design-input/IN1.md:10 (IN1)

- Requirement: F1
- Differs: later, by agents: "RUNME script installs every missing dependency. It also starts a session with the person's agent. b. Identify: when a session starts, the status bar shows that SE is there and links the help. Where no status bar shows, the agent says it once. c. Later runs: where SE is installed, RUNME skips installed depende [...]"; person: "RUNME script installs every missing dependency and starts a session with the person's agent. b. Identify: when a session starts, SE identifies itself as an SE agent and names where its documentation is. c. Later runs: where SE is installed, RUNME skips installed dependencies without output, installs missing o [...]"
- Cause: the warning at the start
- Reason: Read: this page, prelim/all.md (#2620), the call in state/config.go: on a system that SE was not tested on, the start says no word; the warning is one more in the count of the bar and stands in the list. The person's text: SE warns at start, naming the system (F1.d). Since 3df2ad670, 28 December. The page serves all of F1, so F1.b (see place 55) counts here too.

## 120. A: prelim/design-input/IN1.md:10 (IN1)

- Requirement: IF10
- Differs: later, by agents: "system facts its self-test needs (F1.d). These are the system's name and version, the"; person: "system facts its self-test needs (F1.d): the system's name and version, the"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 121. A: prelim/design-input/IT1.md:10 (IT1)

- Requirement: C11
- Differs: later, by agents: "only where it cannot be derived. Examples of such a value are a decision, a measurement or a"; person: "only where it cannot be derived, such as a decision, a measurement or a"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 122. B: prelim/design-input/IT1.md:10 (IT1)

- Requirement: F4.f
- Differs: later, by agents: "cache it in memory. It never derives the state from a stored copy. The one copy on disk is the feed of the status bar: the counts and the step in work, outside of what Git tracks. For results and \"done\", the repository"; person: "cache it in memory; it never stores the state on disk. For results and \"done\", the repository"
- Cause: the state on disk
- Reason: Code read (se/internal/agent/statusbar/statusbar.go, work/state): SE derives the state from Git, and it writes the counts and the step in work to .se/status.json for the status bar; the item index lies on disk too, as the entry DEC29 asks. The person's text: SE never stores the state on disk (F4.f). The sentence that allows the file came with 1d87bca82, 23 December.

## 123. A: prelim/design-input/IT1.md:10 (IT1)

- Requirement: Q21
- Differs: later, by agents: "file read and every process start. Such software can make both 100 times slower than on the reference machine. b. Queries: SE answers searches, the links to and from an item, and state queries over the whole project. It answers them as a database answers them from"; person: "file read and every process start, which can make both 100 times slower than on the reference machine. b. Queries: SE answers searches, the links to and from an item, and state queries over the whole project, as a database answers them from"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 124. A: prelim/design-input/IT1.md:10 (IT1)

- Requirement: DEC29
- Differs: later, by agents: "consumes a value is informed). So there is no separate state publishing. It gives the database queries of Q21 the way Obsidian does. SE builds its own only because Obsidian has no headless, fast interface. Binds: SE keeps a warm in-memory index of the project files and keeps it on disk across restarts. A watc [...]"; person: "consumes a value is informed), so no separate state publishing. It gives the database queries of Q21 the way Obsidian does; SE builds its own only because Obsidian has no headless, fast interface. Binds: SE keeps a warm in-memory index of the project files and keeps it on disk across restarts. A watcher and a [...]"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 125. A: prelim/design-input/LN1.md:10 (LN1)

- Requirement: F54
- Differs: later, by agents: "stay private and out of Git. They are in one private notes artifact per project where the harness offers artifacts, else in local files outside the repository. A retro deletes each note it collected. c. Close: a note stays open until a collector gives it a disposition (F61.g). A collector is a worker's field  [...]"; person: "stay private and out of Git: in one private notes artifact per project where the harness offers artifacts, else in local files outside the repository. A retro deletes each note it collected. c. Close: a note stays open until a collector gives it a disposition (F61.g): a worker's field report when its work is  [...]"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 126. A: prelim/design-input/LN1.md:10 (LN1)

- Requirement: DEC20
- Differs: later, by agents: "asked once more per closed session.). Also rejected: R6 gitleaks (Version moves -1: RUNME installs an outside binary and its rule set. Every update must keep them in step (row 10 R6).). Back-check: Secret scanners (gitleaks) learned that patterns miss what they do not know; they add allow lists and entropy ch [...]"; person: "asked once more per closed session.); R6 gitleaks (Version moves -1: An outside binary and its rule set that RUNME installs and every update must keep in step (row 10 R6).). Back-check: Secret scanners (gitleaks) learned that patterns miss what they do not know; they add allow lists and entropy checks."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 127. A: prelim/design-input/MSG1.md:10 (MSG1)

- Requirement: Q17
- Differs: later, by agents: "each request name on the hub. The hub lists which module answers"; person: "each request name on the hub, and the hub lists which module answers"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 128. A: prelim/design-input/MSG1.md:10 (MSG1)

- Requirement: DEC27
- Differs: later, by agents: "change impact, not by flow cohesion. The first measure is a decision DSM checked by a fresh agent. The next measures are M-score over every element, evenness of element sizes outside infrastructure and side tools, and their signal. Further measures are propagation cost, every cycle named, and fan-in of two or [...]"; person: "change impact, not by flow cohesion: a decision DSM checked by a fresh agent, M-score over every element, evenness of element sizes outside infrastructure and side tools, their signal, propagation cost, every cycle named, and fan-in of two or more per infrastructure element (Methods: Scoring a structure). The [...]"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 129. C: prelim/design-input/PS3.md:10 (PS3)

- Requirement: F64
- Differs: later, by agents: "overriding a guard (F51), backlogging (F53) and blessing (F56). Two more reserved acts are the gate verdict (F61) and confirming"; person: "overriding a guard (F51), backlogging (F53), blessing (F56), the gate verdict (F61) and confirming"
- Cause: agents change settings
- Reason: Code read (se/internal/settings/walls.go, cfg.go, module.yaml): an agent changes a chat or project setting by itself; only 14 settings need the person to be made weaker, and a weaker value of those written by hand waits. The person's text says that only the person changes a project setting (F11.d, F64.a) and that a value on disk holds at the next read (F11.e). Follows the word of 28 December. In this branch Git has only an agent's note of it (4d758f9bf). The quote stands in prelim/warn-not-wall/change-request.md on origin/provisional/warn-not-wall-text (a6557c85e, 7d773ccc0), as the integrator passed it on.

## 130. B: prelim/design-input/PS3.md:10 (PS3)

- Requirement: Q3
- Differs: later, by agents: "Machine: nothing outside SE's own installation, its own state, cache and temporary folders, and the project's repository. b. Foreign"; person: "Machine: nothing outside SE's own installation and the project's repository. b. Foreign"
- Cause: files outside the project
- Reason: Read (se/internal/guard/place.go, checks/module.yaml rule files.outside, io/statedir): SE keeps its log, notes and index in a folder of the user, and lets an agent write into the temp folder, the folders of its harness, folders opened for the session, and other repositories. The person's text: nothing outside SE's installation and the project's repository (Q3.a). The sentence for SE's own folders came with 1d87bca82, 23 December; no sentence names the agent's folders.

## 131. A: prelim/design-input/PS3.md:10 (PS3)

- Requirement: Q9
- Differs: later, by agents: "and the defaults, not chat settings. SE shall then also list in the release every project"; person: "and the defaults, not chat settings, and list in the release every project"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 132. A: prelim/design-input/RG1.md:10 (RG1)

- Requirement: F33
- Differs: later, by agents: "without doubt, SE shall correct it and go on. SE shall also report the correction with its next"; person: "without doubt, SE shall correct it, go on, and report the correction with its next"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 133. A: prelim/design-input/RG1.md:10 (RG1)

- Requirement: F8.b
- Differs: later, by agents: "name, or refuses before it runs. The project settings set for that step which of the two SE does."; person: "name, or refuses before it runs, as the project settings set for that step."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 134. A: prelim/design-input/SP1.md:10 (SP1)

- Requirement: Q2
- Differs: later, by agents: "On the reference machine, SE shall: a. finish the install line on a clean machine within 5 minutes. b. answer \"what do we do next?\" within 30 seconds. c. push a one-file change whose tests"; person: "On the reference machine, SE shall: - finish the install line on a clean machine within 5 minutes - answer \"what do we do next?\" within 30 seconds - push a one-file change whose tests"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 135. A: prelim/design-input/SP1.md:10 (SP1)

- Requirement: DEC27
- Differs: later, by agents: "change impact, not by flow cohesion. The first measure is a decision DSM checked by a fresh agent. The next measures are M-score over every element, evenness of element sizes outside infrastructure and side tools, and their signal. Further measures are propagation cost, every cycle named, and fan-in of two or [...]"; person: "change impact, not by flow cohesion: a decision DSM checked by a fresh agent, M-score over every element, evenness of element sizes outside infrastructure and side tools, their signal, propagation cost, every cycle named, and fan-in of two or more per infrastructure element (Methods: Scoring a structure). The [...]"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 136. A: prelim/design-input/SP6.md:10 (SP6)

- Requirement: F8.h
- Differs: later, by agents: "the point, in simple technical English. It ends each answer by saying whether"; person: "the point, in simple technical English, and ends each answer by saying whether"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 137. A: prelim/design-input/SP6.md:10 (SP6)

- Requirement: IF4.a
- Differs: later, by agents: "a. Chat: the agent's chat. The chat has the status bar (spike SP6; until it holds, a start report) and the next step. The chat also has refusals with cause and remedy (Q5),"; person: "a. Chat: the agent's chat: the status bar (spike SP6; until it holds, a start report), the next step, refusals with cause and remedy (Q5),"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 138. A: prelim/design-input/TF2.md:10 (TF2)

- Requirement: F66
- Differs: later, by agents: "(/se:<name>) and the agent's tools (IF1.a). The commands there are generated from the manifest. c. Boot:"; person: "(/se:<name>) and the agent's tools (IF1.a), generated from the manifest. c. Boot:"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 139. A: prelim/design-input/TF2.md:10 (TF2)

- Requirement: F67
- Differs: later, by agents: "whole file that is its own. That file is named after the tool, or given with --config. b. Config: config lists each setting with its value and its source (the file's default, the project's file, a local value). A wrong value is refused with the setting and its type. c. Roles: the tool carries the instructions [...]"; person: "whole file that is its own: named after the tool, or given with --config. b. Config: config lists each setting with its value and its source (the file's default, the project's file, a local value); a wrong value is refused with the setting and its type. c. Roles: the tool carries the instructions of its agent [...]"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 140. A: prelim/design-input/TL1.md:10 (TL1)

- Requirement: Q17
- Differs: later, by agents: "each request name on the hub. The hub lists which module answers"; person: "each request name on the hub, and the hub lists which module answers"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 141. A: prelim/round/2618-result.md:18 (IN1.2)

- Requirement: IF10
- Differs: later, by agents: "system facts its self-test needs (F1.d). These are the system's name and version, the"; person: "system facts its self-test needs (F1.d): the system's name and version, the"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 142. A: prelim/round/2618-result.md:18 (IN1.2)

- Requirement: Q2
- Differs: later, by agents: "On the reference machine, SE shall: a. finish the install line on a clean machine within 5 minutes. b. answer \"what do we do next?\" within 30 seconds. c. push a one-file change whose tests"; person: "On the reference machine, SE shall: - finish the install line on a clean machine within 5 minutes - answer \"what do we do next?\" within 30 seconds - push a one-file change whose tests"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 143. B: prelim/round/2627-result.md:19 (TL2.2)

- Requirement: F60.a, F60.c
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Cause: the call tool ends by itself
- Reason: Read (tools/call-listener/tee.go, the tests, README): the tool ends by itself when the microphone is at its limit for 5 seconds. The person's text knows a start and a stop by the person, and nothing that ends it by itself (F60.a, F60.e). Since c86ba36e5, 27 December. The reworded sentence itself says the same.

## 144. A: prelim/round/2730-result.md:17 (PS3.8)

- Requirement: C13
- Differs: later, by agents: "cloud and in local sessions, SE itself runs every check that gates a push to the dev branch or the release branch. SE runs each such check before the push. CI is a"; person: "cloud and in local sessions, SE runs every check that gates a push to the dev branch or the release branch itself, before the push. CI is a"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 145. A: prelim/round/2903-result.md:17 (LN2.12)

- Requirement: F22.b
- Differs: later, by agents: "shall run a retro: b. Report: the retro makes a retro report page from the logs, notes, field reports and findings since the last retro. There it reports where the time went, which"; person: "shall run a retro: b. Report: as a retro report page, from the logs, notes, field reports and findings since the last retro, the retro reports where the time went, which"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The opening of the document (about 70 to 90 lines) was read, not its end and not the code.

## 146. C: raid/A14.md:11 (A14)

- Requirement: F11
- Differs: later, by agents: "command, cfg get and cfg set, changes a setting at once for this chat (a session override). The person types it in the chat, or an agent the person asked does. A project setting is changed on the cockpit's settings view or in the shell (se cfg set --project). A key may be a query in the filter language (IF4.e [...]"; person: "command, cfg get and cfg set, typed in the chat by the person or by an agent the person asked, changes a setting at once for this chat (a session override). A project setting is changed on the cockpit's settings view or in the shell (se cfg set --project). A key may be a query in the filter language (IF4.e);  [...]"
- Cause: agents change settings
- Reason: The later text lets an agent change settings by itself, provisional since 28 December; the person's text does not. The whole texts of the two dates were compared; until 28 December, 17:00, this place stood in group A. The whole entry was read.

## 147. D: raid/D1.md:11 (D1)

- Requirement: F1
- Differs: later, by agents: "RUNME script installs every missing dependency. It also starts a session with the person's agent. b. Identify: when a session starts, the status bar shows that SE is there and links the help. Where no status bar shows, the agent says it once. c. Later runs: where SE is installed, RUNME skips installed depende [...]"; person: "RUNME script installs every missing dependency and starts a session with the person's agent. b. Identify: when a session starts, SE identifies itself as an SE agent and names where its documentation is. c. Later runs: where SE is installed, RUNME skips installed dependencies without output, installs missing o [...]"
- Cause: a self-test that no text asks for
- Reason: Read: the entry says that Windows is tested by a self-test after a release (F1.d). F1.d in the person's text asks for a warning and a list of tested systems, and for no self-test. The requirement and the entry are both older than the change, so which one holds I cannot tell.

## 148. B: raid/DEC11.md:11 (DEC11)

- Requirement: C1
- Differs: later, by agents: "reviewers and researchers SE starts. Each runs at its default rung of autonomy (F64). Dispatching and merging are mechanical: a. Dispatch: the dispatcher, a deterministic part of SE and no agent, starts a fresh worker for each ready package. b. Merge: when a worker thinks its package is done, it opens a pull  [...]"; person: "reviewers and researchers SE starts, each at its default rung of autonomy (F64); dispatching and merging are mechanical: a. Dispatch: the dispatcher, a deterministic part of SE and no agent, starts a fresh worker for each ready package. b. Merge: when a worker thinks its package is done, it opens a pull reque [...]"
- Cause: the merge goes through GitHub
- Reason: Read: flow.yaml, .github/workflows/flow-merge.yml and check.yml, se/internal/land/dev.go. In this project the work goes into the main branch by a job on GitHub, which waits for a green check that runs no test. flow.yaml says that nothing tests the join when main moved on, before a release. An integrator agent starts it. The person's text: the worker's own SE program merges, tests the merged result and pushes that commit; no CI and no integrator (C1.b, C13, DEC11, DEC15, DEC26). Job since bd236d0c4 and be6517f8f, 22 December; the check without tests since 253f7fed8, 27 December, which says that the person decided on no CI that day (an agent's note).

## 149. A: raid/DEC13.md:11 (DEC13)

- Requirement: C11
- Differs: later, by agents: "only where it cannot be derived. Examples of such a value are a decision, a measurement or a"; person: "only where it cannot be derived, such as a decision, a measurement or a"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The whole entry was read.

## 150. B: raid/DEC14.md:11 (DEC14)

- Requirement: F4
- Differs: later, by agents: "handover before every compaction or clear. SE also pushes at every gate. c. Resume: when a session starts or resumes after a compaction or a clear, SE reads the state and the last handover. It reports what is done and where the work goes on, on any machine. d. Version: SE records the SE version the project ru [...]"; person: "handover before every compaction or clear, and pushes at every gate. c. Resume: when a session starts or resumes after a compaction or a clear, SE reads the state and the last handover, and reports what is done and where the work goes on, on any machine. d. Version: SE records the SE version the project runs  [...]"
- Cause: a stored copy of the state
- Reason: The later text allows a stored copy for the status bar; the person's text says "never stored". The whole texts of the two dates were compared; until 28 December, 17:00, this place stood in group A. The whole entry was read.

## 151. A: raid/DEC14.md:11 (DEC14)

- Requirement: IF6
- Differs: later, by agents: "hold the plan and its progress. There is one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body. Their shape there is one that agents read and the cockpit renders as HTML. The di [...]"; person: "hold the plan and its progress: one issue per work package, blocked-by links for the order, the assignee for whose turn it is. Each package's design input and output, with their blesses, are written into its issue body in a shape agents read and the cockpit renders as HTML. The dispatcher reads its queue with [...]"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The whole entry was read.

## 152. B: raid/DEC15.md:11 (DEC15)

- Requirement: C13
- Differs: later, by agents: "cloud and in local sessions, SE itself runs every check that gates a push to the dev branch or the release branch. SE runs each such check before the push. CI is a"; person: "cloud and in local sessions, SE runs every check that gates a push to the dev branch or the release branch itself, before the push. CI is a"
- Cause: the merge goes through GitHub
- Reason: Read: flow.yaml, .github/workflows/flow-merge.yml and check.yml, se/internal/land/dev.go. In this project the work goes into the main branch by a job on GitHub, which waits for a green check that runs no test. flow.yaml says that nothing tests the join when main moved on, before a release. An integrator agent starts it. The person's text: the worker's own SE program merges, tests the merged result and pushes that commit; no CI and no integrator (C1.b, C13, DEC11, DEC15, DEC26). Job since bd236d0c4 and be6517f8f, 22 December; the check without tests since 253f7fed8, 27 December, which says that the person decided on no CI that day (an agent's note).

## 153. A: raid/DEC16.md:11 (DEC16)

- Requirement: Q17
- Differs: later, by agents: "each request name on the hub. The hub lists which module answers"; person: "each request name on the hub, and the hub lists which module answers"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. The whole entry was read.

## 154. C: raid/DEP3.md:11 (DEP3)

- Requirement: F1
- Differs: later, by agents: "RUNME script installs every missing dependency. It also starts a session with the person's agent. b. Identify: when a session starts, the status bar shows that SE is there and links the help. Where no status bar shows, the agent says it once. c. Later runs: where SE is installed, RUNME skips installed depende [...]"; person: "RUNME script installs every missing dependency and starts a session with the person's agent. b. Identify: when a session starts, SE identifies itself as an SE agent and names where its documentation is. c. Later runs: where SE is installed, RUNME skips installed dependencies without output, installs missing o [...]"
- Cause: how SE says that it is there
- Reason: The person's text says that SE identifies itself and names its documentation; the later one has the status bar show it. The whole texts of the two dates were compared; until 28 December, 17:00, this place stood in group A. The whole entry was read.

## 155. A: se/internal/app/followed_test.go:52 (TestANewPreparationAloneKeepsTheBless)

- Requirement: F37.e
- Differs: later, by agents: "no requirement, interface, budget or decision. Give the gate a full review when the change overturns that gate's decision."; person: "no requirement, interface, budget or decision; a full review when it overturns that gate's decision."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it asserts nothing that only one of the two texts says.

## 156. B: se/internal/app/review_test.go:185 (TestASmallReviewLetsTheBlessStand)

- Requirement: F37.e
- Differs: later, by agents: "no requirement, interface, budget or decision. Give the gate a full review when the change overturns that gate's decision."; person: "no requirement, interface, budget or decision; a full review when it overturns that gate's decision."
- Cause: an old yes stands
- Reason: Code and test read (se/internal/state/review.go StandsAfter, app/review.go): after a small change that a second agent found right, the old yes of the person stands and they are not asked. The person's text gives the verdict to the person alone and says nothing of a yes that stands (F61.d, F64). Since 45be1dabc, 28 December; its reason, that the person wants few questions, is an agent's note with no quote. A second draft (F61.f) asks for the opposite.

## 157. A: se/internal/app/review_test.go:296 (TestStepDoneIsNoReviewOfAGate)

- Requirement: F37.e
- Differs: later, by agents: "no requirement, interface, budget or decision. Give the gate a full review when the change overturns that gate's decision."; person: "no requirement, interface, budget or decision; a full review when it overturns that gate's decision."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it asserts nothing that only one of the two texts says.

## 158. A: se/internal/app/review_test.go:329 (TestTheBriefShowsWhatStandsBesideTheItems)

- Requirement: F37.e
- Differs: later, by agents: "no requirement, interface, budget or decision. Give the gate a full review when the change overturns that gate's decision."; person: "no requirement, interface, budget or decision; a full review when it overturns that gate's decision."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it asserts nothing that only one of the two texts says.

## 159. B: se/internal/app/review_test.go:348 (TestASquashOfAReviewAndAChangeAsksForTheWholeChapter)

- Requirement: F37.e
- Differs: later, by agents: "no requirement, interface, budget or decision. Give the gate a full review when the change overturns that gate's decision."; person: "no requirement, interface, budget or decision; a full review when it overturns that gate's decision."
- Cause: the whole chapter is read more often
- Reason: Code and test read (se/internal/state/review.go sizeOf, Base): SE asks for a review of the whole chapter as soon as any decision of the chapter changed, after a failed review, and when a squash hides the reviewed text. The person's text asks for a full review when the change overturns that gate's decision, else for a review of the change (F37.e). Since c92611d95, 24 December. No requirement text asks for it, only the code and its commit.

## 160. B: se/internal/app/review_test.go:398 (TestTheEndOfAGateComesAfterItsPreparation)

- Requirement: F37.e
- Differs: later, by agents: "no requirement, interface, budget or decision. Give the gate a full review when the change overturns that gate's decision."; person: "no requirement, interface, budget or decision; a full review when it overturns that gate's decision."
- Cause: the whole chapter is read more often
- Reason: Code and test read (se/internal/state/review.go sizeOf, Base): SE asks for a review of the whole chapter as soon as any decision of the chapter changed, after a failed review, and when a squash hides the reviewed text. The person's text asks for a full review when the change overturns that gate's decision, else for a review of the change (F37.e). Since c92611d95, 24 December. No requirement text asks for it, only the code and its commit.

## 161. B: se/internal/app/review_test.go:413 (TestTheWordOfTheLastReviewCounts)

- Requirement: F37.e
- Differs: later, by agents: "no requirement, interface, budget or decision. Give the gate a full review when the change overturns that gate's decision."; person: "no requirement, interface, budget or decision; a full review when it overturns that gate's decision."
- Cause: the whole chapter is read more often
- Reason: Code and test read (se/internal/state/review.go sizeOf, Base): SE asks for a review of the whole chapter as soon as any decision of the chapter changed, after a failed review, and when a squash hides the reviewed text. The person's text asks for a full review when the change overturns that gate's decision, else for a review of the change (F37.e). Since c92611d95, 24 December. No requirement text asks for it, only the code and its commit.

## 162. A: se/internal/io/osdoor/spelling_windows_test.go:14 (TestRealOneProjectForEachSpelling)

- Requirement: Q17
- Differs: later, by agents: "each request name on the hub. The hub lists which module answers"; person: "each request name on the hub, and the hub lists which module answers"
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it asserts nothing that only one of the two texts says.

## 163. A: se/internal/state/base_test.go:11 (TestAReasonIsNoReview)

- Requirement: F37.e
- Differs: later, by agents: "no requirement, interface, budget or decision. Give the gate a full review when the change overturns that gate's decision."; person: "no requirement, interface, budget or decision; a full review when it overturns that gate's decision."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it asserts nothing that only one of the two texts says.

## 164. A: se/internal/state/layout_test.go:5 (TestOnlyProseHasALayout)

- Requirement: F37.e
- Differs: later, by agents: "no requirement, interface, budget or decision. Give the gate a full review when the change overturns that gate's decision."; person: "no requirement, interface, budget or decision; a full review when it overturns that gate's decision."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it asserts nothing that only one of the two texts says.

## 165. A: se/internal/state/verdict_test.go:232 (TestChecksLetTheBlessStand)

- Requirement: F37.e
- Differs: later, by agents: "no requirement, interface, budget or decision. Give the gate a full review when the change overturns that gate's decision."; person: "no requirement, interface, budget or decision; a full review when it overturns that gate's decision."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it asserts nothing that only one of the two texts says.

## 166. A: tools/call-listener/listener_test.go:128 (TestOtherSystemSaysWindowsOnly)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 167. A: tools/call-listener/listener_test.go:157 (TestCheckNamesRoutes)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 168. A: tools/call-listener/listener_test.go:196 (TestErrors)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 169. A: tools/call-listener/listener_test.go:222 (TestACall)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 170. B: tools/call-listener/listener_test.go:265 (TestStereoMixAndALostDevice)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Cause: the call tool ends by itself
- Reason: Read (tools/call-listener/tee.go, the tests, README): the tool ends by itself when the microphone is at its limit for 5 seconds. The person's text knows a start and a stop by the person, and nothing that ends it by itself (F60.a, F60.e). Since c86ba36e5, 27 December. The reworded sentence itself says the same.

## 171. A: tools/call-listener/listener_test.go:315 (TestWritesAndSendsNothing)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 172. A: tools/call-listener/listener_test.go:344 (TestSetsNothing)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 173. A: tools/call-listener/listener_test.go:472 (TestToolIDsWrittenOnce)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 174. A: tools/call-listener/real_windows_test.go:94 (TestRealBothSides)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 175. A: tools/call-listener/real_windows_test.go:148 (TestRealAfterStopAndKill)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 176. A: tools/call-listener/tee_test.go:106 (TestMixHoldsBoth)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 177. A: tools/call-listener/tee_test.go:121 (TestTheMixKeepsSpeech)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 178. A: tools/call-listener/tee_test.go:141 (TestLateSideIsSilence)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 179. A: tools/call-listener/tee_test.go:163 (TestClocksDriftApart)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 180. A: tools/call-listener/tee_test.go:193 (TestLateSoundGoes)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 181. A: tools/call-listener/tee_test.go:206 (TestLoudVoicesStayOnTheScale)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 182. A: tools/call-listener/tee_test.go:230 (TestPairByCard)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 183. A: tools/call-listener/tee_test.go:268 (TestTwoCables)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 184. A: tools/call-listener/tee_test.go:303 (TestAHalfCableIsNoWay)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 185. A: tools/call-listener/tee_test.go:327 (TestYourVoiceStaysInTheHeadphones)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 186. A: tools/call-listener/tee_test.go:340 (TestPlan)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 187. A: tools/call-listener/tee_test.go:374 (TestRefusalsOfADevice)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Reason: Only punctuation, order or small words differ; the text at the place fits both. Test read whole; it holds the tool to what the person's text says.

## 188. B: tools/call-listener/tee_test.go:426 (TestAnEchoWithoutEndStops)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Cause: the call tool ends by itself
- Reason: Read (tools/call-listener/tee.go, the tests, README): the tool ends by itself when the microphone is at its limit for 5 seconds. The person's text knows a start and a stop by the person, and nothing that ends it by itself (F60.a, F60.e). Since c86ba36e5, 27 December. The reworded sentence itself says the same.

## 189. B: tools/call-listener/tee_test.go:472 (TestTheLimitOfAnEcho)

- Requirement: F60
- Differs: later, by agents: "both sides of the call. The two sides are the person's microphone and the call's playback."; person: "both sides of the call, the person's microphone and the call's playback."
- Cause: the call tool ends by itself
- Reason: Read (tools/call-listener/tee.go, the tests, README): the tool ends by itself when the microphone is at its limit for 5 seconds. The person's text knows a start and a stop by the person, and nothing that ends it by itself (F60.a, F60.e). Since c86ba36e5, 27 December. The reworded sentence itself says the same.

