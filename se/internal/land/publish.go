package land

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/learn"
	"se/internal/private"
	pub "se/internal/release"
	"se/internal/state"
	"se/internal/testsel"
)

// What se release sends to the places of the project (CK5.6, F15.f): it builds and looks at all of it before it asks the
// person, and sends it after their yes.

// The settings of the project for it.
const (
	buildKey     = "release.build"
	artifactsKey = "release.artifacts"
	pagesKey     = "release.pages"
	placesKey    = "release.places"
)

// outgoing is what a release sends and where to.
type outgoing struct {
	x                       sio.IO
	branch                  string // the release branch
	build, artifacts, pages string
	targets                 []pub.Target
	urls                    []string // of the places that are a branch of a remote
	release                 pub.Release
	changed                 []string // the folders at the places that somebody changed, and that the release makes anew
	ends                    []func()
	agent                   bool // no person is there who can say yes to a second try
}

// declared gives what the project declares, nil when it names no place: then a release sends nothing.
func declared(x sio.IO, schema state.Schema) (o *outgoing, places []string, err error) {
	ls := state.Read(x, schema, "")
	text := func(key string) string {
		s, no := ofProject(ls, schema, key)
		err = errors.Join(err, no)
		return s
	}
	for _, p := range strings.Split(text(placesKey), ",") {
		if p = strings.TrimSpace(p); p != "" && !slices.Contains(places, p) {
			places = append(places, p)
		}
	}
	if len(places) == 0 {
		return nil, nil, err
	}
	o = &outgoing{x: x, branch: text("release.branch"), build: text(buildKey), artifacts: text(artifactsKey), pages: text(pagesKey)}
	return o, places, err
}

// open opens each place, so that one that cannot take the release stops it before the question. close ends their work.
func (o *outgoing) open(places []string) *cli.Answer {
	for _, p := range places {
		t, err := o.target(p)
		if err != nil {
			a := cli.Refuse(errid.LandPublishPlace, "no release to the place "+p+": "+gitwords.Line(err), "correct "+placesKey+", or make the place answer, then se release")
			return &a
		}
		o.targets = append(o.targets, t)
	}
	return nil
}

func (o *outgoing) close() {
	for _, end := range o.ends {
		end()
	}
}

// target opens one place: <remote>#<branch>, or a folder.
func (o *outgoing) target(place string) (pub.Target, error) {
	x := o.x
	if x.Folder == nil || x.Repository == nil {
		return nil, errors.New("this run has no way to it")
	}
	remote, branch, git := strings.Cut(place, "#")
	if !git {
		dir := place
		if rest, ok := strings.CutPrefix(dir, "~/"); ok && x.Home != "" {
			dir = filepath.Join(x.Home, rest)
		} else if !filepath.IsAbs(dir) {
			dir = filepath.Join(topOf(x), dir)
		}
		if _, err := x.Files.Rel(filepath.ToSlash(dir)); err == nil {
			return nil, errors.New("the folder is in the project, so the next commit would take what goes there")
		}
		at := x.Folder(dir)
		if _, err := at.Rel(filepath.ToSlash(topOf(x))); err == nil {
			return nil, errors.New("the folder holds the project itself")
		}
		return &pub.Folder{Place: place, At: at}, nil
	}
	rs, err := x.VCS.Remotes()
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(rs, func(r sio.Remote) bool { return r.Name == remote })
	if i < 0 || branch == "" {
		return nil, errors.New("the project has no such remote, or the place names no branch")
	}
	url := rs[i].URL
	main, home, err := x.VCS.DefaultBranch()
	if err != nil {
		return nil, err
	}
	work := slices.ContainsFunc(rs, func(r sio.Remote) bool { return r.Name == home && r.URL == url })
	if work && (branch == main || branch == o.branch) {
		return nil, errors.New("the branch " + branch + " holds the work of the project, and no file of a release goes there")
	}
	if private.HostOf(url) == "" && !strings.Contains(url, "://") && !filepath.IsAbs(url) && !path.IsAbs(url) { // Git takes it from the project's folder
		url = filepath.Join(topOf(x), url)
	}
	dir := filepath.Join(x.Temp, "se", fmt.Sprintf("publish-%x", sha256.Sum256([]byte(topOf(x)+"\x00"+place)))[:20])
	if err := x.Files.RemoveAll(filepath.ToSlash(dir), owner); err != nil { // of a release that was ended
		return nil, err
	}
	g := x.Repository(dir)
	o.ends = append(o.ends, func() {
		if c, ok := g.(io.Closer); ok {
			_ = c.Close()
		}
		_ = x.Files.RemoveAll(filepath.ToSlash(dir), owner)
	})
	o.urls = append(o.urls, url)
	return pub.OpenBranch(place, url, branch, x.Folder(dir), g)
}

// make builds what goes out. dev is the commit of the default branch, and tip the one of the release, which is checked out;
// way is the record of the release under way. The release is built last, so its files stay in the folders of the build.
func (o *outgoing) make(version, notes, dev, tip string, way state.UnderWay) *cli.Answer {
	x := o.x
	o.release = pub.Release{Version: version, WithPages: o.pages != "", Notes: notes}
	at := func(id string) *cli.Answer {
		way.At = id
		if err := mark(x, way); err != nil {
			a := cli.Fail(errid.StateWrite, "cannot write "+state.UnderWayPath+" ("+err.Error()+")", "se release again")
			return &a
		}
		if err := x.VCS.Checkout(id); err != nil {
			a := cli.Refuse(errid.LandCheckout, "cannot check out "+id[:min(7, len(id))]+" ("+gitwords.Line(err)+")", "se release again")
			return &a
		}
		return nil
	}
	apart := false
	if o.pages != "" {
		diff, err := x.VCS.Changed(dev + ".." + tip)
		if err != nil {
			a := cli.Fail(errid.VcGit, "cannot compare the release with the version in work ("+gitwords.Line(err)+")", "se release again")
			return &a
		}
		apart = slices.ContainsFunc(diff, func(p string) bool { return !strings.HasPrefix(p, releases) })
	}
	var no *cli.Answer
	if apart {
		if no = at(dev); no != nil {
			return no
		}
		if no = o.run(); no != nil {
			return no
		}
		if o.release.Dev, no = o.folder(pagesKey, o.pages); no != nil {
			return no
		}
		if no = at(tip); no != nil {
			return no
		}
	}
	if no = o.run(); no != nil {
		return no
	}
	if o.release.Artifacts, no = o.folder(artifactsKey, o.artifacts); no != nil {
		return no
	}
	if o.release.Pages, no = o.folder(pagesKey, o.pages); no != nil {
		return no
	}
	if !apart {
		o.release.Dev = o.release.Pages
	}
	if err := o.release.Check(); err != nil {
		return stop("the build of the release is not whole: "+err.Error(), "correct "+buildKey+", "+artifactsKey+" or "+pagesKey+", then se release")
	}
	if no := o.private(); no != nil {
		return no
	}
	for _, t := range o.targets { // a place that is not SE's takes nothing, and each file arrives as it is
		changed, err := t.Takes(o.release)
		if err != nil {
			a := cli.Refuse(errid.LandPublishPlace, "no release to the place "+t.Name()+": "+gitwords.Line(err), "do that, or correct "+placesKey+", then se release")
			return &a
		}
		for _, dir := range changed {
			o.changed = append(o.changed, dir+" of "+t.Name())
		}
	}
	return nil
}

func stop(cause, remedy string) *cli.Answer {
	a := cli.Refuse(errid.LandPublishBuild, cause, remedy)
	return &a
}

// run runs the build of the project. What it makes is no work to commit, so Git has to ignore it.
func (o *outgoing) run() *cli.Answer {
	if o.build == "" {
		return nil
	}
	r, why := testsel.InShell(o.x, o.build)
	if why == "" && r.Exit != 0 {
		why = fmt.Sprintf("it ended with exit %d: %s", r.Exit, testsel.LastLine(r.Stdout+"\n"+r.Stderr))
	}
	if why != "" {
		return stop("the build of the release failed: "+o.build+": "+why, "make it pass on a work branch, se push, then se release")
	}
	untracked, changed, err := local(o.x.VCS)
	if err != nil {
		a := cli.Fail(errid.VcGit, "cannot list the local changes ("+gitwords.Line(err)+")", "se release again")
		return &a
	}
	made := slices.DeleteFunc(append(untracked, changed...), func(p string) bool { return strings.HasPrefix(p, releases) }) // SE's own record, of a release that was ended
	if len(made) > 0 {
		return stop("the build of the release changed files that Git takes: "+testsel.Brief(made), "name what the build makes in .gitignore, commit it, then se release")
	}
	return nil
}

// folder reads the folder that the setting key names; none for "".
func (o *outgoing) folder(key, dir string) (pub.Files, *cli.Answer) {
	if dir == "" {
		return nil, nil
	}
	fs, err := pub.Tree(o.x.Files, dir)
	if errors.Is(err, sio.ErrNotFound) {
		return nil, stop("there is no folder "+dir+" after the build of the release", "correct "+key+" or "+buildKey+", then se release")
	}
	if err != nil {
		return nil, stop("cannot read "+dir+" ("+err.Error()+")", "correct "+key+", then se release")
	}
	return fs, nil
}

// private reads each text before the question, as the private check does for a push: a public host gets none with something
// private in it (F54.d).
func (o *outgoing) private() *cli.Answer {
	if len(o.urls) == 0 {
		return nil
	}
	again := "se release"
	list, err := learn.PrivateList(o.x)
	texts := []private.Text{{At: "the notes of the release", Body: o.release.Notes}}
	for _, part := range []struct {
		dir   string
		files pub.Files
	}{{o.artifacts, o.release.Artifacts}, {o.pages, o.release.Pages}, {o.pages, o.release.Dev}} {
		for _, p := range slices.Sorted(maps.Keys(part.files)) {
			if name := path.Join(part.dir, p); !bytes.Contains(part.files[p], []byte{0}) { // no text
				texts = append(texts, private.Text{At: name, Path: name, Line: 1, Body: string(part.files[p])})
			}
		}
	}
	for _, u := range o.urls {
		if err == nil {
			err = list.Send(u, texts)
		}
	}
	return refused(err, again)
}

// line tells the person what goes where.
func (o *outgoing) line() string {
	files := "1 file"
	if n := len(o.release.Artifacts); n != 1 {
		files = fmt.Sprintf("%d files", n)
	}
	if o.release.WithPages {
		files += ", pages " + o.release.Version + " and " + pub.DevPages + ","
	}
	out := "publishes: " + files + " to " + strings.Join(o.names(), ", ")
	if len(o.changed) > 0 {
		out += "\nsomebody changed what SE wrote there, and the release writes over it: " + strings.Join(o.changed, ", ")
	}
	return out
}

func (o *outgoing) names() (out []string) {
	for _, t := range o.targets {
		out = append(out, t.Name())
	}
	return out
}

// send sends the release to each place, and says so in the answer. It stops at the first that does not take it.
func (o *outgoing) send(a cli.Answer) cli.Answer {
	for i, t := range o.targets {
		if err := pub.Publish(t, o.release); err != nil {
			if i > 0 {
				a.Result += "; published to " + strings.Join(o.names()[:i], ", ")
			}
			return a.Warn(o.release.Version+" is tagged; publish "+t.Name()+": "+gitwords.Line(err), o.again())
		}
	}
	a.Result += "; published to " + strings.Join(o.names(), ", ")
	return a
}

// again names the next try. The yes to it is a person's.
func (o *outgoing) again() string {
	if o.agent {
		return "a person runs se release in a terminal"
	}
	return "se release again"
}

// page names the command with which a person makes the page of the release on GitHub: SE itself writes nothing there but
// with Git.
func (o *outgoing) page(a cli.Answer, remote string) cli.Answer {
	rs, _ := o.x.VCS.Remotes()
	github := slices.ContainsFunc(rs, func(r sio.Remote) bool { return r.Name == remote && private.HostOf(r.URL) == "github.com" })
	if github && len(o.release.Artifacts) > 0 {
		a.Result += "; for a page of the release on GitHub a person runs gh release create " + o.release.Version + " " +
			path.Clean(filepath.ToSlash(o.artifacts)) + "/* --verify-tag --notes-from-tag"
	}
	return a
}

// tagged refuses to publish a version whose tag the remote of the project does not have: the push of the tag can have failed.
func (o *outgoing) tagged(remote, last string, tags []sio.Tag) *cli.Answer {
	if remote == "" {
		return nil
	}
	rs, err := o.x.VCS.Remotes()
	i := slices.IndexFunc(rs, func(r sio.Remote) bool { return r.Name == remote })
	var far []sio.Tag
	if err == nil && i >= 0 {
		far, err = o.x.VCS.RemoteTags(rs[i].URL)
	}
	if err != nil {
		a := cli.Refuse(errid.LandRemoteSilent, "cannot read the tags of "+remote+" ("+gitwords.Line(err)+")", "make it answer, then se release")
		return &a
	}
	same := func(g sio.Tag) bool {
		return g.Name == last && slices.ContainsFunc(tags, func(h sio.Tag) bool { return h.Name == last && h.ID == g.ID })
	}
	if slices.ContainsFunc(far, same) {
		return nil
	}
	a := cli.Refuse(errid.LandPublishPlace, "nothing published: "+remote+" does not have the tag "+last, "a person runs git push "+remote+" "+last+", then se release in a terminal")
	return &a
}

// told gives the notes of a release as a page: the notes of its commits and the lines of its report.
func told(version, notes string, items []string) string {
	return "# " + version + "\n\n" + notes + "- " + strings.Join(items, "\n- ") + "\n"
}

// publishAgain publishes the last release, which the tag last names and whose tree is checked out, to each place that does not
// have all of it. nil: no place lacks it.
func publishAgain(x sio.IO, schema state.Schema, t cli.Term, remote, last string, log []sio.Commit, tags []sio.Tag, dev, tip string, way state.UnderWay) *cli.Answer {
	o, places, err := declared(x, schema)
	if err != nil {
		return noSettings(err)
	}
	if o == nil {
		return nil
	}
	o.agent = t.In == nil
	defer o.close()
	if no := o.open(places); no != nil {
		return no
	}
	var lack []pub.Target
	for _, p := range o.targets {
		there, err := p.Has(last)
		if err != nil {
			a := cli.Refuse(errid.LandPublishPlace, "cannot read the place "+p.Name()+": "+gitwords.Line(err), "make it answer, then se release")
			return &a
		}
		if !there {
			lack = append(lack, p)
		}
	}
	if len(lack) == 0 {
		return nil
	}
	o.targets = lack
	if no := o.tagged(remote, last, tags); no != nil {
		return no
	}
	if o.agent {
		a := cli.Refuse(errid.LandPublishPlace, last+" is released, but not published to "+strings.Join(o.names(), ", "), o.again())
		return &a
	}
	before, since := lastTag(slices.DeleteFunc(slices.Clone(tags), func(g sio.Tag) bool { return g.ID == log[0].ID }), log)
	var rec struct {
		Report []string `yaml:"report"`
	}
	b, err := x.VCS.Show("HEAD", releases+format(mustSemver(last))+".yaml")
	if errors.Is(err, sio.ErrNotFound) { // a tag that a person made has no record: its notes are those of its commits
		err = nil
	}
	promised, no := wants(x, before)
	if err = errors.Join(err, yaml.Unmarshal(b, &rec), no); err != nil {
		a := stopped(err, "read what "+last+" says")
		return &a
	}
	if no := o.make(last, told(last, notes(since, promised), rec.Report), dev, tip, way); no != nil {
		return no
	}
	fmt.Fprintln(t.Out, last+" is released; "+o.line())
	a := cli.Result("nothing published")
	if t.Confirm("Publish it?") {
		a = o.send(cli.Result(last + " stands"))
	}
	return &a
}
