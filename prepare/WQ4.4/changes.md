# WQ4.4 (#2902): what changes in the design, and why

**Bottom line.** The gap is real. PS3.5 reads which branch a push writes, and reads no text that goes out. The older build of
WQ4.4 lets a text from a command or a pipe out unread, and reads nothing of PowerShell. The new text refuses what the guard
cannot read, by the owner's words. Two questions stay open: OP3 and OP4.

Nothing is written on #2902. The base of `design.md` is its body of 2026-12-22T22:51:51Z.

## The owner's words

#2512 (PS3.5), line OP1, 24 December 2026, 08:40 UTC, <https://github.com/mb-89/SE/issues/2512#issuecomment-8026890616>:

> Is there a way to pre-resolve stuff before the guard? If so, do. If not, stuff that's set to block needs to block these, err and warn and lower not

They stand on PS3.5, not on #2902. The guard has the levels `block`, `warn` and `off`, and none with the name `err`. The new text
reads the words as: only `block` refuses.

## What the doors do today

PS3.5 is `cb7046b76` (pull request #3027). The older build is `32e295b5a`; the head of its branch is `b02aaf7b8`. The two columns
say whether the build reads what goes out. A test with the fake Git and fake files gave each answer that has the mark (t). The push
held a commit with a private term. Nothing was sent.

| Door | PS3.5 | Older build | Where it shows |
| --- | --- | --- | --- |
| The commits of a plain `git push origin work` | not covered (t) | covered (t) | PS3.5 has no call of the private check in `se/internal/guard/`. |
| A branch from a command, `git push origin "$(cat b)"` | the word: refused, as it may be the release branch (t). The commits: not covered | partly: it reads all branches in its place (t), so a tag or a commit on no branch stays unread | PS3.5: `se/internal/process/guards/line/read.go:101`, `:126`. Older: `se/internal/process/guards/line/send.go:72` |
| `git push origin work/$B` | passes (t) | partly, as above (t) | PS3.5: `could` in `se/internal/process/guards/line/match.go:141` |
| The branch from `$(git branch --show-current)` | put in, then passes (t) | covered (t) | PS3.5: `se/internal/process/guards/line/read.go:335`, `:344` |
| A remote from a command | refused, as it may be `--force` (t) | refused (t) | Older: `se/internal/process/guards/line/send.go:78` |
| Text from a command, `--body "$(cat body.md)"`, `gh api -f body="$(...)"` | not covered (t) | **not covered (t)** | Older: `se/internal/guard/send.go:119` gives the check a text with the unknown part taken as clean |
| Text from a pipe or `< FILE`, `--body-file -`, `-F body=@-`, `--input -` | not covered (t) | **not covered (t)** | PS3.5: `se/internal/process/guards/shell/card.go:36`, `:44` looks only for a card. Older: `se/internal/guard/send.go:115` reads the line in place of the input |
| `echo "TEXT" \| gh ... --body-file -` | not covered (t) | covered, as the text stands in the line (t) | the same lines |
| Text from a file, `--body-file body.md` | not covered (t) | covered (t) | Older: `se/internal/guard/send.go:129` |
| A file that is not there yet, or named by a variable | not covered (t) | refused (t) | Older: `se/internal/guard/send.go:133` |
| A file that the same line writes anew before the send | not covered, read from the code | **not covered (t, on `b02aaf7b8`)**: it reads the old text | Older: `se/internal/guard/send.go:129` |
| `node flow.html push 7 card.md` | not covered (t) | covered (t); **from a command or a pipe not covered (t)** | Older: `se/internal/process/guards/line/send.go:133` |
| PowerShell: `git push`, `gh` | **not covered (t)**. Fixed patterns such as `--force` are refused (t). `git push origin $B` passes there, and is refused in bash (t) | **not covered (t)** | PS3.5: `se/internal/guard/place.go:30`, `:35`. Older: `se/internal/guard/send.go:69` |
| `mcp__flow__push` | **not covered (t)** | covered (t), but a file that the guard cannot open passes (t) | PS3.5: `se/internal/agent/doors/hook.go:27` to `:31` do not pass on its field `file`. Older: `se/internal/guard/send.go:63` |
| A GitHub tool, server `github` | not covered (t) | covered (t) | PS3.5: `se/internal/agent/doors/hook.go:39` |
| A GitHub tool of a connector or a plugin | not covered (t) | **not covered (t)** | Older: `se/internal/private/tool.go:18` knows only the names `github` and `flow` |
| A script (`bash push.sh`), `curl` | not covered (t) | not covered (t) | The design leaves this way open and says so. |
| `$X push` | passes with a warning (t) | refused by `shell.unparsed`, which main still has at `block` (t) | PS3.5: `se/internal/process/module.yaml:154` |

- `mcp__flow__push` runs no `git push` in the code that I read: it writes through GitHub's API. `mcp__flow__claim` does run one in a
  cloud session, with the hooks off (`pushDoor` in `.flow/flow.html`). It sends the blessed text, which is on the issue already.
- Not found out: how a real PowerShell session behaves. The tests gave the guard the call of the tool `PowerShell`.
- Not found out: what an agent gets in each real tool call. A call with no verdict in time passes with no check
  (`unchecked` in `se/internal/agent/bridgehead/bridgehead.go`). The design names this as trap 3 of D3. It happened to one call of
  this session.

## What differs from the present body

| Place | Change | Why |
| --- | --- | --- |
| Front matter, `blocked_by` | `#2512` added | The new design uses parts of PS3.5. |
| Front matter, `refs` | A line on #2512 | The same. |
| Versions | Row v6 | The new version. |
| Overview, after the paragraph on your own `git push` | A new paragraph: SE reads the text where it stands, or refuses the send | A person sees this refusal. |
| Overview, "Two ways stay open" | "or a script that an agent starts" added | The test shows it; the old text named only a program such as `curl`. |
| O2 | `TestUnreadTextRefused`, `TestKnownTextIsRead`, `TestPowerShellSendChecked` added | The checks of the gap. |
| Design, the doors, the line on an agent's tool | "and the file that the call names" added | `mcp__flow__push` sends a file, not a text. |
| Design, new part "A text that the guard cannot read" | The owner's words, the two steps, and the list of what counts as not read | This closes the gap. |
| Design, new part "What comes from PS3.5" | The parts that this issue uses and does not build | See below. |
| Design, new part "PowerShell" | The same two steps for PowerShell | Neither build reads a send there. |
| Design, "The guard" | The tools of GitHub are known by their own name too | A connector has another server name. |
| Design, "A project without SE" | The two steps hold there too, with a pointer to OP3 | The builder needs one answer until the owner gives theirs. |
| Design, tests | One new line with six tests | The checks of the gap. |
| D1 | The parts of PS3.5 named | They are interfaces that this issue uses. |
| D3 | Traps 9 to 12 | Four faults that the older build has or can have. |
| Choices | CH9 to CH13 | CH9 and CH12 follow the owner's words. CH10, CH11 and CH13 are mine. |
| Open points | OP3 and OP4 | The owner's words do not settle them. OP1 and OP2 were used before (CH6, CH7). |
| Bottom line of the Design | Two sentences added | The new rule, and the two questions. |

All other lines are as they were.

## What WQ4.4 takes from PS3.5

- the variables of the line and the environment, the current branch, and the mark of an unknown part;
- the rule that a finding on an unknown word holds only at `block` (`se/internal/guard/verdict.go:186`);
- the rule `github.graphql`, in an SE project;
- the warning of `shell.unparsed` for a program that cannot be read.

PS3.5 gives nothing for the texts, for files and pipes, for the private check, for projects without SE, or for PowerShell beyond
its fixed patterns. WQ4.4 builds these.

## Does the older build still fit?

As a base, yes; as it is, no. These parts fit: `HostOf`, `Public`, `Send`, `Outgoing`, `se push`, `se release`, the reading of a plain
file and of the se-flow tool. The head `b02aaf7b8` is the better base: it adds the check for made-up names, which the design asks for
(CH8) and `32e295b5a` does not have.

These parts have to change:

- a text from a command or from a pipe, and a file that the line writes, have to be refused or read;
- a branch that is unknown has to be refused, where the build reads all branches;
- PowerShell and the other names of the GitHub tools are new.

A trial merge of either commit has conflicts: 10 files against main and 11 against PS3.5, among them `line/read.go` and, against PS3.5, `verdict.go`.
Also, `cli.Refuse` and `cli.Fail` now take a registered error ID, so `se/internal/land/send.go` does not compile as it is.

## What stays open

- OP3: is a text that the guard cannot read refused in a project without SE too? Proposal: yes.
- OP4: is a send refused when another program ran before it in the same line? Proposal: no.
- Not changed, for the integrator to know: `se pre-push` lets a push go on with "unchecked" when it cannot read the commits. #2510
  says so, and the owner's words are on the guard.

## What the flow tool says

`mcp__flow__check` on `design.md` names two problems: the front matter fields `group` and `in` do nothing, and should go. The present
body has the same two. They are left, for they are not part of the gap; a hand-in may refuse them.

`mcp__flow__check` with the card 2902 gives no answer on the text: "no move "push" from wait-input". The card has to be back in the
design first.
