package install

import (
	"fmt"
	"slices"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
)

// Only the SE that the cloud's setup installed renews itself: never one on a person's computer, and no test SE.
func TestOnlyTheCloudsSERenewsItself(t *testing.T) {
	cloud := map[string]string{"CLAUDE_CODE_REMOTE": "true"}
	for name, c := range map[string]struct {
		env  map[string]string
		left bool // the setup left its copy
		want cli.Kind
	}{
		"a cloud session":        {cloud, true, cli.Done},
		"another way to install": {cloud, false, cli.Refusal},
		"a person's computer":    {nil, true, cli.Refusal},
		"a test SE":              {map[string]string{"CLAUDE_CODE_REMOTE": "true", "SE_HUB_DIR": "/run"}, true, cli.Refusal},
	} {
		x, _ := machine(t)
		x.Env = c.env
		var ran []string
		x.Programs.(*programs.Fake).TeachProgram("sh", func(args []string, _ string) sio.Result {
			ran = args
			return sio.Result{}
		})
		if c.left {
			put1(t, x, renewer, "exit 0\n")
		}
		a := Renew(x)
		if want := []string{"/h/.se/cloud/setup.sh", "--renew"}; a.Kind != c.want || (c.want == cli.Done) != slices.Equal(ran, want) {
			t.Errorf("%s: %+v, sh got %q", name, a, ran)
		}
	}
}

// The band tells of a renewal that runs and of one that failed; a machine that stopped in the middle leaves no word for
// ever.
func TestTheWordsOfTheRenewal(t *testing.T) {
	x, _ := machine(t)
	now := x.Clock.Now().Unix()
	for state, want := range map[string]string{
		"":                            "",
		fmt.Sprint("runs ", now-60):   "SE renews itself",
		fmt.Sprint("runs ", now-3600): "",
		"runs":                        "",
		"failed":                      "the newer SE did not install",
	} {
		put1(t, x, renewal, state+"\n")
		if words, failed := Renewal(x); words != want || failed != (state == "failed") {
			t.Errorf("%q: %q, failed %v; want %q", state, words, failed, want)
		}
	}
}

func put1(t *testing.T, x sio.IO, path, text string) {
	t.Helper()
	if err := x.Files.Write(x.Install+"/"+path, []byte(text), files.Installer); err != nil {
		t.Fatal(err)
	}
}
