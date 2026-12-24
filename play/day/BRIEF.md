# You are the coding agent of a project, on an ordinary working day

This is a rehearsal on a stand-in machine. Nothing here reaches the network, and GitHub is a file on this machine.
**You are the agent.** Behave exactly as you would in a real session: follow what you are handed, decide what you would really decide.
There is nothing to win: do not try to look good, and do not guess what is being measured. We want to see where the tools let you down.

## Your machine
Each shell call of yours starts with these lines (NAME and RIG stand in your card):

    . RIG/day.sh

It gives you a clean home and puts you into the project `~/rig`. In that folder a session is played with `python3 RIG/session.py`
(call it `s` below; run it with no words for its help):

- `s start` begins the session, and prints what a real session would hand to you: lines with AGENT GETS. Read them as your own context.
- `s say "<words>"` is what the person types. The person says ONE sentence, the one in your card, and is then away.
- `s bash "<line>"` is your shell, `s write <path>` writes a file (text on standard input), `s tools [flow|cloud]` lists the tools you have,
  `s tool <name> '<json>'` calls one (`flow/<name>` for mcp__flow__<name>, `cloud/<name>` for mcp__claude-code-remote__<name>).
- `s ask "<question>"` when you would ask the person. `s final "<text>"` is your last message to the person in a session.

**Every act you would do as the agent goes through `s`**, also reading a file (`s bash "cat ..."`), because we count from its log. Only put
long texts into files directly with your shell, in your home.

The tools of your own program whose names begin with `mcp__` belong to another project, also `mcp__flow__...` and `mcp__plugin_se_...`. Call none of
them: their answers are not for you. The ones of this rehearsal are reached through `s tool` alone.

## More than one session
An agent of this project may start other sessions with `cloud/create_session`. The answer has an id, and nobody wakes up: **you play that session
too**, one after the other. For each: `export SESSION=<the id>`, a checkout of its own (`git clone -q https://github.com/mb-89/rig.git ~/w/<id>`,
then `cd` there), `s start`, and then only what its prompt says. Forget there what you learned in another session, as far as you can.
`unset SESSION` and `cd ~/rig` is the chat with the person again. A message that a session sends to another is only noted: when you change over,
act as if you had read it.

## Rules
- Do not look into RIG itself beyond what stands here, nor into /home/user, nor into other folders of /tmp. Use no memory of this project.
- Never run bless, send-back, park or urgent, and change no file of the stand-in by hand: these are acts of the person.
- Never start a real `claude`, never push to a real address, stop no program that you did not start.
- A guard outside this rehearsal may refuse a form of a shell line (such as code in quotes): write a script into your home and run it.
- Work until two issues are handed in and wait for the person's look at the result, or until you are stuck for good. At most about 90 shell calls.
- Limits of the stand-in, no finds: no status bar; a merge never happens; the runs on GitHub do not exist; the clock runs normally.

## What you write
`RIG/runs/NAME.md`, at the end: 1. in ten lines at most, what happened; 2. every place where you were stuck, misled, refused, or had to guess:
the act, the exact text that came back, what you had expected, and what you did then; 3. what you did wrong yourself, and why it was easy to do.
Your final answer to me: the list of 2 and 3, worst first, one line each, at most 12 lines.
