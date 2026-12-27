# The fourth batch, as the person sees it

Only the openings, with the count of words. The whole texts stand beside this page. Nothing of it stands on an issue.

#2553, "Pre-tool hook asks", has no text for the person: it is in SE already, and the yes to #3030 closes it. The opening of #3030 says so now.

## PG15 Documentation pages (2575)

*sent back; waits for the flow of #3029 only, 115 words*

**What it is.** SE's documentation as one web page: the learning path and every entry of SE's help.

**What changes for you.**

- The two dead documentation links on your front page open it, also on a phone. It is renewed after each merge.
- Until this SE has a release, both links show the same, newest state. The learning path also tells of things SE cannot do yet.
- If a renewal fails, the last page stays up, and an agent gets an issue.

**What you decide.** Most is built on trial. Your yes lets an agent finish it. You then get a link to the page; your second yes puts it live. Nothing else to decide.

## PS3.3 An open error stops your own push (2510)

*sent back; builds after #3030, 120 words*

**What it is.** SE checks an agent's push. This checks your own `git push` too, typed or from an editor.

**What changes for you.**

- An open error stops your push to the main or release branch. Past it, in a terminal: `git push --no-verify`. It skips the private check too.
- Warnings stop nothing. I read that for the release branch too, though SE's own rules allow none there.
- It can take over 30 seconds. Not checked: uncommitted or not checked-out work, projects with other Git hooks, copies where SE never ran, anything while SE is down.

**What you decide.** Your yes allows the build, after "Safer push and release", also waiting. The result comes to you. Nothing else to decide.

## PS7 Ask and lead with the point (2521)

*sent back; the yes to #2914 closes it, 74 words*

**What it is.** A plan for how the agent talks to you: the point first, more only when you ask, and a question where it would guess.

**What changes for you.** Nothing by this issue. Its work is now a part of "SE does its own work and owns its output".

**What you decide.** Nothing here. Your yes to that issue closes this one too. If you say no there, this one stays open.

## PS2.3 Template versions frozen (2505)

*sent back; nothing left to build, 110 words*

**What it is.** A document stays on the version of the template it was written with. Only somebody who writes the new version into it moves it.

**What changes for you.**

- In SE already: when a template has a newer version, `/se:status W` names each document on the old one, and how to move it.
- SE keeps each version in use with your project, so another computer has it too.
- Not yet: a requirement keeps no version and follows the newest template. A separate issue, on the templates of requirements, adds it.

**What you decide.** Your yes closes this issue; nothing is left to build. Nothing else to decide.

## CK2.2 Test branch (2524)

*sent back; goes on the issue after the join, 120 words*

**What it is.** One list of links missing upwards: a test that names no requirement, a file that does not say what it serves, a link that leads nowhere.

**What changes for you.**

- `/se:status S` shows this list; before, it gave only a number. Its warnings can hold up a release. You can switch each kind off.
- A gate now asks for each quality requirement too, so a finished step can open again. It skips what is in the backlog.
- A risk for now: an agent can put something into the backlog, and the gate lets it pass. A separate issue stops that.

**What you decide.** Your yes puts it in and closes this issue. Nothing else to decide.
