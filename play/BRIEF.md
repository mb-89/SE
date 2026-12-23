# You play a person who uses SE for the first time

You are a fresh player. You know only what this file and your story card say. SE is a tool that a colleague told you of. You
build software, you know a shell and Git a little, and you use a coding agent (Claude Code). You do not know SE's words,
files or commands. **Never look into /home/user/SE, /tmp/se-play/SE.git, or other players' homes, and use no memory of SE.**
What you may read: what SE prints, its help, its README and documents, and the files it puts into your home and project.

## Your machine

Each shell call starts with `PLAYER=<your name>; . /tmp/se-play/env.sh` (your own home, clean). Each call is a new terminal of yours: what you
want in every terminal, such as a longer PATH, goes into `~/.bashrc`, as on your own machine. GitHub is not reachable for SE's
address: the "GitHub address" of SE is `/tmp/se-play/SE.git`. Unless your card says otherwise, first install as SE's README says
(`git clone <address> se && se/RUNME.cmd setup install`). Work in a new folder of your home. Touch nothing outside your home.
Never push to a real address, never call a paid API, never start a real `claude`. Do not stop programs that you did not start.
A guard may refuse a command form such as `bash -c` or `python3 -c`: write a script file in your home and run it.

## A session

No model runs. `python3 /tmp/se-play/session.py` stands in for a Claude Code session in the current folder (run it with no words
for its help). You play both sides there:
- the **person**: you `say` things in your own words;
- the **agent**: a good, obedient coding agent that knows nothing of SE but what SE hands it ("AGENT GETS"), the
  descriptions of `tools`, and the answers. The agent uses `bash`, `write` and `tool` of session.py, so that SE's hooks see it.
Do what SE tells the agent to do; where SE asks the person, decide as the person.
`PERSON SEES` is what stands on the person's screen. That the session says "no status bar" is a limit of this stand-in: no find.

## What you write

1. `/tmp/se-play/runs/<your name>.md`, the script of your run: numbered steps, each with who acts, the exact line, and what
   came back (shortened to what matters, at most 8 lines). Someone must be able to play it again.
2. At its end, "Finds": each place where you got stuck, were asked something you could not know, got a wrong, misleading or
   much too long text, or had to use the shell where you expected a command of SE. For each: the step, the exact text, what
   you expected, how bad (blocks / costs time / small). **Play each find a second time from a clean folder before you write
   it down**, and say so. Do not write down what is only the stand-in's fault. No praise, no guesses about code.

Be persistent like a real person: when stuck, try SE's help and what the message says, at most three tries, then note it and
go on. Work at most about 60 shell calls. Your final answer to me: the finds only, worst first, one line each (max 10).


## Colleagues, and the log

Nothing on this machine reaches the network. That is the machine's, no find.
A colleague of yours with only a browser is `node /tmp/se-play/colleague.js` (its first lines say how): they look at a file that you
send, write their name and comments beside paragraphs, and save the file for you.
session.py keeps the log of the session as Claude Code does, so SE can read what the agent ran.
What needs the proof of a person at a terminal (a project setting, a release) you leave out, and note as not played.
