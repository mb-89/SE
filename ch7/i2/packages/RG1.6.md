---
id: RG1.6
title: The shell's y/N prompt
group: RG1
element: Command line
serves: [F64.b]
in: [RG1.2]
where: [se/internal/cli/confirm.go]
---
# RG1.6 The shell's y/N prompt

## What the package does

A reserved act (F64) typed in the shell runs only after a person answers `y` at a y/N prompt on a terminal. The
request then carries the proof `shell prompt` (DEC-U22). Input that does not come from a terminal (a pipe, a file,
an agent's shell tool) is refused before the prompt, so an agent cannot answer it. Other shell commands keep the
proof `typed command` and get no prompt.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| Y1 | A manifest command declares when it is a reserved act: `reserved`, a list of conditions; each maps an input to a value, or to a prefix that ends in `*`. One condition met is enough. `cfg set` declares `scope: project` and `key: guard.*`. | The condition of `contracts.cue` (`act`) does not reach `contracts.json` (it exports as null), so Go cannot read it. The manifest already holds the inputs (MF1.1). | A table in Go per request: hand-written, against DEC-3a. Ask `guard/check` first: no element answers it yet (PS3.5), and the shell would still need the prompt. |
| Y2 | A test ties each `reserved` list to the contract: for every example of the command's request, the condition is met exactly when the example `acts`. A command whose request is reserved must declare `reserved`; no other may. | The manifest copy of `act` cannot drift from the contract without a red test. | Trust the copy. |
| Y3 | `Line.Run` asks just before the hub call: after the parse, the not-built check and the hub check. The question goes to stderr: `se: <name> is a reserved act: <purpose>. Go on? [y/N]`. Only `y` or `yes` goes on. | No prompt for a command that cannot run. stdout keeps only the answer. The old `cli.Term.Confirm` reads one line and takes no answer as no. | Ask first: a "not built yet" after a `y` wastes the person's answer. |
| Y4 | stdin must be a terminal: `Line.Terminal` (the programs door's `Terminal`) says so. A pipe, a file or no stdin is refused with exit 2, before any prompt. The remedy names the terminal and the page. | The card: piped input is refused. An agent's shell tool has no terminal; `yes | se ...` must not prove a person. | Read the answer from a pipe: then any program is a person. |
| Y5 | A `n`, an empty line or end of input is a refusal, exit 2: `se: refused: the person did not confirm se <name>; ...`. Nothing is sent. | The answer form (C43): the command did not run. | Exit 0: a script would read it as done. |
| Y6 | The proof is `shell prompt` after a `y`; every other shell request keeps `typed command` (RG1.2 L6). | DEC-U22 names both. The contract example "y at the shell prompt" (of `release/confirm`) uses it. | `typed command` for the reserved act too: an agent types commands in its shell. |

## Ports and message types

The programs door's `Terminal(stdin)` (`sio.Programs`); `app` hands it to the line. The request `cfg/set` with the
proof `shell prompt`. No new hub name. `release/confirm` has no shell command (`commands: []` in contracts.json), so
nothing here sends it; see Open 2.

## Tests

In `se/internal/registry/`:

- Y1 `TestReservedIsReadStrictly` (in `manifest_test.go`): a condition that names no input of the command, and an
  empty condition, are refused with Q5; `testdata/example.yaml` carries `reserved`.

In `se/internal/cli/confirm_test.go`:

- Y2 `TestReservedActNeedsThePrompt` (card): `se cfg set k v --project --why w` on a terminal asks on stderr; `y`
  sends the ask with the proof `shell prompt`; `n` and no answer send nothing, exit 2. `se cfg set k v` (a session
  setting) asks nothing and sends `typed command`.
- Y3 `TestPipedInputIsRefused` (card): the same command with a stdin that is no terminal, even one that holds `y`,
  is refused with Q5, exit 2, and sends nothing; so is a line with no stdin.
- Y4 `TestReservedMatchesTheContracts`: each example of a request of a shell tool `acts` exactly when the tool's
  `reserved` is met; a tool has `reserved` exactly when its request is reserved.

In `se/internal/cli/line_test.go`, RG1.2's L5 `TestShellTakesTheAnswer` gives a terminal that answers `y` and
expects `shell prompt` for an example that acts.

## Red

The tests ran first against stubs: the manifest had the field `reserved` with no check, `Tool.ReservedFor` gave
false, and `Line` had `Stdin` and `Terminal` and did not use them.

- Y1 `TestReservedIsReadStrictly`: `no such input: got <nil>, want a refusal`, `empty: got <nil>, want a refusal`
  and `testdata/example.yaml has no reserved condition`.
- Y2 `TestReservedActNeedsThePrompt`: `"y\n": stderr ""; want the prompt` and `want the ask with the proof shell
  prompt`; for `n`: `the call cfg/set is not in the script of this test`, so the act ran with no prompt.
- Y3 `TestPipedInputIsRefused`: `a pipe: 2 "" "se: refused: the call cfg/set is not in the script of this test;
  ..."; want a refusal before any prompt` (and the same for no stdin and no terminal check).
- Y4 `TestReservedMatchesTheContracts` failed first for a reason in the test: `json: cannot unmarshal array into
  ... Ask.Args`. Some asks have a list as args; the test now reads the args per tool. Against the stub it then
  failed with `cfg set: the request cfg/set is reserved: true; the tool declares 0 conditions`.

After the code was in, three tests failed for the right reason and were changed: RG1.2's L5 (each reserved example
was refused, since the test gave no terminal), and RG1.4's T4 (its near misses set `--project`). The fixture
`item/manifests-built-into-se.yaml` was written again with `-update`.

Mutation check after green: with the terminal check removed, Y3 fails.

## Design output

**Built.**

- `se/internal/cli/confirm.go`: `Line.proof` gives `typed command`, or asks y/N on a terminal for a reserved act
  and gives `shell prompt`; it refuses stdin that is no terminal, and an answer that is not `y`. `ProofTyped` and
  `ProofPrompt`.
- `se/internal/cli/line.go`: the fields `Stdin` and `Terminal`; `Run` asks for the proof just before the hub call.
- `se/internal/registry/manifest.go`: the field `reserved` of a command, checked strictly (an input of the command,
  no empty condition). `registry.go`: `Tool.ReservedFor`.
- `se/internal/registry/manifests/settings.yaml`: `cfg set` declares `scope: project` and `key: guard.*`.
- `se/internal/registry/testdata/example.yaml`: a `reserved` condition. The default fixture of
  `registry/manifests` is written again.
- `se/internal/app/app.go`: the line gets the command's stdin and `x.Programs.Terminal`.
- Tests: Y1 in `registry/manifest_test.go`; Y2 to Y4 in `cli/confirm_test.go`.

`gofmt`, `go vet ./...` and `go test ./...` in `se/` pass, the old case runner included.

**Old tests changed, and why.**

| Test | Change | Why |
|---|---|---|
| `cli` `TestShellTakesTheAnswer` (RG1.2 L5) | gives a terminal that answers `y`; expects `shell prompt` for an example that acts, and the prompt on stderr | The card: a reserved act from the shell needs the prompt. |
| `cli` `TestShellCorrectsAndReports` (RG1.4 T4) | corrects `--scop session` and `sesion` | `--project` is a reserved act now; the test is about the correction. |

**Differences from the design input.** RG1 has no decision on the prompt. The card's `where` was taken. The
manifest got one field (`reserved`), which MF1.1 did not have.

**Findings for later packages.**

- PS3.5 (reserved acts): the shell now sends `shell prompt` for a reserved `cfg/set`. The guard must accept it as a
  proof of a person. Each other reserved request with a shell command must declare `reserved` in its manifest; Y4
  fails until it does.
- A package that adds a shell command for `release/confirm`, `work/bless`, `plan/bless` or `gate/verdict`: declare
  `reserved` with a condition that every ask meets (for example the required input with `*`). An unconditional
  reserved act has no form yet; see Open 3.
- RG1.7: `se ... -` reads stdin. A reserved act whose text comes from stdin is refused (stdin is then no terminal).
  The remedy is `@file`.

## Open

1. **The contract examples of a reserved `cfg/set` from the shell carry `typed command`.** With RG1.6 the shell sends
   `shell prompt` for them. The contract allows both proofs, and the kit accepts the ask. Question for the person:
   should contracts.cue change those examples to `shell prompt`? I did not change contracts.cue (brief).
2. **`release/confirm` from the shell.** Its example "y at the shell prompt" has no command and no story line.
   Provisional decision: nothing sends it here. Question for the person: is it `se release` that asks y/N after the
   release suite passes, and which package builds that?
3. **A condition for every ask.** `reserved: [{input: "*"}]` needs an input. A command with no input that is always
   reserved cannot say so. Provisional decision: none exists today. Question for the person: add `reserved: always`
   when one comes?
4. **A copy of `act` in the manifest.** Provisional decision: the manifest copies the CUE condition, and Y4 ties the
   two by the examples. The examples cover `scope: project` and `key: guard.*`, but a condition the examples do not
   exercise could drift. Question for the person: should the contract export `act` in a form Go can read?
5. **What a person would have had to decide.** The card was marked for review. A person would decide: whether a
   typed command in the shell is enough proof (Y6 says no, because an agent types in its shell); where the
   condition of a reserved act lives (Y1); and whether the prompt goes to stderr (Y3). I am medium sure of Y6:
   it tightens what the contract examples show.
