# Replay of the learning path

**Bottom line.** An agent plays each stakeholder of SE, with only what that person knows. It walks the learning path on
the installed SE, story after story, in one home. A run with a smart and a small model shows which stories each can carry.

## 1. The path

The path is the one of [the learning path](README.md): the stories in the order in which a person meets them. Each story
starts where the one before ended: the same home, the same SE, the projects that are there by then. The file
`se/tests/stories/path.yaml` holds the order and, for each story, what the person has in hand.

The first replay walks the stories that run today: 1, 3, 2, 4, 6 and 8. Story 6 removes SE, so story 8 reads the work
without it. The other stories join when their cases run on the installed program.

## 2. The stakeholders

One file each in `stories/stakeholders/`: what they know, want, do not know, and how they speak. Each line comes from the
stories. A stakeholder never gets the column "SE does" or the section "Usage": those are what the judge looks for.

| Stakeholder | From | File |
|---|---|---|
| A developer who joins a team that uses SE | the learning path; stories 1 to 8, 10, 11, 12, 15 | [developer](stakeholders/developer.md) |
| A newcomer who found SE alone | "Start here" of the learning path | [newcomer](stakeholders/newcomer.md) |
| The colleague who develops SE | the side story 9 | with story 9 |
| The colleague who gets a page for review, and has no SE | story 15 | with story 15 |

## 3. The replay

- **The person** is an agent with no tools. It sees the screen and gives one act: a line for the shell, a sentence for the
  session, "done", or "stuck" with the reason. It is one person over the whole path, and remembers. Its goal is the story's "Want" and its column "You do".
- **SE** is the installed program in a clean home. The session is the real agent, headless.
- **The judge** is another agent. It never sees the talk: it gets the screens, the state of the projects, and the
  story's column "SE does". For each row it says met, not met or not reached, and quotes its evidence. A quote that
  stands nowhere on the screens or in the project counts as no evidence. It is asked twice: where its answers differ, the
  row is "unclear", never "met".
- **Rules** decide a row where words on the screen can (`rules` in `path.yaml`). There the judge has no say.
- **Hard checks** come first and cost nothing: SE is installed, the tool's steps are green, the push arrived, no file of
  SE is left.

A story passes when the person says "done", its hard check holds, and no row is "not met". With an "unclear" row, the story is unclear.

## 4. The two runs

The session runs once with the smart and once with the small model. The person and the judge have the same model in both
runs, so only SE's side changes. The result is a table: story, passed, rows met, where it got stuck, acts, cost.

## The newcomer

One more walk stands beside the path: `TestANewcomerStartsASession`. The newcomer has a home and a talk of their own, and only
two pages: the front page and the learning path. They get no line of `path.json`. The walk passes when SE is installed, SE's
agent is open with its line on the screen, and SE asked or proposed something. The case IT36 holds the words that must stand on
the screen. No judge is asked. It takes the variables of section 5, with its own name in place of the last one.

## 5. When it runs, and its ceiling

It runs in an overhaul only: not before a release, and not in any other retro. It has a ceiling in dollars: the run stops there and says
so. In between, the recorded walks of the same stories run for free. They prove SE's side: the hooks, the tools, the files
and the answers. They do not prove what an agent makes of SE's guidance: only a replay shows that.

To start the free walks: `SE_REAL=1 SE_AGENT=recorded se test se/tests/stories`. They play the stories 1 to 8, 15 and 16
with a stand-in for GitHub. Story 8 needs obs-document. With `SE_TRANSCRIPTS=<folder>` each walk leaves a file there with all that it showed.

To start it: `SE_REAL=1 SE_REPLAY=1 SE_REPLAY_DOLLARS=<ceiling> SE_REAL_MODEL=<session> SE_REPLAY_PEOPLE=<person and judge>
SE_TRANSCRIPTS=<folder> GOFLAGS=-timeout=90m se test se/tests/stories/replay_test.go::TestReplayTheLearningPath`. The
folder then holds the table and the words of each story.

## Where it may run

The person's agent types any line into a real shell. So it runs only in a container or another machine that may break,
never on a person's own.

## What it does not show

- The questions of Claude Code before a command: the session may run each one.
- The drawn status bar: the screen has its text, as SE's module gives it.
- The judge is an agent too. A person reads each "not met" and each "unclear".
- One run is one sample. A story that fails once is looked at by a person before it counts as a fault of SE.
