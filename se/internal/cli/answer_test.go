package cli

import (
	"strings"
	"testing"
)

// Finding 12 of the wave 1 review: every answer line is one line, also when the cause holds git's text.
func TestOneLine(t *testing.T) {
	for _, c := range []struct{ cause, want string }{
		{"cannot check out main (error: Your local changes to the following files would be overwritten by checkout:\n\tch6/contracts.json\nPlease commit your changes or stash them before you switch branches.\nAborting)",
			"cannot check out main (error: Your local changes to the following files would be overwritten by checkout:"},
		{"\n \nfatal: no branch\nmore\n", "fatal: no branch"},
		{"one line", "one line"},
	} {
		for _, a := range []Answer{Refuse(c.cause, "r\nmore"), Fail(c.cause, "r\nmore"), Result("ok").Warn(c.cause, "r\nmore")} {
			var out, errs strings.Builder
			a.Write("x", &out, &errs)
			if e := errs.String(); e != "se: "+[]string{"", "refused", "critical"}[a.Kind]+": "+c.want+"; remedy: r\n" && a.Kind != Done ||
				a.Kind == Done && e != "se: warning: "+c.want+"; remedy: r\n" {
				t.Errorf("%q", e)
			}
		}
	}
}
