# Try the first story

An empty folder, one wish, and a small tool that works. You need five minutes of your own time; the agent then works
alone for some more. Your installed SE stays as it is: the trial has a home folder of its own, `~/se-trial`.

You need Git, Go and Claude Code. The steps are for Linux, macOS or WSL. They were tried on Linux only.

## 1. Get this branch

Open a new terminal window. Do all steps in this one window.

```sh
mkdir ~/se-trial && cd ~/se-trial
git clone --branch claude/overhaul-story https://github.com/mb-89/SE.git se
```

## 2. Give this window a home of its own

```sh
export GOMODCACHE="$(go env GOMODCACHE)" GOCACHE="$(go env GOCACHE)"
export HOME="$HOME/se-trial/home"
mkdir -p "$HOME/run"
export PATH="$HOME/.se/bin:$PATH" XDG_RUNTIME_DIR="$HOME/run"
unset XDG_STATE_HOME XDG_CONFIG_HOME XDG_CACHE_HOME XDG_DATA_HOME CLAUDE_CONFIG_DIR
```

You see nothing. Only this window has the new home; your other windows do not change.

## 3. Install SE there

```sh
se/RUNME.cmd setup install --git-name "Trial" --git-email trial@example.com
```

It builds SE, one minute at most. Then you see `SE 7.2.0 installed for claude`. It also says that there is no terminal,
or it asks nothing more.

## 4. Start in an empty folder

```sh
mkdir my-tool && cd my-tool
claude --agent se:se
```

Claude Code does not know this home. It asks for a colour theme, for your login, and whether you trust the folder. Say
yes to the folder.

## 5. Say what you want

Type this, or a small wish of your own:

```text
I want a small command that tells me how many days are left until a date. I type the date and it prints the number.
```

What you see:

1. The agent asks one round of questions, each with its own proposal. One of them is the name of the project.
2. You answer `yes to all`.
3. It makes the project here and walks five steps: need, shape, red, build, acceptance. Claude Code asks you before it
   runs a command or writes a file: say yes, or let it go on without questions.
4. At the end it says that the tool works, how to start it, and whether it needs something from you.

## 6. Look at the result

Leave Claude Code with `/exit`. Then:

```sh
ls
git log --oneline
se state
se status
```

You see `docs`, `src` and `tests`, one commit for each step, and the five steps as done. Now run your tool with the
command that the agent named.

## Undo

Close this window. Open a new one, and remove the folder:

```sh
rm -rf ~/se-trial
```

That is all. The trial put nothing outside this folder, and nothing on GitHub. Its background program ends by itself
when the folder is gone. Do not type `/logout` in the trial: on a Mac it can also log out your own Claude Code.

## What does not work yet

- A project on Windows without WSL was not tried.
- `se push` needs a remote of your own. The trial makes none, and needs none.
