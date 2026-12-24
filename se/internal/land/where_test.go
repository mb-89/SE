package land

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/testkit/faults"
)

// settings commits the settings of a release: pairs of a key and its value.
func (s *shop) settings(t *testing.T, of map[string]string) {
	t.Helper()
	text := "components: {se: {config: {checks: {"
	for k, v := range of {
		text += k + `: "` + v + `", `
	}
	s.commit(t, "se.yaml", text+"}}}}\n", "settings")
}

// The settings say what a release sends and to which place: each place gets that, once, and no other one gets anything.
//
// serves: F15.f
func TestWhereTheFilesOfAReleaseGo(t *testing.T) {
	const web, dist, site = "/w/web.git", "artifacts/v0.1.0/se.zip", "v0.1.0/index.html"
	for name, c := range map[string]struct {
		set       map[string]string // over the build and both folders
		says      string            // what goes where, or why nothing does
		at, holds string            // the folder of the machine, or the branch of the other remote; and its files
	}{
		"the home folder":               {map[string]string{placesKey: "~/down"}, "1 file, pages v0.1.0 and dev, to ~/down\n", "/home/u/down", dist + " " + site},
		"an absolute folder":            {map[string]string{placesKey: "/srv/down"}, " to /srv/down\n", "/srv/down", dist + " " + site},
		"one place, named twice":        {map[string]string{placesKey: "../down, ,../down"}, " to ../down\n", "/w/down", dist + " " + site},
		"no pages":                      {map[string]string{placesKey: "../down", pagesKey: ""}, "publishes: 1 file to ../down\n", "/w/down", dist},
		"pages alone":                   {map[string]string{placesKey: "../down", artifactsKey: ""}, "publishes: 0 files, pages v0.1.0 and dev, to ../down\n", "/w/down", site},
		"no build":                      {map[string]string{placesKey: "../down", buildKey: ""}, " to ../down\n", "/w/down", dist + " " + site},
		"main of another repository":    {map[string]string{placesKey: "web#main"}, " to web#main\n", "main", dist + " " + site},
		"main under another name":       {map[string]string{placesKey: "same#main"}, "the branch main holds the work of the project", "", ""},
		"a folder that nobody makes":    {map[string]string{placesKey: "../down", artifactsKey: "bin"}, "there is no folder bin after the build of the release", "", ""},
		"pages that nobody makes":       {map[string]string{placesKey: "../down", pagesKey: "www"}, "there is no folder www after the build of the release", "", ""},
		"a file with the name of notes": {map[string]string{placesKey: "../down", artifactsKey: "own"}, "the build of the release is not whole: a file has the name Notes.md", "", ""},
	} {
		s := newShop(t, "../down")
		s.x.Home, s.tree.Rules.Home = "/home/u", "/home/u"
		folder := ""
		in := s.x.Folder
		s.x.Folder = func(dir string) sio.Files {
			if d := filepath.ToSlash(dir); d == "/home/u/down" || d == "/srv/down" || d == "/w/down" {
				folder = d
				return s.down
			}
			return in(dir)
		}
		other := s.git.InitBare(web)
		mustDo(t, s.git.AddRemote("web", "../web.git"), s.git.AddRemote("same", shopURL))
		s.git.SetConfig("branch.main.remote", "origin")
		s.commit(t, "own/Notes.md", "x", "a file")
		set := map[string]string{buildKey: "npm run build", artifactsKey: "dist", pagesKey: "site"}
		for k, v := range c.set {
			set[k] = v
		}
		s.settings(t, set)
		_, _ = s.tree.Seed("dist/se.zip", []byte("zip")), s.tree.Seed("site/index.html", []byte("page"))
		main := s.bare.Refs["main"]
		a, out := s.release("y\n")
		if refused := c.at == ""; refused != (a.Kind == cli.Refusal) || !strings.Contains(out+a.Note.Cause, c.says) || (s.builds == 0) != (set[buildKey] == "" || strings.Contains(c.says, "work of the project")) {
			t.Errorf("%s: %+v, %d builds\n%s", name, a, s.builds, out)
		}
		if s.bare.Refs["main"] != main || len(s.bare.Refs) > 2 {
			t.Errorf("%s: the remote of the project has %v", name, s.bare.Refs)
		}
		if tags, _ := s.git.Tags(); (len(tags) == 0) != (c.at == "") {
			t.Errorf("%s: the tags %v", name, tags)
		}
		holds := func(p string) bool {
			if other.Refs[c.at] != "" {
				_, err := s.git.Show(other.Refs[c.at], p)
				return err == nil
			}
			return folder == c.at && s.at(p) != ""
		}
		for _, p := range []string{dist, site} {
			if c.at != "" && holds(p) != strings.Contains(c.holds, p) {
				t.Errorf("%s: %s is there: %v; the folder %s, the other remote %v", name, p, holds(p), folder, other.Refs)
			}
		}
	}
}

// A public host gets nothing private, wherever it stands in a release: a file, its name, a page, or the notes. A folder of this machine is no public
// host, and the bytes of a program are no text.
//
// serves: F54.d
func TestNothingPrivateGoesToAPublicPlace(t *testing.T) {
	for name, c := range map[string]struct {
		place, file, text string
		goes              bool
	}{
		"a file":                    {"origin#pages", "dist/readme.txt", "ask Jane Roe\n", false},
		"a page":                    {"origin#pages", "site/about.html", "ask Jane Roe\n", false},
		"the notes":                 {"origin#pages", "", "", false},
		"a program":                 {"origin#pages", "dist/se.bin", "\x00Jane Roe\n", true},
		"a file for a folder here":  {"../down", "dist/readme.txt", "ask Jane Roe\n", true},
		"a file, and both places":   {"../down, origin#pages", "dist/readme.txt", "ask Jane Roe\n", false},
		"nothing private, a public": {"origin#pages", "dist/readme.txt", "ask the team\n", true},
	} {
		s := newShop(t, c.place)
		if c.file != "" {
			_ = s.tree.Seed(c.file, []byte(c.text))
		} else { // the remote has the commit already: only the notes bring it out
			s.commit(t, "se.yaml", "rule.chk-035.level: {value: warning, why: as Jane Roe said, by: person}\n"+shopSettings+`"`+c.place+"\"}}}}\n", "settings")
			mustDo(t, s.git.Push("origin", "main"))
		}
		_ = s.tree.Seed(".se/private.local", []byte("Jane Roe\n"))
		a, out := s.release("y\n")
		if (a.Kind == cli.Done) != c.goes || strings.Contains(a.Note.Cause, "Roe") || strings.Contains(out, "Push and tag?") != c.goes || !c.goes && !strings.Contains(a.Note.Cause, "something private") {
			t.Errorf("%s: %+v", name, a)
		}
		if tags, _ := s.git.Tags(); (len(tags) > 0) != c.goes || !c.goes && s.bare.Refs["pages"]+s.at("dev/index.html") != "" {
			t.Errorf("%s: tags %v, or something went out", name, tags)
		}
	}
}

// What Git, or a person, hears of se pre-push for a push by hand: a refusal, a warning that the push goes unchecked, or nothing.
//
// serves: F26.d
func TestWhatAPushByHandHears(t *testing.T) {
	const quiet, unread = "", "pre-push: no verdict ("
	open := func(rule, p, severity string) func(*testing.T, *sio.IO, *vcs.Fake) {
		return func(t *testing.T, x *sio.IO, _ *vcs.Fake) {
			given(t, *x, api.Finding{Rule: rule, Path: p, Severity: severity, Cause: "c", Remedy: "r"})
		}
	}
	refs := []string{"origin", "--refs", "-"}
	for name, c := range map[string]struct {
		does func(t *testing.T, x *sio.IO, g *vcs.Fake)
		args []string
		to   []string // the branches of the lines of Git
		says string
		kind cli.Kind
	}{
		"a word that it does not know":             {nil, []string{"--force"}, nil, "unknown argument --force", cli.Refusal},
		"two remotes":                              {nil, []string{"origin", "far"}, nil, "unknown argument far", cli.Refusal},
		"--refs with no word":                      {nil, []string{"--refs"}, nil, "unknown argument --refs", cli.Refusal},
		"a project of nobody":                      {func(_ *testing.T, x *sio.IO, _ *vcs.Fake) { x.Files.(*files.Fake).Delete("se.yaml") }, []string{"--on"}, nil, quiet, cli.Done},
		"by a person":                              {nil, nil, nil, "a push of this commit to main may go", cli.Done},
		"an error in what the remote has, by hand": {open("chk-029", "b.md", "error"), nil, nil, "a push of this commit to main may go", cli.Done},
		"an error in what goes, by hand":           {open("chk-029", "notes/a.md", "error"), nil, nil, "the push to main stops: 1 error; error chk-029 in notes/a.md: c", cli.Refusal},
		"the same, to a remote that has nothing":   {open("chk-029", "b.md", "error"), []string{"new"}, nil, "the push to main stops: 1 error", cli.Refusal},
		"an error in what the remote has":          {open("chk-029", "b.md", "error"), refs, []string{"main"}, quiet, cli.Done},
		"the same, to the release branch":          {open("chk-029", "b.md", "error"), refs, []string{"release"}, "the push to release stops: 1 error;", cli.Refusal},
		"two warnings, to the release branch": {func(t *testing.T, x *sio.IO, g *vcs.Fake) {
			open("chk-042", "b.md", "warning")(t, x, g)
			open("chk-042", "a.md", "warning")(t, x, g)
		}, refs, []string{"release"}, "the push to release stops: 2 warnings;", cli.Refusal},
		"an information, to the release branch":     {open("chk-042", "b.md", "info"), refs, []string{"release"}, quiet, cli.Done},
		"what se push kept of its own failure":      {open(checks.FailRule, "se push", "critical"), refs, []string{"main", "release"}, quiet, cli.Done},
		"a branch of work, then main with an error": {open("chk-029", "notes/a.md", "error"), refs, []string{"side", "main"}, "the push to main stops", cli.Refusal},
		"a branch of work, with an error":           {open("chk-029", "notes/a.md", "error"), refs, []string{"side"}, quiet, cli.Done},
		"lines that do not read":                    {nil, refs, []string{"!"}, unread + "broken", cli.Done},
		"a repository with no default branch":       {func(t *testing.T, _ *sio.IO, g *vcs.Fake) { g.DropRef("main") }, refs, []string{"main"}, unread + "no default branch", cli.Done},
	} {
		x, _, g := world(t)
		far(t, g)
		if c.does != nil {
			c.does(t, &x, g)
		}
		lines := ""
		for _, b := range c.to {
			lines += lineTo(t, x, b, map[bool]string{true: g.Bare("/far").Refs["main"], false: none}[b == "main"])
		}
		in := iotest.ErrReader(errors.New("broken"))
		if len(c.to) == 0 || c.to[0] != "!" {
			in = strings.NewReader(lines)
		}
		a := PrePush(x, schema(), c.args, in)
		says := a.Result + a.Note.Cause
		for _, w := range a.Warnings {
			says += w.Cause
		}
		if a.Kind != c.kind || !strings.HasPrefix(says, c.says) || c.says == quiet && says != "" {
			t.Errorf("%s: %+v; want %q", name, a, c.says)
		}
		if folder, _, _ := g.Hooks(); folder != "" {
			t.Errorf("%s: the hook is on", name)
		}
	}
}

// Whatever call fails, a push by hand with an open error never goes with no word: it is refused, or the answer says that it goes unchecked. The switch that
// puts the hook on says "switched on" only when it is.
//
// serves: F26.d
func TestPrePushWithAFault(t *testing.T) {
	faults.Each(t, func(d *faults.Doors) {
		x, _, g := world(t)
		far(t, g)
		given(t, x, api.Finding{Rule: "chk-029", Path: "notes/a.md", Severity: "error", Cause: "c", Remedy: "r"})
		line := lineTo(t, x, "main", g.Bare("/far").Refs["main"])
		if a := asked(d.Wrap(x), line); a.Kind == cli.Done && len(a.Warnings) == 0 {
			t.Errorf("%s fails, and the push goes with no word: %+v", d.Last, a)
		}
	}, inLand)
	faults.Command(t, func() (sio.IO, func(cli.Answer) error) {
		x, tree, g := world(t)
		_ = tree.Seed(attributes, []byte("*.png binary"))
		return x, func(cli.Answer) error {
			b, _ := tree.Read(hookPath)
			attr, _ := tree.Read(attributes)
			if folder, _, _ := g.Hooks(); folder != hooksDir || string(b) != hookScript || !strings.HasPrefix(string(attr), "*.png binary\n") || strings.Count(string(attr), hookLine+"\n") != 1 {
				return errors.New("the hook is not on: " + folder + " " + string(attr))
			}
			return nil
		}
	}, func(x sio.IO) cli.Answer { return PrePush(x, schema(), []string{"--on"}, nil) }, inLand)
}

// The guard lets a push by hand to main through only where se push cannot do it: to another repository than the one of se push.
//
// serves: F26.d
func TestAPushThatSePushCannotDo(t *testing.T) {
	for line, want := range map[string]string{"git push origin main": "", "git push": "", "git push mirror main": "", "git push far main": "to far, and se push goes to origin"} {
		_, _, g := world(t)
		if got := Beyond(g, line); got != "" {
			t.Errorf("%s with no remote: %q", line, got)
		}
		mustDo(t, g.AddRemote("origin", "/o"), g.AddRemote("mirror", "/o"), g.AddRemote("far", "/f"))
		if got := Beyond(g, line); got != "main follows none of the remotes, so se push has none" {
			t.Errorf("%s with no remote of main: %q", line, got)
		}
		g.SetConfig("branch.main.remote", "origin")
		if got := Beyond(g, line); got != want {
			t.Errorf("%s: %q; want %q", line, got, want)
		}
	}
}

// An agent asks for the release, the owner blesses it, and a call fails on the way: no tag without the yes, and the same command goes on to the end.
//
// serves: F15.e, F64.a
func TestTheQuestionAndTheBlessWithAFault(t *testing.T) {
	for _, blessed := range []bool{false, true} {
		faults.Command(t, func() (sio.IO, func(cli.Answer) error) {
			var s *shop
			var h *hosted
			if blessed {
				s, h, _ = askedFor(t)
				h.answers("bless", nil)
			} else {
				s, h = newShop(t, ""), &hosted{}
				h.flow(t, s)
			}
			down := s.down
			s.x.Folder = func(string) sio.Files { return down }
			return s.x, func(a cli.Answer) error {
				tags, _ := s.git.Tags()
				text, _ := s.tree.Read(".se/issues/release-0.1.0.md")
				on, _ := s.git.Branch()
				switch {
				case on != "main":
					return errors.New("on " + on)
				case len(tags) == 0 && a.Kind == cli.Done && blessed: // it asks again, or in a terminal: no release with no yes is no fault
				case blessed && (len(tags) != 1 || s.bare.Tags["v0.1.0"] == "" && !strings.Contains(a.Note.Remedy, "git push origin v0.1.0") && len(a.Warnings) == 0):
					return errors.New("the release did not go out")
				case !blessed && (len(tags) > 0 || strings.Contains(a.Result, "waits for the bless") != strings.Contains(string(text), "Bottom line: bless this") || !strings.Contains(a.Result, "waits for the bless") && !strings.Contains(a.Result, "runs se release in a terminal")):
					return errors.New("no question, or a tag")
				}
				return nil
			}
		}, func(x sio.IO) cli.Answer { a, _ := byAgent(x); return a }, inLand)
	}
}
