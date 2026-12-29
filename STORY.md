**An old walk: do not follow it.** Its branch and its five small steps are gone. The issue on a walk through chapters 2 to 7 takes its place.

# Try the first story

An empty folder, one wish, and a small tool that works. It takes five to ten minutes. Your installed SE stays as it is:
the trial has a home folder of its own, `~/se-trial`.

You need Git, Go and Claude Code. The steps are for Linux, macOS or WSL. They were tried word by word on Linux only,
on a machine where Claude Code needed no login. That machine had Git 2.43, Go 1.27 and Claude Code 2.1.354.
Older ones were not tried: `git --version`, `go version` and `claude --version` show yours.

## 1. Get this branch

Open a new terminal window. Do all steps in this one window.

```sh
mkdir ~/se-trial && cd ~/se-trial
git clone --branch claude/overhaul-story https://github.com/mb-89/SE.git se
```

It fetches about 75 MB and shows how far it is. On a quick line it takes less than a minute.

## 2. Give this window a home of its own

```sh
export GOMODCACHE="$(go env GOMODCACHE)" GOCACHE="$(go env GOCACHE)"
export HOME="$HOME/se-trial/home"
mkdir -p "$HOME/run"
export PATH="$HOME/.se/bin:$PATH" XDG_RUNTIME_DIR="$HOME/run"
unset XDG_STATE_HOME XDG_CONFIG_HOME XDG_CACHE_HOME XDG_DATA_HOME CLAUDE_CONFIG_DIR
echo "$HOME"
```

The first lines print nothing. The last one prints a path that ends with `se-trial/home`.
Only this window has the new home; your other windows do
not change.

## 3. Install SE there

```sh
se/RUNME.cmd setup install --git-name "Trial" --git-email trial@example.com < /dev/null
```

It builds SE. You may see lines that start with `go: downloading`, then nothing new for up to two minutes. At the end
you see three lines:

- `Git identity saved: Trial ...`: this is the Git of the new home. Your own Git settings do not change.
- `SE 7.2.0 installed for claude`.
- `no terminal: no session started; start one with: ...`. Do not start one here: this is the wrong folder. The next step
  makes the right one.

## 4. Start in an empty folder

```sh
mkdir my-tool && cd my-tool
claude --agent se:se
```

Claude Code does not know this home, so it asks what it asks each new user:

1. The text style, light or dark: press Enter to take the marked one.
2. Your login, if this machine needs one: log in as you always do.
3. Its security notes: press Enter.
4. Whether you trust the folder. "No, exit" is marked: press the arrow key down to "Yes, I trust this folder", then
   Enter.

You then see an input line. Above it is SE's status bar. Its first line has `SE7` and seven letters with `??`. Its second
line has `STATE` and `no project here yet: say what you want to build`. The `??` are right: the letters count notes and
findings, and there is no project to count in. The `[?]` at the right asks SE a question about itself.
You do not need `[+]`, `[-]` or the hints of Claude Code itself around the bar.

## 5. Say what you want

Type this and press Enter, or type a small wish of your own:

```text
I want a small command that tells me how many days are left until a date. I type the date and it prints the number.
```

From now on Claude Code itself stops and asks before most commands of the agent. There are five to ten such questions,
the first one maybe at once. `1. Yes` is marked each time: press Enter. A long command shows only a part of
itself. Claude Code may add a note such as `Parser skipped input`: it cannot check a part of the command. In this
trial such notes are normal. If you do not want a command, choose `No` and say why.

While the agent works, a line above the input line moves and counts the seconds. A box with a question stands in the
place of the input line: then it waits for you. With no box and no moving line, it is done.

What you see from the agent:

1. One round of questions, each with its own proposal. One of them is the name of the project.
2. Type `yes to all` and press Enter. A grey text in the input line, such as `yes`, is only a hint of Claude Code: type
   over it, here and later.
3. It makes the project here and works through need, shape, red, build and acceptance. It may do two of them in one
   command, or one of them again. You may see only `Ran 5 shell commands`, with no name of a step. In "red" the tests
   must fail, so `1 failed` in such a line is right. The agent repairs any other failure itself.
4. At the end it says that the tool works, how to start it, and "Nothing is needed from you."

This takes one to five minutes, with your answers. The agent may show a command that puts the tool on your PATH. Do not
run it in the trial.

## 6. Look at the result

Type `/exit` and press Enter to leave Claude Code. It prints how to resume the session; you do not need that. Stay in
this folder and type:

```sh
ls
git log --oneline
se state
se status
```

If Git shows its list in a pager, press `q`. You see:

- `ls`: the folders `docs`, `src` and `tests`, the settings file `se.yaml`, and maybe a `README.md` or others.
- `git log`: one commit for the new project and at least one for each of the five steps.
- `se state`: a line that starts with `green: need, shape, red, build, acceptance`. The rest of it asks nothing of you.
- `se status`: the name of the project and the counts. `E 0 C 0` says that there is no error. `Q ?` and `S ?` stay: they
  count things that a small project does not have. `W` counts warnings, such as a sentence that is too long. One or two
  are normal, and `se findings --open` shows them.

Now run your tool with the command that the agent named. The agent chose its language, such as Python or Go. If your
machine does not have it, start `claude --agent se:se` here again and say so.

## Undo

Close this window. Open a new one, and remove the folder:

```sh
rm -rf ~/se-trial
```

It prints nothing when it is done. SE put nothing outside this folder, and nothing on GitHub. Go keeps the packages it
fetched in its usual cache, as for each Go program. SE's background program ends by itself when the folder is gone.
To see it, wait a minute and type this. It prints nothing. If it prints a number, wait and type it again:

```sh
pgrep -f se-trial
```

Do not type `/logout` in the trial: on a Mac it may also log out your own Claude Code. That was not tried.

## What does not work yet

- Windows without WSL was not tried.
- `se push` needs a remote of your own. The trial makes none, and needs none.
