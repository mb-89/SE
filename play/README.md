# The play rig

**Not for main or dev.** Fresh players walk a story with an installed SE, against stand-ins. Nothing leaves the machine.

1. `sh play/setup.sh provisional/dev` from the top of this branch makes `/tmp/se-play` (or `$PLAY`), with the SE of that branch to install. At its end it
   looks whether curl, git, gh, node and Python are refused. A line with OPEN: do not play.
2. Write a card, as `card-build-day.md`: the name of the player, what they want, what they leave out.
3. Start a player: a fresh agent that reads `BRIEF.md` and its card, and nothing else. It writes `runs/<name>.md`.

| File | What it is |
|---|---|
| `BRIEF.md` | The rules of each player |
| `env.sh` | A clean home for `$PLAYER`, with no network |
| `session.py` | A session with no model: it fires the hooks of SE and calls its tools. The player speaks for both sides |
| `colleague.js` | A colleague with only a browser, who comments on a file |
| `github.sh`, `rig.sh` | After `env.sh`: GitHub is a file, and the project rig with the flow tool stands ready |
| `seed.js` | The issues: `node /tmp/se-play/flow/seed.js 11=design 12=commented 13=sent-back 14=blessed 15=output` |
| `flow/fronts.js` in the rig | A longer day of the same project, from the story tests: `start`, `blessed`, `pushed`, `plan` |

## What to know

- The network is refused by a dead proxy, and in node at the socket. A program that takes no proxy variable is not held by it.
- One home has one session at a time (`~/.session.json`). A worker of the flow gets its own `CLAUDE_CODE_SESSION_ID`, or a player of its own.
- The session tools of the cloud are a stand-in too (`flow/sessions.js`): they note who is started and start nobody.
- No status bar shows. The documents need obs in `/tmp/obsx`; without it SE says that obs is missing.
- What needs a person at a terminal (a project setting, a release, a bless) is not played.
- After a run stop the hub of the player: `pkill -f "^/tmp/se-play/[a-z0-9]+/\.se/bin/se"`.
