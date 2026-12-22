# Try the first story

An empty folder, one wish, and a small tool that works. You need five minutes of your own time; the agent then works
alone for some more. Your installed SE stays as it is: the trial has a home folder of its own, `~/se-trial`.

You need Git, Go and Claude Code. The steps are for Linux, macOS or WSL. They were tried word
by word on Linux only, on a machine where Claude Code needed no login.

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
se/RUNME.cmd setup install --git-name "Trial" --git-email trial@example.com < /dev/null
```

It builds SE, two minutes at most. Then you see `SE 7.2.0 installed for claude`, and `no terminal: no session started`.
That is right: the `< /dev/null` keeps the setup from starting the agent here, in the wrong folder.

## 4. Start in an empty folder

```sh
mkdir my-tool && cd my-tool
claude --agent se:se
```

Claude Code does not know this home. It asks for a colour theme and for your login, shows its security notes, and asks
whether you trust the folder. The marked answer there is "No, exit": choose "Yes, I trust this folder".

Below the input line you then see SE's status bar: `SE7`, the counts, and `no project here yet: say what you want to
build`.

## 5. Say what you want

Type this, or a small wish of your own:

```text
I want a small command that tells me how many days are left until a date. I type the date and it prints the number.
```

What you see:

1. The agent asks one round of questions, each with its own proposal. One of them is the name of the project.
2. You answer `yes to all`.
3. It makes the project here and walks five steps: need, shape, red, build, acceptance. Claude Code itself asks you
   before it runs a command: choose `1. Yes` each time. In the try there were about ten such questions.
4. At the end it says that the tool works, how to start it, and "Nothing is needed from you." In the try this took
   about one minute.

The agent may offer a command that puts the tool on your PATH. Say no in the trial.

## 6. Look at the result

Leave Claude Code with `/exit`. Then:

```sh
ls
git log --oneline
se state
se status
```

If Git shows its list in a pager, press `q`. You see `docs`, `src` and `tests`, one commit for each step, and
`green: need, shape, red, build, acceptance`. Now run your tool with the command that the agent named.

## Undo

Close this window. Open a new one, and remove the folder:

```sh
rm -rf ~/se-trial
```

That is all. SE put nothing outside this folder, and nothing on GitHub. Go keeps the packages it fetched in its usual
cache, as for each Go program. SE's background program ends by itself when the folder is gone.

Do not type `/logout` in the trial: on a Mac it may also log out your own Claude Code. That was not tried.

## What does not work yet

- Windows without WSL was not tried.
- `se push` needs a remote of your own. The trial makes none, and needs none.
