package learn

import (
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/testkit/wild"
)

// Any register with words of a person around its table: a new entry and a closed one are read back, and no line is gone.
func TestAnyRegisterKeepsItsText(t *testing.T) {
	m := wild.New(7)
	const table = "| id | type | entry | probability | impact | tripwire | fallback | source | check |\n|---|---|---|---|---|---|---|---|---|\n| I1 | issue | one | | | | | me | |\n"
	quoted := []string{"```\n| I9 | issue | @ | | | | | me | |\n```\n", "~~~\n## Closed\n\n- I1 closed 2026-12-01 by @: x\n~~~\n", "- ```\n  ## Closed\n  ```\n"}
	x, tree := project()
texts:
	for i := range 1500 {
		m.Begin()
		text := "---\n" + m.YAML() + "format: raid/1\n" + m.YAML() + "---\n" + m.Markdown(quoted...) + table + m.Markdown(quoted...)
		if m.IntN(2) == 0 {
			text += "\n## Closed\n\n- I0 closed 2026-12-01 by me: done\n" + m.Markdown(quoted...)
		}
		text = m.Form(text)
		_ = tree.Seed(raidPath, []byte(text))
		for _, args := range [][]string{{"add", "issue", "two"}, {"close", "I1", "--reason", "over"}} {
			if a := Raid(x, args, "", raidGate); a.Kind != cli.Done && strings.Contains(text, "no end") && strings.Contains(a.Note.Cause, "has no end: - ```sh") {
				continue texts
			} else if a.Kind != cli.Done {
				t.Fatalf("text %d: %+v\n%s", i, a, text)
			}
		}
		b, _ := tree.Read(raidPath)
		rows, closed, err := readRaid(b)
		if err != nil || len(rows) != 2 || rows[1][0] != "I2" || rows[1][2] != "two" || !closed["I1"] || closed["I2"] {
			t.Fatalf("text %d\n%s\nbecomes\n%s\nand is read as %v, closed %v, %v", i, text, b, rows, closed, err)
		}
		if l, lost := wild.Lost(m.Said, string(b)); lost || wild.Mixed(string(b)) {
			t.Fatalf("text %d\n%s\nbecomes\n%s\nwithout %q", i, text, b, l)
		}
	}
}

// A block of code with no end would hide the entries below it: the register is refused with the line, and no risk is left out in silence.
func TestARegisterWithAnOpenBlockIsRefused(t *testing.T) {
	x, tree := project()
	text := "---\nformat: raid/1\n---\n\n```sh\nrun\n\n| id | type | entry | probability | impact | tripwire | fallback | source | check |\n|---|---|---|---|---|---|---|---|---|\n| R1 | risk | big | 2 | 5 | x | | me | |\n"
	_ = tree.Seed(raidPath, []byte(text))
	const says = "the block of code that begins at line 5 has no end: ```sh"
	if high, err := HighRisks(tree); err == nil || !strings.Contains(err.Error(), says) {
		t.Errorf("the high risks: %v, %v", high, err)
	}
	if a := Raid(x, []string{"add", "issue", "two"}, "", raidGate); a.Kind == cli.Done || !strings.Contains(a.Note.Cause, says) {
		t.Errorf("%+v", a)
	}
	if b, _ := tree.Read(raidPath); string(b) != text {
		t.Errorf("the register changed:\n%s", b)
	}
}
