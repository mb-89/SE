# The walk-over

**One question is open: number 41. You have answered the others, so nobody asks them again.** The session that leads the work holds your answers.
The page stays as it was asked, for other pages name its numbers.

## Open

**41. You asked for a release that runs in the background while work goes on. SE never did that: the program for it was there, but no command called it. It is taken out now. Shall the requirement say that work waits while a release runs?**  
Why we ask: the program went without anybody telling you that it belonged to a requirement of yours. A release takes the folder of the project for itself. A trial showed that work committed meanwhile got into the release unchecked. That is under repair.  
A no: the requirement stays, and somebody builds a release that runs in a copy of the project.  
My advice: no. A release in a copy of its own would also close the gap that the trial found. Until then, commit nothing while a release runs. [F15, statement and facet a; provisional/fewer-reads-4, 4abd1011e; found by provisional/what-we-lose]

## As it was asked

You answer 45 questions with yes or no, in less than an hour. Each question stands for itself. Nobody asks you about the rest: it is in [walk-over-small.md](walk-over-small.md). If the time is short, take list A alone: 15 questions, about 20 minutes.

Under each question stand the reason, what a no costs (or a yes, where the yes changes something), and my advice. The names in brackets are for the agent that writes your answer down.

Designs that nobody has built yet are in [leave.md](leave.md), with four more questions for a session with an agent.

The decisions of the flow tool come from the session that builds it.

## A. Against your own words, or against a requirement that you blessed

The most harmful one is first. The first ten take about ten minutes.

**1. You say yes in the chat, and the agent writes that yes down on the issue. May it count as your yes?**  
Why: SE cannot tell it from a yes that an agent made up. In the last count all 52 blesses on GitHub were written down by agents. Only a release already asks for more: there you press the button yourself, or type yes in your own terminal. A trial showed that an agent can still answer that question in the terminal; the repair is under way.  
A no: you press or type each yes yourself. Nothing is taken back, but a new check has to be built.  
My advice: yes for designs and results, as long as a release stays with you. [F64, DEC-U22, 3e893e9c5]

**2. Ten features of SE were taken out on a trial branch, for nobody was seen using them. Shall we read them to you now, so that you can keep any of them?**  
Why: SE gets a tenth smaller by that. But only the work on SE itself was looked at, and nobody asked a user.  
The list, to be read aloud: old test answers of a program that is gone; the scripts of the first plan; moving a project of an older SE to a newer one; design principles counted by a command; notes kept on the web; the list of risks by command; late ideas by command; values that are written once and used in many documents; the benchmark of SE; and the smaller review after a late change.  
A yes: say "keep it" at a feature, and its one commit is taken back. A no: all ten stay out. Then your stories and requirements that name them get other words, among them those on moving a project, on the benchmark and on late ideas. A command to go one step back, which was never built, goes from a story too. One thing gets weaker: a late idea was a file in the project; now it is a private note, and an issue when it waits longer than the next gate. A table shows each sentence before and after.  
My advice: yes. You once said on the third one: "If we need something old upgraded, we just tell the agent." [prelim/overhaul-2/features.md on provisional/overhaul-2; Q6, Q1, F55, F37, F61, F63; the table: prelim/overhaul-2/unfinished.md on provisional/unfinished; with a no, revert c6c884a30, 6e111d5d4, 2f5a7ff13 and 7c4ded041 in this order]

**3. You change a requirement. An agent then checks each place that depends on it, and writes down whether it still fits. Must you confirm each of these checks yourself?**  
You said: "Anything that had no deviations and completely went to plan, I shouldn't bless."  
Why we ask: that is how it works now, and several hundred such answers wait for you today.  
A no: the word of the agent is enough, and you see only what does not fit. The switch for that is built.  
My advice: no. [#2996, provisional/2996-switch]

**4. SE can check a push from inside Git, also a push that you type by hand. Today you must switch that on in each copy of a project. Shall SE switch it on by itself, in each project that it leads?**  
Why: a requirement that you blessed says that the check runs for everybody. But SE would then change a setting of Git without a question.  
A no: it stays off until somebody switches it on, and the requirement gets other words.  
My advice: yes. [F26.d, PS3.3, provisional/act-hooks]

**5. You push by hand, in your own terminal. Shall SE's check stop you too when it finds an error?**  
Earlier you decided that the same rules hold for a person and for an agent.  
Why: the rules are there because agents take short cuts. A stop in your own terminal costs you time.  
A yes: it stops you too, and you can go past it with one more word. A no: it stops agents only, as it is planned now.  
My advice: no. [DEC-U10, provisional/act-hooks]

**6. Before, a retro deleted all notes that it had read. Shall a note now stay until somebody has said what became of it?**  
Before, you decided that a retro deletes each note that it collected.  
Why: notes went away, and nobody said a word about them.  
A no: a retro deletes them again. Three files must be put back by hand, and the requirement too.  
My advice: yes. [DEC-U9, F54, 44e6932a2]

**7. May an agent close one of your notes by itself, if it writes down what became of it?**  
Why: a comment on a document is often settled long before the next retro.  
A no: only you close a note, or a retro with you.  
My advice: yes, for the log keeps the word of the agent. [F54.c, 32ce64077]

**8. SE draws its documentation pages with its own code. Shall it use obs for them, as you once wanted?**  
You said: "Don't reinvent this stuff", and you named the system that we have in obs. The page that shows the process is made in the same way.  
Why it is so: obs is not installed together with SE, so these pages would be missing on a new computer.  
A yes: the installation of SE brings obs along, and the two pages are made again with it. That is new work, and the old code does not come out cleanly.  
A no: the rule "use obs" gets an exception. The forms that you fill in stay as they are in both cases.  
My advice: yes. [PG15, PG8, PG2.3]

**9. Your standing rules hold only for the project SE today. May SE bring some of them into other projects, if you choose which ones?**  
You said: "All rules that apply to SE obviously apply to all the other things that is written by SE, right?"  
A yes: you see the list of these rules before it goes in. The special ones, such as "everything is written in Go", stay here. A no: it stays as it is.  
My advice: yes. [#1990, #2819]

**10. An agent wants to push a file that has an error in it. Shall SE still stop that push?**  
Why we ask: the check before a push becomes one part with the guard that watches the agent. In that part a rule can only stop or tell.  
A yes: it stays as it is today. The agent may go on with its work, but nothing with an error leaves the computer. A warning never stops a push.  
A no: errors go to the shared branch, and SE tells of them there. Only a rule that you set to "block" still stops something.  
My advice: yes. [F26.a; OP1 in prelim/sentinel/design.md on provisional/MOD2]

**11. You change a requirement, and an old design may not fit it any more. Shall SE tell you about that design?**  
Why: SE asks about each such place today, and that made most of the many hundred questions that wait. A change that leaves designs and work packages out is ready. Use cases, requirements and tests still ask.  
A yes: that change stays out. A no: it goes in, and nobody tells you about an old design.  
My advice: no. [F37.c, provisional/looks-less]

**12. The history of SE still holds a test program of six megabytes and one old retro. May they stay there?**  
You said: "Retros and timeline information never go into version control."  
Why: to take them out, somebody must write the history anew, and then each open branch has to be made again.  
A no: one evening on which nobody else works. A second program of 22 megabytes hangs on an old archive mark and can go without that.  
My advice: yes for now, and take them out once all branches of these days are in. [#2903, DEC-U60, 9eec0d6ac]

**13. Today SE finds out from the history of Git which steps of a project are done. Shall SE write that into a small file in the project instead?**  
Why: you could open the file and see it. But the requirement says that SE stores no state, and later the issues may hold it anyway. The file would take the place of the line in Git.  
A no: nothing changes, and nothing is lost, for none of it is built.  
My advice: no. [#3020, F4.f]

**14. SE marks its findings in your editor while you type. Is it enough when they come only when you save?**  
Why: the part of SE that does it while you type has about 1,500 lines. A save could start a check that has about thirty.  
A yes: that part goes, and with it the values that the editor offers you in a field. A no: it stays, and grows as planned.  
My advice: yes, if you seldom write requirements by hand in an editor. [DEC-8b, F44.e; nothing is built for it]

**15. You try out a part of SE from a folder on your own computer. SE builds that part for you today. Is it enough when you build it yourself, and SE only starts it?**  
Why: about four hundred lines go, and no such part exists yet in this project. The first try, by three test players, found that it did not work, and nobody had noticed. It is repaired since. Your requirement says that SE builds it.  
A yes: SE no longer keeps the last good build when a new one breaks. A no: nothing changes.  
My advice: yes. [F11.j; nothing is built for it]

## B. What you will notice

**16. At the end of a chapter there is a gate. Is it enough when you bless one small issue, with the report of a reviewer in it?**  
You see: one more issue in the cockpit. A gate that did not pass its review does not come to you.  
A no: a gate gets its own page and its own verdict again. [PS5.2 #2516]

**17. In the first four chapters, shall the agent stop after each step and wait for your yes?**  
You see: questions and drafts in the chat. The bless itself comes once, at the end of the chapter.  
A no: the agent does several steps alone and shows you the result. That is one number in the settings. [#2985, process.with-person]

**18. You change a requirement. Some issues that you blessed before rest on it. Shall each of these ask you again whether your yes still holds?**  
You see: old issues again in your list, each with that one question. Issues that do not rest on your change stay quiet.  
A no: the agent decides it and leaves a note. [flow CK2.6]

**19. You blessed a result. Then an agent has to solve a merge conflict in it, in code that you never see. Shall your yes still count?**  
You said: "The more dependencies it has, or the more deviations or open points, we should know."  
You see: one line on the issue that says so, and no second question.  
A no: each such issue comes to you once more. [flow-52]

**20. An agent hands in a result with a change that your yes did not cover. Must you bless it again?**  
You see: now and then a result that you read a second time. Before that, a worker looks at it once more.  
A no: it stays blessed, and the change goes in without your yes. [se-flow, list of 24 December, 9]

**21. You say yes to a new version in the chat only. Shall that be enough to release it?**  
You see now: an issue with the report of the release. Only your own press on its button counts, or a yes that you type in your own terminal.  
A yes: the chat is enough, and then any agent could release.  
My advice: no. [#2574]

**22. A row in the list of the flow page is folded, and you cannot see its text. May its button "Bless" work all the same?**  
You see: you can bless without opening the row.  
A no: the row opens first. That is one more tap each time, and a small change. [se-flow, list of 24 December, 3]

**23. Your phone has no network. Shall you still be able to read and bless the issues that it has already loaded?**  
You see: your answers go out by themselves as soon as the network is back.  
A no: the button stays grey until you have network again. [se-flow, list of 24 December, 1 and 4]

**24. A retro finds many things. Where only one way is good, may the agent decide alone, and ask you only about the rest?**  
You see: one short issue with the open questions. The rest becomes issues, and you bless each before it is built.  
A no: you answer in the report itself. [PG12 #2572, LN2.11]

**25. An agent wants to do something by hand that SE has a command for, for example a push. Shall SE stop it?**  
You see: now and then an agent that is stopped and then takes the right command.  
A no: a warning, and the agent goes on. That is one word for each rule. [block lists #2511, tools.replaced]

**26. SE reads each text before it goes to GitHub. When it finds something private, shall it stop the text, even if it is wrong now and then?**  
You see: a refusal that says where the private word stands. You can take a word off the list.  
A no: only a warning, and then the text is public. [WQ4.4]

**27. The work of two people is merged, and a requirement or a test gets lost. Shall SE stop the push until somebody confirms that this was intended?**  
You see: a push that stops and names what is missing.  
A no: a warning. [CK5.9]

**28. You put a requirement into the backlog. Shall it then disappear from all reviews until you take it out again?**  
You see: shorter reviews. A test that serves only this requirement goes with it. If something still points at a backlogged item, that is an error.  
A no: backlogged items stand in each review again. [CK2.4 #2526]

**29. From chapter five on, an agent fills in a form for each step. Shall it ask you only the points that it cannot answer?**  
You see: the agent makes a file, asks you what is missing, and ends the step when the form is complete.  
A no: the agent writes free text again. [TPL1 #2718]

**30. SE can give you a form to fill in as a file. You open it, press Save, and put the file into the chat. Is that good enough for you?**  
You see: a page without a send button, because SE has no web server.  
A no: the agent asks you the fields one by one in the chat. [PG2.2, PG2.3]

**31. Shall the agent give you only the point, and explain more only when you ask?** If it has a question for you, the question comes last.  
You see: shorter answers, in every project with SE.  
A no: tell the agent what you miss; it is a text of a few lines. [PS7]

**32. You make a remark while an agent works. Shall the agent only write it down, and do nothing until you tell it to?**  
You see: "noted" in place of a change that you did not order. This holds in every project with SE. A clear task is still done at once.  
A no: it works on each remark at once. [#2382]

**33. The old board goes. Your old list of ideas is only there. Shall we save it before the board is deleted?**  
You see: an agent brings the list over, as ideas for later. Eight more pieces are only on the board: why the work began anew, open points and answers of three old gates, and a private handover. They go with the board, unless you name one.  
A no: the list goes too. [ch7/board-retirement.md]

**34. GitHub can delete a branch by itself once it is merged. Will you switch that on in the settings of the repository?**  
You see: old branches go right after a merge. It is one click, and only you can do it: Settings, General, Pull Requests.  
A yes: about three hundred lines of SE go. A branch that was merged without a pull request then stays, until somebody deletes it.  
A no: SE cleans up as today.  
My advice: yes. [F22.f; nothing is built for it]

**35. Five small parts of the flow page may be of no use to you, for example dictation. Shall we go through them now?**  
You say "keep" or "away" to each: the end day of the plan; the documents on the page, which GitHub shows too; the estimates beside the lists; the dictation, for your keyboard has its own; swiping through what waits for you.  
A no: all five stay. [se-flow; 693, 323, 190, 219 and 179 lines]

**36. Four of your stories changed. One description of how people use SE then needs one more line, and three still fit. Do you agree?**  
You see: the description "Change how SE behaves" gets this line: "Add a tool of your own: SE runs its file, in the shell and in a session." Three stay as they are: "Release the project", "Develop and release SE" and "Benchmark a version". The new words of their stories say where you give your yes to a release, and that a machine can run SE from a clone for all its projects. The three say nothing against that.  
A no: say which one does not fit, and an agent writes a new text for you to bless.  
My advice: yes. [UC5 with Story 3.1; UC7 with Story 5; UC12 and UC13 with Story 9; provisional/dev-next]

**37. SE has a form for each kind of item, such as a requirement or a risk. A saved item does not fit its form, for example a field is missing. Shall SE count that as an error, in each project?**  
You see: such an item in the list of errors, with the way to repair it. In a draft it is a warning at most. It stops no push, except for risks, which stop one already today. Now and then a document of another tool can be taken for one of SE's.  
A no: SE says it in the editor only, and nothing finds the fault in an item that is saved already.  
My advice: yes. [provisional/items-check, fe770f8cc]

**38. The flow tool writes the issues on GitHub. SE had code of its own for that, which nothing used, and it is taken out. Do you agree?**  
You see: nothing. SE still reads your yes to a release on GitHub.  
A no: the code comes back, and somebody must say what uses it.  
My advice: yes. [provisional/unfinished, 33b1da525]

**39. Some requirements still say that SE hands out the work and keeps the plan. The flow tool does that now. Shall the requirements say so?**  
You see: about fifteen sentences with other words, later and for your bless. Nothing is written yet.  
A no: SE needs a part of its own again that hands out the work.  
My advice: yes. [prelim/overhaul-2/unfinished.md, decision 3; after #2962 and #2985]

**40. A fresh agent reviews a chapter and asks for repairs. The repairs are made. Shall a second fresh agent read the chapter again before it comes to you?**  
Why we ask: your rule says that no second review follows, and that you come next. SE does it the other way: after "failed" or "passed with fixes" it asks for a new reviewer.  
A no: your rule stays, and SE is changed so that the chapter comes to you after the repairs. A yes: your rule gets other words, and each repaired chapter costs one more review.  
My advice: no. It is your own rule, and each further review costs time and money. [RULES.md, "One review, then the person"; se/internal/work/state/verdict.go]

**41.** This question stands at the top of the page.

## C. Costs and money

**42. Most tests run without a paid model. Six times a test started a paid agent, and nobody had asked for it. Shall such a test run only after somebody switches paid runs on?**  
You see: a release that runs its paid tests only when somebody says so.  
A no: each run of the real tests can cost money. It is not in yet. [SE_PAID, provisional/test-speed]

**43. Every third retro runs two small tasks with a paid agent, to test SE. May it do that without asking you each time?**  
Why: only a real agent shows that SE starts cleanly. Nobody has measured the price of the two tasks yet.  
A no: the report says "not run" there, until you order it. [LN2.13 #2906]

**44. The big overhaul would run about fourteen paid agents at once for a day. Nobody knows the price yet. Shall you get an estimate first, and nothing starts before your yes?**  
Why: one agent alone took off fifteen to forty percent in an hour, and nobody knows the price in advance. Several agents get the same task, and the best result wins.  
A no: it starts without an estimate. The other way, one agent after the other, takes about five days.  
My advice: yes. [prelim/overhaul-2/tournament.md]

## The last question

**45. In these two weeks agents built about 750 small things before you had blessed their design. May they all count as blessed, although you have not heard about them?**  
Why: else more than a hundred issues come to you once more, one by one. They are in the list of the small ones, and each can be changed later. What you rejected today stays rejected.  
A no: what is built stays built, and these issues wait for your bless one by one.  
My advice: yes. [DEC-U76]
