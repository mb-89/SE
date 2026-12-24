---
id: WQ4.4
template: work-item
template_version: 2
group: WQ4
in: ["PS3.3"]
kind: feature
element: Version control
serves: ["F54.d", "Q8"]
blocked_by: ["#2510", "#2512"]
where: ["se/internal/private/", "se/internal/land/", "se/internal/guard/", "se/internal/process/", "se/internal/agent/doors/hook.go", "se/internal/app/", "se/internal/io/vcs/", "se/internal/learn/module.yaml", se/internal/learn/retro.go, se/internal/io/io.go, se/internal/msg/kit/fixtures/, se/internal/settings/testdata/, se/internal/testkit/faults/, se/cmd/se/]
refs: ["#2389, the old issue it ports", "#2510 PS3.3: the hook that sees a push by hand", "#2512 PS3.5: the guard puts in what it knows and refuses a word that it cannot read", "se/internal/private/public.go: the public list, ported from the old public check"]
guidance: [work agent, Go code, RULES.md]
design_api: true
design_trivial: false
implementation_api: true
implementation_trivial: false
estimate_min: 180
---
# WQ4.4 A push to a public host is always checked

## Versions

| Version | Date | Event | By | What changed |
| --- | --- | --- | --- | --- |
| v1 | 2026-12-21 | Port |  | Ported from the old issue #2389 into the work item template: only the public-host part; the foreign-repository part is PS4.2's. |
| v2 | 2026-12-21 | Design |  | Added the Design: a host rule and a send check in the private check, run by the push and the forge door, with two open points for the guard and SE's own push wiring. |
| v3 | 2026-12-22 | Design | session:session_01HPuFoJJtg1f3XuzLBcnzPz | Rewritten for the code of today: the check runs in `se push`, in `se release` and in the guard of an agent's calls, so both old open points are answered. |
| v4 | 2026-12-22 | Fix | session:session_01HPuFoJJtg1f3XuzLBcnzPz | Put right against the spike of work/WQ4.4: made-up names pass, an agent's push is read up to 1 MB, and the tests have their names. |
| v5 | 2026-12-22 | Fix | session:session_01HPuFoJJtg1f3XuzLBcnzPz | Put right against the spike: `se pre-push` reads your own `git push` where you switched it on, and its test has its place. The branch work/PS3.3 holds #2510 and this issue together. |
| v6 | 2026-12-24 | Design | session:session_01HPuFoJ1vChcHRmVtz8zNim | A text that the guard cannot read no longer goes out: the guard puts in what it can know, and refuses the rest. PowerShell and each name of the GitHub tools are read too. It builds on PS3.5 (#2512). |

## Overview

Outcome: each push, pull request, issue and comment to a public host is read by the private check before it leaves the
computer, from SE and from an agent.

A public host is a place that everybody can read, such as github.com. SE has a private check. It finds passwords, email
addresses, folder names with a person's name, and the words of your own private list. Today it reads only the notes and
the retro report. A commit, a pull request or a comment goes out with no check.

After this change the check reads each of them first: a push by an agent, `se push`, `se release`, a pull request, an issue
and a comment. This holds in each project, also in one that does not use SE.

What you would notice: a send with something private in it stops. The message says where it is and what kind it is, for
example "commit 1a2b3c4, notes/a.md line 12: private-term". It never shows the private text itself. A send that is clean
goes out unchanged. An agent that commits and pushes in one line gets a refusal: it has to push in a second call, because SE
must see the commit first. A very big push by an agent (more than 1 MB of new text) is refused too: it pushes fewer commits
at once, or you push it yourself. Your own `git push` in an SE project is read too, on each
branch and tag, in each clone where you typed `se pre-push --on` once (#2510). Until then it goes out as today.

An agent often takes a text from another place: from a command, from a pipe, or from a file. SE reads it there when it can,
as in `gh issue comment 7 --body "$(cat note.md)"`. When it cannot, as in `--body "$(./report.sh)"`, it refuses the send.
The agent then writes the text to a file and sends that file in a second call. This holds in bash and in PowerShell.

Made-up names stop nothing: an address at `example.org`, a folder of one letter, a password that is code. A test, its data and an
example may hold invented names too. There only a real form of a key, a random token, a term of your private list and the name
of your own home folder stop the send. The price: a real address of somebody in a test file goes out.

You can name a host as not public in your private list, for example a server of your own. A send to that host gets no
check. You can also switch off one kind of finding there, such as `email-address`. The list lies outside each repository, so
no project file names such a host.

Two ways stay open. SE cannot know each program that can send, such as `curl`, or a script that an agent starts. And SE does not run where you type into a web
page, or where a worker runs on a computer of GitHub.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| O1 | Is it one thing? | yes | | "Check each send to a public host before it leaves." |
| O2 | Which checks show it is done? | yes | | New: `TestForeignPushToPublicHostRefused`: in a project without SE, a push to a public host with a seeded private term is refused (F54.d). New: `TestPushToPrivateHostNotChecked`: the same push to a host that the list names goes out with no check (F54.d). New: `TestUnreadTextRefused`, `TestKnownTextIsRead` and `TestPowerShellSendChecked`: a text that the guard cannot read is refused, and one that it can find is read, in both shells (F54.d). New: `TestCommentToPublicHostRefused` and `TestCreateSendsAsGiven`: a pull request, an issue and a comment are checked, and a clean text goes as it is (F54.d). New: `TestSeededWorkRefusedByPush` and `TestSeededWorkRefusedByRelease`: `se push` and `se release` refuse too (F54.d). Inspection: no tracked file names a host that is not public (Q8). |
| O3 | Do the run flags follow the criteria? | yes | | Both phases run without a session: the owner decided the rule ("Every push to a public host keeps the check, unchanged"). Neither is trivial: the push changes, and a person sees the refusal. |

Bottom line: each door that sends to a public host asks the private check first, and a hit stops the send.

## Design

**One rule in one place.** It stands in `se/internal/private/`, as three functions with no I/O:

- `HostOf(url)` gives the host of a Git address or a web address, in lower case, without user, password and port. A folder
  on this computer gives no host.
- `(*List).Public(host)` is false for no host, for a host that a line `host:<expression>` of the private list matches, and
  for a host that a term of the list matches. Each other host is public.
- `(*List).Send(url, texts)` reads each text when the host is public. A match counts only when it can be real
  (`se/internal/private/invented.go`). What takes private data out of a report stays as strict as today. A text has a place (`commit 1a2b3c4 a.md:12`,
  `comment`) and a body. A hit refuses the whole send. The refusal names the count, and for each hit the place, the line,
  the column and the label: at most 20, then the number of the others. It never holds the text it found. The remedy: take
  it out (for a commit: write the commit anew), write a neutral example such as `user` or `example.org`, or add a line to
  the private list: `host:<expression>` when the host is not public, `off:<label>` (it exists) when that kind of finding is
  no secret for you.

**What a push sends.** The version control port gets one new call, `Outgoing(remote, ref, most, wanted)`. `most` limits the text, and
`wanted` says for which address the commits are read. It gives the address that Git
would push to, and each commit that the remote does not have yet. A commit comes with its message, its author and the lines
it adds, each with file and line number. It runs one `git log -p` without the commits of that remote. For a host that is not
public nothing is read.

**The doors.**

- `se push`, in `se/internal/land/dev.go` and `work.go`, through `kept` in `send.go` (new). It reads the commits it is about to
  push.
- `se release`, in `se/internal/land/release.go`. It reads the commits, the record and the message of the tag.
- The publishing of a release to a Git branch calls the same `Send` when #2541 builds it.
- An agent's `git push`, in the guard, rule `private.send`. It reads the commits of each branch and tag that it
  pushes.
- An agent's `gh`, in the guard, rule `private.send`. It reads title and body of `gh issue` and `gh pr` (create, edit,
  comment, review), of `gh release create`, and of `gh api`.
- An agent's se-flow, in the guard, rule `private.send`. It reads the file and each text that it gives to `node
  flow.html`.
- An agent's tool for GitHub or se-flow, in the guard, rule `private.send`. It reads each text in the call, and the file that
  the call names, as `file` of `mcp__flow__push`.
- `git push` by a person in an SE project, in `se pre-push` of #2510. It reads the commits it is about to push. #2510 asks
  the Checks module only for the default branch and the release branch; the private check runs for each branch and tag. It
  runs in the command itself, so it needs no hub. A delete sends nothing. When SE cannot read the commits, the push goes on
  with the line "unchecked", as #2510 says. The hook is off until a person switches it on in the clone.

**A text that the guard cannot read.** The owner settled it for the guard on PS3.5 (#2512, line OP1, 24 December 2026, 08:40
UTC): "Is there a way to pre-resolve stuff before the guard? If so, do. If not, stuff that's set to block needs to block these, err and warn and lower not"

So the guard does two steps for each word, text and file of a send to a public host.

1. It puts in what it can know, and it runs no command for that. PS3.5 gives the variables of the line and of the environment,
   and the current branch. New here is a text that stands in a file or in the line:
   - `$(cat FILE)`, `$(< FILE)`, `<(cat FILE)`, `cat FILE |` and `< FILE`: the guard reads the file.
   - `echo TEXT |`, `printf TEXT |` with no format, `<<< TEXT` and a here-document: the guard reads the text. A here-document
     with an open delimiter and a `$` or a backtick in it counts as not read.
   - In PowerShell `(Get-Content FILE)`, `Get-Content FILE |` and a string or a literal here-string before the pipe.
2. What it still cannot read is refused by `private.send` when the rule is at `block`. At `warn` or `off` the guard says nothing
   of it. The refusal names the option or the word, never a text. The remedy: write the text to a file, then send the file in a
   second call.

These count as not read:

- a text with a part that is still unknown, also when the rest of it is clean;
- the standard input from any other command, and the words that `xargs` adds;
- a file that is not there, that the guard cannot open, or that the same line writes before the send;
- a remote, a branch, a tag or a commit of a push that is still unknown, also in part, as in `work/$B`;
- a file named by a tool of se-flow that the guard cannot open.

An unknown host counts as public. A send to a host that is not public passes as before.

**What comes from PS3.5 (#2512).** This issue does not build these parts again. It uses the variables, the branch that stands
for the commands that print it, and the mark of an unknown part, all in `se/internal/process/guards/line/`. It uses the split of
the verdicts: a finding on an unknown word holds only for a rule at `block` (`Check` in `se/internal/guard/verdict.go`). It uses the
rule `github.graphql`, so in an SE project no GraphQL call gets as far as this check. PS3.5 reads no text of a send: that part is all here.

**PowerShell.** PS3.5 reads the words of a PowerShell line for its fixed patterns, and not for a branch or a file. Here the guard
takes the commands `git`, `gh` and `node` of such a line from the same reader, `shell.Runs`, with the folder that `FromPwsh` gives.
Then both shells have the same two steps.

**The guard.** The rule `private.send` is new in `se/internal/process/module.yaml`, at `block`, with the setting
`guard.private.send`. The guard reads the texts of a `gh` command and the refs of a push in
`se/internal/process/guards/line/send.go` (new). A new small
table names the tools that send: the servers `github` and `flow`, and by the name of the tool each writing tool of GitHub, such as
`add_issue_comment`, for a connector or a plugin gives its server another name. For these tools `se/internal/agent/doors/hook.go` passes
the input of the call on; it passes nothing of it today. The host of `gh` is the one of `--hostname`, `-R` or `GH_HOST`,
else the one of the remote.

**A project without SE.** `Element.Foreign` in `se/internal/guard/place.go` judges only writes today. It judges sends too,
and nothing else. The two steps for a text that it cannot read hold there too (OP3). A refusal there cannot be switched off by a setting, because such a project has none. The private list
can change it.

**An email address of an author.** Each commit holds one, and Git shows it to everybody. So the author line, `Co-Authored-By`
and `Signed-off-by` are read for the terms of your private list only, not for each email address.

**Tests**, written first:

- `se/internal/private/`: `TestHostOf`, `TestPublicHost`, `TestSendRefusesSeeded` (F54.d; the refusal does not hold the
  term), `TestSendToPrivateHost` (F54.d), `TestAuthorEmailPasses`, `TestInventedPassesASend`, `TestTestFilesReadMildly`,
  `TestMadeUpNamesOfATestPass`, `TestRealStopsASend` and `TestEachKindOfSecretStops`.
- `se/internal/io/vcs/`, with the real Git and the fake, in the contract test of the port: the push address, the commits the remote lacks,
  the added lines with file and number, and only the solved lines of a merge.
- `se/internal/guard/`: `TestForeignPushToPublicHostRefused`, `TestPushToPrivateHostNotChecked`,
  `TestOnlyOutgoingLinesChecked`, `TestSeededMessageAndAuthor`, `TestCommentToPublicHostRefused`, `TestCreateSendsAsGiven`,
  `TestFlowTextChecked`, `TestCommitAndPushInOneLine` (all F54.d).
- `se/internal/guard/`, for the text that the guard cannot read (all F54.d): `TestUnreadTextRefused` (a table: each form that counts
  as not read, for `gh`, `gh api`, se-flow and a push; at `warn` and at `off` no word of it), `TestKnownTextIsRead` (each form of
  step 1, with a seeded term refused and a clean text passed), `TestPowerShellSendChecked`, `TestFlowFileNotReadRefused`,
  `TestGitHubToolOfAnyServerChecked` and `TestUnreadTextToPrivateHostPasses`.
- `se/internal/land/`: `TestSeededWorkRefusedByPush` and `TestSeededWorkRefusedByRelease` (F54.d; the remote is unchanged).
- `se/internal/land/prepush_test.go` (it comes with #2510): `TestSeededPushByHandRefused` (F54.d), for a branch and for the
  message of a tag.

| ID | Question | Met | ! | Evidence |
| --- | --- | --- | --- | --- |
| D1 | Are all interfaces named? | yes | | From PS3.5 (#2512): `line.Read` with the current branch, and the findings that hold only at `block`. `HostOf`, `Public` and `Send` in `se/internal/private/private.go`; `Outgoing` of `VersionControl` (`se/internal/io/io.go`); the line `host:` of the private list; the settings `private.list` and `guard.private.send`; `guard/check`, whose field `args` holds the input of a sending tool. |
| D2 | Does it change a contract? | yes | | `VersionControl` gets `Outgoing`. The private list gets the line `host:`. The message `action` keeps its fields. |
| D3 | Which traps could sink the implementation? | yes | | (1) A foreign project whose old files name its own host was refused for each push in the past: only the lines that a push adds are read, and a host in the list gets no check. (2) An agent often commits and pushes in one line. The commit does not exist when the guard looks. Such a line to a public host is refused with the remedy: commit first, then push in a second call. (3) A hook has 2 seconds, and a call with no verdict in time goes through. So the guard reads at most 1 MB of added lines, and none where the host is not public, and refuses a bigger push with the remedy to push fewer commits at once, to use `se push`, which has no limit, or to let a person push it in a terminal. (4) The push address can differ from the fetch address: ask Git for the push address. (5) A merge that hides lines: the combined diff shows the solved ones. (6) A remote with no known commits gives the whole history, so all of it is read. (7) The guard passes the input of a sending tool to the hub: the log must not keep it. (8) A broken private list refuses the send and names the line of the list, never its text. (9) An unknown part looks like an empty clean text: each text keeps the mark, and a text with the mark is never given to `Send`. (10) The line changes a file before it sends it, so the guard reads the old text: a file that the line writes counts as not read. (11) A tool reads a relative path from its own folder, which may not be that of the call: a file that the guard cannot open there is refused. (12) The reader of the older build takes the whole line for the standard input. That holds only for a here-document. |
| D4 | Will the implementation be trivial? | no | | A new call to Git, a new rule for all projects, and six doors. |
| D5 | Can the implementation run in an API session? | yes | | It needs nothing from the owner. |
| D7 | Does the module state only things about itself? | yes | | The private check states what is private and which host is public. Each door asks it. The help of `private.list` in `se/internal/learn/module.yaml` names the line `host:`. |

### Choices

| ID | Choice | Instead of | Why |
| --- | --- | --- | --- |
| CH1 | A hit stops the send. | SE takes the private text out and sends the rest. | A commit cannot be changed on the way. The writer decides what the text should say. For a field report the check still takes it out, as today (F54.d). |
| CH2 | The guard and SE's own pushes ask the check. | The door to GitHub in `se/internal/io/forge/` asks it. | No program of SE uses that door today. If one does later, it calls the same `Send`. |
| CH3 | The guard reads the known ways to send: Git, `gh`, se-flow and the tools for GitHub. | It reads each program that can reach the network. | No reader of a command line can know them all. A plain `curl` stays open, and this text says so. |
| CH4 | The function `List.Terms`, which nothing uses, goes. | It waits for a user. | The new check needs no count of the terms. |
| CH5 | se-flow is checked where an agent starts it. | se-flow gets a check of its own here. | The text that a worker hands in goes through `node flow.html push`, or through the tool of se-flow, and the guard reads both. A page in the browser and a job on GitHub do not run SE, so a check there can only stand in se-flow, in its own repository. |
| CH6 | OP1: The guard reads what an agent sends: `git push`, `gh`, se-flow and the tools for GitHub, also in a project without SE. | An issue of its own for the guard. | Without the guard only SE's own pushes are read. It is the rule `private.send` of this issue, and no setting of a foreign project switches it off. |
| CH7 | OP2: `se push` and `se release` ask the check themselves. | A version control port that checks each push. | They know which commits they send, and `Outgoing` gives them. The Python runner that the old point names is gone; a run of se-flow on GitHub has no SE, and this text says so. |
| CH8 | A match that cannot be real passes, and a test may hold made-up names. | Each match stops the send. | Of 753 commits of SE, 24 were stopped, each for an invented name. Now none is. A guard that stops for nothing gets switched off. |
| CH9 | The guard puts in what it can know, and refuses a text that it still cannot read. | The text goes out unread, as in the build of the branch. | The owner's words on PS3.5 (#2512, OP1), quoted in the Design. |
| CH10 | The guard runs no command to learn a text. It only reads the files that `cat` or `Get-Content` names. | It runs the command first and reads what comes out. | A command can change something, can give another text the second time, and a hook has 2 seconds. |
| CH11 | A branch that is unknown in part, as `work/$B`, is refused in a push to a public host. | The guard reads all branches, as the older build does. | The word may also be a tag or a commit that is on no branch. PS3.5 lets `work/$B` pass, for it asks only for the release branch. |
| CH12 | A line whose program the guard cannot read, as `$X push`, runs with the warning of PS3.5. | `private.send` refuses it. | The owner on PS3.5 (#2512, CH1): "Nothin can hide in warnings forever, so warm is sufficient". |
| CH13 | A tool of GitHub is known by its own name also when its server has another name. | Only the server `github` is read. | In a cloud session the connector has a number as its name, so no text of it would be read. |

### Open points

| ID | Point | Problem | Needs | Why not you | Proposal | Disposition |
| --- | --- | --- | --- | --- | --- | --- |
| OP3 | A text that the guard cannot read, in a project without SE. | Such a project has no settings, so nobody can lower the rule there. Each agent of yours in each such project gets the refusal. The owner's words speak of rules that are set to block, and do not name this case. | decision | The owner chooses: refuse it there too or let it pass there with a warning. | Refuse it there too, as the check refuses a private text there. | |
| OP4 | Another program runs before the send in the same line, as in `python report.py && gh issue create --body-file out.md`. | The program may write the file anew after the guard has read it. The guard sees this only when the line itself names the write, as in `> out.md`. | decision | The owner chooses: let it pass or refuse each send that stands after a program that the guard does not know. | Let it pass, and read the file as it is before the call. A refusal would stop much ordinary work. | |

Bottom line: one function decides what may leave, and each door that sends to a public host asks it first. What the guard cannot read does not go out. Two questions are the owner's: OP3 and OP4.

---
_Generated by [Claude Code](https://claude.ai/code)_
