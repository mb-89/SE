# The walk-over

You answer 39 questions with yes or no, in about an hour. Each question stands for itself. Nobody asks you about the rest: it is in [walk-over-small.md](walk-over-small.md). If the time is short, take list A alone: 15 questions, about 25 minutes.

Under each question stand the reason, what a no costs (or a yes, where the yes changes something), and my advice. The names in brackets are for the agent that writes your answer down.

Not in here: decisions of the flow tool from its own repository that are newer than the list on provisional/way-to-main, for this session cannot read it.

## A. Against your own words, or against a requirement that you blessed

The most harmful one is first.

**1. You say yes in the chat, and the agent writes that yes down on the issue. May it count as your yes?**  
Why: SE cannot tell it from a yes that an agent made up. In the last count all 52 blesses on GitHub were written down by agents. Only a release already asks for more: there you press the button yourself, or type yes in your own terminal.  
A no: you press or type each yes yourself. Nothing is taken back, but a new check has to be built.  
My advice: yes for designs and results, as long as a release stays with you. [F64, DEC-U22, 3e893e9c5]

**2. SE has code of its own that converts documents from an older SE. An agent could do that by hand, if it is ever needed. May we delete the code?**  
You said: "We're not building machinery for stuff that is maybe used twice ever. If we need something old upgraded, we just tell the agent."  
Why: it was built as an issue asked for it, and it saves an older project from being locked out.  
A yes: the old forms go cleanly; the converting is woven into nine files and must be taken out by hand. A no: it stays.  
My advice: yes. [IN1.6 #2622, 9df25b595; DEC-U66]

**3. An agent puts a compiled program, or a file of more than one megabyte, into Git. Shall SE stop it?**  
You said about large files in Git: "we cant have that". Your rule from then says that SE refuses such a commit.  
Why we ask: today it is only a warning, because now and then a large file belongs there. The page of the flow tool itself has one and a half megabytes.  
A yes: SE stops the commit. That is one word in the settings. A no: the warning stays, and your old rule gets other words.  
My advice: yes. [DEC-U60, 1ef30eaa6]

**4. The history of SE still holds a test program of six megabytes and one old retro. May they stay there?**  
You said: "Retros and timeline information never go into version control."  
Why: to take them out, somebody must write the history anew, and then each open branch has to be made again.  
A no: one evening on which nobody else works. A second program of 22 megabytes hangs on an old archive mark and can go without that.  
My advice: yes for now, and take them out once all branches of these days are in. [#2903, DEC-U60, 9eec0d6ac]

**5. SE can check a push from inside Git, also a push that you type by hand. Today you must switch that on in each copy of a project. Shall SE switch it on by itself, in each project that it leads?**  
Why: a requirement that you blessed says that the check runs for everybody. But SE would then change a setting of Git without a question.  
A no: it stays off until somebody switches it on, and the requirement gets other words.  
My advice: yes. [F26.d, PS3.3, provisional/act-hooks]

**6. You push by hand, in your own terminal. Shall SE's check stop you too when it finds an error?**  
Earlier you decided that the same rules hold for a person and for an agent.  
Why: the rules are there because agents take short cuts. A stop in your own terminal costs you time.  
A yes: it stops you too, and you can go past it with one more word. A no: it stops agents only, as it is planned now.  
My advice: no. [DEC-U10, provisional/act-hooks]

**7. You change a requirement. An agent then checks each place that depends on it, and writes down whether it still fits. Must you confirm each of these checks yourself?**  
You said: "Anything that had no deviations and completely went to plan, I shouldn't bless."  
Why we ask: that is how it works now, and several hundred such answers wait for you today.  
A no: the word of the agent is enough, and you see only what does not fit. The switch for that is built.  
My advice: no. [#2996, provisional/2996-switch]

**8. You change a requirement, and an old design may not fit it any more. Shall SE tell you about that design?**  
Why: SE asks about each such place today, and that made most of the many hundred questions that wait. A change that leaves designs and work packages out is ready. Use cases, requirements and tests still ask.  
A yes: that change stays out. A no: it goes in, and nobody tells you about an old design.  
My advice: no. [F37.c, provisional/looks-less]

**9. Before, a retro deleted all notes that it had read. Shall a note now stay until somebody has said what became of it?**  
Before, you decided that a retro deletes each note that it collected.  
Why: notes went away, and nobody said a word about them.  
A no: a retro deletes them again. Three files must be put back by hand, and the requirement too.  
My advice: yes. [DEC-U9, F54, 44e6932a2]

**10. May an agent close one of your notes by itself, if it writes down what became of it?**  
Why: a comment on a document is often settled long before the next retro.  
A no: only you close a note, or a retro with you.  
My advice: yes, for the log keeps the word of the agent. [F54.c, 32ce64077]

**11. Today SE finds out from the history of Git which steps of a project are done. Shall SE write that into a small file in the project instead?**  
Why: you could open the file and see it. But the requirement says that SE stores no state, and later the issues may hold it anyway. The file would take the place of the line in Git.  
A no: nothing changes, and nothing is lost, for none of it is built.  
My advice: no. [#3020, F4.f]

**12. SE draws its documentation pages with its own code. Shall it use obs for them, as you once wanted?**  
You said: "Don't reinvent this stuff", and you named the system that we have in obs. The page that shows the process is made in the same way.  
Why it is so: obs is not installed together with SE, so these pages would be missing on a new computer.  
A yes: the installation of SE brings obs along, and the two pages are made again with it. That is new work, and the old code does not come out cleanly.  
A no: the rule "use obs" gets an exception. The forms that you fill in stay as they are in both cases.  
My advice: yes. [PG15, PG8, PG2.3]

**13. Your standing rules hold only for the project SE today. Some would fit any project, for example "simple English" and "tests first". Shall SE bring those into every project that it leads?**  
You said: "All rules that apply to SE obviously apply to all the other things that is written by SE, right?"  
A yes: you see the list of these rules before it goes in. The special ones, such as "everything is written in Go", stay here. A no: it stays as it is.  
My advice: yes. [#1990, #2819]

**14. An agent wants to push work that has an error in it. Shall SE still stop that push?**  
Why we ask: the check before a push and the guard that watches the agent are to become one part of SE. Everything else in it could only warn.  
A no: a push goes through with an error in it, and you hear of it afterwards.  
My advice: yes. [F26.a, PS3, the text for it is not in the repository yet]

**15. An overhaul will soon make SE much smaller, and whole features will go. Do you want to say before it starts which ones may go?**  
Why: in the rehearsal most of what went was features. If you say it only at the end, a no takes most of the result back.  
A no: agents choose, and you get each feature as one question afterwards.  
My advice: yes. The list has a page of its own, so do not do it today. [prelim/overhaul-2/features.yaml on provisional/overhaul-2]

## B. What you will notice

**16. At the end of a chapter there is a gate. Shall you pass it by blessing one small issue?**  
You see: one more issue in the cockpit, with the report of a reviewer. A gate that did not pass its review does not come to you.  
A no: a gate gets its own page and its own verdict again. [PS5.2 #2516]

**17. In the first four chapters, shall the agent stop after each step and wait for your yes?**  
You see: questions and drafts in the chat. The bless itself comes once, at the end of the chapter.  
A no: the agent does several steps alone and shows you the result. That is one number in the settings. [#2985, process.with-person]

**18. You have an idea in the middle of the work. The agent then asks: "Now, or at the next gate?" Shall it ask that each time?**  
You see: this one question after each late idea.  
A no: it takes the next gate by itself and tells you. [CK2.6 #2528, F37.b]

**19. You change a requirement. Some issues that you blessed before rest on it. Shall each of these ask you again whether your yes still holds?**  
You see: old issues again in your list, each with that one question. Issues that do not rest on your change stay quiet.  
A no: the agent decides it and leaves a note. [flow CK2.6]

**20. You blessed a result. Then an agent has to solve a merge conflict in it, in code that you never see. Shall your yes still count?**  
You said: "The more dependencies it has, or the more deviations or open points, we should know."  
You see: one line on the issue that says so, and no second question.  
A no: each such issue comes to you once more. [flow-52]

**21. You say yes to a new version in the chat only. Shall that be enough to release it?**  
You see now: an issue with the report of the release. Only your own press on its button counts, or a yes that you type in your own terminal.  
A yes: the chat is enough, and then any agent could release.  
My advice: no. [#2574]

**22. A retro finds many things. Where only one way is good, may the agent decide alone, and ask you only about the rest?**  
You see: one short issue with the open questions. The rest becomes issues, and you bless each before it is built.  
A no: you answer in the report itself. [PG12 #2572, LN2.11]

**23. An agent wants to do something by hand that SE has a command for, for example a push. Shall SE stop it?**  
You see: now and then an agent that is stopped and then takes the right command.  
A no: a warning, and the agent goes on. That is one word for each rule. [block lists #2511, tools.replaced]

**24. SE reads each text before it goes to GitHub. When it finds something private, shall it stop the text, even if it is wrong now and then?**  
You see: a refusal that says where the private word stands. You can take a word off the list.  
A no: only a warning, and then the text is public. [WQ4.4]

**25. The work of two people is merged, and a requirement or a test gets lost. Shall SE stop the push until somebody confirms that this was intended?**  
You see: a push that stops and names what is missing.  
A no: a warning. [CK5.9]

**26. You put a requirement into the backlog. Shall it then disappear from all reviews until you take it out again?**  
You see: shorter reviews. A test that serves only this requirement goes with it. If something still points at a backlogged item, that is an error.  
A no: backlogged items stand in each review again. [CK2.4 #2526]

**27. From chapter five on, an agent fills in a form for each step. Shall it ask you only the points that it cannot answer?**  
You see: the agent makes a file, asks you what is missing, and ends the step when the form is complete.  
A no: the agent writes free text again. [TPL1 #2718]

**28. SE can give you a form to fill in as a file. You open it, press Save, and put the file into the chat. Is that good enough for you?**  
You see: a page without a send button, because SE has no web server.  
A no: the agent asks you the fields one by one in the chat. [PG2.2, PG2.3]

**29. Shall the agent give you only the point, and explain more only when you ask?** If it has a question for you, the question comes last.  
You see: shorter answers, in every project with SE.  
A no: tell the agent what you miss; it is a text of a few lines. [PS7]

**30. You make a remark while an agent works. Shall the agent only write it down, and do nothing until you tell it to?**  
You see: "noted" in place of a change that you did not order. This holds in every project with SE. A clear task is still done at once.  
A no: it works on each remark at once. [#2382]

**31. The old board goes. Your old list of ideas is only there. Shall we save it before the board is deleted?**  
You see: an agent brings the list over, as ideas for later. Eight more pieces are only on the board: why the work began anew, open points and answers of three old gates, and a private handover. They go with the board, unless you name one.  
A no: the list goes too. [ch7/board-retirement.md]

**32. The pages of SE stay light, also when your phone is set to dark. Is that good enough for now?**  
You see: a white page at night.  
A no: one more set of colours for the pages that SE draws. [PG2.3]

## C. Costs and money

**33. Most tests run without a paid model. Six times a test started a paid agent, and nobody had asked for it. Shall such a test run only after somebody switches paid runs on?**  
You see: a release that runs its paid tests only when somebody says so.  
A no: each run of the real tests can cost money. It is not in yet. [SE_PAID, provisional/test-speed]

**34. Every third retro runs two small tasks with a paid agent, to test SE. May it do that without asking you each time?**  
Why: only a real agent shows that SE starts cleanly. Nobody has measured the price of the two tasks yet.  
A no: the report says "not run" there, until you order it. [LN2.13 #2906]

**35. The big overhaul would run about fourteen paid agents at once for a day. Nobody knows the price yet. Shall you get an estimate first, and nothing starts before your yes?**  
Why: one agent alone took off fifteen to forty percent in an hour, and nobody knows the price in advance. Several agents get the same task, and the best result wins.  
A no: it starts without an estimate. The other way, one agent after the other, takes about five days.  
My advice: yes. [prelim/overhaul-2/tournament.md]

**36. Shall SE keep its benchmark, that is the comparison of work with SE and without it?**  
Why: half of it is built, and nothing starts it yet. Each run costs model time. The comparison of SE with one part switched off is left out already, for no command works without that part.  
A no: its issues go to the backlog and its code goes. [F55, BM1.3 #2632]

**37. The benchmark needs a number for success. Shall SE count as a success when it saves at least a fifth of the tokens?**  
Why: your requirement says "clearly lower cost" and gives no number. This one is the guess of an agent.  
A no: say your own number. [Q1]

**38. Say a task takes one hundred tokens without SE. With SE it takes one hundred and fifty. Shall the benchmark then count SE as a failure?** That is my guess, as the number before. Between the two numbers the benchmark says "no clear result".  
A no: say your own number. [Q1]

## The last question

**39. In these two weeks agents also built about 750 small things before you had blessed their design. You did not hear about them today. May they all count as blessed?**  
Why: else more than a hundred issues come to you once more, one by one. They are in the list of the small ones, and each can be changed later. What you rejected today stays rejected.  
A no: these issues wait for you.  
My advice: yes. [DEC-U76]
