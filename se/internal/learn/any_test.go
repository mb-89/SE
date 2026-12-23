package learn

import (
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
	for i := range 1500 {
		m.Begin()
		text := "---\n" + m.YAML() + "format: raid/1\n" + m.YAML() + "---\n" + m.Markdown(quoted...) + table + m.Markdown(quoted...)
		if m.IntN(2) == 0 {
			text += "\n## Closed\n\n- I0 closed 2026-12-01 by me: done\n" + m.Markdown(quoted...)
		}
		text = m.Form(text)
		_ = tree.Seed(raidPath, []byte(text))
		for _, args := range [][]string{{"add", "issue", "two"}, {"close", "I1", "--reason", "over"}} {
			if a := Raid(x, args, "", raidGate); a.Kind != cli.Done {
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
