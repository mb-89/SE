---
id: RG1.7
title: Long text from a file
group: RG1
element: Command line
serves: [Q3.a]
in: [RG1.2]
where: [se/internal/cli/input.go]
---
# RG1.7 Long text from a file

## What the package does

Every shell command with a text input takes that text from a file or from standard input (DEC-U28). The word
`@<path>` gives the file's text; the word `-` gives standard input. Then no long text goes through a quoted shell
argument. The generated parser does it for every command (RG1.2 finding: "@file and - go in Parse"); no command
has code of its own for it.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| F1 | A word is read from a source only when it is the whole value of a text input with no `values`: the word after a text flag, or the only word of a text positional. `@<path>` reads the file, `-` reads stdin, `@@...` is the text `@...`. | DEC-U28 and the RG1.2 finding. A word among other words of the last positional (`se note see @anna`) stays text. | A flag `--<input>-file` per input: a second name for each input. Read `@` anywhere: a note that starts with a mention would read a file. |
| F2 | One trailing line break of the text is dropped (`\n` or `\r\n`). The rest stays as it is, inner line breaks too. | A file and `echo ... |` end with a line break that is not part of the text. | Trim all blanks: a text may need its blank lines. |
| F3 | Standard input is read once. A second `-` in one command is refused. A `-` with no stdin is refused. A file that cannot be read is refused, with the path. Each refusal has Q5. | Stdin can be read only once. | Give the second `-` the empty text: the person loses text silently. |
| F4 | The file is read through the files door (`sio.Files.Read`) at the path the command gives, from the working folder (`IO.Path`). `cli.Input` holds `Stdin` and `ReadFile`; `app` gives them. | Only door modules meet the disk (the brief). A relative path is the person's, from where they typed. | `os.ReadFile` in `cli`: a test would need the disk. |
| F5 | `se <name> -h` lists, under the inputs, one line: `a text input takes @<file> or - (stdin)`, when the command has a text input. | The person must find the route the guard of SH1 names as remedy. | Only in the docs. |
| F6 | The MCP tools do not read `@` or `-`. | An agent's arguments are JSON; no shell quotes them. DEC-U28 is about shell commands. | Read files for the agent too: the agent could make SE read any file it names. |

## Ports and message types

The files door (`sio.Files.Read`) and the command's stdin. No hub name is new. The request carries the text, not the
path.

## Tests

In `se/internal/cli/input_test.go`:

- I1 `TestEveryTextInputTakesAFileAndStdin` (card, DEC-U28): for each shell command and each of its text inputs with
  no `values`, the word `@<file>` gives the file's text and `-` gives stdin, with the other required inputs given.
- I2 `TestFileAndStdinRules`: one trailing line break goes; `@@x` is `@x`; a word among other words stays text; a
  value of an input with `values` is not read; a second `-`, a `-` with no stdin and a missing file are refused with
  Q5.
- I3 `TestShellSendsTheFileText`: `se note @note.md` on the fake hub sends `notes/add` with the file's text, and
  `se note -` with stdin's text.
- I4 `TestHelpNamesTheRoute`: `se note -h` names `@<file>` and `-`; `se status -h` (no text input) does not.

## Red

The tests ran first against a stub: `cli.Input.Parse` called `ParseCorrected`, and `Help` had no route line.

- I1 `TestEveryTextInputTakesAFileAndStdin`: `se note, text from @long.md: @long.md <nil>` and `se note, text from -:
  - <nil>`, and the same for each of the 8 text inputs of 6 commands (`benchmark history`, `cfg get`, `cfg set`
  with 3, `help`, `new`, `note`).
- I2 `TestFileAndStdinRules`: `se note @f: "@f" <nil>; want "b\n"`, `se note @@f: "@@f"`, `se cfg set k v --why -:
  "-"`, and `kit: want a refusal ..., got no refusal` four times. Two cases passed on the stub, as they must: a word
  among words, and a value of an input with values.
- I3 `TestShellSendsTheFileText`: `se note @note.md: 0 "...": want notes/add with the text` (and for `-`).
- I4 `TestHelpNamesTheRoute`: `se note -h: ... want the route @<file> or -`.

After the code was in, I2 failed for a reason in the words: the causes said "standard input", and the test looks for
`stdin`. The causes now say "standard input (stdin)".

## Design output

**Built.**

- `se/internal/cli/input.go`: `Input` (`Stdin`, `ReadFile`) with `Parse`; `text` reads `@<path>`, `-` and `@@`;
  `chomp` drops one trailing line break.
- `se/internal/cli/line.go`: the parser is `parse(t, words, src)`; `ParseCorrected` calls it with no source, and
  `Line.Run` with the line's stdin and `ReadFile`. The field `ReadFile`. `Help` adds the route line for a command
  with a text input.
- `se/internal/app/app.go`: `ReadFile` reads through the files door, from the working folder (`x.Path`).
- `se/internal/cli/input_test.go`: I1 to I4.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old case runner included. On the built binary,
`se note @/tmp/.../n.md` reads the file and reaches "not built yet"; `se note @gone.md` is refused with the path,
exit 2.

**Differences from the design input.** RG1 has no decision on long text; DEC-U28 and the RG1.2 finding gave the
form. The card's `where` was taken.

**Findings for later packages.**

- SH1 (the shell guard of DEC-U28): its remedy can name `@<file>` and `-`; `se <name> -h` shows both.
- The files door reads only its areas (the repository, the temp folder, the install, the home folder). A file
  elsewhere is refused with the door's cause. That is the door's rule, not this package's.
- A reserved act cannot take its `--why` from `-`: stdin is then no terminal, and RG1.6 refuses it. `@<file>` works.
- `se new @name.txt` reads a project name from a file. The card says "every command with a text argument", so it is
  allowed; a name is short, so it does no harm.

## Open

1. **`@` and `-` only as the whole value.** Provisional decision: F1. A word `@x` among other words of a note stays
   text, and `@@` escapes a leading `@`. Question for the person: is `@@` right, or should a note that starts with
   `@` need quotes?
2. **The agent's tools read no file (F6).** Question for the person: confirm that DEC-U28 is about shell commands
   only.
3. **What a person would have had to decide.** The card was marked for review. The choices were the word forms
   (`@file`, `-`, `@@`), the trailing line break (F2) and F6. RG1.2's finding and DEC-U28 gave most of it. I am
   highly sure of the form and medium sure of `@@`.
