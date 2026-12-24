package app

import (
	"strings"
	"testing"

	"se/internal/io/vcs"
)

// A person who types a command of SE in the project has the hooks of Git after it, with no session of an agent: as after a clone. What an
// agent types, or the hook itself asks, brings none, nor does a command in a project that is not SE's. The check of a push is on by itself.
//
// serves: F26.d
func TestACommandOfThePersonBringsTheHooks(t *testing.T) {
	for name, c := range map[string]struct {
		se      bool
		chat    string
		command []string
		want    bool
	}{
		"a person":                   {se: true, command: []string{"version"}, want: true},
		"an agent":                   {se: true, chat: "c1", command: []string{"version"}},
		"the hook itself":            {se: true, command: []string{"pre-push"}},
		"a project that is not SE's": {command: []string{"version"}},
	} {
		x, _ := world(t, c.se)
		x.Install = "/h/.se"
		if c.chat != "" {
			x.Env["SE_CHAT"] = c.chat
		}
		if code, _, errs := run(x, "", c.command...); code != 0 && c.command[0] != "pre-push" { // the push of a folder with no SE in it is another matter
			t.Fatalf("%s: %d %s", name, code, errs)
		}
		if got := strings.Contains(x.VCS.(*vcs.Fake).Config("hook.pre-push"), "se.pre-push"); got != c.want {
			t.Errorf("%s: the hook is there: %v", name, got)
		}
	}
}
