package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/msg"
	"se/internal/registry"
	"se/internal/testkit/fakehub"
)

// The tests of RG1.4 in the shell: the generated parser corrects a near miss and reports it.

// levels gives a registry with the tool "level set", whose input --level takes on or off.
func levels(t *testing.T) *registry.Registry {
	t.Helper()
	r, err := registry.New([]*registry.Manifest{{Element: "test", Commands: []registry.Command{{
		Name: "level set", Purpose: "set a level", Request: "cfg/set",
		Places: map[string]string{registry.PlaceShell: "sets it", registry.PlaceTool: "sets it"},
		Inputs: []registry.Input{{Name: "level", Type: "text", Help: "the level", Values: []string{"on", "off"}, Required: true}},
	}}}})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// T4 (card): a near-miss flag and value run corrected, and stderr reports each correction; a two-way miss is
// refused, exit 2, with both readings.
func TestShellCorrectsAndReports(t *testing.T) {
	reg := tools(t)
	for _, c := range []struct {
		words  []string
		report string
	}{
		{[]string{"cfg", "set", "k", "v", "--scop", "session"}, "se: corrected: --scop -> --scope\n"},
		{[]string{"cfg", "set", "k", "v", "--scope", "sesion"}, "se: corrected: --scope sesion -> session\n"},
	} {
		h := fakehub.New(t, "shell")
		reply, _ := sample(t, "settings")
		h.Script(fakehub.Call{Name: "cfg/set", Reply: reply})
		l := cli.Line{Tools: reg, Hub: h.Hub(), Answered: func(string) bool { return true }}
		code, out, errs := run(l, c.words...)
		h.Done()
		line := strings.Join(c.words, " ")
		if code != 0 || errs != c.report || out == "" {
			t.Errorf("se %s: %d %q %q; want the answer and the report %q", line, code, out, errs, c.report)
			continue
		}
		var sent msg.Request
		if err := json.Unmarshal(h.Made()[0].Ask, &sent); err != nil || sent.Args["scope"] != "session" {
			t.Errorf("se %s: sent %s, want scope session", line, h.Made()[0].Ask)
		}
	}
	tool, _ := levels(t).Get("level set")
	args, fixes, err := cli.ParseCorrected(tool, []string{"--levle", "of"})
	if err == nil || len(fixes) != 0 || args != nil {
		t.Fatalf("--levle of: %v %v %v; want a refusal", args, fixes, err)
	}
	code, out, errs := run(cli.Line{Tools: levels(t)}, "level", "set", "--level", "of")
	if code != 2 || out != "" || !strings.HasPrefix(errs, "se: refused: ") || !strings.Contains(errs, "on") ||
		!strings.Contains(errs, "off") {
		t.Errorf("se level set --level of: %d %q %q; want a refusal that names on and off", code, out, errs)
	}
}
