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

// The settings say what a release sends and to which place: each place gets that, once, and no other one gets anything. A public host gets no
// text with something private; a folder of this machine is none, and the bytes of a program are no text.
//
// serves: F15.f, F54.d
func TestWhereTheFilesOfAReleaseGo(t *testing.T) {
	const zip, page, pages = "artifacts/v0.1.0/se.zip", "v0.1.0/index.html", "pages v0.1.0 and dev, to "
	for name, c := range map[string]struct {
		places, old, now string // release.places, and another setting that is changed
		says             string // what goes where, or why nothing does
		at, holds        string // the folder, or the branch of the other remote, that gets it, and what of the two files
	}{
		"the home folder":               {"~/down", "", "", "3 files, " + pages + "~/down\n", "/home/u/down", zip + page},
		"an absolute folder":            {"/srv/down", "", "", pages + "/srv/down\n", "/srv/down", zip + page},
		"one place, named twice":        {"../down, ,../down", "", "", pages + "../down\n", "/w/down", zip + page},
		"no pages":                      {"../down", "pages: site", `pages: ""`, "publishes: 3 files to ../down\n", "/w/down", zip},
		"pages alone":                   {"../down", "artifacts: dist", `artifacts: ""`, "publishes: 0 files, " + pages, "/w/down", page},
		"no build":                      {"../down", "npm run build", `""`, pages + "../down\n", "/w/down", zip + page},
		"main of another repository":    {"web#main", "", "", pages + "web#main\n", "main", zip + page},
		"main under another name":       {"same#main", "", "", "the branch main holds the work of the project", "", ""},
		"a folder that nobody makes":    {"../down", "dist", "bin", "there is no folder bin after the build of the release", "", ""},
		"pages that nobody makes":       {"../down", "site", "www", "there is no folder www after the build of the release", "", ""},
		"a file with the name of notes": {"../down", "dist", "own", "the build of the release is not whole: a file has the name Notes.md", "", ""},
		"a private text":                {"../down, origin#pages", "", "", "something private in 1 place of what goes to the public host github.com: dist/readme.txt line 1 column 5", "", ""},
		"a private word in a program":   {"origin#pages", "dist", "dist/bin", "1 file, " + pages + "origin#pages\n", "pages", page},
	} {
		s := newShop(t, "../down")
		s.x.Home, s.tree.Rules.Home = "/home/u", "/home/u"
		s.tree.Rules.Local = append(s.tree.Rules.Local, "/home/") // outside the project
		folder, in := "", s.x.Folder
		s.x.Folder = func(dir string) sio.Files {
			if d := filepath.ToSlash(dir); !strings.HasPrefix(d, "/tmp/") {
				folder = d
				return s.down
			}
			return in(dir)
		}
		web := s.git.InitBare("/w/web.git")
		mustDo(t, s.git.AddRemote("web", "../web.git"), s.git.AddRemote("same", shopURL))
		s.git.SetConfig("branch.main.remote", "origin")
		s.commit(t, "own/Notes.md", "x", "a file")
		s.commit(t, "se.yaml", strings.Replace(shopSettings, c.old, c.now, 1)+`"`+c.places+"\"}}}}\n", "settings")
		for p, text := range map[string]string{"dist/se.zip": "zip", "site/index.html": "page", "dist/readme.txt": "ask Jane Roe\n", "dist/bin/se": "\x00Jane Roe\n", "/home/u/.se/private.local": "Jane Roe\n"} {
			mustDo(t, s.tree.Seed(p, []byte(text)))
		}
		main := s.bare.Refs["main"]
		a, out := s.release("y\n")
		tags, _ := s.git.Tags()
		if goes := c.at != ""; goes != (a.Kind == cli.Done) || goes != (len(tags) > 0) || !strings.Contains(out+a.Note.Cause, c.says) || strings.Contains(a.Note.Cause, "Roe") {
			t.Errorf("%s: %+v, tags %v\n%s", name, a, tags, out)
		}
		if built := c.old != "npm run build" && !strings.HasPrefix(c.places, "same"); built != (s.builds > 0) || s.bare.Refs["main"] != main {
			t.Errorf("%s: %d builds, and main of the project is at %s", name, s.builds, s.bare.Refs["main"])
		}
		for _, p := range []string{zip, page} {
			there := s.at(p) != "" && folder == c.at
			for _, b := range []*vcs.Bare{web, s.bare} {
				if tip := b.Refs[c.at]; tip != "" {
					_, err := s.git.Show(tip, p)
					there = there || err == nil
				}
			}
			if there != strings.Contains(c.holds, p) || c.at == "" && s.at(p) != "" {
				t.Errorf("%s: %s is there: %v; the folder is %s", name, p, there, folder)
			}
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
