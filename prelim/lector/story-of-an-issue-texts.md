# Four first screens: today and new

> [!bluf]
> Each new text says what is wrong today, what you get and what your yes does. None of the
> four needs a decision from you. The fifth text, PS3.4 (#2511), stands in `story-of-an-issue.md`.

Today's side is the title and what stands first below it. The facts of the new side come from the issues. For MOD1.11 I
also checked the code of `provisional/dev`.

## CK2.2 (#2524), a plan after your answer

Today: "Test branch. 35% green, 65% yellow, 0% red. CH1: Keep `nodes.go`, delete the package
`checks/trace`."

New:

> **`/se:status S` lists what has no requirement, and a gate asks for what is due**
>
> - **Today:** the status bar counts these gaps, and no command lists them. A gate does not ask for the quality
>   requirements.
> - **After:** `/se:status S` lists each test and file that names no requirement, with the repair. A gate opens only when
>   each requirement due there is done or in the backlog.
> - **Your yes:** an agent builds it. You see the result before it goes in.
> - **You decide:** nothing more. The agent decided 11 details.
> - **Since your answer:** "trc 001" is the old name of the warning for a test file that names no requirement. It fails
>   nowhere today. The parking fee is an invented program in SE's own tests, and there is only one. A
>   part that is missing
>   between two gates is no error any
>   more, as you said.

## WQ5.6 (#2597), a plan after your answer

Today: "Fix to a later package. 38% green, 63% yellow, -1% red. CH1: A line in the text box."

New:

> **You can bless a result and pass a fix on to a later issue.**
>
> - **Today:** a result is good, but one thing should be better later. You bless it and lose the
>   thought, or you send all of it back.
> - **After:** you add one line at your yes, such as `forward to #12: the list needs a search field`. The result is done,
>   and your line becomes a test that issue 12 must pass.
> - **Your yes:** an agent builds it in the cockpit. You see the result before it goes in.
> - **You decide:** nothing more. The agent decided 10 details.
> - **Since your answer:** the builder of issue 12 writes the test first. Issues without your yes come first. An
>   agent may renew your yes when only the new test is added; anything more comes back to you.

## MOD1.11 (#2759): its plan is overtaken, and a smaller one follows

Today: "Installer outside the system. 33% green, 33% yellow, 34% red. F6: Which tool did you wish for, and where does it
belong?"

New, and it waits for nobody:

> **The setup installs a module from another repository.**
>
> - **Today:** a project can list a module of another repository in its settings, and the setup does not install it.
> - **Planned:** the setup installs it, and SE starts it in that project.
> - **Dropped:** the installer as a program of its own. One `RUNME` for all projects replaces it.
> - **Your yes:** not needed now. An agent writes a new plan, and you see that plan.
> - **Since your answer:** the tests and the compiled manifests belonged to the dropped plan.

## CK5.9 (#3028), a card that never needs you

Today: "No two test homes take one port. Outcome: a story walk never fails because the home of another
test took its port."

New:

> **A check no longer fails when the work is fine.**
>
> - **Today:** now and then the check before a merge goes red although the work has no fault. PG2.1 (#2558) lost your yes
>   that way, so it comes to you once more.
> - **After:** this cause is gone.
> - **Your yes:** not needed. You would notice nothing, so it goes in when its checks are green.
