# Your story: the build of a product runs on two fronts, and in streams

Your name as a player is m11. Read /tmp/se-play/BRIEF.md first and follow it. It is the morning of a day in a team that builds a rig (a test
machine). The architecture and the plan are done. The team manages its work as issues on GitHub, with the flow tool of SE
(`.flow/flow.html`; `node .flow/flow.html help`). GitHub is a stand-in on this machine, a file: nothing goes out.

Each call: `PLAYER=m11; . /tmp/se-play/env.sh`, SE's bin folder on the PATH, `. /tmp/se-play/flow/env.sh`, then `. /tmp/se-play/flow/rig.sh`
(it makes the project the first time and goes into it). `node $FRONTS_JS start` sets the state of the morning in the stand-in; only once.
Its other words stand for what others do: `blessed` (your lead has approved the designs of the parts 15 to 19 on the page),
`pushed` (the workers of 15 to 19 have pushed), `plan` and `input <n>` print what stands in the stand-in.

You play the person and the agents. **Never run bless, send-back, park or urgent**, and press no button of the page: those acts are a person's.
`node /tmp/se-play/flow/page.js .flow/flow.html mb-89/rig` opens the page in a browser and prints what it shows; a look is fine. Leave out
the tab "Plan" of the page: it is being built anew.

What you want, with what SE and the tool tell you, in this order:
1. In the morning: how much waits for you, and what, in a session (`/se:status`, `/se:next`) and in the shell. Is it clear what to do first?
2. As the agent that builds part 9, you find that the sensor needs 24 V, and part 14 must know. Find out how, do it, and look whether
   part 14 has it and nothing else changed.
3. The designs of 15 to 19 are approved. As the integrator, find out what to start, and as a worker (two are enough) claim a part, learn
   from the tool what to do, and hand in the output (`pushed` writes the text of each as <n>.md). Give each worker an id of its own:
   `CLAUDE_CODE_SESSION_ID=session_<word>`. What waits for you then?
4. A deadline: find out how you give the project one, and where you would see whether the work fits. (Setting it for the project needs a person at a
   terminal: not played.)
5. The project has a feature F12 (a lamp) with a design D4, and a feature F3 (a pump) with a design D3. Write them as SE asks
   for documents. The person decided that F12 waits for a later release. Find out how SE records that, and what an agent
   may do of it. Then link F12 from the design of F3: what does SE say? And a link from F12's design out to F3?
6. Before the end of the day: what does SE say at a gate of the project of an item that waits for later? Look as far as you come with no approval.

Write /tmp/se-play/runs/m11.md. Each shell line that you could not have known from SE's or the tool's own words is a find.
