# Fewer modules know the gate and the readers of the sentinel

A user notices nothing. A change in these folders reached 23.8 % of SE, and reaches 12.9 % now.

- **`checks` no longer imports the reader of lines.** `LineTakes` and `Views` get the files that a line takes, as lists, and not the whole reading. The part
  of the sentinel works the lists out. `checks.Taken` is a type of its own with the three fields that were used.
- **`learn` no longer imports the reader of the shell.** `IsScript` stands in `learn/retro`. The sentinel never used it.
- **`land` and `install` no longer import the gate.** What they need is one question: does the real door have this ability? It stands in
  `gate/behind`, 20 lines. `testsel` asks for the number of the refusal with `msg.Is`.
- **`work` gets its doors handed in.** `cmd/se/modules.go` opens them through the gate, with the same manifest, and hands them to `work.Part`.
- **The harm** of the old imports: a new method of a door, or a new form of a shell line, had to be tried against 30 % of SE.
- **The one rule:** a module takes the value that it needs, and not the package that makes it.
- **The gate names its Git door and does not embed it.** A new method of the port that nobody put behind the gate no longer compiles. Before, only
  a test found it.
- **What is lost:** nothing.
- **Test that is red with its old text:** `TestEachMethodOfADoorAsksTheGate` lists the free methods of a door. `Behind` is one more, for Git and the system. It asks
  the gate and gives its answer as `false`. The case stands in the same test. `tests/modules/testdata/between.yaml` is one line shorter, and two
  rows of `tests/silent.md` name one place where they named two and three.
- **How it comes back:** each point alone, by the import and the function of the start.
