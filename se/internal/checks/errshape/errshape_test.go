package errshape

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// head begins each planted file: eight lines.
const head = "package plant\n\nimport (\n\t\"errors\"\n\t\"se/internal/cli\"\n\t\"se/internal/errid\"\n\t\"se/internal/msg\"\n)\n"

// found gives the places of the planted file p as "line: cause".
func found(p, src string, doors map[string]Door) []string {
	var out []string
	for _, x := range Find(p, []byte(src), Project{Registered: func(name string) bool { return name == "HubPortTaken" }, Doors: doors}) {
		if x.Remedy == "" {
			x.Cause += ", no remedy"
		}
		out = append(out, fmt.Sprintf("%d: %s", x.Line, x.Cause))
	}
	return out
}

// ER1.6: what the compiler cannot see of an error out of the shape gives one finding at its line.
func TestAnErrorOutOfTheShape(t *testing.T) {
	const (
		byHand    = "a refusal made by hand can lack its ID"
		noRemedy  = "the error has no remedy"
		none      = "the error has the remedy none without its why"
		noID      = "the error has no ID"
		new       = "no module registers the error errid.HubNew"
		bare      = "the answer is a Go error with no ID"
		answer    = "func answer(ask msg.Message) ([]msg.Message, error) { "
		door      = "func refuse(cause string, id errid.ID, remedy string) error { return msg.Refuse(id, cause, \"e\", remedy) }\n"
		noRemedyD = "func gone(id errid.ID) error { return msg.Refuse(id, \"c\", \"e\", \"r\") }\n"
	)
	for name, c := range map[string]struct{ code, want string }{
		"whole":                      {`var a = msg.Refuse(errid.HubPortTaken, "c", "e", "r")`, ""},
		"by hand":                    {`var a = &msg.Refusal{Cause: "c", Remedy: "r"}`, "9: " + byHand},
		"by hand in a list":          {`var a = []*msg.Refusal{{Cause: "c"}}`, "9: " + byHand},
		"a list of whole ones":       {`var a = []*msg.Refusal{msg.Refuse(errid.HubPortTaken, "c", "e", "r")}`, ""},
		"read from a message":        {"func f() { var r msg.Refusal; _ = r }", ""},
		"nobody registers it":        {`var a = cli.Refuse(errid.HubNew, "c", "r")`, "9: " + new},
		"nil for the ID":             {`var a = cli.Fail(nil, "c", "r")`, "9: " + noID},
		"nil and no remedy":          {`var a = cli.RefuseAll(nil, "stop", " ", nil)`, "9: " + noID + "|9: " + noRemedy},
		"an ID by hand":              {`var a = cli.Fail(errid.Read("x"), "c", "r")`, "9: no module registers the error errid.Read"},
		"no remedy":                  {`var a = msg.Refuse(errid.HubPortTaken, "c", "e", "")`, "9: " + noRemedy},
		"none":                       {`var a = cli.Refuse(errid.HubPortTaken, "c", "none")`, "9: " + none},
		"none: with no why":          {`var a = cli.Refuse(errid.HubPortTaken, "c", "none: ")`, "9: " + none},
		"none with its why":          {`var a = cli.Refuse(errid.HubPortTaken, "c", "none: the remote refused")`, ""},
		"a remedy from elsewhere":    {`func f(r string) { cli.Refuse(errid.HubPortTaken, "c", r) }`, ""},
		"another Refuse":             {`var a = other.Refuse("", "c", "")`, ""},
		"a door":                     {door + `var a = refuse("c", errid.HubPortTaken, "")`, "10: " + noRemedy},
		"a door with its own remedy": {noRemedyD + `var a = gone(errid.HubPortTaken)`, ""},
		"a closure": {"func f() {\n\tno := func(id errid.ID, remedy string) cli.Answer { return cli.Refuse(id, \"c\", remedy) }\n\tno(errid.HubPortTaken, \"\")\n}",
			"11: " + noRemedy},
		"a bare answer":          {answer + `return nil, errors.New("c") }`, "9: " + bare},
		"a passed on answer":     {answer + `return nil, err }`, ""},
		"a bare error elsewhere": {`func f() (int, error) { return 0, errors.New("c") }`, ""},
	} {
		if got := strings.Join(found("internal/plant/p.go", head+c.code+"\n", nil), "|"); got != c.want {
			t.Errorf("%s: %q; want %q", name, got, c.want)
		}
	}
	// The door is in another file of the package, and the file with the call imports nothing.
	doors := Doors("internal/plant/p.go", []byte(head+door))
	if got := found("internal/plant/q.go", "package plant\n\nvar a = refuse(\"c\", id, \"\")\n", doors); !slices.Equal(got, []string{"3: " + noRemedy}) {
		t.Errorf("a door of another file: %q", got)
	}
	// msg makes them, and a package cli of another project is none of SE's.
	if got := found("se/internal/msg/p.go", "package msg\n\nvar a = Refusal{}\n", nil); got != nil {
		t.Errorf("in msg: %q", got)
	}
	if got := found("app/cli/p.go", "package cli\n\nvar a = Refuse(\"\", \"c\", \"\")\n", nil); got != nil {
		t.Errorf("another project: %q", got)
	}
}
