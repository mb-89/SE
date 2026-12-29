Provisional SMALL2: tests, pushes and releases

What the person sees: small choices on when tests run and how a push or a release goes on. Nothing here needs an answer; each says what a no would change.

Provisional decisions:
- SE sends at a gate only what it would send at any other time, after the same checks; instead of a way of its own for gates; why: nothing should get out through a gate that is stopped elsewhere; if no: a gate sends the work whatever the checks say
- SE waits one minute for a server on the web that sends nothing, ten minutes for any other, and thirty for a push; instead of waiting without end; why: a push can run tests of the project on its way, and those take time; if no: you name other times
- Tests that made a link to a file before this was an error only give a warning; instead of an error that stops the push; why: a project with old tests of this kind can go on; if no: each of these old tests stops the push until somebody repairs it
- When SE cannot read which files belong to the project, it runs no tests and tells you; instead of testing only what it finds; why: tests would be left out, and nobody would know; if no: SE tests what it finds, and some tests can be missing
- A run of all tests does not repeat a missing measurement, only a release does; instead of repeating it at both; why: such a run also repeats no other test that is still valid; if no: a run of all tests takes about a minute longer
- SE tries five times, then it stops, brings nothing in, and says that you should wait until the others are done; instead of going on without an end; why: each try runs the tests again, and the flow stops after five too; if no: name another number
- When a file in your folder changes while SE tests, SE stops and tells you first; instead of testing again at once; why: else you would not notice what became of that change; if no: SE goes on, and tells you only at the end
- A step stays open when its test command was wrong and no test ran; instead of counting that as failed tests; why: a wrong command passed for four failed tests in a trial; if no: a wrong command can again pass for failed tests
- When a step is marked as done, SE runs its tests again; instead of taking the word for it; why: steps were accepted whose tests had never run; if no: a step can count as done with no test behind it
- A release takes the main branch from the server when that one is newer; instead of the main branch on your computer; why: the newest work would be missing in the release; if no: work that is only on the server can be left out
- One good run of your test command counts for all your tests; instead of running each test file once more; why: that command is meant to run them all; if no: each test file runs once more before it counts
- A run in which SE saw no test counts for nothing; instead of trusting that the command ended well; why: a command can end well and test nothing; if no: a run without any test can count as passed

Theme Smaller decisions of agents: SMALL2
