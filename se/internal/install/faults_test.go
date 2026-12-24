package install

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/testkit/faults"
)

var token = regexp.MustCompile(`\b[0-9a-f]{64}\b`)

// Whatever call of a door fails during a setup command, the person reads it, and the same command again leaves the
// machine as a run with no fault does.
func TestSetupWithAFault(t *testing.T) {
	setup := func(args ...string) func(x doorset.IO) cli.Answer {
		return func(x doorset.IO) cli.Answer { a, _ := run(x, "", args...); return a }
	}
	install := setup("install")
	for name, c := range map[string]struct {
		given   func(x doorset.IO)
		command func(x doorset.IO) cli.Answer
	}{
		"install":     {func(doorset.IO) {}, install},
		"remove git":  {func(x doorset.IO) { install(x) }, setup("remove", "git")},
		"install git": {func(x doorset.IO) { install(x); setup("remove", "git")(x) }, setup("install", "git")},
		"remove all":  {func(x doorset.IO) { install(x) }, setup("remove", "--all")},
		"repair": {func(x doorset.IO) {
			install(x)
			_ = x.Files.Write("/h/.se/"+Program(x, "se"), []byte("half"), filerules.Installer)
			if err := unregister(x, "claude"); err != nil {
				t.Fatal(err)
			}
		}, setup("repair")},
	} {
		t.Run(name, func(t *testing.T) {
			state := func(x doorset.IO) map[string]string {
				ps, err := x.OS.Packages()
				if err != nil {
					t.Fatal(err)
				}
				out := maps.Clone(ps)
				for p, b := range x.Files.(*fakefiles.Fake).Snapshot() {
					out[p] = string(b)
				}
				for p, text := range out { // each installation makes a token of its own, and git may have been there before
					out[p] = strings.ReplaceAll(token.ReplaceAllString(text, "<token>"), ",\n   \"before\": true", "")
				}
				return out
			}
			good, _ := machine(t)
			c.given(good)
			c.command(good)
			want := state(good)
			faults.Command(t, func(t *testing.T) (doorset.IO, func(cli.Answer) error) {
				x, _ := machine(t)
				c.given(x)
				return x, func(a cli.Answer) error {
					if strings.Contains(a.Result, "no harness found") { // a harness that does not start is none, and the answer says so
						return nil
					}
					var err error
					got := state(x)
					for p := range maps.Keys(got) {
						if _, ok := want[p]; !ok {
							err = errors.Join(err, fmt.Errorf("left: %s", p))
						}
					}
					for p, text := range want {
						if got[p] != text {
							err = errors.Join(err, fmt.Errorf("%s is %.200q; want %.200q", p, got[p], text))
						}
					}
					return err
				}
			}, c.command)
		})
	}
}
