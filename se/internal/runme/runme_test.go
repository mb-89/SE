package runme

import (
	"bytes"
	"maps"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/harness"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// F8.g: the help of showcase installs nothing. The test looks at the machine too, not only at the text: with the fault,
// a second call printed only the help. The word alone installs SE, so the look can see an install.
func TestShowcaseHelpInstallsNothing(t *testing.T) {
	for _, c := range []struct {
		words    []string
		installs bool
		says     string
	}{
		{[]string{"showcase", "-h"}, false, "usage: se showcase"},
		{[]string{"showcase", "--help"}, false, "usage: se showcase"},
		{[]string{"showcase"}, true, ""},
		{[]string{"version"}, false, releases.This()}, // every other word is a command of se
	} {
		fs := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners),
			Local: resolve.BuiltinTable().Local, Install: "/h/.se", Home: "/h", Repo: "/w"})
		p, o, g := programs.NewFake(), osdoor.NewFake("linux"), vcs.NewFake(fs)
		p.TeachProgram("claude", func([]string, string) sio.Result { return sio.Result{} })
		o.Teach("apt", sio.Result{})
		ck := clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
		o.Clock = ck
		had := maps.Clone(o.Installed)
		var out, errs bytes.Buffer
		code := Run(c.words, strings.NewReader(""), &out, &errs, doorset.IO{Files: fs, VCS: g, Identity: g, Programs: p, OS: o,
			Clock: ck, Harness: harness.NewFake(nil), Releases: releases.NewFake(nil, nil), Home: "/h", Install: "/h/.se"})
		var home []string
		for _, dir := range []string{"/h", "/h/.se", "/h/.claude"} {
			names, _ := fs.List(dir)
			home = append(home, names...)
		}
		if !c.installs && (code != 0 || !strings.HasPrefix(out.String(), c.says) || errs.Len() != 0) {
			t.Errorf("%v: exit %d, %q, %q; want %q", c.words, code, out.String(), errs.String(), c.says)
		}
		if installed := len(home) != 0 || !maps.Equal(had, o.Installed); installed != c.installs {
			t.Errorf("%v: installed %v, want %v; the home holds %v, the packages are %v", c.words, installed, c.installs,
				home, o.Installed)
		}
	}
}
