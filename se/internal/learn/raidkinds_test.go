package learn

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/testkit/faults"
)

// C09: what an entry says is what a reader of the register gets, whatever its words hold, and a register of an older SE reads the same.
// Only a row of the table is an entry, and only the front matter says the format.
func TestTheRegisterReadsAsItWasWritten(t *testing.T) {
	x, tree := project()
	if a := Raid(x, []string{"add", "risk", "A | B", "--p", "2", "--i", "4", "--tripwire", "x | y"}, "", raidGate); a.Result != "R1 added" {
		t.Fatalf("%+v", a)
	}
	reads := func(want ...string) {
		t.Helper()
		if got, err := HighRisks(tree); err != nil || !slices.Equal(got, want) {
			t.Errorf("read %q %v; want %q", got, err, want)
		}
	}
	reads("R1 A | B (P2 I4; tripwire: x | y)")
	const head = "| id | type | entry | probability | impact | tripwire | fallback | source |\n|---|---|---|---|---|---|---|---|\n"
	_ = tree.Seed(raidPath, []byte("---\nformat: raid/1\n---\n\nR9 | risk | said in a sentence | 2 | 5 | t | f | me |\n\n"+head+"| R7 | risk | Old | 2 | 5 | t | f | me |\n"))
	reads("R7 Old (P2 I5; tripwire: t)")
	if a := Raid(x, []string{"add", "risk", "New", "--p", "2", "--i", "4", "--tripwire", "z"}, "", raidGate); a.Result != "R8 added" {
		t.Errorf("after an older row: %+v", a)
	}
	reads("R7 Old (P2 I5; tripwire: t)", "R8 New (P2 I4; tripwire: z)")
	for _, text := range []string{"---\ntitle: x\n---\n\nformat: raid/1\n", "title: x\nformat: raid/1\n---\n"} {
		_ = tree.Seed(raidPath, []byte(text+head+"| R7 | risk | Old | 2 | 5 | t | f | me |\n"))
		if _, err := HighRisks(tree); err == nil {
			t.Errorf("no format in the front matter, and it reads: %q", text)
		} else if _, _, _, ok := api.AsRefusal(err); !ok {
			t.Error(err)
		}
	}
}

// C09: whatever door fails, "added" and "closed" are said only of what the register holds then.
func TestNoFalseDoneOfTheRegisterWithAFault(t *testing.T) {
	for args, want := range map[string]string{"add issue y": "| I2 | issue | y |", "close I1 --reason done": "- I1 closed "} {
		faults.Command(t, func() (sio.IO, func(cli.Answer) error) {
			x, tree := project()
			if strings.HasPrefix(args, "close") {
				Raid(x, []string{"add", "issue", "y"}, "", raidGate)
			} else { // a file has the number I1
				_ = tree.Seed("raid/I1.md", []byte("---\ntype: issue\nstate: open\n---\n\nFiled\n"))
			}
			return x, func(cli.Answer) error {
				if b, _ := tree.Read(raidPath); !strings.Contains(string(b), want) {
					return errors.New("the register does not hold it: " + string(b))
				}
				return nil
			}
		}, func(x sio.IO) cli.Answer { return Raid(x, strings.Fields(args), "", raidGate) })
	}
}
