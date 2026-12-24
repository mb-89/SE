# The designs to leave for now

Leave these 31 designs without an answer on the phone. For most of them agents already built a trial, which is on `provisional/dev`. **You decide seven of them in a session, and five questions are enough.** The other 24 wait for something else first.

A yes to one of the 31 would order something old, or something that you have not chosen yet. A question that [walk-over.md](walk-over.md) asks already has its number here, so nobody asks it twice.

## What you decide in a session

**A. SE's agent works in all your projects. Which of your standing rules shall it take with it: only the general ones, or all?** [#2819]  
Why: a rule such as "all code is Go" is wrong in another project. The files that the design changes are gone, and this project already loads its rules by itself.  
Our advice: only the general ones. This is question 9 of the walk-over.

**B. A computer has no Claude Code. Shall SE install it?** [#2618]  
Why: without it, the setup ends and no session starts. But it is a program with an account of yours.  
Our advice: no. SE says what is missing, and how to get it.

**C. Must the benchmark also run with SE's hub switched off?** [#2632]  
Why: the hub is the part of SE that runs in the background, and it stays. A second way costs work each time.  
Our advice: no. This is question 7 of #2986. The design must also say how a run starts, for nobody answers its start request.

**D. Shall SE become a small core, with each module as a program of its own?** [#2863]  
Why: it is the largest order of all, with about 30 more issues. An error in one module then stops only that module. But many programs run at the same time. The trial keeps the modules together in one program for now.  
Our advice: read it with an agent, and decide on the numbers of the trial.

**E. Do you still have the file `call-listener.zip`?** [#2626, #2627, #2628]  
Why: the three designs want to take the sound part from it. Agents have built the tool new without it. Nobody has tried it on Windows with real sound.  
Our advice: try the new tool in one test call first. If it works, the file is not needed, and the three designs get new texts.

## What waits for something else

**The new text stands only in a comment.** [#2559, #2560, #2564, #2572]  
A yes covers the text of the issue, and that is still the old one, with a web server. An agent must first put the new text into the issue. For #2572, see also question 24 of the walk-over.

**#2985 comes first.** It decides how steps and gates work.
- Its text asks to leave these until it is done: #2526, #2527, #2528, #2568, #2573, #2574, #2593, #2617. After it, #2573 and #2574 close.
- These rest on it: #2515, #2516, #2517, #2518, #2519, #2601, #2816.
- The walk-over asks a part of it: question 28 for #2526, 21 for #2574, and 16 for #2516.

**The forms.** [#2643, #2644]  
You want to review the forms in a session. #2643 also names a folder that is gone.

**Agents must first write the text again.**
- #2903, retros stay out of version control: most of it is built. It holds four open points. Question 12 of the walk-over asks one of them.
- #2915, rules and gates cost less: an old list, and much of it is built or decided since. One choice is left: where SE keeps the results of tests that passed.
- #2521, ask and lead with the point: its rules contradict what the agent is told today, and nothing would load them. Question 31 of the walk-over asks the main point.

## How this was checked

Small readers compared each design with `main` and with `provisional/dev` at f889d2aca. The reasons here were then checked a second time in the text of the issue or in the code. The designs themselves were not read again in full.
