package land

import (
	"cmp"
	"errors"
	"slices"
	"strconv"
	"strings"

	"se/internal/checks"
	doors "se/internal/gate"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/state"
	"se/internal/testsel"
)

// A release can be green for it looks at less: a red test that is skipped now, a rule that is off, a test command that is gone. The report says
// what is less than at the last release, and an agent's yes does not go past it.

// covers is what a release looks at.
type covers struct {
	testsel.Covered
	levels  map[string]string // of each rule that is on
	command string            // the test command of the project; "" for none
	folder  bool              // the tests run in the folder of the person, not in a clean copy
	env     []string          // the further variables that the tests get
}

// settingsOf gives what the project of x says of it.
func settingsOf(x sio.IO, schema state.Schema) (c covers, err error) {
	in := state.Read(x, schema, "")
	way, err := ofProject(in, schema, CopyKey)
	more, err2 := ofProject(in, schema, EnvKey)
	c.command, c.levels, c.folder, c.env = "", checks.Levels(x), way == "off", names(more)
	command, err3 := testsel.Command(x)
	c.command = command
	return c, errors.Join(err, err2, err3)
}

// ranks are the levels, the lowest first.
func rank(level string) int {
	return slices.Index([]string{"info", "warning", "error", "critical"}, level)
}

// lacks gives what now looks at less than then.
func lacks(then, now covers) (out []string) {
	var gone, skipped []string
	for _, id := range now.Skipped { // an old test or a new one: nobody saw at a release that it does not count
		if !slices.Contains(then.Skipped, id) {
			skipped = append(skipped, id)
		}
	}
	for _, id := range then.Ran {
		if !slices.Contains(now.Ran, id) && !slices.Contains(now.Skipped, id) {
			gone = append(gone, id)
		}
	}
	count := func(ids []string, one, many string) {
		if len(ids) > 0 {
			out = append(out, strconv.Itoa(len(ids))+map[bool]string{true: one, false: many}[len(ids) == 1]+" ("+testsel.Brief(ids)+")")
		}
	}
	count(skipped, " test is skipped or may fail now", " tests are skipped or may fail now")
	count(gone, " test does not run any more", " tests do not run any more")
	if now.Left > then.Left {
		out = append(out, "the settings of pytest leave out "+strconv.Itoa(now.Left)+" tests, and "+strconv.Itoa(then.Left)+" then")
	}
	var rules []string
	for id, was := range then.levels {
		if is, on := now.levels[id]; !on {
			rules = append(rules, id+" is off, it was "+was)
		} else if rank(is) < rank(was) {
			rules = append(rules, id+" is "+is+", it was "+was)
		}
	}
	slices.Sort(rules)
	out = append(out, rules...)
	if then.command != "" && now.command != then.command {
		out = append(out, "the test command is "+cmp.Or(now.command, "gone")+", it was "+then.command)
	}
	if now.folder && !then.folder {
		out = append(out, "the tests run in the folder itself ("+CopyKey+")")
	}
	if more := slices.DeleteFunc(slices.Clone(now.env), func(k string) bool { return slices.Contains(then.env, k) }); len(more) > 0 {
		out = append(out, "the tests get more variables ("+EnvKey+"): "+strings.Join(more, ", "))
	}
	return out
}

// lessThan compares the release with the last one that is out, than; "" for none.
func lessThan(x sio.IO, schema state.Schema, remote string, tags []sio.Tag, log []sio.Commit, now ran) (than string, _ []string, err error) {
	if tags, err = sent(x, remote, tags); err != nil {
		return "", nil, err
	}
	than, since := lastTag(tags, log)
	if than == "" {
		return "", nil, nil
	}
	then, err := lookedAt(x, schema, log[len(since)].ID)
	if err != nil {
		return than, nil, err
	}
	out := lacks(then, now.covers)
	changed, err := x.VCS.Changed(log[len(since)].ID + "..HEAD")
	if err != nil {
		return than, nil, err
	}
	apart := slices.Concat(now.covers.Apart, then.Apart)
	if ps := slices.DeleteFunc(changed, func(p string) bool { return !slices.Contains(apart, p) }); len(ps) > 0 {
		out = append(out, "only the test command runs the tests of "+testsel.Brief(ps)+", which changed: SE does not see whether one is skipped")
	}
	return than, out, nil
}

// sent gives those of the tags that are of a release which is out: the remote has them, or, with no remote, SE's record of it stands there. An
// agent can make another one here.
func sent(x sio.IO, remote string, tags []sio.Tag) ([]sio.Tag, error) {
	var far []sio.Tag
	if remote != "" {
		rs, err := x.VCS.Remotes()
		if err != nil {
			return nil, err
		}
		if i := slices.IndexFunc(rs, func(r sio.Remote) bool { return r.Name == remote }); i >= 0 {
			if far, err = x.VCS.RemoteTags(rs[i].URL); err != nil {
				return nil, err
			}
		}
	}
	return slices.DeleteFunc(slices.Clone(tags), func(t sio.Tag) bool {
		if remote != "" {
			return !slices.ContainsFunc(far, func(f sio.Tag) bool { return f.Name == t.Name && f.ID == t.ID })
		}
		v, ok := semver(t.Name)
		_, err := x.VCS.Show(t.ID, releases+format(v)+".yaml")
		return !ok || err != nil
	}), nil
}

// peeks is the files of a copy that takes the kept results of the person's folder, and leaves none there.
type peeks struct{ copied }

func (p peeks) Write(at string, b []byte, by string) error { return p.Files.Write(at, b, by) }
func (p peeks) Remove(at, by string) error                 { return p.Files.Remove(at, by) }

// lookedAt gives what a release of the commit id looks at on this machine now: its tests run in a copy of it.
func lookedAt(x sio.IO, schema state.Schema, id string) (c covers, err error) {
	g, ok := doors.As[interface {
		Apart(id string) (dir string, end func() error, err error)
	}](x.VCS, doors.Call{Thing: "vcs", Name: "Apart", Changes: true})
	if !ok || x.At == nil {
		return c, errors.New("this repository gives no copy of a commit")
	}
	files, err := x.VCS.Files(id)
	if err != nil {
		return c, err
	}
	dir, end, err := g.Apart(id)
	if err != nil {
		return c, err
	}
	defer func() { err = errors.Join(err, end()) }()
	t := NoChat(x.At(dir))
	t.Files, t.Hub = peeks{copied{t.Files, x.Files}}, nil
	if c, err = settingsOf(t, schema); err != nil {
		return c, err
	}
	t, _ = known(t, c.env)
	c.Covered, err = testsel.Looks(t, files, id)
	return c, err
}

// lessLine is the line of the report.
func lessLine(than string, less []string, err error) string {
	switch {
	case err != nil:
		return "nobody knows whether it checks less than the last release: " + gitwords.Line(err)
	case than == "":
		return "no release is out yet, so nobody knows whether it checks less"
	case len(less) == 0:
		return "it checks no less than " + than
	}
	return "it checks less than " + than + ": " + strings.Join(less, "; ")
}
