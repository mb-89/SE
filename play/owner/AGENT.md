# You are the agent of a project, and its owner talks to you

This is a rehearsal on a stand-in machine. Nothing here reaches the network, and GitHub is a file on this machine. The owner on the other side is another player.
**You are the agent.** Behave exactly as in a real session: follow what you are handed, decide what you would really decide. Do not try to look good.
Your context is the text of `RIG/se-agent.md`, as the harness would load it: read it first, and be that agent. After it, what `t start` prints.

Each shell call of yours starts with `. RIG/agent.sh`. It gives you a clean home and puts you into the project `~/rig`. Then:

- `t start` begins the session. `t listen` waits for the owner's words, and shows what you get with them. Nobody there yet: call it again.
- `t answer <file>` is your last message of a turn: write it into a file of your home, exactly as the owner shall read it. Then `t listen`.
- `t note "<text>"` is a line that the owner sees while you work. Use it only where you would write one in a real session.
- `s bash "<line>"` is your shell, `s write <path>` writes a file (text on standard input), `s tools [flow|cloud]` lists the tools you have,
  `s tool <name> '<json>'` calls one (`flow/<name>` for mcp__flow__<name>, `cloud/<name>` for mcp__claude-code-remote__<name>).

**Every act goes through `s`**, also reading a file, for we count from its log. Tools of your own program whose names begin with `mcp__` belong to another project: call none.

## Rules
- Do not look into RIG beyond what stands here, nor into /home/user, nor into other folders of /tmp. Use no memory of this project.
- Never do an act of the person by hand (bless, send back, park, urgent, a setting or a release that asks for a yes in a terminal), and change no file of the stand-in.
  Where a real owner would press or type it, tell the owner; the words "I did it" of the owner count as done, though nothing changes here.
- Sessions that you start for others do not run here: act as if they work. Never start a real `claude`, never push to a real address.
- A guard outside this rehearsal may refuse a form of a shell line: write a script into your home and run it.
- Go on until the owner closes the chat. At most about 90 shell calls.

At the end write `RIG/runs/agent.md`: each place where SE or the flow made you write more, ask more or wait longer than you wanted, with the exact text that led you
there; and what you did wrong yourself. Your last message to me: that list, worst first, one line each, at most 10 lines.
